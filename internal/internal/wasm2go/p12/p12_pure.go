//go:build !arm64 && !amd64

package p12

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p6"
	"unsafe"
)

func Fn1066(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[0])) = by
	*(*int32)(unsafe.Add(a, _consts[1])) = by
	m.StepsLeft = b - 1
	Fn316(m, 9443232, l1, l0)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bz = c + 692
	base.MemoryFill(m, bz, int32(0), int32(332))
	eT = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	eU = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, 8703874, 17, 1)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 9443568
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10612644
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = eU
	m.StepsLeft = b - 1
	e = Fn766(m, bz)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn4934(m, 32)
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
	o5 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = o5
	o6 = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(B)+21)) = o6
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = B
	eZ = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	ah = m.T0[eZ].(func(*base.Module, int32, int32, int32) int32)(m, 8804763, 4, 1)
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
	e1 = Fn787(m, e, ah, c+672, 1, 0, c+344)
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
	Fn17682(m, ah)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	C = Fn4934(m, 40)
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
	o7 = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = o7
	o8 = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = o8
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = C
	e7 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	ai = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, 8818855, 6, 1)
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
	e9 = Fn787(m, e, ai, c+656, 1, 0, c+336)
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
	Fn17682(m, ai)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	D = Fn4934(m, 32)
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
	o9 = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = o9
	pa = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(D)+21)) = pa
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = D
	ff = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aj = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, 8885208, 7, 1)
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
	fh = Fn787(m, e, aj, c+640, 1, 0, c+328)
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
	Fn17682(m, aj)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	E = Fn4934(m, 32)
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
	pb = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = pb
	pc = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(E)+21)) = pc
	*(*int32)(unsafe.Add(a, uint32(c)+632)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = E
	fn = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	ak = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, 8823116, 16, 1)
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
	fp = Fn787(m, e, ak, c+624, 1, 0, c+320)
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
	Fn17682(m, ak)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	F = Fn4934(m, 40)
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
	pd = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = pd
	pe = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = pe
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = F
	fv = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	al = m.T0[fv].(func(*base.Module, int32, int32, int32) int32)(m, 8875753, 6, 1)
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
	fx = Fn787(m, e, al, c+608, 1, 0, c+312)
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
	Fn17682(m, al)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b - 1
	G = Fn4934(m, 40)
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
	pf = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = pf
	pg = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = pg
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = G
	fD = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	am = m.T0[fD].(func(*base.Module, int32, int32, int32) int32)(m, 8888090, 6, 1)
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
	fF = Fn787(m, e, am, c+592, 1, 0, c+304)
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
	Fn17682(m, am)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	H = Fn4934(m, 40)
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
	ph = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = ph
	pi = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = pi
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = H
	fL = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	an = m.T0[fL].(func(*base.Module, int32, int32, int32) int32)(m, 8860155, 7, 1)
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
	fN = Fn787(m, e, an, c+568, 1, 0, c+296)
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
	Fn17682(m, an)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	I = Fn4934(m, 40)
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
	pj = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = pj
	pk = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = pk
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = I
	fT = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	ao = m.T0[fT].(func(*base.Module, int32, int32, int32) int32)(m, 8871821, 7, 1)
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
	fV = Fn787(m, e, ao, c+544, 1, 0, c+288)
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
	Fn17682(m, ao)
	a = m.M
	b = m.StepsLeft
i:
	m.StepsLeft = b - 1
	x = Fn4934(m, 40)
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
	pl = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = pl
	pm = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = pm
	pn = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(x)+29)) = pn
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = x
	f1 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	ap = m.T0[f1].(func(*base.Module, int32, int32, int32) int32)(m, 8884435, 7, 1)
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
	f3 = Fn787(m, e, ap, c+520, 2049, 0, c+280)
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
	Fn17682(m, ap)
	a = m.M
	b = m.StepsLeft
j:
	m.StepsLeft = b - 1
	J = Fn4934(m, 40)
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
	po = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = po
	pp = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = pp
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = J
	f9 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aq = m.T0[f9].(func(*base.Module, int32, int32, int32) int32)(m, 8875765, 7, 1)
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
	gb = Fn787(m, e, aq, c+456, 1, 0, c+272)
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
	Fn17682(m, aq)
	a = m.M
	b = m.StepsLeft
k:
	m.StepsLeft = b - 1
	K = Fn4934(m, 32)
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
	pq = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = pq
	pr = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(K)+21)) = pr
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = K
	gh = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	ar = m.T0[gh].(func(*base.Module, int32, int32, int32) int32)(m, 8848959, 7, 1)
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
	gj = Fn787(m, e, ar, c+432, 1, 0, c+264)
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
	Fn17682(m, ar)
	a = m.M
	b = m.StepsLeft
l:
	m.StepsLeft = b - 1
	L = Fn4934(m, 32)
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
	ps = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = ps
	pt = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(L)+23)) = pt
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = L
	gq = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	as = m.T0[gq].(func(*base.Module, int32, int32, int32) int32)(m, 8823094, 16, 1)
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
	gs = Fn787(m, e, as, c+408, 1, 0, c+256)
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
	Fn17682(m, as)
	a = m.M
	b = m.StepsLeft
m:
	m.StepsLeft = b - 1
	N = Fn4934(m, 40)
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
	pu = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = pu
	pv = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = pv
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = N
	gy = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	at = m.T0[gy].(func(*base.Module, int32, int32, int32) int32)(m, 8791627, 3, 1)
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
	gA = Fn787(m, e, at, c+384, 1, 0, c+248)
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
	Fn17682(m, at)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b - 1
	O = Fn4934(m, 32)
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
	pw = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = pw
	px = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(O)+21)) = px
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = O
	gG = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	au = m.T0[gG].(func(*base.Module, int32, int32, int32) int32)(m, 8825476, 3, 1)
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
	gI = Fn787(m, e, au, c+360, 1, 0, c+240)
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
	Fn17682(m, au)
	a = m.M
	b = m.StepsLeft
o:
	gM = *(*int32)(unsafe.Add(a, _consts[22]))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+336))
	bO = 2
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bP = 0
	m.StepsLeft = b - 1
	P = Fn250(m, f3+20, gN, bO, base.B2i32(gO != bO), bP, bP)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[22]))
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
	av = Fn4934(m, 88)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 283467841536
	*(*int64)(unsafe.Add(a, uint32(av))) = 644245094401
	base.MemoryCopy(m, av+16, int32(8782157), int32(66))
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+82)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(P)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = av
	gT = 13432292
	gU = *(*int32)(unsafe.Add(a, _consts[22]))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+112))
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = gV
	m.StepsLeft = b - 1
	gW = Fn4506(m, e+44, 8542416, 8)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = *(*int32)(unsafe.Add(a, _consts[22]))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+336))
	bU = 2
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	m.StepsLeft = b - 1
	Q = Fn250(m, bT+32, gY, bU, base.B2i32(gZ != bU), a9, a9)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, _consts[22]))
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
	aw = Fn4934(m, 120)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(aw))) = 644245094401
	base.MemoryCopy(m, aw+16, int32(8915515), int32(97))
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(aw)+113)) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(Q)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = aw
	g4 = *(*int32)(unsafe.Add(a, _consts[22]))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+112))
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = g5
	*(*int32)(unsafe.Add(a, uint32(e)+252)) = 340
	*(*int32)(unsafe.Add(a, _consts[23])) = e
	R = c + 692
	base.MemoryFill(m, R, bY, int32(332))
	g6 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	g7 = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, 8667256, 8, 1)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 9444048
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10612644
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = g7
	bZ = 0
	m.StepsLeft = b - 1
	ax = Fn763(m, R, bZ, bZ)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = e
	m.StepsLeft = b - 1
	Fn765(m, ax, 1, c+224)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hb = Fn4506(m, ax+44, 8542416, 8)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, _consts[22]))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+336))
	b1 = 2
	he = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	b2 = 0
	m.StepsLeft = b - 1
	S = Fn250(m, b0+32, hd, b1, base.B2i32(he != b1), b2, b2)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	ay = Fn4934(m, 120)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(ay))) = 644245094401
	base.MemoryCopy(m, ay+16, int32(8915515), int32(97))
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ay)+113)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = ay
	hj = *(*int32)(unsafe.Add(a, _consts[22]))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+112))
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = hk
	*(*int32)(unsafe.Add(a, _consts[24])) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+252)) = 341
	b7 = 13341328
	*(*int32)(unsafe.Add(a, uint32(ax)+240)) = b7
	base.MemoryCopy(m, b7, int32(10612644), int32(96))
	*(*int32)(unsafe.Add(a, _consts[25])) = 342
	*(*int32)(unsafe.Add(a, _consts[26])) = 343
	*(*int32)(unsafe.Add(a, _consts[27])) = 344
	*(*int32)(unsafe.Add(a, _consts[28])) = 345
	*(*int32)(unsafe.Add(a, _consts[29])) = 8
	*(*int32)(unsafe.Add(a, _consts[30])) = 346
	hl = *(*int32)(unsafe.Add(a, _consts[23]))
	base.MemoryFill(m, R, b6, int32(332))
	hm = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	hn = m.T0[hm].(func(*base.Module, int32, int32, int32) int32)(m, 8676131, 17, 1)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 9445504
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10612644
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = hn
	b8 = 0
	m.StepsLeft = b - 1
	az = Fn763(m, R, b8, b8)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = hl
	m.StepsLeft = b - 1
	Fn765(m, az, 1, c+208)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	l = az + 44
	m.StepsLeft = b - 1
	hr = Fn4506(m, l, 8542416, 8)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = *(*int32)(unsafe.Add(a, _consts[22]))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+336))
	ca = 2
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	cb = 0
	m.StepsLeft = b - 1
	T = Fn250(m, b9+32, ht, ca, base.B2i32(hu != ca), cb, cb)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, _consts[22]))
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
	aA = Fn4934(m, 120)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(aA))) = 644245094401
	base.MemoryCopy(m, aA+16, int32(8915515), int32(97))
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(aA)+113)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = aA
	hz = 13432292
	hA = *(*int32)(unsafe.Add(a, _consts[22]))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+112))
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = hB
	m.StepsLeft = b - 1
	hC = Fn4506(m, l, 8400391, 6)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(hC)))
	hD = *(*int32)(unsafe.Add(a, _consts[22]))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+344))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	m.StepsLeft = b - 1
	bb = Fn250(m, cf+32, hE, 1, base.B2i32(hF != 2), ba, ba)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aB = Fn4934(m, 88)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(aB))) = 644245094401
	base.MemoryCopy(m, aB+16, int32(8631358), int32(64))
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(aB)+80)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(bb)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bb)+40)) = aB
	hI = 13432292
	hJ = *(*int32)(unsafe.Add(a, _consts[22]))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+112))
	*(*int32)(unsafe.Add(a, uint32(bb)+32)) = hK
	m.StepsLeft = b - 1
	hL = Fn4506(m, l, 8745783, 3)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, _consts[22]))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+344))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	m.StepsLeft = b - 1
	bd = Fn250(m, cg+32, hN, 1, base.B2i32(hO != 2), bc, bc)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aC = Fn4934(m, 80)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 261993005056
	*(*int64)(unsafe.Add(a, uint32(aC))) = 644245094401
	base.MemoryCopy(m, aC+16, int32(8631838), int32(61))
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(aC)+77)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(bd)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bd)+40)) = aC
	hR = 13432292
	hS = *(*int32)(unsafe.Add(a, _consts[22]))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+112))
	*(*int32)(unsafe.Add(a, uint32(bd)+32)) = hT
	m.StepsLeft = b - 1
	hU = Fn4506(m, l, 8762453, 3)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, _consts[22]))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+344))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	m.StepsLeft = b - 1
	bf = Fn250(m, ch+32, hW, 1, base.B2i32(hX != 2), be, be)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aD = Fn4934(m, 80)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 261993005056
	*(*int64)(unsafe.Add(a, uint32(aD))) = 644245094401
	base.MemoryCopy(m, aD+16, int32(8631900), int32(61))
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(aD)+77)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(bf)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bf)+40)) = aD
	h0 = 13432292
	h1 = *(*int32)(unsafe.Add(a, _consts[22]))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+112))
	*(*int32)(unsafe.Add(a, uint32(bf)+32)) = h2
	m.StepsLeft = b - 1
	h3 = Fn4506(m, l, 8664755, 11)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, _consts[22]))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+344))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	m.StepsLeft = b - 1
	bh = Fn250(m, ci+32, h5, 1, base.B2i32(h6 != 2), bg, bg)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aE = Fn4934(m, 88)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 296352743424
	*(*int64)(unsafe.Add(a, uint32(aE))) = 644245094401
	base.MemoryCopy(m, aE+16, int32(8631629), int32(69))
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(aE)+85)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(bh)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bh)+40)) = aE
	h9 = 13432292
	ia = *(*int32)(unsafe.Add(a, _consts[22]))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+112))
	*(*int32)(unsafe.Add(a, uint32(bh)+32)) = ib
	m.StepsLeft = b - 1
	ic = Fn4506(m, l, 8666170, 7)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, _consts[22]))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+344))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	m.StepsLeft = b - 1
	bj = Fn250(m, cj+32, ie, 1, base.B2i32(ig != 2), bi, bi)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aF = Fn4934(m, 88)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 279172874240
	*(*int64)(unsafe.Add(a, uint32(aF))) = 644245094401
	base.MemoryCopy(m, aF+16, int32(8631699), int32(65))
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(aF)+81)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(bj)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bj)+40)) = aF
	ij = 13432292
	ik = *(*int32)(unsafe.Add(a, _consts[22]))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+112))
	*(*int32)(unsafe.Add(a, uint32(bj)+32)) = il
	m.StepsLeft = b - 1
	im = Fn4506(m, l, 8646446, 7)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, _consts[22]))
	io = *(*int32)(unsafe.Add(a, uint32(in)+344))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	m.StepsLeft = b - 1
	bl = Fn250(m, ck+32, io, 1, base.B2i32(ip != 2), bk, bk)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn4934(m, 88)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 279172874240
	*(*int64)(unsafe.Add(a, uint32(aG))) = 644245094401
	base.MemoryCopy(m, aG+16, int32(8631494), int32(65))
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(aG)+81)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(bl)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bl)+40)) = aG
	is = 13432292
	it = *(*int32)(unsafe.Add(a, _consts[22]))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+112))
	*(*int32)(unsafe.Add(a, uint32(bl)+32)) = iu
	m.StepsLeft = b - 1
	iv = Fn4506(m, l, 8646975, 10)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, _consts[22]))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+344))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	m.StepsLeft = b - 1
	bn = Fn250(m, cl+32, ix, 1, base.B2i32(iy != 2), bm, bm)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aH = Fn4934(m, 88)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 292057776128
	*(*int64)(unsafe.Add(a, uint32(aH))) = 644245094401
	base.MemoryCopy(m, aH+16, int32(8631560), int32(68))
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(aH)+84)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(bn)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bn)+40)) = aH
	iB = 13432292
	iC = *(*int32)(unsafe.Add(a, _consts[22]))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+112))
	*(*int32)(unsafe.Add(a, uint32(bn)+32)) = iD
	m.StepsLeft = b - 1
	iE = Fn4506(m, l, 8543585, 12)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, _consts[22]))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+344))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	m.StepsLeft = b - 1
	bp = Fn250(m, cm+32, iG, 1, base.B2i32(iH != 2), bo, bo)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aI = Fn4934(m, 88)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 300647710720
	*(*int64)(unsafe.Add(a, uint32(aI))) = 644245094401
	base.MemoryCopy(m, aI+16, int32(8631423), int32(70))
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(aI)+86)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(bp)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(bp)+40)) = aI
	iK = 13432292
	iL = *(*int32)(unsafe.Add(a, _consts[22]))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+112))
	*(*int32)(unsafe.Add(a, uint32(bp)+32)) = iM
	m.StepsLeft = b - 1
	iN = Fn4506(m, l, 8709486, 14)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, _consts[22]))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+344))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	m.StepsLeft = b - 1
	br = Fn250(m, cn+32, iP, 1, base.B2i32(iQ != 2), bq, bq)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn4934(m, 96)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 309237645312
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 644245094401
	base.MemoryCopy(m, aJ+16, int32(8631765), int32(72))
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ)+88)) = uint8(co)
	*(*int32)(unsafe.Add(a, uint32(br)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(br)+40)) = aJ
	iT = *(*int32)(unsafe.Add(a, _consts[22]))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+112))
	*(*int32)(unsafe.Add(a, uint32(br)+32)) = iU
	*(*int32)(unsafe.Add(a, _consts[31])) = az
	*(*int32)(unsafe.Add(a, uint32(az)+252)) = 341
	*(*int32)(unsafe.Add(a, uint32(az)+240)) = 13341328
	base.MemoryFill(m, R, co, int32(332))
	iV = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	iW = m.T0[iV].(func(*base.Module, int32, int32, int32) int32)(m, 8665031, 12, 1)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 9446800
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10612644
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = iW
	cp = 0
	m.StepsLeft = b - 1
	f = Fn763(m, R, cp, cp)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 4
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = cq
	iZ = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aK = m.T0[iZ].(func(*base.Module, int32, int32, int32) int32)(m, 8829729, 6, cq)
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
	i1 = Fn787(m, f, aK, c+672, 1, 0, c+200)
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
	Fn17682(m, aK)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 2
	i5 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aL = m.T0[i5].(func(*base.Module, int32, int32, int32) int32)(m, 8829736, 7, 1)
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
	i7 = Fn787(m, f, aL, c+656, 1, 0, c+192)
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
	Fn17682(m, aL)
	a = m.M
	b = m.StepsLeft
q:
	ct = 4
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = ct
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = ct
	jb = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aM = m.T0[jb].(func(*base.Module, int32, int32, int32) int32)(m, 8829718, 10, 1)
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
	jd = Fn787(m, f, aM, c+640, 1, 0, c+184)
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
	Fn17682(m, aM)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(c)+632)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = 8
	jh = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aN = m.T0[jh].(func(*base.Module, int32, int32, int32) int32)(m, 8824020, 6, 1)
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
	jj = Fn787(m, f, aN, c+624, 1, 0, c+176)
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
	Fn17682(m, aN)
	a = m.M
	b = m.StepsLeft
s:
	cw = 4
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = cw
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = 16
	jn = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aO = m.T0[jn].(func(*base.Module, int32, int32, int32) int32)(m, 8827298, cw, 1)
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
	jp = Fn787(m, f, aO, c+608, 1, 0, c+168)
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
	Fn17682(m, aO)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 32
	jt = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aP = m.T0[jt].(func(*base.Module, int32, int32, int32) int32)(m, 8823995, 8, 1)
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
	jv = Fn787(m, f, aP, c+592, 1, 0, c+160)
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
	Fn17682(m, aP)
	a = m.M
	b = m.StepsLeft
u:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 64
	jz = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aQ = m.T0[jz].(func(*base.Module, int32, int32, int32) int32)(m, 8827303, 9, 1)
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
	jB = Fn787(m, f, aQ, c+568, 1, 0, c+152)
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
	Fn17682(m, aQ)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 128
	jF = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aR = m.T0[jF].(func(*base.Module, int32, int32, int32) int32)(m, 8816774, 6, 1)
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
	jH = Fn787(m, f, aR, c+544, 1, 0, c+144)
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
	Fn17682(m, aR)
	a = m.M
	b = m.StepsLeft
w:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = 256
	jL = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aS = m.T0[jL].(func(*base.Module, int32, int32, int32) int32)(m, 8804476, 6, 1)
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
	jN = Fn787(m, f, aS, c+520, 1, 0, c+136)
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
	Fn17682(m, aS)
	a = m.M
	b = m.StepsLeft
x:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = 512
	jR = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aT = m.T0[jR].(func(*base.Module, int32, int32, int32) int32)(m, 8824242, 7, 1)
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
	jT = Fn787(m, f, aT, c+456, 1, 0, c+128)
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
	Fn17682(m, aT)
	a = m.M
	b = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 1024
	jX = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aU = m.T0[jX].(func(*base.Module, int32, int32, int32) int32)(m, 8823658, 3, 1)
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
	jZ = Fn787(m, f, aU, c+432, 1, 0, c+120)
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
	Fn17682(m, aU)
	a = m.M
	b = m.StepsLeft
z:
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 2047
	j3 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aV = m.T0[j3].(func(*base.Module, int32, int32, int32) int32)(m, 8807375, 3, 1)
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
	j5 = Fn787(m, f, aV, c+408, 1, 0, c+112)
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
	Fn17682(m, aV)
	a = m.M
	b = m.StepsLeft
A:
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 4095
	j9 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aW = m.T0[j9].(func(*base.Module, int32, int32, int32) int32)(m, 8824356, 11, 1)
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
	kb = Fn787(m, f, aW, c+384, 1, 0, c+104)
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
	Fn17682(m, aW)
	a = m.M
	b = m.StepsLeft
B:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 4096
	kf = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aX = m.T0[kf].(func(*base.Module, int32, int32, int32) int32)(m, 8775261, 11, 1)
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
	kh = Fn787(m, f, aX, c+360, 1, 0, c+96)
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
	Fn17682(m, aX)
	a = m.M
	b = m.StepsLeft
C:
	m.StepsLeft = b - 1
	kl = Fn4506(m, f+44, 8542416, 8)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(kl)))
	km = *(*int32)(unsafe.Add(a, _consts[22]))
	kn = *(*int32)(unsafe.Add(a, uint32(km)+336))
	cI = 2
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	cJ = 0
	m.StepsLeft = b - 1
	U = Fn250(m, cH+32, kn, cI, base.B2i32(ko != cI), cJ, cJ)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, _consts[22]))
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
	aY = Fn4934(m, 120)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(aY))) = 644245094401
	base.MemoryCopy(m, aY+16, int32(8915515), int32(97))
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(aY)+113)) = uint8(cN)
	*(*int32)(unsafe.Add(a, uint32(U)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = aY
	kt = *(*int32)(unsafe.Add(a, _consts[22]))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+112))
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = ku
	*(*int32)(unsafe.Add(a, uint32(f)+252)) = 347
	*(*int32)(unsafe.Add(a, _consts[32])) = f
	cO = 13341432
	*(*int32)(unsafe.Add(a, uint32(f)+240)) = cO
	base.MemoryCopy(m, cO, int32(10612644), int32(96))
	*(*int32)(unsafe.Add(a, _consts[33])) = 348
	*(*int32)(unsafe.Add(a, _consts[34])) = 349
	*(*int32)(unsafe.Add(a, _consts[35])) = 350
	*(*int32)(unsafe.Add(a, _consts[36])) = 24
	*(*int32)(unsafe.Add(a, _consts[37])) = 351
	*(*int32)(unsafe.Add(a, _consts[38])) = 352
	*(*int32)(unsafe.Add(a, _consts[39])) = 353
	a4 = c + 692
	base.MemoryFill(m, a4, cN, int32(332))
	kv = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	kw = m.T0[kv].(func(*base.Module, int32, int32, int32) int32)(m, 8600093, 12, 1)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 9447376
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10612644
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = kw
	cP = 0
	m.StepsLeft = b - 1
	a5 = Fn763(m, a4, cP, cP)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kz = Fn4506(m, a5+44, 8542416, 8)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = *(*int32)(unsafe.Add(a, _consts[22]))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+336))
	cR = 2
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	cS = 0
	m.StepsLeft = b - 1
	V = Fn250(m, cQ+32, kB, cR, base.B2i32(kC != cR), cS, cS)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, _consts[22]))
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
	aZ = Fn4934(m, 120)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 644245094401
	cW = 16
	base.MemoryCopy(m, aZ+cW, int32(8915515), int32(97))
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ)+113)) = uint8(cX)
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(V)+64)) = aZ
	kH = *(*int32)(unsafe.Add(a, _consts[22]))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+112))
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = kI
	*(*int32)(unsafe.Add(a, _consts[40])) = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+252)) = 354
	cY = 13341536
	*(*int32)(unsafe.Add(a, uint32(a5)+240)) = cY
	base.MemoryCopy(m, cY, int32(10612644), int32(104))
	*(*int32)(unsafe.Add(a, _consts[41])) = 355
	*(*int32)(unsafe.Add(a, _consts[42])) = 356
	*(*int32)(unsafe.Add(a, _consts[43])) = 357
	*(*int32)(unsafe.Add(a, _consts[44])) = cW
	*(*int32)(unsafe.Add(a, _consts[45])) = 358
	*(*int32)(unsafe.Add(a, _consts[46])) = 359
	*(*int32)(unsafe.Add(a, _consts[47])) = 360
	*(*int32)(unsafe.Add(a, _consts[48])) = 361
	*(*int32)(unsafe.Add(a, _consts[49])) = 362
	*(*int32)(unsafe.Add(a, _consts[50])) = 363
	kJ = *(*int32)(unsafe.Add(a, _consts[51]))
	base.MemoryFill(m, a4, cX, int32(332))
	kK = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	kL = m.T0[kK].(func(*base.Module, int32, int32, int32) int32)(m, 8705947, 10, 1)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 9447696
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10612644
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = kL
	cZ = 0
	m.StepsLeft = b - 1
	h = Fn763(m, a4, cZ, cZ)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kJ
	m.StepsLeft = b - 1
	Fn765(m, h, 1, c+80)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 4
	c0 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = c0
	kP = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	a0 = m.T0[kP].(func(*base.Module, int32, int32, int32) int32)(m, 8815863, 18, c0)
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
	kR = Fn787(m, h, a0, c+672, 1, 0, c+72)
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
	Fn17682(m, a0)
	a = m.M
	b = m.StepsLeft
D:
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 2
	kV = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	a1 = m.T0[kV].(func(*base.Module, int32, int32, int32) int32)(m, 8815882, 16, 1)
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
	kX = Fn787(m, h, a1, c+656, 1, 0, c - -64)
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
	Fn17682(m, a1)
	a = m.M
	b = m.StepsLeft
E:
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 0
	m.StepsLeft = b - 1
	n = Fn4934(m, 24)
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
	k3 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = k3
	k4 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(k4)
	m.StepsLeft = b - 1
	y = Fn4934(m, 40)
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
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	*(*uint8)(unsafe.Add(a, uint32(y)+32)) = uint8(c4)
	eJ = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = eJ
	eK = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = eK
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = y
	py = *(*int64)(unsafe.Add(a, uint32(c)+408))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = py
	m.StepsLeft = b - 1
	k6 = Fn774(m, h, n, c+640, 513, c3, c+56)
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
	Fn17682(m, n)
	a = m.M
	b = m.StepsLeft
F:
	*(*int32)(unsafe.Add(a, uint32(c)+632)) = 0
	m.StepsLeft = b - 1
	o = Fn4934(m, 24)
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
	lc = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = lc
	ld = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(o)+19)) = ld
	m.StepsLeft = b - 1
	z = Fn4934(m, 40)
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
	lf = Fn774(m, h, o, c+624, 513, c6, c+48)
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
	Fn17682(m, o)
	a = m.M
	b = m.StepsLeft
G:
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = 0
	m.StepsLeft = b - 1
	p = Fn4934(m, 24)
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
	ll = int32(*(*uint16)(unsafe.Add(a, _consts[59])))
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(ll)
	lm = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	*(*uint8)(unsafe.Add(a, uint32(p)+18)) = uint8(lm)
	m.StepsLeft = b - 1
	A = Fn4934(m, 40)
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
	lo = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	*(*uint8)(unsafe.Add(a, uint32(A)+32)) = uint8(lo)
	pA = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = pA
	pB = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = pB
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = A
	pC = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = pC
	m.StepsLeft = b - 1
	lp = Fn774(m, h, p, c+608, 513, c8, c+40)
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
	Fn17682(m, p)
	a = m.M
	b = m.StepsLeft
H:
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 0
	m.StepsLeft = b - 1
	u = Fn4934(m, 32)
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
	W = Fn4934(m, 32)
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
	lw = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = lw
	pD = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = pD
	*(*int32)(unsafe.Add(a, uint32(c)+588)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = W
	pE = *(*int64)(unsafe.Add(a, uint32(c)+584))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = pE
	m.StepsLeft = b - 1
	lx = Fn774(m, h, u, c+592, 513, da, c+32)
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
	Fn17682(m, u)
	a = m.M
	b = m.StepsLeft
I:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 0
	m.StepsLeft = b - 1
	q = Fn4934(m, 32)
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
	lC = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(q)+23)) = lC
	pF = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = pF
	eL = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = eL
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eL
	m.StepsLeft = b - 1
	lD = Fn774(m, h, q, c+568, 513, dc, c+24)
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
	Fn17682(m, q)
	a = m.M
	b = m.StepsLeft
J:
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
	m.StepsLeft = b - 1
	k = Fn4934(m, 40)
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
	lI = int32(*(*uint16)(unsafe.Add(a, _consts[65])))
	*(*uint16)(unsafe.Add(a, uint32(k)+32)) = uint16(lI)
	pG = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = pG
	pH = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = pH
	eM = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = eM
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eM
	m.StepsLeft = b - 1
	lJ = Fn774(m, h, k, c+544, 513, de, c+16)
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
	Fn17682(m, k)
	a = m.M
	b = m.StepsLeft
K:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 0
	m.StepsLeft = b - 1
	r = Fn4934(m, 40)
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
	pI = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = pI
	pJ = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = pJ
	eN = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = eN
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eN
	m.StepsLeft = b - 1
	lO = Fn774(m, h, r, c+520, 513, dg, c+8)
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
	Fn17682(m, r)
	a = m.M
	b = m.StepsLeft
L:
	m.StepsLeft = b - 1
	lS = Fn4506(m, h+44, 8542416, 8)
	a = m.M
	b = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = *(*int32)(unsafe.Add(a, _consts[22]))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+336))
	dj = 2
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	dk = 0
	m.StepsLeft = b - 1
	X = Fn250(m, di+32, lU, dj, base.B2i32(lV != dj), dk, dk)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, _consts[22]))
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
	a2 = Fn4934(m, 120)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(a2))) = 644245094401
	base.MemoryCopy(m, a2+16, int32(8915515), int32(97))
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(a2)+113)) = uint8(do)
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = a2
	l2 = *(*int32)(unsafe.Add(a, _consts[22]))
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+252)) = 364
	*(*int32)(unsafe.Add(a, _consts[70])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+256)) = 365
	dp = 13341640
	*(*int32)(unsafe.Add(a, uint32(h)+240)) = dp
	base.MemoryCopy(m, dp, int32(10612644), int32(100))
	*(*int32)(unsafe.Add(a, _consts[71])) = 366
	*(*int32)(unsafe.Add(a, _consts[72])) = 367
	*(*int32)(unsafe.Add(a, _consts[73])) = 368
	*(*int32)(unsafe.Add(a, _consts[74])) = 32
	*(*int32)(unsafe.Add(a, _consts[75])) = 369
	*(*int32)(unsafe.Add(a, _consts[76])) = 370
	*(*int32)(unsafe.Add(a, _consts[77])) = 371
	*(*int32)(unsafe.Add(a, _consts[78])) = 372
	*(*int32)(unsafe.Add(a, _consts[79])) = 373
	*(*int32)(unsafe.Add(a, _consts[80])) = 374
	l4 = *(*int32)(unsafe.Add(a, _consts[81]))
	g = c + 692
	base.MemoryFill(m, g, do, int32(332))
	l5 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	l6 = m.T0[l5].(func(*base.Module, int32, int32, int32) int32)(m, 8523728, 9, 1)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10612644
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = l6
	m.StepsLeft = b - 1
	dq = Fn763(m, g, l4, 8192)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = dq
	base.MemoryFill(m, g, int32(0), int32(332))
	l9 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	ma = m.T0[l9].(func(*base.Module, int32, int32, int32) int32)(m, 8523547, 15, 1)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10612644
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = ma
	m.StepsLeft = b - 1
	mc = Fn763(m, g, dq, 8192)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = mc
	me = *(*int32)(unsafe.Add(a, _consts[82]))
	base.MemoryFill(m, g, int32(0), int32(332))
	mf = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	mg = m.T0[mf].(func(*base.Module, int32, int32, int32) int32)(m, 8523803, 14, 1)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10612644
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = mg
	m.StepsLeft = b - 1
	mi = Fn763(m, g, me, 8192)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = mi
	mk = *(*int32)(unsafe.Add(a, _consts[85]))
	base.MemoryFill(m, g, int32(0), int32(332))
	ml = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	mm = m.T0[ml].(func(*base.Module, int32, int32, int32) int32)(m, 8557355, 13, 1)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10612644
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = mm
	m.StepsLeft = b - 1
	dr = Fn763(m, g, mk, 8192)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = dr
	base.MemoryFill(m, g, int32(0), int32(332))
	mp = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	mq = m.T0[mp].(func(*base.Module, int32, int32, int32) int32)(m, 8557369, 28, 1)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10612644
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = mq
	m.StepsLeft = b - 1
	ms = Fn763(m, g, dr, 8192)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = ms
	mu = *(*int32)(unsafe.Add(a, _consts[86]))
	base.MemoryFill(m, g, int32(0), int32(332))
	mv = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	mw = m.T0[mv].(func(*base.Module, int32, int32, int32) int32)(m, 8556918, 29, 1)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10612644
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = mw
	m.StepsLeft = b - 1
	my = Fn763(m, g, mu, 8192)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = my
	mA = *(*int32)(unsafe.Add(a, _consts[86]))
	base.MemoryFill(m, g, int32(0), int32(332))
	mB = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	mC = m.T0[mB].(func(*base.Module, int32, int32, int32) int32)(m, 8557301, 28, 1)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10612644
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = mC
	m.StepsLeft = b - 1
	mE = Fn763(m, g, mA, 8192)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = mE
	mG = *(*int32)(unsafe.Add(a, _consts[86]))
	base.MemoryFill(m, g, int32(0), int32(332))
	mH = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	mI = m.T0[mH].(func(*base.Module, int32, int32, int32) int32)(m, 8557229, 36, 1)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10612644
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = mI
	m.StepsLeft = b - 1
	mK = Fn763(m, g, mG, 8192)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = mK
	mM = *(*int32)(unsafe.Add(a, _consts[86]))
	base.MemoryFill(m, g, int32(0), int32(332))
	mN = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	mO = m.T0[mN].(func(*base.Module, int32, int32, int32) int32)(m, 8557266, 34, 1)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 10612644
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = mO
	m.StepsLeft = b - 1
	mQ = Fn763(m, g, mM, 8192)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = mQ
	m.StepsLeft = b - 1
	mS = Fn403(m, 8804758, 9, 8799895, 1, l1)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mU = Fn403(m, 8818850, 11, 8784186, 1, l1)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mW = Fn403(m, 8885203, 12, 8801439, 1, l1)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mY = Fn403(m, 8823111, 21, 8799909, 1, l1)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m0 = Fn403(m, 8875748, 11, 8802227, 1, l1)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m2 = Fn403(m, 8888085, 11, 8784169, 1, l1)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m4 = Fn403(m, 8860150, 12, 8802227, 1, l1)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m6 = Fn403(m, 8871816, 12, 8802244, 1, l1)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ds = Fn403(m, 8884430, 12, 8780026, 5, l1)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m9 = Fn403(m, 8875760, 12, 8802244, 1, l1)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nb = Fn403(m, 8848954, 12, 8799895, 1, l1)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nd = Fn403(m, 8823089, 21, 8799865, 1, l1)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nf = Fn403(m, 8791622, 8, 8802244, 1, l1)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nh = Fn403(m, 8825471, 8, 8799895, 1, l1)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dt = Fn401(m, 8800239, 22, 0, 5, l1)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	du = Fn401(m, 8812351, 19, 1, 5, l1)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dv = Fn401(m, 8818578, 19, 2, 5, l1)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	nm = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	nn = Fn4506(m, nm, 8666318, 8)
	a = m.M
	b = m.StepsLeft
	dw = *(*int32)(unsafe.Add(a, uint32(nn)))
	no = *(*int32)(unsafe.Add(a, _consts[22]))
	np = *(*int32)(unsafe.Add(a, uint32(no)+336))
	dx = 2
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	dy = 0
	m.StepsLeft = b - 1
	Y = Fn250(m, dw+32, np, dx, base.B2i32(nq != dx), dy, dy)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, _consts[22]))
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
	v = Fn4934(m, 56)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(v))) = 644245094401
	base.MemoryCopy(m, v+16, int32(8750752), int32(39))
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+55)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(Y)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = v
	nv = 13432292
	nw = *(*int32)(unsafe.Add(a, _consts[22]))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+112))
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = nx
	ny = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	nz = Fn4506(m, ny, 8666316, 10)
	a = m.M
	b = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, uint32(nz)))
	nA = *(*int32)(unsafe.Add(a, _consts[22]))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+336))
	dD = 2
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	m.StepsLeft = b - 1
	Z = Fn250(m, dC+32, nB, dD, base.B2i32(nC != dD), bs, bs)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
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
	nJ = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	nK = Fn4506(m, nJ, 8651232, 12)
	a = m.M
	b = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(nK)))
	nL = *(*int32)(unsafe.Add(a, _consts[22]))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+336))
	dI = 2
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	dJ = 0
	m.StepsLeft = b - 1
	aa = Fn250(m, dH+32, nM, dI, base.B2i32(nN != dI), dJ, dJ)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, _consts[22]))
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
	j = Fn4934(m, 48)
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
	pK = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = pK
	pL = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = pL
	pM = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = pM
	nS = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(j)+39)) = nS
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(aa)+72)) = 262
	nT = 13432292
	nU = *(*int32)(unsafe.Add(a, _consts[22]))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+112))
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = nV
	nW = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	nX = Fn4506(m, nW, 8448103, 11)
	a = m.M
	b = m.StepsLeft
	dN = *(*int32)(unsafe.Add(a, uint32(nX)))
	nY = *(*int32)(unsafe.Add(a, _consts[22]))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+336))
	dO = 2
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	m.StepsLeft = b - 1
	ab = Fn250(m, dN+32, nZ, dO, base.B2i32(n0 != dO), bu, bu)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	ac = Fn250(m, ds+24, n7, 2, base.B2i32(n8&-256 != 2147483392), dS, dS)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, _consts[22]))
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
	a3 = Fn4934(m, 88)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 283467841536
	*(*int64)(unsafe.Add(a, uint32(a3))) = 644245094401
	base.MemoryCopy(m, a3+16, int32(8782157), int32(66))
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(a3)+82)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(ac)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = a3
	dW = *(*int32)(unsafe.Add(a, _consts[22]))
	od = *(*int32)(unsafe.Add(a, uint32(dW)+112))
	*(*int32)(unsafe.Add(a, uint32(ac)+56)) = od
	oe = *(*int32)(unsafe.Add(a, uint32(dW)+336))
	of = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	m.StepsLeft = b - 1
	ad = Fn250(m, dt+24, oe, 2, base.B2i32(of&-256 != 2147483392), bv, bv)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, _consts[22]))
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
	i = Fn4934(m, 80)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 249108103168
	*(*int64)(unsafe.Add(a, uint32(i))) = 644245094401
	base.MemoryCopy(m, i+16, int32(8885511), int32(58))
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+74)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(ad)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = i
	d0 = *(*int32)(unsafe.Add(a, _consts[22]))
	ok = *(*int32)(unsafe.Add(a, uint32(d0)+112))
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(d0)+336))
	om = *(*int32)(unsafe.Add(a, uint32(du)+12))
	m.StepsLeft = b - 1
	ae = Fn250(m, du+24, ol, 2, base.B2i32(om&-256 != 2147483392), bw, bw)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	af = Fn250(m, dv+24, ot, 2, base.B2i32(ou&-256 != 2147483392), d4, d4)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[22]))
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
	oC = *(*int32)(unsafe.Add(a, _consts[85]))
	a8 = d + 100
	base.MemoryFill(m, a8, int32(0), int32(332))
	oD = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	oE = m.T0[oD].(func(*base.Module, int32, int32, int32) int32)(m, 8557415, 18, 1)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+420)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = 10612644
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = oE
	m.StepsLeft = b - 1
	oG = Fn763(m, a8, oC, 8192)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = oG
	oI = 13341148
	base.MemoryCopy(m, oI, int32(10612644), int32(104))
	*(*int32)(unsafe.Add(a, _consts[98])) = 321
	*(*int32)(unsafe.Add(a, _consts[99])) = 322
	*(*int32)(unsafe.Add(a, _consts[100])) = 16
	base.MemoryFill(m, a8, int32(0), int32(332))
	oJ = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	oK = m.T0[oJ].(func(*base.Module, int32, int32, int32) int32)(m, 8565978, 13, 1)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+420)) = 9417616
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = 10612644
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = oK
	m.StepsLeft = b - 1
	ag = Fn763(m, a8, 0, 73760)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
	m.StepsLeft = b - 1
	s = Fn4934(m, 24)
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
	oO = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(s)+19)) = oO
	oP = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = oP
	eO = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = eO
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eO
	m.StepsLeft = b - 1
	oQ = Fn774(m, ag, s, d+80, 129, d8, d+16)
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
	Fn17682(m, s)
	a = m.M
	b = m.StepsLeft
M:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 0
	m.StepsLeft = b - 1
	t = Fn4934(m, 32)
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
	oV = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(t)+23)) = oV
	pN = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = pN
	eP = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = eP
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eP
	m.StepsLeft = b - 1
	oW = Fn774(m, ag, t, d+56, 129, ea, d+8)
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
	Fn17682(m, t)
	a = m.M
	b = m.StepsLeft
N:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	m.StepsLeft = b - 1
	w = Fn4934(m, 32)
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
	o1 = Fn774(m, ag, w, d+32, 129, ec, d)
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
	Fn17682(m, w)
	a = m.M
	b = m.StepsLeft
O:
	*(*int32)(unsafe.Add(a, _consts[105])) = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+252)) = 323
	*(*int32)(unsafe.Add(a, uint32(ag)+240)) = 13341148
	m.G0 = d + 432
	ee = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = ee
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
func Fn2098(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var oS, Fx, bl, bG, Fy, Fz, aV, FA, hB, oT, oU, FB, oV, oW, FC, FD int32
	var oX, oY, f, av, l, aw, e, r, d, s, c, ax, G, p, g, t int32
	var h, u, j, ag, k, ah, n, Q, o, ai, i, ay, F, az, aj, aA int32
	var aJ, aB, P, aC, A, aD, q, aE, ak, aF, aK, aG, ap, aH, aL, aI int32
	var FE, FF, FG, FH, hC, oZ, o0, o1, FI, hD, o2, o3, o4, FJ, hE, hF int32
	var o5, o6, o7, FK, hG, hH, hI, o8, o9, pa, FL, hJ, pb, FM, d2, cm int32
	var cn, bm, pc, FN, fr, pd, FO, FP, pe, pf, pg, FQ, ph, FR, FS, pi int32
	var hK, hL, pj, FT, pk, pl, hM, pm, FU, fs, d3, d4, bn, FV, FW, pn int32
	var FX, po, FY, FZ, F0, pp, bH, bo, cX, hN, pq, pr, ps, F1, hO, pt int32
	var pu, pv, pw, F2, hP, px, py, pz, pA, F3, hQ, pB, pC, F4, d5, d6 int32
	var cY, pD, F5, F6, F7, F8, pE, d7, cZ, ft, hR, pF, pG, pH, F9, hS int32
	var pI, pJ, Ga, fu, fv, d8, hT, Gb, Gc, Gd, Ge, fw, pK, hU, hV, d9 int32
	var c0, hW, fx, pL, pM, pN, Gf, hX, pO, pP, Gg, hY, hZ, h0, ea, pQ int32
	var pR, Gh, Gi, Gj, pS, pT, pU, pV, Gk, h1, pW, pX, pY, pZ, Gl, h2 int32
	var p0, p1, Gm, eb, ec, c1, p2, p3, p4, h3, h4, fy, h5, Gn, Go, p5 int32
	var h6, h7, h8, h9, b2, c2, ed, ee, Gp, p6, Gq, ia, ib, ic, ef, id int32
	var p7, ie, p8, Gr, ig, c3, ih, p9, qa, qb, Gs, ii, ij, qc, qd, qe int32
	var Gt, ik, il, qf, qg, qh, Gu, im, qi, Gv, co, cp, cq, eg, qj, Gw int32
	var fz, qk, ql, qm, qn, fA, eh, c4, fB, in, io, bI, Gx, Gy, qo, qp int32
	var Gz, ip, fC, fD, c5, qq, qr, qs, qt, qu, qv, qw, GA, qx, iq, qy int32
	var qz, qA, ir, qB, qC, is, it, c6, ei, qD, fE, fF, qE, GB, qF, iu int32
	var iv, iw, qG, ix, GC, GD, qH, qI, qJ, GE, qK, qL, iy, iz, qM, qN int32
	var qO, GF, iA, iB, qP, qQ, qR, GG, iC, iD, qS, qT, qU, GH, iE, qV int32
	var GI, ej, c7, b3, c8, aW, GJ, GK, qW, cr, iF, GL, GM, c9, da, GN int32
	var iG, iH, qX, qY, qZ, iI, q0, q1, q2, q3, q4, iJ, aM, GO, q5, GP int32
	var q6, GQ, q7, GR, q8, GS, q9, GT, ra, GU, rb, GV, rc, GW, rd, GX int32
	var re, GY, rf, GZ, rg, G1, rh, G2, ri, G3, rj, G4, iK, rk, rl, rm int32
	var fG, fH, rn, iL, db, ro, rp, rq, rr, aq, rs, rt, ru, G5, rv, G6 int32
	var rw, G7, rx, G8, ry, G9, rz, Ha, rA, Hb, rB, Hc, rC, Hd, rD, He int32
	var rE, Hf, rF, Hg, rG, Hh, rH, Hi, rI, Hj, rJ, rK, Hk, fI, iM, rL int32
	var rM, fJ, iN, ek, iO, iP, rN, rO, rP, iQ, rQ, rR, rS, iR, rT, rU int32
	var Hl, iS, rV, rW, rX, rY, iT, iU, rZ, dc, r0, r1, Hm, r2, Hn, r3 int32
	var Ho, r4, Hp, iV, r5, r6, r7, el, iW, r8, Hq, r9, sa, iX, sb, sc int32
	var sd, iY, se, sf, Hr, iZ, sg, sh, si, sj, i0, i1, sk, dd, sl, sm int32
	var Hs, sn, Ht, so, Hu, sp, Hv, i2, sq, sr, ss, i3, i4, st, Hw, Hx int32
	var su, sv, sw, i5, i6, sx, sy, sz, Hy, sA, Hz, sB, HA, sC, sD, sE int32
	var sF, sG, sH, sI, sJ, i7, i8, cs, i9, ja, sK, sL, jb, sM, HB, sN int32
	var HC, jc, jd, sO, de, HD, fK, fL, HE, sP, HF, HG, sQ, je, df, v int32
	var dg, sR, fM, HH, b4, sS, HI, HJ, HK, sT, HL, HM, sU, HN, sV, HO int32
	var HP, HQ, sW, HR, HS, jf, jg, sX, HT, jh, sY, HU, HV, sZ, s0, s1 int32
	var aX, HW, HX, HY, HZ, H0, H1, H2, H3, H4, H5, H6, H7, H8, H9, ji int32
	var jj, s2, s3, s4, jk, ar, aY, jl, jm, jn, Ia, s5, fN, s6, em, s7 int32
	var jo, bJ, s8, aO, fO, s9, ta, tb, tc, td, te, tf, tg, th, ti, tj int32
	var tk, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz int32
	var tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, Ib, fP int32
	var fQ, tO, jp, tP, tQ, Ic, tR, fR, tS, tT, Id, Ie, fS, tU, jq, tV int32
	var tW, If, bc, dh, fT, fU, fV, fW, tX, tY, Ig, jr, tZ, t0, en, t1 int32
	var t2, js, fX, t3, jt, ct, eo, fY, t4, fZ, t5, Ih, Ii, ju, jv, jw int32
	var jx, jy, t6, ep, t7, t8, di, jz, t9, Ij, ua, cu, f0, ub, Ik, Il int32
	var bK, jA, eq, uc, ud, jB, ue, jC, Im, uf, ug, uh, jD, ui, jE, jF int32
	var uj, jG, jH, uk, In, jI, Io, Ip, Iq, ul, al, Ir, um, jJ, jK, jL int32
	var jM, jN, dj, bL, Is, jO, un, It, uo, jP, er, f1, es, f2, bM, up int32
	var uq, jQ, jR, jS, jT, Iu, ur, us, ut, jU, jV, uu, uv, b5, b6, b7 int32
	var bk, bd, uw, jW, ux, uy, uz, f3, jX, jY, f4, uA, uB, Iv, uC, uD int32
	var jZ, j0, j1, uE, uF, uG, j2, Iw, uH, uI, Ix, uJ, f5, j3, j4, f6 int32
	var uK, uL, Iy, uM, uN, j5, uO, uP, uQ, uR, j6, uS, uT, f7, j7, j8 int32
	var f8, uU, uV, Iz, uW, uX, j9, uY, uZ, u0, u1, u2, u3, u4, u5, u6 int32
	var u7, u8, ka, kb, kc, kd, dk, dl, ke, kf, u9, va, vb, f9, dm, vc int32
	var vd, ve, vf, vg, kg, kh, ki, kj, kk, kl, dn, do, dp, dq, IA, IB int32
	var vh, dr, w, vi, ds, vj, ga, IC, b8, vk, ID, IE, IF, vl, IG, IH int32
	var vm, II, vn, IJ, IK, IL, vo, IM, IN, km, vp, kn, vq, IO, ko, vr int32
	var IP, IQ, vs, vt, vu, IR, aZ, a0, IS, IT, IU, IV, IW, IX, IY, IZ int32
	var I0, I1, I2, I3, I4, I5, kp, kq, vv, vw, vx, kr, aP, as, a1, ks int32
	var kt, ku, I6, vy, gb, vz, et, vA, kv, bN, vB, aQ, gc, vC, vD, vE int32
	var vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, vR, vS, vT, vU int32
	var vV, vW, vX, vY, vZ, v0, v1, v2, v3, gd, v4, v5, v6, v7, v8, v9 int32
	var wa, wb, wc, wd, we, wf, I7, ge, gf, wg, kw, wh, wi, I8, wj, gg int32
	var wk, wl, I9, Ja, kx, ky, wm, kz, wn, wo, Jb, be, dt, gh, gi, gj int32
	var gk, wp, wq, Jc, kA, wr, ws, eu, wt, wu, kB, gl, wv, kC, cv, ev int32
	var gm, ww, gn, wx, Jd, Je, kD, kE, kF, kG, kH, wy, ew, wz, wA, du int32
	var kI, wB, Jf, wC, cw, gp, wD, Jg, Jh, bO, kJ, ex, wE, wF, kK, wG int32
	var kL, Ji, wH, wI, wJ, kM, wK, kN, kO, wL, kP, kQ, wM, Jj, kR, Jk int32
	var Jl, Jm, wN, am, Jn, Jo, Jp, ey, b9, wO, dv, x, wP, dw, wQ, gq int32
	var Jq, ca, wR, Jr, Js, Jt, wS, Ju, Jv, wT, Jw, wU, Jx, Jy, Jz, wV int32
	var JA, JB, kS, wW, kT, wX, JC, kU, wY, JD, JE, wZ, w0, w1, JF, a2 int32
	var a3, JG, JH, JI, JJ, JK, JL, JM, JN, JO, JP, JQ, JR, JS, JT, kV int32
	var kW, w2, w3, w4, kX, aR, at, a4, kY, kZ, k0, JU, w5, gr, w6, ez int32
	var w7, k1, bP, w8, aS, gs, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi int32
	var xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, xt, xu, xv, xw, xx, xy int32
	var xz, xA, gt, xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM, JV int32
	var gu, gv, xN, k2, xO, xP, JW, xQ, gw, xR, xS, JX, JY, k3, k4, xT int32
	var k5, xU, xV, JZ, bf, dx, gx, gy, gz, gA, xW, xX, J0, k6, xY, xZ int32
	var eA, x0, x1, k7, gB, x2, k8, cx, eB, gC, x3, gD, x4, J1, J2, k9 int32
	var la, lb, lc, ld, x5, eC, x6, x7, dy, le, x8, J3, x9, cy, gE, ya int32
	var J4, J5, bQ, lf, eD, yb, yc, lg, yd, lh, J6, ye, yf, yg, li, yh int32
	var lj, lk, yi, ll, lm, yj, J7, ln, J8, J9, Ka, yk, an, Kb, yl, ym int32
	var yn, yo, yp, R, bR, cz, eE, S, cA, eF, bS, cb, bT, a5, bU, cB int32
	var cC, cD, cE, cF, bV, cG, cH, cI, cJ, a6, bg, yq, gF, lo, gG, yr int32
	var ys, Kc, yt, gH, Kd, Ke, cK, yu, yv, yw, yx, Kf, Kg, Kh, T, eG int32
	var dz, lp, Ki, Kj, cc, lq, yy, yz, yA, eH, bp, bW, dA, Kk, yB, eI int32
	var Kl, yC, lr, yD, yE, eJ, dB, bh, ls, Km, Kn, lt, cL, yF, gI, yG int32
	var yH, yI, lu, lv, yJ, lw, gJ, Ko, yK, yL, gK, yM, yN, yO, lx, Kp int32
	var yP, yQ, yR, yS, yT, yU, dC, ly, eK, eL, Kq, yV, lz, Kr, lA, gL int32
	var bX, yW, eM, cM, cN, eN, yX, aT, Ks, lB, lC, lD, lE, yY, yZ, y0 int32
	var y1, gM, y2, gN, Kt, eO, y3, y4, lF, bq, br, y5, Ku, y6, Kv, y7 int32
	var Kw, y8, Kx, y9, Ky, za, Kz, zb, KA, zc, KB, lG, zd, ze, zf, eP int32
	var zg, zh, gO, KC, eQ, zi, lH, zj, bs, bt, zk, KD, zl, KE, zm, KF int32
	var zn, KG, zo, KH, zp, KI, zq, KJ, zr, KK, lI, zs, zt, gP, lJ, lK int32
	var lL, zu, KL, lM, zv, zw, zx, zy, lN, zz, bu, bv, zA, KM, zB, KN int32
	var zC, KO, zD, KP, zE, KQ, zF, KR, zG, KS, zH, KT, lO, zI, zJ, lP int32
	var gQ, zK, gR, KU, eR, zL, zM, lQ, bw, bx, zN, KV, zO, KW, zP, KX int32
	var zQ, KY, zR, KZ, zS, K0, zT, K1, zU, K2, lR, zV, zW, eS, cd, ce int32
	var by, gS, zX, zY, zZ, z0, eT, eU, z1, K3, lS, K4, z2, K5, z3, z4 int32
	var z5, z6, lT, lU, lV, a7, a8, z7, K6, z8, K7, lW, K8, z9, K9, Aa int32
	var La, Ab, Lb, Ac, Lc, Ad, Ld, Ae, Le, Af, Lf, Ag, Lg, Ah, Lh, lX int32
	var Ai, Aj, lY, gT, cO, gU, Li, Ak, Al, gV, Am, lZ, l2, Lj, An, Lk int32
	var l3, Ll, Ao, eV, Ap, gW, Aq, Lm, Ar, Ln, Lo, bz, bY, bZ, bA, gX int32
	var l4, gY, l5, As, At, Au, Av, Aw, Ax, Ay, Az, AA, Lp, Lq, l6, AB int32
	var Lr, AC, AD, AE, l7, l8, l9, ma, Ls, AF, AG, AH, mb, mc, AI, AJ int32
	var eW, dD, eX, dE, md, bB, AK, me, AL, AM, AN, AO, AP, AQ, mf, mg int32
	var mh, mi, Lt, AR, AS, AT, mj, mk, AU, AV, AW, AX, AY, AZ, A0, ml int32
	var Lu, Lv, A1, eY, eZ, A2, A3, A4, A5, gZ, g0, g1, g2, A6, A7, Lw int32
	var A8, mm, mn, dF, e0, bC, dG, g3, cf, mo, mp, mq, mr, ms, A9, Ba int32
	var Bb, Bc, Bd, mt, Be, Bf, Bg, Bh, Lx, mu, mv, mw, mx, Bi, Bj, Ly int32
	var Bk, Bl, my, Bm, Bn, Bo, mz, Lz, LA, Bp, Bq, Br, Bs, Bt, Bu, Bv int32
	var dH, e1, e2, g4, aU, e3, g5, e4, e5, e6, e7, e8, mA, mB, mC, mD int32
	var mE, e9, mF, mG, mH, mI, mJ, Bw, LB, Bx, By, Bz, mK, mL, mM, mN int32
	var LC, BA, BB, BC, mO, mP, BD, BE, fa, dI, fb, dJ, mQ, bD, BF, mR int32
	var LD, BG, BH, BI, BJ, BK, BL, mS, mT, mU, mV, LE, BM, BN, BO, mW int32
	var mX, BP, BQ, BR, BS, BT, BU, BV, mY, LF, LG, LH, mZ, m0, BW, m1 int32
	var BX, g6, BY, BZ, B0, B1, LI, B2, m2, m3, dK, fc, cg, dL, g7, ch int32
	var m4, m5, m6, m7, m8, B3, B4, B5, B6, B7, m9, B8, B9, Ca, Cb, na int32
	var nb, nc, nd, Cc, Cd, LJ, Ce, Cf, ne, Cg, Ch, Ci, nf, LK, LL, Cj int32
	var Ck, Cl, Cm, Cn, dM, fd, fe, ff, ao, fg, fh, cP, dN, fi, dO, fj int32
	var g8, g9, ha, hb, hc, fk, hd, he, hf, hg, Co, Cp, Cq, Cr, Cs, Ct int32
	var Cu, Cv, Cw, Cx, Cy, Cz, ng, CA, fl, LM, LN, LO, nh, LP, LQ, CB int32
	var LR, ni, CC, nj, CD, CE, nk, CF, nl, cQ, CG, CH, nm, nn, LS, no int32
	var CI, CJ, CK, CL, CM, np, bE, CN, bF, LT, CO, LU, CP, LV, CQ, LW int32
	var CR, LX, CS, LY, CT, LZ, CU, L0, nq, CV, CW, nr, CX, L2, CY, ns int32
	var nt, nu, nv, hh, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH int32
	var nI, nJ, nK, nL, nM, L3, L4, nN, nO, nP, CZ, C0, C1, C2, C3, C4 int32
	var C5, C6, C7, nQ, dP, dQ, nR, hi, hj, ci, hk, C8, nS, L5, hl, nT int32
	var L6, hm, L7, L8, Ma, Mb, C9, nU, Da, nV, Db, Dc, hn, cj, cR, ho int32
	var Mc, nW, nX, nY, Dd, nZ, Md, cS, De, Me, Mf, Mg, Mh, Df, n0, n1 int32
	var hp, ck, cT, hq, Mi, n2, n3, n4, Dg, n5, Mj, cU, Dh, Mk, Ml, Mm int32
	var Mn, Di, n6, n7, b0, cl, dR, fm, Dj, n8, Dk, Dl, Dm, Mo, n9, Dn int32
	var Mp, oa, hr, hs, ht, Mq, Mr, Ms, Do, Dp, Dq, Dr, Ds, ob, Dt, oc int32
	var Du, Dv, a9, bb, od, b1, dS, cV, Mt, oe, Dw, Dx, Dy, Mu, of, og int32
	var Dz, DA, DB, Mv, oh, oi, DC, DD, DE, Mw, oj, DF, Mx, dT, fn, dU int32
	var dV, My, Mz, DG, ok, ol, om, on, DH, DI, DJ, DK, DL, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, y, H, D, L, N, z, E int32
	var O, B, I, C, J, K, MA, DM, MB, MC, MD, ME, fo, dW, MF, ba int32
	var MG, MH, MI, DN, MJ, cW, oo, MK, ML, dX, dY, MM, op, oq, DO, DP int32
	var DQ, or, DR, DS, DT, DU, DV, os, aN, MN, DW, MO, DX, MP, DY, MQ int32
	var DZ, MR, D0, MS, D1, MT, D2, MU, D3, MV, D4, MW, D5, MX, D6, MY int32
	var D7, MZ, D8, M0, D9, M1, Ea, M2, ot, Eb, Ec, Ed, hu, hv, Ee, ou int32
	var dZ, Ef, Eg, Eh, Ei, au, Ej, Ek, El, M3, Em, M4, En, M5, Eo, M6 int32
	var Ep, M7, Eq, M8, Er, M9, Es, Na, Et, Nb, Eu, Nc, Ev, Nd, Ew, Ne int32
	var Ex, Nf, Ey, Ng, Ez, Nh, EA, EB, Ni, hw, ov, EC, ED, hx, ow, fp int32
	var ox, oy, EE, EF, EG, oz, EH, EI, EJ, oA, EK, EL, Nj, oB, EM, EN int32
	var EO, EP, oC, oD, EQ, d0, ER, ES, Nk, ET, Nl, EU, Nm, EV, Nn, oE int32
	var EW, EX, EY, fq, oF, EZ, No, E0, E1, oG, E2, E3, E4, oH, E5, E6 int32
	var Np, oI, E7, E8, E9, Fa, oJ, oK, Fb, d1, Fc, Fd, Nq, Fe, Nr, Ff int32
	var Ns, Fg, Nt, oL, Fh, Fi, Fj, oM, oN, Fk, Nu, Nv, Fl, Fm, Fn, oO int32
	var oP, Nw, Nx, Fo, oQ, Fp, Fq, Fr, Fs, oR, Ft, Fu, Fv, Fw, bi, bj int32
	var hy, hz, hA int64
	oS = 0
	Fx = m.G0
	bl = Fx - 16
	m.G0 = bl
	bG = -2
	if l0 == oS {
		bi = bl
		bj = bG
		goto j
	}
	Fy = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Fy == 0 {
		bi = bl
		bj = bG
		goto j
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Fz == 0 {
		bi = bl
		bj = bG
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aV == 0 {
		bi = bl
		bj = bG
		goto j
	}
	FA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if FA != l0 {
		bi = bl
		bj = bG
		goto j
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if 31 < uint32(hB-16180) {
		bi = bl
		bj = bG
		goto j
	}
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if oT == 0 {
		bi = bl
		bj = bG
		goto j
	}
	oU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if oU == 0 {
		goto a0
	}
a1:
	if hB == 16191 {
		goto a2
	}
	oW = hB
a3:
	FC = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	FD = *(*int32)(unsafe.Add(a, uint32(aV)+68))
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = l0
	aw = l1
	r = FC
	s = oU
	ax = aV
	p = oW
	t = oX
	u = FD
	ag = oY
	ah = oT
	Q = oS
	ai = oY
	ay = bl
	az = aV + 124
	aA = aV + 1340
	aB = bG
	aC = aV + 764
	aD = aV + 120
	aE = oX
	aF = aV + 96
	aG = l1 - 5
	aH = aV + 100
	aI = aV + 122
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch G - 16180 {
	case 0:
		goto a4
	case 1:
		goto a5
	case 2:
		goto a6
	case 3:
		goto a7
	case 4:
		goto a8
	case 5:
		nQ = e
		dP = d
		dQ = g
		nR = h
		goto K
	case 6:
		hn = e
		cj = d
		cR = g
		ho = h
		goto L
	case 7:
		hp = e
		ck = d
		cT = g
		hq = h
		goto M
	case 8:
		b0 = e
		cl = d
		dR = g
		fm = h
		goto N
	case 9:
		goto a9
	case 10:
		h3 = e
		h4 = d
		fy = g
		h5 = h
		goto O
	case 11:
		h6 = e
		h7 = d
		h8 = g
		h9 = h
		goto P
	case 12:
		b2 = e
		c2 = d
		ed = g
		ee = h
		goto Q
	case 13:
		goto ba
	case 14:
		qk = e
		ql = d
		qm = g
		qn = h
		goto R
	case 15:
		fA = e
		eh = d
		c4 = g
		fB = h
		goto S
	case 16:
		goto bb
	case 17:
		goto bc
	case 18:
		goto bd
	case 19:
		yl = e
		ym = d
		yn = g
		yo = h
		yp = n
		goto T
	case 20:
		R = f
		bR = l
		cz = e
		eE = d
		S = c
		cA = g
		eF = h
		bS = j
		cb = k
		bT = n
		a5 = o
		bU = i
		cB = F
		cC = aj
		cD = aJ
		cE = P
		cF = A
		bV = q
		cG = ak
		cH = aK
		cI = ap
		cJ = aL
		goto U
	case 21:
		goto be
	case 22:
		dH = f
		e1 = l
		e2 = e
		g4 = d
		aU = c
		e3 = g
		g5 = h
		e4 = j
		e5 = k
		e6 = n
		e7 = o
		e8 = i
		mA = F
		mB = aj
		mC = aJ
		mD = P
		mE = A
		e9 = q
		mF = ak
		mG = aK
		mH = ap
		mI = aL
		goto V
	case 23:
		goto bf
	case 24:
		dM = f
		fd = l
		fe = e
		ff = d
		ao = c
		fg = g
		fh = h
		cP = j
		dN = k
		fi = n
		dO = o
		fj = i
		g8 = F
		g9 = aj
		ha = aJ
		hb = P
		hc = A
		fk = q
		hd = ak
		he = aK
		hf = ap
		hg = aL
		goto W
	case 25:
		goto bg
	case 26:
		goto bh
	case 27:
		goto bi
	case 28:
		DH = e
		DI = d
		DJ = g
		DK = h
		DL = o
		goto X
	case 29:
		y = f
		H = l
		D = -3
		L = e
		N = d
		z = c
		E = g
		O = h
		B = j
		I = k
		C = o
		J = i
		K = q
		goto b
	case 30:
		Fw = i
		goto Y
	default:
		bi = i
		bj = aJ
	}
j:
	m.G0 = bi + 16
	m.StepsLeft = b
	return bj
a0:
	FB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if FB != 0 {
		bi = bl
		bj = bG
		goto j
	}
	goto a1
a2:
	oV = 16192
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = oV
	oW = oV
	goto a3
Y:
	bi = Fw
	bj = -4
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(y))) = N
	*(*int32)(unsafe.Add(a, uint32(z)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(z)+68)) = O
	MA = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if MA != 0 {
		goto Z
	}
	if B == C {
		fo = E
		dW = B
		goto r
	}
	DM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if 16208 < uint32(DM) {
		fo = E
		dW = B
		goto r
	}
	if H != 4 {
		goto Z
	}
	if 16205 < uint32(DM) {
		fo = E
		dW = B
		goto r
	}
Z:
	m.StepsLeft = b - 1
	MB = Fn2099(m, y, I, C-B)
	a = m.M
	b = m.StepsLeft
	MC = m.ExcPending
	if MC != 0 {
		goto bj
	}
	if MB != 0 {
		goto bk
	}
	MD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ME = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fo = ME
	dW = MD
r:
	MF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = MF + (K - fo)
	ba = C - dW
	MG = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = ba + MG
	MH = *(*int32)(unsafe.Add(a, uint32(z)+36))
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = MH + ba
	MI = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	DN = 0
	if base.B2i32(MI&4 == DN)|base.B2i32(dW == C) == DN {
		goto bl
	}
bm:
	Nw = *(*int32)(unsafe.Add(a, uint32(z)+72))
	Nx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if Nx != 0 {
		goto bn
	}
	Fo = 0
bo:
	oQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if oQ == 16191 {
		goto bp
	}
	Fp = 0
bq:
	Fq = 256
	if oQ == 16194 {
		goto br
	}
	Fr = 0
bs:
	if oQ == 16199 {
		goto bt
	}
	Fs = Fr
bu:
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = Nw + Fo + Fp + Fs
	if D != 0 {
		goto bv
	}
	oR = -5
bw:
	if dW == C {
		goto bx
	}
	Ft = D
by:
	if fo == K {
		goto bz
	}
	Fu = D
bA:
	if H == 4 {
		goto bB
	}
	Fv = Fu
bC:
	bi = J
	bj = Fv
	goto j
c:
	y = U
	H = V
	D = ac
	L = W
	N = X
	z = Y
	E = 0
	O = Z
	B = aa
	I = ab
	C = ad
	J = ae
	K = af
	goto b
X:
	y = f
	H = l
	D = 1
	L = DH
	N = DI
	z = c
	E = DJ
	O = DK
	B = j
	I = k
	C = DL
	J = i
	K = q
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16208
	DH = ok
	DI = ol
	DJ = om
	DK = on
	DL = cV
	goto X
bD:
	DG = 0
	ok = DG
	ol = dT
	om = dU
	on = DG
	goto s
aa:
	if od == 0 {
		ok = a9
		ol = bb
		om = b1
		on = dS
		goto s
	}
	Mt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Mt == 0 {
		ok = a9
		ol = bb
		om = b1
		on = dS
		goto s
	}
	if 31 < uint32(a9) {
		goto bE
	}
	if b1 == 0 {
		U = f
		V = l
		W = a9
		X = bb
		Y = c
		Z = dS
		aa = j
		ab = k
		ac = n
		ad = cV
		ae = i
		af = q
		goto c
	}
	oe = a9 + 8
	Dw = 1
	Dx = bb + Dw
	Dy = b1 - Dw
	Mu = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	of = int32(int64(Mu<<(uint(a9)%32)) + int64(dS))
	if 23 < uint32(a9) {
		goto bF
	}
	if Dy == 0 {
		goto bG
	}
	og = a9 + 16
	Dz = 2
	DA = bb + Dz
	DB = b1 - Dz
	Mv = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1)))
	oh = int32(int64(Mv<<(uint(oe)%32)) + int64(of))
	if 15 < uint32(a9) {
		goto bH
	}
	if DB == 0 {
		goto bI
	}
	oi = a9 + 24
	DC = 3
	DD = bb + DC
	DE = b1 - DC
	Mw = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+2)))
	oj = int32(int64(Mw<<(uint(og)%32)) + int64(oh))
	if 7 < uint32(a9) {
		goto bJ
	}
	if DE == 0 {
		goto bK
	}
	DF = 4
	Mx = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+3)))
	dT = bb + DF
	fn = a9 | 32
	dU = b1 - DF
	dV = int32(int64(Mx<<(uint(oi)%32)) + int64(oj))
o:
	if od&4 == 0 {
		goto ab
	}
	My = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if dV == My {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8605845
	Mz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = fn
	s = dT
	p = Mz
	t = dU
	u = dV
	ai = cV
	e = r
	d = s
	G = p
	g = t
	h = u
	o = ai
	goto a
N:
	Dj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Dj&512 != 0 {
		goto bL
	}
	Dp = b0
	Dq = cl
	Dr = dR
	Ds = fm
bM:
	ob = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ob != 0 {
		goto bN
	}
bO:
	oc = 0
	m.StepsLeft = b - 1
	Du = Fn2092(m, oc, oc, oc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = Du
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Du
	Dv = 16191
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Dv
	r = Dp
	s = Dq
	p = Dv
	t = Dr
	u = Ds
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
M:
	Mi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Mi&16 != 0 {
		goto bP
	}
	Di = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Di == 0 {
		n6 = ck
		n7 = cT
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Di)+36)) = 0
	n6 = ck
	n7 = cT
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16188
	b0 = hp
	cl = n6
	dR = n7
	fm = hq
	goto N
L:
	Mc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Mc&8 != 0 {
		goto bQ
	}
	Df = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Df == 0 {
		n0 = cj
		n1 = cR
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Df)+28)) = 0
	n0 = cj
	n1 = cR
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16187
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	hp = hn
	ck = n0
	cT = n1
	hq = ho
	goto M
K:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hi&1024 == 0 {
		Db = dP
		Dc = dQ
		goto ae
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(hj) < uint32(dQ) {
		goto bR
	}
	ci = dQ
bS:
	if ci != 0 {
		goto bT
	}
	nU = dP
	Da = hj
	nV = dQ
bU:
	if Da == 0 {
		Db = nU
		Dc = nV
		goto ae
	}
	y = f
	H = l
	D = n
	L = nQ
	N = nU
	z = c
	E = nV
	O = nR
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16185
	nQ = C4
	dP = C5
	dQ = C6
	nR = C7
	goto K
ag:
	C3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if C3 != 0 {
		goto bV
	}
bW:
	C4 = C0
	C5 = CZ
	C6 = C1
	C7 = C2
	goto af
t:
	y = f
	H = l
	D = dj
	L = nP
	N = nN
	z = c
	E = 0
	O = nO
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8457732
	L4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = kb
	s = ka
	p = L4
	t = kc
	u = kd
	Q = dj
	e = r
	d = s
	G = p
	g = t
	h = u
	n = Q
	goto a
bY:
	U = R
	V = bR
	W = cz + cA<<3
	X = eE + cA
	Y = S
	Z = l9
	aa = bS
	ab = cb
	ac = bT
	ad = a5
	ae = bU
	af = bV
	goto c
bZ:
	U = R
	V = bR
	W = dE + dD<<3
	X = eW + dD
	Y = S
	Z = mh
	aa = bS
	ab = cb
	ac = bT
	ad = a5
	ae = bU
	af = bV
	goto c
b0:
	U = mm
	V = mn
	W = dF + dG<<3
	X = dG + e0
	Y = bC
	Z = mx
	aa = mo
	ab = mp
	ac = mq
	ad = mr
	ae = ms
	af = mt
	goto c
b1:
	U = dH
	V = e1
	W = e2 + e3<<3
	X = g4 + e3
	Y = aU
	Z = mM
	aa = e4
	ab = e5
	ac = e6
	ad = e7
	ae = e8
	af = e9
	goto c
b2:
	U = dH
	V = e1
	W = dJ + dI<<3
	X = fa + dI
	Y = aU
	Z = mV
	aa = e4
	ab = e5
	ac = e6
	ad = e7
	ae = e8
	af = e9
	goto c
b3:
	U = m2
	V = m3
	W = dK + dL<<3
	X = dL + fc
	Y = cg
	Z = nd
	aa = m4
	ab = m5
	ac = m6
	ad = m7
	ae = m8
	af = m9
	goto c
b4:
	U = f
	V = l
	W = er + es<<3
	X = f1 + es
	Y = c
	Z = jS
	aa = j
	ab = k
	ac = dj
	ad = o
	ae = i
	af = q
	goto c
u:
	L3 = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	av = ns
	aw = nt
	r = nu
	s = nv
	ax = hh
	p = L3
	t = nw
	u = nx
	ag = ny
	ah = nz
	Q = nA
	ai = nB
	ay = nC
	az = nD
	aA = nE
	aB = nF
	aC = nG
	aD = nH
	aE = nI
	aF = nJ
	aG = nK
	aH = nL
	aI = nM
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
b5:
	ng = *(*int32)(unsafe.Add(a, uint32(ao)+80))
	CA = dO - cP
	if uint32(CA) < uint32(ng) {
		goto b6
	}
	CE = *(*int32)(unsafe.Add(a, uint32(ao)+76))
	nk = dN - ng
	CF = CE
	nl = CE
b7:
	if uint32(nl) < uint32(cP) {
		goto b8
	}
	cQ = cP
b9:
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = CF - cQ
	CG = cQ & 7
	if CG == 0 {
		goto ca
	}
	CH = CG
	nm = nk
	nn = dN
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LS = int32(*(*uint8)(unsafe.Add(a, uint32(nm))))
	*(*uint8)(unsafe.Add(a, uint32(nn))) = uint8(LS)
	no = 1
	CI = nn + no
	CJ = nm + no
	CK = CH - no
	if CK != 0 {
		CH = CK
		nm = CJ
		nn = CI
		goto cb
	}
	CL = CJ
	CM = cQ & -8
	np = CI
cc:
	if 7 <= uint32(cQ-1) {
		goto cd
	}
	nr = np
ce:
	CX = cP - cQ
	L2 = *(*int32)(unsafe.Add(a, uint32(ao)+76))
	if L2 != 0 {
		ns = dM
		nt = fd
		nu = fe
		nv = ff
		hh = ao
		nw = fg
		nx = fh
		ny = CX
		nz = nr
		nA = fi
		nB = dO
		nC = fj
		nD = g8
		nE = g9
		nF = ha
		nG = hb
		nH = hc
		nI = fk
		nJ = hd
		nK = he
		nL = hf
		nM = hg
		goto u
	}
	CY = 16200
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = CY
	av = dM
	aw = fd
	r = fe
	s = ff
	ax = ao
	p = CY
	t = fg
	u = fh
	ag = CX
	ah = nr
	Q = fi
	ai = dO
	ay = fj
	az = g8
	aA = g9
	aB = ha
	aC = hb
	aD = hc
	aE = fk
	aF = hd
	aG = he
	aH = hf
	aI = hg
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
ah:
	y = Co
	H = Cp
	D = Cw
	L = Cq
	N = Cr
	z = Cs
	E = Ct
	O = Cu
	B = 0
	I = Cv
	C = Cx
	J = Cy
	K = Cz
	goto b
W:
	if cP != 0 {
		goto b5
	}
	Co = dM
	Cp = fd
	Cq = fe
	Cr = ff
	Cs = ao
	Ct = fg
	Cu = fh
	Cv = dN
	Cw = fi
	Cx = dO
	Cy = fj
	Cz = fk
	goto ah
ai:
	if ch != 0 {
		goto cf
	}
	Ck = dK
	Cl = fc
	Cm = dL
	Cn = g7
cg:
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = 16204
	dM = m2
	fd = m3
	fe = Ck
	ff = Cl
	ao = cg
	fg = Cm
	fh = Cn
	cP = m4
	dN = m5
	fi = m6
	dO = m7
	fj = m8
	g8 = B3
	g9 = B4
	ha = B5
	hb = B6
	hc = B7
	fk = m9
	hd = B8
	he = B9
	hf = Ca
	hg = Cb
	goto W
V:
	mJ = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	Bw = -1
	LB = *(*int32)(unsafe.Add(a, uint32(aU)+100))
	Bx = int32(int64(Bw<<(uint(LB)%32)) ^ int64(Bw))
	By = mJ + g5&Bx<<2
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(By)+1)))
	if uint32(Bz) <= uint32(e2) {
		goto ch
	}
	mK = g4
	mL = e3
	mM = g5
	mN = e2
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mL == 0 {
		goto b1
	}
	LC = int32(*(*uint8)(unsafe.Add(a, uint32(mK))))
	BA = 1
	BB = mK + BA
	BC = mL - BA
	mO = mN + 8
	mP = int32(int64(mM) + int64(LC<<(uint(mN)%32)))
	BD = mJ + mP&Bx<<2
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(BD)+1)))
	if uint32(mO) < uint32(BE) {
		mK = BB
		mL = BC
		mM = mP
		mN = mO
		goto ci
	}
	fa = BB
	dI = BC
	fb = mP
	dJ = mO
	mQ = BD
	bD = BE
cj:
	BF = int32(*(*uint16)(unsafe.Add(a, uint32(mQ)+2)))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(mQ))))
	if 16 <= uint32(mR) {
		goto ck
	}
	BG = 2
	BH = mJ + BF<<(uint(BG)%32)
	BI = -1
	BJ = int32(int64(BI<<(uint(mR+bD)%32)) ^ int64(BI))
	BK = BH + int32(uint32(fb&BJ)>>(uint(bD)%32))<<(uint(BG)%32)
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(BK)+1)))
	if uint32(bD+BL) <= uint32(dJ) {
		goto cl
	}
	mS = dJ
	mT = fa
	mU = dI
	mV = fb
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mU == 0 {
		goto b2
	}
	LE = int32(*(*uint8)(unsafe.Add(a, uint32(mT))))
	BM = 1
	BN = mT + BM
	BO = mU - BM
	mW = mS + 8
	mX = int32(int64(mV) + int64(LE<<(uint(mS)%32)))
	BP = BH + int32(uint32(mX&BJ)>>(uint(bD)%32))<<2
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(BP)+1)))
	if uint32(mW) < uint32(bD+BQ) {
		mS = mW
		mT = BN
		mU = BO
		mV = mX
		goto cm
	}
	BR = BN
	BS = BO
	BT = mX
	BU = mW
	BV = BQ
	mY = BP
cn:
	LF = int32(*(*uint8)(unsafe.Add(a, uint32(mY))))
	LG = int32(*(*uint16)(unsafe.Add(a, uint32(mY)+2)))
	LH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[107])))
	mZ = BR
	m0 = BS
	BW = int32(uint32(BT) >> (uint(bD) % 32))
	m1 = LF
	BX = BU - bD
	g6 = BV
	BY = LG
	BZ = LH + bD
co:
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[107]))) = BZ + g6
	B0 = BX - g6
	B1 = int32(uint32(BW) >> (uint(g6) % 32))
	if m1&64 != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 16203
	B2 = m1 & 15
	*(*int32)(unsafe.Add(a, uint32(aU)+84)) = B2
	*(*int32)(unsafe.Add(a, uint32(aU)+80)) = BY & 65535
	m2 = dH
	m3 = e1
	dK = B0
	fc = mZ
	cg = aU
	dL = m0
	g7 = B1
	ch = B2
	m4 = e4
	m5 = e5
	m6 = e6
	m7 = e7
	m8 = e8
	B3 = mA
	B4 = mB
	B5 = mC
	B6 = mD
	B7 = mE
	m9 = e9
	B8 = mF
	B9 = mG
	Ca = mH
	Cb = mI
	goto ai
aj:
	if cf == 0 {
		goto cq
	}
	if uint32(cf) <= uint32(dF) {
		goto cr
	}
	mu = e0
	mv = dF
	mw = dG
	mx = g3
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mw == 0 {
		goto b0
	}
	Bi = 1
	Bj = mw - Bi
	Ly = int32(*(*uint8)(unsafe.Add(a, uint32(mu))))
	Bk = int32(int64(Ly<<(uint(mv)%32)) + int64(mx))
	Bl = mu + Bi
	my = mv + 8
	if uint32(my) < uint32(cf) {
		mu = Bl
		mv = my
		mw = Bj
		mx = Bk
		goto cs
	}
	Bm = Bl
	Bn = my
	Bo = Bj
	mz = Bk
ct:
	Lz = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[107]))) = Lz + cf
	LA = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	Bp = -1
	Bq = LA + mz&int32(int64(Bp<<(uint(cf)%32))^int64(Bp))
	*(*int32)(unsafe.Add(a, uint32(bC)+76)) = Bq
	Br = Bq
	Bs = Bn - cf
	Bt = Bm
	Bu = Bo
	Bv = int32(uint32(mz) >> (uint(cf) % 32))
cu:
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = 16202
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[108]))) = Br
	dH = mm
	e1 = mn
	e2 = Bs
	g4 = Bt
	aU = bC
	e3 = Bu
	g5 = Bv
	e4 = mo
	e5 = mp
	e6 = mq
	e7 = mr
	e8 = ms
	mA = A9
	mB = Ba
	mC = Bb
	mD = Bc
	mE = Bd
	e9 = mt
	mF = Be
	mG = Bf
	mH = Bg
	mI = Bh
	goto V
U:
	if base.B2i32(uint32(cA) < 6)|base.B2i32(uint32(bS) < 258)|base.B2i32(7 < uint32(cz)) == 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[107]))) = 0
	l6 = *(*int32)(unsafe.Add(a, uint32(S)+88))
	AB = -1
	Lr = *(*int32)(unsafe.Add(a, uint32(S)+96))
	AC = int32(int64(AB<<(uint(Lr)%32)) ^ int64(AB))
	AD = l6 + eF&AC<<2
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(AD)+1)))
	if uint32(AE) <= uint32(cz) {
		goto cw
	}
	l7 = eE
	l8 = cA
	l9 = eF
	ma = cz
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l8 == 0 {
		goto bY
	}
	Ls = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	AF = 1
	AG = l7 + AF
	AH = l8 - AF
	mb = ma + 8
	mc = int32(int64(l9) + int64(Ls<<(uint(ma)%32)))
	AI = l6 + mc&AC<<2
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(AI)+1)))
	if uint32(mb) < uint32(AJ) {
		l7 = AG
		l8 = AH
		l9 = mc
		ma = mb
		goto cx
	}
	eW = AG
	dD = AH
	eX = mc
	dE = mb
	md = AI
	bB = AJ
cy:
	AK = int32(*(*uint16)(unsafe.Add(a, uint32(md)+2)))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(md))))
	if 14 < uint32((me-1)&255) {
		goto cz
	}
	AL = 2
	AM = l6 + AK<<(uint(AL)%32)
	AN = -1
	AO = int32(int64(AN<<(uint(bB+me)%32)) ^ int64(AN))
	AP = AM + int32(uint32(eX&AO)>>(uint(bB)%32))<<(uint(AL)%32)
	AQ = int32(*(*uint8)(unsafe.Add(a, uint32(AP)+1)))
	if uint32(bB+AQ) <= uint32(dE) {
		goto cA
	}
	mf = eW
	mg = dD
	mh = eX
	mi = dE
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mg == 0 {
		goto bZ
	}
	Lt = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	AR = 1
	AS = mf + AR
	AT = mg - AR
	mj = mi + 8
	mk = int32(int64(mh) + int64(Lt<<(uint(mi)%32)))
	AU = AM + int32(uint32(mk&AO)>>(uint(bB)%32))<<2
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(AU)+1)))
	if uint32(mj) < uint32(bB+AV) {
		mf = AS
		mg = AT
		mh = mk
		mi = mj
		goto cB
	}
	AW = AS
	AX = AT
	AY = mk
	AZ = mj
	A0 = AV
	ml = AU
cC:
	Lu = int32(*(*uint8)(unsafe.Add(a, uint32(ml))))
	Lv = int32(*(*uint16)(unsafe.Add(a, uint32(ml)+2)))
	A1 = bB
	eY = AW
	eZ = AX
	A2 = int32(uint32(AY) >> (uint(bB) % 32))
	A3 = Lv
	A4 = AZ - bB
	A5 = Lu
	gZ = A0
cD:
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = A3 & 65535
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[107]))) = A1 + gZ
	g0 = A4 - gZ
	g1 = int32(uint32(A2) >> (uint(gZ) % 32))
	g2 = A5 & 255
	if g2 == 0 {
		goto cE
	}
	if g2&32 != 0 {
		goto cF
	}
	if g2&64 != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 16201
	A8 = g2 & 15
	*(*int32)(unsafe.Add(a, uint32(S)+84)) = A8
	mm = R
	mn = bR
	dF = g0
	e0 = eY
	bC = S
	dG = eZ
	g3 = g1
	cf = A8
	mo = bS
	mp = cb
	mq = bT
	mr = a5
	ms = bU
	A9 = cB
	Ba = cC
	Bb = cD
	Bc = cE
	Bd = cF
	mt = bV
	Be = cG
	Bf = cH
	Bg = cI
	Bh = cJ
	goto aj
T:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16200
	R = f
	bR = l
	cz = yl
	eE = ym
	S = c
	cA = yn
	eF = yo
	bS = j
	cb = k
	bT = yp
	a5 = o
	bU = i
	cB = F
	cC = aj
	cD = aJ
	cE = P
	cF = A
	bV = q
	cG = ak
	cH = aK
	cI = ap
	cJ = aL
	goto U
ak:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Is = *(*int32)(unsafe.Add(a, uint32(c)+112))
	jO = bL + Is
	if uint32(jN) < uint32(jO) {
		goto cH
	}
	dn = jJ
	do = jK
	dp = jL
	dq = jM
cI:
	IA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+636)))
	if IA == 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aj
	vh = 0
	dr = m.G0
	w = dr + -64
	hz = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = hz
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = hz
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = hz
	*(*int64)(unsafe.Add(a, uint32(w)+56)) = hz
	if bL != 0 {
		goto cK
	}
	IR = *(*int32)(unsafe.Add(a, uint32(ak)))
	aZ = IR
cL:
	a0 = 0
	IS = int32(*(*uint16)(unsafe.Add(a, uint32(w)+60)))
	if IS != 0 {
		goto cM
	}
	IT = int32(*(*uint16)(unsafe.Add(a, uint32(w)+58)))
	if IT != 0 {
		goto cN
	}
	IU = int32(*(*uint16)(unsafe.Add(a, uint32(w)+56)))
	if IU != 0 {
		goto cO
	}
	IV = int32(*(*uint16)(unsafe.Add(a, uint32(w)+54)))
	if IV != 0 {
		goto cP
	}
	IW = int32(*(*uint16)(unsafe.Add(a, uint32(w)+52)))
	if IW != 0 {
		goto cQ
	}
	IX = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	if IX != 0 {
		goto cR
	}
	IY = int32(*(*uint16)(unsafe.Add(a, uint32(w)+48)))
	if IY != 0 {
		goto cS
	}
	IZ = int32(*(*uint16)(unsafe.Add(a, uint32(w)+46)))
	if IZ != 0 {
		goto cT
	}
	I0 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+44)))
	if I0 != 0 {
		goto cU
	}
	I1 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+42)))
	if I1 != 0 {
		goto cV
	}
	I2 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+40)))
	if I2 != 0 {
		goto cW
	}
	I3 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+38)))
	if I3 != 0 {
		goto cX
	}
	I4 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+36)))
	if I4 != 0 {
		goto cY
	}
	I5 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+34)))
	if I5 != 0 {
		goto cZ
	}
	kq = *(*int32)(unsafe.Add(a, uint32(A)))
	vv = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = kq + vv
	vw = 320
	*(*uint16)(unsafe.Add(a, uint32(kq))) = uint16(vw)
	vx = 0
	*(*uint16)(unsafe.Add(a, uint32(kq)+2)) = uint16(vx)
	kr = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = kr + vv
	*(*uint16)(unsafe.Add(a, uint32(kr)+2)) = uint16(vx)
	*(*uint16)(unsafe.Add(a, uint32(kr))) = uint16(vw)
	wN = 1
c0:
	*(*int32)(unsafe.Add(a, uint32(ak))) = wN
	am = 0
e:
	if am != 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 6
	Jo = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Jo
	Jp = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ey = F + Jp<<1
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	wO = 0
	dv = m.G0
	x = dv + -64
	hA = 0
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = hA
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = hA
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = hA
	*(*int64)(unsafe.Add(a, uint32(x)+56)) = hA
	if b9 != 0 {
		goto c2
	}
	JF = *(*int32)(unsafe.Add(a, uint32(ap)))
	a2 = JF
c3:
	a3 = 0
	JG = int32(*(*uint16)(unsafe.Add(a, uint32(x)+60)))
	if JG != 0 {
		goto c4
	}
	JH = int32(*(*uint16)(unsafe.Add(a, uint32(x)+58)))
	if JH != 0 {
		goto c5
	}
	JI = int32(*(*uint16)(unsafe.Add(a, uint32(x)+56)))
	if JI != 0 {
		goto c6
	}
	JJ = int32(*(*uint16)(unsafe.Add(a, uint32(x)+54)))
	if JJ != 0 {
		goto c7
	}
	JK = int32(*(*uint16)(unsafe.Add(a, uint32(x)+52)))
	if JK != 0 {
		goto c8
	}
	JL = int32(*(*uint16)(unsafe.Add(a, uint32(x)+50)))
	if JL != 0 {
		goto c9
	}
	JM = int32(*(*uint16)(unsafe.Add(a, uint32(x)+48)))
	if JM != 0 {
		goto da
	}
	JN = int32(*(*uint16)(unsafe.Add(a, uint32(x)+46)))
	if JN != 0 {
		goto db
	}
	JO = int32(*(*uint16)(unsafe.Add(a, uint32(x)+44)))
	if JO != 0 {
		goto dc
	}
	JP = int32(*(*uint16)(unsafe.Add(a, uint32(x)+42)))
	if JP != 0 {
		goto dd
	}
	JQ = int32(*(*uint16)(unsafe.Add(a, uint32(x)+40)))
	if JQ != 0 {
		goto de
	}
	JR = int32(*(*uint16)(unsafe.Add(a, uint32(x)+38)))
	if JR != 0 {
		goto df
	}
	JS = int32(*(*uint16)(unsafe.Add(a, uint32(x)+36)))
	if JS != 0 {
		goto dg
	}
	JT = int32(*(*uint16)(unsafe.Add(a, uint32(x)+34)))
	if JT != 0 {
		goto dh
	}
	kW = *(*int32)(unsafe.Add(a, uint32(A)))
	w2 = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = kW + w2
	w3 = 320
	*(*uint16)(unsafe.Add(a, uint32(kW))) = uint16(w3)
	w4 = 0
	*(*uint16)(unsafe.Add(a, uint32(kW)+2)) = uint16(w4)
	kX = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = kX + w2
	*(*uint16)(unsafe.Add(a, uint32(kX)+2)) = uint16(w4)
	*(*uint16)(unsafe.Add(a, uint32(kX))) = uint16(w3)
	yk = 1
di:
	*(*int32)(unsafe.Add(a, uint32(ap))) = yk
	an = 0
f:
	if an != 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16199
	if l != 6 {
		yl = dn
		ym = do
		yn = dp
		yo = dq
		yp = 0
		goto T
	}
	y = f
	H = l
	D = 0
	L = dn
	N = do
	z = c
	E = dp
	O = dq
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
al:
	if uint32(cs) <= 18 {
		goto dk
	}
dl:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aj
	je = 0
	df = m.G0
	v = df + -64
	hy = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = hy
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = hy
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = hy
	*(*int64)(unsafe.Add(a, uint32(v)+56)) = hy
	dg = F
	sR = je
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = df + -32
	HH = int32(*(*uint16)(unsafe.Add(a, uint32(dg))))
	b4 = 1
	sS = fM + HH<<(uint(b4)%32)
	HI = int32(*(*uint16)(unsafe.Add(a, uint32(sS))))
	HJ = HI + b4
	*(*uint16)(unsafe.Add(a, uint32(sS))) = uint16(HJ)
	HK = int32(*(*uint16)(unsafe.Add(a, uint32(dg+2))))
	sT = HK<<(uint(b4)%32) + fM
	HL = int32(*(*uint16)(unsafe.Add(a, uint32(sT))))
	HM = HL + b4
	*(*uint16)(unsafe.Add(a, uint32(sT))) = uint16(HM)
	sU = 4
	HN = int32(*(*uint16)(unsafe.Add(a, uint32(dg+sU))))
	sV = HN<<(uint(b4)%32) + fM
	HO = int32(*(*uint16)(unsafe.Add(a, uint32(sV))))
	HP = HO + b4
	*(*uint16)(unsafe.Add(a, uint32(sV))) = uint16(HP)
	HQ = int32(*(*uint16)(unsafe.Add(a, uint32(dg+6))))
	sW = HQ<<(uint(b4)%32) + fM
	HR = int32(*(*uint16)(unsafe.Add(a, uint32(sW))))
	HS = HR + b4
	*(*uint16)(unsafe.Add(a, uint32(sW))) = uint16(HS)
	jf = sR + sU
	if 16 != jf {
		dg = dg + 8
		sR = jf
		goto dm
	}
	jg = F + jf<<1
	sX = 3
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HT = int32(*(*uint16)(unsafe.Add(a, uint32(jg))))
	jh = 1
	sY = df + -32 + HT<<(uint(jh)%32)
	HU = int32(*(*uint16)(unsafe.Add(a, uint32(sY))))
	HV = HU + jh
	*(*uint16)(unsafe.Add(a, uint32(sY))) = uint16(HV)
	sZ = sX - jh
	if sZ != 0 {
		jg = jg + 2
		sX = sZ
		goto dn
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	s1 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+62)))
	if s1 == 0 {
		goto do
	}
	ar = 15
	aY = s1
i:
	if uint32(s0) < uint32(ar) {
		goto dp
	}
	jl = ar
dq:
	jm = df + -32 | 2
	jn = 1
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ia = int32(*(*uint16)(unsafe.Add(a, uint32(jm))))
	if Ia != 0 {
		fN = jn
		goto ds
	}
	s5 = jn + 1
	if ar != s5 {
		jm = jm + 2
		jn = s5
		goto dr
	}
	fN = ar
ds:
	if uint32(fN) < uint32(jl) {
		goto dt
	}
	s6 = fN
du:
	em = ar
	s7 = fN
	jo = aY
	bJ = s6
	s8 = 1
dv:
	aO = -1
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(v)+34)))
	if 2 < uint32(fO) {
		al = aO
		goto d
	}
	s9 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+36)))
	ta = (4-fO<<1)&65534 - s9
	if ta < 0 {
		al = aO
		goto d
	}
	tb = int32(*(*uint16)(unsafe.Add(a, uint32(v)+38)))
	tc = ta<<1 - tb
	if tc < 0 {
		al = aO
		goto d
	}
	td = int32(*(*uint16)(unsafe.Add(a, uint32(v)+40)))
	te = tc<<1 - td
	if te < 0 {
		al = aO
		goto d
	}
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(v)+42)))
	tg = te<<1 - tf
	if tg < 0 {
		al = aO
		goto d
	}
	th = int32(*(*uint16)(unsafe.Add(a, uint32(v)+44)))
	ti = tg<<1 - th
	if ti < 0 {
		al = aO
		goto d
	}
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(v)+46)))
	tk = ti<<1 - tj
	if tk < 0 {
		al = aO
		goto d
	}
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(v)+48)))
	tm = tk<<1 - tl
	if tm < 0 {
		al = aO
		goto d
	}
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(v)+50)))
	to = tm<<1 - tn
	if to < 0 {
		al = aO
		goto d
	}
	tp = int32(*(*uint16)(unsafe.Add(a, uint32(v)+52)))
	tq = to<<1 - tp
	if tq < 0 {
		al = aO
		goto d
	}
	tr = int32(*(*uint16)(unsafe.Add(a, uint32(v)+54)))
	ts = tq<<1 - tr
	if ts < 0 {
		al = aO
		goto d
	}
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(v)+56)))
	tu = ts<<1 - tt
	if tu < 0 {
		al = aO
		goto d
	}
	tv = int32(*(*uint16)(unsafe.Add(a, uint32(v)+58)))
	tw = tu<<1 - tv
	if tw < 0 {
		al = aO
		goto d
	}
	tx = int32(*(*uint16)(unsafe.Add(a, uint32(v)+60)))
	ty = tw<<1 - tx
	if ty < 0 {
		al = aO
		goto d
	}
	tz = ty << 1
	if 1|s8 != 0 {
		goto dw
	}
	tA = 0
dx:
	if base.B2i32(uint32(tz) < uint32(jo))|tA != 0 {
		al = aO
		goto d
	}
	tB = 0
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(tB)
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(fO)
	tC = fO + s9
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(tC)
	tD = tC + tb
	*(*uint16)(unsafe.Add(a, uint32(v)+8)) = uint16(tD)
	tE = tD + td
	*(*uint16)(unsafe.Add(a, uint32(v)+10)) = uint16(tE)
	tF = tE + tf
	*(*uint16)(unsafe.Add(a, uint32(v)+12)) = uint16(tF)
	tG = tF + th
	*(*uint16)(unsafe.Add(a, uint32(v)+14)) = uint16(tG)
	tH = tG + tj
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(tH)
	tI = tH + tl
	*(*uint16)(unsafe.Add(a, uint32(v)+18)) = uint16(tI)
	tJ = tI + tn
	*(*uint16)(unsafe.Add(a, uint32(v)+20)) = uint16(tJ)
	tK = tJ + tp
	*(*uint16)(unsafe.Add(a, uint32(v)+22)) = uint16(tK)
	tL = tK + tr
	*(*uint16)(unsafe.Add(a, uint32(v)+24)) = uint16(tL)
	tM = tL + tt
	*(*uint16)(unsafe.Add(a, uint32(v)+26)) = uint16(tM)
	tN = tM + tv
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(tN)
	Ib = tN + tx
	*(*uint16)(unsafe.Add(a, uint32(v)+30)) = uint16(Ib)
	fP = F
	fQ = tB
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tO = int32(*(*uint16)(unsafe.Add(a, uint32(fP))))
	if tO != 0 {
		goto dz
	}
dA:
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(fP+2))))
	if tR != 0 {
		goto dB
	}
dC:
	fS = fQ + 2
	if 18 != fS {
		fP = fP + 4
		fQ = fS
		goto dy
	}
	tU = int32(*(*uint16)(unsafe.Add(a, uint32(F+fS<<1))))
	if tU == 0 {
		goto dD
	}
	jq = 1
	tV = v + tU<<(uint(jq)%32)
	tW = int32(*(*uint16)(unsafe.Add(a, uint32(tV))))
	If = tW + jq
	*(*uint16)(unsafe.Add(a, uint32(tV))) = uint16(If)
	*(*uint16)(unsafe.Add(a, uint32(P+tW<<(uint(jq)%32)))) = uint16(fS)
dD:
	bc = 0
	switch je {
	case 0:
		goto dE
	case 1:
		goto dF
	case 2:
		goto dG
	default:
		dh = bc
		fT = bc
		fU = bc
		fV = bc
		fW = bc
	}
v:
	tX = 1
	tY = tX << (uint(bJ) % 32)
	Ig = *(*int32)(unsafe.Add(a, uint32(A)))
	jr = 0
	tZ = s7
	t0 = jr
	en = jr
	t1 = bJ
	t2 = -1
	js = tY
	fX = Ig
	t3 = jr
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = int32(1) << (uint(t1) % 32)
	ct = tZ
	eo = t0
	fY = t3
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t4 = 1
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(P+fY<<(uint(t4)%32)))))
	if uint32(fZ+t4) < uint32(dh) {
		ju = fZ
		jv = 0
		goto an
	}
	if uint32(fZ) < uint32(dh) {
		goto dI
	}
	t5 = (fZ - dh) << 1
	Ih = int32(*(*uint16)(unsafe.Add(a, uint32(fT+t5))))
	Ii = int32(*(*uint8)(unsafe.Add(a, uint32(t5+fU))))
	ju = Ih
	jv = Ii
an:
	jw = 2
	jx = ct - en
	jy = int32(-1) << (uint(jx) % 32)
	t6 = jt
	ep = fX + (int32(uint32(eo)>>(uint(en)%32))<<(uint(jw)%32) + int32(int64(jt)+int64(jy))<<(uint(jw)%32))
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(ep))) = uint8(jv)
	*(*uint16)(unsafe.Add(a, uint32(ep+2))) = uint16(ju)
	*(*uint8)(unsafe.Add(a, uint32(ep+1))) = uint8(jx)
	t7 = int32(int64(t6) + int64(jy))
	if t7 != 0 {
		t6 = t7
		ep = ep + jy<<(uint(jw)%32)
		goto dJ
	}
	t8 = 1
	di = t8 << (uint(ct-t8) % 32)
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if di&eo != 0 {
		di = int32(uint32(di) >> 1)
		goto dK
	}
	jz = 1
	t9 = df + -32 + ct<<(uint(jz)%32)
	Ij = int32(*(*uint16)(unsafe.Add(a, uint32(t9))))
	ua = Ij - jz
	*(*uint16)(unsafe.Add(a, uint32(t9))) = uint16(ua)
	if di != 0 {
		goto dL
	}
	cu = 0
dM:
	f0 = fY + 1
	if ua&65535 == 0 {
		goto dN
	}
	bK = ct
dO:
	if uint32(bK) <= uint32(bJ) {
		ct = bK
		eo = cu
		fY = f0
		goto am
	}
	jA = cu & (tY - tX)
	if jA == t2 {
		ct = bK
		eo = cu
		fY = f0
		goto am
	}
	if en != 0 {
		goto dP
	}
	eq = bJ
dQ:
	uc = bK - eq
	ud = int32(1) << (uint(uc) % 32)
	if uint32(bK) < uint32(em) {
		goto dR
	}
	ui = ud
	jE = uc
dS:
	jF = ui + js
	if fW&base.B2i32(852 < uint32(jF))|fV&base.B2i32(592 < uint32(jF)) != 0 {
		al = 1
		goto d
	}
	uj = *(*int32)(unsafe.Add(a, uint32(A)))
	jG = 2
	jH = uj + jA<<(uint(jG)%32)
	*(*uint8)(unsafe.Add(a, uint32(jH)+1)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(jH))) = uint8(jE)
	uk = fX + jt<<(uint(jG)%32)
	In = int32(uint32(uk-uj) >> (uint(jG) % 32))
	*(*uint16)(unsafe.Add(a, uint32(jH)+2)) = uint16(In)
	tZ = bK
	t0 = cu
	en = eq
	t1 = jE
	t2 = jA
	js = jF
	fX = uk
	t3 = f0
	goto dH
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16207
	a9 = sE
	bb = sF
	od = sG
	b1 = sH
	dS = sI
	cV = sJ
	goto aa
ap:
	sD = 0
	sE = sD
	sF = c8
	sG = sy
	sH = c7
	sI = sD
	sJ = j
	goto ao
dT:
	sC = 16206
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = sC
	r = b2 & -8
	s = c2
	p = sC
	t = ed
	u = int32(uint32(ee) >> (uint(b2&7) % 32))
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16192
	ns = f
	nt = l
	nu = e
	nv = d
	hh = c
	nw = g
	nx = h
	ny = j
	nz = k
	nA = n
	nB = o
	nC = i
	nD = F
	nE = aj
	nF = aJ
	nG = P
	nH = A
	nI = q
	nJ = ak
	nK = aK
	nL = ap
	nM = aL
	goto u
bh:
	iy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if iy == 0 {
		goto dV
	}
	if 31 < uint32(e) {
		goto dW
	}
	if g == 0 {
		U = f
		V = l
		W = e
		X = d
		Y = c
		Z = h
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	iz = e + 8
	qM = 1
	qN = d + qM
	qO = g - qM
	GF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	iA = int32(int64(GF<<(uint(e)%32)) + int64(h))
	if 23 < uint32(e) {
		goto dX
	}
	if qO == 0 {
		goto dY
	}
	iB = e + 16
	qP = 2
	qQ = d + qP
	qR = g - qP
	GG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	iC = int32(int64(GG<<(uint(iz)%32)) + int64(iA))
	if 15 < uint32(e) {
		goto dZ
	}
	if qR == 0 {
		goto d0
	}
	iD = e + 24
	qS = 3
	qT = d + qS
	qU = g - qS
	GH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	iE = int32(int64(GH<<(uint(iB)%32)) + int64(iC))
	if 7 < uint32(e) {
		goto d1
	}
	if qU == 0 {
		goto d2
	}
	qV = 4
	GI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ej = e | 32
	c7 = g - qV
	b3 = int32(int64(GI<<(uint(iD)%32)) + int64(iE))
	c8 = d + qV
p:
	aW = o - j
	GJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aW + GJ
	GK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = GK + aW
	qW = iy & 4
	if base.B2i32(qW == 0)|base.B2i32(j == o) != 0 {
		goto d3
	}
	cr = k - aW
	iF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	GL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if GL != 0 {
		goto d4
	}
	c9 = iF & 65535
	da = int32(uint32(iF) >> 16)
	if aW == 1 {
		goto d5
	}
	if cr != 0 {
		goto d6
	}
	sw = 1
d7:
	i5 = sw
aq:
	i6 = i5
d8:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = i6
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i6
	sx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sy = sx
	sz = sx & 4
d9:
	if sz == 0 {
		goto ap
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	sA = 16711935
	Hz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Hz != 0 {
		goto ea
	}
	sB = base.I32_rotr(b3, int32(24))&sA | base.I32_rotr(b3&sA, int32(8))
eb:
	if Hy == sB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8605868
	HA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = ej
	s = c8
	p = HA
	t = c7
	u = b3
	ai = j
	e = r
	d = s
	G = p
	g = t
	h = u
	o = ai
	goto a
bg:
	if j == 0 {
		Co = f
		Cp = l
		Cq = e
		Cr = d
		Cs = c
		Ct = g
		Cu = h
		Cv = k
		Cw = n
		Cx = o
		Cy = i
		Cz = q
		goto ah
	}
	GE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(GE)
	qK = 16200
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = qK
	qL = 1
	p = qK
	ag = j - qL
	ah = k + qL
	G = p
	j = ag
	k = ah
	goto a
ar:
	it = ir<<1 + 9629824
	c6 = qz
	ei = qA
	qD = ir
	fE = qB
	fF = qC
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c6) <= 2 {
		goto ed
	}
	qF = c6
	iu = ei
	iv = fE
	iw = fF
ee:
	qG = 1
	ix = qD + qG
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ix
	GC = int32(*(*uint16)(unsafe.Add(a, uint32(it))))
	GD = iw & 7
	*(*uint16)(unsafe.Add(a, uint32(F+GC<<(uint(qG)%32)))) = uint16(GD)
	qH = 3
	qI = qF - qH
	qJ = int32(uint32(iw) >> (uint(qH) % 32))
	if ix != is {
		it = it + 2
		c6 = qI
		ei = iu
		qD = ix
		fE = iv
		fF = qJ
		goto ec
	}
	i7 = qI
	i8 = iu
	cs = is
	i9 = iv
	ja = qJ
	goto al
bc:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+116))
	qy = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if uint32(qy) <= uint32(iq) {
		i7 = e
		i8 = d
		cs = iq
		i9 = g
		ja = h
		goto al
	}
	qz = e
	qA = d
	ir = iq
	qB = g
	qC = h
	is = qy
	goto ar
w:
	qq = 31
	qr = c5 & qq
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = qr + 257
	qs = int32(uint32(c5)>>5) & qq
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = qs + 1
	qt = int32(uint32(c5)>>10)&15 + 4
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = qt
	qu = 14
	qv = ip - qu
	qw = int32(uint32(c5) >> (uint(qu) % 32))
	if base.B2i32(uint32(qs) < 30)&base.B2i32(uint32(qr) <= 29) == 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16197
	qx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = qx
	qz = qv
	qA = fC
	ir = qx
	qB = fD
	qC = qw
	is = qt
	goto ar
eg:
	if o1 == 0 {
		goto eh
	}
	qp = 2
	Gz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ip = e | 16
	fC = d + qp
	fD = g - qp
	c5 = int32(int64(Gz<<(uint(hC)%32)) + int64(hD))
	goto w
S:
	in = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if in != 0 {
		goto ei
	}
	qo = 16191
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = qo
	r = fA
	s = eh
	p = qo
	t = c4
	u = fB
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16195
	fA = qk
	eh = ql
	c4 = qm
	fB = qn
	goto S
ba:
	ig = int32(uint32(h) >> (uint(e&7) % 32))
	c3 = e & -8
	if 31 < uint32(e) {
		co = d
		cp = g
		cq = ig
		eg = c3
		goto q
	}
	if g == 0 {
		goto ej
	}
	ih = c3 + 8
	p9 = 1
	qa = d + p9
	qb = g - p9
	Gs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ii = int32(int64(Gs<<(uint(c3)%32)) + int64(ig))
	if 23 < uint32(e) {
		goto ek
	}
	if qb == 0 {
		goto el
	}
	ij = c3 + 16
	qc = 2
	qd = d + qc
	qe = g - qc
	Gt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ik = int32(int64(Gt<<(uint(ih)%32)) + int64(ii))
	if 15 < uint32(e) {
		goto em
	}
	if qe == 0 {
		goto en
	}
	il = c3 + 24
	qf = 3
	qg = d + qf
	qh = g - qf
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	im = int32(int64(Gu<<(uint(ij)%32)) + int64(ik))
	if 7 < uint32(e) {
		goto eo
	}
	if qh == 0 {
		goto ep
	}
	qi = 4
	Gv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	co = d + qi
	cp = g - qi
	cq = int32(int64(Gv<<(uint(il)%32)) + int64(im))
	eg = 32
q:
	qj = cq & 65535
	if qj != int32(uint32(cq^-1)>>16) {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16194
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = qj
	fz = 0
	if l != 6 {
		qk = fz
		ql = co
		qm = cp
		qn = fz
		goto R
	}
	y = f
	H = l
	D = n
	L = fz
	N = co
	z = c
	E = cp
	O = fz
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
Q:
	Gp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Gp != 0 {
		goto dT
	}
	if uint32(b2) <= 2 {
		goto er
	}
	ia = b2
	ib = c2
	ic = ed
	ef = ee
es:
	id = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ef & id
	switch int32(uint32(ef)>>(uint(id)%32))&3 - id {
	case 0:
		goto et
	case 1:
		goto eu
	case 2:
		goto ev
	default:
		ie = 16193
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ie
ew:
	p8 = 3
	Gr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = ia - p8
	s = ib
	p = Gr
	t = ic
	u = int32(uint32(ef) >> (uint(p8) % 32))
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
P:
	if 2 <= uint32(aK) {
		b2 = h6
		c2 = h7
		ed = h8
		ee = h9
		goto Q
	}
	y = f
	H = l
	D = n
	L = h6
	N = h7
	z = c
	E = h8
	O = h9
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
O:
	Gn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Gn == 0 {
		goto ex
	}
	p5 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = p5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p5
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16191
	h6 = h3
	h7 = h4
	h8 = fy
	h9 = h5
	goto P
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16190
	p2 = 16711935
	p3 = base.I32_rotr(c1, int32(24))&p2 | base.I32_rotr(c1&p2, int32(8))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = p3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p3
	p4 = 0
	h3 = p4
	h4 = eb
	fy = ec
	h5 = p4
	goto O
ey:
	pS = e + 8
	if o4 == 0 {
		goto ez
	}
	pT = 2
	pU = d + pT
	pV = g - pT
	Gk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	h1 = int32(int64(Gk<<(uint(pS)%32)) + int64(hE))
	if 15 < uint32(e) {
		goto eA
	}
	pW = e + 16
	if pV == 0 {
		goto eB
	}
	pX = 3
	pY = d + pX
	pZ = g - pX
	Gl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	h2 = int32(int64(Gl<<(uint(pW)%32)) + int64(h1))
	if 7 < uint32(e) {
		goto eC
	}
	p0 = e + 24
	if pZ == 0 {
		goto eD
	}
	p1 = 4
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	eb = d + p1
	ec = g - p1
	c1 = int32(int64(Gm<<(uint(p0)%32)) + int64(h2))
	goto l
x:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ea
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if pQ != 0 {
		goto eE
	}
eF:
	pR = 0
	if hY&512 == pR {
		goto at
	}
	Gh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Gh&4 == 0 {
		goto at
	}
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(ea)
	Gi = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Gj = Fn2092(m, Gi, i+12, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Gj
at:
	C4 = pR
	C5 = hZ
	C6 = h0
	C7 = 0
	goto af
au:
	if fx == 0 {
		goto eG
	}
	pL = 1
	pM = c0 + pL
	pN = fx - pL
	Gf = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	hX = int32(int64(Gf<<(uint(d9)%32)) + int64(hW))
	if 7 < uint32(d9) {
		goto eH
	}
	pO = d9 + 8
	if pN == 0 {
		goto eI
	}
	pP = 2
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+1)))
	hY = hV
	hZ = c0 + pP
	h0 = fx - pP
	ea = int32(int64(Gg<<(uint(pO)%32)) + int64(hX))
	goto x
a8:
	hU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hU&1024 == 0 {
		goto eJ
	}
	if 15 < uint32(e) {
		hY = hU
		hZ = d
		h0 = g
		ea = h
		goto x
	}
	hV = hU
	d9 = e
	c0 = d
	hW = h
	fx = g
	goto au
y:
	hT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if hT != 0 {
		goto eK
	}
eL:
	Gb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Gb&2 == 0 {
		goto av
	}
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Gc&4 == 0 {
		goto av
	}
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(d8)
	Gd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Ge = Fn2092(m, Gd, i+12, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Ge
av:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16184
	fw = 0
	pK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if pK&1024 != 0 {
		hV = pK
		d9 = fw
		c0 = fu
		hW = fw
		fx = fv
		goto au
	}
	CZ = fu
	C0 = fw
	C1 = fv
	C2 = fw
	goto ag
aw:
	if ft == 0 {
		U = f
		V = l
		W = d7
		X = cZ
		Y = c
		Z = hR
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	pF = 1
	pG = cZ + pF
	pH = ft - pF
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	hS = int32(int64(F9<<(uint(d7)%32)) + int64(hR))
	if 7 < uint32(d7) {
		goto eM
	}
	pI = d7 + 8
	if pH == 0 {
		goto eN
	}
	pJ = 2
	Ga = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+1)))
	fu = cZ + pJ
	fv = ft - pJ
	d8 = int32(int64(Ga<<(uint(pI)%32)) + int64(hS))
	goto y
a7:
	if 15 < uint32(e) {
		fu = d
		fv = g
		d8 = h
		goto y
	}
	d7 = e
	cZ = d
	ft = g
	hR = h
	goto aw
m:
	pD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if pD != 0 {
		goto eO
	}
eP:
	F5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if F5&2 == 0 {
		goto ax
	}
	F6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if F6&4 == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cY
	F7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	F8 = Fn2092(m, F7, i+12, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F8
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16183
	pE = 0
	d7 = pE
	cZ = d5
	ft = d6
	hR = pE
	goto aw
ay:
	if cX == 0 {
		U = f
		V = l
		W = bH
		X = bo
		Y = c
		Z = hN
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	pq = 1
	pr = bo + pq
	ps = cX - pq
	F1 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	hO = int32(int64(F1<<(uint(bH)%32)) + int64(hN))
	if 23 < uint32(bH) {
		goto eQ
	}
	pt = bH + 8
	if ps == 0 {
		goto eR
	}
	pu = 2
	pv = bo + pu
	pw = cX - pu
	F2 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	hP = int32(int64(F2<<(uint(pt)%32)) + int64(hO))
	if 15 < uint32(bH) {
		goto eS
	}
	px = bH + 16
	if pw == 0 {
		goto eT
	}
	py = 3
	pz = bo + py
	pA = cX - py
	F3 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+2)))
	hQ = int32(int64(F3<<(uint(px)%32)) + int64(hP))
	if 7 < uint32(bH) {
		goto eU
	}
	pB = bH + 24
	if pA == 0 {
		goto eV
	}
	pC = 4
	F4 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+3)))
	d5 = bo + pC
	d6 = cX - pC
	cY = int32(int64(F4<<(uint(pB)%32)) + int64(hQ))
	goto m
a6:
	if 31 < uint32(e) {
		d5 = d
		d6 = g
		cY = h
		goto m
	}
	bH = e
	bo = d
	cX = g
	hN = h
	goto ay
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bn
	if bn&255 != 8 {
		goto eW
	}
	if bn&57344 != 0 {
		goto eX
	}
	pn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if pn != 0 {
		goto eY
	}
eZ:
	if bn&512 == 0 {
		goto az
	}
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if FX&4 == 0 {
		goto az
	}
	po = 8
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(po)
	FY = int32(uint32(bn) >> (uint(po) % 32))
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(FY)
	FZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	F0 = Fn2092(m, FZ, i+12, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F0
az:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16182
	pp = 0
	bH = pp
	bo = d3
	cX = d4
	hN = pp
	goto ay
e0:
	if o7 == 0 {
		goto e1
	}
	pm = 2
	FU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	fs = e | 16
	d3 = d + pm
	d4 = g - pm
	bn = int32(int64(FU<<(uint(hF)%32)) + int64(hG))
	goto z
a4:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hH == 0 {
		goto dU
	}
	if 16 <= uint32(e) {
		d2 = e
		cm = d
		cn = g
		bm = h
		goto aA
	}
	if g == 0 {
		U = f
		V = l
		W = e
		X = d
		Y = c
		Z = h
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	hI = e + 8
	o8 = 1
	o9 = d + o8
	pa = g - o8
	FL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	hJ = int32(int64(FL<<(uint(e)%32)) + int64(h))
	if 7 < uint32(e) {
		goto e2
	}
	if pa == 0 {
		goto e3
	}
	pb = 2
	FM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	d2 = e | 16
	cm = d + pb
	cn = g - pb
	bm = int32(int64(FM<<(uint(hI)%32)) + int64(hJ))
aA:
	pc = 0
	if base.B2i32(hH&2 == pc)|base.B2i32(bm != 35615) == pc {
		goto e4
	}
	pf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if pf != 0 {
		goto e5
	}
e6:
	pg = 8
	FQ = base.I32_rem_u_s(bm<<(uint(pg)%32)&65280+int32(uint32(bm)>>(uint(pg)%32)), int32(31))
	ph = 0
	if base.B2i32(FQ == ph)&(hH&1) == ph {
		goto e7
	}
	if bm&15 != 8 {
		goto e8
	}
	pi = int32(uint32(bm) >> 4)
	hK = pi & 15
	if uint32(hK) <= 7 {
		goto e9
	}
fa:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8633937
	FT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = d2 - 4
	s = cm
	p = FT
	t = cn
	u = pi
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
a5:
	if 16 <= uint32(e) {
		fs = e
		d3 = d
		d4 = g
		bn = h
		goto z
	}
	if g == 0 {
		U = f
		V = l
		W = e
		X = d
		Y = c
		Z = h
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	hF = e + 8
	o5 = 1
	o6 = d + o5
	o7 = g - o5
	FK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	hG = int32(int64(FK<<(uint(e)%32)) + int64(h))
	if uint32(e) <= 7 {
		goto e0
	}
	fs = hF
	d3 = o6
	d4 = o7
	bn = hG
	goto z
a9:
	if 32 <= uint32(e) {
		eb = d
		ec = g
		c1 = h
		goto l
	}
	if g == 0 {
		U = f
		V = l
		W = e
		X = d
		Y = c
		Z = h
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	o2 = 1
	o3 = d + o2
	o4 = g - o2
	FJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	hE = int32(int64(FJ<<(uint(e)%32)) + int64(h))
	if uint32(e) <= 23 {
		goto ey
	}
	eb = o3
	ec = o4
	c1 = hE
	goto l
bb:
	if 14 <= uint32(e) {
		ip = e
		fC = d
		fD = g
		c5 = h
		goto w
	}
	if g == 0 {
		U = f
		V = l
		W = e
		X = d
		Y = c
		Z = h
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	hC = e + 8
	oZ = 1
	o0 = d + oZ
	o1 = g - oZ
	FI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	hD = int32(int64(FI<<(uint(e)%32)) + int64(h))
	if uint32(e) <= 5 {
		goto eg
	}
	ip = hC
	fC = o0
	fD = o1
	c5 = hD
	goto w
bi:
	FH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = e
	bb = d
	od = FH
	b1 = g
	dS = h
	cV = o
	goto aa
bd:
	FG = *(*int32)(unsafe.Add(a, uint32(c)+116))
	jJ = e
	jK = d
	jL = g
	jM = h
	jN = FG
	dj = n
	goto ak
be:
	FF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	mm = f
	mn = l
	dF = e
	e0 = d
	bC = c
	dG = g
	g3 = h
	cf = FF
	mo = j
	mp = k
	mq = n
	mr = o
	ms = i
	A9 = F
	Ba = aj
	Bb = aJ
	Bc = P
	Bd = A
	mt = q
	Be = ak
	Bf = aK
	Bg = ap
	Bh = aL
	goto aj
bf:
	FE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m2 = f
	m3 = l
	dK = e
	fc = d
	cg = c
	dL = g
	g7 = h
	ch = FE
	m4 = j
	m5 = k
	m6 = n
	m7 = o
	m8 = i
	B3 = F
	B4 = aj
	B5 = aJ
	B6 = P
	B7 = A
	m9 = q
	B8 = ak
	B9 = aK
	Ca = ap
	Cb = aL
	goto ai
e2:
	d2 = hI
	cm = o9
	cn = pa
	bm = hJ
	goto aA
e3:
	y = f
	H = l
	D = n
	L = hI
	N = o9
	z = c
	E = 0
	O = hJ
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
e4:
	FN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if FN == 0 {
		goto fb
	}
fc:
	fr = 0
	m.StepsLeft = b - 1
	pd = Fn2092(m, fr, fr, fr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = pd
	FO = 35615
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(FO)
	m.StepsLeft = b - 1
	FP = Fn2092(m, pd, i+12, 2)
	a = m.M
	b = m.StepsLeft
	pe = 16181
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = pe
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = FP
	r = 0
	s = cm
	p = pe
	t = cn
	u = fr
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
fb:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 15
	goto fc
e5:
	*(*int32)(unsafe.Add(a, uint32(pf)+48)) = -1
	goto e6
e7:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8605822
	FR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = d2
	s = cm
	p = FR
	t = cn
	u = bm
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
e8:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8706345
	FS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = d2
	s = cm
	p = FS
	t = cn
	u = bm
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
fd:
	if hL == 0 {
		goto fe
	}
ff:
	pk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = pk
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = int32(256) << (uint(hK) % 32)
	pl = 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = pl
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = pl
	if bm&8192 != 0 {
		goto fg
	}
	hM = 16191
fh:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hM
	r = pk
	s = cm
	p = hM
	t = cn
	u = 0
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
e9:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	pj = hK + 8
	if base.B2i32(hL == 0)|base.B2i32(uint32(pj) <= uint32(hL)) != 0 {
		goto fd
	}
	goto fa
fe:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pj
	goto ff
fg:
	hM = 16189
	goto fh
e1:
	y = f
	H = l
	D = n
	L = hF
	N = o6
	z = c
	E = 0
	O = hG
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eW:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8706345
	FV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = fs
	s = d3
	p = FV
	t = d4
	u = bn
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
eX:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8449498
	FW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = fs
	s = d3
	p = FW
	t = d4
	u = bn
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
eY:
	*(*int32)(unsafe.Add(a, uint32(pn))) = int32(uint32(bn)>>8) & 1
	goto eZ
eQ:
	d5 = pr
	d6 = ps
	cY = hO
	goto m
eR:
	y = f
	H = l
	D = n
	L = pt
	N = pr
	z = c
	E = 0
	O = hO
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eS:
	d5 = pv
	d6 = pw
	cY = hP
	goto m
eT:
	y = f
	H = l
	D = n
	L = px
	N = pv
	z = c
	E = 0
	O = hP
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eU:
	d5 = pz
	d6 = pA
	cY = hQ
	goto m
eV:
	U = f
	V = l
	W = pB
	X = pz
	Y = c
	Z = hQ
	aa = j
	ab = k
	ac = n
	ad = o
	ae = i
	af = q
	goto c
eO:
	*(*int32)(unsafe.Add(a, uint32(pD)+4)) = cY
	goto eP
eM:
	fu = pG
	fv = pH
	d8 = hS
	goto y
eN:
	U = f
	V = l
	W = pI
	X = pG
	Y = c
	Z = hS
	aa = j
	ab = k
	ac = n
	ad = o
	ae = i
	af = q
	goto c
eK:
	*(*int32)(unsafe.Add(a, uint32(hT)+12)) = int32(uint32(d8) >> 8)
	*(*int32)(unsafe.Add(a, uint32(hT)+8)) = d8 & 255
	goto eL
eJ:
	CZ = d
	C0 = e
	C1 = g
	C2 = h
	goto ag
eG:
	y = f
	H = l
	D = n
	L = d9
	N = c0
	z = c
	E = 0
	O = hW
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eH:
	hY = hV
	hZ = pM
	h0 = pN
	ea = hX
	goto x
eI:
	U = f
	V = l
	W = pO
	X = pM
	Y = c
	Z = hX
	aa = j
	ab = k
	ac = n
	ad = o
	ae = i
	af = q
	goto c
eE:
	*(*int32)(unsafe.Add(a, uint32(pQ)+20)) = ea
	goto eF
ez:
	y = f
	H = l
	D = n
	L = pS
	N = o3
	z = c
	E = 0
	O = hE
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eA:
	eb = pU
	ec = pV
	c1 = h1
	goto l
eB:
	y = f
	H = l
	D = n
	L = pW
	N = pU
	z = c
	E = 0
	O = h1
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eC:
	eb = pY
	ec = pZ
	c1 = h2
	goto l
eD:
	U = f
	V = l
	W = p0
	X = pY
	Y = c
	Z = h2
	aa = j
	ab = k
	ac = n
	ad = o
	ae = i
	af = q
	goto c
ex:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = fy
	*(*int32)(unsafe.Add(a, uint32(f))) = h4
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = h3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h5
	Go = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Go + (q - fy)
	bi = i
	bj = 2
	goto j
er:
	if ed == 0 {
		U = f
		V = l
		W = b2
		X = c2
		Y = c
		Z = ee
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	p6 = 1
	Gq = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	ia = b2 | 8
	ib = c2 + p6
	ic = ed - p6
	ef = int32(int64(Gq<<(uint(b2)%32)) + int64(ee))
	goto es
ev:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8660510
	ie = 16209
	goto as
eu:
	ie = 16196
	goto as
et:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 21474836489
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 9627648
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 9629696
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16199
	if l != 6 {
		goto ew
	}
	p7 = 3
	y = f
	H = l
	D = n
	L = ia - p7
	N = ib
	z = c
	E = ic
	O = int32(uint32(ef) >> (uint(p7) % 32))
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
ej:
	y = f
	H = l
	D = n
	L = c3
	N = d
	z = c
	E = 0
	O = ig
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
ek:
	co = qa
	cp = qb
	cq = ii
	eg = ih
	goto q
el:
	y = f
	H = l
	D = n
	L = ih
	N = qa
	z = c
	E = 0
	O = ii
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
em:
	co = qd
	cp = qe
	cq = ik
	eg = ij
	goto q
en:
	y = f
	H = l
	D = n
	L = ij
	N = qd
	z = c
	E = 0
	O = ik
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eo:
	co = qg
	cp = qh
	cq = im
	eg = il
	goto q
ep:
	y = f
	H = l
	D = n
	L = il
	N = qg
	z = c
	E = 0
	O = im
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eq:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8486472
	Gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = eg
	s = co
	p = Gw
	t = cp
	u = cq
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
ei:
	if uint32(in) < uint32(c4) {
		goto fi
	}
	io = c4
fj:
	if uint32(io) < uint32(j) {
		goto fk
	}
	bI = j
fl:
	if bI == 0 {
		goto fm
	}
	if bI != 0 {
		goto fn
	}
fo:
	Gx = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Gx - bI
	Gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = fA
	s = bI + eh
	p = Gy
	t = c4 - bI
	u = fB
	ag = j - bI
	ah = bI + k
	e = r
	d = s
	G = p
	g = t
	h = u
	j = ag
	k = ah
	goto a
fi:
	io = in
	goto fj
fk:
	bI = io
	goto fl
fm:
	y = f
	H = l
	D = n
	L = fA
	N = eh
	z = c
	E = c4
	O = fB
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
fn:
	base.MemoryCopy(m, k, eh, bI)
	goto fo
eh:
	y = f
	H = l
	D = n
	L = hC
	N = o0
	z = c
	E = 0
	O = hD
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
ef:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8484445
	GA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = qv
	s = fC
	p = GA
	t = fD
	u = qw
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
ed:
	if fE == 0 {
		U = f
		V = l
		W = c6
		X = ei
		Y = c
		Z = fF
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	qE = 1
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	qF = c6 | 8
	iu = ei + qE
	iv = fE - qE
	iw = int32(int64(GB<<(uint(c6)%32)) + int64(fF))
	goto ee
dV:
	sE = e
	sF = d
	sG = 0
	sH = g
	sI = h
	sJ = o
	goto ao
dW:
	ej = e
	c7 = g
	b3 = h
	c8 = d
	goto p
dX:
	ej = iz
	c7 = qO
	b3 = iA
	c8 = qN
	goto p
dY:
	y = f
	H = l
	D = n
	L = iz
	N = qN
	z = c
	E = 0
	O = iA
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
dZ:
	ej = iB
	c7 = qR
	b3 = iC
	c8 = qQ
	goto p
d0:
	y = f
	H = l
	D = n
	L = iB
	N = qQ
	z = c
	E = 0
	O = iC
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
d1:
	ej = iD
	c7 = qU
	b3 = iE
	c8 = qT
	goto p
d2:
	y = f
	H = l
	D = n
	L = iD
	N = qT
	z = c
	E = 0
	O = iE
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
d3:
	sy = iy
	sz = qW
	goto d9
d4:
	m.StepsLeft = b - 1
	GM = Fn2092(m, iF, cr, aW)
	a = m.M
	b = m.StepsLeft
	i6 = GM
	goto d8
d5:
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	iG = c9 + GN
	if 65520 < uint32(iG) {
		goto fp
	}
	iH = iG
fq:
	qX = iH + da
	qY = qX << 16
	if 65520 < uint32(qX) {
		goto fr
	}
	qZ = qY
fs:
	i5 = qZ | iH
	goto aq
fp:
	iH = iG - 65521
	goto fq
fr:
	qZ = qY + 983040
	goto fs
d6:
	if 16 <= uint32(aW) {
		goto ft
	}
	if aW == 0 {
		el = c9
		iW = da
		goto aB
	}
	rO = aW & 3
	if rO == 0 {
		goto fu
	}
	rP = aW
	iQ = cr
	rQ = c9
	rR = da
	rS = rO
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = 1
	rT = iQ + iR
	rU = rP - iR
	Hl = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	iS = rQ + Hl
	rV = iS + rR
	rW = rS - iR
	if rW != 0 {
		rP = rU
		iQ = rT
		rQ = iS
		rR = rV
		rS = rW
		goto fv
	}
	rX = rU
	rY = rT
	iT = iS
	iU = rV
fw:
	if uint32(aW) < 4 {
		el = iT
		iW = iU
		goto aB
	}
	rZ = rX
	dc = rY
	r0 = iT
	r1 = iU
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hm = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	r2 = r0 + Hm
	Hn = int32(*(*uint8)(unsafe.Add(a, uint32(dc+1))))
	r3 = r2 + Hn
	Ho = int32(*(*uint8)(unsafe.Add(a, uint32(dc+2))))
	r4 = r3 + Ho
	Hp = int32(*(*uint8)(unsafe.Add(a, uint32(dc+3))))
	iV = r4 + Hp
	r5 = iV + (r4 + (r3 + (r2 + r1)))
	r6 = 4
	r7 = rZ - r6
	if r7 != 0 {
		rZ = r7
		dc = dc + r6
		r0 = iV
		r1 = r5
		goto fx
	}
	el = iV
	iW = r5
aB:
	r8 = 65521
	Hq = base.I32_rem_u_s(iW, r8)
	if 65520 < uint32(el) {
		goto fy
	}
	r9 = el
fz:
	i5 = Hq<<16 | r9
	goto aq
aC:
	sw = sv<<16 | su
	goto d7
A:
	st = 65521
	Hw = base.I32_rem_u_s(i4, st)
	Hx = base.I32_rem_u_s(i3, st)
	su = Hx
	sv = Hw
	goto aC
aD:
	if uint32(ek) < 4 {
		i3 = i0
		i4 = i1
		goto A
	}
	sk = si
	dd = sj
	sl = i0
	sm = i1
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hs = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	sn = sl + Hs
	Ht = int32(*(*uint8)(unsafe.Add(a, uint32(dd+1))))
	so = sn + Ht
	Hu = int32(*(*uint8)(unsafe.Add(a, uint32(dd+2))))
	sp = so + Hu
	Hv = int32(*(*uint8)(unsafe.Add(a, uint32(dd+3))))
	i2 = sp + Hv
	sq = i2 + (sp + (so + (sn + sm)))
	sr = 4
	ss = sk - sr
	if ss != 0 {
		sk = ss
		dd = dd + sr
		sl = i2
		sm = sq
		goto fA
	}
	i3 = i2
	i4 = sq
	goto A
fB:
	sa = ek
	iX = iN
	sb = iO
	sc = iP
	sd = rN
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = 1
	se = iX + iY
	sf = sa - iY
	Hr = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	iZ = sb + Hr
	sg = iZ + sc
	sh = sd - iY
	if sh != 0 {
		sa = sf
		iX = se
		sb = iZ
		sc = sg
		sd = sh
		goto fC
	}
	si = sf
	sj = se
	i0 = iZ
	i1 = sg
	goto aD
ft:
	if 5552 <= uint32(aW) {
		goto fD
	}
	ro = cr
	rp = aW
	rq = c9
	rr = da
fE:
	aq = ro
	rs = rp
	rt = rq
	ru = rr
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G5 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	rv = rt + G5
	G6 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+1))))
	rw = rv + G6
	G7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+2))))
	rx = rw + G7
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+3))))
	ry = rx + G8
	G9 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+4))))
	rz = ry + G9
	Ha = int32(*(*uint8)(unsafe.Add(a, uint32(aq+5))))
	rA = rz + Ha
	Hb = int32(*(*uint8)(unsafe.Add(a, uint32(aq+6))))
	rB = rA + Hb
	Hc = int32(*(*uint8)(unsafe.Add(a, uint32(aq+7))))
	rC = rB + Hc
	Hd = int32(*(*uint8)(unsafe.Add(a, uint32(aq+8))))
	rD = rC + Hd
	He = int32(*(*uint8)(unsafe.Add(a, uint32(aq+9))))
	rE = rD + He
	Hf = int32(*(*uint8)(unsafe.Add(a, uint32(aq+10))))
	rF = rE + Hf
	Hg = int32(*(*uint8)(unsafe.Add(a, uint32(aq+11))))
	rG = rF + Hg
	Hh = int32(*(*uint8)(unsafe.Add(a, uint32(aq+12))))
	rH = rG + Hh
	Hi = int32(*(*uint8)(unsafe.Add(a, uint32(aq+13))))
	rI = rH + Hi
	Hj = int32(*(*uint8)(unsafe.Add(a, uint32(aq+14))))
	rJ = rI + Hj
	rK = 15
	Hk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+rK))))
	fI = rJ + Hk
	iM = rv + ru + rw + rx + ry + rz + rA + rB + rC + rD + rE + rF + rG + rH + rI + rJ + fI
	rL = 16
	rM = aq + rL
	fJ = rs - rL
	if uint32(rK) < uint32(fJ) {
		aq = rM
		rs = fJ
		rt = fI
		ru = iM
		goto fF
	}
	if fJ == 0 {
		i3 = fI
		i4 = iM
		goto A
	}
	iN = rM
	ek = fJ
	iO = fI
	iP = iM
fG:
	rN = ek & 3
	if rN != 0 {
		goto fB
	}
	si = ek
	sj = iN
	i0 = iO
	i1 = iP
	goto aD
fD:
	iI = cr
	q0 = aW
	q1 = c9
	q2 = da
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q3 = q1
	q4 = q2
	iJ = 0
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = iI + iJ
	GO = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	q5 = q3 + GO
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(aM+1))))
	q6 = q5 + GP
	GQ = int32(*(*uint8)(unsafe.Add(a, uint32(aM+2))))
	q7 = q6 + GQ
	GR = int32(*(*uint8)(unsafe.Add(a, uint32(aM+3))))
	q8 = q7 + GR
	GS = int32(*(*uint8)(unsafe.Add(a, uint32(aM+4))))
	q9 = q8 + GS
	GT = int32(*(*uint8)(unsafe.Add(a, uint32(aM+5))))
	ra = q9 + GT
	GU = int32(*(*uint8)(unsafe.Add(a, uint32(aM+6))))
	rb = ra + GU
	GV = int32(*(*uint8)(unsafe.Add(a, uint32(aM+7))))
	rc = rb + GV
	GW = int32(*(*uint8)(unsafe.Add(a, uint32(aM+8))))
	rd = rc + GW
	GX = int32(*(*uint8)(unsafe.Add(a, uint32(aM+9))))
	re = rd + GX
	GY = int32(*(*uint8)(unsafe.Add(a, uint32(aM+10))))
	rf = re + GY
	GZ = int32(*(*uint8)(unsafe.Add(a, uint32(aM+11))))
	rg = rf + GZ
	G1 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+12))))
	rh = rg + G1
	G2 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+13))))
	ri = rh + G2
	G3 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+14))))
	rj = ri + G3
	G4 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+15))))
	iK = rj + G4
	rk = q5 + q4 + q6 + q7 + q8 + q9 + ra + rb + rc + rd + re + rf + rg + rh + ri + rj + iK
	rl = iJ + 16
	if rl != 5552 {
		q3 = iK
		q4 = rk
		iJ = rl
		goto fI
	}
	rm = 65521
	fG = base.I32_rem_u_s(rk, rm)
	fH = base.I32_rem_u_s(iK, rm)
	rn = 5552
	iL = iI + rn
	db = q0 - rn
	if 5551 < uint32(db) {
		iI = iL
		q0 = db
		q1 = fH
		q2 = fG
		goto fH
	}
	if db == 0 {
		su = fH
		sv = fG
		goto aC
	}
	if uint32(db) < 16 {
		iN = iL
		ek = db
		iO = fH
		iP = fG
		goto fG
	}
	ro = iL
	rp = db
	rq = fH
	rr = fG
	goto fE
fu:
	rX = aW
	rY = cr
	iT = c9
	iU = da
	goto fw
fy:
	r9 = el - r8
	goto fz
ea:
	sB = b3
	goto eb
dk:
	sK = 3
	sL = cs & sK
	if sL != sK {
		goto fJ
	}
	jd = cs
fK:
	if uint32(cs) <= 15 {
		goto fL
	}
fM:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 19
	goto dl
fJ:
	jb = cs<<1 + 9629824
	sM = 0
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HB = int32(*(*uint16)(unsafe.Add(a, uint32(jb))))
	sN = 1
	HC = 0
	*(*uint16)(unsafe.Add(a, uint32(F+HB<<(uint(sN)%32)))) = uint16(HC)
	jc = sM + sN
	if sL^jc != 3 {
		jb = jb + 2
		sM = jc
		goto fN
	}
	jd = cs + jc
	goto fK
fL:
	sO = jd - 19
	de = jd<<1 + 9629824
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HD = int32(*(*uint16)(unsafe.Add(a, uint32(de))))
	fK = 1
	fL = 0
	*(*uint16)(unsafe.Add(a, uint32(F+HD<<(uint(fK)%32)))) = uint16(fL)
	HE = int32(*(*uint16)(unsafe.Add(a, uint32(de+2))))
	*(*uint16)(unsafe.Add(a, uint32(F+HE<<(uint(fK)%32)))) = uint16(fL)
	sP = 4
	HF = int32(*(*uint16)(unsafe.Add(a, uint32(de+sP))))
	*(*uint16)(unsafe.Add(a, uint32(F+HF<<(uint(fK)%32)))) = uint16(fL)
	HG = int32(*(*uint16)(unsafe.Add(a, uint32(de+6))))
	*(*uint16)(unsafe.Add(a, uint32(F+HG<<(uint(fK)%32)))) = uint16(fL)
	sQ = sO + sP
	if sQ != 0 {
		sO = sQ
		de = de + 8
		goto fO
	}
	goto fM
fP:
	if al != 0 {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16198
	um = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = um
	jJ = i7
	jK = i8
	jL = i9
	jM = ja
	jN = je
	dj = um
	goto ak
d:
	goto fP
aE:
	*(*int32)(unsafe.Add(a, uint32(ak))) = ul
	al = 0
	goto d
do:
	aX = 0
	HW = int32(*(*uint16)(unsafe.Add(a, uint32(v)+60)))
	if HW != 0 {
		goto fR
	}
	HX = int32(*(*uint16)(unsafe.Add(a, uint32(v)+58)))
	if HX != 0 {
		goto fS
	}
	HY = int32(*(*uint16)(unsafe.Add(a, uint32(v)+56)))
	if HY != 0 {
		goto fT
	}
	HZ = int32(*(*uint16)(unsafe.Add(a, uint32(v)+54)))
	if HZ != 0 {
		goto fU
	}
	H0 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+52)))
	if H0 != 0 {
		goto fV
	}
	H1 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+50)))
	if H1 != 0 {
		goto fW
	}
	H2 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+48)))
	if H2 != 0 {
		goto fX
	}
	H3 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+46)))
	if H3 != 0 {
		goto fY
	}
	H4 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+44)))
	if H4 != 0 {
		goto fZ
	}
	H5 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+42)))
	if H5 != 0 {
		goto f0
	}
	H6 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+40)))
	if H6 != 0 {
		goto f1
	}
	H7 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+38)))
	if H7 != 0 {
		goto f2
	}
	H8 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+36)))
	if H8 != 0 {
		goto f3
	}
	H9 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+34)))
	if H9 != 0 {
		goto f4
	}
	jj = *(*int32)(unsafe.Add(a, uint32(A)))
	s2 = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = jj + s2
	s3 = 320
	*(*uint16)(unsafe.Add(a, uint32(jj))) = uint16(s3)
	s4 = 0
	*(*uint16)(unsafe.Add(a, uint32(jj)+2)) = uint16(s4)
	jk = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = jk + s2
	*(*uint16)(unsafe.Add(a, uint32(jk)+2)) = uint16(s4)
	*(*uint16)(unsafe.Add(a, uint32(jk))) = uint16(s3)
	ul = 1
	goto aE
fR:
	ar = 14
	aY = aX
	goto i
fS:
	ar = 13
	aY = aX
	goto i
fT:
	ar = 12
	aY = aX
	goto i
fU:
	ar = 11
	aY = aX
	goto i
fV:
	ar = 10
	aY = aX
	goto i
fW:
	ar = 9
	aY = aX
	goto i
fX:
	ar = 8
	aY = aX
	goto i
fY:
	ar = 7
	aY = aX
	goto i
fZ:
	ar = 6
	aY = aX
	goto i
f0:
	ar = 5
	aY = aX
	goto i
f1:
	ar = 4
	aY = aX
	goto i
f2:
	ar = 3
	aY = aX
	goto i
f3:
	ar = 2
	aY = aX
	goto i
f4:
	ji = 1
	em = ji
	s7 = ji
	jo = aX
	bJ = ji
	s8 = 0
	goto dv
dp:
	jl = s0
	goto dq
dt:
	s6 = jl
	goto du
dw:
	tA = base.B2i32(tz != jo)
	goto dx
dz:
	jp = 1
	tP = v + tO<<(uint(jp)%32)
	tQ = int32(*(*uint16)(unsafe.Add(a, uint32(tP))))
	Ic = tQ + jp
	*(*uint16)(unsafe.Add(a, uint32(tP))) = uint16(Ic)
	*(*uint16)(unsafe.Add(a, uint32(P+tQ<<(uint(jp)%32)))) = uint16(fQ)
	goto dA
dB:
	fR = 1
	tS = v + tR<<(uint(fR)%32)
	tT = int32(*(*uint16)(unsafe.Add(a, uint32(tS))))
	Id = tT + fR
	*(*uint16)(unsafe.Add(a, uint32(tS))) = uint16(Id)
	Ie = fQ + fR
	*(*uint16)(unsafe.Add(a, uint32(P+tT<<(uint(fR)%32)))) = uint16(Ie)
	goto dC
dG:
	if 9 < uint32(bJ) {
		al = 1
		goto d
	}
	dh = bc
	fT = 9627520
	fU = 9627584
	fV = 1
	fW = bc
	goto v
dF:
	if 9 < uint32(bJ) {
		al = 1
		goto d
	}
	dh = 257
	fT = 9627392
	fU = 9627456
	fV = bc
	fW = 1
	goto v
dE:
	dh = 20
	fT = bc
	fU = bc
	fV = bc
	fW = bc
	goto v
f5:
	if cu != 0 {
		goto f6
	}
f7:
	Iq = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Iq + js<<2
	ul = bJ
	goto aE
dI:
	ju = 0
	jv = 96
	goto an
dL:
	cu = (di-jz)&eo + di
	goto dM
dN:
	if em == ct {
		goto f5
	}
	ub = 1
	Ik = int32(*(*uint16)(unsafe.Add(a, uint32(P+f0<<(uint(ub)%32)))))
	Il = int32(*(*uint16)(unsafe.Add(a, uint32(F+Ik<<(uint(ub)%32)))))
	bK = Il
	goto dO
dP:
	eq = en
	goto dQ
dR:
	jB = bK
	ue = ud
	jC = df + -32 + bK<<1
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Im = int32(*(*uint16)(unsafe.Add(a, uint32(jC))))
	uf = ue - Im
	if 0 < uf {
		goto f9
	}
	jD = jB - eq
ga:
	ui = int32(1) << (uint(jD) % 32)
	jE = jD
	goto dS
f9:
	ug = 1
	uh = jB + ug
	if uint32(uh) < uint32(em) {
		jB = uh
		ue = uf << (uint(ug) % 32)
		jC = jC + 2
		goto f8
	}
	jD = em - eq
	goto ga
f6:
	jI = fX + cu<<2
	Io = 0
	*(*uint16)(unsafe.Add(a, uint32(jI)+2)) = uint16(Io)
	*(*uint8)(unsafe.Add(a, uint32(jI)+1)) = uint8(jx)
	Ip = 64
	*(*uint8)(unsafe.Add(a, uint32(jI))) = uint8(Ip)
	goto f7
fQ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8449473
	Ir = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = i7
	s = i8
	p = Ir
	t = i9
	u = ja
	Q = al
	e = r
	d = s
	G = p
	g = t
	h = u
	n = Q
	goto a
cH:
	un = -1
	It = *(*int32)(unsafe.Add(a, uint32(c)+96))
	uo = int32(int64(un<<(uint(It)%32)) ^ int64(un))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+88))
	er = jJ
	f1 = jK
	es = jL
	f2 = jM
	bM = jN
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	up = f2 & uo
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(jP+up<<2)+1)))
	if uint32(uq) <= uint32(er) {
		goto gc
	}
	jQ = f1
	jR = es
	jS = f2
	jT = er
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jR == 0 {
		goto b4
	}
	Iu = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	ur = 1
	us = jQ + ur
	ut = jR - ur
	jU = jT + 8
	jV = int32(int64(jS) + int64(Iu<<(uint(jT)%32)))
	uu = jV & uo
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(jP+uu<<2)+1)))
	if uint32(jU) < uint32(uv) {
		jQ = us
		jR = ut
		jS = jV
		jT = jU
		goto gd
	}
	b5 = us
	b6 = ut
	b7 = jV
	bk = jU
	bd = uv
	uw = uu
ge:
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(jP+uw<<2)+2)))
	if uint32(jW) <= 15 {
		goto gf
	}
	switch jW - 16 {
	case 0:
		goto gg
	case 1:
		goto gh
	default:
	}
	uT = bd + 7
	if uint32(bk) < uint32(uT) {
		goto gi
	}
	uY = b5
	uZ = b6
	u0 = b7
	u1 = bk
gj:
	u2 = 7
	u3 = int32(uint32(u0) >> (uint(bd) % 32))
	u4 = uY
	u5 = u1 - bd - u2
	u6 = uZ
	u7 = int32(uint32(u3) >> (uint(u2) % 32))
	u8 = u3&127 + 11
gk:
	ka = u4
	kb = u5
	kc = u6
	kd = u7
	dk = u8
	dl = 0
gl:
	if uint32(jO) < uint32(bM+dk) {
		goto bX
	}
	ke = dk & 3
	if ke == 0 {
		goto gm
	}
	kf = F + bM<<1
	u9 = ke
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(kf))) = uint16(dl)
	va = u9 - 1
	if va != 0 {
		kf = kf + 2
		u9 = va
		goto gn
	}
	vb = dk & 252
	f9 = ke + bM
gp:
	if 4 <= uint32(dk) {
		goto gq
	}
	kg = f9
gr:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = kg
	kh = ka
	ki = kb
	kj = kc
	kk = kd
	kl = kg
gs:
	if uint32(kl) < uint32(jO) {
		er = ki
		f1 = kh
		es = kj
		f2 = kk
		bM = kl
		goto gb
	}
	dn = ki
	do = kh
	dp = kj
	dq = kk
	goto cI
gc:
	b5 = f1
	b6 = es
	b7 = f2
	bk = er
	bd = uq
	uw = up
	goto ge
gf:
	ux = 1
	uy = bM + ux
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = uy
	*(*uint16)(unsafe.Add(a, uint32(F+bM<<(uint(ux)%32)))) = uint16(jW)
	kh = b5
	ki = bk - bd
	kj = b6
	kk = int32(uint32(b7) >> (uint(bd) % 32))
	kl = uy
	goto gs
gh:
	uJ = bd + 3
	if uint32(bk) < uint32(uJ) {
		goto gt
	}
	uO = b5
	uP = b6
	uQ = b7
	uR = bk
gu:
	j6 = 3
	uS = int32(uint32(uQ) >> (uint(bd) % 32))
	u4 = uO
	u5 = uR - bd - j6
	u6 = uP
	u7 = int32(uint32(uS) >> (uint(j6) % 32))
	u8 = uS&7 + j6
	goto gk
gg:
	uz = bd + 2
	if uint32(bk) < uint32(uz) {
		goto gv
	}
	j0 = b5
	j1 = b6
	uE = b7
	uF = bk
gw:
	uG = uF - bd
	j2 = int32(uint32(uE) >> (uint(bd) % 32))
	if bM == 0 {
		goto gx
	}
	uH = 2
	uI = 3
	Ix = int32(*(*uint16)(unsafe.Add(a, uint32(aL+bM<<1))))
	ka = j0
	kb = uG - uH
	kc = j1
	kd = int32(uint32(j2) >> (uint(uH) % 32))
	dk = j2&uI + uI
	dl = Ix
	goto gl
gv:
	f3 = b5
	jX = b6
	jY = b7
	f4 = bk
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jX == 0 {
		nN = f3
		nO = jY
		nP = f4
		goto t
	}
	uA = 1
	uB = jX - uA
	Iv = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	uC = int32(int64(Iv<<(uint(f4)%32)) + int64(jY))
	uD = f3 + uA
	jZ = f4 + 8
	if uint32(jZ) < uint32(uz) {
		f3 = uD
		jX = uB
		jY = uC
		f4 = jZ
		goto gy
	}
	j0 = uD
	j1 = uB
	uE = uC
	uF = jZ
	goto gw
gx:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8457732
	Iw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = uG
	s = j0
	p = Iw
	t = j1
	u = j2
	Q = dj
	e = r
	d = s
	G = p
	g = t
	h = u
	n = Q
	goto a
gt:
	f5 = b5
	j3 = b6
	j4 = b7
	f6 = bk
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j3 == 0 {
		nN = f5
		nO = j4
		nP = f6
		goto t
	}
	uK = 1
	uL = j3 - uK
	Iy = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	uM = int32(int64(Iy<<(uint(f6)%32)) + int64(j4))
	uN = f5 + uK
	j5 = f6 + 8
	if uint32(j5) < uint32(uJ) {
		f5 = uN
		j3 = uL
		j4 = uM
		f6 = j5
		goto gz
	}
	uO = uN
	uP = uL
	uQ = uM
	uR = j5
	goto gu
gi:
	f7 = b5
	j7 = b6
	j8 = b7
	f8 = bk
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j7 == 0 {
		nN = f7
		nO = j8
		nP = f8
		goto t
	}
	uU = 1
	uV = j7 - uU
	Iz = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	uW = int32(int64(Iz<<(uint(f8)%32)) + int64(j8))
	uX = f7 + uU
	j9 = f8 + 8
	if uint32(j9) < uint32(uT) {
		f7 = uX
		j7 = uV
		j8 = uW
		f8 = j9
		goto gA
	}
	uY = uX
	uZ = uV
	u0 = uW
	u1 = j9
	goto gj
gm:
	vb = dk
	f9 = bM
	goto gp
gq:
	dm = c + f9<<1
	vc = vb
	vd = f9
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(dm+130))) = uint16(dl)
	*(*uint16)(unsafe.Add(a, uint32(dm+128))) = uint16(dl)
	*(*uint16)(unsafe.Add(a, uint32(dm+126))) = uint16(dl)
	*(*uint16)(unsafe.Add(a, uint32(dm+124))) = uint16(dl)
	ve = 4
	vf = vd + ve
	vg = vc - ve
	if vg != 0 {
		dm = dm + 8
		vc = vg
		vd = vf
		goto gB
	}
	kg = vf
	goto gr
cJ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8604942
	IB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = dn
	s = do
	p = IB
	t = dp
	u = dq
	Q = dj
	e = r
	d = s
	G = p
	g = t
	h = u
	n = Q
	goto a
aF:
	aQ = -1
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(w)+34)))
	if 2 < uint32(gc) {
		am = aQ
		goto e
	}
	vC = int32(*(*uint16)(unsafe.Add(a, uint32(w)+36)))
	vD = (4-gc<<1)&65534 - vC
	if vD < 0 {
		am = aQ
		goto e
	}
	vE = int32(*(*uint16)(unsafe.Add(a, uint32(w)+38)))
	vF = vD<<1 - vE
	if vF < 0 {
		am = aQ
		goto e
	}
	vG = int32(*(*uint16)(unsafe.Add(a, uint32(w)+40)))
	vH = vF<<1 - vG
	if vH < 0 {
		am = aQ
		goto e
	}
	vI = int32(*(*uint16)(unsafe.Add(a, uint32(w)+42)))
	vJ = vH<<1 - vI
	if vJ < 0 {
		am = aQ
		goto e
	}
	vK = int32(*(*uint16)(unsafe.Add(a, uint32(w)+44)))
	vL = vJ<<1 - vK
	if vL < 0 {
		am = aQ
		goto e
	}
	vM = int32(*(*uint16)(unsafe.Add(a, uint32(w)+46)))
	vN = vL<<1 - vM
	if vN < 0 {
		am = aQ
		goto e
	}
	vO = int32(*(*uint16)(unsafe.Add(a, uint32(w)+48)))
	vP = vN<<1 - vO
	if vP < 0 {
		am = aQ
		goto e
	}
	vQ = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	vR = vP<<1 - vQ
	if vR < 0 {
		am = aQ
		goto e
	}
	vS = int32(*(*uint16)(unsafe.Add(a, uint32(w)+52)))
	vT = vR<<1 - vS
	if vT < 0 {
		am = aQ
		goto e
	}
	vU = int32(*(*uint16)(unsafe.Add(a, uint32(w)+54)))
	vV = vT<<1 - vU
	if vV < 0 {
		am = aQ
		goto e
	}
	vW = int32(*(*uint16)(unsafe.Add(a, uint32(w)+56)))
	vX = vV<<1 - vW
	if vX < 0 {
		am = aQ
		goto e
	}
	vY = int32(*(*uint16)(unsafe.Add(a, uint32(w)+58)))
	vZ = vX<<1 - vY
	if vZ < 0 {
		am = aQ
		goto e
	}
	v0 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+60)))
	v1 = vZ<<1 - v0
	if v1 < 0 {
		am = aQ
		goto e
	}
	v2 = v1 << 1
	if 0|vB != 0 {
		goto gC
	}
	v3 = 0
gD:
	if base.B2i32(uint32(v2) < uint32(kv))|v3 != 0 {
		am = aQ
		goto e
	}
	gd = 0
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(gd)
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(gc)
	v4 = gc + vC
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(v4)
	v5 = v4 + vE
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(v5)
	v6 = v5 + vG
	*(*uint16)(unsafe.Add(a, uint32(w)+10)) = uint16(v6)
	v7 = v6 + vI
	*(*uint16)(unsafe.Add(a, uint32(w)+12)) = uint16(v7)
	v8 = v7 + vK
	*(*uint16)(unsafe.Add(a, uint32(w)+14)) = uint16(v8)
	v9 = v8 + vM
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(v9)
	wa = v9 + vO
	*(*uint16)(unsafe.Add(a, uint32(w)+18)) = uint16(wa)
	wb = wa + vQ
	*(*uint16)(unsafe.Add(a, uint32(w)+20)) = uint16(wb)
	wc = wb + vS
	*(*uint16)(unsafe.Add(a, uint32(w)+22)) = uint16(wc)
	wd = wc + vU
	*(*uint16)(unsafe.Add(a, uint32(w)+24)) = uint16(wd)
	we = wd + vW
	*(*uint16)(unsafe.Add(a, uint32(w)+26)) = uint16(we)
	wf = we + vY
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(wf)
	I7 = wf + v0
	*(*uint16)(unsafe.Add(a, uint32(w)+30)) = uint16(I7)
	if bL == gd {
		goto B
	}
	if bL != 1 {
		goto gE
	}
	ky = gd
gF:
	wm = int32(*(*uint16)(unsafe.Add(a, uint32(F+ky<<1))))
	if wm == 0 {
		goto B
	}
	kz = 1
	wn = w + wm<<(uint(kz)%32)
	wo = int32(*(*uint16)(unsafe.Add(a, uint32(wn))))
	Jb = wo + kz
	*(*uint16)(unsafe.Add(a, uint32(wn))) = uint16(Jb)
	*(*uint16)(unsafe.Add(a, uint32(P+wo<<(uint(kz)%32)))) = uint16(ky)
B:
	be = 0
	switch int32(1) {
	case 0:
		goto gG
	case 1:
		goto gH
	case 2:
		goto gI
	default:
		dt = be
		gh = be
		gi = be
		gj = be
		gk = be
	}
C:
	wp = 1
	wq = wp << (uint(bN) % 32)
	Jc = *(*int32)(unsafe.Add(a, uint32(A)))
	kA = 0
	wr = vA
	ws = kA
	eu = kA
	wt = bN
	wu = -1
	kB = wq
	gl = Jc
	wv = kA
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = int32(1) << (uint(wt) % 32)
	cv = wr
	ev = ws
	gm = wv
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ww = 1
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(P+gm<<(uint(ww)%32)))))
	if uint32(gn+ww) < uint32(dt) {
		kD = gn
		kE = 0
		goto aH
	}
	if uint32(gn) < uint32(dt) {
		goto gK
	}
	wx = (gn - dt) << 1
	Jd = int32(*(*uint16)(unsafe.Add(a, uint32(gh+wx))))
	Je = int32(*(*uint8)(unsafe.Add(a, uint32(wx+gi))))
	kD = Jd
	kE = Je
aH:
	kF = 2
	kG = cv - eu
	kH = int32(-1) << (uint(kG) % 32)
	wy = kC
	ew = gl + (int32(uint32(ev)>>(uint(eu)%32))<<(uint(kF)%32) + int32(int64(kC)+int64(kH))<<(uint(kF)%32))
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(ew))) = uint8(kE)
	*(*uint16)(unsafe.Add(a, uint32(ew+2))) = uint16(kD)
	*(*uint8)(unsafe.Add(a, uint32(ew+1))) = uint8(kG)
	wz = int32(int64(wy) + int64(kH))
	if wz != 0 {
		wy = wz
		ew = ew + kH<<(uint(kF)%32)
		goto gL
	}
	wA = 1
	du = wA << (uint(cv-wA) % 32)
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if du&ev != 0 {
		du = int32(uint32(du) >> 1)
		goto gM
	}
	kI = 1
	wB = dr + -32 + cv<<(uint(kI)%32)
	Jf = int32(*(*uint16)(unsafe.Add(a, uint32(wB))))
	wC = Jf - kI
	*(*uint16)(unsafe.Add(a, uint32(wB))) = uint16(wC)
	if du != 0 {
		goto gN
	}
	cw = 0
gO:
	gp = gm + 1
	if wC&65535 == 0 {
		goto gP
	}
	bO = cv
gQ:
	if uint32(bO) <= uint32(bN) {
		cv = bO
		ev = cw
		gm = gp
		goto aG
	}
	kJ = cw & (wq - wp)
	if kJ == wu {
		cv = bO
		ev = cw
		gm = gp
		goto aG
	}
	if eu != 0 {
		goto gR
	}
	ex = bN
gS:
	wE = bO - ex
	wF = int32(1) << (uint(wE) % 32)
	if uint32(bO) < uint32(et) {
		goto gT
	}
	wK = wF
	kN = wE
gU:
	kO = wK + kB
	if gk&base.B2i32(852 < uint32(kO))|gj&base.B2i32(592 < uint32(kO)) != 0 {
		am = 1
		goto e
	}
	wL = *(*int32)(unsafe.Add(a, uint32(A)))
	kP = 2
	kQ = wL + kJ<<(uint(kP)%32)
	*(*uint8)(unsafe.Add(a, uint32(kQ)+1)) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(kQ))) = uint8(kN)
	wM = gl + kC<<(uint(kP)%32)
	Jj = int32(uint32(wM-wL) >> (uint(kP) % 32))
	*(*uint16)(unsafe.Add(a, uint32(kQ)+2)) = uint16(Jj)
	wr = bO
	ws = cw
	eu = ex
	wt = kN
	wu = kJ
	kB = kO
	gl = wM
	wv = gp
	goto gJ
g:
	if uint32(aP) < uint32(as) {
		goto gV
	}
	ks = as
gW:
	kt = dr + -32 | 2
	ku = 1
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I6 = int32(*(*uint16)(unsafe.Add(a, uint32(kt))))
	if I6 != 0 {
		gb = ku
		goto gY
	}
	vy = ku + 1
	if as != vy {
		kt = kt + 2
		ku = vy
		goto gX
	}
	gb = as
gY:
	if uint32(gb) < uint32(ks) {
		goto gZ
	}
	vz = gb
g0:
	et = as
	vA = gb
	kv = a1
	bN = vz
	vB = 1
	goto aF
cK:
	vi = bL & 3
	if 4 <= uint32(bL) {
		goto g1
	}
	vp = vh
g2:
	kn = F + vp<<1
	vq = vi
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IO = int32(*(*uint16)(unsafe.Add(a, uint32(kn))))
	ko = 1
	vr = dr + -32 + IO<<(uint(ko)%32)
	IP = int32(*(*uint16)(unsafe.Add(a, uint32(vr))))
	IQ = IP + ko
	*(*uint16)(unsafe.Add(a, uint32(vr))) = uint16(IQ)
	vs = vq - ko
	if vs != 0 {
		kn = kn + 2
		vq = vs
		goto g3
	}
g4:
	vt = *(*int32)(unsafe.Add(a, uint32(ak)))
	vu = int32(*(*uint16)(unsafe.Add(a, uint32(w)+62)))
	if vu == 0 {
		aZ = vt
		goto cL
	}
	aP = vt
	as = 15
	a1 = vu
	goto g
g1:
	ds = F
	vj = vh
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = dr + -32
	IC = int32(*(*uint16)(unsafe.Add(a, uint32(ds))))
	b8 = 1
	vk = ga + IC<<(uint(b8)%32)
	ID = int32(*(*uint16)(unsafe.Add(a, uint32(vk))))
	IE = ID + b8
	*(*uint16)(unsafe.Add(a, uint32(vk))) = uint16(IE)
	IF = int32(*(*uint16)(unsafe.Add(a, uint32(ds+2))))
	vl = IF<<(uint(b8)%32) + ga
	IG = int32(*(*uint16)(unsafe.Add(a, uint32(vl))))
	IH = IG + b8
	*(*uint16)(unsafe.Add(a, uint32(vl))) = uint16(IH)
	vm = 4
	II = int32(*(*uint16)(unsafe.Add(a, uint32(ds+vm))))
	vn = II<<(uint(b8)%32) + ga
	IJ = int32(*(*uint16)(unsafe.Add(a, uint32(vn))))
	IK = IJ + b8
	*(*uint16)(unsafe.Add(a, uint32(vn))) = uint16(IK)
	IL = int32(*(*uint16)(unsafe.Add(a, uint32(ds+6))))
	vo = IL<<(uint(b8)%32) + ga
	IM = int32(*(*uint16)(unsafe.Add(a, uint32(vo))))
	IN = IM + b8
	*(*uint16)(unsafe.Add(a, uint32(vo))) = uint16(IN)
	km = vj + vm
	if bL&-4 != km {
		ds = ds + 8
		vj = km
		goto g5
	}
	if vi == 0 {
		goto g4
	}
	vp = km
	goto g2
cM:
	aP = aZ
	as = 14
	a1 = a0
	goto g
cN:
	aP = aZ
	as = 13
	a1 = a0
	goto g
cO:
	aP = aZ
	as = 12
	a1 = a0
	goto g
cP:
	aP = aZ
	as = 11
	a1 = a0
	goto g
cQ:
	aP = aZ
	as = 10
	a1 = a0
	goto g
cR:
	aP = aZ
	as = 9
	a1 = a0
	goto g
cS:
	aP = aZ
	as = 8
	a1 = a0
	goto g
cT:
	aP = aZ
	as = 7
	a1 = a0
	goto g
cU:
	aP = aZ
	as = 6
	a1 = a0
	goto g
cV:
	aP = aZ
	as = 5
	a1 = a0
	goto g
cW:
	aP = aZ
	as = 4
	a1 = a0
	goto g
cX:
	aP = aZ
	as = 3
	a1 = a0
	goto g
cY:
	aP = aZ
	as = 2
	a1 = a0
	goto g
cZ:
	kp = 1
	et = kp
	vA = kp
	kv = a0
	bN = kp
	vB = 0
	goto aF
gV:
	ks = aP
	goto gW
gZ:
	vz = ks
	goto g0
gC:
	v3 = base.B2i32(v2 != kv)
	goto gD
gE:
	ge = F
	gf = gd
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wg = int32(*(*uint16)(unsafe.Add(a, uint32(ge))))
	if wg != 0 {
		goto g7
	}
g8:
	wj = int32(*(*uint16)(unsafe.Add(a, uint32(ge+2))))
	if wj != 0 {
		goto g9
	}
ha:
	kx = gf + 2
	if bL&-2 != kx {
		ge = ge + 4
		gf = kx
		goto g6
	}
	if bL&1 == 0 {
		goto B
	}
	ky = kx
	goto gF
g7:
	kw = 1
	wh = w + wg<<(uint(kw)%32)
	wi = int32(*(*uint16)(unsafe.Add(a, uint32(wh))))
	I8 = wi + kw
	*(*uint16)(unsafe.Add(a, uint32(wh))) = uint16(I8)
	*(*uint16)(unsafe.Add(a, uint32(P+wi<<(uint(kw)%32)))) = uint16(gf)
	goto g8
g9:
	gg = 1
	wk = w + wj<<(uint(gg)%32)
	wl = int32(*(*uint16)(unsafe.Add(a, uint32(wk))))
	I9 = wl + gg
	*(*uint16)(unsafe.Add(a, uint32(wk))) = uint16(I9)
	Ja = gf + gg
	*(*uint16)(unsafe.Add(a, uint32(P+wl<<(uint(gg)%32)))) = uint16(Ja)
	goto ha
gI:
	if 9 < uint32(bN) {
		am = 1
		goto e
	}
	dt = be
	gh = 9627520
	gi = 9627584
	gj = 1
	gk = be
	goto C
gH:
	if 9 < uint32(bN) {
		am = 1
		goto e
	}
	dt = 257
	gh = 9627392
	gi = 9627456
	gj = be
	gk = 1
	goto C
gG:
	dt = 20
	gh = be
	gi = be
	gj = be
	gk = be
	goto C
hb:
	if cw != 0 {
		goto hc
	}
hd:
	Jm = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Jm + kB<<2
	wN = bN
	goto c0
gK:
	kD = 0
	kE = 96
	goto aH
gN:
	cw = (du-kI)&ev + du
	goto gO
gP:
	if et == cv {
		goto hb
	}
	wD = 1
	Jg = int32(*(*uint16)(unsafe.Add(a, uint32(P+gp<<(uint(wD)%32)))))
	Jh = int32(*(*uint16)(unsafe.Add(a, uint32(F+Jg<<(uint(wD)%32)))))
	bO = Jh
	goto gQ
gR:
	ex = eu
	goto gS
gT:
	kK = bO
	wG = wF
	kL = dr + -32 + bO<<1
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ji = int32(*(*uint16)(unsafe.Add(a, uint32(kL))))
	wH = wG - Ji
	if 0 < wH {
		goto hf
	}
	kM = kK - ex
hg:
	wK = int32(1) << (uint(kM) % 32)
	kN = kM
	goto gU
hf:
	wI = 1
	wJ = kK + wI
	if uint32(wJ) < uint32(et) {
		kK = wJ
		wG = wH << (uint(wI) % 32)
		kL = kL + 2
		goto he
	}
	kM = et - ex
	goto hg
hc:
	kR = gl + cw<<2
	Jk = 0
	*(*uint16)(unsafe.Add(a, uint32(kR)+2)) = uint16(Jk)
	*(*uint8)(unsafe.Add(a, uint32(kR)+1)) = uint8(kG)
	Jl = 64
	*(*uint8)(unsafe.Add(a, uint32(kR))) = uint8(Jl)
	goto hd
c1:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8449445
	Jn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = dn
	s = do
	p = Jn
	t = dp
	u = dq
	Q = am
	e = r
	d = s
	G = p
	g = t
	h = u
	n = Q
	goto a
aI:
	aS = -1
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(x)+34)))
	if 2 < uint32(gs) {
		an = aS
		goto f
	}
	w9 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+36)))
	xa = (4-gs<<1)&65534 - w9
	if xa < 0 {
		an = aS
		goto f
	}
	xb = int32(*(*uint16)(unsafe.Add(a, uint32(x)+38)))
	xc = xa<<1 - xb
	if xc < 0 {
		an = aS
		goto f
	}
	xd = int32(*(*uint16)(unsafe.Add(a, uint32(x)+40)))
	xe = xc<<1 - xd
	if xe < 0 {
		an = aS
		goto f
	}
	xf = int32(*(*uint16)(unsafe.Add(a, uint32(x)+42)))
	xg = xe<<1 - xf
	if xg < 0 {
		an = aS
		goto f
	}
	xh = int32(*(*uint16)(unsafe.Add(a, uint32(x)+44)))
	xi = xg<<1 - xh
	if xi < 0 {
		an = aS
		goto f
	}
	xj = int32(*(*uint16)(unsafe.Add(a, uint32(x)+46)))
	xk = xi<<1 - xj
	if xk < 0 {
		an = aS
		goto f
	}
	xl = int32(*(*uint16)(unsafe.Add(a, uint32(x)+48)))
	xm = xk<<1 - xl
	if xm < 0 {
		an = aS
		goto f
	}
	xn = int32(*(*uint16)(unsafe.Add(a, uint32(x)+50)))
	xo = xm<<1 - xn
	if xo < 0 {
		an = aS
		goto f
	}
	xp = int32(*(*uint16)(unsafe.Add(a, uint32(x)+52)))
	xq = xo<<1 - xp
	if xq < 0 {
		an = aS
		goto f
	}
	xr = int32(*(*uint16)(unsafe.Add(a, uint32(x)+54)))
	xs = xq<<1 - xr
	if xs < 0 {
		an = aS
		goto f
	}
	xt = int32(*(*uint16)(unsafe.Add(a, uint32(x)+56)))
	xu = xs<<1 - xt
	if xu < 0 {
		an = aS
		goto f
	}
	xv = int32(*(*uint16)(unsafe.Add(a, uint32(x)+58)))
	xw = xu<<1 - xv
	if xw < 0 {
		an = aS
		goto f
	}
	xx = int32(*(*uint16)(unsafe.Add(a, uint32(x)+60)))
	xy = xw<<1 - xx
	if xy < 0 {
		an = aS
		goto f
	}
	xz = xy << 1
	if 0|w8 != 0 {
		goto hh
	}
	xA = 0
hi:
	if base.B2i32(uint32(xz) < uint32(k1))|xA != 0 {
		an = aS
		goto f
	}
	gt = 0
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(gt)
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(gs)
	xB = gs + w9
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(xB)
	xC = xB + xb
	*(*uint16)(unsafe.Add(a, uint32(x)+8)) = uint16(xC)
	xD = xC + xd
	*(*uint16)(unsafe.Add(a, uint32(x)+10)) = uint16(xD)
	xE = xD + xf
	*(*uint16)(unsafe.Add(a, uint32(x)+12)) = uint16(xE)
	xF = xE + xh
	*(*uint16)(unsafe.Add(a, uint32(x)+14)) = uint16(xF)
	xG = xF + xj
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(xG)
	xH = xG + xl
	*(*uint16)(unsafe.Add(a, uint32(x)+18)) = uint16(xH)
	xI = xH + xn
	*(*uint16)(unsafe.Add(a, uint32(x)+20)) = uint16(xI)
	xJ = xI + xp
	*(*uint16)(unsafe.Add(a, uint32(x)+22)) = uint16(xJ)
	xK = xJ + xr
	*(*uint16)(unsafe.Add(a, uint32(x)+24)) = uint16(xK)
	xL = xK + xt
	*(*uint16)(unsafe.Add(a, uint32(x)+26)) = uint16(xL)
	xM = xL + xv
	*(*uint16)(unsafe.Add(a, uint32(x)+28)) = uint16(xM)
	JV = xM + xx
	*(*uint16)(unsafe.Add(a, uint32(x)+30)) = uint16(JV)
	if b9 == gt {
		goto D
	}
	if b9 != 1 {
		goto hj
	}
	k4 = gt
hk:
	xT = int32(*(*uint16)(unsafe.Add(a, uint32(ey+k4<<1))))
	if xT == 0 {
		goto D
	}
	k5 = 1
	xU = x + xT<<(uint(k5)%32)
	xV = int32(*(*uint16)(unsafe.Add(a, uint32(xU))))
	JZ = xV + k5
	*(*uint16)(unsafe.Add(a, uint32(xU))) = uint16(JZ)
	*(*uint16)(unsafe.Add(a, uint32(P+xV<<(uint(k5)%32)))) = uint16(k4)
D:
	bf = 0
	switch int32(2) {
	case 0:
		goto hl
	case 1:
		goto hm
	case 2:
		goto hn
	default:
		dx = bf
		gx = bf
		gy = bf
		gz = bf
		gA = bf
	}
E:
	xW = 1
	xX = xW << (uint(bP) % 32)
	J0 = *(*int32)(unsafe.Add(a, uint32(A)))
	k6 = 0
	xY = w7
	xZ = k6
	eA = k6
	x0 = bP
	x1 = -1
	k7 = xX
	gB = J0
	x2 = k6
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = int32(1) << (uint(x0) % 32)
	cx = xY
	eB = xZ
	gC = x2
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x3 = 1
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(P+gC<<(uint(x3)%32)))))
	if uint32(gD+x3) < uint32(dx) {
		k9 = gD
		la = 0
		goto aK
	}
	if uint32(gD) < uint32(dx) {
		goto hp
	}
	x4 = (gD - dx) << 1
	J1 = int32(*(*uint16)(unsafe.Add(a, uint32(gx+x4))))
	J2 = int32(*(*uint8)(unsafe.Add(a, uint32(x4+gy))))
	k9 = J1
	la = J2
aK:
	lb = 2
	lc = cx - eA
	ld = int32(-1) << (uint(lc) % 32)
	x5 = k8
	eC = gB + (int32(uint32(eB)>>(uint(eA)%32))<<(uint(lb)%32) + int32(int64(k8)+int64(ld))<<(uint(lb)%32))
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(eC))) = uint8(la)
	*(*uint16)(unsafe.Add(a, uint32(eC+2))) = uint16(k9)
	*(*uint8)(unsafe.Add(a, uint32(eC+1))) = uint8(lc)
	x6 = int32(int64(x5) + int64(ld))
	if x6 != 0 {
		x5 = x6
		eC = eC + ld<<(uint(lb)%32)
		goto hq
	}
	x7 = 1
	dy = x7 << (uint(cx-x7) % 32)
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dy&eB != 0 {
		dy = int32(uint32(dy) >> 1)
		goto hr
	}
	le = 1
	x8 = dv + -32 + cx<<(uint(le)%32)
	J3 = int32(*(*uint16)(unsafe.Add(a, uint32(x8))))
	x9 = J3 - le
	*(*uint16)(unsafe.Add(a, uint32(x8))) = uint16(x9)
	if dy != 0 {
		goto hs
	}
	cy = 0
ht:
	gE = gC + 1
	if x9&65535 == 0 {
		goto hu
	}
	bQ = cx
hv:
	if uint32(bQ) <= uint32(bP) {
		cx = bQ
		eB = cy
		gC = gE
		goto aJ
	}
	lf = cy & (xX - xW)
	if lf == x1 {
		cx = bQ
		eB = cy
		gC = gE
		goto aJ
	}
	if eA != 0 {
		goto hw
	}
	eD = bP
hx:
	yb = bQ - eD
	yc = int32(1) << (uint(yb) % 32)
	if uint32(bQ) < uint32(ez) {
		goto hy
	}
	yh = yc
	lj = yb
hz:
	lk = yh + k7
	if gA&base.B2i32(852 < uint32(lk))|gz&base.B2i32(592 < uint32(lk)) != 0 {
		an = 1
		goto f
	}
	yi = *(*int32)(unsafe.Add(a, uint32(A)))
	ll = 2
	lm = yi + lf<<(uint(ll)%32)
	*(*uint8)(unsafe.Add(a, uint32(lm)+1)) = uint8(bP)
	*(*uint8)(unsafe.Add(a, uint32(lm))) = uint8(lj)
	yj = gB + k8<<(uint(ll)%32)
	J7 = int32(uint32(yj-yi) >> (uint(ll) % 32))
	*(*uint16)(unsafe.Add(a, uint32(lm)+2)) = uint16(J7)
	xY = bQ
	xZ = cy
	eA = eD
	x0 = lj
	x1 = lf
	k7 = lk
	gB = yj
	x2 = gE
	goto ho
h:
	if uint32(aR) < uint32(at) {
		goto hA
	}
	kY = at
hB:
	kZ = dv + -32 | 2
	k0 = 1
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JU = int32(*(*uint16)(unsafe.Add(a, uint32(kZ))))
	if JU != 0 {
		gr = k0
		goto hD
	}
	w5 = k0 + 1
	if at != w5 {
		kZ = kZ + 2
		k0 = w5
		goto hC
	}
	gr = at
hD:
	if uint32(gr) < uint32(kY) {
		goto hE
	}
	w6 = gr
hF:
	ez = at
	w7 = gr
	k1 = a4
	bP = w6
	w8 = 1
	goto aI
c2:
	wP = b9 & 3
	if 4 <= uint32(b9) {
		goto hG
	}
	wW = wO
hH:
	kT = ey + wW<<1
	wX = wP
hI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JC = int32(*(*uint16)(unsafe.Add(a, uint32(kT))))
	kU = 1
	wY = dv + -32 + JC<<(uint(kU)%32)
	JD = int32(*(*uint16)(unsafe.Add(a, uint32(wY))))
	JE = JD + kU
	*(*uint16)(unsafe.Add(a, uint32(wY))) = uint16(JE)
	wZ = wX - kU
	if wZ != 0 {
		kT = kT + 2
		wX = wZ
		goto hI
	}
hJ:
	w0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	w1 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+62)))
	if w1 == 0 {
		a2 = w0
		goto c3
	}
	aR = w0
	at = 15
	a4 = w1
	goto h
hG:
	dw = ey
	wQ = wO
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = dv + -32
	Jq = int32(*(*uint16)(unsafe.Add(a, uint32(dw))))
	ca = 1
	wR = gq + Jq<<(uint(ca)%32)
	Jr = int32(*(*uint16)(unsafe.Add(a, uint32(wR))))
	Js = Jr + ca
	*(*uint16)(unsafe.Add(a, uint32(wR))) = uint16(Js)
	Jt = int32(*(*uint16)(unsafe.Add(a, uint32(dw+2))))
	wS = Jt<<(uint(ca)%32) + gq
	Ju = int32(*(*uint16)(unsafe.Add(a, uint32(wS))))
	Jv = Ju + ca
	*(*uint16)(unsafe.Add(a, uint32(wS))) = uint16(Jv)
	wT = 4
	Jw = int32(*(*uint16)(unsafe.Add(a, uint32(dw+wT))))
	wU = Jw<<(uint(ca)%32) + gq
	Jx = int32(*(*uint16)(unsafe.Add(a, uint32(wU))))
	Jy = Jx + ca
	*(*uint16)(unsafe.Add(a, uint32(wU))) = uint16(Jy)
	Jz = int32(*(*uint16)(unsafe.Add(a, uint32(dw+6))))
	wV = Jz<<(uint(ca)%32) + gq
	JA = int32(*(*uint16)(unsafe.Add(a, uint32(wV))))
	JB = JA + ca
	*(*uint16)(unsafe.Add(a, uint32(wV))) = uint16(JB)
	kS = wQ + wT
	if b9&-4 != kS {
		dw = dw + 8
		wQ = kS
		goto hK
	}
	if wP == 0 {
		goto hJ
	}
	wW = kS
	goto hH
c4:
	aR = a2
	at = 14
	a4 = a3
	goto h
c5:
	aR = a2
	at = 13
	a4 = a3
	goto h
c6:
	aR = a2
	at = 12
	a4 = a3
	goto h
c7:
	aR = a2
	at = 11
	a4 = a3
	goto h
c8:
	aR = a2
	at = 10
	a4 = a3
	goto h
c9:
	aR = a2
	at = 9
	a4 = a3
	goto h
da:
	aR = a2
	at = 8
	a4 = a3
	goto h
db:
	aR = a2
	at = 7
	a4 = a3
	goto h
dc:
	aR = a2
	at = 6
	a4 = a3
	goto h
dd:
	aR = a2
	at = 5
	a4 = a3
	goto h
de:
	aR = a2
	at = 4
	a4 = a3
	goto h
df:
	aR = a2
	at = 3
	a4 = a3
	goto h
dg:
	aR = a2
	at = 2
	a4 = a3
	goto h
dh:
	kV = 1
	ez = kV
	w7 = kV
	k1 = a3
	bP = kV
	w8 = 0
	goto aI
hA:
	kY = aR
	goto hB
hE:
	w6 = kY
	goto hF
hh:
	xA = base.B2i32(xz != k1)
	goto hi
hj:
	gu = ey
	gv = gt
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xN = int32(*(*uint16)(unsafe.Add(a, uint32(gu))))
	if xN != 0 {
		goto hM
	}
hN:
	xQ = int32(*(*uint16)(unsafe.Add(a, uint32(gu+2))))
	if xQ != 0 {
		goto hO
	}
hP:
	k3 = gv + 2
	if b9&-2 != k3 {
		gu = gu + 4
		gv = k3
		goto hL
	}
	if b9&1 == 0 {
		goto D
	}
	k4 = k3
	goto hk
hM:
	k2 = 1
	xO = x + xN<<(uint(k2)%32)
	xP = int32(*(*uint16)(unsafe.Add(a, uint32(xO))))
	JW = xP + k2
	*(*uint16)(unsafe.Add(a, uint32(xO))) = uint16(JW)
	*(*uint16)(unsafe.Add(a, uint32(P+xP<<(uint(k2)%32)))) = uint16(gv)
	goto hN
hO:
	gw = 1
	xR = x + xQ<<(uint(gw)%32)
	xS = int32(*(*uint16)(unsafe.Add(a, uint32(xR))))
	JX = xS + gw
	*(*uint16)(unsafe.Add(a, uint32(xR))) = uint16(JX)
	JY = gv + gw
	*(*uint16)(unsafe.Add(a, uint32(P+xS<<(uint(gw)%32)))) = uint16(JY)
	goto hP
hn:
	if 9 < uint32(bP) {
		an = 1
		goto f
	}
	dx = bf
	gx = 9627520
	gy = 9627584
	gz = 1
	gA = bf
	goto E
hm:
	if 9 < uint32(bP) {
		an = 1
		goto f
	}
	dx = 257
	gx = 9627392
	gy = 9627456
	gz = bf
	gA = 1
	goto E
hl:
	dx = 20
	gx = bf
	gy = bf
	gz = bf
	gA = bf
	goto E
hQ:
	if cy != 0 {
		goto hR
	}
hS:
	Ka = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Ka + k7<<2
	yk = bP
	goto di
hp:
	k9 = 0
	la = 96
	goto aK
hs:
	cy = (dy-le)&eB + dy
	goto ht
hu:
	if ez == cx {
		goto hQ
	}
	ya = 1
	J4 = int32(*(*uint16)(unsafe.Add(a, uint32(P+gE<<(uint(ya)%32)))))
	J5 = int32(*(*uint16)(unsafe.Add(a, uint32(ey+J4<<(uint(ya)%32)))))
	bQ = J5
	goto hv
hw:
	eD = eA
	goto hx
hy:
	lg = bQ
	yd = yc
	lh = dv + -32 + bQ<<1
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J6 = int32(*(*uint16)(unsafe.Add(a, uint32(lh))))
	ye = yd - J6
	if 0 < ye {
		goto hU
	}
	li = lg - eD
hV:
	yh = int32(1) << (uint(li) % 32)
	lj = li
	goto hz
hU:
	yf = 1
	yg = lg + yf
	if uint32(yg) < uint32(ez) {
		lg = yg
		yd = ye << (uint(yf) % 32)
		lh = lh + 2
		goto hT
	}
	li = ez - eD
	goto hV
hR:
	ln = gB + cy<<2
	J8 = 0
	*(*uint16)(unsafe.Add(a, uint32(ln)+2)) = uint16(J8)
	*(*uint8)(unsafe.Add(a, uint32(ln)+1)) = uint8(lc)
	J9 = 64
	*(*uint8)(unsafe.Add(a, uint32(ln))) = uint8(J9)
	goto hS
dj:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8449523
	Kb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = dn
	s = do
	p = Kb
	t = dp
	u = dq
	Q = an
	e = r
	d = s
	G = p
	g = t
	h = u
	n = Q
	goto a
cv:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(R))) = eE
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = cz
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = eF
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(a6)+60))
	yq = bg & 7
	gF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	lo = *(*int32)(unsafe.Add(a, uint32(R)+16))
	gG = gF + lo
	yr = gG - 257
	ys = *(*int32)(unsafe.Add(a, uint32(R)))
	Kc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	yt = ys + Kc - 5
	gH = -1
	Kd = *(*int32)(unsafe.Add(a, uint32(a6)+100))
	Ke = *(*int32)(unsafe.Add(a, uint32(a6)+96))
	cK = *(*int32)(unsafe.Add(a, uint32(a6)+64))
	yu = *(*int32)(unsafe.Add(a, uint32(a6)+52))
	yv = bg + yu
	yw = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	yx = *(*int32)(unsafe.Add(a, uint32(a6)+88))
	Kf = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	Kg = *(*int32)(unsafe.Add(a, uint32(a6)+68))
	Kh = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	T = gF
	eG = ys
	dz = Kf
	lp = Kg
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dz) <= 14 {
		goto hX
	}
	cc = eG
	lq = lp
	yy = dz
hY:
	yz = yx + lq&int32(int64(gH<<(uint(Ke)%32))^int64(gH))<<2
	yA = int32(*(*uint8)(unsafe.Add(a, uint32(yz)+1)))
	eH = yz
	bp = yy - yA
	bW = int32(uint32(lq) >> (uint(yA) % 32))
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if dA == 0 {
		goto h0
	}
	if dA&16 != 0 {
		goto h1
	}
	if dA&64 == 0 {
		goto h2
	}
	if dA&32 != 0 {
		yY = cc
		yZ = bp
		y0 = bW
		y1 = 16191
		goto h3
	}
	lB = cc
	lC = bp
	lD = bW
	lE = 8696921
aL:
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = lE
	yY = lB
	yZ = lC
	y0 = lD
	y1 = 16209
h3:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = y1
	gX = T
	l4 = yY
	gY = yZ
	l5 = y0
aM:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = gX
	As = gY & 7
	*(*int32)(unsafe.Add(a, uint32(a6)+72)) = As
	At = l4 - int32(uint32(gY)>>3)
	*(*int32)(unsafe.Add(a, uint32(R))) = At
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = yr - gX + 257
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = yt - At + 5
	Au = -1
	*(*int32)(unsafe.Add(a, uint32(a6)+68)) = l5 & int32(int64(Au<<(uint(As)%32))^int64(Au))
	Av = *(*int32)(unsafe.Add(a, uint32(S)+72))
	Aw = *(*int32)(unsafe.Add(a, uint32(S)+68))
	Ax = *(*int32)(unsafe.Add(a, uint32(R)+4))
	Ay = *(*int32)(unsafe.Add(a, uint32(R)))
	Az = *(*int32)(unsafe.Add(a, uint32(R)+16))
	AA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Lp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if Lp != 16191 {
		ns = R
		nt = bR
		nu = Av
		nv = Ay
		hh = S
		nw = Ax
		nx = Aw
		ny = Az
		nz = AA
		nA = bT
		nB = a5
		nC = bU
		nD = cB
		nE = cC
		nF = cD
		nG = cE
		nH = cF
		nI = bV
		nJ = cG
		nK = cH
		nL = cI
		nM = cJ
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[107]))) = -1
	Lq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	av = R
	aw = bR
	r = Av
	s = Ay
	ax = S
	p = Lq
	t = Ax
	u = Aw
	ag = Az
	ah = AA
	Q = bT
	ai = a5
	ay = bU
	az = cB
	aA = cC
	aB = cD
	aC = cE
	aD = cF
	aE = bV
	aF = cG
	aG = cH
	aH = cI
	aI = cJ
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
hX:
	Ki = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	Kj = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+1)))
	cc = eG + 2
	lq = int32(int64(int32(int64(Ki<<(uint(dz)%32))+int64(lp))) + int64(Kj<<(uint(dz+8)%32)))
	yy = dz | 16
	goto hY
k:
	if uint32(yt) <= uint32(bz) {
		gX = bA
		l4 = bz
		gY = bY
		l5 = bZ
		goto aM
	}
	if uint32(bA) < uint32(yr) {
		T = bA
		eG = bz
		dz = bY
		lp = bZ
		goto hW
	}
	gX = bA
	l4 = bz
	gY = bY
	l5 = bZ
	goto aM
h4:
	Lo = int32(*(*uint8)(unsafe.Add(a, uint32(gT)+1)))
	*(*uint8)(unsafe.Add(a, uint32(cO)+1)) = uint8(Lo)
	bz = bX
	bY = cM
	bZ = cN
	bA = cO + 2
	goto k
h5:
	Ak = T - eN
	Al = 0
	gV = Al
	Am = Al
h6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lZ = gV + T
	l2 = Ak + gV
	Lj = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(lZ))) = uint8(Lj)
	An = 1
	Lk = int32(*(*uint8)(unsafe.Add(a, uint32(l2+An))))
	*(*uint8)(unsafe.Add(a, uint32(lZ+An))) = uint8(Lk)
	l3 = 2
	Ll = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l3))))
	*(*uint8)(unsafe.Add(a, uint32(lZ+l3))) = uint8(Ll)
	Ao = 3
	eV = gV + Ao
	Ap = Am - Ao
	if uint32(l3) < uint32(bh+Ap) {
		gV = eV
		Am = Ap
		goto h6
	}
	gW = eV + T
	if eV == bh {
		bz = bX
		bY = cM
		bZ = cN
		bA = gW
		goto k
	}
	Aq = Ak + eV
	Lm = int32(*(*uint8)(unsafe.Add(a, uint32(Aq))))
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(Lm)
	Ar = gW + 1
	if eV != bh-2 {
		bz = bX
		bY = cM
		bZ = cN
		bA = Ar
		goto k
	}
	Ln = int32(*(*uint8)(unsafe.Add(a, uint32(Aq+1))))
	*(*uint8)(unsafe.Add(a, uint32(Ar))) = uint8(Ln)
	bz = bX
	bY = cM
	bZ = cN
	bA = gW + 2
	goto k
aN:
	if bg == 0 {
		goto h7
	}
	if uint32(bg) < uint32(aT) {
		goto h8
	}
	gQ = cK + (bg - aT)
	if uint32(bh) <= uint32(aT) {
		goto h9
	}
	zK = aT & 7
	if zK == 0 {
		goto ia
	}
	gR = 0
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KU = int32(*(*uint8)(unsafe.Add(a, uint32(gQ+gR))))
	*(*uint8)(unsafe.Add(a, uint32(gR+T))) = uint8(KU)
	eR = gR + 1
	if zK != eR {
		gR = eR
		goto ib
	}
	zL = gQ + eR
	zM = aT - eR
	lQ = eR + T
ic:
	if 4294967288 < uint32(a5-(eM+gG+eK)+T) {
		eS = lQ
		goto F
	}
	bw = zL
	bx = lQ
	zN = zM
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KV = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(KV)
	zO = 1
	KW = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zO))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zO))) = uint8(KW)
	zP = 2
	KX = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zP))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zP))) = uint8(KX)
	zQ = 3
	KY = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zQ))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zQ))) = uint8(KY)
	zR = 4
	KZ = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zR))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zR))) = uint8(KZ)
	zS = 5
	K0 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zS))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zS))) = uint8(K0)
	zT = 6
	K1 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zT))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zT))) = uint8(K1)
	zU = 7
	K2 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zU))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zU))) = uint8(K2)
	lR = 8
	zV = bx + lR
	zW = zN - lR
	if zW != 0 {
		bw = bw + lR
		bx = zV
		zN = zW
		goto id
	}
	eS = zV
F:
	cd = eS - eN
	ce = eS
	by = bh - aT
n:
	if uint32(by) < 3 {
		gT = cd
		cO = ce
		gU = by
		goto aO
	}
	gS = 3
	zX = by - gS
	zY = base.I32_div_u_s(zX, gS)
	if zY&gS != gS {
		goto ie
	}
	lT = cd
	lU = ce
	lV = by
ig:
	if uint32(zX) < 9 {
		gT = lT
		cO = lU
		gU = lV
		goto aO
	}
	a7 = lT
	a8 = lU
	z7 = lV
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K6 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(K6)
	z8 = 1
	K7 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+z8))))
	*(*uint8)(unsafe.Add(a, uint32(a8+z8))) = uint8(K7)
	lW = 2
	K8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+lW))))
	*(*uint8)(unsafe.Add(a, uint32(a8+lW))) = uint8(K8)
	z9 = 3
	K9 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+z9))))
	*(*uint8)(unsafe.Add(a, uint32(a8+z9))) = uint8(K9)
	Aa = 4
	La = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Aa))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Aa))) = uint8(La)
	Ab = 5
	Lb = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Ab))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Ab))) = uint8(Lb)
	Ac = 6
	Lc = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Ac))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Ac))) = uint8(Lc)
	Ad = 7
	Ld = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Ad))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Ad))) = uint8(Ld)
	Ae = 8
	Le = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Ae))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Ae))) = uint8(Le)
	Af = 9
	Lf = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Af))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Af))) = uint8(Lf)
	Ag = 10
	Lg = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Ag))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Ag))) = uint8(Lg)
	Ah = 11
	Lh = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Ah))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Ah))) = uint8(Lh)
	lX = 12
	Ai = a8 + lX
	Aj = a7 + lX
	lY = z7 - lX
	if uint32(lW) < uint32(lY) {
		a7 = Aj
		a8 = Ai
		z7 = lY
		goto ih
	}
	gT = Aj
	cO = Ai
	gU = lY
aO:
	if gU == 0 {
		bz = bX
		bY = cM
		bZ = cN
		bA = cO
		goto k
	}
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(Li)
	if gU == 2 {
		goto h4
	}
	bz = bX
	bY = cM
	bZ = cN
	bA = cO + 1
	goto k
aP:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(yU)+2)))
	eL = yT & 15
	if uint32(eL) <= uint32(dC) {
		goto ii
	}
	Kq = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	yV = int32(int64(Kq<<(uint(dC)%32)) + int64(ly))
	lz = dC + 8
	if uint32(eL) <= uint32(lz) {
		lA = lz
		gL = yV
		bX = cL + 1
		goto aQ
	}
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+1)))
	lA = dC + 16
	gL = int32(int64(Kr<<(uint(lz)%32)) + int64(yV))
	bX = cL + 2
aQ:
	yW = -1
	eM = gL & int32(int64(yW<<(uint(eL)%32))^int64(yW))
	cM = lA - eL
	cN = int32(uint32(gL) >> (uint(eL) % 32))
	eN = eK + eM
	yX = T - (gF + (lo - a5))
	if uint32(eN) <= uint32(yX) {
		goto h5
	}
	aT = eN - yX
	if uint32(aT) <= uint32(Kh) {
		goto aN
	}
	Ks = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[109])))
	if Ks == 0 {
		goto aN
	}
	lB = bX
	lC = cM
	lD = cN
	lE = 8606512
	goto aL
h0:
	Kk = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+2)))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(Kk)
	bz = cc
	bY = bp
	bZ = bW
	bA = T + 1
	goto k
h1:
	yB = int32(*(*uint16)(unsafe.Add(a, uint32(eH)+2)))
	eI = dA & 15
	if eI == 0 {
		goto ij
	}
	if uint32(eI) <= uint32(bp) {
		goto ik
	}
	Kl = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	yC = bp + 8
	lr = int32(int64(Kl<<(uint(bp)%32)) + int64(bW))
	yD = cc + 1
il:
	yE = -1
	eJ = yD
	dB = yC - eI
	bh = lr&int32(int64(yE<<(uint(eI)%32))^int64(yE)) + yB
	ls = int32(uint32(lr) >> (uint(eI) % 32))
im:
	if uint32(dB) <= 14 {
		goto in
	}
	lt = ls
	cL = eJ
	yF = dB
io:
	gI = yw + lt&int32(int64(gH<<(uint(Kd)%32))^int64(gH))<<2
	yG = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+1)))
	yH = yF - yG
	yI = int32(uint32(lt) >> (uint(yG) % 32))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	if lu&16 != 0 {
		yT = lu
		yU = gI
		dC = yH
		ly = yI
		goto aP
	}
	lv = lu
	yJ = gI
	lw = yH
	gJ = yI
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lv&64 == 0 {
		goto iq
	}
	lB = cL
	lC = lw
	lD = gJ
	lE = 8696949
	goto aL
ij:
	eJ = cc
	dB = bp
	bh = yB
	ls = bW
	goto im
ik:
	yC = bp
	lr = bW
	yD = cc
	goto il
in:
	Km = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	Kn = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+1)))
	lt = int32(int64(int32(int64(Km<<(uint(dB)%32))+int64(ls))) + int64(Kn<<(uint(dB+8)%32)))
	cL = eJ + 2
	yF = dB | 16
	goto io
iq:
	Ko = int32(*(*uint16)(unsafe.Add(a, uint32(yJ)+2)))
	yK = 2
	yL = -1
	gK = yw + Ko<<(uint(yK)%32) + gJ&int32(int64(yL<<(uint(lv)%32))^int64(yL))<<(uint(yK)%32)
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+1)))
	yN = lw - yM
	yO = int32(uint32(gJ) >> (uint(yM) % 32))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	if lx&16 == 0 {
		lv = lx
		yJ = gK
		lw = yN
		gJ = yO
		goto ip
	}
	yT = lx
	yU = gK
	dC = yN
	ly = yO
	goto aP
h2:
	Kp = int32(*(*uint16)(unsafe.Add(a, uint32(eH)+2)))
	yP = 2
	yQ = -1
	yR = yx + Kp<<(uint(yP)%32) + bW&int32(int64(yQ<<(uint(dA)%32))^int64(yQ))<<(uint(yP)%32)
	yS = int32(*(*uint8)(unsafe.Add(a, uint32(yR)+1)))
	eH = yR
	bp = bp - yS
	bW = int32(uint32(bW) >> (uint(yS) % 32))
	goto hZ
ii:
	lA = dC
	gL = ly
	bX = cL
	goto aQ
h7:
	gM = cK + (yu - aT)
	if uint32(bh) <= uint32(aT) {
		goto ir
	}
	y2 = aT & 7
	if y2 == 0 {
		goto is
	}
	gN = 0
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kt = int32(*(*uint8)(unsafe.Add(a, uint32(gM+gN))))
	*(*uint8)(unsafe.Add(a, uint32(gN+T))) = uint8(Kt)
	eO = gN + 1
	if y2 != eO {
		gN = eO
		goto it
	}
	y3 = gM + eO
	y4 = aT - eO
	lF = eO + T
iu:
	if 4294967288 < uint32(a5-(eM+gG+eK)+T) {
		eS = lF
		goto F
	}
	bq = y3
	br = lF
	y5 = y4
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ku = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(Ku)
	y6 = 1
	Kv = int32(*(*uint8)(unsafe.Add(a, uint32(bq+y6))))
	*(*uint8)(unsafe.Add(a, uint32(br+y6))) = uint8(Kv)
	y7 = 2
	Kw = int32(*(*uint8)(unsafe.Add(a, uint32(bq+y7))))
	*(*uint8)(unsafe.Add(a, uint32(br+y7))) = uint8(Kw)
	y8 = 3
	Kx = int32(*(*uint8)(unsafe.Add(a, uint32(bq+y8))))
	*(*uint8)(unsafe.Add(a, uint32(br+y8))) = uint8(Kx)
	y9 = 4
	Ky = int32(*(*uint8)(unsafe.Add(a, uint32(bq+y9))))
	*(*uint8)(unsafe.Add(a, uint32(br+y9))) = uint8(Ky)
	za = 5
	Kz = int32(*(*uint8)(unsafe.Add(a, uint32(bq+za))))
	*(*uint8)(unsafe.Add(a, uint32(br+za))) = uint8(Kz)
	zb = 6
	KA = int32(*(*uint8)(unsafe.Add(a, uint32(bq+zb))))
	*(*uint8)(unsafe.Add(a, uint32(br+zb))) = uint8(KA)
	zc = 7
	KB = int32(*(*uint8)(unsafe.Add(a, uint32(bq+zc))))
	*(*uint8)(unsafe.Add(a, uint32(br+zc))) = uint8(KB)
	lG = 8
	zd = br + lG
	ze = y5 - lG
	if ze != 0 {
		bq = bq + lG
		br = zd
		y5 = ze
		goto iv
	}
	eS = zd
	goto F
ir:
	cd = gM
	ce = T
	by = bh
	goto n
is:
	y3 = gM
	y4 = aT
	lF = T
	goto iu
h8:
	zf = cK + (yv - aT)
	eP = aT - bg
	if uint32(bh) <= uint32(eP) {
		goto iw
	}
	zg = eP & 7
	if zg != 0 {
		goto ix
	}
	zi = zf
	lH = T
	zj = eP
iy:
	if uint32(bg+a5-(eM+gG+eK)+T) <= 4294967288 {
		goto iz
	}
	gP = lH
iA:
	lJ = bh - eP
	if uint32(lJ) <= uint32(bg) {
		goto iB
	}
	if yq == 0 {
		goto iC
	}
	lK = cK
	lL = gP
	zu = yq
iD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KL = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	*(*uint8)(unsafe.Add(a, uint32(lL))) = uint8(KL)
	lM = 1
	zv = lL + lM
	zw = lK + lM
	zx = zu - lM
	if zx != 0 {
		lK = zw
		lL = zv
		zu = zx
		goto iD
	}
	zy = zw
	lN = zv
	zz = bg & -8
iE:
	if 8 <= uint32(bg) {
		goto iF
	}
	lP = lN
iG:
	cd = lP - eN
	ce = lP
	by = lJ - bg
	goto n
iw:
	cd = zf
	ce = T
	by = bh
	goto n
ix:
	zh = cK + (yv + a5 - lo - gF) + (T - eM - eK)
	gO = 0
iH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KC = int32(*(*uint8)(unsafe.Add(a, uint32(gO+zh))))
	*(*uint8)(unsafe.Add(a, uint32(gO+T))) = uint8(KC)
	eQ = gO + 1
	if zg != eQ {
		gO = eQ
		goto iH
	}
	zi = eQ + zh
	lH = eQ + T
	zj = eP - eQ
	goto iy
iz:
	bs = zi
	bt = lH
	zk = zj
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KD = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(KD)
	zl = 1
	KE = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zl))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zl))) = uint8(KE)
	zm = 2
	KF = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zm))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zm))) = uint8(KF)
	zn = 3
	KG = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zn))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zn))) = uint8(KG)
	zo = 4
	KH = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zo))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zo))) = uint8(KH)
	zp = 5
	KI = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zp))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zp))) = uint8(KI)
	zq = 6
	KJ = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zq))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zq))) = uint8(KJ)
	zr = 7
	KK = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zr))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zr))) = uint8(KK)
	lI = 8
	zs = bt + lI
	zt = zk - lI
	if zt != 0 {
		bs = bs + lI
		bt = zs
		zk = zt
		goto iI
	}
	gP = zs
	goto iA
iB:
	cd = cK
	ce = gP
	by = lJ
	goto n
iC:
	zy = cK
	lN = gP
	zz = bg
	goto iE
iF:
	bu = zy
	bv = lN
	zA = zz
iJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KM = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(KM)
	zB = 1
	KN = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zB))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zB))) = uint8(KN)
	zC = 2
	KO = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zC))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zC))) = uint8(KO)
	zD = 3
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zD))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zD))) = uint8(KP)
	zE = 4
	KQ = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zE))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zE))) = uint8(KQ)
	zF = 5
	KR = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zF))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zF))) = uint8(KR)
	zG = 6
	KS = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zG))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zG))) = uint8(KS)
	zH = 7
	KT = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zH))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zH))) = uint8(KT)
	lO = 8
	zI = bv + lO
	zJ = zA - lO
	if zJ != 0 {
		bu = bu + lO
		bv = zI
		zA = zJ
		goto iJ
	}
	lP = zI
	goto iG
h9:
	cd = gQ
	ce = T
	by = bh
	goto n
ia:
	zL = gQ
	zM = aT
	lQ = T
	goto ic
ie:
	zZ = 3
	z0 = (zY + 1) & zZ
	eT = cd
	eU = ce
	z1 = z0
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K3 = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	*(*uint8)(unsafe.Add(a, uint32(eU))) = uint8(K3)
	lS = 1
	K4 = int32(*(*uint8)(unsafe.Add(a, uint32(eT+lS))))
	*(*uint8)(unsafe.Add(a, uint32(eU+lS))) = uint8(K4)
	z2 = 2
	K5 = int32(*(*uint8)(unsafe.Add(a, uint32(eT+z2))))
	*(*uint8)(unsafe.Add(a, uint32(eU+z2))) = uint8(K5)
	z3 = 3
	z4 = eU + z3
	z5 = eT + z3
	z6 = z1 - lS
	if z6 != 0 {
		eT = z5
		eU = z4
		z1 = z6
		goto iK
	}
	lT = z5
	lU = z4
	lV = by - z0*zZ
	goto ig
cw:
	eW = eE
	dD = cA
	eX = eF
	dE = cz
	md = AD
	bB = AE
	goto cy
cz:
	A1 = 0
	eY = eW
	eZ = dD
	A2 = eX
	A3 = AK
	A4 = dE
	A5 = me
	gZ = bB
	goto cD
cA:
	AW = eW
	AX = dD
	AY = eX
	AZ = dE
	A0 = AQ
	ml = AP
	goto cC
cE:
	A6 = 16205
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = A6
	av = R
	aw = bR
	r = g0
	s = eY
	ax = S
	p = A6
	t = eZ
	u = g1
	ag = bS
	ah = cb
	Q = bT
	ai = a5
	ay = bU
	az = cB
	aA = cC
	aB = cD
	aC = cE
	aD = cF
	aE = bV
	aF = cG
	aG = cH
	aH = cI
	aI = cJ
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
cF:
	A7 = 16191
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = A7
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[107]))) = -1
	av = R
	aw = bR
	r = g0
	s = eY
	ax = S
	p = A7
	t = eZ
	u = g1
	ag = bS
	ah = cb
	Q = bT
	ai = a5
	ay = bU
	az = cB
	aA = cC
	aB = cD
	aC = cE
	aD = cF
	aE = bV
	aF = cG
	aG = cH
	aH = cI
	aI = cJ
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
cG:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 8696921
	Lw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	av = R
	aw = bR
	r = g0
	s = eY
	ax = S
	p = Lw
	t = eZ
	u = g1
	ag = bS
	ah = cb
	Q = bT
	ai = a5
	ay = bU
	az = cB
	aA = cC
	aB = cD
	aC = cE
	aD = cF
	aE = bV
	aF = cG
	aG = cH
	aH = cI
	aI = cJ
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
cq:
	Lx = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	Br = Lx
	Bs = dF
	Bt = e0
	Bu = dG
	Bv = g3
	goto cu
cr:
	Bm = e0
	Bn = dF
	Bo = dG
	mz = g3
	goto ct
ch:
	fa = g4
	dI = e3
	fb = g5
	dJ = e2
	mQ = By
	bD = Bz
	goto cj
ck:
	LD = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[107])))
	mZ = fa
	m0 = dI
	BW = fb
	m1 = mR
	BX = dJ
	g6 = bD
	BY = BF
	BZ = LD
	goto co
cl:
	BR = fa
	BS = dI
	BT = fb
	BU = dJ
	BV = BL
	mY = BK
	goto cn
cp:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(dH)+24)) = 8696949
	LI = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	av = dH
	aw = e1
	r = B0
	s = mZ
	ax = aU
	p = LI
	t = m0
	u = B1
	ag = e4
	ah = e5
	Q = e6
	ai = e7
	ay = e8
	az = mA
	aA = mB
	aB = mC
	aC = mD
	aD = mE
	aE = e9
	aF = mF
	aG = mG
	aH = mH
	aI = mI
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
cf:
	if uint32(ch) <= uint32(dK) {
		goto iL
	}
	na = fc
	nb = dK
	nc = dL
	nd = g7
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nc == 0 {
		goto b3
	}
	Cc = 1
	Cd = nc - Cc
	LJ = int32(*(*uint8)(unsafe.Add(a, uint32(na))))
	Ce = int32(int64(LJ<<(uint(nb)%32)) + int64(nd))
	Cf = na + Cc
	ne = nb + 8
	if uint32(ne) < uint32(ch) {
		na = Cf
		nb = ne
		nc = Cd
		nd = Ce
		goto iM
	}
	Cg = Cf
	Ch = ne
	Ci = Cd
	nf = Ce
iN:
	LK = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[107]))) = LK + ch
	LL = *(*int32)(unsafe.Add(a, uint32(cg)+80))
	Cj = -1
	*(*int32)(unsafe.Add(a, uint32(cg)+80)) = LL + nf&int32(int64(Cj<<(uint(ch)%32))^int64(Cj))
	Ck = Ch - ch
	Cl = Cg
	Cm = Ci
	Cn = int32(uint32(nf) >> (uint(ch) % 32))
	goto cg
iL:
	Cg = fc
	Ch = dK
	Ci = dL
	nf = g7
	goto iN
b6:
	fl = ng - CA
	LM = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	if uint32(fl) <= uint32(LM) {
		goto iO
	}
	LN = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[109])))
	if LN != 0 {
		*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 16209
		*(*int32)(unsafe.Add(a, uint32(dM)+24)) = 8606512
		LO = *(*int32)(unsafe.Add(a, uint32(ao)+4))
		av = dM
		aw = fd
		r = fe
		s = ff
		ax = ao
		p = LO
		t = fg
		u = fh
		ag = cP
		ah = dN
		Q = fi
		ai = dO
		ay = fj
		az = g8
		aA = g9
		aB = ha
		aC = hb
		aD = hc
		aE = fk
		aF = hd
		aG = he
		aH = hf
		aI = hg
		f = av
		l = aw
		e = r
		d = s
		c = ax
		G = p
		g = t
		h = u
		j = ag
		k = ah
		n = Q
		o = ai
		i = ay
		F = az
		aj = aA
		aJ = aB
		P = aC
		A = aD
		q = aE
		ak = aF
		aK = aG
		ap = aH
		aL = aI
		goto a
	}
iO:
	nh = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	if uint32(nh) < uint32(fl) {
		goto iP
	}
	LR = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	ni = fl
	CC = LR + (nh - fl)
iQ:
	nj = *(*int32)(unsafe.Add(a, uint32(ao)+76))
	if uint32(ni) < uint32(nj) {
		goto iR
	}
	CD = nj
iS:
	nk = CC
	CF = nj
	nl = CD
	goto b7
iP:
	LP = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	LQ = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	CB = fl - nh
	ni = CB
	CC = LP + (LQ - CB)
	goto iQ
iR:
	CD = ni
	goto iS
b8:
	cQ = nl
	goto b9
ca:
	CL = nk
	CM = cQ
	np = dN
	goto cc
cd:
	bE = CL
	CN = CM
	bF = np
iT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LT = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(LT)
	CO = 1
	LU = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CO))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CO))) = uint8(LU)
	CP = 2
	LV = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CP))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CP))) = uint8(LV)
	CQ = 3
	LW = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CQ))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CQ))) = uint8(LW)
	CR = 4
	LX = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CR))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CR))) = uint8(LX)
	CS = 5
	LY = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CS))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CS))) = uint8(LY)
	CT = 6
	LZ = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CT))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CT))) = uint8(LZ)
	CU = 7
	L0 = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CU))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CU))) = uint8(L0)
	nq = 8
	CV = bF + nq
	CW = CN - nq
	if CW != 0 {
		bE = bE + nq
		CN = CW
		bF = CV
		goto iT
	}
	nr = CV
	goto ce
bV:
	*(*int32)(unsafe.Add(a, uint32(C3)+16)) = 0
	goto bW
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16186
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	hn = nQ
	cj = Db
	cR = Dc
	ho = nR
	goto L
bR:
	ci = hj
	goto bS
bT:
	hk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if hk == 0 {
		hm = hi
		goto G
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(hk)+16))
	if C8 == 0 {
		hm = hi
		goto G
	}
	nS = *(*int32)(unsafe.Add(a, uint32(hk)+24))
	L5 = *(*int32)(unsafe.Add(a, uint32(hk)+20))
	hl = L5 - hj
	if uint32(nS) <= uint32(hl) {
		hm = hi
		goto G
	}
	if uint32(nS) < uint32(ci+hl) {
		goto iU
	}
	nT = ci
iV:
	if nT != 0 {
		goto iW
	}
iX:
	L6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hm = L6
G:
	if hm&512 == 0 {
		goto aR
	}
	L7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if L7&4 == 0 {
		goto aR
	}
	L8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Ma = Fn2092(m, L8, dP, ci)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Ma
aR:
	Mb = *(*int32)(unsafe.Add(a, uint32(c)+76))
	C9 = Mb - ci
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = C9
	nU = ci + dP
	Da = C9
	nV = dQ - ci
	goto bU
iU:
	nT = nS - hl
	goto iV
iW:
	base.MemoryCopy(m, hl+C8, dP, nT)
	goto iX
bQ:
	if cR == 0 {
		U = f
		V = l
		W = hn
		X = cj
		Y = c
		Z = ho
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	nW = 0
iY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(cj+nW))))
	nY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if nY == 0 {
		goto H
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(nY)+28))
	if Dd == 0 {
		goto H
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Md = *(*int32)(unsafe.Add(a, uint32(nY)+32))
	if uint32(Md) <= uint32(nZ) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = nZ + 1
	*(*uint8)(unsafe.Add(a, uint32(nZ+Dd))) = uint8(nX)
H:
	cS = nW + 1
	if uint32(cS) < uint32(cR) {
		goto iZ
	}
	De = 0
i0:
	if De != 0 {
		nW = cS
		goto iY
	}
	Me = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Me&2 == 0 {
		goto aS
	}
	Mf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Mf&4 == 0 {
		goto aS
	}
	Mg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Mh = Fn2092(m, Mg, cj, cS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Mh
aS:
	if nX == 0 {
		goto i1
	}
	y = f
	H = l
	D = n
	L = hn
	N = cj + cS
	z = c
	E = cR - cS
	O = ho
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
iZ:
	De = nX
	goto i0
i1:
	n0 = cj + cS
	n1 = cR - cS
	goto ad
bP:
	if cT == 0 {
		U = f
		V = l
		W = hp
		X = ck
		Y = c
		Z = hq
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	n2 = 0
i2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(ck+n2))))
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if n4 == 0 {
		goto I
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(n4)+36))
	if Dg == 0 {
		goto I
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Mj = *(*int32)(unsafe.Add(a, uint32(n4)+40))
	if uint32(Mj) <= uint32(n5) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = n5 + 1
	*(*uint8)(unsafe.Add(a, uint32(n5+Dg))) = uint8(n3)
I:
	cU = n2 + 1
	if uint32(cU) < uint32(cT) {
		goto i3
	}
	Dh = 0
i4:
	if Dh != 0 {
		n2 = cU
		goto i2
	}
	Mk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Mk&2 == 0 {
		goto aT
	}
	Ml = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Ml&4 == 0 {
		goto aT
	}
	Mm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Mn = Fn2092(m, Mm, ck, cU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Mn
aT:
	if n3 == 0 {
		goto i5
	}
	y = f
	H = l
	D = n
	L = hp
	N = ck + cU
	z = c
	E = cT - cU
	O = hq
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
i3:
	Dh = n3
	goto i4
i5:
	n6 = ck + cU
	n7 = cT - cU
	goto ac
bL:
	if 15 < uint32(b0) {
		goto i6
	}
	if dR == 0 {
		U = f
		V = l
		W = b0
		X = cl
		Y = c
		Z = fm
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	n8 = b0 + 8
	Dk = 1
	Dl = cl + Dk
	Dm = dR - Dk
	Mo = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	n9 = int32(int64(Mo<<(uint(b0)%32)) + int64(fm))
	if 7 < uint32(b0) {
		goto i7
	}
	if Dm == 0 {
		goto i8
	}
	Dn = 2
	Mp = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+1)))
	oa = b0 | 16
	hr = cl + Dn
	hs = dR - Dn
	ht = int32(int64(Mp<<(uint(n8)%32)) + int64(n9))
aU:
	Mq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Mq&4 == 0 {
		goto aV
	}
	Mr = int32(*(*uint16)(unsafe.Add(a, uint32(c)+32)))
	if ht == Mr {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8615669
	Ms = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = oa
	s = hr
	p = Ms
	t = hs
	u = ht
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
i6:
	oa = b0
	hr = cl
	hs = dR
	ht = fm
	goto aU
i7:
	oa = n8
	hr = Dl
	hs = Dm
	ht = n9
	goto aU
i8:
	y = f
	H = l
	D = n
	L = n8
	N = Dl
	z = c
	E = 0
	O = n9
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
aV:
	Do = 0
	Dp = Do
	Dq = hr
	Dr = hs
	Ds = Do
	goto bM
bN:
	Dt = 1
	*(*int32)(unsafe.Add(a, uint32(ob)+48)) = Dt
	*(*int32)(unsafe.Add(a, uint32(ob)+44)) = int32(uint32(Dj)>>9) & Dt
	goto bO
bE:
	dT = bb
	fn = a9
	dU = b1
	dV = dS
	goto o
bF:
	dT = Dx
	fn = oe
	dU = Dy
	dV = of
	goto o
bG:
	y = f
	H = l
	D = n
	L = oe
	N = Dx
	z = c
	E = 0
	O = of
	B = j
	I = k
	C = cV
	J = i
	K = q
	goto b
bH:
	dT = DA
	fn = og
	dU = DB
	dV = oh
	goto o
bI:
	y = f
	H = l
	D = n
	L = og
	N = DA
	z = c
	E = 0
	O = oh
	B = j
	I = k
	C = cV
	J = i
	K = q
	goto b
bJ:
	dT = DD
	fn = oi
	dU = DE
	dV = oj
	goto o
bK:
	y = f
	H = l
	D = n
	L = oi
	N = DD
	z = c
	E = 0
	O = oj
	B = j
	I = k
	C = cV
	J = i
	K = q
	goto b
ab:
	goto bD
bk:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 16210
	Fw = J
	goto Y
bj:
	m.StepsLeft = b
	return 0
bl:
	MJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cW = MJ - ba
	oo = *(*int32)(unsafe.Add(a, uint32(z)+32))
	MK = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if MK != 0 {
		goto i9
	}
	dX = oo & 65535
	dY = int32(uint32(oo) >> 16)
	if ba == 1 {
		goto ja
	}
	if cW != 0 {
		goto jb
	}
	Fn = 1
jc:
	oO = Fn
aW:
	oP = oO
jd:
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = oP
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = oP
	goto bm
i9:
	m.StepsLeft = b - 1
	ML = Fn2092(m, oo, cW, ba)
	a = m.M
	b = m.StepsLeft
	oP = ML
	goto jd
ja:
	MM = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	op = dX + MM
	if 65520 < uint32(op) {
		goto je
	}
	oq = op
jf:
	DO = oq + dY
	DP = DO << 16
	if 65520 < uint32(DO) {
		goto jg
	}
	DQ = DP
jh:
	oO = DQ | oq
	goto aW
je:
	oq = op - 65521
	goto jf
jg:
	DQ = DP + 983040
	goto jh
jb:
	if 16 <= uint32(ba) {
		goto ji
	}
	if ba == 0 {
		fq = dX
		oF = dY
		goto aX
	}
	EF = ba & 3
	if EF == 0 {
		goto jj
	}
	EG = ba
	oz = cW
	EH = dX
	EI = dY
	EJ = EF
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oA = 1
	EK = oz + oA
	EL = EG - oA
	Nj = int32(*(*uint8)(unsafe.Add(a, uint32(oz))))
	oB = EH + Nj
	EM = oB + EI
	EN = EJ - oA
	if EN != 0 {
		EG = EL
		oz = EK
		EH = oB
		EI = EM
		EJ = EN
		goto jk
	}
	EO = EL
	EP = EK
	oC = oB
	oD = EM
jl:
	if uint32(ba) < 4 {
		fq = oC
		oF = oD
		goto aX
	}
	EQ = EO
	d0 = EP
	ER = oC
	ES = oD
jm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nk = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	ET = ER + Nk
	Nl = int32(*(*uint8)(unsafe.Add(a, uint32(d0+1))))
	EU = ET + Nl
	Nm = int32(*(*uint8)(unsafe.Add(a, uint32(d0+2))))
	EV = EU + Nm
	Nn = int32(*(*uint8)(unsafe.Add(a, uint32(d0+3))))
	oE = EV + Nn
	EW = oE + (EV + (EU + (ET + ES)))
	EX = 4
	EY = EQ - EX
	if EY != 0 {
		EQ = EY
		d0 = d0 + EX
		ER = oE
		ES = EW
		goto jm
	}
	fq = oE
	oF = EW
aX:
	EZ = 65521
	No = base.I32_rem_u_s(oF, EZ)
	if 65520 < uint32(fq) {
		goto jn
	}
	E0 = fq
jo:
	oO = No<<16 | E0
	goto aW
aY:
	Fn = Fm<<16 | Fl
	goto jc
J:
	Fk = 65521
	Nu = base.I32_rem_u_s(oN, Fk)
	Nv = base.I32_rem_u_s(oM, Fk)
	Fl = Nv
	Fm = Nu
	goto aY
aZ:
	if uint32(fp) < 4 {
		oM = oJ
		oN = oK
		goto J
	}
	Fb = E9
	d1 = Fa
	Fc = oJ
	Fd = oK
jp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	Fe = Fc + Nq
	Nr = int32(*(*uint8)(unsafe.Add(a, uint32(d1+1))))
	Ff = Fe + Nr
	Ns = int32(*(*uint8)(unsafe.Add(a, uint32(d1+2))))
	Fg = Ff + Ns
	Nt = int32(*(*uint8)(unsafe.Add(a, uint32(d1+3))))
	oL = Fg + Nt
	Fh = oL + (Fg + (Ff + (Fe + Fd)))
	Fi = 4
	Fj = Fb - Fi
	if Fj != 0 {
		Fb = Fj
		d1 = d1 + Fi
		Fc = oL
		Fd = Fh
		goto jp
	}
	oM = oL
	oN = Fh
	goto J
jq:
	E1 = fp
	oG = ow
	E2 = ox
	E3 = oy
	E4 = EE
jr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oH = 1
	E5 = oG + oH
	E6 = E1 - oH
	Np = int32(*(*uint8)(unsafe.Add(a, uint32(oG))))
	oI = E2 + Np
	E7 = oI + E3
	E8 = E4 - oH
	if E8 != 0 {
		E1 = E6
		oG = E5
		E2 = oI
		E3 = E7
		E4 = E8
		goto jr
	}
	E9 = E6
	Fa = E5
	oJ = oI
	oK = E7
	goto aZ
ji:
	if 5552 <= uint32(ba) {
		goto js
	}
	Ef = cW
	Eg = ba
	Eh = dX
	Ei = dY
jt:
	au = Ef
	Ej = Eg
	Ek = Eh
	El = Ei
ju:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	M3 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	Em = Ek + M3
	M4 = int32(*(*uint8)(unsafe.Add(a, uint32(au+1))))
	En = Em + M4
	M5 = int32(*(*uint8)(unsafe.Add(a, uint32(au+2))))
	Eo = En + M5
	M6 = int32(*(*uint8)(unsafe.Add(a, uint32(au+3))))
	Ep = Eo + M6
	M7 = int32(*(*uint8)(unsafe.Add(a, uint32(au+4))))
	Eq = Ep + M7
	M8 = int32(*(*uint8)(unsafe.Add(a, uint32(au+5))))
	Er = Eq + M8
	M9 = int32(*(*uint8)(unsafe.Add(a, uint32(au+6))))
	Es = Er + M9
	Na = int32(*(*uint8)(unsafe.Add(a, uint32(au+7))))
	Et = Es + Na
	Nb = int32(*(*uint8)(unsafe.Add(a, uint32(au+8))))
	Eu = Et + Nb
	Nc = int32(*(*uint8)(unsafe.Add(a, uint32(au+9))))
	Ev = Eu + Nc
	Nd = int32(*(*uint8)(unsafe.Add(a, uint32(au+10))))
	Ew = Ev + Nd
	Ne = int32(*(*uint8)(unsafe.Add(a, uint32(au+11))))
	Ex = Ew + Ne
	Nf = int32(*(*uint8)(unsafe.Add(a, uint32(au+12))))
	Ey = Ex + Nf
	Ng = int32(*(*uint8)(unsafe.Add(a, uint32(au+13))))
	Ez = Ey + Ng
	Nh = int32(*(*uint8)(unsafe.Add(a, uint32(au+14))))
	EA = Ez + Nh
	EB = 15
	Ni = int32(*(*uint8)(unsafe.Add(a, uint32(au+EB))))
	hw = EA + Ni
	ov = Em + El + En + Eo + Ep + Eq + Er + Es + Et + Eu + Ev + Ew + Ex + Ey + Ez + EA + hw
	EC = 16
	ED = au + EC
	hx = Ej - EC
	if uint32(EB) < uint32(hx) {
		au = ED
		Ej = hx
		Ek = hw
		El = ov
		goto ju
	}
	if hx == 0 {
		oM = hw
		oN = ov
		goto J
	}
	ow = ED
	fp = hx
	ox = hw
	oy = ov
jv:
	EE = fp & 3
	if EE != 0 {
		goto jq
	}
	E9 = fp
	Fa = ow
	oJ = ox
	oK = oy
	goto aZ
js:
	or = cW
	DR = ba
	DS = dX
	DT = dY
jw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DU = DS
	DV = DT
	os = 0
jx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = or + os
	MN = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	DW = DU + MN
	MO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+1))))
	DX = DW + MO
	MP = int32(*(*uint8)(unsafe.Add(a, uint32(aN+2))))
	DY = DX + MP
	MQ = int32(*(*uint8)(unsafe.Add(a, uint32(aN+3))))
	DZ = DY + MQ
	MR = int32(*(*uint8)(unsafe.Add(a, uint32(aN+4))))
	D0 = DZ + MR
	MS = int32(*(*uint8)(unsafe.Add(a, uint32(aN+5))))
	D1 = D0 + MS
	MT = int32(*(*uint8)(unsafe.Add(a, uint32(aN+6))))
	D2 = D1 + MT
	MU = int32(*(*uint8)(unsafe.Add(a, uint32(aN+7))))
	D3 = D2 + MU
	MV = int32(*(*uint8)(unsafe.Add(a, uint32(aN+8))))
	D4 = D3 + MV
	MW = int32(*(*uint8)(unsafe.Add(a, uint32(aN+9))))
	D5 = D4 + MW
	MX = int32(*(*uint8)(unsafe.Add(a, uint32(aN+10))))
	D6 = D5 + MX
	MY = int32(*(*uint8)(unsafe.Add(a, uint32(aN+11))))
	D7 = D6 + MY
	MZ = int32(*(*uint8)(unsafe.Add(a, uint32(aN+12))))
	D8 = D7 + MZ
	M0 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+13))))
	D9 = D8 + M0
	M1 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+14))))
	Ea = D9 + M1
	M2 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+15))))
	ot = Ea + M2
	Eb = DW + DV + DX + DY + DZ + D0 + D1 + D2 + D3 + D4 + D5 + D6 + D7 + D8 + D9 + Ea + ot
	Ec = os + 16
	if Ec != 5552 {
		DU = ot
		DV = Eb
		os = Ec
		goto jx
	}
	Ed = 65521
	hu = base.I32_rem_u_s(Eb, Ed)
	hv = base.I32_rem_u_s(ot, Ed)
	Ee = 5552
	ou = or + Ee
	dZ = DR - Ee
	if 5551 < uint32(dZ) {
		or = ou
		DR = dZ
		DS = hv
		DT = hu
		goto jw
	}
	if dZ == 0 {
		Fl = hv
		Fm = hu
		goto aY
	}
	if uint32(dZ) < 16 {
		ow = ou
		fp = dZ
		ox = hv
		oy = hu
		goto jv
	}
	Ef = ou
	Eg = dZ
	Eh = hv
	Ei = hu
	goto jt
jj:
	EO = ba
	EP = cW
	oC = dX
	oD = dY
	goto jl
jn:
	E0 = fq - EZ
	goto jo
bn:
	Fo = 64
	goto bo
bp:
	Fp = 128
	goto bq
br:
	Fr = Fq
	goto bs
bt:
	Fs = Fq
	goto bu
bv:
	oR = D
	goto bw
bx:
	Ft = oR
	goto by
bz:
	Fu = Ft
	goto bA
bB:
	Fv = oR
	goto bC
}
func Fn5841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cq, c, C, a8, at, a9, cr, au, ba, D, cs, bb, ct, cu, cv int32
	var bc, cw, bd, cx, E, cy, be, cz, cA, e, cB, f, cC, U, cD, cE int32
	var bf, bg, av, bh, cF, aw, ax, ay, bi, cG, bj, F, V, cH, cI, v int32
	var az, aA, aB, bk, cJ, bl, G, W, cK, cL, bm, bn, cM, aC, bo, H int32
	var cN, cO, cP, cQ, bp, i, X, aD, aE, bq, cR, br, I, cS, cT, aF int32
	var cU, cV, cW, bs, bt, cX, aG, bu, Y, cY, cZ, c0, bv, aH, c1, c2 int32
	var J, K, r, j, Z, bw, g, c3, bx, c4, by, c5, c6, bz, c7, aa int32
	var c8, aI, c9, bA, da, ab, bB, bC, db, dc, dd, bD, de, bE, df, ac int32
	var dg, bF, dh, di, dj, dk, ad, dl, ae, dm, bG, dn, do, bH, bI, dp int32
	var dq, dr, ds, dt, bJ, af, w, bK, ag, du, bL, p, L, k, dv, dw int32
	var bM, dx, bN, aJ, dy, dz, dA, bO, N, aK, bP, x, aL, bQ, aM, bR int32
	var dB, dC, dD, aN, bS, aO, aP, bT, dE, bU, ah, dF, aQ, bV, aR, aS int32
	var bW, dG, bX, ai, dH, dI, bY, dJ, bZ, dK, aj, dL, b0, dM, dN, aT int32
	var dO, dP, dQ, dR, dS, dT, s, dU, t, dV, dW, dX, dY, aU, dZ, d0 int32
	var b1, O, d1, d2, d3, d4, d, d5, ak, d6, d7, al, d8, am, d9, ea int32
	var an, eb, ao, ec, aV, b2, ed, ee, ef, eg, eh, aW, ei, ej, b3, P int32
	var ek, el, em, aX, en, y, eo, ep, eq, er, es, b4, b5, b6, et, b7 int32
	var ap, eu, b8, b9, ev, ew, aY, ex, ca, cb, ey, ez, eA, eB, eC, eD int32
	var aZ, eE, eF, cc, Q, eG, eH, eI, a0, eJ, eK, cd, ce, a1, eL, l int32
	var R, cf, eM, cg, a2, eN, eO, a3, eP, eQ, ch, a4, eR, q, S, ci int32
	var eS, cj, a5, eT, eU, a6, eV, eW, ck, a7, n, eX, aq, eY, ar, eZ int32
	var e0, cl, e1, z, e2, A, T, h, e3, e4, cm, e5, cn, e6, as, e7 int32
	var co, e8, e9, fa, fb, o int32
	var cp, B int64
	u = 0
	cq = m.G0
	c = cq - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l9))) = u
	switch l1 - 1 {
	case 0:
		goto N
	case 1:
		C = 3050
		goto l
	case 2:
		goto O
	default:
		r = l2
		j = u
		Z = u
	}
r:
	if l3 != 0 {
		goto P
	}
	if r|l4 != 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	ae = 0
	m.StepsLeft = b - 1
	Fn5845(m, l0, ae, 1758, 2, ae, ae, ae, 8978282, c)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	o = -1
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return o
h:
	if l3 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5408(m, w)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if j == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 0
s:
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = fb
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn5838(m, c+12, l0, l6)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	cm = Fn5042(m, e4, 8440781)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cm
	m.StepsLeft = b - 1
	cn = Fn5042(m, cm, 8980603)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cn
	as = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, 1759, l6, as, cn, af, as, as, as)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if co == 0 {
		goto h
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[e8].(func(*base.Module, int32))(m, co)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(l9))) = h
	o = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = A
	h = A
	goto b
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	at = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if at == 0 {
		J = l2
		K = u
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if a9 <= 0 {
		J = l2
		K = u
		goto f
	}
	if l2 == 0 {
		e = u
		goto t
	}
	cr = *(*int32)(unsafe.Add(a, uint32(at)))
	au = cr
	ba = a9
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(au)))
	cs = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if cs == l2 {
		goto T
	}
	bb = ba - 1
	if bb != 0 {
		au = au + 4
		ba = bb
		goto S
	}
	e = 0
t:
	cB = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	f = m.T0[cB].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if f == 0 {
		goto U
	}
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cp
	*(*int64)(unsafe.Add(a, uint32(f))) = cp
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+24))
	if bg == 0 {
		goto V
	}
	av = bg
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(av)))
	if bh != 0 {
		av = bh
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = f
X:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	if l1 == 1 {
		goto Y
	}
	if e == 0 {
		J = l2
		K = f
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if cI == 0 {
		aF = l2
		goto u
	}
	if l2 != 0 {
		goto Z
	}
	v = 8534410
aa:
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v == az {
		goto ab
	}
	if v == 0 {
		goto ac
	}
	if az == 0 {
		goto ad
	}
	aA = v
	aB = az
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bk != cJ {
		goto af
	}
	bl = 1
	if bk != 0 {
		aA = aA + bl
		aB = aB + bl
		goto ae
	}
	G = 1
i:
	if G != 0 {
		aF = v
		goto u
	}
	W = 0
	m.StepsLeft = b - 1
	Fn5828(m, l0, C, l6, W, 8722320, v, W, W, W)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	h = e
	goto b
N:
	C = 3082
	goto l
O:
	C = 3081
	goto l
f:
	r = J
	j = 0
	Z = K
	goto r
T:
	ct = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if ct != D {
		e = D
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn5838(m, c+12, l0, l6)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	bc = Fn5042(m, cv, 8632058)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bc
	m.StepsLeft = b - 1
	bd = Fn5042(m, bc, 8980603)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd
	E = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, C, l6, E, bd, E, E, E, E)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if be == 0 {
		h = D
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[cz].(func(*base.Module, int32))(m, be)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA == 0 {
		h = D
		goto b
	}
a:
	m.StepsLeft = b
	return 0
U:
	U = 0
	m.StepsLeft = b - 1
	Fn5490(m, U, U, U, 16, U)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	o = -1
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(bf)+24)) = f
	goto X
ag:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l2
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if c1 == 0 {
		r = l2
		j = i
		Z = f
		goto r
	}
	m.StepsLeft = b - 1
	Fn5826(m, l0, 8757716, 8450053)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	o = -1
	goto d
u:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cU != 0 {
		A = e
		T = f
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cV == l7 {
		A = e
		T = f
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if 0 < bt {
		goto ah
	}
ai:
	aH = 0
aj:
	if aH == 0 {
		J = aF
		K = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aH
	h = e
	goto b
ak:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if 0 < bn {
		goto al
	}
am:
	i = 0
an:
	if i == 0 {
		J = l2
		K = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if X == 0 {
		goto ag
	}
	if l2 == X {
		goto ao
	}
	if l2 == 0 {
		goto ap
	}
	if X == 0 {
		goto aq
	}
	aD = l2
	aE = X
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bq != cR {
		goto as
	}
	br = 1
	if bq != 0 {
		aD = aD + br
		aE = aE + br
		goto ar
	}
	I = 1
j:
	if I != 0 {
		h = i
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	Fn5844(m, l0, 3083, l6, 8919700, l2, l8, cS)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	h = i
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l8
	if l2 == 0 {
		h = e
		goto b
	}
	if e == 0 {
		goto ak
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if cF != 0 {
		A = e
		T = f
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l2 == aw {
		goto at
	}
	if l2 == 0 {
		goto au
	}
	if aw == 0 {
		goto av
	}
	ax = l2
	ay = aw
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bi != cG {
		goto ax
	}
	bj = 1
	if bi != 0 {
		ax = ax + bj
		ay = ay + bj
		goto aw
	}
	F = 1
k:
	if F != 0 {
		A = e
		T = f
		goto e
	}
	V = 0
	m.StepsLeft = b - 1
	Fn5828(m, l0, C, l6, V, 8734944, l2, V, V, V)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	h = e
	goto b
at:
	F = 1
	goto k
au:
	F = 0
	goto k
av:
	F = 0
	goto k
ax:
	F = 0
	goto k
Z:
	v = l2
	goto aa
ab:
	G = 1
	goto i
ac:
	G = 0
	goto i
ad:
	G = 0
	goto i
af:
	G = 0
	goto i
al:
	cM = *(*int32)(unsafe.Add(a, uint32(bm)))
	aC = cM
	bo = bn
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(aC)))
	cN = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if cN == 0 {
		goto az
	}
aA:
	cP = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if cP != l8 {
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(H)+36))
	if cQ != 0 {
		i = H
		goto an
	}
v:
	bp = bo - 1
	if bp != 0 {
		aC = aC + 4
		bo = bp
		goto ay
	}
	goto am
az:
	cO = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if cO != 0 {
		goto v
	}
	goto aA
ao:
	I = 1
	goto j
ap:
	I = 0
	goto j
aq:
	I = 0
	goto j
as:
	I = 0
	goto j
ah:
	cX = *(*int32)(unsafe.Add(a, uint32(bs)))
	aG = cX
	bu = bt
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(aG)))
	cY = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if cY != 0 {
		goto w
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if cZ != aF {
		goto w
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if c0 == l7 {
		aH = Y
		goto aj
	}
w:
	bv = bu - 1
	if bv != 0 {
		aG = aG + 4
		bu = bv
		goto aB
	}
	goto ai
m:
	if uint32(l1) <= 1 {
		goto aC
	}
aD:
	if Z == 0 {
		h = z
		goto b
	}
	A = z
	T = Z
	goto e
g:
	cl = -1
	if l3 != 0 {
		o = cl
		goto d
	}
	m.StepsLeft = b - 1
	Fn5408(m, w)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	o = cl
	goto d
c:
	m.StepsLeft = b - 1
	Fn5817(m, d)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto g
aE:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	z = j
	goto m
x:
	if w == 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bK == 0 {
		goto y
	}
	ag = bK
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if du == 1 {
		goto aG
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if bL != 0 {
		ag = bL
		goto aF
	}
y:
	p = 0
aH:
	if p == 0 {
		goto R
	}
	L = 0
	k = p
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L != 0 {
		goto aI
	}
aJ:
	bM = 0
	dx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	switch dx - 1 {
	case 0, 3:
		N = bM
		goto n
	default:
		x = k
	case 2:
		goto aK
	}
A:
	aL = k
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	if bQ != 0 {
		L = x
		k = bQ
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if p != aM {
		goto aM
	}
	bR = 0
aN:
	if bR != 0 {
		aL = aM
		goto aL
	}
	if x != 0 {
		goto aO
	}
aP:
	dD = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if dD == 0 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bS = 8771712
	if aN == bS {
		goto aQ
	}
	if aN == 0 {
		goto aR
	}
	aO = aN
	aP = bS
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if bT != dE {
		goto aT
	}
	bU = 1
	if bT != 0 {
		aO = aO + bU
		aP = aP + bU
		goto aS
	}
	ah = 1
o:
	if ah == 0 {
		goto B
	}
	dF = *(*int32)(unsafe.Add(a, uint32(p)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	bV = 8771741
	if aQ == bV {
		goto aU
	}
	if aQ == 0 {
		goto aV
	}
	aR = aQ
	aS = bV
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if bW != dG {
		goto aX
	}
	bX = 1
	if bW != 0 {
		aR = aR + bX
		aS = aS + bX
		goto aW
	}
	ai = 1
p:
	if ai != 0 {
		goto aY
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn5838(m, c+12, l0, l6)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	bY = Fn5042(m, dI, 8438039)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bY
	m.StepsLeft = b - 1
	bZ = Fn5042(m, bY, 8980603)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bZ
	aj = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, 1772, l6, aj, bZ, af, aj, aj, aj)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b0 == 0 {
		goto h
	}
	dM = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[dM].(func(*base.Module, int32))(m, b0)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto h
C:
	af = bJ
	w = l3
	goto x
aZ:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	ds = Fn5512(m, dr, bw, -1)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bJ = ds
	goto C
P:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	if bw != 0 {
		goto aZ
	}
	bJ = 8534410
	goto C
a0:
	m.StepsLeft = b - 1
	Fn6050(m, g)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if j != 0 {
		goto aE
	}
	h = 0
	goto b
D:
	m.StepsLeft = b - 1
	Fn6050(m, g)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	af = bH
	w = bI
	goto x
a1:
	bG = 8534410
	m.StepsLeft = b - 1
	dn = Fn5028(m, bG)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+72)) = dn
	bH = bG
	bI = aI
	goto D
Q:
	m.StepsLeft = b - 1
	g = Fn6051(m)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if g != 0 {
		goto a2
	}
	ad = 0
	m.StepsLeft = b - 1
	Fn5490(m, ad, ad, ad, 16, ad)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	o = -1
	goto d
a2:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bx != 0 {
		goto a3
	}
a4:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if by != 0 {
		goto a5
	}
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c6 == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)+296))
	if bz == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5507(m, bz)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+296)) = aa
	if aa == 0 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = c8 + 1
q:
	if r == 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	bA = Fn6135(m, g, r, 2)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if bA != 0 {
		bH = r
		bI = bA
		goto D
	}
	ab = r
E:
	bB = *(*int32)(unsafe.Add(a, _consts[112]))
	if bB != 0 {
		goto a8
	}
	bC = 0
a9:
	if bB != 0 {
		goto ba
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn5838(m, c+12, l0, l6)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	bD = Fn5042(m, dd, 8920975)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bD
	m.StepsLeft = b - 1
	bE = Fn5042(m, bD, 8980603)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bE
	ac = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, 3067, l6, ac, bE, ab, ac, ac, ac)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bF != 0 {
		goto bc
	}
bd:
	m.StepsLeft = b - 1
	Fn6050(m, g)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = dk
	goto d
a3:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto be
	}
bf:
	goto a4
be:
	*(*int32)(unsafe.Add(a, uint32(g)+500)) = c4
	*(*int32)(unsafe.Add(a, uint32(g)+496)) = bx
	goto bf
a5:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if g != 0 {
		goto bg
	}
bh:
	goto a6
bg:
	*(*int32)(unsafe.Add(a, uint32(g)+508)) = c5
	*(*int32)(unsafe.Add(a, uint32(g)+504)) = by
	goto bh
a7:
	if l4 == 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	aI = Fn6136(m, g, l4, l5, 2)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if aI != 0 {
		goto a1
	}
	ab = 8534410
	goto E
bi:
	ab = 0
	goto E
a8:
	bC = 13436064
	goto a9
ba:
	db = *(*int32)(unsafe.Add(a, uint32(bC)))
	if db == 8 {
		goto a0
	}
	goto bb
bc:
	dh = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[dh].(func(*base.Module, int32))(m, bF)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto bd
aG:
	p = ag
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5440(m, L)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5401(m, L)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto aJ
n:
	aK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aK == 0 {
		goto bj
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if base.B2i32(17 < uint32(bP))|base.B2i32(int32(1)<<(uint(bP)%32)&131168 == 0) != 0 {
		L = N
		k = aK
		goto z
	}
	x = N
	goto A
aK:
	bN = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if bN == 0 {
		goto bk
	}
	aJ = bN
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	switch dy {
	case 0:
	default:
		N = bM
		goto n
	case 9, 10, 13, 32:
		goto bm
	}
bk:
	m.StepsLeft = b - 1
	dz = Fn5461(m, k)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz != 1 {
		goto bn
	}
	bO = 0
bo:
	N = bO
	goto n
bm:
	aJ = aJ + 1
	goto bl
bn:
	bO = k
	goto bo
bj:
	x = N
	goto A
aM:
	bR = aM
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5440(m, x)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5401(m, x)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto aP
aY:
	m.StepsLeft = b - 1
	aT = Fn5477(m, p, 8702868)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if aT == 0 {
		goto bp
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	dQ = Fn5512(m, dP, aT, -1)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[dS].(func(*base.Module, int32))(m, aT)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	s = dQ
bq:
	if j == 0 {
		goto br
	}
	n = j
bs:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	if l3 == 0 {
		z = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = 1
	z = n
	goto m
aQ:
	ah = 1
	goto o
aR:
	ah = 0
	goto o
aT:
	ah = 0
	goto o
aU:
	ai = 1
	goto p
aV:
	ai = 0
	goto p
aX:
	ai = 0
	goto p
bp:
	s = 0
	goto bq
F:
	ar = 0
	m.StepsLeft = b - 1
	Fn5490(m, ar, ar, ar, 16, ar)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto g
G:
	aq = 0
	m.StepsLeft = b - 1
	Fn5490(m, aq, aq, aq, 16, aq)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto c
bt:
	m.StepsLeft = b - 1
	Fn5826(m, l0, 8646371, 8665086)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto c
br:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = *(*int32)(unsafe.Add(a, uint32(dU)))
	if t == 0 {
		goto bu
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	d = m.T0[d4].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if d == 0 {
		goto bv
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	d7 = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	al = m.T0[d7].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if al == 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = al
	ea = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	an = m.T0[ea].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if an == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = an
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if b2 != 0 {
		goto by
	}
bz:
	if uint32(l1) < 2 {
		goto bA
	}
	m.StepsLeft = b - 1
	ee = Fn5028(m, 8945089)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eg = Fn5042(m, ee, 8665707)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aW = Fn5042(m, eg, 8980603)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ej - 1 {
	case 0:
		goto bB
	case 1:
		b3 = 1818
		goto H
	default:
	}
bC:
	if aW == 0 {
		goto c
	}
	el = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[el].(func(*base.Module, int32))(m, aW)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto c
bu:
	m.StepsLeft = b - 1
	dV = Fn5028(m, 8945089)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dX = Fn5042(m, dV, 8516660)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aU = Fn5042(m, dX, 8980603)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch d0 - 1 {
	case 0:
		goto bD
	case 1:
		b1 = 1818
		goto I
	default:
	}
bE:
	if aU == 0 {
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[d2].(func(*base.Module, int32))(m, aU)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto g
I:
	O = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, b1, O, O, aU, 8646371, O, O, O)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto bE
bD:
	b1 = 3069
	goto I
bv:
	ak = 0
	m.StepsLeft = b - 1
	Fn5490(m, ak, ak, ak, 16, ak)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto g
bw:
	am = 0
	m.StepsLeft = b - 1
	Fn5490(m, am, am, am, 16, am)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	goto c
bx:
	ao = 0
	m.StepsLeft = b - 1
	Fn5490(m, ao, ao, ao, 16, ao)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	goto c
J:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	S = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ci < S {
		goto bF
	}
	if S <= 0 {
		goto bG
	}
	if 536870911 < uint32(S) {
		goto F
	}
	cj = 1
	a5 = int32(uint32(S+cj)>>(uint(cj)%32)) + S
bH:
	eT = *(*int32)(unsafe.Add(a, uint32(q)))
	eU = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	a6 = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, eT, a5<<2)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if a6 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	eW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ck = a6
	a7 = eW
bI:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(ck+a7<<2))) = d
	n = d
	goto bs
bJ:
	a0 = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 2 <= uint32(eJ) {
		goto bK
	}
	cd = a0
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(t)+64))
	if ce == 0 {
		goto bM
	}
	l = ce
bN:
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cf < R {
		goto bO
	}
	if R <= 0 {
		goto bP
	}
	if 536870911 < uint32(R) {
		goto G
	}
	cg = 1
	a2 = int32(uint32(R+cg)>>(uint(cg)%32)) + R
bQ:
	eN = *(*int32)(unsafe.Add(a, uint32(l)))
	eO = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	a3 = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, eN, a2<<2)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if a3 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	eQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ch = a3
	a4 = eQ
bR:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(ch+a4<<2))) = d
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = s
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if b9 == 0 {
		goto bS
	}
	ca = b9
bT:
	if s != 0 {
		goto bU
	}
	cb = 8925670
bV:
	m.StepsLeft = b - 1
	ey = Fn5115(m, ca, cb, d)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	eA = Fn5028(m, 8945089)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eC = Fn5042(m, eA, 8613958)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aZ = Fn5042(m, eC, 8980603)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch eF - 1 {
	case 0:
		goto bW
	case 1:
		cc = 1818
		goto L
	default:
	}
bX:
	if aZ == 0 {
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[eH].(func(*base.Module, int32))(m, aZ)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto c
bA:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = t
	b8 = t
	goto K
bY:
	switch l1 {
	case 0:
		goto bt
	case 1:
		goto bZ
	default:
		goto bJ
	}
by:
	ed = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if 0 < ed {
		goto bY
	}
	goto bz
H:
	P = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, b3, P, P, aW, 8646371, P, P, P)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto bC
bB:
	b3 = 3069
	goto H
bZ:
	aX = 0
	en = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	y = m.T0[en].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if y == 0 {
		goto b0
	}
	b7 = 0
	base.MemoryFill(m, y, b7, int32(84))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = ap
	if ap == b7 {
		goto M
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = eu + 1
M:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = y
	if y != 0 {
		b8 = y
		goto K
	}
	goto c
b0:
	if l0 != 0 {
		goto b1
	}
	b4 = aX
	b5 = aX
	b6 = aX
b2:
	m.StepsLeft = b - 1
	Fn5490(m, b5, b4, b6, 16, 0)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto M
b1:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ep + 1
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	er = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b4 = es
	b5 = er
	b6 = eq
	goto b2
bS:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	m.StepsLeft = b - 1
	aY = Fn5107(m, 5, ew)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = aY
	if aY == 0 {
		goto c
	}
	ca = aY
	goto bT
bU:
	cb = s
	goto bV
L:
	Q = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, cc, Q, Q, aZ, 8646371, Q, Q, Q)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto bX
bW:
	cc = 3069
	goto L
bK:
	eK = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	cd = eK
	goto bL
bM:
	m.StepsLeft = b - 1
	a1 = Fn5846(m)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = a1
	if a1 == 0 {
		goto c
	}
	l = a1
	goto bN
bO:
	eM = *(*int32)(unsafe.Add(a, uint32(l)))
	ch = eM
	a4 = cf
	goto bR
bP:
	a2 = 20
	goto bQ
bF:
	eS = *(*int32)(unsafe.Add(a, uint32(q)))
	ck = eS
	a7 = ci
	goto bI
bG:
	a5 = 20
	goto bH
aC:
	e2 = *(*int32)(unsafe.Add(a, uint32(z)+36))
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = e2 + 1
	goto aD
}
func Fn5998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	oa = Fn5984(m)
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
	ah = 8986334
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
	uw = *(*int32)(unsafe.Add(a, _consts[110]))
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
	og = Fn5996(m, ah)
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
	c8 = Fn5028(m, ah)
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
	uK = *(*int32)(unsafe.Add(a, _consts[110]))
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
	uI = *(*int32)(unsafe.Add(a, _consts[110]))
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
	nV = 8891281
bP:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = nV
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(d))) = gW
	if a4 != 0 {
		goto bQ
	}
	nW = 8891281
bR:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = nW
	m.StepsLeft = b - 1
	uG = Fn17639(m, gw, nT, 8501550, d)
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
	uE = *(*int32)(unsafe.Add(a, _consts[110]))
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
	Fn5993(m, k)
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
	Fn5993(m, k)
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
	sS = *(*int32)(unsafe.Add(a, _consts[114]))
	sT = *(*int32)(unsafe.Add(a, _consts[111]))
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
	uS = *(*float64)(unsafe.Add(a, _consts[115]))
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
	lc = Fn17891(m, e, lb, lb)
	a = m.M
	b = m.StepsLeft
	if lc|base.B2i32(l2 == 0) != 0 {
		g = lc
		goto c
	}
	sk = *(*int32)(unsafe.Add(a, _consts[111]))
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
	sm = Fn5028(m, e)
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
	e6 = Fn17891(m, e, k8, k8)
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
	e7 = Fn6005(m, e)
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
	si = Fn5352(m, l3, e)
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
	e4 = Fn17891(m, e, k5, k5)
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
	e5 = Fn6005(m, e)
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
	r5 = Fn5361(m, 0, k7, e, l3)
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
	rS = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	k1 = Fn6002(m, rS, e, l2, l3)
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
	kN = Fn17891(m, e, kM, kM)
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
	bo = Fn6005(m, e)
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
	kW = Fn5118(m, kV, e)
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
	kZ = Fn5118(m, kY, e)
	a = m.M
	b = m.StepsLeft
	if kZ != 0 {
		e2 = kZ
		goto az
	}
E:
	m.StepsLeft = b - 1
	rP = Fn5182(m, e)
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
	rC = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	rD = Fn6002(m, rC, e, l2, l3)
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
	rb = *(*int32)(unsafe.Add(a, _consts[111]))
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
	rd = Fn5028(m, kn)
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
	qI = *(*int32)(unsafe.Add(a, _consts[111]))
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
	qK = *(*int32)(unsafe.Add(a, _consts[111]))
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
	pJ = *(*int32)(unsafe.Add(a, _consts[111]))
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
	pL = Fn17639(m, aG, jf, 8889535, d - -64)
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
	qx = *(*int32)(unsafe.Add(a, _consts[110]))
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
	pz = *(*int32)(unsafe.Add(a, _consts[111]))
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
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[118]))))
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
	iv = Fn17891(m, e, 1, 0)
	a = m.M
	b = m.StepsLeft
	if iv|base.B2i32(l2 == 0) != 0 {
		g = iv
		goto c
	}
	ps = *(*int32)(unsafe.Add(a, _consts[111]))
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
	pp = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	pq = Fn6002(m, pp, e, l2, l3)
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
	pl = *(*int32)(unsafe.Add(a, _consts[111]))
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
	pn = Fn5028(m, e)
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
	pd = *(*int32)(unsafe.Add(a, _consts[111]))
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
	pf = Fn5028(m, a7)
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
	o8 = *(*int32)(unsafe.Add(a, _consts[111]))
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
	pa = Fn5028(m, e)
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
	oz = *(*int32)(unsafe.Add(a, _consts[111]))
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
	or = *(*int32)(unsafe.Add(a, _consts[111]))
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
	ot = Fn5028(m, gS)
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
	om = *(*int32)(unsafe.Add(a, _consts[111]))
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
	oo = Fn5028(m, gQ)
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
	oi = *(*int32)(unsafe.Add(a, _consts[111]))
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
	ok = Fn5028(m, e)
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
	da = Fn5995(m, e)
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
	oH = *(*int32)(unsafe.Add(a, uint32(hr<<2)+uint32(_consts[120])))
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
	oG = *(*int32)(unsafe.Add(a, uint32(hr<<2)+uint32(_consts[121])))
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
	o6 = *(*int32)(unsafe.Add(a, _consts[111]))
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
	dF = Fn5996(m, e)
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
	pj = Fn6074(m, ik, il)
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
	ii = Fn5045(m, D, E+12)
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
	io = Fn5045(m, aB, E+12)
	a = m.M
	b = m.StepsLeft
	if io < 0 {
		L = aB
		goto w
	}
	ip = io
fn:
	m.StepsLeft = b - 1
	pk = Fn6074(m, ip, il)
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
	pv = Fn5027(m, ba, bP)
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
	Fn5993(m, l)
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
	Fn5993(m, l)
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
	qD = *(*int32)(unsafe.Add(a, _consts[110]))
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
	qv = Fn6003(m, d+96, 0)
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
	qr = Fn6003(m, jH, 255)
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
	qt = Fn6003(m, jH, 0)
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
	qn = Fn6003(m, jG, 65535)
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
	qp = Fn6003(m, jG, 0)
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
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 10690632
	ep = d + 96
	jA = d + 84
	eq = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(ep)))
	jC = jB + 1
	m.StepsLeft = b - 1
	qi = Fn17663(m, jC, 8890236)
	a = m.M
	b = m.StepsLeft
	if qi != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	qj = Fn17663(m, eq+1, 8890236)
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
	ql = Fn6003(m, ep, 0)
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
	qe = Fn6003(m, jz, 127)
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
	qg = Fn6003(m, jz, -128)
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
	qa = Fn6003(m, jy, 32767)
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
	qc = Fn6003(m, jy, -32768)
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
	p6 = Fn6003(m, jx, 2147483647)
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
	p8 = Fn6003(m, jx, -2147483648)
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
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 10690608
	el = d + 96
	jr = d + 84
	em = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(el)))
	jt = js + 1
	m.StepsLeft = b - 1
	p1 = Fn17663(m, jt, 8890236)
	a = m.M
	b = m.StepsLeft
	if p1 != 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	p2 = Fn17663(m, em+1, 8890236)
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
	p4 = Fn6003(m, el, 0)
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
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 10690544
	bW = d + 96
	bX = d + 84
	ef = *(*int32)(unsafe.Add(a, uint32(bX)))
	jh = *(*int32)(unsafe.Add(a, uint32(bW)))
	ji = jh + 1
	m.StepsLeft = b - 1
	pV = Fn17663(m, ji, 8890236)
	a = m.M
	b = m.StepsLeft
	if pV != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	pW = Fn17663(m, ef+1, 8890236)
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
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 10690576
	ei = *(*int32)(unsafe.Add(a, uint32(bX)))
	jm = *(*int32)(unsafe.Add(a, uint32(bW)))
	jn = jm + 1
	m.StepsLeft = b - 1
	pY = Fn17663(m, jn, 8890236)
	a = m.M
	b = m.StepsLeft
	if pY != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	pZ = Fn17663(m, ei+1, 8890236)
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
	pT = Fn6003(m, d+96, 0)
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
	pR = Fn6003(m, d+96, 0)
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
	pP = Fn6003(m, d+96, 0)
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
	pX = Fn17663(m, ji, ef+1)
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
	p0 = Fn17663(m, jn, ei+1)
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
	p3 = Fn17663(m, jt, em+1)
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
	qk = Fn17663(m, jC, eq+1)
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
	qF = *(*int32)(unsafe.Add(a, _consts[110]))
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
	qA = *(*int32)(unsafe.Add(a, _consts[111]))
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
	Fn5490(m, b6, b6, b6, 15, b6)
	a = m.M
	b = m.StepsLeft
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	qN = *(*int32)(unsafe.Add(a, _consts[110]))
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
	qS = *(*int32)(unsafe.Add(a, _consts[111]))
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
	bj = Fn5027(m, aZ, w)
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
	Fn5490(m, ca, ca, ca, 15, ca)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	qW = *(*int32)(unsafe.Add(a, _consts[110]))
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
	bk = Fn5028(m, eO)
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
	km = Fn5169(m, bk)
	a = m.M
	b = m.StepsLeft
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	q8 = *(*int32)(unsafe.Add(a, _consts[110]))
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
	Fn5158(m, km)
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
	eN = Fn5996(m, e)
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
	rq = Fn5118(m, kF, e)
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
	rt = *(*int32)(unsafe.Add(a, _consts[111]))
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
	rz = *(*int32)(unsafe.Add(a, _consts[110]))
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
	bm = Fn6073(m, bl, -1, eR)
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
	eS = Fn6073(m, kq, -1, kp)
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
	ce = Fn5389(m, e, d+96)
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
	kx = Fn5471(m, l3, kv)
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
	rk = Fn5028(m, rj)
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
	ro = *(*int32)(unsafe.Add(a, _consts[110]))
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
	rm = *(*int32)(unsafe.Add(a, _consts[110]))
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
	rs = Fn5118(m, kG, e)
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
	rv = Fn5028(m, e)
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
	rx = *(*int32)(unsafe.Add(a, _consts[110]))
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
	rG = *(*int32)(unsafe.Add(a, _consts[110]))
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
	kQ = Fn5118(m, kP, bo)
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
	kT = Fn5118(m, kS, bo)
	a = m.M
	b = m.StepsLeft
	if kT != 0 {
		e1 = kT
		goto aZ
	}
I:
	m.StepsLeft = b - 1
	rL = Fn5182(m, bo)
	a = m.M
	b = m.StepsLeft
	e1 = rL
aZ:
	rM = *(*int32)(unsafe.Add(a, _consts[110]))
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
	rV = *(*int32)(unsafe.Add(a, _consts[111]))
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
	rX = Fn5028(m, e)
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
	r1 = Fn5361(m, 0, k7, e5, l3)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	r3 = *(*int32)(unsafe.Add(a, _consts[110]))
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
	r7 = *(*int32)(unsafe.Add(a, _consts[111]))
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
	r9 = Fn5028(m, e)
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
	se = Fn5352(m, l3, e7)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	sg = *(*int32)(unsafe.Add(a, _consts[110]))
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
	sA = *(*int32)(unsafe.Add(a, _consts[111]))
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
	sE = Fn5028(m, e)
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
	bq = Fn6073(m, bp, -1, e9)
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
	fa = Fn6073(m, lf, -1, le)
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
	sI = *(*int32)(unsafe.Add(a, _consts[110]))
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
	br = Fn5389(m, e, d+96)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	sr = *(*int32)(unsafe.Add(a, uint32(d)+96))
	m.StepsLeft = b - 1
	fe = Fn5471(m, l3, sr)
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
	st = *(*int32)(unsafe.Add(a, _consts[110]))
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
	sv = *(*int32)(unsafe.Add(a, _consts[110]))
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
	sy = *(*int32)(unsafe.Add(a, _consts[110]))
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
	sC = *(*int32)(unsafe.Add(a, _consts[110]))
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
	sG = Fn5028(m, ff)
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
	sM = *(*int32)(unsafe.Add(a, _consts[114]))
	sN = *(*int32)(unsafe.Add(a, _consts[111]))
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
	uO = *(*float64)(unsafe.Add(a, _consts[122]))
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
	uN = *(*float64)(unsafe.Add(a, _consts[122]))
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
	sX = *(*int32)(unsafe.Add(a, _consts[114]))
	sY = *(*int32)(unsafe.Add(a, _consts[111]))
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
	s3 = Fn17641(m, e, 8632167, d+48)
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
	Fn5993(m, q)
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
		uQ = *(*float64)(unsafe.Add(a, _consts[115]))
		*(*float32)(unsafe.Add(a, uint32(n)+8)) = base.F32_demote_f64(uQ)
		*(*int32)(unsafe.Add(a, uint32(l2))) = n
		i = c
		goto e
	}
	uP = *(*float64)(unsafe.Add(a, _consts[123]))
	*(*float32)(unsafe.Add(a, uint32(n)+8)) = base.F32_demote_f64(uP)
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	i = c
	goto e
cw:
	uR = *(*float64)(unsafe.Add(a, _consts[123]))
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
	s0 = Fn17641(m, e, 8633408, d+32)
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
	Fn5993(m, q)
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
	tH = *(*int32)(unsafe.Add(a, uint32(fU<<2)+uint32(_consts[120])))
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
	tG = *(*int32)(unsafe.Add(a, uint32(fU<<2)+uint32(_consts[121])))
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
	t8 = *(*int32)(unsafe.Add(a, uint32(gg<<2)+uint32(_consts[120])))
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
	t7 = *(*int32)(unsafe.Add(a, uint32(gg<<2)+uint32(_consts[121])))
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
	uz = *(*int32)(unsafe.Add(a, _consts[111]))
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
	uB = *(*int32)(unsafe.Add(a, _consts[111]))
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
	Fn5993(m, C)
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
func Fn6002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn5028(m, l1)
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
	J = Fn5998(m, l0, j, q, l3, q, 1, q)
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
	L = Fn17670(m, j)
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
	O = *(*int32)(unsafe.Add(b, _consts[110]))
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
func Fn13785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, hu, c, c8, c9, ab, ac, ad, da, db, dc, dd, de, df, dg, dh int32
	var ae, Q, R, hv, bj, bk, t, hw, hx, bl, hy, hz, di, hA, hB, hC int32
	var dj, dk, dl, dm, f, g, j, h, i, k, hD, hE, hF, hG, bm, dn int32
	var hH, do, dp, ao, p, dq, hI, S, hJ, hK, bn, hL, ap, hM, hN, F int32
	var dr, hO, hP, bo, ds, dt, hQ, hR, hS, aJ, hT, hU, hV, aK, du, dv int32
	var aL, hW, hX, af, hY, hZ, h0, bp, h1, h2, aM, h3, h4, h5, h6, aN int32
	var bq, dw, br, C, bs, bt, h7, dx, dy, h8, h9, ia, dz, bu, ib, bv int32
	var ic, id, dA, dB, dC, ie, dD, ig, dE, ih, ag, ii, ij, ik, bw, dF int32
	var il, im, in, io, ip, dG, iq, ir, bx, dH, by, bz, bA, bB, aq, is int32
	var it, dI, dJ, iu, bC, bD, bE, ah, ar, bF, iv, bG, dK, iw, dL, dM int32
	var dN, dO, dP, bH, ix, iy, iz, iA, iB, dQ, dR, dS, as, bI, bJ, dT int32
	var bK, iC, iD, iE, dU, dV, dW, at, au, bL, iF, iG, dX, iH, iI, iJ int32
	var iK, d, bM, e, dY, iL, iM, aO, dZ, d0, iN, iO, iP, d1, iQ, iR int32
	var iS, H, av, w, T, iT, aw, d2, iU, r, d3, d4, iV, iW, d5, d6 int32
	var iX, iY, iZ, i0, ax, i1, i2, i3, i4, aP, i5, bN, i6, d7, d8, bO int32
	var d9, i7, ea, i8, eb, i9, ec, ja, jb, jc, jd, je, jf, jg, ed, jh int32
	var ee, ef, eg, ji, eh, ay, jj, I, jk, aQ, bP, bQ, bR, jl, bS, jm int32
	var jn, aR, bT, jo, jp, ei, jq, jr, bU, aS, aT, js, bV, x, aU, jt int32
	var ju, ej, jv, jw, jx, jy, jz, jA, bW, ek, el, em, en, eo, ep, eq int32
	var er, aV, aW, jB, l, D, jC, es, jD, bX, jE, jF, jG, jH, jI, jJ int32
	var jK, jL, jM, jN, jO, jP, jQ, jR, bY, jS, jT, jU, jV, jW, y, et int32
	var eu, jX, bZ, jY, ev, ew, jZ, ex, j0, j1, ey, ez, j2, eA, eB, j3 int32
	var eC, j4, j5, eD, eE, j6, j7, b0, j8, aX, aY, j9, o, eF, eG, ka int32
	var b1, b2, kb, eH, ai, kc, kd, ke, aZ, eI, kf, kg, kh, ki, b3, kj int32
	var eJ, eK, kk, eL, kl, km, kn, eM, eN, ko, eO, kp, kq, kr, a0, b4 int32
	var b5, eP, b6, aj, eQ, ks, eR, eS, kt, eT, ku, kv, b7, b8, kw, eU int32
	var eV, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, b9, eW, kH, a1, kI int32
	var kJ, kK, ca, eX, kL, a2, eY, kM, kN, eZ, kO, z, J, kP, kQ, kR int32
	var kS, kT, kU, kV, kW, kX, kY, e0, kZ, K, k0, s, e1, k1, k2, k3 int32
	var k4, k5, k6, a3, e2, k7, k8, k9, la, cb, lb, e3, e4, lc, e5, ld int32
	var le, e6, a4, lf, e7, lg, e8, lh, e9, fa, li, fb, lj, lk, fc, fd int32
	var fe, ll, lm, ln, lo, cc, lp, lq, a5, ff, cd, fg, fh, ak, lr, fi int32
	var ls, a6, lt, lu, fj, lv, lw, lx, fk, ly, lz, lA, fl, lB, lC, ce int32
	var fm, cf, fn, lD, fo, lE, lF, fp, fq, lG, a7, cg, lH, lI, L, lJ int32
	var lK, lL, ch, lM, lN, fr, lO, lP, fs, U, ft, lQ, fu, fv, lR, fw int32
	var fx, lS, fy, lT, lU, lV, lW, lX, ci, al, fz, lY, E, fA, lZ, l3 int32
	var fB, l4, fC, V, fD, l5, fE, fF, l6, fG, fH, l7, fI, l8, l9, ma int32
	var cj, mb, mc, fJ, md, me, fK, mf, mg, ck, mh, mi, mj, mk, ml, cl int32
	var mm, W, mn, u, mo, mp, mq, mr, ms, mt, mu, cm, mv, fL, fM, mw int32
	var fN, mx, my, fO, cn, fP, fQ, mz, fR, mA, fS, fT, mB, fU, mC, mD int32
	var fV, fW, fX, mE, mF, co, mG, mH, fY, mI, az, mJ, fZ, mK, mL, cp int32
	var mM, mN, mO, f0, X, cq, f1, mP, q, cr, mQ, mR, aA, f2, cs, mS int32
	var ct, cu, cv, f3, mT, mU, f4, f5, f6, f7, f8, aB, f9, mV, mW, mX int32
	var mY, cw, mZ, ga, gb, m0, gc, m1, m2, a8, m3, gd, ge, m4, gf, m5 int32
	var m6, cx, m7, gg, gh, m8, gi, m9, na, nb, gj, gk, nc, gl, nd, ne int32
	var cy, gm, cz, cA, a9, nf, gn, gp, ng, gq, nh, ni, gr, gs, nj, gt int32
	var gu, nk, nl, nm, nn, cB, no, gv, gw, np, am, cC, cD, gx, nq, gy int32
	var nr, ns, cE, ba, bb, gz, nt, v, nu, gA, nv, gB, nw, gC, nx, ny int32
	var nz, nA, nB, nC, cF, nD, nE, nF, gD, nG, gE, cG, gF, nH, N, nI int32
	var n, nJ, nK, nL, cH, cI, nM, aC, cJ, bc, gG, nN, nO, nP, nQ, cK int32
	var nR, gH, gI, nS, gJ, nT, nU, bd, nV, gK, gL, nW, gM, nX, nY, nZ int32
	var gN, gO, n0, gP, n1, n2, gQ, gR, A, gS, gT, cL, n3, n4, n5, n6 int32
	var cM, gU, n7, B, n8, gV, n9, gW, oa, gX, ob, gY, oc, gZ, od, g0 int32
	var g1, oe, g2, of, og, oh, oi, cN, cO, g3, g4, g5, g6, oj, ok, g7 int32
	var ol, om, on, g8, cP, an, g9, G, cQ, oo, op, oq, or, os, cR, cS int32
	var ot, ou, ov, ow, ha, ox, oy, oz, hb, aD, hc, oA, oB, oC, aE, oD int32
	var oE, oF, oG, hd, oH, oI, oJ, cT, Y, oK, cU, cV, he, hf, cW, cX int32
	var be, cY, oL, oM, cZ, oN, oO, bf, oP, oQ, oR, oS, Z, c0, c1, aF int32
	var oT, oU, oV, hg, hh, oW, oX, oY, oZ, o0, bg, o1, o2, o3, o4, o5 int32
	var o6, c2, aa, o7, c3, c4, hi, hj, aG, hk, o8, hl, hm, aH, o9, pa int32
	var pb, pc, pd, pe, bh, pf, pg, ph, pi, pj, bi, pk, pl, pm, pn, po int32
	var pp, pq, pr, ps, pt, pu, pv, pw, px, O, py, aI, pz, hn, ho, c5 int32
	var hp, c6, hq, pA, c7, pB, pC, pD, pE, pF, pG, pH int32
	var hr, pI int64
	var hs, ht float64
	P = 0
	hu = m.G0
	c = hu - 2288
	m.G0 = c
	c8 = l0 + 2064
	c9 = l0 + 6200
	ab = l0 + 4112
	ac = l0 + 3088
	ad = l0 + 12
	da = -1
	db = P
	dc = P
	dd = P
	de = P
	df = P
	dg = P
	dh = P
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if da != 1 {
		goto O
	}
	dm = db
	f = dc
	g = dd
	j = de
	h = df
	i = dg
	k = dh
P:
	if dm != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	hF = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	Fn13660(m, hF, l1, 8817, 8818)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	bm = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if bm != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	hH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	do = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if do != 0 {
		goto T
	}
U:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dp != 0 {
		goto V
	}
W:
	du = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	switch du {
	case 0:
		goto t
	case 1, 2, 3, 4:
		goto X
	default:
		dv = 0
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	aL = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if aL != 0 {
		goto Z
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	hX = *(*int32)(unsafe.Add(a, uint32(c)+188))
	af = *(*int32)(unsafe.Add(a, uint32(c)+184))
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[124])))
	hs = float64(0.0254)
	ht = float64(0.5)
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	h0 = 1
	bp = 0
	if base.B2i32(hX == bp)|base.B2i32(af == bp) == bp {
		goto aa
	}
ab:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	if h2 == 0 {
		goto ac
	}
	id = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	dA = base.B2i32(id != 0)
	dB = *(*int32)(unsafe.Add(a, uint32(c)+184))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+188))
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	if ie != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	dE = 0
	m.StepsLeft = b - 1
	Fn13661(m, dC, dB, g, f, 8, 2, dA, dE, dE)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ag = j
u:
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	if ii != 0 {
		goto ae
	}
af:
	bx = 0
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if bx < dH {
		goto ag
	}
	by = bx
ah:
	bz = by
	bA = h
	bB = c9
	aq = bx
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bz != 0 {
		goto aj
	}
	if aq != 0 {
		goto ak
	}
al:
	iB = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if iB != 0 {
		goto am
	}
	dV = 0
	if dV < ag {
		goto an
	}
	dW = dV
ao:
	at = c + 192
	au = c8
	bL = dW
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bL == 0 {
		goto v
	}
	iF = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*uint8)(unsafe.Add(a, uint32(at+2))) = uint8(iF)
	iG = *(*int32)(unsafe.Add(a, uint32(au-2048)))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(iG)
	dX = 1
	iH = *(*int32)(unsafe.Add(a, uint32(au-1024)))
	*(*uint8)(unsafe.Add(a, uint32(at+dX))) = uint8(iH)
	at = at + 3
	au = au + 4
	bL = bL - dX
	goto ap
aq:
	m.G0 = c + 2288
	m.StepsLeft = b
	return aI
a:
	pz = int32(m.ExcTag)
	pI = int64(m.ExcVals[0])
	m.ExcPending = 0
	if pz == 0 {
		goto ar
	}
	m.ExcPending = 1
as:
	m.StepsLeft = b
	return 0
e:
	goto aq
O:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = hv
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = bj
	bk = 1
	if base.B2i32(R == bj)|base.B2i32(Q == bj) != 0 {
		aI = bk
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = R
	m.StepsLeft = b - 1
	t = Fn13747(m, c+12)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if t != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = t
	if t == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = R
	m.StepsLeft = b - 1
	di = Fn13748(m, t)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = di
	if di == 0 {
		goto aw
	}
	dj = c + 12
	dk = c + 8
	dl = 0
	if 0|base.B2i32(dk == dl) == dl {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int64)(unsafe.Add(a, uint32(t)+292)) = -4294959104
	*(*int64)(unsafe.Add(a, uint32(t)+308)) = 4294967304
	hr = 64424509448
	*(*int64)(unsafe.Add(a, uint32(t)+300)) = hr
	*(*int64)(unsafe.Add(a, uint32(t)+328)) = 8
	*(*int32)(unsafe.Add(a, uint32(t)+316)) = -1
	*(*int64)(unsafe.Add(a, uint32(t)+320)) = hr
	hx = *(*int32)(unsafe.Add(a, uint32(t)+220))
	*(*int32)(unsafe.Add(a, uint32(t)+220)) = hx | 2097152
	bl = 0
	m.StepsLeft = b - 1
	Fn13660(m, t, bl, bl, bl)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = R
	m.StepsLeft = b - 1
	Fn13568(m, 8951972, 0)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	aI = bk
	goto e
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = R
	m.StepsLeft = b - 1
	Fn13568(m, 8951922, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = R
	m.StepsLeft = b - 1
	Fn13681(m, c+188, 0)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	aI = bk
	goto e
ay:
	dm = 0
	f = Q
	g = R
	j = ae
	h = ac
	i = ad
	k = ab
	goto P
ax:
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	goto ay
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn13568(m, 8959865, 0)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn13681(m, c+188, c+184)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	aI = 1
	goto e
R:
	dn = 2147483647
	*(*int32)(unsafe.Add(a, uint32(bm)+784)) = dn
	*(*int32)(unsafe.Add(a, uint32(bm)+780)) = dn
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(do)+296)) = hH
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	ao = dp << 3 & 248
	p = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if p != 0 {
		goto az
	}
aA:
	goto W
az:
	dq = 8
	switch ao & 255 {
	case 0:
		S = dq
		goto c
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5, 6, 7:
		goto aF
	default:
	}
	S = ao
c:
	*(*uint8)(unsafe.Add(a, uint32(p)+438)) = uint8(S)
	hJ = *(*int32)(unsafe.Add(a, uint32(p)+396))
	if hJ == 0 {
		aK = ao
		goto o
	}
	hK = *(*int32)(unsafe.Add(a, uint32(p)+364))
	if hK == 1 {
		goto aG
	}
	bn = ao
aH:
	hL = *(*int32)(unsafe.Add(a, uint32(p)+360))
	if hL == 1 {
		goto aI
	}
	ap = bn
aJ:
	if ap&224 == 0 {
		F = ap
		goto w
	}
	hM = *(*int32)(unsafe.Add(a, uint32(p)+392))
	if hM != 0 {
		F = ap
		goto w
	}
	m.StepsLeft = b - 1
	Fn13653(m, p, 8429228)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	F = ap & -225
w:
	dr = *(*int32)(unsafe.Add(a, uint32(p)+360))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+441)))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+444)))
	bo = hO * hP
	if 8 <= uint32(bo) {
		goto aK
	}
	ds = int32(uint32(bo*dr+7) >> 3)
aL:
	dt = ds + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(p)+400))
	if hQ == 0 {
		goto aM
	}
aN:
	aJ = 1
	if uint32(int32(uint32(F)>>4)&aJ+int32(uint32(F)>>5)&aJ+int32(uint32(F)>>6)&aJ+int32(uint32(F)>>7)&aJ) < 2 {
		aK = F
		goto o
	}
	hT = *(*int32)(unsafe.Add(a, uint32(p)+404))
	if hT != 0 {
		aK = F
		goto o
	}
	m.StepsLeft = b - 1
	hU = Fn13641(m, p, dt)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+404)) = hU
	aK = F
o:
	*(*uint8)(unsafe.Add(a, uint32(p)+438)) = uint8(aK)
	goto aA
aE:
	S = 128
	goto c
aD:
	S = 64
	goto c
aC:
	S = 32
	goto c
aB:
	S = 16
	goto c
aF:
	m.StepsLeft = b - 1
	Fn13654(m, p, 8891222)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	S = dq
	goto c
aG:
	bn = ao & -225
	goto aH
aI:
	ap = bn & -209
	goto aJ
aK:
	ds = dr * int32(uint32(bo)>>3)
	goto aL
aM:
	m.StepsLeft = b - 1
	hR = Fn13641(m, p, dt)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+400)) = hR
	goto aN
X:
	dv = du
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(aL)+312)) = dv
	hW = *(*int32)(unsafe.Add(a, uint32(aL)+220))
	*(*int32)(unsafe.Add(a, uint32(aL)+220)) = hW | 1
	goto t
aa:
	*(*uint8)(unsafe.Add(a, uint32(af)+160)) = uint8(h0)
	*(*int32)(unsafe.Add(a, uint32(af)+156)) = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_div(base.F64_convert_i32_u(hZ), hs), ht))
	*(*int32)(unsafe.Add(a, uint32(af)+152)) = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_div(base.F64_convert_i32_u(hY), hs), ht))
	h1 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = h1 | 128
	goto ab
b:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn13681(m, c+188, c+184)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	aI = O
	goto e
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if h3 < aM {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = -1
x:
	aN = 0
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 1024 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c+1232+aN))) = -1
	aN = aN + 4
	goto aQ
aO:
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if h4 < 0 {
		goto x
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	h6 = *(*int32)(unsafe.Add(a, uint32(h+h5<<2)))
	if h6 == 0 {
		goto x
	}
	goto aP
aR:
	bq = 0
	if bq < aM {
		goto aS
	}
	dw = bq
aT:
	br = dw
	C = bq
	bs = h
	bt = c + 1232
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br != 0 {
		goto aV
	}
	if C == 0 {
		goto aW
	}
	if C < aM {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	ia = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if C < 3 {
		bu = 1
		goto y
	}
	if uint32(C) < 5 {
		bu = 2
		goto y
	}
	if uint32(C) < 17 {
		goto aZ
	}
	dz = 8
a0:
	bu = dz
y:
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	bv = 0
	m.StepsLeft = b - 1
	Fn13661(m, h9, ia, g, f, bu, 3, base.B2i32(ib != bv), bv, bv)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	ag = C
	goto u
aS:
	dw = aM
	goto aT
aV:
	h7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if h7 == 0 {
		goto a1
	}
	dx = C
a2:
	dy = 4
	br = br - 1
	C = dx
	bs = bs + dy
	bt = bt + dy
	goto aU
a1:
	*(*int32)(unsafe.Add(a, uint32(bt))) = C
	dx = C + 1
	goto a2
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn13568(m, 8963390, 0)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	O = 1
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 1
	goto aY
aZ:
	dz = 4
	goto a0
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	dD = 0
	m.StepsLeft = b - 1
	Fn13661(m, dC, dB, g, f, 8, 6, dA, dD, dD)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ag = j
	goto u
f:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	d = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bM = 0
	e = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if base.B2i32(d == bM)|base.B2i32(e == bM) == bM {
		goto a3
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	aE = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if aE == 0 {
		goto z
	}
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+440)))
	if 7 < uint32(oD) {
		goto z
	}
	oE = 8
	*(*uint8)(unsafe.Add(a, uint32(aE)+441)) = uint8(oE)
	oF = *(*int32)(unsafe.Add(a, uint32(aE)+224))
	*(*int32)(unsafe.Add(a, uint32(aE)+224)) = oF | 4
z:
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	if oG != 0 {
		goto a5
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if o4 != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pq = *(*int32)(unsafe.Add(a, uint32(c)+188))
	pr = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn13680(m, pq, pr)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pt = *(*int32)(unsafe.Add(a, uint32(c)+188))
	pu = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn13679(m, pt, pu)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
A:
	O = 0
	goto b
ae:
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	if ij != 0 {
		goto f
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if ik < 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	dF = 255
	il = bw & dF
	*(*uint16)(unsafe.Add(a, uint32(c)+972)) = uint16(il)
	im = int32(uint32(bw&65280) >> 8)
	*(*uint16)(unsafe.Add(a, uint32(c)+970)) = uint16(im)
	in = int32(uint32(bw)>>16) & dF
	*(*uint16)(unsafe.Add(a, uint32(c)+968)) = uint16(in)
	io = *(*int32)(unsafe.Add(a, uint32(c)+188))
	ip = *(*int32)(unsafe.Add(a, uint32(c)+184))
	dG = 0
	m.StepsLeft = b - 1
	Fn13665(m, io, ip, dG, dG, c+966)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	if ir != 0 {
		goto f
	}
	goto af
ag:
	by = dH
	goto ah
aj:
	is = *(*int32)(unsafe.Add(a, uint32(bA)))
	if is == 0 {
		goto a7
	}
	dI = aq
a8:
	dJ = 4
	bz = bz - 1
	bA = bA + dJ
	bB = bB + dJ
	aq = dI
	goto ai
a7:
	it = *(*int32)(unsafe.Add(a, uint32(bB)))
	dI = aq + base.B2i32(it != 0)
	goto a8
ak:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if iu == 0 {
		goto a9
	}
ba:
	bC = h
	bD = c + 1232
	bE = c9
	ah = 0
	ar = ag - 1
	bF = by
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	ix = *(*int32)(unsafe.Add(a, uint32(c)+188))
	iy = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn13665(m, ix, iy, c+976, aq, 0)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	if iA != 0 {
		goto f
	}
	goto al
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 1
	goto ba
bc:
	iv = *(*int32)(unsafe.Add(a, uint32(bC)))
	if iv == 0 {
		goto bd
	}
	dO = ah
	dP = ar
be:
	bH = 4
	bC = bC + bH
	bD = bD + bH
	bE = bE + bH
	ah = dO
	ar = dP
	bF = bF - 1
	goto bb
bd:
	bG = *(*int32)(unsafe.Add(a, uint32(bE)))
	if bG != 0 {
		goto bf
	}
	dL = ar
	dM = ah
	dN = ar - 1
bg:
	*(*int32)(unsafe.Add(a, uint32(bD))) = dL
	dO = dM
	dP = dN
	goto be
bf:
	dK = 1
	iw = bG<<(uint(dK)%32) + int32(uint32(bG)>>6) ^ -1
	*(*uint8)(unsafe.Add(a, uint32(c+976+ah))) = uint8(iw)
	dL = ah
	dM = ah + dK
	dN = ar
	goto bg
v:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	iI = *(*int32)(unsafe.Add(a, uint32(c)+188))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn13663(m, iI, iJ, c+192, ag)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto f
am:
	dQ = *(*int32)(unsafe.Add(a, uint32(i)))
	dR = 0
	if dR < dQ {
		goto bh
	}
	dS = dR
bi:
	as = c8
	bI = dS
	bJ = c + 1232
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI == 0 {
		goto v
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 0 <= dT {
		goto bk
	}
bl:
	dU = 4
	as = as + dU
	bI = bI - 1
	bJ = bJ + dU
	goto bj
bh:
	dS = dQ
	goto bi
bk:
	bK = c + 192 + dT*3
	iC = *(*int32)(unsafe.Add(a, uint32(as-2048)))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(iC)
	iD = *(*int32)(unsafe.Add(a, uint32(as-1024)))
	*(*uint8)(unsafe.Add(a, uint32(bK)+1)) = uint8(iD)
	iE = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*uint8)(unsafe.Add(a, uint32(bK)+2)) = uint8(iE)
	goto bl
an:
	dW = ag
	goto ao
bm:
	m.StepsLeft = b - 1
	Fn13645(m, d, 8497700)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	dY = 0
	if base.B2i32(d == dY)|base.B2i32(e == dY) != 0 {
		goto p
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if iL&4 != 0 {
		goto p
	}
	iM = m.G0
	aO = iM - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 18
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 727905341920923785
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+445)))
	d0 = 8
	m.StepsLeft = b - 1
	Fn13657(m, d, dZ+(aO+d0), d0-dZ)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+445)))
	if uint32(iO) <= 2 {
		goto bn
	}
bo:
	d1 = 16
	m.G0 = aO + d1
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if iQ&d1 == 0 {
		goto B
	}
	iR = *(*int32)(unsafe.Add(a, uint32(d)+744))
	if iR == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn13647(m, d, 8592760)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = 0
B:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	iU = m.G0
	r = iU - 16
	m.G0 = r
	switch T {
	case 0:
		goto bp
	default:
	case 2:
		goto bq
	case 3:
		goto br
	case 4:
		goto bs
	case 6:
		goto bt
	}
	m.StepsLeft = b - 1
	Fn13645(m, d, 8742350)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if e0&8 != 0 {
		goto bu
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	if lo == 3 {
		goto bm
	}
	cc = e0
bv:
	if cc&16 != 0 {
		goto bw
	}
	ci = cc
bx:
	if ci&32 != 0 {
		goto by
	}
	ck = ci
bz:
	if ck&65536 != 0 {
		goto bA
	}
	cl = ck
bB:
	if cl&64 != 0 {
		goto bC
	}
	co = cl
bD:
	if co&256 != 0 {
		goto bE
	}
	cp = co
bF:
	if cp&1024 != 0 {
		goto bG
	}
	cB = cp
bH:
	if cB&16384 != 0 {
		goto bI
	}
	cE = cB
bJ:
	if cE&128 != 0 {
		goto bK
	}
	cF = cE
bL:
	if cF&512 != 0 {
		goto bM
	}
	gD = cF
bN:
	if gD&8192 == 0 {
		goto q
	}
	nG = *(*int32)(unsafe.Add(a, uint32(e)+216))
	if nG <= 0 {
		goto q
	}
	gE = 0
	cG = gE
	gF = gE
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nH = *(*int32)(unsafe.Add(a, uint32(e)+212))
	N = nH + cG
	nI = m.G0
	n = nI - 112
	m.G0 = n
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	nK = *(*int32)(unsafe.Add(a, uint32(N)+12))
	nL = *(*int32)(unsafe.Add(a, uint32(N)))
	cH = n + 16
	m.StepsLeft = b - 1
	cI = Fn13667(m, d, nL, cH)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	if cI != 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	Fn13645(m, d, 8704921)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	iP = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = iP | 4096
	goto bo
g:
	*(*uint8)(unsafe.Add(a, uint32(d)+443)) = uint8(ax)
	if iT != 0 {
		goto bQ
	}
bR:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+744)))
	if i2&4 == 0 {
		goto C
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if i3&16 != 0 {
		goto C
	}
	if aw == 0 {
		aP = aw
		goto D
	}
	if base.B2i32(T&-5 != 2)|base.B2i32(aw != 64) != 0 {
		goto E
	}
	aP = aw
D:
	if 2 <= uint32(d2) {
		goto bS
	}
	bN = d2
bT:
	*(*uint8)(unsafe.Add(a, uint32(d)+439)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(d)+440)) = uint8(w)
	i6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+776)) = uint8(i6)
	*(*uint8)(unsafe.Add(a, uint32(d)+748)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(d)+436)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = H
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+443)))
	d8 = d7 * w
	*(*uint8)(unsafe.Add(a, uint32(d)+442)) = uint8(d8)
	*(*uint8)(unsafe.Add(a, uint32(d)+444)) = uint8(d7)
	*(*uint8)(unsafe.Add(a, uint32(d)+441)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = H
	bO = d8 & 255
	if 8 <= uint32(bO) {
		goto bU
	}
	d9 = int32(uint32(H*bO+7) >> 3)
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+376)) = d9
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(r)+14)) = uint8(aP)
	i7 = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+13)) = uint8(i7)
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(r)+11)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(r)+6)) = uint8(H)
	ea = 8
	i8 = int32(uint32(H) >> (uint(ea) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+5)) = uint8(i8)
	eb = 16
	i9 = int32(uint32(H) >> (uint(eb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(i9)
	ec = 24
	ja = int32(uint32(H) >> (uint(ec) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(ja)
	*(*uint8)(unsafe.Add(a, uint32(r)+10)) = uint8(av)
	jb = int32(uint32(av) >> (uint(ea) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+9)) = uint8(jb)
	jc = int32(uint32(av) >> (uint(eb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(jc)
	jd = int32(uint32(av) >> (uint(ec) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+7)) = uint8(jd)
	m.StepsLeft = b - 1
	Fn13682(m, d, 1229472850, r+3, 13)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+438)))
	if jf == 0 {
		goto bW
	}
bX:
	eg = 1
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = eg
	m.G0 = r + 16
	m.StepsLeft = b - 1
	Fn13678(m, d, e, eg)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eh&2 != 0 {
		goto bY
	}
	bU = eh
bZ:
	if bU&262144 != 0 {
		goto b0
	}
	bW = bU
b1:
	if bW&524288 != 0 {
		goto b2
	}
	bY = bW
b3:
	if bY&131072 != 0 {
		goto b4
	}
	b0 = bY
b5:
	if b0&4096 != 0 {
		goto b6
	}
	b9 = b0
b7:
	if b9&2048 != 0 {
		goto b8
	}
	ca = b9
b9:
	if ca&1 != 0 {
		goto ca
	}
	eZ = ca
cb:
	if eZ&4 != 0 {
		goto cc
	}
cd:
	kY = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = kY | 1024
	goto p
bt:
	switch w - 8 {
	case 0, 8:
		ax = 4
		goto g
	default:
	}
	m.StepsLeft = b - 1
	Fn13645(m, d, 8683141)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	switch w - 8 {
	case 0, 8:
		ax = 2
		goto g
	default:
	}
	m.StepsLeft = b - 1
	Fn13645(m, d, 8683065)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
br:
	d5 = 1
	if w&15 != 0 {
		goto ce
	}
	d6 = 0
cf:
	if d6 != 0 {
		ax = d5
		goto g
	}
	m.StepsLeft = b - 1
	Fn13645(m, d, 8683028)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	switch w - 8 {
	case 0, 8:
		ax = 3
		goto g
	default:
	}
	m.StepsLeft = b - 1
	Fn13645(m, d, 8683109)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	d3 = 1
	if w&31 != 0 {
		goto cg
	}
	d4 = 0
ch:
	if d4 != 0 {
		ax = d3
		goto g
	}
	m.StepsLeft = b - 1
	Fn13645(m, d, 8682957)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	d4 = base.B2i32(base.I32_popcnt(w) == d3)
	goto ch
ce:
	d6 = base.B2i32(base.I32_popcnt(w) == d5)
	goto cf
bQ:
	m.StepsLeft = b - 1
	Fn13647(m, d, 8742450)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	goto bR
F:
	aP = 0
	goto D
E:
	m.StepsLeft = b - 1
	Fn13647(m, d, 8742385)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	goto F
C:
	if aw == 0 {
		goto F
	}
	goto E
bS:
	m.StepsLeft = b - 1
	Fn13647(m, d, 8742485)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	bN = 1
	goto bT
bU:
	d9 = int32(uint32(bO)>>3) * H
	goto bV
bW:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+439)))
	if jg != 3 {
		goto ci
	}
	ef = 8
cj:
	*(*uint8)(unsafe.Add(a, uint32(d)+438)) = uint8(ef)
	goto bX
ci:
	ed = 8
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if uint32(jh) < uint32(ed) {
		goto ck
	}
	ee = -8
cl:
	ef = ee
	goto cj
ck:
	ee = ed
	goto cl
bY:
	ay = e + 108
	jj = m.G0
	I = jj - 16
	m.G0 = I
	if T&2 != 0 {
		goto cm
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+3)))
	if bS != 0 {
		goto cn
	}
co:
	m.StepsLeft = b - 1
	Fn13647(m, d, 8742253)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
r:
	m.G0 = I + 16
	jr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = jr
	goto bZ
G:
	if T&4 != 0 {
		goto cp
	}
	ei = aR
cq:
	m.StepsLeft = b - 1
	Fn13682(m, d, 1933723988, I+12, ei)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto r
cm:
	if T != 3 {
		goto cr
	}
	aQ = 8
cs:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if base.B2i32(bP == 0)|base.B2i32(uint32(aQ) < uint32(bP)) != 0 {
		goto s
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if base.B2i32(bQ == 0)|base.B2i32(uint32(aQ) < uint32(bQ)) != 0 {
		goto s
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	if bR == 0 {
		goto s
	}
	if uint32(bR) <= uint32(aQ) {
		goto ct
	}
s:
	m.StepsLeft = b - 1
	Fn13647(m, d, 8742253)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto r
cr:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+441)))
	aQ = jk
	goto cs
ct:
	*(*uint8)(unsafe.Add(a, uint32(I)+14)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(I)+13)) = uint8(bQ)
	*(*uint8)(unsafe.Add(a, uint32(I)+12)) = uint8(bP)
	aR = 3
	goto G
cu:
	*(*uint8)(unsafe.Add(a, uint32(I)+12)) = uint8(bS)
	aR = 1
	goto G
cn:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+441)))
	if uint32(bS) <= uint32(jm) {
		goto cu
	}
	goto co
cp:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if bT != 0 {
		goto cv
	}
cw:
	m.StepsLeft = b - 1
	Fn13647(m, d, 8742253)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	goto r
cx:
	*(*uint8)(unsafe.Add(a, uint32(I+12+aR))) = uint8(bT)
	ei = aR + 1
	goto cq
cv:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+441)))
	if uint32(bT) <= uint32(jo) {
		goto cx
	}
	goto cw
b0:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+60))
	js = m.G0
	bV = 16
	x = js - bV
	m.G0 = x
	*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(aT)
	aU = 8
	jt = int32(uint32(aT) >> (uint(aU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+14)) = uint8(jt)
	ju = int32(uint32(aT) >> (uint(bV) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+13)) = uint8(ju)
	ej = 24
	jv = int32(uint32(aT) >> (uint(ej) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(jv)
	*(*uint8)(unsafe.Add(a, uint32(x)+11)) = uint8(aS)
	jw = int32(uint32(aS) >> (uint(aU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+10)) = uint8(jw)
	jx = int32(uint32(aS) >> (uint(bV) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+9)) = uint8(jx)
	jy = int32(uint32(aS) >> (uint(ej) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(jy)
	m.StepsLeft = b - 1
	Fn13682(m, d, 1665944649, x+aU, aU)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	m.G0 = x + 16
	jA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bW = jA
	goto b1
b2:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(e)+64)))
	el = int32(*(*uint16)(unsafe.Add(a, uint32(e)+66)))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(e)+68)))
	en = int32(*(*uint16)(unsafe.Add(a, uint32(e)+70)))
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+72)))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(e)+74)))
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+76)))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(e)+78)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+84))
	jB = m.G0
	l = jB - 32
	m.G0 = l
	*(*uint8)(unsafe.Add(a, uint32(l)+23)) = uint8(aW)
	D = 8
	jC = int32(uint32(aW) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+22)) = uint8(jC)
	es = 16
	jD = int32(uint32(aW) >> (uint(es) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+21)) = uint8(jD)
	bX = 24
	jE = int32(uint32(aW) >> (uint(bX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+20)) = uint8(jE)
	*(*uint8)(unsafe.Add(a, uint32(l)+19)) = uint8(aV)
	jF = int32(uint32(aV) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(jF)
	jG = int32(uint32(aV) >> (uint(es) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(jG)
	jH = int32(uint32(aV) >> (uint(bX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(jH)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(er)
	jI = int32(uint32(er) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+14)) = uint8(jI)
	*(*uint8)(unsafe.Add(a, uint32(l)+13)) = uint8(eq)
	jJ = int32(uint32(eq) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(jJ)
	*(*uint8)(unsafe.Add(a, uint32(l)+11)) = uint8(ep)
	jK = int32(uint32(ep) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+10)) = uint8(jK)
	*(*uint8)(unsafe.Add(a, uint32(l)+9)) = uint8(eo)
	jL = int32(uint32(eo) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(jL)
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(en)
	jM = int32(uint32(en) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(jM)
	*(*uint8)(unsafe.Add(a, uint32(l)+5)) = uint8(em)
	jN = int32(uint32(em) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(jN)
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(el)
	jO = int32(uint32(el) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(jO)
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(ek)
	jP = int32(uint32(ek) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(jP)
	m.StepsLeft = b - 1
	Fn13682(m, d, 1833190230, l, bX)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	m.G0 = l + 32
	jR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bY = jR
	goto b3
b4:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	jW = m.G0
	y = jW - 16
	m.G0 = y
	if d != 0 {
		goto cy
	}
cz:
	m.G0 = y + 16
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b0 = j7
	goto b5
cy:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 5783547036091547648
	et = 8
	eu = y + et
	m.StepsLeft = b - 1
	Fn13657(m, d, eu, et)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1665745744
	bZ = 0
	m.StepsLeft = b - 1
	jY = Fn2093(m, bZ, bZ, bZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = jY
	ev = *(*int32)(unsafe.Add(a, uint32(d)+220))
	ew = 768
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if jZ&32 != 0 {
		goto cA
	}
	ex = base.B2i32(ev&2048 == 0)
cB:
	if ex == 0 {
		goto cC
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	j1 = Fn2093(m, j0, y+12, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = j1
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	*(*uint8)(unsafe.Add(a, uint32(y)+7)) = uint8(jV)
	*(*uint8)(unsafe.Add(a, uint32(y)+6)) = uint8(jU)
	*(*uint8)(unsafe.Add(a, uint32(y)+5)) = uint8(jT)
	*(*uint8)(unsafe.Add(a, uint32(y)+4)) = uint8(jS)
	ey = 4
	ez = y + ey
	m.StepsLeft = b - 1
	Fn13657(m, d, ez, ey)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(d)+220))
	eB = 768
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if j3&32 != 0 {
		goto cD
	}
	eC = base.B2i32(eA&2048 == 0)
cE:
	if eC == 0 {
		goto cF
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	j5 = Fn2093(m, j4, ez, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = j5
cF:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	eD = *(*int32)(unsafe.Add(a, uint32(d)+416))
	eE = 16711935
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = base.I32_rotr(eD&eE, int32(8)) | base.I32_rotr(eD, int32(24))&eE
	m.StepsLeft = b - 1
	Fn13657(m, d, eu, 4)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	goto cz
cA:
	ex = base.B2i32(ev&ew != ew)
	goto cB
cD:
	eC = base.B2i32(eA&eB != eB)
	goto cE
b6:
	j8 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+52))
	j9 = m.G0
	o = j9 - 1136
	m.G0 = o
	if aX != 0 {
		goto cG
	}
	m.StepsLeft = b - 1
	Fn13645(m, d, 8603965)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	kG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b9 = kG
	goto b7
cI:
	m.StepsLeft = b - 1
	Fn13645(m, d, 8768151)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	kD = *(*int32)(unsafe.Add(a, uint32(d)+256))
	m.StepsLeft = b - 1
	Fn13645(m, d, kD)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	m.StepsLeft = b - 1
	Fn13645(m, d, 8704943)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	m.StepsLeft = b - 1
	Fn13645(m, d, 8909808)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	m.StepsLeft = b - 1
	Fn13645(m, d, 8801270)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.StepsLeft = b - 1
	Fn13645(m, d, 8428081)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	if uint32(aY) <= 131 {
		goto cN
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aX)))
	eG = 16711935
	if base.I32_rotr(eF&eG, int32(8))|base.I32_rotr(eF, int32(24))&eG != aY {
		goto cM
	}
	if aY&3 != 0 {
		goto cO
	}
cP:
	b1 = o + 1040
	m.StepsLeft = b - 1
	b2 = Fn13667(m, d, j8, b1)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	if b2 == 0 {
		goto cK
	}
	eH = 0
	*(*uint8)(unsafe.Add(a, uint32(o+b2+1041))) = uint8(eH)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = eH
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aX
	ai = b2 + 2
	m.StepsLeft = b - 1
	kc = Fn13686(m, d, 1766015824, o+4, ai)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc != 0 {
		goto cJ
	}
	if d == 0 {
		goto j
	}
	ke = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(o)+1132)) = 1346585449
	aZ = ai + ke
	*(*uint8)(unsafe.Add(a, uint32(o)+1131)) = uint8(aZ)
	eI = 8
	kf = int32(uint32(aZ) >> (uint(eI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o)+1130)) = uint8(kf)
	kg = int32(uint32(aZ) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(o)+1129)) = uint8(kg)
	kh = int32(uint32(aZ) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(o)+1128)) = uint8(kh)
	m.StepsLeft = b - 1
	Fn13657(m, d, o+1128, eI)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1766015824
	b3 = 0
	m.StepsLeft = b - 1
	kj = Fn2093(m, b3, b3, b3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = kj
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+220))
	eK = 768
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if kk&32 != 0 {
		goto cQ
	}
	eL = base.B2i32(eJ&2048 == 0)
cR:
	if eL == 0 {
		goto cS
	}
	kl = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	km = Fn2093(m, kl, o+1132, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = km
cS:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	if ai == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn13657(m, d, b1, ai)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if ai == 0 {
		goto j
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+220))
	eN = 768
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if ko&32 != 0 {
		goto cT
	}
	eO = base.B2i32(eM&2048 == 0)
cU:
	if eO == 0 {
		goto j
	}
	kp = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	kq = Fn2093(m, kp, b1, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = kq
j:
	kr = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a0 = kr
	b4 = 1024
	b5 = o + 16
	eP = d + 288
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if uint32(b4) < uint32(a0) {
		goto cW
	}
	aj = a0
cX:
	eQ = 0
	if base.B2i32(d == 0)|base.B2i32(aj == eQ) == eQ {
		goto cY
	}
cZ:
	b7 = a0 - aj
	b8 = 0
	if base.B2i32(b7 == b8)|base.B2i32(b6 == b8) == b8 {
		goto c0
	}
	if b7 != 0 {
		goto cI
	}
	if d != 0 {
		goto c1
	}
c2:
	m.G0 = o + 1136
	goto cH
cO:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+8)))
	if 4 <= uint32(ka) {
		goto cL
	}
	goto cP
cQ:
	eL = base.B2i32(eJ&eK != eK)
	goto cR
cT:
	eO = base.B2i32(eM&eN != eN)
	goto cU
cW:
	aj = b4
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn13657(m, d, b5, aj)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if aj == 0 {
		goto H
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)+220))
	eS = 768
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if kt&32 != 0 {
		goto c3
	}
	eT = base.B2i32(eR&2048 == 0)
c4:
	if eT == 0 {
		goto H
	}
	ku = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	kv = Fn2093(m, ku, b5, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = kv
H:
	goto cZ
c3:
	eT = base.B2i32(eR&eS != eS)
	goto c4
c0:
	kw = *(*int32)(unsafe.Add(a, uint32(d)+292))
	a0 = b7
	b4 = kw
	b5 = b6 + 4
	eP = b6
	goto cV
c1:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	eU = *(*int32)(unsafe.Add(a, uint32(d)+416))
	eV = 16711935
	*(*int32)(unsafe.Add(a, uint32(o)+1128)) = base.I32_rotr(eU&eV, int32(8)) | base.I32_rotr(eU, int32(24))&eV
	m.StepsLeft = b - 1
	Fn13657(m, d, o+1128, 4)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	goto c2
b8:
	eW = *(*int32)(unsafe.Add(a, uint32(e)+272))
	kH = m.G0
	a1 = kH - 16
	m.G0 = a1
	if 4 <= eW {
		goto c5
	}
c6:
	*(*uint8)(unsafe.Add(a, uint32(a1)+15)) = uint8(eW)
	m.StepsLeft = b - 1
	Fn13682(m, d, 1934772034, a1+15, 1)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	m.G0 = a1 + 16
	kK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ca = kK
	goto b9
c5:
	m.StepsLeft = b - 1
	Fn13647(m, d, 8741730)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	goto c6
ca:
	eX = *(*int32)(unsafe.Add(a, uint32(e)+268))
	kL = m.G0
	a2 = kL - 16
	m.G0 = a2
	eY = 16711935
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = base.I32_rotr(eX, int32(24))&eY | base.I32_rotr(eX&eY, int32(8))
	m.StepsLeft = b - 1
	Fn13682(m, d, 1732332865, a2+12, 4)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	m.G0 = a2 + 16
	kN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eZ = kN
	goto cb
cc:
	kO = m.G0
	z = kO - 32
	m.G0 = z
	J = e + 236
	kP = *(*int32)(unsafe.Add(a, uint32(J)+24))
	m.StepsLeft = b - 1
	Fn10144(m, z, kP)
	a = m.M
	b = m.StepsLeft
	kQ = *(*int32)(unsafe.Add(a, uint32(J)+28))
	m.StepsLeft = b - 1
	Fn10144(m, z|4, kQ)
	a = m.M
	b = m.StepsLeft
	kR = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn10144(m, z|8, kR)
	a = m.M
	b = m.StepsLeft
	kS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = b - 1
	Fn10144(m, z|12, kS)
	a = m.M
	b = m.StepsLeft
	kT = *(*int32)(unsafe.Add(a, uint32(J)+8))
	m.StepsLeft = b - 1
	Fn10144(m, z+16, kT)
	a = m.M
	b = m.StepsLeft
	kU = *(*int32)(unsafe.Add(a, uint32(J)+12))
	m.StepsLeft = b - 1
	Fn10144(m, z+20, kU)
	a = m.M
	b = m.StepsLeft
	kV = *(*int32)(unsafe.Add(a, uint32(J)+16))
	m.StepsLeft = b - 1
	Fn10144(m, z+24, kV)
	a = m.M
	b = m.StepsLeft
	kW = *(*int32)(unsafe.Add(a, uint32(J)+20))
	m.StepsLeft = b - 1
	Fn10144(m, z+28, kW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn13682(m, d, 1665684045, z, 32)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	m.G0 = z + 32
	goto cd
bu:
	kZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	k0 = m.G0
	s = k0 - 16
	m.G0 = s
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+439)))
	if e1 == 3 {
		goto c7
	}
	if uint32(K) <= 256 {
		goto c8
	}
c9:
	m.StepsLeft = b - 1
	Fn13647(m, d, 8643541)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
I:
	m.G0 = s + 16
	ln = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cc = ln
	goto bv
J:
	*(*uint16)(unsafe.Add(a, uint32(d)+424)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1163152464
	a3 = K * 3
	*(*uint8)(unsafe.Add(a, uint32(s)+7)) = uint8(a3)
	e2 = 8
	k7 = int32(uint32(a3) >> (uint(e2) % 32))
	*(*uint8)(unsafe.Add(a, uint32(s)+6)) = uint8(k7)
	k8 = int32(uint32(a3) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(s)+5)) = uint8(k8)
	k9 = int32(uint32(a3) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(k9)
	m.StepsLeft = b - 1
	Fn13657(m, d, s+4, e2)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1347179589
	cb = 0
	m.StepsLeft = b - 1
	lb = Fn2093(m, cb, cb, cb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = lb
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	e4 = 768
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if lc&32 != 0 {
		goto da
	}
	e5 = base.B2i32(e3&2048 == 0)
db:
	if e5 == 0 {
		goto dc
	}
	ld = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	le = Fn2093(m, ld, s+8, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = le
dc:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	if K != 0 {
		goto dd
	}
de:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	fd = *(*int32)(unsafe.Add(a, uint32(d)+416))
	fe = 16711935
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = base.I32_rotr(fd&fe, int32(8)) | base.I32_rotr(fd, int32(24))&fe
	m.StepsLeft = b - 1
	Fn13657(m, d, s+12, 4)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	lm = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = lm | 2
	goto I
c7:
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+744))
	if k1&1|K != 0 {
		goto df
	}
dg:
	m.StepsLeft = b - 1
	Fn13645(m, d, 8643541)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
df:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if uint32(K) <= uint32(int32(1)<<(uint(k2)%32)) {
		goto J
	}
	goto dg
dh:
	if e1&2 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn13647(m, d, 8812070)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	goto I
c8:
	k4 = *(*int32)(unsafe.Add(a, uint32(d)+744))
	if k4&1|K != 0 {
		goto dh
	}
	goto c9
da:
	e5 = base.B2i32(e3&e4 != e4)
	goto db
dd:
	e6 = K
	a4 = kZ
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(lf)
	e7 = 1
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(a4+e7))))
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(lg)
	e8 = s + e7
	m.StepsLeft = b - 1
	Fn13657(m, d, e8, 3)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	fa = 768
	li = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if li&32 != 0 {
		goto dj
	}
	fb = base.B2i32(e9&2048 == 0)
dk:
	if fb == 0 {
		goto dl
	}
	lj = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	lk = Fn2093(m, lj, e8, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = lk
dl:
	fc = e6 - 1
	if fc != 0 {
		e6 = fc
		a4 = a4 + 3
		goto di
	}
	goto de
dj:
	fb = base.B2i32(e9&fa != fa)
	goto dk
bw:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+226)))
	if lp&8 == 0 {
		goto k
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	if lq != 3 {
		goto k
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if a5 == 0 {
		goto k
	}
	ff = 256
	if uint32(ff) <= uint32(a5) {
		goto dm
	}
	cd = a5
dn:
	fg = cd & 3
	fh = 0
	if 4 <= uint32(a5) {
		goto do
	}
	fm = fh
dp:
	cf = fm
	fn = fg
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lD = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fo = lD + cf
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	lF = lE ^ -1
	*(*uint8)(unsafe.Add(a, uint32(fo))) = uint8(lF)
	fp = 1
	fq = fn - fp
	if fq != 0 {
		cf = cf + fp
		fn = fq
		goto dq
	}
k:
	lG = *(*int32)(unsafe.Add(a, uint32(e)+116))
	a7 = e + 120
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	lI = m.G0
	L = lI - 16
	m.G0 = L
	switch lH {
	case 0:
		goto dr
	default:
	case 2:
		goto ds
	case 3:
		goto dt
	}
	m.StepsLeft = b - 1
	Fn13653(m, d, 8599272)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
d:
	m.G0 = L + 16
	lX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ci = lX
	goto bx
dm:
	cd = ff
	goto dn
do:
	ak = fh
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lr = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fi = lr + ak
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	a6 = -1
	lt = ls ^ a6
	*(*uint8)(unsafe.Add(a, uint32(fi))) = uint8(lt)
	lu = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fj = lu + ak + 1
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	lw = lv ^ a6
	*(*uint8)(unsafe.Add(a, uint32(fj))) = uint8(lw)
	lx = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fk = lx + ak + 2
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	lz = ly ^ a6
	*(*uint8)(unsafe.Add(a, uint32(fk))) = uint8(lz)
	lA = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fl = lA + ak + 3
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	lC = lB ^ a6
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(lC)
	ce = ak + 4
	if cd&508 != ce {
		ak = ce
		goto du
	}
	if fg == 0 {
		goto k
	}
	fm = ce
	goto dp
ds:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+2)))
	U = 8
	ft = int32(uint32(fs) >> (uint(U) % 32))
	lQ = fs<<(uint(U)%32) | ft
	*(*uint16)(unsafe.Add(a, uint32(L)+10)) = uint16(lQ)
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+4)))
	fv = int32(uint32(fu) >> (uint(U) % 32))
	lR = fu<<(uint(U)%32) | fv
	*(*uint16)(unsafe.Add(a, uint32(L)+12)) = uint16(lR)
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+6)))
	fx = int32(uint32(fw) >> (uint(U) % 32))
	lS = fw<<(uint(U)%32) | fx
	*(*uint16)(unsafe.Add(a, uint32(L)+14)) = uint16(lS)
	fy = 0
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if base.B2i32(ft|fv|fx == fy)|base.B2i32(lT != U) == fy {
		goto dv
	}
	m.StepsLeft = b - 1
	Fn13682(m, d, 1951551059, L+10, 6)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	goto d
dr:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+8)))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if int32(1)<<(uint(lM)%32) <= ch {
		goto dw
	}
	fr = 8
	lO = ch<<(uint(fr)%32) | int32(uint32(ch)>>(uint(fr)%32))
	*(*uint16)(unsafe.Add(a, uint32(L)+10)) = uint16(lO)
	m.StepsLeft = b - 1
	Fn13682(m, d, 1951551059, L+10, 2)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	goto d
dt:
	if cg != 0 {
		goto dx
	}
dy:
	m.StepsLeft = b - 1
	Fn13653(m, d, 8741825)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	goto d
dz:
	m.StepsLeft = b - 1
	Fn13682(m, d, 1951551059, lG, cg)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	goto d
dx:
	lJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+424)))
	if uint32(cg) <= uint32(lJ) {
		goto dz
	}
	goto dy
dw:
	m.StepsLeft = b - 1
	Fn13653(m, d, 8609776)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	goto d
dv:
	m.StepsLeft = b - 1
	Fn13653(m, d, 8853389)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	goto d
by:
	al = e + 130
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	lY = m.G0
	E = lY - 16
	m.G0 = E
	if fz == 3 {
		goto dA
	}
	if fz&2 != 0 {
		goto dB
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(al)+8)))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if int32(1)<<(uint(mb)%32) <= cj {
		goto dC
	}
	fJ = 8
	md = cj<<(uint(fJ)%32) | int32(uint32(cj)>>(uint(fJ)%32))
	*(*uint16)(unsafe.Add(a, uint32(E)+10)) = uint16(md)
	m.StepsLeft = b - 1
	Fn13682(m, d, 1649100612, E+10, 2)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
h:
	m.G0 = E + 16
	mg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ck = mg
	goto bz
K:
	*(*uint8)(unsafe.Add(a, uint32(E)+10)) = uint8(fK)
	m.StepsLeft = b - 1
	Fn13682(m, d, 1649100612, E+10, 1)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	goto h
dA:
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+424)))
	if fA != 0 {
		goto dD
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+744)))
	if lZ&1 != 0 {
		l3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
		fK = l3
		goto K
	}
dD:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if uint32(fB) < uint32(fA) {
		fK = fB
		goto K
	}
	m.StepsLeft = b - 1
	Fn13647(m, d, 8409764)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	goto h
dB:
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(al)+2)))
	V = 8
	fD = int32(uint32(fC) >> (uint(V) % 32))
	l5 = fC<<(uint(V)%32) | fD
	*(*uint16)(unsafe.Add(a, uint32(E)+10)) = uint16(l5)
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(al)+4)))
	fF = int32(uint32(fE) >> (uint(V) % 32))
	l6 = fE<<(uint(V)%32) | fF
	*(*uint16)(unsafe.Add(a, uint32(E)+12)) = uint16(l6)
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(al)+6)))
	fH = int32(uint32(fG) >> (uint(V) % 32))
	l7 = fG<<(uint(V)%32) | fH
	*(*uint16)(unsafe.Add(a, uint32(E)+14)) = uint16(l7)
	fI = 0
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if base.B2i32(fD|fF|fH == fI)|base.B2i32(l8 != V) == fI {
		goto dE
	}
	m.StepsLeft = b - 1
	Fn13682(m, d, 1649100612, E+10, 6)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	goto h
dE:
	m.StepsLeft = b - 1
	Fn13647(m, d, 8853453)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	goto h
dC:
	m.StepsLeft = b - 1
	Fn13647(m, d, 8609840)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	goto h
bA:
	mh = *(*int32)(unsafe.Add(a, uint32(e)+168))
	mi = *(*int32)(unsafe.Add(a, uint32(e)+164))
	m.StepsLeft = b - 1
	Fn13687(m, d, mh, mi)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = mk | 16384
	ml = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cl = ml
	goto bB
bC:
	mm = *(*int32)(unsafe.Add(a, uint32(e)+172))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	mn = m.G0
	u = mn - 16
	m.G0 = u
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+424)))
	if mo < W {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1414744424
	mq = W << 1
	*(*uint8)(unsafe.Add(a, uint32(u)+7)) = uint8(mq)
	mr = int32(uint32(W) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(u)+6)) = uint8(mr)
	ms = int32(uint32(W) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(u)+5)) = uint8(ms)
	mt = int32(uint32(W) >> 23)
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(mt)
	m.StepsLeft = b - 1
	Fn13657(m, d, u+4, 8)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1749635924
	cm = 0
	m.StepsLeft = b - 1
	mv = Fn2093(m, cm, cm, cm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = mv
	fL = *(*int32)(unsafe.Add(a, uint32(d)+220))
	fM = 768
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if mw&32 != 0 {
		goto dG
	}
	fN = base.B2i32(fL&2048 == 0)
dH:
	if fN == 0 {
		goto dI
	}
	mx = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	my = Fn2093(m, mx, u+8, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = my
dI:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	if 0 < W {
		goto dJ
	}
dK:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	fW = *(*int32)(unsafe.Add(a, uint32(d)+416))
	fX = 16711935
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = base.I32_rotr(fW&fX, int32(8)) | base.I32_rotr(fW, int32(24))&fX
	m.StepsLeft = b - 1
	Fn13657(m, d, u+12, 4)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
dL:
	m.G0 = u + 16
	mF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	co = mF
	goto bD
dF:
	m.StepsLeft = b - 1
	Fn13647(m, d, 8741989)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	goto dL
dG:
	fN = base.B2i32(fL&fM != fM)
	goto dH
dJ:
	fO = W
	cn = mm
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	fQ = 8
	mz = fP<<(uint(fQ)%32) | int32(uint32(fP)>>(uint(fQ)%32))
	*(*uint16)(unsafe.Add(a, uint32(u)+1)) = uint16(mz)
	fR = u + 1
	m.StepsLeft = b - 1
	Fn13657(m, d, fR, 2)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(d)+220))
	fT = 768
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if mB&32 != 0 {
		goto dN
	}
	fU = base.B2i32(fS&2048 == 0)
dO:
	if fU == 0 {
		goto dP
	}
	mC = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	mD = Fn2093(m, mC, fR, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = mD
dP:
	fV = fO - 1
	if fV != 0 {
		fO = fV
		cn = cn + 2
		goto dM
	}
	goto dK
dN:
	fU = base.B2i32(fS&fT != fT)
	goto dO
bE:
	mG = *(*int32)(unsafe.Add(a, uint32(e)+140))
	mH = *(*int32)(unsafe.Add(a, uint32(e)+144))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	mI = m.G0
	az = mI - 16
	m.G0 = az
	if 2 <= uint32(fY) {
		goto dQ
	}
dR:
	fZ = az + 7
	m.StepsLeft = b - 1
	Fn10144(m, fZ, mG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10144(m, az+11, mH)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(az)+15)) = uint8(fY)
	m.StepsLeft = b - 1
	Fn13682(m, d, 1866876531, fZ, 9)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	m.G0 = az + 16
	mL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cp = mL
	goto bF
dQ:
	m.StepsLeft = b - 1
	Fn13647(m, d, 8603747)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	goto dR
bG:
	mM = *(*int32)(unsafe.Add(a, uint32(e)+176))
	mN = *(*int32)(unsafe.Add(a, uint32(e)+180))
	mO = *(*int32)(unsafe.Add(a, uint32(e)+184))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+196)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+197)))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+188))
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+192))
	mP = m.G0
	q = mP - 96
	m.G0 = q
	if uint32(f0) < 4 {
		goto dS
	}
	m.StepsLeft = b - 1
	Fn13645(m, d, 8603991)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	nn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cB = nn
	goto bH
dU:
	m.StepsLeft = b - 1
	Fn13645(m, d, 8704965)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	m.StepsLeft = b - 1
	cr = Fn13667(m, d, mM, q)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	if cr == 0 {
		goto dU
	}
	m.StepsLeft = b - 1
	mR = Fn17670(m, cq)
	a = m.M
	b = m.StepsLeft
	aA = mR + base.B2i32(X != 0)
	f2 = cr + aA + 11
	m.StepsLeft = b - 1
	cs = Fn13641(m, d, X<<2)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	if 0 < X {
		goto dV
	}
	aB = f2
dW:
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(q)+86)) = 1279345520
	*(*uint8)(unsafe.Add(a, uint32(q)+85)) = uint8(aB)
	f9 = 8
	mV = int32(uint32(aB) >> (uint(f9) % 32))
	*(*uint8)(unsafe.Add(a, uint32(q)+84)) = uint8(mV)
	mW = int32(uint32(aB) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(q)+83)) = uint8(mW)
	mX = int32(uint32(aB) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(q)+82)) = uint8(mX)
	m.StepsLeft = b - 1
	Fn13657(m, d, q+82, f9)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1883455820
	cw = 0
	m.StepsLeft = b - 1
	mZ = Fn2093(m, cw, cw, cw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = mZ
	ga = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gb = 768
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if m0&32 != 0 {
		goto dX
	}
	gc = base.B2i32(ga&2048 == 0)
dY:
	if gc == 0 {
		goto dZ
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	m2 = Fn2093(m, m1, q+86, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = m2
dZ:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	a8 = cr + 1
	if a8 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn13657(m, d, q, a8)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	if a8 == 0 {
		goto l
	}
	gd = *(*int32)(unsafe.Add(a, uint32(d)+220))
	ge = 768
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if m4&32 != 0 {
		goto d0
	}
	gf = base.B2i32(gd&2048 == 0)
d1:
	if gf == 0 {
		goto l
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	m6 = Fn2093(m, m5, q, a8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = m6
l:
	cx = q + 82
	m.StepsLeft = b - 1
	Fn10144(m, cx, mN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10144(m, q+86, mO)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(q)+91)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(q)+90)) = uint8(f0)
	if d == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn13657(m, d, cx, 10)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gh = 768
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if m8&32 != 0 {
		goto d2
	}
	gi = base.B2i32(gg&2048 == 0)
d3:
	if gi == 0 {
		goto d4
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	na = Fn2093(m, m9, cx, 10)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = na
d4:
	if aA == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn13657(m, d, cq, aA)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	if aA == 0 {
		goto m
	}
	gj = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gk = 768
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if nc&32 != 0 {
		goto d5
	}
	gl = base.B2i32(gj&2048 == 0)
d6:
	if gl == 0 {
		goto m
	}
	nd = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	ne = Fn2093(m, nd, cq, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = ne
m:
	if 0 < X {
		goto d7
	}
d8:
	m.StepsLeft = b - 1
	Fn13639(m, d, cs)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	if d != 0 {
		goto d9
	}
ea:
	m.G0 = q + 96
	goto dT
dV:
	ct = f1
	cu = cs
	cv = X
	f3 = f2
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = *(*int32)(unsafe.Add(a, uint32(ct)))
	m.StepsLeft = b - 1
	mU = Fn17670(m, mT)
	a = m.M
	b = m.StepsLeft
	f4 = 1
	f5 = mU + base.B2i32(cv != f4)
	*(*int32)(unsafe.Add(a, uint32(cu))) = f5
	f6 = 4
	f7 = f3 + f5
	f8 = cv - f4
	if f8 != 0 {
		ct = ct + f6
		cu = cu + f6
		cv = f8
		f3 = f7
		goto eb
	}
	aB = f7
	goto dW
dX:
	gc = base.B2i32(ga&gb != gb)
	goto dY
d0:
	gf = base.B2i32(gd&ge != ge)
	goto d1
d2:
	gi = base.B2i32(gg&gh != gh)
	goto d3
d5:
	gl = base.B2i32(gj&gk != gk)
	goto d6
d7:
	cy = cs
	gm = X
	cz = f1
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if a9 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn13657(m, d, cA, a9)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if a9 == 0 {
		goto i
	}
	gn = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gp = 768
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if ng&32 != 0 {
		goto ed
	}
	gq = base.B2i32(gn&2048 == 0)
ee:
	if gq == 0 {
		goto i
	}
	nh = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	ni = Fn2093(m, nh, cA, a9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = ni
i:
	gr = 4
	gs = gm - 1
	if gs != 0 {
		cy = cy + gr
		gm = gs
		cz = cz + gr
		goto ec
	}
	goto d8
ed:
	gq = base.B2i32(gn&gp != gp)
	goto ee
d9:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	gt = *(*int32)(unsafe.Add(a, uint32(d)+416))
	gu = 16711935
	*(*int32)(unsafe.Add(a, uint32(q)+92)) = base.I32_rotr(gt&gu, int32(8)) | base.I32_rotr(gt, int32(24))&gu
	m.StepsLeft = b - 1
	Fn13657(m, d, q+92, 4)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	goto ea
bI:
	no = int32(*(*uint8)(unsafe.Add(a, uint32(e)+220)))
	gv = *(*int32)(unsafe.Add(a, uint32(e)+224))
	gw = *(*int32)(unsafe.Add(a, uint32(e)+228))
	np = m.G0
	am = np + -64
	m.G0 = am
	m.StepsLeft = b - 1
	cC = Fn17670(m, gv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cD = Fn17670(m, gw)
	a = m.M
	b = m.StepsLeft
	gx = cC + cD + 2
	if 65 <= uint32(gx) {
		goto ef
	}
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(no)
	gy = cC + 1
	if gy != 0 {
		goto eg
	}
eh:
	if cD != 0 {
		goto ei
	}
ej:
	m.StepsLeft = b - 1
	Fn13682(m, d, 1933787468, am, gx)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
ek:
	m.G0 = am - -64
	ns = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cE = ns
	goto bJ
ef:
	m.StepsLeft = b - 1
	Fn13647(m, d, 8903206)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	goto ek
eg:
	base.MemoryCopy(m, am|1, gv, gy)
	goto eh
ei:
	base.MemoryCopy(m, am+cC+2, gw, cD)
	goto ej
bK:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+152))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+156))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	nt = m.G0
	v = nt - 16
	m.G0 = v
	if 2 <= uint32(gz) {
		goto el
	}
em:
	*(*uint8)(unsafe.Add(a, uint32(v)+15)) = uint8(gz)
	*(*uint8)(unsafe.Add(a, uint32(v)+14)) = uint8(bb)
	gA = 8
	nv = int32(uint32(bb) >> (uint(gA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+13)) = uint8(nv)
	gB = 16
	nw = int32(uint32(bb) >> (uint(gB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(nw)
	gC = 24
	nx = int32(uint32(bb) >> (uint(gC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+11)) = uint8(nx)
	*(*uint8)(unsafe.Add(a, uint32(v)+10)) = uint8(ba)
	ny = int32(uint32(ba) >> (uint(gA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+9)) = uint8(ny)
	nz = int32(uint32(ba) >> (uint(gB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(nz)
	nA = int32(uint32(ba) >> (uint(gC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+7)) = uint8(nA)
	m.StepsLeft = b - 1
	Fn13682(m, d, 1883789683, v+7, 9)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	m.G0 = v + 16
	nC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cF = nC
	goto bL
el:
	m.StepsLeft = b - 1
	Fn13647(m, d, 8603709)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	goto em
q:
	om = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if 0 < om {
		goto en
	}
eo:
	m.StepsLeft = b - 1
	Fn13678(m, d, e, 2)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	goto a4
bM:
	m.StepsLeft = b - 1
	Fn13691(m, d, e+100)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	nE = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = nE | 512
	nF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gD = nF
	goto bN
ep:
	g7 = gF + 1
	ol = *(*int32)(unsafe.Add(a, uint32(e)+216))
	if g7 < ol {
		cG = cG + 16
		gF = g7
		goto bO
	}
	goto q
bP:
	if nJ == 8 {
		goto eq
	}
	aC = 10
er:
	cJ = N + 4
	if d != 0 {
		goto es
	}
et:
	gQ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if 0 < gQ {
		goto eu
	}
ev:
	if d != 0 {
		goto ew
	}
ex:
	m.G0 = n + 112
	goto ep
eq:
	aC = 6
	goto er
es:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(n)+10)) = 1414287475
	bc = cI + aC*nK + 2
	*(*uint8)(unsafe.Add(a, uint32(n)+9)) = uint8(bc)
	gG = 8
	nN = int32(uint32(bc) >> (uint(gG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(nN)
	nO = int32(uint32(bc) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(nO)
	nP = int32(uint32(bc) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(nP)
	m.StepsLeft = b - 1
	Fn13657(m, d, n+6, gG)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1934642260
	cK = 0
	m.StepsLeft = b - 1
	nR = Fn2093(m, cK, cK, cK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = nR
	gH = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gI = 768
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if nS&32 != 0 {
		goto ey
	}
	gJ = base.B2i32(gH&2048 == 0)
ez:
	if gJ == 0 {
		goto eA
	}
	nT = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	nU = Fn2093(m, nT, n+10, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = nU
eA:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	bd = cI + 1
	if bd != 0 {
		goto eB
	}
eC:
	m.StepsLeft = b - 1
	Fn13657(m, d, cJ, 1)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gO = 768
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if n0&32 != 0 {
		goto eD
	}
	gP = base.B2i32(gN&2048 == 0)
eE:
	if gP == 0 {
		goto eF
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	n2 = Fn2093(m, n1, cJ, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = n2
eF:
	goto et
ey:
	gJ = base.B2i32(gH&gI != gI)
	goto ez
eB:
	m.StepsLeft = b - 1
	Fn13657(m, d, cH, bd)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	if bd == 0 {
		goto L
	}
	gK = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gL = 768
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if nW&32 != 0 {
		goto eG
	}
	gM = base.B2i32(gK&2048 == 0)
eH:
	if gM == 0 {
		goto L
	}
	nX = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	nY = Fn2093(m, nX, cH, bd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = nY
L:
	goto eC
eG:
	gM = base.B2i32(gK&gL != gL)
	goto eH
eD:
	gP = base.B2i32(gN&gO != gO)
	goto eE
eu:
	gR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	A = gR
	gS = gQ
	gT = gR
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if n3 == 8 {
		goto eJ
	}
	B = 8
	n8 = cL<<(uint(B)%32) | int32(uint32(cL&65280)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(n8)
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	n9 = gV<<(uint(B)%32) | int32(uint32(gV)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(n9)
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(A+4))))
	oa = gW<<(uint(B)%32) | int32(uint32(gW)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+10)) = uint16(oa)
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(A+6))))
	ob = gX<<(uint(B)%32) | int32(uint32(gX)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(ob)
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(A+B))))
	oc = gY<<(uint(B)%32) | int32(uint32(gY)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+14)) = uint16(oc)
eK:
	if d != 0 {
		goto eL
	}
	cN = gS
	cO = gT
eM:
	g3 = 10
	g4 = A + g3
	if uint32(g4) < uint32(cO+cN*g3) {
		A = g4
		gS = cN
		gT = cO
		goto eI
	}
	goto ev
eJ:
	*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(cL)
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(n4)
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(A+4))))
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(n5)
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(A+6))))
	*(*uint8)(unsafe.Add(a, uint32(n)+9)) = uint8(n6)
	cM = 8
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(A+cM))))
	n7 = gU<<(uint(cM)%32) | int32(uint32(gU)>>(uint(cM)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+10)) = uint16(n7)
	goto eK
eL:
	gZ = n + 6
	m.StepsLeft = b - 1
	Fn13657(m, d, gZ, aC)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	if aC == 0 {
		goto M
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	g1 = 768
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if oe&32 != 0 {
		goto eN
	}
	g2 = base.B2i32(g0&2048 == 0)
eO:
	if g2 == 0 {
		goto M
	}
	of = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	og = Fn2093(m, of, gZ, aC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = og
M:
	oh = *(*int32)(unsafe.Add(a, uint32(N)+8))
	oi = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cN = oi
	cO = oh
	goto eM
eN:
	g2 = base.B2i32(g0&g1 != g1)
	goto eO
ew:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	g6 = 16711935
	*(*int32)(unsafe.Add(a, uint32(n)+108)) = base.I32_rotr(g5&g6, int32(8)) | base.I32_rotr(g5, int32(24))&g6
	m.StepsLeft = b - 1
	Fn13657(m, d, n+108, 4)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	goto ex
en:
	on = *(*int32)(unsafe.Add(a, uint32(e)+96))
	g8 = 0
	cP = on
	an = g8
	g9 = g8
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = cP + an
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 0 < cQ {
		goto eQ
	}
	switch cQ + 1 {
	case 0:
		goto eR
	case 1:
		goto eS
	default:
		aD = cP
	}
n:
	hc = g9 + 1
	oA = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if hc < oA {
		cP = aD
		an = an + 28
		g9 = hc
		goto eP
	}
	goto eo
eQ:
	oo = *(*int32)(unsafe.Add(a, uint32(G+4)))
	op = *(*int32)(unsafe.Add(a, uint32(G+20)))
	oq = *(*int32)(unsafe.Add(a, uint32(G+24)))
	or = *(*int32)(unsafe.Add(a, uint32(G+8)))
	m.StepsLeft = b - 1
	Fn13690(m, d, cQ, oo, op, oq, or)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+96))
	cS = cR + an
	ot = *(*int32)(unsafe.Add(a, uint32(cS)))
	if ot != -1 {
		*(*int32)(unsafe.Add(a, uint32(cS))) = -2
		aD = cR
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = -3
	aD = cR
	goto n
eR:
	ox = *(*int32)(unsafe.Add(a, uint32(G+4)))
	oy = *(*int32)(unsafe.Add(a, uint32(G+8)))
	m.StepsLeft = b - 1
	Fn13688(m, d, ox, oy)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(e)+96))
	*(*int32)(unsafe.Add(a, uint32(hb+an))) = -3
	aD = hb
	goto n
eS:
	ou = *(*int32)(unsafe.Add(a, uint32(G+4)))
	ov = *(*int32)(unsafe.Add(a, uint32(G+8)))
	m.StepsLeft = b - 1
	Fn13689(m, d, ou, ov)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(e)+96))
	*(*int32)(unsafe.Add(a, uint32(ha+an))) = -2
	aD = ha
	goto n
eT:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn13568(m, 8952525, 0)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	O = c2
	goto b
eU:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn13568(m, 8952525, 0)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	O = cT
	goto b
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	m.StepsLeft = b - 1
	oI = Fn13564(m, 4, f)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	cT = 1
	if oI != 0 {
		O = cT
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Y = Fn4997(m, f, 4)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	if Y == 0 {
		goto eU
	}
	cU = 0
	if cU < f {
		goto eV
	}
	cV = cU
eW:
	he = 0
	if he < g {
		goto eX
	}
	hf = he
eY:
	if hd != 0 {
		goto eZ
	}
	cW = 3
e0:
	cX = Y
	be = cU
	cY = oH
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be != cV {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	oW = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	Fn13680(m, oW, Y)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	oY = *(*int32)(unsafe.Add(a, uint32(c)+188))
	oZ = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn13679(m, oY, oZ)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	bg = 0
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg != cV {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn4936(m, Y)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	goto A
eV:
	cV = f
	goto eW
eX:
	hf = g
	goto eY
eZ:
	cW = 4
	goto e0
e2:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	oL = Fn13564(m, g, cW)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	if oL == 0 {
		goto e5
	}
e6:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn13568(m, 8952123, 0)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	bf = 0
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf != be {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn4936(m, Y)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	O = cT
	goto b
e9:
	oS = *(*int32)(unsafe.Add(a, uint32(cY)))
	Z = cZ
	c0 = hf
	c1 = oS
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c0 != 0 {
		goto fb
	}
	hh = 4
	cX = cX + hh
	be = be + 1
	cY = cY + hh
	goto e1
e5:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	cZ = Fn4996(m, cW*g)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ
	if cZ != 0 {
		goto e9
	}
	goto e6
e8:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	oP = *(*int32)(unsafe.Add(a, uint32(Y+bf<<2)))
	m.StepsLeft = b - 1
	Fn4936(m, oP)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	bf = bf + 1
	goto e7
fb:
	aF = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*uint8)(unsafe.Add(a, uint32(Z)+2)) = uint8(aF)
	oT = int32(uint32(aF) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(Z)+1)) = uint8(oT)
	oU = int32(uint32(aF) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(oU)
	if hd != 0 {
		goto fc
	}
	hg = Z + 3
fd:
	Z = hg
	c0 = c0 - 1
	c1 = c1 + 4
	goto fa
fc:
	oV = int32(uint32(aF)>>23)&254 | int32(uint32(aF)>>30)&1 ^ -1
	*(*uint8)(unsafe.Add(a, uint32(Z)+3)) = uint8(oV)
	hg = Z + 4
	goto fd
e4:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	o1 = *(*int32)(unsafe.Add(a, uint32(Y+bg<<2)))
	m.StepsLeft = b - 1
	Fn4936(m, o1)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	bg = bg + 1
	goto e3
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	o5 = Fn13564(m, 4, f)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	c2 = 1
	if o5 != 0 {
		O = c2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	m.StepsLeft = b - 1
	aa = Fn4996(m, f<<2)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	if aa == 0 {
		goto eT
	}
	c3 = 0
	if c3 < f {
		goto fe
	}
	c4 = c3
ff:
	hi = 0
	if hi < g {
		goto fg
	}
	hj = hi
fh:
	aG = c3
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG != c4 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pi = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	Fn13680(m, pi, aa)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	bi = 0
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi != c4 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn4936(m, aa)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pn = *(*int32)(unsafe.Add(a, uint32(c)+188))
	po = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn13679(m, pn, po)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	goto A
fe:
	c4 = f
	goto ff
fg:
	hj = g
	goto fh
fj:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	hk = Fn4996(m, g)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	hl = aG << 2
	hm = aa + hl
	*(*int32)(unsafe.Add(a, uint32(hm))) = hk
	if hk != 0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn13568(m, 8952123, 0)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	bh = 0
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh != aG {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn4936(m, aa)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	O = c2
	goto b
fp:
	aG = aG + 1
	goto fi
fm:
	aH = 0
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == hj {
		goto fp
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(hm)))
	pa = *(*int32)(unsafe.Add(a, uint32(l0)))
	pb = *(*int32)(unsafe.Add(a, uint32(pa+hl)))
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(pb+aH))))
	pd = *(*int32)(unsafe.Add(a, uint32(c+1232+pc<<2)))
	*(*uint8)(unsafe.Add(a, uint32(o9+aH))) = uint8(pd)
	aH = aH + 1
	goto fq
fo:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pf = *(*int32)(unsafe.Add(a, uint32(aa+bh<<2)))
	m.StepsLeft = b - 1
	Fn4936(m, pf)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	bh = bh + 1
	goto fn
fl:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pk = *(*int32)(unsafe.Add(a, uint32(aa+bi<<2)))
	m.StepsLeft = b - 1
	Fn4936(m, pk)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	bi = bi + 1
	goto fk
ar:
	hn = int32(pI)
	m.G0 = c
	ho = *(*int32)(unsafe.Add(a, uint32(hn+4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = c + 8
	c6 = 0
	hq = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if base.B2i32(hq == c6)|base.B2i32(hp == c6) == c6 {
		goto fr
	}
	base.Wasm_trap_unreachable()
	for {
	}
fs:
	if c7 != 0 {
		goto ft
	}
	m.StepsLeft = b - 1
	Fn17474(m, c5, ho)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	pA = *(*int32)(unsafe.Add(a, uint32(c5)))
	if pA == hp {
		goto fu
	}
	c7 = 0
fv:
	goto fs
fu:
	c7 = hq
	goto fv
ft:
	pB = *(*int32)(unsafe.Add(a, uint32(c)+2284))
	pC = *(*int32)(unsafe.Add(a, uint32(c)+2280))
	pD = *(*int32)(unsafe.Add(a, uint32(c)+2276))
	pE = *(*int32)(unsafe.Add(a, uint32(c)+2272))
	pF = *(*int32)(unsafe.Add(a, uint32(c)+2268))
	pG = *(*int32)(unsafe.Add(a, uint32(c)+2264))
	da = c7
	db = ho
	dc = pC
	dd = pB
	de = pE
	df = pF
	dg = pD
	dh = pG
	goto N
}
func Fn16033(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, nJ, d, g, c, h5, h6, nK, nL, nM, nN, nO, fc, bs, fd, bF int32
	var fe, cl, ff, c1, fg, fh, fi, h7, h8, nP, a9, ba, bb, bc, bd, be int32
	var bf, nQ, h9, nR, nS, aW, nT, fj, bt, fk, nU, ia, ib, nV, fl, fm int32
	var ic, nW, nX, fn, nY, id, nZ, n0, n1, fo, fp, fq, fr, fs, ft, ie int32
	var n2, n3, n4, ig, bg, ih, n5, ii, ij, ik, n6, il, im, n7, n8, n9 int32
	var oa, ob, oc, od, c2, in, oe, io, ip, of, iq, og, oh, fu, oi, ir int32
	var c3, is, oj, it, iu, ok, iv, ol, om, fv, c4, iw, on, ix, iy, c5 int32
	var iz, oo, iA, iB, iC, op, fw, oq, or, c6, os, ot, c7, fx, iD, iE int32
	var c8, iF, fy, ou, ov, ow, c9, fz, iG, iH, ox, oy, oz, oA, da, iI int32
	var fA, oB, oC, oD, db, fB, iJ, iK, oE, oF, oG, oH, oI, iL, oJ, oK int32
	var iM, iN, oL, iO, E, W, iP, z, oM, fC, iQ, iR, at, oN, oO, fD int32
	var oP, iS, iT, oQ, oR, iU, oS, cm, iV, oT, oU, oV, dc, oW, oX, oY int32
	var oZ, iW, iX, o0, o1, iY, o2, o3, o4, o5, o6, o7, iZ, o8, i0, i1 int32
	var fE, i2, o9, bu, pa, cn, pb, i3, pc, pd, i4, pe, co, pf, i5, pg int32
	var cp, fF, i6, fG, ph, pi, dd, fH, i7, i8, pj, pk, de, pl, pm, pn int32
	var i9, fI, po, pp, fJ, fK, cq, df, Q, bh, pq, ja, pr, jb, jc, ps int32
	var dg, jd, dh, fL, pt, pu, je, jf, jg, pv, jh, ji, jj, jk, jl, pw int32
	var px, jm, jn, fM, di, dj, dk, fN, py, jo, jp, dl, fO, dm, dn, do int32
	var pz, pA, pB, fP, pC, pD, pE, jq, jr, js, dp, fQ, dq, fR, pF, pG int32
	var jt, ju, fS, jv, jw, jx, jy, dr, jz, jA, pH, H, u, h, o, X int32
	var aX, l, F, L, aY, aZ, jB, ds, fT, jC, pI, pJ, jD, jE, pK, pL int32
	var pM, pN, fU, pO, pP, dt, pQ, du, fV, pR, au, pS, fW, fX, fY, jF int32
	var pT, pU, pV, pW, pX, pY, pZ, p0, jG, p1, jH, p2, p3, jI, jJ, p4 int32
	var jK, p5, p6, jL, p7, jM, p8, p9, qa, jN, jO, qb, qc, qd, jP, qe int32
	var qf, jQ, qg, qh, qi, qj, fZ, bi, qk, av, jR, ql, jS, qm, qn, qo int32
	var jT, qp, I, qq, qr, qs, jU, qt, qu, qv, qw, qx, qy, qz, qA, jV int32
	var qB, qC, qD, qE, jW, qF, qG, qH, jX, qI, qJ, jY, bv, qK, qL, f0 int32
	var jZ, f1, dv, j0, qM, qN, j1, f2, j2, f3, dw, j3, qO, qP, qQ, qR int32
	var j4, qS, qT, Y, a0, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4 int32
	var q5, q6, q7, q8, q9, ra, j5, j6, rb, rc, rd, j7, re, rf, rg, rh int32
	var ri, rj, A, B, rk, j8, j9, dx, ka, f4, rl, rm, dy, f5, kb, kc int32
	var dz, rn, ro, rp, rq, bG, bj, f6, cr, rr, f7, dA, rs, kd, dB, rt int32
	var ke, cs, ct, bk, ru, f8, rv, dC, kf, rw, f9, ga, gb, kg, rx, ry int32
	var rz, kh, ki, kj, gc, kk, dD, gd, kl, km, rA, rB, rC, rD, rE, rF int32
	var bH, bw, bI, bJ, bK, bL, bM, ge, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, cu, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, rG, kn, bx, cv int32
	var bl, J, Z, bm, cw, aw, cx, bn, cy, cz, by, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, gf, rH, rI, rJ, gg, ko, kp, C, dX, cK, bz int32
	var R, dY, cL, gh, dZ, rK, kq, d0, kr, ks, bN, d1, kt, ku, gi, kv int32
	var d2, kw, kx, rL, ky, d3, kz, rM, rN, kA, kB, rO, bO, kC, kD, kE int32
	var gj, kF, d4, kG, kH, rP, kI, d5, kJ, rQ, rR, kK, kL, rS, gk, gl int32
	var gm, kM, rT, rU, kN, d6, gn, kO, rV, rW, d7, gp, kP, rX, rY, d8 int32
	var gq, kQ, rZ, r0, kR, d9, gr, r1, r2, kS, kT, gs, r3, gt, gu, gv int32
	var kU, kV, cM, r4, r5, r6, kW, kX, gw, r7, r8, r9, v, sa, kY, sb int32
	var sc, sd, se, sf, sg, sh, gx, si, sj, sk, sl, gy, bA, bB, kZ, gz int32
	var gA, gB, k0, sm, k1, sn, cN, cO, cP, cQ, cR, cS, k2, ea, gC, eb int32
	var ec, ed, aa, ab, N, S, ac, ad, ae, K, af, G, ag, ah, ai, aj int32
	var O, ak, al, a1, am, T, an, ao, ap, aq, so, sp, sq, gD, gE, gF int32
	var gG, k3, sr, ss, k4, st, ee, gH, k5, su, sv, sw, sx, sy, k6, ef int32
	var sz, k7, bo, x, ax, P, U, bP, bQ, bR, bp, bS, V, bT, bq, bU int32
	var bV, bW, bX, a2, bC, bY, bZ, b0, b1, b2, eg, k8, gI, k9, la, sA int32
	var lb, lc, eh, sB, ld, le, lf, lg, sC, sD, gJ, gK, gL, lh, sE, sF int32
	var li, lj, lk, ll, ei, lm, sG, sH, gM, gN, gO, ln, sI, sJ, lo, lp int32
	var b3, sK, lq, lr, gP, sL, gQ, gR, gS, ls, lt, cT, sM, sN, sO, lu int32
	var lv, gT, sP, sQ, sR, w, sS, lw, sT, sU, sV, sW, sX, sY, sZ, gU int32
	var s0, s1, s2, s3, gV, bD, bE, s4, s5, lx, s6, s7, s8, s9, ly, ta int32
	var tb, lz, gW, gX, tc, lA, lB, lC, lD, lE, lF, ay, az, aA, a3, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var a4, aS, lG, td, cU, gY, gZ, g0, g1, g2, g3, b4, g4, g5, g6, g7 int32
	var g8, lH, ej, g9, ha, ek, hb, hc, te, lI, tf, tg, th, f, p, i int32
	var q, j, ar, D, aT, b5, el, r, as, em, en, br, b6, cV, b7, eo int32
	var ep, cW, eq, hd, ti, tj, tk, er, he, lJ, tl, tm, hf, tn, es, hg int32
	var lK, to, tp, et, hh, lL, tq, tr, hi, a5, ts, lM, eu, hj, lN, lO int32
	var tt, ev, tu, lP, ew, tv, lQ, tw, tx, n, hk, cX, ex, lR, hl, lS int32
	var lT, ty, lU, lV, ey, tz, lW, lX, lY, lZ, tA, tB, hm, hn, ho, l2 int32
	var tC, tD, l3, l4, l5, l6, ez, l7, tE, tF, hp, hq, hr, l8, tG, tH int32
	var l9, ma, b8, eA, hs, mb, tI, tJ, eB, ht, mc, tK, tL, eC, hu, md int32
	var tM, tN, tO, tP, tQ, tR, me, k, tS, eD, aU, cY, mf, eE, eF, hv int32
	var mg, tT, tU, eG, hw, mh, tV, tW, eH, hx, mi, tX, tY, tZ, t0, t1 int32
	var mj, mk, t2, t3, eI, ml, t4, b9, hy, mm, eJ, hz, t5, eK, hA, hB int32
	var hC, mn, t6, t7, mo, cZ, mp, mq, t8, mr, ms, t9, mt, ua, mu, mv int32
	var ub, mw, uc, ud, ue, uf, ug, mx, eL, uh, my, mz, mA, mB, mC, hD int32
	var ui, uj, mD, uk, ul, mE, eM, hE, mF, um, un, eN, hF, mG, uo, up int32
	var mH, uq, mI, hG, eO, hH, eP, ur, mJ, mK, us, mL, ut, uu, uv, y int32
	var uw, ux, uy, uz, uA, hI, uB, uC, uD, uE, uF, eQ, uG, uH, uI, uJ int32
	var uK, uL, eR, hJ, mM, mN, uM, uN, uO, mO, hK, eS, uP, hL, hM, uQ int32
	var mP, uR, uS, uT, hN, mQ, eT, mR, ca, mS, uU, eU, eV, eW, uV, uW int32
	var uX, hO, hP, mT, mU, mV, hQ, mW, uY, mX, mY, mZ, eX, uZ, u0, eY int32
	var u1, u2, u3, m0, u4, m1, u5, u6, hR, m2, eZ, m3, cb, m4, u7, e0 int32
	var e1, e2, u8, u9, va, hS, hT, m5, m6, m7, hU, m8, vb, m9, na, nb int32
	var e3, vc, vd, e4, ve, hV, hW, vf, vg, hX, cc, cd, aV, ce, cf, cg int32
	var vh, nc, vi, nd, vj, vk, e5, hY, vl, vm, vn, ne, nf, vo, vp, a6 int32
	var a7, a8, vq, vr, hZ, e6, ng, vs, vt, nh, h0, ni, vu, vv, nj, vw int32
	var e7, nk, vx, nl, nm, e8, vy, nn, no, np, vz, vA, nq, vB, vC, vD int32
	var nr, vE, h1, ns, vF, vG, nt, h2, nu, vH, nv, vI, nw, e9, vJ, nx int32
	var ny, fa, vK, nz, nA, nB, vL, vM, nC, vN, vO, vP, h3, vQ, nD, fb int32
	var vR, s, t int32
	var nE float64
	var ch, c0, ci, cj, nF, ck, h4, nG, nH, nI, vS int64
	_, _, _, _, _, _, _, _, _, _, _ = nR, oF, oV, pL, qw, qz, qB, qI, qS, q5, q7
	e = 0
	nJ = m.G0
	d = nJ - 304
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch h5 - 20 {
	case 0, 30, 119:
		goto bu
	default:
		A = c
		B = d
	case 25, 26:
		goto bv
	case 29, 33, 34, 35, 36, 37, 38:
		goto r
	case 31, 32:
		goto bw
	case 40:
		goto bx
	case 56:
		goto by
	case 122:
		goto bz
	case 137:
		goto bA
	case 152:
		goto bB
	}
c:
	rk = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if rk != 0 {
		goto bC
	}
	j8 = 0
bD:
	s = j8
	t = B
b:
	m.G0 = t + 304
	m.StepsLeft = b
	return s
m:
	ge = 0
	dE = l1
	dF = ge
	dG = c
	dH = bH
	dI = d
	dJ = g
	dK = bw
	dL = ge
	dM = bI
	cu = g
	dN = bJ
	dO = bK
	dP = bL
	dQ = bM
	dR = c + 116
	dS = e
	dT = l1 + 44
	dU = base.B2i32(bw == ge)
	dV = e
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if dW == 0 {
		goto bF
	}
	rG = *(*int32)(unsafe.Add(a, uint32(dW)))
	if rG <= 0 {
		goto bG
	}
	kn = 0
	bx = dE
	cv = dF
	bl = dG
	J = dW + 8
	Z = dH
	bm = dI
	cw = dJ
	aw = dK
	cx = dL
	bn = dM
	cy = kn
	cz = cu
	by = dN
	cA = dO
	cB = dP
	cC = dQ
	cD = dR
	cE = dS
	cF = dT
	cG = dU
	cH = dW
	cI = kn
	cJ = dV
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = *(*int32)(unsafe.Add(a, uint32(J)+8))
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(J)+14)))
	if rH&64 != 0 {
		goto bI
	}
	if aw == 0 {
		bo = bx
		x = cv
		ax = bl
		P = J
		U = Z
		bP = bm
		bQ = cw
		bR = aw
		bp = cx
		bS = bn
		V = cy
		bT = cz
		bq = by
		bU = cA
		bV = cB
		bW = cC
		bX = cD
		a2 = gf
		bC = cE
		bY = cF
		bZ = cG
		b0 = cH
		b1 = cI
		b2 = cJ
		goto s
	}
	aa = bx
	ab = cv
	N = bl
	S = J
	ac = Z
	ad = bm
	ae = cw
	K = aw
	af = cx
	G = bn
	ag = cy
	ah = cz
	ai = by
	aj = cA
	O = cB
	ak = cC
	al = cD
	a1 = gf
	am = cE
	T = cF
	an = cG
	ao = cH
	ap = cI
	aq = cJ
bJ:
	if G == 0 {
		goto ar
	}
	so = *(*int32)(unsafe.Add(a, uint32(a1)+60))
	if so != O {
		ay = aa
		az = ab
		aA = N
		a3 = S
		aB = ac
		aC = ad
		aD = ae
		aE = K
		aF = af
		aG = G
		aH = ag
		aI = ah
		aJ = ai
		aK = aj
		aL = O
		aM = ak
		aN = al
		aO = am
		aP = T
		aQ = an
		aR = ao
		a4 = ap
		aS = aq
		goto d
	}
	if O != 0 {
		goto ar
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if sp != 42 {
		ay = aa
		az = ab
		aA = N
		a3 = S
		aB = ac
		aC = ad
		aD = ae
		aE = K
		aF = af
		aG = G
		aH = ag
		aI = ah
		aJ = ai
		aK = aj
		aL = O
		aM = ak
		aN = al
		aO = am
		aP = T
		aQ = an
		aR = ao
		a4 = ap
		aS = aq
		goto d
	}
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if sq != 0 {
		ay = aa
		az = ab
		aA = N
		a3 = S
		aB = ac
		aC = ad
		aD = ae
		aE = K
		aF = af
		aG = G
		aH = ag
		aI = ah
		aJ = ai
		aK = aj
		aL = O
		aM = ak
		aN = al
		aO = am
		aP = T
		aQ = an
		aR = ao
		a4 = ap
		aS = aq
		goto d
	}
ar:
	gD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if gD != 0 {
		goto bK
	}
	st = *(*int32)(unsafe.Add(a, uint32(a1)))
	ee = 0
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(ee+K))))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(ee+st))))
	if gH == k5 {
		goto bM
	}
	su = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+uint32(_consts[131]))))
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(k5)+uint32(_consts[131]))))
	if su != sv {
		goto bN
	}
bO:
	ee = ee + 1
	goto bL
bx:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = -1
	rE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	rF = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = rE
	bw = e
	bI = e
	bJ = rF
	bK = l1
	bL = e
	bM = l1 + 28
	goto m
bz:
	j9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if dx&40 == 0 {
		goto z
	}
	if dx&32 != 0 {
		f4 = 8479983
		goto as
	}
	if dx&4 != 0 {
		f4 = 8462537
		goto as
	}
	if dx&8 != 0 {
		goto bP
	}
	ka = 8491722
bQ:
	f4 = ka
as:
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = f4
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 8518878
	m.StepsLeft = b - 1
	Fn15384(m, c, 8507342, d+240)
	a = m.M
	b = m.StepsLeft
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	rm = *(*int32)(unsafe.Add(a, uint32(c)))
	dy = l1
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if f5&81920 != 0 {
		goto z
	}
	if f5&3 == 0 {
		goto bS
	}
bT:
	kc = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	if kc != 0 {
		dy = kc
		goto bR
	}
z:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if rn == 60 {
		goto bU
	}
	ro = *(*int32)(unsafe.Add(a, uint32(dz)+16))
	rp = *(*int32)(unsafe.Add(a, uint32(j9)+8))
	rq = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bG = rp
	bj = ro
	f6 = rq
bV:
	cr = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	if uint32(rr) < 2 {
		goto L
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if f7 == 0 {
		goto L
	}
	dA = f7
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rs = *(*int32)(unsafe.Add(a, uint32(dA)))
	if bj == rs {
		goto bX
	}
	kd = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	if kd != 0 {
		dA = kd
		goto bW
	}
bY:
	dB = f7
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rt = *(*int32)(unsafe.Add(a, uint32(dB)))
	if f6 == rt {
		goto b0
	}
	ke = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if ke != 0 {
		dB = ke
		goto bZ
	}
L:
	cs = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = -1
	ct = l1 + 28
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG == 0 {
		goto b1
	}
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if ru&6 != 0 {
		goto b2
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if f8 <= 0 {
		goto b3
	}
	rv = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	dC = 0
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = rv + dC<<4
	rw = *(*int32)(unsafe.Add(a, uint32(kf)))
	f9 = bG
	ga = rw
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	if gb == kg {
		goto b6
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+uint32(_consts[131]))))
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(kg)+uint32(_consts[131]))))
	if ry != rz {
		goto b7
	}
b8:
	kh = 1
	f9 = f9 + kh
	ga = ga + kh
	goto b5
bB:
	iM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if iM&16777216 != 0 {
		goto b9
	}
	E = e
ca:
	W = *(*int32)(unsafe.Add(a, uint32(g)+24))
	iP = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if z != 0 {
		goto cb
	}
	fC = e
cc:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+80)))
	iR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W&262144 != 0 {
		goto cd
	}
ce:
	m.StepsLeft = b - 1
	at = Fn15530(m, iP, iR, fC, iQ, 0)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if at == 0 {
		goto cf
	}
	iT = *(*int32)(unsafe.Add(a, uint32(at)+20))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(at)+5)))
	if oQ&4 == 0 {
		goto M
	}
	oR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oR | 524288
	if fC == 2 {
		goto cg
	}
	oY = *(*int32)(unsafe.Add(a, uint32(at)+32))
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(oY))))
	if oZ == 117 {
		goto ch
	}
	iW = 125829120
ci:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = iW
M:
	iX = *(*int32)(unsafe.Add(a, uint32(c)))
	o0 = *(*int32)(unsafe.Add(a, uint32(iX)+372))
	if o0 == 0 {
		goto N
	}
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(iX)+201)))
	if o1 != 0 {
		goto N
	}
	iY = 0
	o2 = *(*int32)(unsafe.Add(a, uint32(at)+32))
	m.StepsLeft = b - 1
	o3 = Fn15899(m, c, 31, iY, o2, iY)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	switch o3 {
	case 0:
		goto N
	case 1:
		goto cj
	default:
	}
ck:
	o7 = 122
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(o7)
	s = 1
	t = d
	goto b
bu:
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if ox&16 == 0 {
		A = c
		B = d
		goto c
	}
	oy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if h5 == 20 {
		goto cl
	}
cm:
	da = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if da&46 != 0 {
		goto cn
	}
	oE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	oF = Fn15769(m, l0, oE)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
A:
	oH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if oH != oy {
		goto co
	}
cp:
	oK = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = oK | 64
	A = c
	B = d
	goto c
bA:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if c8&46 == 0 {
		A = c
		B = d
		goto c
	}
	if c8&32 != 0 {
		fy = 8479983
		goto at
	}
	if c8&4 != 0 {
		fy = 8462537
		goto at
	}
	if c8&8 != 0 {
		goto cq
	}
	iF = 8491722
cr:
	fy = iF
at:
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = fy
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 8473802
	m.StepsLeft = b - 1
	Fn15384(m, c, 8507342, d+112)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	ov = 122
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ov)
	ow = *(*int32)(unsafe.Add(a, uint32(c)))
	c9 = l1
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if fz&81920 != 0 {
		A = c
		B = d
		goto c
	}
	if fz&3 == 0 {
		goto ct
	}
cu:
	iH = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	if iH != 0 {
		c9 = iH
		goto cs
	}
	A = c
	B = d
	goto c
r:
	oc = *(*int32)(unsafe.Add(a, uint32(c)))
	od = int32(*(*uint8)(unsafe.Add(a, uint32(oc)+83)))
	if od != 0 {
		A = c
		B = d
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if in == 176 {
		goto cv
	}
	io = in
cw:
	ip = io & 255
	if ip != 177 {
		goto cx
	}
	iq = c2
cy:
	og = *(*int32)(unsafe.Add(a, uint32(iq)+20))
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	fu = oh
cz:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if oi == 49 {
		goto cA
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if iz == 176 {
		goto cB
	}
	iA = iz
cC:
	iB = iA & 255
	if iB == 177 {
		fw = c5
		goto O
	}
	if iB == 139 {
		iC = c5
		goto au
	}
	c6 = 1
P:
	if c6 == fu {
		A = c
		B = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn15384(m, c, 8729978, 0)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	ot = *(*int32)(unsafe.Add(a, uint32(c)))
	c7 = l1
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if fx&81920 != 0 {
		A = c
		B = d
		goto c
	}
	if fx&3 == 0 {
		goto cE
	}
cF:
	iE = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	if iE != 0 {
		c7 = iE
		goto cD
	}
	A = c
	B = d
	goto c
bv:
	ig = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ig == 0 {
		goto r
	}
	bg = ig
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if ih&532480 != 0 {
		goto cH
	}
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	il = n6
cI:
	im = il & 255
	if base.B2i32(im != 171)&base.B2i32(im != 60) != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	n7 = Fn16033(m, l0, bg)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	if n7 == 2 {
		s = 2
		t = d
		goto b
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if n9 != 171 {
		goto r
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(oa)
	ob = 175
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ob)
	s = 0
	t = d
	goto b
bw:
	fc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fc == 0 {
		a9 = e
		ba = e
		bb = e
		bc = e
		bd = e
		be = e
		bf = e
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(fc)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	if fd == 0 {
		a9 = bs
		ba = e
		bb = e
		bc = e
		bd = e
		be = e
		bf = e
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(fd)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	if fe == 0 {
		a9 = bs
		ba = e
		bb = e
		bc = bF
		bd = e
		be = e
		bf = e
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(fe)+16))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	if ff == 0 {
		a9 = bs
		ba = e
		bb = e
		bc = bF
		bd = cl
		be = e
		bf = e
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ff)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	if fg == 0 {
		a9 = bs
		ba = c1
		bb = e
		bc = bF
		bd = cl
		be = e
		bf = e
		goto i
	}
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	if fi == 0 {
		a9 = bs
		ba = c1
		bb = e
		bc = bF
		bd = cl
		be = e
		bf = fh
		goto i
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(fi)+16))
	h8 = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	if h8 == 0 {
		a9 = bs
		ba = c1
		bb = h7
		bc = bF
		bd = cl
		be = e
		bf = fh
		goto i
	}
	nP = *(*int32)(unsafe.Add(a, uint32(h8)+16))
	a9 = bs
	ba = c1
	bb = h7
	bc = bF
	bd = cl
	be = nP
	bf = fh
i:
	nQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h9 != 0 {
		goto cJ
	}
cK:
	aW = 1
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	if uint32(aW) < uint32(nT) {
		s = aW
		t = d
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bt = fj
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if 2 <= uint32(fk-173) {
		goto cM
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bt = n4
	goto cL
by:
	h6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(h6)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = nK
	nL = 17576
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(nL)
	nM = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	nN = nM - 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(nN)
	nO = *(*int32)(unsafe.Add(a, uint32(h6)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = nO
	A = c
	B = d
	goto c
cJ:
	m.StepsLeft = b - 1
	nR = Fn15485(m, l0, h9)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS == 0 {
		goto cK
	}
a:
	m.StepsLeft = b
	return 0
cM:
	if fk == 176 {
		goto cN
	}
	ia = fk
cO:
	ib = ia & 255
	switch ib - 154 {
	case 0, 1, 2:
		goto t
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		s = aW
		t = d
		goto b
	case 14:
		goto cP
	default:
	}
	if ib != 118 {
		s = aW
		t = d
		goto b
	}
t:
	fn = g
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+26)))
	if nY&16 == 0 {
		s = aW
		t = d
		goto b
	}
	id = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	if id != 0 {
		fn = id
		goto cQ
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.B2i32(nZ == 52)
	n0 = 156
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n0)
	n1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n1 | 2048
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = nQ
	fo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fo == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fo)+16)) = a9
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	if fp == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fp)+16)) = bc
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	if fq == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fq)+16)) = bd
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	if fr == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fr)+16)) = ba
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	if fs == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fs)+16)) = bf
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	if ft == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ft)+16)) = bb
	ie = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	if ie == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ie)+16)) = be
j:
	if fj != 0 {
		goto cR
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	s = aW
	t = d
	goto b
cP:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+6)))
	if nV&32 != 0 {
		s = aW
		t = d
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bt)+44))
	if fl == 0 {
		s = aW
		t = d
		goto b
	}
	fm = int32(*(*int16)(unsafe.Add(a, uint32(bt)+32)))
	if fm < 0 {
		goto t
	}
	ic = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	if ic == 0 {
		goto t
	}
	nW = int32(*(*int16)(unsafe.Add(a, uint32(fl)+34)))
	if nW <= fm {
		goto t
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(ic+fm*12)+4)))
	if nX&15 == 0 {
		s = aW
		t = d
		goto b
	}
	goto t
cN:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+2)))
	ia = nU
	goto cO
cR:
	n2 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn15328(m, n2, fj)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	goto cS
cH:
	if ih&524288 != 0 {
		goto cT
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if ii != 114 {
		il = ii
		goto cI
	}
	ij = bg + 12
cU:
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if ik != 0 {
		bg = ik
		goto cG
	}
	goto r
cT:
	n5 = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	ij = n5 + 8
	goto cU
cv:
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+2)))
	io = oe
	goto cw
cx:
	if ip != 139 {
		fu = 1
		goto cz
	}
	of = *(*int32)(unsafe.Add(a, uint32(c2)+20))
	iq = of
	goto cy
O:
	oq = *(*int32)(unsafe.Add(a, uint32(fw)+20))
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	c6 = or
	goto P
au:
	op = *(*int32)(unsafe.Add(a, uint32(iC)+20))
	fw = op
	goto O
cA:
	ir = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(ir)+8))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if is == 176 {
		goto cV
	}
	it = is
cW:
	iu = it & 255
	if iu != 177 {
		goto cX
	}
	iv = c3
cY:
	ol = *(*int32)(unsafe.Add(a, uint32(iv)+20))
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	fv = om
cZ:
	if fv != fu {
		c6 = fv
		goto P
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ir)+24))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if iw == 176 {
		goto c0
	}
	ix = iw
c1:
	iy = ix & 255
	if iy == 139 {
		iC = c4
		goto au
	}
	if iy == 177 {
		fw = c4
		goto O
	}
	c6 = 1
	goto P
cV:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+2)))
	it = oj
	goto cW
cX:
	if iu != 139 {
		fv = 1
		goto cZ
	}
	ok = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	iv = ok
	goto cY
c0:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+2)))
	ix = on
	goto c1
cB:
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+2)))
	iA = oo
	goto cC
c2:
	if fx&1073741824 != 0 {
		A = c
		B = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ot)+68)) = iD
	A = c
	B = d
	goto c
cE:
	iD = *(*int32)(unsafe.Add(a, uint32(c7)+36))
	if 0 < iD {
		goto c2
	}
	goto cF
cq:
	iF = 8480762
	goto cr
c3:
	if fz&1073741824 != 0 {
		A = c
		B = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ow)+68)) = iG
	A = c
	B = d
	goto c
ct:
	iG = *(*int32)(unsafe.Add(a, uint32(c9)+36))
	if 0 < iG {
		goto c3
	}
	goto cu
cl:
	oz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	oA = oz | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(oA)
	goto cm
cn:
	if da&32 != 0 {
		fA = 8479983
		goto av
	}
	if da&4 != 0 {
		fA = 8462537
		goto av
	}
	if da&8 != 0 {
		goto c4
	}
	iI = 8491722
c5:
	fA = iI
av:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = fA
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 8496940
	m.StepsLeft = b - 1
	Fn15384(m, c, 8507342, d+96)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	oC = 122
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(oC)
	oD = *(*int32)(unsafe.Add(a, uint32(c)))
	db = l1
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(db)+4))
	if fB&81920 != 0 {
		goto A
	}
	if fB&3 == 0 {
		goto c7
	}
c8:
	iK = *(*int32)(unsafe.Add(a, uint32(db)+12))
	if iK != 0 {
		db = iK
		goto c6
	}
	goto A
c4:
	iI = 8480762
	goto c5
c9:
	if fB&1073741824 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(oD)+68)) = iJ
	goto A
c7:
	iJ = *(*int32)(unsafe.Add(a, uint32(db)+36))
	if 0 < iJ {
		goto c9
	}
	goto c8
co:
	oI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oI | 64
	iL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	oJ = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	*(*int32)(unsafe.Add(a, uint32(iL)+4)) = oJ | 536870912
	goto cp
b9:
	iN = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+16)))
	if oL != 167 {
		goto da
	}
	iO = 0
db:
	E = iO
	goto ca
da:
	iO = iN
	goto db
cb:
	oM = *(*int32)(unsafe.Add(a, uint32(z)))
	fC = oM
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = iM | 1073741824
	goto ce
e:
	if X == 0 {
		goto u
	}
	jB = *(*int32)(unsafe.Add(a, uint32(X)))
	if jB <= 0 {
		goto u
	}
	ds = jB
	fT = X + 8
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = *(*int32)(unsafe.Add(a, uint32(fT)))
	if jC != 0 {
		goto dd
	}
	if ds < 2 {
		goto u
	}
de:
	ds = ds - 1
	fT = fT + 16
	goto dc
aw:
	pH = *(*int32)(unsafe.Add(a, uint32(dr)+24))
	*(*int32)(unsafe.Add(a, uint32(dr)+24)) = pH & (base.B2i32(fS == 0) ^ -16385)
	H = jt
	u = ju
	h = fS
	o = jv
	X = jw
	aX = jx
	l = jy
	F = dr
	L = jz
	aY = jA
	aZ = 1
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l1
	m.StepsLeft = b - 1
	Fn15384(m, c, fR, d+48)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	pG = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = pG + 1
	if fQ != 0 {
		jt = l0
		ju = l1
		fS = E
		jv = c
		jw = z
		jx = dp
		jy = d
		dr = g
		jz = dq
		jA = W
		goto aw
	}
	H = l0
	u = l1
	h = E
	o = c
	X = z
	aX = dp
	l = d
	F = g
	L = dq
	aY = W
	aZ = 0
	goto e
ax:
	dp = jq
	fQ = jr
	dq = js
	fR = 8916515
	goto Q
ay:
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if pz&1 != 0 {
		goto df
	}
	fP = 0
	pC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if pC == fP {
		H = l0
		u = l1
		h = E
		o = c
		X = z
		aX = dn
		l = d
		F = g
		L = do
		aY = W
		aZ = fP
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	m.StepsLeft = b - 1
	Fn15384(m, c, 8916579, d+16)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	pE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = pE + 1
	H = l0
	u = l1
	h = E
	o = c
	X = z
	aX = dn
	l = d
	F = g
	L = do
	aY = W
	aZ = fP
	goto e
dg:
	if fO != 0 {
		jt = l0
		ju = l1
		fS = E
		jv = c
		jw = z
		jx = dl
		jy = d
		dr = g
		jz = dm
		jA = W
		goto aw
	}
	dn = dl
	do = dm
	goto ay
dh:
	if cq != 0 {
		dn = bh
		do = Q
		goto ay
	}
	jq = bh
	jr = jm
	js = Q
	goto ax
az:
	if jp != 0 {
		goto dg
	}
	jq = dl
	jr = fO
	js = dm
	goto ax
R:
	py = *(*int32)(unsafe.Add(a, uint32(c)))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(py)+201)))
	if base.B2i32(jo == 0)|fN&base.B2i32(jo == 2) != 0 {
		dp = di
		fQ = dj
		dq = dk
		fR = 8784111
		goto Q
	}
	jp = fM
	dl = di
	fO = dj
	dm = dk
	goto az
aA:
	if df != 0 {
		goto di
	}
	jm = 0
	if fK != 0 {
		goto dh
	}
	fM = cq
	di = bh
	dj = jm
	dk = Q
	fN = e
	goto R
dj:
	je = 1
	fM = je
	di = jb
	dj = e
	dk = jc
	fN = je
	goto R
aB:
	fL = 1
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if pt&fL != 0 {
		H = l0
		u = l1
		h = E
		o = c
		X = z
		aX = dg
		l = d
		F = g
		L = dh
		aY = W
		aZ = fL
		goto e
	}
	pu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if pu != 0 {
		H = l0
		u = l1
		h = E
		o = c
		X = z
		aX = dg
		l = d
		F = g
		L = dh
		aY = W
		aZ = fL
		goto e
	}
	H = l0
	u = l1
	h = E
	o = c
	X = z
	aX = dg
	l = d
	F = g
	L = dh
	aY = W
	aZ = jd
	goto e
dk:
	jb = c + 242
	jc = 0
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	if uint32(ps) < 2 {
		goto dj
	}
	dg = jb
	jd = base.B2i32(iT != 0)
	dh = jc
	goto aB
aC:
	bh = c + 242
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	if 2 <= uint32(pq) {
		dg = bh
		jd = df
		dh = Q
		goto aB
	}
	ja = 0
	if base.B2i32(Q == ja)|base.B2i32(E == ja) != 0 {
		goto aA
	}
	pr = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if pr != 0 {
		goto aA
	}
	dp = bh
	fQ = df
	dq = Q
	fR = 8560254
	goto Q
cf:
	oO = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	fD = Fn15530(m, oO, iR, -2, iQ, 0)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	iS = 0
	fK = base.B2i32(fD != iS)
	cq = base.B2i32(fD == iS)
	df = e
	Q = fD
	goto aC
cg:
	iU = *(*int32)(unsafe.Add(a, uint32(z)+24))
	oS = m.G0
	cm = oS - 16
	m.G0 = cm
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = -4616189618054758400
	iV = -1
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(iU))))
	if oT != 154 {
		dc = iV
		goto aD
	}
	oU = *(*int32)(unsafe.Add(a, uint32(iU)+8))
	m.StepsLeft = b - 1
	oV = Fn15550(m, oU, cm+8)
	a = m.M
	b = m.StepsLeft
	nE = *(*float64)(unsafe.Add(a, uint32(cm)+8))
	if base.F64_gt(nE, float64(1)) != 0 {
		dc = iV
		goto aD
	}
	dc = base.I32_trunc_sat_f64_s(base.F64_mul(nE, float64(1.34217728e+08)))
aD:
	m.G0 = cm + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = dc
	if 0 <= dc {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l1
	m.StepsLeft = b - 1
	Fn15384(m, c, 8890145, d+80)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	oX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = oX + 1
	goto M
ch:
	iW = 8388608
	goto ci
N:
	iZ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if iZ&1048576 == 0 {
		goto dl
	}
dm:
	i0 = 0
	if z == i0 {
		goto aE
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if i1 <= 0 {
		goto aE
	}
	fE = z + 8
	i2 = i1
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(fE)))
	bu = o9
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pa = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = pa | -2147483648
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if uint32(cn) <= 138 {
		goto dp
	}
	switch cn - 158 {
	case 0:
		i3 = bu
		goto dq
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto S
	case 15:
		goto T
	default:
	}
	if cn != 139 {
		goto S
	}
	pb = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	i3 = pb
dq:
	pc = *(*int32)(unsafe.Add(a, uint32(i3)+20))
	m.StepsLeft = b - 1
	Fn16104(m, pc, i0)
	a = m.M
	b = m.StepsLeft
dr:
	i4 = i2 - 1
	if i4 != 0 {
		fE = fE + 16
		i2 = i4
		goto dn
	}
aE:
	pe = *(*int32)(unsafe.Add(a, uint32(at)+4))
	co = pe
ds:
	if co&10240 != 0 {
		goto dt
	}
du:
	i5 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if co&2048 == 0 {
		goto dv
	}
	pk = i5 & 46
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(pk)
	de = co
aF:
	if de&262144 == 0 {
		goto aG
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if pl != 0 {
		goto aG
	}
	pm = *(*int32)(unsafe.Add(a, uint32(c)))
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(pm)+24)))
	if pn&32 == 0 {
		goto dk
	}
aG:
	i9 = 0
	if de&2621440 == i9 {
		goto dw
	}
	fI = 1
	po = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	if uint32(fI) < uint32(po) {
		fJ = fI
		goto aH
	}
	m.StepsLeft = b - 1
	Fn16075(m, c, l1, at)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	fJ = fI
aH:
	fK = 1
	cq = fJ
	df = base.B2i32(iT != i9)
	Q = at
	goto aC
cj:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l1
	m.StepsLeft = b - 1
	Fn15384(m, c, 8784133, d - -64)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o6 + 1
	goto ck
dl:
	o8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 <= o8 {
		co = iZ
		goto ds
	}
	goto dm
T:
	pd = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bu = pd
	goto do
S:
	goto dr
dp:
	if cn == 36 {
		goto T
	}
	if cn != 114 {
		goto S
	}
	goto T
dt:
	pf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = pf | 1048576
	goto du
dv:
	if i5&42 == 0 {
		de = co
		goto aF
	}
	pg = m.G0
	cp = pg - 16
	m.G0 = cp
	fF = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if fF&32 != 0 {
		fG = 8479983
		goto aI
	}
	if fF&4 != 0 {
		fG = 8462537
		goto aI
	}
	if fF&8 != 0 {
		goto dx
	}
	i6 = 8491722
dy:
	fG = i6
aI:
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = fG
	*(*int32)(unsafe.Add(a, uint32(cp))) = 8478985
	m.StepsLeft = b - 1
	Fn15384(m, c, 8507342, cp)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	if l1 == 0 {
		goto B
	}
	pi = *(*int32)(unsafe.Add(a, uint32(c)))
	dd = l1
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if fH&81920 != 0 {
		goto B
	}
	if fH&3 == 0 {
		goto dA
	}
dB:
	i8 = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	if i8 != 0 {
		dd = i8
		goto dz
	}
B:
	m.G0 = cp + 16
	pj = *(*int32)(unsafe.Add(a, uint32(at)+4))
	de = pj
	goto aF
dx:
	i6 = 8480762
	goto dy
dC:
	if fH&1073741824 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(pi)+68)) = i7
	goto B
dA:
	i7 = *(*int32)(unsafe.Add(a, uint32(dd)+36))
	if 0 < i7 {
		goto dC
	}
	goto dB
dw:
	fJ = 1
	goto aH
dD:
	jn = 1
	if fK != 0 {
		jp = cq
		dl = bh
		fO = jn
		dm = Q
		goto az
	}
	fM = cq
	di = bh
	dj = jn
	dk = Q
	fN = e
	goto R
di:
	jf = *(*int32)(unsafe.Add(a, uint32(g)+24))
	jg = 1
	pv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jh = pv & 65536
	if jh != 0 {
		goto dE
	}
	ji = jg
dF:
	jj = 0
	if base.B2i32(E == jj)|jf&16384 != 0 {
		goto dG
	}
	jk = 1
dH:
	if jk == 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	if E|jh != 0 {
		goto dI
	}
	jl = 8646098
dJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = jl
	m.StepsLeft = b - 1
	Fn15384(m, c, 8916487, d)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	px = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = px + 1
	H = l0
	u = l1
	h = E
	o = c
	X = z
	aX = bh
	l = d
	F = g
	L = Q
	aY = W
	aZ = e
	goto e
dE:
	ji = E
	goto dF
dG:
	jk = base.B2i32(jf&jg == 0) | base.B2i32(ji == jj)
	goto dH
dI:
	jl = 8413516
	goto dJ
df:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	m.StepsLeft = b - 1
	Fn15384(m, c, 8916629, d+32)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	pB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = pB + 1
	H = l0
	u = l1
	h = E
	o = c
	X = z
	aX = dn
	l = d
	F = g
	L = do
	aY = W
	aZ = 0
	goto e
u:
	jD = 1
	if aZ == 0 {
		s = jD
		t = l
		goto b
	}
	jE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if jE != 0 {
		goto dK
	}
dL:
	if h == 0 {
		goto aJ
	}
	pN = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if pN != 0 {
		goto aJ
	}
	fU = *(*int32)(unsafe.Add(a, uint32(F)+32))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if uint32(pO) <= 1 {
		goto dM
	}
dN:
	qv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	qw = Fn15770(m, H, qv)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	qy = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	qz = Fn15770(m, H, qy)
	a = m.M
	b = m.StepsLeft
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if jV != 0 {
		goto dO
	}
dP:
	m.StepsLeft = b - 1
	Fn16098(m, fU, h)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	qE = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = qE | 32768
C:
	rj = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = rj | aY&16385
	s = jD
	t = l
	goto b
dd:
	m.StepsLeft = b - 1
	pI = Fn15485(m, H, jC)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	if pI != 0 {
		goto u
	}
	if 1 < ds {
		goto de
	}
	goto u
dK:
	pK = *(*int32)(unsafe.Add(a, uint32(jE)+20))
	m.StepsLeft = b - 1
	pL = Fn15770(m, H, pK)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	goto dL
aJ:
	jW = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(jW)
	qF = 169
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(qF)
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+7)))
	if qG&1 == jW {
		goto aK
	}
	qH = *(*int32)(unsafe.Add(a, uint32(u)+44))
	jX = *(*int32)(unsafe.Add(a, uint32(qH)+40))
	if jX == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	qI = Fn15485(m, H, jX)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
aK:
	if F == 0 {
		goto C
	}
	jY = l + 256
	bv = F
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qK = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(jY))) = c0
	*(*int64)(unsafe.Add(a, uint32(jY)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(l)+272)) = c0
	*(*int64)(unsafe.Add(a, uint32(l)+280)) = c0
	*(*int64)(unsafe.Add(a, uint32(l)+288)) = c0
	*(*int32)(unsafe.Add(a, uint32(l)+276)) = 10129
	*(*int32)(unsafe.Add(a, uint32(l)+280)) = 10130
	*(*int32)(unsafe.Add(a, uint32(l)+284)) = 10131
	*(*int32)(unsafe.Add(a, uint32(l)+252)) = qK
	*(*int32)(unsafe.Add(a, uint32(l)+296)) = l + 248
	qL = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l)+248)) = qL
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if f0 == 0 {
		goto v
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(f0)))
	if jZ <= 0 {
		goto v
	}
	f1 = f0 + 8
	dv = jZ
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if j0 != 0 {
		goto dS
	}
	if dv < 2 {
		goto v
	}
dT:
	f1 = f1 + 16
	dv = dv - 1
	goto dR
dM:
	if fU != 0 {
		goto dU
	}
	dt = 0
dV:
	pQ = m.G0
	du = pQ - 16
	m.G0 = du
	fV = *(*int32)(unsafe.Add(a, uint32(h)))
	if fV == 0 {
		goto aL
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if pR != 0 {
		goto aL
	}
	if dt != 0 {
		goto dW
	}
dX:
	*(*int32)(unsafe.Add(a, uint32(du))) = fV
	m.StepsLeft = b - 1
	Fn15384(m, o, 8509207, du)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
dY:
	m.G0 = du + 16
	qt = *(*int32)(unsafe.Add(a, uint32(o)))
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(qt)+83)))
	if qu != 0 {
		A = o
		B = l
		goto c
	}
	goto dN
dU:
	pP = *(*int32)(unsafe.Add(a, uint32(fU)+64))
	dt = pP
	goto dV
aM:
	if jP&255 != 90 {
		goto U
	}
	qe = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if qe == 0 {
		goto dZ
	}
d0:
	jQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if jQ != 0 {
		goto d1
	}
d2:
	m.StepsLeft = b - 1
	Fn15384(m, o, 8571065, 0)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = L
	goto dY
aL:
	m.StepsLeft = b - 1
	Fn15892(m, o, h, dt)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	jP = qd
	goto aM
dW:
	au = dt
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pS = *(*int32)(unsafe.Add(a, uint32(au)))
	fW = fV
	fX = pS
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	if fY == jF {
		goto d5
	}
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+uint32(_consts[131]))))
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(jF)+uint32(_consts[131]))))
	if p9 != qa {
		goto d6
	}
d7:
	jN = 1
	fW = fW + jN
	fX = fX + jN
	goto d4
d6:
	jO = *(*int32)(unsafe.Add(a, uint32(au)+36))
	if jO != 0 {
		au = jO
		goto d3
	}
	goto dX
d5:
	if fY != 0 {
		goto d7
	}
	pT = *(*int32)(unsafe.Add(a, uint32(o)))
	pU = *(*int32)(unsafe.Add(a, uint32(au)+8))
	m.StepsLeft = b - 1
	pV = Fn15937(m, pT, pU, 0)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = pV
	pX = *(*int32)(unsafe.Add(a, uint32(o)))
	pY = *(*int32)(unsafe.Add(a, uint32(au)+12))
	m.StepsLeft = b - 1
	pZ = Fn15937(m, pX, pY, 0)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = pZ
	jG = *(*int32)(unsafe.Add(a, uint32(au)+24))
	if jG != 0 {
		goto d8
	}
	jI = 0
d9:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(au)+28))
	if jJ != 0 {
		goto ea
	}
	jL = 0
eb:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = jL
	p7 = int32(*(*uint16)(unsafe.Add(a, uint32(au)+17)))
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(p7)
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(jM)
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+20)))
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(p8)
	jP = jM
	goto aM
d8:
	p1 = *(*int32)(unsafe.Add(a, uint32(o)))
	jH = 0
	m.StepsLeft = b - 1
	p2 = Fn15918(m, p1, jG, jH, jH)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	jI = p2
	goto d9
ea:
	p4 = *(*int32)(unsafe.Add(a, uint32(o)))
	jK = 0
	m.StepsLeft = b - 1
	p5 = Fn15918(m, p4, jJ, jK, jK)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	jL = p5
	goto eb
U:
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(L)+6)))
	if qi&1 == 0 {
		goto w
	}
	qj = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if qj == 0 {
		goto ec
	}
	m.StepsLeft = b - 1
	Fn15384(m, o, 8478637, 0)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	goto w
dZ:
	qf = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if qf == 0 {
		goto U
	}
	goto d0
d1:
	qg = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if qg == 1 {
		goto U
	}
	goto d2
f:
	jR = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if jR != 0 {
		goto ed
	}
ee:
	jS = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if jS != 0 {
		goto ef
	}
eg:
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
	qn = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(qn)
	qo = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(qo)
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(jT)
	qp = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(qp)
	if jT != 87 {
		goto w
	}
	m.StepsLeft = b - 1
	I = Fn15347(m, fZ, 52)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	if I != 0 {
		goto eh
	}
ei:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = I
	goto w
ej:
	if bi == 12137385 {
		av = 12137456
		goto f
	}
	if bi == 12137396 {
		av = 12137472
		goto f
	}
	if bi == 12137401 {
		av = 12137488
		goto f
	}
	if bi == 12137414 {
		av = 12137504
		goto f
	}
	if bi == 12137424 {
		av = 12137520
		goto f
	}
	if bi == 12137430 {
		av = 12137536
		goto f
	}
	if bi != 12137435 {
		goto w
	}
	av = 12137552
	goto f
ec:
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if bi != 12137374 {
		goto ej
	}
	av = 12137440
	goto f
ed:
	m.StepsLeft = b - 1
	Fn15328(m, fZ, jR)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn15328(m, fZ, jS)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	goto eg
eh:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = ch
	*(*int64)(unsafe.Add(a, uint32(I))) = ch
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = ch
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = ch
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = ch
	qr = 65535
	*(*uint16)(unsafe.Add(a, uint32(I)+34)) = uint16(qr)
	qs = 156
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(qs)
	jU = 1
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = jU
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = jU
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 276826112
	goto ei
dO:
	m.StepsLeft = b - 1
	qB = Fn15485(m, H, jV)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	goto dP
ek:
	if L == 0 {
		goto C
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+28)))
	rg = re + rf
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(rg)
	rh = *(*int32)(unsafe.Add(a, uint32(bv)+24))
	ri = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(bv)+24)) = rh | (ri&134221824 ^ 134217744)
	goto C
v:
	j1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if j1 == 0 {
		goto n
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(j1)+20))
	if f2 == 0 {
		goto n
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if j2 <= 0 {
		goto n
	}
	f3 = f2 + 8
	dw = j2
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if j3 != 0 {
		goto em
	}
	if dw < 2 {
		goto n
	}
en:
	f3 = f3 + 16
	dw = dw - 1
	goto el
dS:
	m.StepsLeft = b - 1
	qM = Fn15485(m, l+272, j0)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	if qM != 0 {
		goto v
	}
	if 1 < dv {
		goto dT
	}
	goto v
n:
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+7)))
	if qQ&1 == 0 {
		goto aN
	}
	qR = *(*int32)(unsafe.Add(a, uint32(u)+44))
	j4 = *(*int32)(unsafe.Add(a, uint32(qR)+40))
	if j4 == 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	qS = Fn15485(m, l+272, j4)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
aN:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+264))
	if Y == 0 {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	qU = *(*int32)(unsafe.Add(a, uint32(a0)+364))
	if uint32(qU) <= uint32(Y) {
		goto aO
	}
	qV = *(*int32)(unsafe.Add(a, uint32(a0)+356))
	if uint32(qV) <= uint32(Y) {
		goto eo
	}
	qX = *(*int32)(unsafe.Add(a, uint32(a0)+360))
	if uint32(Y) < uint32(qX) {
		goto aO
	}
	qY = *(*int32)(unsafe.Add(a, uint32(a0)+344))
	*(*int32)(unsafe.Add(a, uint32(Y))) = qY
	*(*int32)(unsafe.Add(a, uint32(a0)+344)) = Y
D:
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+292)))
	j6 = 0
	if base.B2i32(j5 == j6)|j5&1 == j6 {
		goto ep
	}
	goto ek
em:
	m.StepsLeft = b - 1
	qO = Fn15485(m, l+272, j3)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	if qO != 0 {
		goto n
	}
	if 1 < dw {
		goto en
	}
	goto n
aO:
	qZ = *(*int32)(unsafe.Add(a, uint32(a0)+536))
	if qZ != 0 {
		goto eq
	}
	q1 = *(*int32)(unsafe.Add(a, _consts[132]))
	if q1 != 0 {
		goto er
	}
es:
	q9 = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[q9].(func(*base.Module, int32))(m, Y)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	goto D
eo:
	qW = *(*int32)(unsafe.Add(a, uint32(a0)+352))
	*(*int32)(unsafe.Add(a, uint32(Y))) = qW
	*(*int32)(unsafe.Add(a, uint32(a0)+352)) = Y
	goto D
eq:
	m.StepsLeft = b - 1
	Fn15327(m, a0, Y)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	goto D
er:
	q2 = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	q3 = m.T0[q2].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	q5 = 13453036
	q6 = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = q6 - q3
	q7 = 13453072
	q8 = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = q8 - 1
	goto es
ep:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+28)))
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	rd = rb + rc + 1
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(rd)
	j7 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if j7 != 0 {
		bv = j7
		goto dQ
	}
	goto C
bC:
	j8 = 2
	goto bD
bP:
	ka = 8480762
	goto bQ
et:
	if f5&1073741824 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(rm)+68)) = kb
	goto z
bS:
	kb = *(*int32)(unsafe.Add(a, uint32(dy)+36))
	if 0 < kb {
		goto et
	}
	goto bT
bU:
	bG = e
	bj = dz
	f6 = j9
	goto bV
bX:
	*(*int32)(unsafe.Add(a, uint32(dA))) = l1
	goto bY
b0:
	*(*int32)(unsafe.Add(a, uint32(dB))) = l1 + 44
	goto L
b1:
	bH = cs
	bw = cr
	bI = 0
	bJ = bk
	bK = bj
	bL = e
	bM = ct
	goto m
b2:
	bH = cs
	bw = cr
	bI = 0
	bJ = bk
	bK = bj
	bL = e
	bM = ct
	goto m
aP:
	dD = 0
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[137]))))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(dD+bG))))
	if gd == kl {
		goto ev
	}
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+uint32(_consts[131]))))
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(kl)+uint32(_consts[131]))))
	if rC != rD {
		bH = cs
		bw = cr
		bI = bG
		bJ = bk
		bK = bj
		bL = kk
		bM = ct
		goto m
	}
ew:
	dD = dD + 1
	goto eu
aQ:
	if f8 != kj {
		bH = cs
		bw = cr
		bI = bG
		bJ = bk
		bK = bj
		bL = gc
		bM = ct
		goto m
	}
	kk = gc
	goto aP
b3:
	kj = 0
	gc = e
	goto aQ
ex:
	kk = e
	goto aP
b7:
	ki = dC + 1
	if ki != f8 {
		dC = ki
		goto b4
	}
	goto ex
b6:
	if gb != 0 {
		goto b8
	}
	rx = *(*int32)(unsafe.Add(a, uint32(kf)+12))
	kj = dC
	gc = rx
	goto aQ
ev:
	if gd != 0 {
		goto ew
	}
	km = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	rA = *(*int32)(unsafe.Add(a, uint32(km)))
	rB = *(*int32)(unsafe.Add(a, uint32(km)+12))
	bH = cs
	bw = cr
	bI = rA
	bJ = bk
	bK = bj
	bL = rB
	bM = ct
	goto m
o:
	vq = *(*int32)(unsafe.Add(a, uint32(as)+372))
	if vq == 0 {
		goto g
	}
	if a6 != 0 {
		goto ey
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(a8 == 0)|base.B2i32(h1 != 168)&base.B2i32(h1 != 78) != 0 {
		goto g
	}
	ns = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	vF = *(*int32)(unsafe.Add(a, uint32(i)))
	vG = *(*int32)(unsafe.Add(a, uint32(vF)+16))
	nt = -1
	h2 = vG + 12
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nu = nt + 1
	vH = *(*int32)(unsafe.Add(a, uint32(h2)))
	if vH != a8 {
		nt = nu
		h2 = h2 + 16
		goto ez
	}
	if h1 == 78 {
		ny = b6
		goto aR
	}
	nv = *(*int32)(unsafe.Add(a, uint32(ns)))
	if nv <= 0 {
		goto g
	}
	vI = *(*int32)(unsafe.Add(a, uint32(br)))
	nw = nv
	e9 = ns + 16
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(e9+8)))
	if vI == vJ {
		ny = e9
		goto aR
	}
	nx = nw - 1
	if nx != 0 {
		nw = nx
		e9 = e9 + 48
		goto eA
	}
g:
	h3 = 1
	vQ = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = vQ + h3
	if ar == a7 {
		s = h3
		t = j
		goto b
	}
	nD = ar
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = *(*int32)(unsafe.Add(a, uint32(nD)+12))
	vR = *(*int32)(unsafe.Add(a, uint32(fb)+16))
	*(*int32)(unsafe.Add(a, uint32(fb)+16)) = vR + 1
	if fb != a7 {
		nD = fb
		goto eB
	}
	s = h3
	t = j
	goto b
p:
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if vh&129 == 0 {
		goto eC
	}
eD:
	if aV == 0 {
		goto aS
	}
	e5 = int32(*(*int16)(unsafe.Add(a, uint32(f)+32)))
	if 0 <= e5 {
		goto eE
	}
	vo = int32(*(*uint16)(unsafe.Add(a, uint32(aV)+13)))
	vp = vo | 32768
	*(*uint16)(unsafe.Add(a, uint32(aV)+13)) = uint16(vp)
aS:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cg)
	if cc == 0 {
		s = 2
		t = j
		goto b
	}
	a6 = cd
	a7 = ce
	a8 = cf
	goto o
eF:
	hL = *(*int32)(unsafe.Add(a, uint32(br)))
	if hL == 2 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = n
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+27)))
	if u2&8 != 0 {
		goto eH
	}
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(k)
	if k < 0 {
		goto eI
	}
	hV = 1
	if 31 < uint32(k) {
		goto eJ
	}
	hW = hV << (uint(k) % 32)
eK:
	if hL == 0 {
		goto eL
	}
	vg = *(*int32)(unsafe.Add(a, uint32(i)+172))
	*(*int32)(unsafe.Add(a, uint32(i)+172)) = vg | hW
	hX = hV
aT:
	cc = hX
	cd = p
	aV = 0
	ce = r
	cf = cX
	cg = 78
	goto p
V:
	if p != 0 {
		goto eM
	}
eN:
	if eP != 0 {
		goto eO
	}
	eQ = 8670457
eP:
	if b5 != 0 {
		goto eQ
	}
	if hH == 0 {
		goto eR
	}
	if eP == 0 {
		goto aU
	}
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(em)+4)))
	if uI&128 == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+176)) = 8574979
	m.StepsLeft = b - 1
	Fn15384(m, i, 8830158, j+176)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
W:
	if f == 0 {
		goto E
	}
	uL = *(*int32)(unsafe.Add(a, uint32(i)))
	eR = f
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if hJ&81920 != 0 {
		goto E
	}
	if hJ&3 == 0 {
		goto eT
	}
eU:
	mN = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	if mN != 0 {
		eR = mN
		goto eS
	}
E:
	uM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+27)))
	uN = uM | 256
	*(*uint16)(unsafe.Add(a, uint32(i)+27)) = uint16(uN)
	uO = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = uO + 1
	mO = 0
	cc = mO
	cd = mO
	aV = aT
	ce = eO
	cf = aU
	cg = 122
	goto p
aV:
	mI = 1
	hG = mB
	eO = 0
	hH = mI
	eP = mI
	goto V
aW:
	uq = 171
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(uq)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = hD | mH
	s = 1
	t = j
	goto b
eV:
	cc = ml
	cd = p
	aV = aT
	ce = r
	cf = aU
	cg = 168
	goto p
eW:
	mB = -1
	if D != 0 {
		goto eX
	}
	hD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if hD&128 == 0 {
		goto aX
	}
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(as)+201)))
	if ui != 0 {
		goto aY
	}
	nF = *(*int64)(unsafe.Add(a, uint32(as)+32))
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+26)))
	if uj&1 != 0 {
		goto eY
	}
	mD = 30
eZ:
	if int32(uint32(base.I32_wrap_i64(nF))>>(uint(mD)%32))&1 == 0 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(j)+224)) = q
	m.StepsLeft = b - 1
	Fn15322(m, 28, 8925838, j+224)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = 0
	ul = 118
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ul)
	s = 1
	t = j
	goto b
X:
	if b5|el != 0 {
		eD = el
		aU = en
		cY = cV
		goto Y
	}
	cW = 0
	eq = *(*int32)(unsafe.Add(a, uint32(b6)))
	if eq == cW {
		a5 = cW
		goto q
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(i)+27)))
	if ti&8 != 0 {
		goto e0
	}
	if base.B2i32(D == 0)|base.B2i32(hd == 129) != 0 {
		goto aZ
	}
	es = 0
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(es)+uint32(_consts[138]))))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(es+D))))
	if hg == lK {
		goto e2
	}
	to = int32(*(*uint8)(unsafe.Add(a, uint32(hg)+uint32(_consts[131]))))
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(lK)+uint32(_consts[131]))))
	if to != tp {
		goto aZ
	}
e3:
	es = es + 1
	goto e1
bF:
	f = dE
	p = dF
	i = dG
	q = dH
	j = dI
	ar = dJ
	D = dK
	aT = dL
	b5 = dM
	el = 0
	r = cu
	as = dN
	em = dO
	en = dP
	br = dQ
	b6 = dR
	cV = dS
	b7 = dT
	eo = dU
	ep = dV
	goto X
a0:
	if b4 == 0 {
		goto e4
	}
	te = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	lI = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	*(*int32)(unsafe.Add(a, uint32(ek))) = lI
	*(*int32)(unsafe.Add(a, uint32(ej))) = te
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+12)))
	if tf&72 != 0 {
		goto e5
	}
e6:
	th = *(*int32)(unsafe.Add(a, uint32(lI)+60))
	f = cU
	p = gY
	i = gZ
	q = g0
	j = g1
	ar = g2
	D = g3
	aT = b4
	b5 = g4
	el = g5
	r = g6
	as = g7
	em = g8
	en = th
	br = ej
	b6 = g9
	cV = ha
	b7 = ek
	eo = hb
	ep = hc
	goto X
bG:
	cU = dE
	gY = dF
	gZ = dG
	g0 = dH
	g1 = dI
	g2 = dJ
	g3 = dK
	b4 = dL
	g4 = dM
	g5 = 0
	g6 = cu
	g7 = dN
	g8 = dO
	lH = dP
	ej = dQ
	g9 = dR
	ha = dS
	ek = dT
	hb = dU
	hc = dV
	goto a0
e7:
	cU = ay
	gY = az
	gZ = aA
	g0 = aB
	g1 = aC
	g2 = aD
	g3 = aE
	b4 = aF
	g4 = aG
	g5 = aH
	g6 = aI
	g7 = aJ
	g8 = aK
	lH = aL
	ej = aM
	g9 = aN
	ha = aO
	ek = aP
	hb = aQ
	hc = aS
	goto a0
d:
	lG = a4 + 1
	td = *(*int32)(unsafe.Add(a, uint32(aR)))
	if lG < td {
		bx = ay
		cv = az
		bl = aA
		J = a3 + 48
		Z = aB
		bm = aC
		cw = aD
		aw = aE
		cx = aF
		bn = aG
		cy = aH
		cz = aI
		by = aJ
		cA = aK
		cB = aL
		cC = aM
		cD = aN
		cE = aO
		cF = aP
		cG = aQ
		cH = aR
		cI = lG
		cJ = aS
		goto bH
	}
	goto e7
s:
	eg = 0
	if U == eg {
		eh = eg
		goto a1
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if k8 == 0 {
		eh = eg
		goto a1
	}
	gI = U + 1
	k9 = k8
	la = eg
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(k9&255)+uint32(_consts[131]))))
	lb = sA + la
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	if lc != 0 {
		gI = gI + 1
		k9 = lc
		la = lb
		goto e8
	}
	eh = lb
a1:
	sB = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+34)))
	ld = eh & 255
	le = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(a2+eh&15)+64)))
	lg = le + lf*12
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(lg)+7)))
	if ld != sC {
		goto a2
	}
	sD = *(*int32)(unsafe.Add(a, uint32(lg)))
	gJ = U
	gK = sD
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	if gL == lh {
		goto fa
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+uint32(_consts[131]))))
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(lh)+uint32(_consts[131]))))
	if sE != sF {
		goto a2
	}
fb:
	li = 1
	gJ = gJ + li
	gK = gK + li
	goto e9
Z:
	if base.B2i32(aw == 0)|gC != 0 {
		ay = bx
		az = ea
		aA = bl
		a3 = J
		aB = Z
		aC = bm
		aD = cw
		aE = aw
		aF = eb
		aG = bn
		aH = ec
		aI = cz
		aJ = by
		aK = cA
		aL = cB
		aM = cC
		aN = cD
		aO = ed
		aP = cF
		aQ = cG
		aR = cH
		a4 = cI
		aS = cJ
		goto d
	}
	aa = bx
	ab = ea
	N = bl
	S = J
	ac = Z
	ad = bm
	ae = cw
	K = aw
	af = eb
	G = bn
	ag = ec
	ah = cz
	ai = by
	aj = cA
	O = cB
	ak = cC
	al = cD
	a1 = gf
	am = ed
	T = cF
	an = cG
	ao = cH
	ap = cI
	aq = cJ
	goto bJ
fc:
	ea = gz
	gC = gA
	eb = J
	ec = gB
	ed = k1
	goto Z
bI:
	rI = *(*int32)(unsafe.Add(a, uint32(J)+44))
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	gg = *(*int32)(unsafe.Add(a, uint32(rJ)+20))
	ko = *(*int32)(unsafe.Add(a, uint32(gg)))
	if ko <= 0 {
		goto fd
	}
	kp = 0
	C = cv
	dX = kp
	cK = kp
	bz = cx
	R = cy
	dY = ko
	cL = cE
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+272)) = gh
	dZ = gg + 8 + dX<<4
	rK = int32(*(*uint16)(unsafe.Add(a, uint32(dZ)+9)))
	kq = 3
	d0 = rK & kq
	kr = bm + 272
	if base.B2i32(d0 != 2)&(base.B2i32(kr == gh)|base.B2i32(d0 != kq)) != 0 {
		d9 = gh
		goto F
	}
	ks = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	bN = 1
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = ks + bN
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(d1-1))))
	ku = 0
	if base.B2i32(kt == ku)|base.B2i32(kt == 46) == ku {
		goto fg
	}
	if bn == 0 {
		goto a3
	}
	if bN == 1 {
		goto aa
	}
	gi = ks
	kv = bN
	d2 = bn
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if kw != 0 {
		goto fi
	}
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(rM)+uint32(_consts[131]))))
	kA = 0
	kB = rN
fj:
	if kA == kB {
		goto aa
	}
x:
	gr = 0
a4:
	if gr == 0 {
		cN = C
		cO = cK
		cP = bz
		cQ = R
		cR = dY
		cS = cL
		goto ab
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(bm)+272))
	if r1 == 0 {
		goto fk
	}
	if 0 < R {
		cN = C
		cO = cK
		cP = bz
		cQ = R
		cR = dY
		cS = cL
		goto ab
	}
	gz = C
	gA = cK
	gB = R
fl:
	*(*uint16)(unsafe.Add(a, uint32(bx)+32)) = uint16(dX)
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(dZ)+9)))
	sm = k0 | 64
	*(*uint16)(unsafe.Add(a, uint32(dZ)+9)) = uint16(sm)
	k1 = cL + 1
	if k0&128 != 0 {
		goto fc
	}
	sn = *(*int32)(unsafe.Add(a, uint32(gg)))
	cN = gz
	cO = gA
	cP = J
	cQ = gB
	cR = sn
	cS = k1
ab:
	k2 = dX + 1
	if k2 < cR {
		C = cN
		dX = k2
		cK = cO
		bz = cP
		R = cQ
		dY = cR
		cL = cS
		goto fe
	}
	ea = cN
	gC = cO
	eb = cP
	ec = cQ
	ed = cS
	goto Z
fd:
	ea = cv
	gC = 0
	eb = cx
	ec = cy
	ed = cE
	goto Z
F:
	gr = d9
	goto a4
fg:
	bN = bN + 1
	goto ff
a3:
	bO = 0
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(bO+d1))))
	kD = 0
	if base.B2i32(kC == kD)|base.B2i32(kC == 46) == kD {
		goto fn
	}
	kE = bO + 1
	if aw == 0 {
		goto a5
	}
	if bO == 0 {
		goto ac
	}
	gj = d1
	kF = kE
	d4 = aw
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	if kG != 0 {
		goto fp
	}
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(rQ)+uint32(_consts[131]))))
	kK = 0
	kL = rR
fq:
	if kK == kL {
		goto ac
	}
	goto x
aa:
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(bN+bn-1))))
	if rO == 0 {
		goto a3
	}
	goto x
fi:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(kw)+uint32(_consts[131]))))
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(rL)+uint32(_consts[131]))))
	if kx != ky {
		kA = kx
		kB = ky
		goto fj
	}
	d3 = 1
	kz = kv - d3
	if uint32(d3) < uint32(kz) {
		gi = gi + d3
		kv = kz
		d2 = d2 + d3
		goto fh
	}
	goto aa
fn:
	bO = bO + 1
	goto fm
a5:
	if Z == 0 {
		goto G
	}
	switch d0 - 2 {
	case 0:
		goto fr
	case 1:
		goto fs
	default:
		d9 = 1
		goto F
	}
ac:
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(bO+aw))))
	if rS == 0 {
		goto a5
	}
	goto x
fp:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+uint32(_consts[131]))))
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(rP)+uint32(_consts[131]))))
	if kH != kI {
		kK = kH
		kL = kI
		goto fq
	}
	d5 = 1
	kJ = kF - d5
	if uint32(d5) < uint32(kJ) {
		gj = gj + d5
		kF = kJ
		d4 = d4 + d5
		goto fo
	}
	goto ac
G:
	kR = 1
	if d0 != 3 {
		d9 = kR
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(kr))) = 1
	d9 = kR
	goto F
fs:
	d6 = 0
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(d6+Z))))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[139]))))
	if gn == kO {
		goto fu
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+uint32(_consts[131]))))
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+uint32(_consts[131]))))
	if rV == rW {
		goto a6
	}
	d7 = 0
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(d7+Z))))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+uint32(_consts[140]))))
	if gp == kP {
		goto fw
	}
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+uint32(_consts[131]))))
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+uint32(_consts[131]))))
	if rX == rY {
		goto a7
	}
	d8 = 0
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(d8+Z))))
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(d8)+uint32(_consts[141]))))
	if gq == kQ {
		goto fy
	}
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+uint32(_consts[131]))))
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+uint32(_consts[131]))))
	if rZ == r0 {
		goto a8
	}
	goto x
fr:
	gk = kE + d1
	gl = Z
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(gl))))
	if gm == kM {
		goto fA
	}
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+uint32(_consts[131]))))
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+uint32(_consts[131]))))
	if rT != rU {
		goto x
	}
fB:
	kN = 1
	gk = gk + kN
	gl = gl + kN
	goto fz
fA:
	if gm != 0 {
		goto fB
	}
	gr = 1
	goto a4
a6:
	d6 = d6 + 1
	goto ft
fu:
	if gn == 0 {
		goto G
	}
	goto a6
a7:
	d7 = d7 + 1
	goto fv
fw:
	if gp == 0 {
		goto G
	}
	goto a7
a8:
	d8 = d8 + 1
	goto fx
fy:
	if gq == 0 {
		goto G
	}
	goto a8
fk:
	if R <= 0 {
		goto ad
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+14)))
	if r2&8 == 0 {
		goto H
	}
	kS = *(*int32)(unsafe.Add(a, uint32(J)+40))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	if kT <= 0 {
		goto H
	}
	gs = 0
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(kS+4+gs<<2)))
	gt = Z
	gu = r3
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	if gv == kU {
		goto fE
	}
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+uint32(_consts[131]))))
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(kU)+uint32(_consts[131]))))
	if r5 != r6 {
		goto fF
	}
fG:
	kW = 1
	gt = gt + kW
	gu = gu + kW
	goto fD
k:
	kZ = 1
	gz = bA
	gA = kZ
	gB = bB + kZ
	goto fl
ad:
	bA = C
	bB = R
	goto k
fH:
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+32)))
	r9 = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	v = Fn15347(m, r9, 52)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	if v == 0 {
		goto ad
	}
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = ci
	*(*int64)(unsafe.Add(a, uint32(v))) = ci
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ci
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = kY
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = ci
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ci
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ci
	sb = 65535
	*(*uint16)(unsafe.Add(a, uint32(v)+34)) = uint16(sb)
	sc = 168
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(sc)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+32)) = uint16(r8)
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 2097152
	sd = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	se = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = se
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = sd
	if C == kY {
		goto fI
	}
	gx = *(*int32)(unsafe.Add(a, uint32(C)))
	si = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if si <= gx {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gx + 1
	gy = C + gx<<4
	*(*int32)(unsafe.Add(a, uint32(gy+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(gy+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(gy+8))) = v
	goto ad
H:
	gw = 0
	if C == gw {
		bA = gw
		bB = R
		goto k
	}
	m.StepsLeft = b - 1
	Fn15505(m, by, C)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	bA = gw
	bB = R
	goto k
fF:
	kX = gs + 1
	if kX != kT {
		gs = kX
		goto fC
	}
	goto H
fE:
	if gv != 0 {
		goto fG
	}
	if J == bz {
		goto H
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	if kV&16 == 0 {
		cN = C
		cO = cK
		cP = bz
		cQ = R
		cR = dY
		cS = cL
		goto ab
	}
	if kV&8 != 0 {
		goto fH
	}
	cM = 0
	if C == cM {
		bA = cM
		bB = cM
		goto k
	}
	m.StepsLeft = b - 1
	Fn15505(m, by, C)
	a = m.M
	b = m.StepsLeft
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	bA = cM
	bB = cM
	goto k
fI:
	sf = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	sg = Fn15860(m, sf, v)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	bA = sg
	bB = R
	goto k
fJ:
	sj = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	sk = Fn15929(m, sj, C, v)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	bA = sk
	bB = R
	goto k
ae:
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(N)+242)))
	if base.B2i32(gD == 0)|base.B2i32(uint32(sy) < 2) != 0 {
		bo = aa
		x = ab
		ax = N
		P = S
		U = ac
		bP = ad
		bQ = ae
		bR = K
		bp = af
		bS = G
		V = ag
		bT = ah
		bq = ai
		bU = aj
		bV = O
		bW = ak
		bX = al
		a2 = a1
		bC = am
		bY = T
		bZ = an
		b0 = ao
		b1 = ap
		b2 = aq
		goto s
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(N)+300))
	if k6 == 0 {
		bo = aa
		x = ab
		ax = N
		P = S
		U = ac
		bP = ad
		bQ = ae
		bR = K
		bp = af
		bS = G
		V = ag
		bT = ah
		bq = ai
		bU = aj
		bV = O
		bW = ak
		bX = al
		a2 = a1
		bC = am
		bY = T
		bZ = an
		b0 = ao
		b1 = ap
		b2 = aq
		goto s
	}
	ef = k6
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sz = *(*int32)(unsafe.Add(a, uint32(ef)))
	if T == sz {
		goto fL
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	if k7 != 0 {
		ef = k7
		goto fK
	}
	bo = aa
	x = ab
	ax = N
	P = S
	U = ac
	bP = ad
	bQ = ae
	bR = K
	bp = af
	bS = G
	V = ag
	bT = ah
	bq = ai
	bU = aj
	bV = O
	bW = ak
	bX = al
	a2 = a1
	bC = am
	bY = T
	bZ = an
	b0 = ao
	b1 = ap
	b2 = aq
	goto s
bK:
	gE = K
	gF = gD
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	if gG == k3 {
		goto fN
	}
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(gG)+uint32(_consts[131]))))
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(k3)+uint32(_consts[131]))))
	if sr != ss {
		ay = aa
		az = ab
		aA = N
		a3 = S
		aB = ac
		aC = ad
		aD = ae
		aE = K
		aF = af
		aG = G
		aH = ag
		aI = ah
		aJ = ai
		aK = aj
		aL = O
		aM = ak
		aN = al
		aO = am
		aP = T
		aQ = an
		aR = ao
		a4 = ap
		aS = aq
		goto d
	}
fO:
	k4 = 1
	gE = gE + k4
	gF = gF + k4
	goto fM
fN:
	if gG != 0 {
		goto fO
	}
	goto ae
bN:
	sw = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if sw != 1 {
		ay = aa
		az = ab
		aA = N
		a3 = S
		aB = ac
		aC = ad
		aD = ae
		aE = K
		aF = af
		aG = G
		aH = ag
		aI = ah
		aJ = ai
		aK = aj
		aL = O
		aM = ak
		aN = al
		aO = am
		aP = T
		aQ = an
		aR = ao
		a4 = ap
		aS = aq
		goto d
	}
	m.StepsLeft = b - 1
	sx = Fn16108(m, K, a1, G)
	a = m.M
	b = m.StepsLeft
	if sx == 0 {
		ay = aa
		az = ab
		aA = N
		a3 = S
		aB = ac
		aC = ad
		aD = ae
		aE = K
		aF = af
		aG = G
		aH = ag
		aI = ah
		aJ = ai
		aK = aj
		aL = O
		aM = ak
		aN = al
		aO = am
		aP = T
		aQ = an
		aR = ao
		a4 = ap
		aS = aq
		goto d
	}
	goto ae
bM:
	if gH != 0 {
		goto bO
	}
	goto ae
fL:
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	bo = aa
	x = ab
	ax = N
	P = S
	U = ac
	bP = ad
	bQ = ae
	bR = K
	bp = af
	bS = G
	V = ag
	bT = ah
	bq = ai
	bU = aj
	bV = O
	bW = ak
	bX = al
	a2 = a1
	bC = am
	bY = T
	bZ = an
	b0 = ao
	b1 = ap
	b2 = aq
	goto s
a9:
	if gX == 0 {
		goto fP
	}
	lD = gW
	lE = gX
	lF = bC
fQ:
	ay = bo
	az = lz
	aA = ax
	a3 = P
	aB = U
	aC = bP
	aD = bQ
	aE = bR
	aF = lD
	aG = bS
	aH = lE
	aI = bT
	aJ = bq
	aK = bU
	aL = bV
	aM = bW
	aN = bX
	aO = lF
	aP = bY
	aQ = bZ
	aR = b0
	a4 = b1
	aS = b2
	goto d
fR:
	if b3 < 0 {
		goto fS
	}
	if V <= 0 {
		goto af
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(P)+14)))
	if sK&8 == 0 {
		goto ag
	}
	lq = *(*int32)(unsafe.Add(a, uint32(P)+40))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	if lr <= 0 {
		goto ag
	}
	gP = 0
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sL = *(*int32)(unsafe.Add(a, uint32(lq+4+gP<<2)))
	gQ = U
	gR = sL
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(gQ))))
	if gS == ls {
		goto fV
	}
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+uint32(_consts[131]))))
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(ls)+uint32(_consts[131]))))
	if sN != sO {
		goto fW
	}
fX:
	lu = 1
	gQ = gQ + lu
	gR = gR + lu
	goto fU
ah:
	goto fR
a2:
	lj = 1
	lk = base.I32_extend16_s(sB)
	if lk <= lj {
		goto fY
	}
	ll = lk
fZ:
	ei = 0
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = le + ei*12
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(lm)+7)))
	if sG != ld {
		goto ba
	}
	sH = *(*int32)(unsafe.Add(a, uint32(lm)))
	gM = U
	gN = sH
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	if gO == ln {
		goto f2
	}
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+uint32(_consts[131]))))
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(ln)+uint32(_consts[131]))))
	if sI != sJ {
		goto ba
	}
f3:
	lo = 1
	gM = gM + lo
	gN = gN + lo
	goto f1
fa:
	if gL != 0 {
		goto fb
	}
	b3 = lf
	goto ah
fY:
	ll = lj
	goto fZ
f4:
	b3 = -1
	goto ah
ba:
	lp = ei + 1
	if lp != ll {
		ei = lp
		goto f0
	}
	goto f4
f2:
	if gO != 0 {
		goto f3
	}
	b3 = ei
	goto ah
fS:
	lz = x
	gW = bp
	gX = V
	goto a9
l:
	s4 = int32(*(*int16)(unsafe.Add(a, uint32(a2)+32)))
	if s4 == b3 {
		goto f5
	}
f6:
	lx = b3
f7:
	*(*uint16)(unsafe.Add(a, uint32(bo)+32)) = uint16(lx)
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+14)))
	if s6&64 != 0 {
		goto f8
	}
f9:
	lz = bD
	gW = P
	gX = bE + 1
	goto a9
af:
	bD = x
	bE = V
	goto l
ga:
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+32)))
	sR = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	w = Fn15347(m, sR, 52)
	a = m.M
	b = m.StepsLeft
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	if w == 0 {
		goto af
	}
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = cj
	*(*int64)(unsafe.Add(a, uint32(w))) = cj
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cj
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = lw
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = cj
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cj
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cj
	sT = 65535
	*(*uint16)(unsafe.Add(a, uint32(w)+34)) = uint16(sT)
	sU = 168
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(sU)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+32)) = uint16(sQ)
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 2097152
	sV = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	sW = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = sW
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = sV
	if x == lw {
		goto gb
	}
	gU = *(*int32)(unsafe.Add(a, uint32(x)))
	s0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if s0 <= gU {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gU + 1
	gV = x + gU<<4
	*(*int32)(unsafe.Add(a, uint32(gV+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(gV+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(gV+8))) = w
	goto af
ag:
	gT = 0
	if x == gT {
		bD = gT
		bE = V
		goto l
	}
	m.StepsLeft = b - 1
	Fn15505(m, bq, x)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	bD = gT
	bE = V
	goto l
fW:
	lv = gP + 1
	if lv != lr {
		gP = lv
		goto fT
	}
	goto ag
fV:
	if gS != 0 {
		goto fX
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	if lt&16 == 0 {
		ay = bo
		az = x
		aA = ax
		a3 = P
		aB = U
		aC = bP
		aD = bQ
		aE = bR
		aF = bp
		aG = bS
		aH = V
		aI = bT
		aJ = bq
		aK = bU
		aL = bV
		aM = bW
		aN = bX
		aO = bC
		aP = bY
		aQ = bZ
		aR = b0
		a4 = b1
		aS = b2
		goto d
	}
	if lt&8 != 0 {
		goto ga
	}
	cT = 0
	if x == cT {
		bD = cT
		bE = cT
		goto l
	}
	m.StepsLeft = b - 1
	Fn15505(m, bq, x)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	bD = cT
	bE = cT
	goto l
gb:
	sX = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	sY = Fn15860(m, sX, w)
	a = m.M
	b = m.StepsLeft
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	bD = sY
	bE = V
	goto l
gc:
	s1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	s2 = Fn15929(m, s1, x, w)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	bD = s2
	bE = V
	goto l
f5:
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+242)))
	if uint32(s5) < 2 {
		lx = 65535
		goto f7
	}
	goto f6
f8:
	s7 = *(*int32)(unsafe.Add(a, uint32(P)+44))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+20))
	ly = s9 + b3<<4 + 17
	ta = int32(*(*uint16)(unsafe.Add(a, uint32(ly))))
	tb = ta | 64
	*(*uint16)(unsafe.Add(a, uint32(ly))) = uint16(tb)
	goto f9
fP:
	tc = *(*int32)(unsafe.Add(a, uint32(a2)+28))
	lA = tc & 512
	if lA != 0 {
		goto gd
	}
	lB = P
ge:
	lC = 0
	lD = lB
	lE = lC
	lF = base.B2i32(int32(uint32(lA)>>9) == lC) + bC
	goto fQ
gd:
	lB = gW
	goto ge
e4:
	f = cU
	p = gY
	i = gZ
	q = g0
	j = g1
	ar = g2
	D = g3
	aT = 0
	b5 = g4
	el = g5
	r = g6
	as = g7
	em = g8
	en = lH
	br = ej
	b6 = g9
	cV = ha
	b7 = ek
	eo = hb
	ep = hc
	goto X
e5:
	tg = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = tg | 2097152
	goto e6
Y:
	mf = 0
	if base.B2i32(aT == mf)|(eD|base.B2i32(cY <= mf)) != 0 {
		eI = eD
		goto bb
	}
	eE = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if eE&40 != 0 {
		b9 = eE
		goto I
	}
	eF = 0
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(eF+q))))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+uint32(_consts[139]))))
	if hv == mg {
		goto gg
	}
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+uint32(_consts[131]))))
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(mg)+uint32(_consts[131]))))
	if tT == tU {
		goto bc
	}
	eG = 0
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(eG+q))))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+uint32(_consts[140]))))
	if hw == mh {
		goto gi
	}
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(hw)+uint32(_consts[131]))))
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(mh)+uint32(_consts[131]))))
	if tV == tW {
		goto bd
	}
	eH = 0
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(eH+q))))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[141]))))
	if hx == mi {
		goto gk
	}
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(hx)+uint32(_consts[131]))))
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(mi)+uint32(_consts[131]))))
	if tX != tY {
		b9 = eE
		goto I
	}
gl:
	eH = eH + 1
	goto gj
q:
	if D == 0 {
		n = a5
		goto h
	}
	ts = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ts&512 == 0 {
		n = a5
		goto h
	}
	lM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if lM == 0 {
		n = a5
		goto h
	}
	eu = 0
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+uint32(_consts[142]))))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(eu+D))))
	if hj == lN {
		goto gn
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+uint32(_consts[131]))))
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(lN)+uint32(_consts[131]))))
	if tw != tx {
		n = a5
		goto h
	}
gp:
	eu = eu + 1
	goto gm
ai:
	*(*int32)(unsafe.Add(a, uint32(br))) = hi
	a5 = eq
	goto q
e0:
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+25)))
	if tj&4 == 0 {
		a5 = cW
		goto q
	}
	if D == 0 {
		goto aj
	}
	tk = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = 0
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(er+D))))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(er+tk))))
	if he == lJ {
		goto gr
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(he)+uint32(_consts[131]))))
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(lJ)+uint32(_consts[131]))))
	if tl != tm {
		goto gs
	}
gt:
	er = er + 1
	goto gq
aj:
	hi = base.B2i32(hd != 129)
	goto ai
gs:
	hf = 0
	m.StepsLeft = b - 1
	tn = Fn16108(m, D, eq, hf)
	a = m.M
	b = m.StepsLeft
	if tn == hf {
		a5 = hf
		goto q
	}
	goto aj
gr:
	if he != 0 {
		goto gt
	}
	goto aj
aZ:
	if base.B2i32(D == 0)|base.B2i32(hd == 128) != 0 {
		a5 = cW
		goto q
	}
	et = 0
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(et)+uint32(_consts[143]))))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(et+D))))
	if hh == lL {
		goto gv
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(hh)+uint32(_consts[131]))))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(lL)+uint32(_consts[131]))))
	if tq == tr {
		goto be
	}
	a5 = cW
	goto q
e2:
	if hg != 0 {
		goto e3
	}
	hi = 1
	goto ai
be:
	et = et + 1
	goto gu
gv:
	if hh != 0 {
		goto be
	}
	hi = 0
	goto ai
h:
	hk = 0
	if n == hk {
		eD = hk
		aU = en
		cY = cV
		goto Y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(n)+60))
	ex = 0
	if q == ex {
		ey = ex
		goto bf
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if lR == 0 {
		ey = ex
		goto bf
	}
	hl = q + 1
	lS = lR
	lT = ex
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(lS&255)+uint32(_consts[131]))))
	lU = ty + lT
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(hl))))
	if lV != 0 {
		hl = hl + 1
		lS = lV
		lT = lU
		goto gw
	}
	ey = lU
bf:
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(n)+34)))
	lW = ey & 255
	lX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(n+ey&15)+64)))
	lZ = lX + lY*12
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(lZ)+7)))
	if lW != tA {
		goto bg
	}
	tB = *(*int32)(unsafe.Add(a, uint32(lZ)))
	hm = q
	hn = tB
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	l2 = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	if ho == l2 {
		goto gy
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+uint32(_consts[131]))))
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[131]))))
	if tC != tD {
		goto bg
	}
gz:
	l3 = 1
	hm = hm + l3
	hn = hn + l3
	goto gx
gn:
	if hj != 0 {
		goto gp
	}
	lO = 2
	*(*int32)(unsafe.Add(a, uint32(br))) = lO
	tt = *(*int32)(unsafe.Add(a, uint32(lM)+32))
	ev = *(*int32)(unsafe.Add(a, uint32(tt)+16))
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+242)))
	if uint32(tu) < uint32(lO) {
		n = ev
		goto h
	}
	lP = *(*int32)(unsafe.Add(a, uint32(i)+300))
	if lP == 0 {
		n = ev
		goto h
	}
	ew = lP
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tv = *(*int32)(unsafe.Add(a, uint32(ew)))
	if b7 == tv {
		goto gB
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	if lQ != 0 {
		ew = lQ
		goto gA
	}
	n = ev
	goto h
gB:
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	n = ev
	goto h
J:
	tS = int32(*(*int16)(unsafe.Add(a, uint32(n)+34)))
	if k < tS {
		goto eF
	}
	eD = hk
	aU = cX
	cY = cV + 1
	goto Y
gC:
	if b8 < 0 {
		goto gD
	}
	tQ = int32(*(*int16)(unsafe.Add(a, uint32(n)+32)))
	if b8 != tQ {
		k = b8
		goto J
	}
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+242)))
	if uint32(tR) <= 1 {
		goto gE
	}
	me = b8
gF:
	k = me
	goto J
ak:
	goto gC
bg:
	l4 = 1
	l5 = base.I32_extend16_s(tz)
	if l5 <= l4 {
		goto gG
	}
	l6 = l5
gH:
	ez = 0
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l7 = lX + ez*12
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+7)))
	if tE != lW {
		goto bh
	}
	tF = *(*int32)(unsafe.Add(a, uint32(l7)))
	hp = q
	hq = tF
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	if hr == l8 {
		goto gK
	}
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+uint32(_consts[131]))))
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+uint32(_consts[131]))))
	if tG != tH {
		goto bh
	}
gL:
	l9 = 1
	hp = hp + l9
	hq = hq + l9
	goto gJ
gy:
	if ho != 0 {
		goto gz
	}
	b8 = lY
	goto ak
gG:
	l6 = l4
	goto gH
gM:
	b8 = -1
	goto ak
bh:
	ma = ez + 1
	if ma != l6 {
		ez = ma
		goto gI
	}
	goto gM
gK:
	if hr != 0 {
		goto gL
	}
	b8 = ez
	goto ak
gD:
	eA = 0
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(eA+q))))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[139]))))
	if hs == mb {
		goto gO
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+uint32(_consts[131]))))
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(mb)+uint32(_consts[131]))))
	if tI == tJ {
		goto bi
	}
	eB = 0
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(eB+q))))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+uint32(_consts[140]))))
	if ht == mc {
		goto gQ
	}
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+uint32(_consts[131]))))
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(mc)+uint32(_consts[131]))))
	if tK == tL {
		goto bj
	}
	eC = 0
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(eC+q))))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+uint32(_consts[141]))))
	if hu == md {
		goto gS
	}
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+uint32(_consts[131]))))
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(md)+uint32(_consts[131]))))
	if tM != tN {
		goto bk
	}
gT:
	eC = eC + 1
	goto gR
bi:
	eA = eA + 1
	goto gN
bk:
	tP = int32(*(*int16)(unsafe.Add(a, uint32(n)+34)))
	k = tP
	goto J
al:
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+29)))
	if tO&2 == 0 {
		k = -1
		goto J
	}
	goto bk
gO:
	if hs == 0 {
		goto al
	}
	goto bi
bj:
	eB = eB + 1
	goto gP
gQ:
	if ht == 0 {
		goto al
	}
	goto bj
gS:
	if hu != 0 {
		goto gT
	}
	goto al
gE:
	me = -1
	goto gF
I:
	if D|base.B2i32(b9&128 == 0) != 0 {
		goto am
	}
	hy = *(*int32)(unsafe.Add(a, uint32(r)+8))
	mm = *(*int32)(unsafe.Add(a, uint32(hy)))
	if mm <= 0 {
		goto am
	}
	eJ = 0
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = hy + 8 + eJ<<4
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+9)))
	if t5&3 != 0 {
		goto K
	}
	eK = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	if eK == 0 {
		goto gV
	}
	if q == 0 {
		goto K
	}
	hA = eK
	hB = q
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(hA))))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	if hC == mn {
		goto gX
	}
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+uint32(_consts[131]))))
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(mn)+uint32(_consts[131]))))
	if t6 != t7 {
		goto K
	}
gY:
	mo = 1
	hA = hA + mo
	hB = hB + mo
	goto gW
bb:
	if eI != 0 {
		goto gZ
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	b9 = t4
	goto I
bc:
	eF = eF + 1
	goto gf
an:
	tZ = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(tZ)+29)))
	t1 = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+13)))
	mj = t1 & 16384
	if mj != 0 {
		goto g0
	}
	mk = t0 & 2
g1:
	if mk != 0 {
		b9 = eE
		goto I
	}
	if mj == 0 {
		goto g2
	}
g3:
	t3 = 68
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(t3)
	eI = cY
	goto bb
gg:
	if hv == 0 {
		goto an
	}
	goto bc
bd:
	eG = eG + 1
	goto gh
gi:
	if hw == 0 {
		goto an
	}
	goto bd
gk:
	if hx != 0 {
		goto gl
	}
	goto an
g0:
	mk = 0
	goto g1
g2:
	t2 = 65535
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(t2)
	goto g3
gZ:
	ml = 1
	if eI == ml {
		goto eV
	}
	hG = eI - 1
	eO = r
	hH = eo
	eP = 0
	goto V
am:
	mA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if mA != 0 {
		dE = f
		dF = p
		dG = i
		dH = q
		dI = j
		dJ = ar
		dK = D
		dL = aT
		dM = b5
		cu = mA
		dN = as
		dO = em
		dP = aU
		dQ = br
		dR = b6
		dS = cY
		dT = b7
		dU = eo
		dV = ep + 1
		goto bE
	}
	goto eW
K:
	mz = eJ + 1
	if mz != mm {
		eJ = mz
		goto gU
	}
	goto am
bl:
	cZ = *(*int32)(unsafe.Add(a, uint32(hz)))
	mp = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	mq = 0
	if base.B2i32(mp&16 == mq)|b9&1 == mq {
		goto g4
	}
	mr = 0
	if b9&16384 != 0 {
		goto g5
	}
	ms = mr
g6:
	if base.B2i32(mp&32768 == mr)|ms == 0 {
		goto g7
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if mt == 176 {
		goto g8
	}
	mu = mt
g9:
	mv = mu & 255
	if mv != 177 {
		goto ha
	}
	mw = cZ
hb:
	uc = *(*int32)(unsafe.Add(a, uint32(mw)+20))
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	if ud == 1 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn15384(m, i, 8729978, 0)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	s = 2
	t = j
	goto b
gV:
	if q == 0 {
		goto bl
	}
	goto K
gX:
	if hC != 0 {
		goto gY
	}
	goto bl
g4:
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = eK
	m.StepsLeft = b - 1
	Fn15384(m, i, 8507742, j+144)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	s = 2
	t = j
	goto b
g5:
	ms = base.B2i32(ar == r)
	goto g6
g7:
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = eK
	m.StepsLeft = b - 1
	Fn15384(m, i, 8506701, j+128)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	s = 2
	t = j
	goto b
bm:
	m.StepsLeft = b - 1
	Fn16109(m, i, hy, eJ, f, ep)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(i)+242)))
	if uint32(ug) < 2 {
		a6 = p
		a7 = r
		a8 = aU
		goto o
	}
	mx = *(*int32)(unsafe.Add(a, uint32(i)+300))
	if mx == 0 {
		a6 = p
		a7 = r
		a8 = aU
		goto o
	}
	eL = mx
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uh = *(*int32)(unsafe.Add(a, uint32(eL)))
	if f == uh {
		goto hd
	}
	my = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	if my != 0 {
		eL = my
		goto hc
	}
	a6 = p
	a7 = r
	a8 = aU
	goto o
g8:
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+2)))
	mu = ua
	goto g9
ha:
	if mv != 139 {
		goto bm
	}
	ub = *(*int32)(unsafe.Add(a, uint32(cZ)+20))
	mw = ub
	goto hb
hd:
	*(*int32)(unsafe.Add(a, uint32(eL))) = 0
	a6 = p
	a7 = r
	a8 = aU
	goto o
eX:
	mC = 0
	hG = mB
	eO = mC
	hH = mC
	eP = 1
	goto V
aX:
	if hD&67110912 != 0 {
		goto aV
	}
	mE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eM = 0
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(eM+mE))))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+uint32(_consts[144]))))
	if hE == mF {
		goto hf
	}
	um = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+uint32(_consts[131]))))
	un = int32(*(*uint8)(unsafe.Add(a, uint32(mF)+uint32(_consts[131]))))
	if um == un {
		goto bn
	}
	eN = 0
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(eN+mE))))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+uint32(_consts[145]))))
	if hF == mG {
		goto hh
	}
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+uint32(_consts[131]))))
	up = int32(*(*uint8)(unsafe.Add(a, uint32(mG)+uint32(_consts[131]))))
	if uo != up {
		goto aV
	}
hi:
	eN = eN + 1
	goto hg
eY:
	if nF&1342177281 == 1073741825 {
		goto aY
	}
	mD = 29
	goto eZ
bn:
	eM = eM + 1
	goto he
hf:
	if hE != 0 {
		goto bn
	}
	mH = 268435456
	goto aW
hh:
	if hF != 0 {
		goto hi
	}
	mH = 536870912
	goto aW
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = eS
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 8698232
	uP = 22700
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(uP)
	a6 = eS
	a7 = eO
	a8 = aU
	goto o
hj:
	*(*int32)(unsafe.Add(a, uint32(p))) = hI + 1
	hK = p + hI<<4
	*(*int32)(unsafe.Add(a, uint32(hK+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(hK+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(hK+8))) = y
	eS = p
	goto ao
eM:
	ur = *(*int32)(unsafe.Add(a, uint32(p)))
	if hG == ur {
		goto hk
	}
	m.StepsLeft = b - 1
	Fn15505(m, as, p)
	a = m.M
	b = m.StepsLeft
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	goto eN
hk:
	mJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if mJ&8388608 != 0 {
		goto hl
	}
	mK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if mK != 0 {
		goto hm
	}
hn:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	mL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if mL != 0 {
		goto ho
	}
hp:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
hq:
	uu = int32(*(*uint16)(unsafe.Add(a, uint32(f)+32)))
	uv = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	y = Fn15347(m, uv, 52)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	if y == 0 {
		eS = p
		goto ao
	}
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = ck
	*(*int64)(unsafe.Add(a, uint32(y))) = ck
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = ck
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = ck
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = ck
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 2097152
	ux = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = ux
	uy = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = uy
	uz = 65535
	*(*uint16)(unsafe.Add(a, uint32(y)+34)) = uint16(uz)
	uA = 168
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(uA)
	*(*uint16)(unsafe.Add(a, uint32(y)+32)) = uint16(uu)
	hI = *(*int32)(unsafe.Add(a, uint32(p)))
	uB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if hI < uB {
		goto hj
	}
	uC = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	uD = Fn15929(m, uC, p, y)
	a = m.M
	b = m.StepsLeft
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	eS = uD
	goto ao
hl:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = mJ & -8388609
	goto hq
hm:
	m.StepsLeft = b - 1
	Fn15328(m, as, mK)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	goto hn
ho:
	m.StepsLeft = b - 1
	Fn15328(m, as, mL)
	a = m.M
	b = m.StepsLeft
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	goto hp
eO:
	eQ = 8574979
	goto eP
eQ:
	*(*int32)(unsafe.Add(a, uint32(j)+220)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+216)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+212)) = b5
	*(*int32)(unsafe.Add(a, uint32(j)+208)) = eQ
	m.StepsLeft = b - 1
	Fn15384(m, i, 8504311, j+208)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	goto W
eR:
	*(*int32)(unsafe.Add(a, uint32(j)+200)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = eQ
	m.StepsLeft = b - 1
	Fn15384(m, i, 8504477, j+192)
	a = m.M
	b = m.StepsLeft
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	goto W
aU:
	*(*int32)(unsafe.Add(a, uint32(j)+164)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = eQ
	m.StepsLeft = b - 1
	Fn15384(m, i, 8509665, j+160)
	a = m.M
	b = m.StepsLeft
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	goto W
hr:
	if hJ&1073741824 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(uL)+68)) = mM
	goto E
eT:
	mM = *(*int32)(unsafe.Add(a, uint32(eR)+36))
	if 0 < mM {
		goto hr
	}
	goto eU
eG:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = n
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(k)
	hM = 1
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+242)))
	if uint32(hM) < uint32(uQ) {
		goto hs
	}
	mP = 0
	uR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+36))
	if k < mP {
		eY = k
		goto ap
	}
	uT = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uT&32 == 0 {
		eY = k
		goto ap
	}
	hN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if k == 0 {
		goto ht
	}
	mQ = k & 3
	eT = 0
	if 4 <= uint32(k) {
		goto hu
	}
	mT = eT
	mU = eT
hv:
	mV = mT
	hQ = mU*12 + hN + 10
	mW = mQ
hw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uY = int32(*(*uint16)(unsafe.Add(a, uint32(hQ))))
	mX = 1
	mY = int32(uint32(uY^-1)>>5)&mX + mV
	mZ = mW - mX
	if mZ != 0 {
		mV = mY
		hQ = hQ + 12
		mW = mZ
		goto hw
	}
	eX = mY
bo:
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(hN+k*12)+10)))
	if uZ&32 == 0 {
		goto hx
	}
	u0 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+36)))
	eY = u0 + (k - eX)
ap:
	u1 = 168
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(u1)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = uS + base.I32_extend16_s(eY)
	cc = hM
	cd = p
	aV = mP
	ce = r
	cf = cX
	cg = 176
	goto p
hs:
	cc = hM
	cd = p
	aV = 0
	ce = r
	cf = cX
	cg = 168
	goto p
ht:
	eX = 0
	goto bo
hu:
	mR = eT
	ca = hN + 46
	mS = eT
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uU = int32(*(*uint16)(unsafe.Add(a, uint32(ca-36))))
	eU = -1
	eV = 5
	eW = 1
	uV = int32(*(*uint16)(unsafe.Add(a, uint32(ca-24))))
	uW = int32(*(*uint16)(unsafe.Add(a, uint32(ca-12))))
	uX = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	hO = int32(uint32(uU^eU)>>(uint(eV)%32))&eW + mR + int32(uint32(uV^eU)>>(uint(eV)%32))&eW + int32(uint32(uW^eU)>>(uint(eV)%32))&eW + int32(uint32(uX^eU)>>(uint(eV)%32))&eW
	hP = mS + 4
	if k&2147483644 != hP {
		mR = hO
		ca = ca + 48
		mS = hP
		goto hy
	}
	if mQ == 0 {
		eX = hO
		goto bo
	}
	mT = hO
	mU = hP
	goto hv
hx:
	eY = eX
	goto ap
eH:
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(k)
	u3 = 168
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(u3)
	m0 = 1
	u4 = int32(*(*int16)(unsafe.Add(a, uint32(n)+34)))
	m1 = 0
	u5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if k < m1 {
		e4 = k
		goto aq
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if u6&32 == 0 {
		e4 = k
		goto aq
	}
	hR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if k == 0 {
		goto hz
	}
	m2 = k & 3
	eZ = 0
	if 4 <= uint32(k) {
		goto hA
	}
	m5 = eZ
	m6 = eZ
hB:
	m7 = m5
	hU = m6*12 + hR + 10
	m8 = m2
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vb = int32(*(*uint16)(unsafe.Add(a, uint32(hU))))
	m9 = 1
	na = int32(uint32(vb^-1)>>5)&m9 + m7
	nb = m8 - m9
	if nb != 0 {
		m7 = na
		hU = hU + 12
		m8 = nb
		goto hC
	}
	e3 = na
bp:
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(hR+k*12)+10)))
	if vc&32 == 0 {
		goto hD
	}
	vd = int32(*(*uint16)(unsafe.Add(a, uint32(n)+36)))
	e4 = vd + (k - e3)
aq:
	*(*int32)(unsafe.Add(a, uint32(br))) = base.I32_extend16_s(e4) + ((u4+m0)*hL + u5) + 1
	cc = m0
	cd = p
	aV = m1
	ce = r
	cf = cX
	cg = 176
	goto p
hz:
	e3 = 0
	goto bp
hA:
	m3 = eZ
	cb = hR + 46
	m4 = eZ
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(cb-36))))
	e0 = -1
	e1 = 5
	e2 = 1
	u8 = int32(*(*uint16)(unsafe.Add(a, uint32(cb-24))))
	u9 = int32(*(*uint16)(unsafe.Add(a, uint32(cb-12))))
	va = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	hS = int32(uint32(u7^e0)>>(uint(e1)%32))&e2 + m3 + int32(uint32(u8^e0)>>(uint(e1)%32))&e2 + int32(uint32(u9^e0)>>(uint(e1)%32))&e2 + int32(uint32(va^e0)>>(uint(e1)%32))&e2
	hT = m4 + 4
	if k&2147483644 != hT {
		m3 = hS
		cb = cb + 48
		m4 = hT
		goto hE
	}
	if m2 == 0 {
		e3 = hS
		goto bp
	}
	m5 = hS
	m6 = hT
	goto hB
hD:
	e4 = e3
	goto aq
eI:
	ve = 68
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ve)
	hX = 1
	goto aT
eJ:
	hW = -1
	goto eK
eL:
	vf = *(*int32)(unsafe.Add(a, uint32(i)+168))
	*(*int32)(unsafe.Add(a, uint32(i)+168)) = vf | hW
	hX = hV
	goto aT
eC:
	nc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if nc != 0 {
		goto hF
	}
hG:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	nd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if nd != 0 {
		goto hH
	}
hI:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	vk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = vk | 8388608
	goto eD
hF:
	m.StepsLeft = b - 1
	Fn15328(m, as, nc)
	a = m.M
	b = m.StepsLeft
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	goto hG
hH:
	m.StepsLeft = b - 1
	Fn15328(m, as, nd)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	goto hI
eE:
	hY = *(*int32)(unsafe.Add(a, uint32(b7)))
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(hY)+28)))
	if vl&96 == 0 {
		goto bq
	}
	vm = *(*int32)(unsafe.Add(a, uint32(hY)+4))
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(vm+e5*12)+10)))
	if vn&96 == 0 {
		goto bq
	}
	h4 = -1
	nG = int64(*(*int16)(unsafe.Add(a, uint32(hY)+34)))
	if 63 < nG {
		goto hJ
	}
	nH = h4<<(uint(nG)%64) ^ h4
hK:
	nI = nH
hL:
	vS = *(*int64)(unsafe.Add(a, uint32(aV)+24))
	*(*int64)(unsafe.Add(a, uint32(aV)+24)) = nI | vS
	goto aS
bq:
	ne = 63
	if uint32(ne) <= uint32(e5) {
		goto hM
	}
	nf = e5
hN:
	nI = int64(1) << (uint(base.I64_extend_i32_u(nf)) % 64)
	goto hL
hJ:
	nH = h4
	goto hK
hM:
	nf = ne
	goto hN
ey:
	vr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if vr <= 0 {
		goto g
	}
	hZ = 0
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 == 0 {
		goto y
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a6+8+hZ<<4)))
	ng = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	vs = *(*int32)(unsafe.Add(a, uint32(i)))
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+16))
	nh = -1
	h0 = vt + 12
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ni = nh + 1
	vu = *(*int32)(unsafe.Add(a, uint32(h0)))
	if vu != a8 {
		nh = ni
		h0 = h0 + 16
		goto hP
	}
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	if vv == 78 {
		nm = b6
		goto br
	}
	nj = *(*int32)(unsafe.Add(a, uint32(ng)))
	if nj <= 0 {
		goto y
	}
	vw = *(*int32)(unsafe.Add(a, uint32(e6)+28))
	e7 = ng + 16
	nk = nj
hQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vx = *(*int32)(unsafe.Add(a, uint32(e7+8)))
	if vw == vx {
		nm = e7
		goto br
	}
	nl = nk - 1
	if nl != 0 {
		e7 = e7 + 48
		nk = nl
		goto hQ
	}
y:
	nr = hZ + 1
	vE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if nr < vE {
		hZ = nr
		goto hO
	}
	goto g
br:
	e8 = *(*int32)(unsafe.Add(a, uint32(nm)))
	if e8 == 0 {
		goto y
	}
	vy = *(*int32)(unsafe.Add(a, uint32(e8)))
	nn = int32(*(*int16)(unsafe.Add(a, uint32(e6)+32)))
	if 0 <= nn {
		np = nn
		goto bs
	}
	no = int32(*(*int16)(unsafe.Add(a, uint32(e8)+32)))
	if 0 <= no {
		np = no
		goto bs
	}
	nq = 8821402
hR:
	m.StepsLeft = b - 1
	vB = Fn16110(m, i, vy, nq, ni)
	a = m.M
	b = m.StepsLeft
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	if vB != 2 {
		goto y
	}
	vD = 122
	*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(vD)
	goto y
bs:
	vz = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	vA = *(*int32)(unsafe.Add(a, uint32(vz+np*12)))
	nq = vA
	goto hR
aR:
	fa = *(*int32)(unsafe.Add(a, uint32(ny)))
	if fa == 0 {
		goto g
	}
	vK = *(*int32)(unsafe.Add(a, uint32(fa)))
	nz = int32(*(*int16)(unsafe.Add(a, uint32(f)+32)))
	if 0 <= nz {
		nB = nz
		goto bt
	}
	nA = int32(*(*int16)(unsafe.Add(a, uint32(fa)+32)))
	if 0 <= nA {
		nB = nA
		goto bt
	}
	nC = 8821402
hS:
	m.StepsLeft = b - 1
	vN = Fn16110(m, i, vK, nC, nu)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	if vN != 2 {
		goto g
	}
	vP = 122
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(vP)
	goto g
bt:
	vL = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	vM = *(*int32)(unsafe.Add(a, uint32(vL+nB*12)))
	nC = vM
	goto hS
}
func Fn17483(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	m.Wasi_snapshot_preview1.Proc_exit(m, l0)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
