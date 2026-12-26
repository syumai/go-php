package p12

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p6"
	"unsafe"
)

func Fn423(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cC, q, cD, e, g, cE, cF, cG, ah, cH, cI, cJ, cK, ai, cL, cM int32
	var cN, cO, cP, cQ, aj, cR, cS, cT, cU, cV, az, cW, cX, cY, cZ, aA int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, R int32
	var df, dg, aB, aC, dh, c, di, f, dj, dk, dl, S, dm, dn, aD, do int32
	var dp, dq, aE, j, dr, ds, dt, du, dv, ak, dw, dx, dy, dz, dA, aF int32
	var dB, dC, aG, dD, dE, aH, dF, dG, dH, dI, dJ, aI, dK, dL, aJ, dM int32
	var dN, aK, dO, dP, dQ, dR, aL, dS, dT, r, dU, aM, aN, dV, dW, aO int32
	var dX, dY, dZ, d0, d1, T, d2, d3, d4, d5, d6, d7, d8, d9, ea, aP int32
	var k, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, aQ, en, eo int32
	var ep, eq, er, es, et, eu, ev, aR, ew, ex, ey, ez, eA, eB, eC, eD int32
	var s, eE, aS, eF, eG, eH, eI, eJ, eK, eL, aT, U, eM, eN, eO, eP int32
	var aU, al, eQ, eR, eS, eT, eU, aV, V, eV, eW, eX, eY, aW, am, eZ int32
	var e0, e1, e2, e3, aX, an, e4, e5, e6, e7, e8, aY, W, e9, fa, fb int32
	var fc, aZ, ao, fd, fe, ff, fg, fh, a0, ap, fi, fj, fk, fl, fm, a1 int32
	var aq, fn, fo, fp, fq, a2, fr, fs, ft, a3, fu, fv, fw, a4, fx, t int32
	var a5, fy, fz, fA, ar, fB, a6, a7, fC, l, fD, X, fE, fF, fG, v int32
	var fH, fI, a8, a9, fJ, fK, fL, fM, ba, fN, fO, fP, i, Y, fQ, fR int32
	var fS, as, fT, bb, bc, fU, fV, fW, fX, fY, fZ, w, f0, f1, bd, f2 int32
	var d, f3, be, f4, f5, f6, h, f7, bf, f8, x, f9, ga, gb, gc, gd int32
	var bg, ge, y, gf, gg, gh, gi, gj, bh, bi, gk, z, gl, gm, gn, gp int32
	var gq, bj, gr, A, gs, gt, gu, gv, gw, bk, gx, B, gy, gz, gA, gB int32
	var gC, bl, gD, C, gE, gF, gG, gH, gI, bm, gJ, D, gK, gL, gM, gN int32
	var gO, bn, gP, E, gQ, gR, gS, gT, gU, bo, gV, F, gW, gX, gY, gZ int32
	var g0, bp, o, g1, bq, g2, g3, g4, g5, g6, g7, br, g8, G, g9, ha int32
	var bs, bt, hb, hc, hd, bu, he, hf, bv, hg, hh, hi, Z, hj, hk, H int32
	var hl, hm, bw, bx, hn, ho, hp, by, bz, hq, hr, bA, hs, ht, hu, aa int32
	var hv, hw, I, hx, hy, bB, bC, hz, hA, hB, bD, hC, hD, bE, hE, hF int32
	var hG, ab, hH, hI, J, hJ, hK, bF, bG, hL, hM, hN, bH, hO, hP, ac int32
	var hQ, hR, hS, at, hT, bI, hU, hV, hW, hX, hY, hZ, h0, ad, h1, h2 int32
	var K, h3, h4, bJ, bK, h5, h6, h7, bL, h8, h9, bM, ia, ib, ic, u int32
	var id, bN, ie, ig, ih, ii, bO, ij, ik, il, im, in, L, io, ip, bP int32
	var bQ, iq, ir, is, bR, it, iu, bS, iv, iw, ix, N, iy, bT, iz, iA int32
	var iB, iC, iD, O, iE, iF, bU, bV, iG, iH, iI, bW, iJ, iK, bX, iL int32
	var iM, iN, bY, ae, iO, iP, P, iQ, iR, bZ, b0, iS, iT, iU, b1, iV int32
	var iW, iX, n, af, iY, iZ, i0, au, i1, i2, i3, i4, av, i5, i6, i7 int32
	var b2, b3, i8, p, ag, i9, ja, jb, aw, jc, b4, b5, jd, je, jf, jg int32
	var b6, jh, ji, jj, b7, jk, jl, jm, b8, ax, jn, jo, Q, jp, ay, jq int32
	var jr, js, jt, ju, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, jv, ch, ci, cj, ck, cl, cm, cn, jw int64
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dw, dB, dF, dK, dO, dS, dX, d5, eg, el, ep, eu, ey, eC, eH, ga
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gg, gm, gt, gz, gF, gL, gR, gX, g4, hq, hO, hW, h8, ih, il, iB
	_, _ = iV, jr
	cC = m.G0
	q = cC - 336
	m.G0 = q
	*(*int32)(unsafe.Add(a, _consts[0])) = 159
	cD = m.G0
	e = cD - 368
	m.G0 = e
	g = e + 36
	base.MemoryFill(m, g, int32(0), int32(332))
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, 8557559, 11, 1)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cF
	m.StepsLeft = b - 1
	ah = Fn763(m, g)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+252)) = 19
	base.MemoryFill(m, g, int32(0), int32(332))
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	cJ = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, 8540619, 17, 1)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = 8762144
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cJ
	m.StepsLeft = b - 1
	ai = Fn763(m, g)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ah
	m.StepsLeft = b - 1
	Fn762(m, ai, 1, e+32)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+252)) = 20
	cN = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, g, int32(0), int32(332))
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	cP = m.T0[cO].(func(*base.Module, int32, int32, int32) int32)(m, 8464813, 8, 1)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = 8762224
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cP
	m.StepsLeft = b - 1
	aj = Fn763(m, g)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cN
	m.StepsLeft = b - 1
	Fn762(m, aj, 1, e+16)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+252)) = 21
	base.MemoryFill(m, g, int32(0), int32(332))
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	cU = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, 8557047, 12, 1)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = 8762496
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cU
	m.StepsLeft = b - 1
	az = Fn763(m, g)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = az
	*(*int32)(unsafe.Add(a, uint32(az)+252)) = 22
	base.MemoryFill(m, g, int32(0), int32(332))
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	cY = m.T0[cX].(func(*base.Module, int32, int32, int32) int32)(m, 8435983, 11, 1)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = 8762640
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cY
	m.StepsLeft = b - 1
	aA = Fn763(m, g)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+252)) = 23
	base.MemoryFill(m, g, int32(0), int32(332))
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	c2 = m.T0[c1].(func(*base.Module, int32, int32, int32) int32)(m, 8557251, 9, 1)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = 8762944
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c2
	m.StepsLeft = b - 1
	c4 = Fn763(m, g)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = c4
	base.MemoryFill(m, g, int32(0), int32(332))
	c6 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	c7 = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, 8558888, 10, 1)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = 8763024
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c7
	m.StepsLeft = b - 1
	c9 = Fn763(m, g)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = c9
	db = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, g, int32(0), int32(332))
	dc = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	dd = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, 8464376, 16, 1)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = 8763104
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = dd
	m.StepsLeft = b - 1
	R = Fn760(m, g, 0, 536870944)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	m.StepsLeft = b - 1
	Fn762(m, R, 1, e)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = R
	*(*int32)(unsafe.Add(a, uint32(R)+252)) = 24
	aB = 12620564
	*(*int32)(unsafe.Add(a, uint32(R)+240)) = aB
	base.MemoryCopy(m, aB, int32(10388308), int32(104))
	*(*int32)(unsafe.Add(a, _consts[10])) = 25
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = aC
	m.G0 = e + 368
	dh = m.G0
	c = dh - 672
	m.G0 = c
	di = *(*int32)(unsafe.Add(a, _consts[8]))
	f = c + 340
	base.MemoryFill(m, f, aC, int32(332))
	dj = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	dk = m.T0[dj].(func(*base.Module, int32, int32, int32) int32)(m, 8557103, 9, 1)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = 8770272
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = dk
	m.StepsLeft = b - 1
	S = Fn763(m, f)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = di
	m.StepsLeft = b - 1
	Fn762(m, S, 1, c+160)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = S
	*(*int32)(unsafe.Add(a, uint32(S)+252)) = 225
	base.MemoryCopy(m, int32(12621704), int32(10388308), int32(104))
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = aD
	base.MemoryFill(m, f, aD, int32(332))
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	dp = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, 8486643, 9, 1)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = 8770608
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = dp
	aE = 0
	m.StepsLeft = b - 1
	j = Fn760(m, f, aE, aE)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = S
	m.StepsLeft = b - 1
	Fn762(m, j, 1, c+144)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = ca
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 6
	dt = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = dt
	du = *(*int32)(unsafe.Add(a, _consts[15]))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = ca
	ak = c + 320
	m.StepsLeft = b - 1
	dw = Fn771(m, j, dv, ak, 2, 0, c+136)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	cb = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 6
	dy = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = dy
	dz = *(*int32)(unsafe.Add(a, _consts[15]))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = cb
	aF = c + 296
	m.StepsLeft = b - 1
	dB = Fn771(m, j, dA, aF, 4, 0, c+128)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 4
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = aG
	dD = *(*int32)(unsafe.Add(a, _consts[15]))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = cc
	aH = c + 272
	m.StepsLeft = b - 1
	dF = Fn771(m, j, dE, aH, 2, aG, c+120)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 6
	dH = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = dH
	cd = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = cd
	dI = *(*int32)(unsafe.Add(a, _consts[15]))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = cd
	aI = c + 248
	m.StepsLeft = b - 1
	dK = Fn771(m, j, dJ, aI, 2, 0, c+112)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 4
	ce = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = ce
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = aJ
	dM = *(*int32)(unsafe.Add(a, _consts[15]))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = ce
	aK = c + 224
	m.StepsLeft = b - 1
	dO = Fn771(m, j, dN, aK, 2, aJ, c+104)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	cf = 549755813888
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 10397548
	dQ = *(*int32)(unsafe.Add(a, _consts[15]))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+124))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = cf
	aL = c + 200
	m.StepsLeft = b - 1
	dS = Fn771(m, j, dR, aL, 4, 0, c+96)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 1
	m.StepsLeft = b - 1
	r = Fn4928(m, 32)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(r))) = 644245094401
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+25)) = uint8(aM)
	cg = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = cg
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*uint8)(unsafe.Add(a, uint32(r)+24)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = r
	dV = *(*int32)(unsafe.Add(a, _consts[15]))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+104))
	jv = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = jv
	aO = c + 176
	m.StepsLeft = b - 1
	dX = Fn771(m, j, dW, aO, 4, aM, c+88)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+252)) = 226
	*(*int32)(unsafe.Add(a, uint32(j)+240)) = 12621704
	base.MemoryFill(m, f, int32(0), int32(332))
	dZ = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	d0 = m.T0[dZ].(func(*base.Module, int32, int32, int32) int32)(m, 8485727, 14, 1)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = 8771088
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d0
	m.StepsLeft = b - 1
	T = Fn760(m, f, j, 0)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	ch = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	d3 = *(*int32)(unsafe.Add(a, _consts[15]))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ch
	m.StepsLeft = b - 1
	d5 = Fn771(m, T, d4, ak, 2, 0, c+80)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = T
	*(*int32)(unsafe.Add(a, uint32(T)+252)) = 226
	*(*int32)(unsafe.Add(a, uint32(T)+240)) = 12621704
	d7 = *(*int32)(unsafe.Add(a, _consts[12]))
	base.MemoryFill(m, f, int32(0), int32(332))
	d8 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, 8467279, 5, 1)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = 8771296
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d9
	aP = 0
	m.StepsLeft = b - 1
	k = Fn760(m, f, aP, aP)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d7
	m.StepsLeft = b - 1
	Fn762(m, k, 1, c - -64)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = ci
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 6
	ed = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = ed
	ee = *(*int32)(unsafe.Add(a, _consts[15]))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ci
	m.StepsLeft = b - 1
	eg = Fn771(m, k, ef, ak, 2, 0, c+56)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cj = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = cj
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 6
	ei = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ei
	ej = *(*int32)(unsafe.Add(a, _consts[15]))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cj
	m.StepsLeft = b - 1
	el = Fn771(m, k, ek, aF, 4, 0, c+48)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 4
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = aQ
	en = *(*int32)(unsafe.Add(a, _consts[15]))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ck
	m.StepsLeft = b - 1
	ep = Fn771(m, k, eo, aH, 2, aQ, c+40)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 6
	er = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = er
	cl = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = cl
	es = *(*int32)(unsafe.Add(a, _consts[15]))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cl
	m.StepsLeft = b - 1
	eu = Fn771(m, k, et, aI, 2, 0, c+32)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = aR
	cm = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = cm
	ew = *(*int32)(unsafe.Add(a, _consts[15]))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cm
	m.StepsLeft = b - 1
	ey = Fn771(m, k, ex, aK, 2, aR, c+24)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	cn = 549755813888
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 10397548
	eA = *(*int32)(unsafe.Add(a, _consts[15]))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+124))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cn
	m.StepsLeft = b - 1
	eC = Fn771(m, k, eB, aL, 4, 0, c+16)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 1
	m.StepsLeft = b - 1
	s = Fn4928(m, 32)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(s))) = 644245094401
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+25)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = cg
	*(*uint8)(unsafe.Add(a, uint32(s)+24)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = s
	eF = *(*int32)(unsafe.Add(a, _consts[15]))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+104))
	jw = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = jw
	m.StepsLeft = b - 1
	eH = Fn771(m, k, eG, aO, 4, aS, c+8)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = k
	*(*int32)(unsafe.Add(a, uint32(k)+252)) = 226
	*(*int32)(unsafe.Add(a, uint32(k)+240)) = 12621704
	base.MemoryFill(m, f, int32(0), int32(332))
	eJ = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	eK = m.T0[eJ].(func(*base.Module, int32, int32, int32) int32)(m, 8466716, 12, 1)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = eK
	m.StepsLeft = b - 1
	U = Fn760(m, f, k, aT)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = U
	*(*int32)(unsafe.Add(a, uint32(U)+252)) = 226
	*(*int32)(unsafe.Add(a, uint32(U)+240)) = 12621704
	base.MemoryFill(m, f, int32(0), int32(332))
	eN = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	eO = m.T0[eN].(func(*base.Module, int32, int32, int32) int32)(m, 8466664, 10, 1)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = eO
	m.StepsLeft = b - 1
	al = Fn760(m, f, U, aU)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = al
	*(*int32)(unsafe.Add(a, uint32(al)+252)) = 226
	*(*int32)(unsafe.Add(a, uint32(al)+240)) = 12621704
	eR = *(*int32)(unsafe.Add(a, _consts[20]))
	base.MemoryFill(m, f, int32(0), int32(332))
	eS = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	eT = m.T0[eS].(func(*base.Module, int32, int32, int32) int32)(m, 8466675, 9, 1)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = eT
	m.StepsLeft = b - 1
	V = Fn760(m, f, eR, aV)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = V
	*(*int32)(unsafe.Add(a, uint32(V)+252)) = 226
	*(*int32)(unsafe.Add(a, uint32(V)+240)) = 12621704
	base.MemoryFill(m, f, int32(0), int32(332))
	eW = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	eX = m.T0[eW].(func(*base.Module, int32, int32, int32) int32)(m, 8466454, 18, 1)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = eX
	m.StepsLeft = b - 1
	am = Fn760(m, f, V, aW)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = am
	*(*int32)(unsafe.Add(a, uint32(am)+252)) = 226
	*(*int32)(unsafe.Add(a, uint32(am)+240)) = 12621704
	e0 = *(*int32)(unsafe.Add(a, _consts[20]))
	base.MemoryFill(m, f, int32(0), int32(332))
	e1 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	e2 = m.T0[e1].(func(*base.Module, int32, int32, int32) int32)(m, 8466643, 10, 1)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = e2
	m.StepsLeft = b - 1
	an = Fn760(m, f, e0, aX)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = an
	*(*int32)(unsafe.Add(a, uint32(an)+252)) = 226
	*(*int32)(unsafe.Add(a, uint32(an)+240)) = 12621704
	e5 = *(*int32)(unsafe.Add(a, _consts[20]))
	base.MemoryFill(m, f, int32(0), int32(332))
	e6 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	e7 = m.T0[e6].(func(*base.Module, int32, int32, int32) int32)(m, 8466744, 15, 1)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = e7
	m.StepsLeft = b - 1
	W = Fn760(m, f, e5, aY)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = W
	*(*int32)(unsafe.Add(a, uint32(W)+252)) = 226
	*(*int32)(unsafe.Add(a, uint32(W)+240)) = 12621704
	base.MemoryFill(m, f, int32(0), int32(332))
	fa = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	fb = m.T0[fa].(func(*base.Module, int32, int32, int32) int32)(m, 8466500, 19, 1)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = fb
	m.StepsLeft = b - 1
	ao = Fn760(m, f, W, aZ)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+252)) = 226
	*(*int32)(unsafe.Add(a, uint32(ao)+240)) = 12621704
	fe = *(*int32)(unsafe.Add(a, _consts[20]))
	base.MemoryFill(m, f, int32(0), int32(332))
	ff = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	fg = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, 8466623, 19, 1)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = fg
	m.StepsLeft = b - 1
	ap = Fn760(m, f, fe, a0)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+252)) = 226
	*(*int32)(unsafe.Add(a, uint32(ap)+240)) = 12621704
	fj = *(*int32)(unsafe.Add(a, _consts[18]))
	base.MemoryFill(m, f, int32(0), int32(332))
	fk = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	fl = m.T0[fk].(func(*base.Module, int32, int32, int32) int32)(m, 8485561, 25, 1)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = fl
	m.StepsLeft = b - 1
	aq = Fn760(m, f, fj, a1)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+252)) = 226
	*(*int32)(unsafe.Add(a, uint32(aq)+240)) = 12621704
	base.MemoryFill(m, int32(12621836), int32(0), int32(332))
	fo = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	fp = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, 8419916, 10, 1)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 10388308
	*(*int32)(unsafe.Add(a, _consts[31])) = fp
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = a2
	base.MemoryFill(m, int32(12622168), a2, int32(332))
	fr = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	fs = m.T0[fr].(func(*base.Module, int32, int32, int32) int32)(m, 8419903, 12, 1)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 10388308
	*(*int32)(unsafe.Add(a, _consts[34])) = fs
	a3 = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = a3
	m.G0 = c + 672
	base.MemoryFill(m, int32(12620200), a3, int32(332))
	fu = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	fv = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, 8470605, 18, 1)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = fv
	*(*int32)(unsafe.Add(a, _consts[37])) = 8762004
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = a4
	fx = m.G0
	t = fx - 336
	m.G0 = t
	a5 = t + 4
	base.MemoryFill(m, a5, a4, int32(332))
	fy = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	fz = m.T0[fy].(func(*base.Module, int32, int32, int32) int32)(m, 8544039, 7, 1)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+324)) = 8763376
	*(*int32)(unsafe.Add(a, uint32(t)+244)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = fz
	m.StepsLeft = b - 1
	ar = Fn760(m, a5, 0, 536879136)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+252)) = 74
	a6 = 12620880
	*(*int32)(unsafe.Add(a, uint32(ar)+240)) = a6
	base.MemoryCopy(m, a6, int32(10388308), int32(104))
	*(*int32)(unsafe.Add(a, _consts[40])) = 75
	*(*int32)(unsafe.Add(a, _consts[41])) = 76
	*(*int32)(unsafe.Add(a, _consts[42])) = 77
	*(*int32)(unsafe.Add(a, _consts[43])) = 78
	*(*int32)(unsafe.Add(a, _consts[44])) = 79
	*(*int32)(unsafe.Add(a, _consts[45])) = 80
	*(*int32)(unsafe.Add(a, _consts[46])) = 81
	*(*int32)(unsafe.Add(a, _consts[47])) = 82
	a7 = 336
	m.G0 = t + a7
	fC = m.G0
	l = fC - a7
	m.G0 = l
	fD = *(*int32)(unsafe.Add(a, _consts[4]))
	X = l + 4
	base.MemoryFill(m, X, int32(0), int32(332))
	fE = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	fF = m.T0[fE].(func(*base.Module, int32, int32, int32) int32)(m, 8465200, 9, 1)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+324)) = 8763824
	*(*int32)(unsafe.Add(a, uint32(l)+244)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = fF
	m.StepsLeft = b - 1
	v = Fn760(m, X, 0, 536879136)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fD
	m.StepsLeft = b - 1
	Fn762(m, v, 1, l)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = v
	*(*int32)(unsafe.Add(a, uint32(v)+256)) = 89
	*(*int32)(unsafe.Add(a, uint32(v)+252)) = 90
	a8 = 12620992
	*(*int32)(unsafe.Add(a, uint32(v)+240)) = a8
	base.MemoryCopy(m, a8, int32(10388308), int32(104))
	*(*int32)(unsafe.Add(a, _consts[49])) = 91
	*(*int32)(unsafe.Add(a, _consts[50])) = 92
	*(*int32)(unsafe.Add(a, _consts[51])) = 93
	*(*int32)(unsafe.Add(a, _consts[52])) = 94
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = a9
	fJ = *(*int32)(unsafe.Add(a, _consts[18]))
	base.MemoryFill(m, X, a9, int32(332))
	fK = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	fL = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, 8485702, 24, 1)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(l)+324)) = ba
	*(*int32)(unsafe.Add(a, uint32(l)+244)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = fL
	m.StepsLeft = b - 1
	fN = Fn760(m, X, fJ, ba)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = fN
	m.G0 = l + 336
	fP = m.G0
	i = fP - 352
	m.G0 = i
	Y = i + 20
	base.MemoryFill(m, Y, int32(0), int32(332))
	fQ = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	fR = m.T0[fQ].(func(*base.Module, int32, int32, int32) int32)(m, 8567624, 13, 1)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+340)) = 10397600
	*(*int32)(unsafe.Add(a, uint32(i)+260)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = fR
	m.StepsLeft = b - 1
	as = Fn760(m, Y, 0, 536879136)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = as
	*(*int32)(unsafe.Add(a, uint32(as)+252)) = 2770
	bb = 12715140
	*(*int32)(unsafe.Add(a, uint32(as)+240)) = bb
	base.MemoryCopy(m, bb, int32(10388308), int32(104))
	*(*int32)(unsafe.Add(a, _consts[56])) = 2771
	*(*int32)(unsafe.Add(a, _consts[57])) = 2772
	*(*int32)(unsafe.Add(a, _consts[58])) = 8
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = bc
	fU = *(*int32)(unsafe.Add(a, _consts[6]))
	fV = *(*int32)(unsafe.Add(a, _consts[7]))
	fW = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Y, bc, int32(332))
	fX = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	fY = m.T0[fX].(func(*base.Module, int32, int32, int32) int32)(m, 8480730, 7, 1)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+340)) = 10397792
	*(*int32)(unsafe.Add(a, uint32(i)+260)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = fY
	m.StepsLeft = b - 1
	w = Fn760(m, Y, 0, 536879136)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = fW
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = fV
	*(*int32)(unsafe.Add(a, uint32(i))) = fU
	m.StepsLeft = b - 1
	Fn762(m, w, 3, i)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = w
	*(*int32)(unsafe.Add(a, uint32(w)+256)) = 2773
	*(*int32)(unsafe.Add(a, uint32(w)+252)) = 2774
	bd = 12715248
	*(*int32)(unsafe.Add(a, uint32(w)+240)) = bd
	base.MemoryCopy(m, bd, int32(10388308), int32(100))
	*(*int32)(unsafe.Add(a, _consts[61])) = 2775
	*(*int32)(unsafe.Add(a, _consts[62])) = 2776
	*(*int32)(unsafe.Add(a, _consts[63])) = 2777
	*(*int32)(unsafe.Add(a, _consts[64])) = 2778
	*(*int32)(unsafe.Add(a, _consts[65])) = 2779
	*(*int32)(unsafe.Add(a, _consts[66])) = 2780
	*(*int32)(unsafe.Add(a, _consts[67])) = 2781
	*(*int32)(unsafe.Add(a, _consts[68])) = 48
	*(*int32)(unsafe.Add(a, _consts[69])) = 2782
	*(*int32)(unsafe.Add(a, _consts[70])) = 2783
	m.G0 = i + 352
	f2 = m.G0
	d = f2 - 688
	m.G0 = d
	m.StepsLeft = b - 1
	Fn4504(m, 12621112, 8, 112, 1)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	be = d + 356
	base.MemoryFill(m, be, int32(0), int32(332))
	f4 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	f5 = m.T0[f4].(func(*base.Module, int32, int32, int32) int32)(m, 8539056, 9, 1)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = 8764336
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = f5
	m.StepsLeft = b - 1
	h = Fn760(m, be, 0, 32)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = 4
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = bf
	f8 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	x = m.T0[f8].(func(*base.Module, int32, int32, int32) int32)(m, 8626346, 12, bf)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	co = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = co
	*(*int64)(unsafe.Add(a, uint32(d)+312)) = co
	m.StepsLeft = b - 1
	ga = Fn782(m, h, x, d+336, 1, 0, d+104)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if gc&64 != 0 {
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(x)))
	bg = gd - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn10608(m, x)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 2
	ge = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	y = m.T0[ge].(func(*base.Module, int32, int32, int32) int32)(m, 8633438, 15, 1)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	cp = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = cp
	*(*int64)(unsafe.Add(a, uint32(d)+304)) = cp
	m.StepsLeft = b - 1
	gg = Fn782(m, h, y, d+320, 1, 0, d+96)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if gi&64 != 0 {
		goto c
	}
	gj = *(*int32)(unsafe.Add(a, uint32(y)))
	bh = gj - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10608(m, y)
	a = m.M
	b = m.StepsLeft
c:
	bi = 4
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = bi
	gk = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	z = m.T0[gk].(func(*base.Module, int32, int32, int32) int32)(m, 8645098, 13, 1)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	cq = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = cq
	*(*int64)(unsafe.Add(a, uint32(d)+280)) = cq
	m.StepsLeft = b - 1
	gm = Fn782(m, h, z, d+288, 1, 0, d+88)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if gp&64 != 0 {
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = gq - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10608(m, z)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = 8
	gr = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	A = m.T0[gr].(func(*base.Module, int32, int32, int32) int32)(m, 8614488, 15, 1)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	cr = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = cr
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = cr
	m.StepsLeft = b - 1
	gt = Fn782(m, h, A, d+264, 1, 0, d+80)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if gv&64 != 0 {
		goto e
	}
	gw = *(*int32)(unsafe.Add(a, uint32(A)))
	bk = gw - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bk
	if bk != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn10608(m, A)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 16
	gx = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	B = m.T0[gx].(func(*base.Module, int32, int32, int32) int32)(m, 8617812, 21, 1)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	cs = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cs
	*(*int64)(unsafe.Add(a, uint32(d)+232)) = cs
	m.StepsLeft = b - 1
	gz = Fn782(m, h, B, d+240, 1, 0, d+72)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if gB&64 != 0 {
		goto f
	}
	gC = *(*int32)(unsafe.Add(a, uint32(B)))
	bl = gC - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn10608(m, B)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = 32
	gD = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	C = m.T0[gD].(func(*base.Module, int32, int32, int32) int32)(m, 8630297, 16, 1)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	ct = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ct
	*(*int64)(unsafe.Add(a, uint32(d)+208)) = ct
	m.StepsLeft = b - 1
	gF = Fn782(m, h, C, d+216, 1, 0, d - -64)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if gH&64 != 0 {
		goto g
	}
	gI = *(*int32)(unsafe.Add(a, uint32(C)))
	bm = gI - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn10608(m, C)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 64
	gJ = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	D = m.T0[gJ].(func(*base.Module, int32, int32, int32) int32)(m, 8617796, 15, 1)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	cu = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cu
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = cu
	m.StepsLeft = b - 1
	gL = Fn782(m, h, D, d+192, 1, 0, d+56)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if gN&64 != 0 {
		goto h
	}
	gO = *(*int32)(unsafe.Add(a, uint32(D)))
	bn = gO - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn10608(m, D)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = 127
	gP = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	E = m.T0[gP].(func(*base.Module, int32, int32, int32) int32)(m, 8635825, 10, 1)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	cv = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cv
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = cv
	m.StepsLeft = b - 1
	gR = Fn782(m, h, E, d+168, 1, 0, d+48)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if gT&64 != 0 {
		goto i
	}
	gU = *(*int32)(unsafe.Add(a, uint32(E)))
	bo = gU - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn10608(m, E)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 128
	gV = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	F = m.T0[gV].(func(*base.Module, int32, int32, int32) int32)(m, 8643659, 13, 1)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	cw = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cw
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = cw
	m.StepsLeft = b - 1
	gX = Fn782(m, h, F, d+144, 1, 0, d+40)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if gZ&64 != 0 {
		goto j
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(F)))
	bp = g0 - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10608(m, F)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 0
	m.StepsLeft = b - 1
	o = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(o))) = 644245094401
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+21)) = uint8(bq)
	g2 = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint8)(unsafe.Add(a, uint32(o)+20)) = uint8(g2)
	g3 = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = g3
	cx = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = cx
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cx
	m.StepsLeft = b - 1
	g4 = Fn771(m, h, o, d+120, 1, bq, d+32)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if g6&64 != 0 {
		goto k
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(o)))
	br = g7 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10608(m, o)
	a = m.M
	b = m.StepsLeft
k:
	g8 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	G = m.T0[g8].(func(*base.Module, int32, int32, int32) int32)(m, 8539056, 9, 1)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bs = 0
	m.StepsLeft = b - 1
	bt = Fn249(m, h+304, G, 1, base.B2i32(ha != 2), bs, bs)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if hc&64 != 0 {
		goto l
	}
	hd = *(*int32)(unsafe.Add(a, uint32(G)))
	bu = hd - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn10608(m, G)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(bt)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(bt)+40)) = 1
	*(*int32)(unsafe.Add(a, _consts[73])) = h
	m.StepsLeft = b - 1
	he = Fn251(m, h)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(he)+8)) = 113
	bv = d + 356
	base.MemoryFill(m, bv, int32(0), int32(332))
	hg = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	hh = m.T0[hg].(func(*base.Module, int32, int32, int32) int32)(m, 8560939, 20, 1)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = 8764432
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = hh
	m.StepsLeft = b - 1
	Z = Fn760(m, bv, 0, 32)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	H = m.T0[hk].(func(*base.Module, int32, int32, int32) int32)(m, 8539056, 9, 1)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bw = 0
	m.StepsLeft = b - 1
	bx = Fn249(m, Z+304, H, 1, base.B2i32(hm != 2), bw, bw)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if ho&64 != 0 {
		goto m
	}
	hp = *(*int32)(unsafe.Add(a, uint32(H)))
	by = hp - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = by
	if by != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10608(m, H)
	a = m.M
	b = m.StepsLeft
m:
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(bx)+48)) = bz
	*(*int32)(unsafe.Add(a, uint32(bx)+40)) = bz
	*(*int32)(unsafe.Add(a, _consts[74])) = Z
	m.StepsLeft = b - 1
	hq = Fn251(m, Z)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	bA = d + 356
	base.MemoryFill(m, bA, int32(0), int32(332))
	hs = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	ht = m.T0[hs].(func(*base.Module, int32, int32, int32) int32)(m, 8451176, 22, 1)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = 8764512
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = ht
	m.StepsLeft = b - 1
	aa = Fn760(m, bA, 0, 32)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	I = m.T0[hw].(func(*base.Module, int32, int32, int32) int32)(m, 8539056, 9, 1)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bB = 0
	m.StepsLeft = b - 1
	bC = Fn249(m, aa+304, I, 1, base.B2i32(hy != 2), bB, bB)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if hA&64 != 0 {
		goto n
	}
	hB = *(*int32)(unsafe.Add(a, uint32(I)))
	bD = hB - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10608(m, I)
	a = m.M
	b = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(bC)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(bC)+40)) = 1
	*(*int32)(unsafe.Add(a, _consts[75])) = aa
	m.StepsLeft = b - 1
	hC = Fn251(m, aa)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(hC)+8)) = 114
	bE = d + 356
	base.MemoryFill(m, bE, int32(0), int32(332))
	hE = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	hF = m.T0[hE].(func(*base.Module, int32, int32, int32) int32)(m, 8470072, 18, 1)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = 8764576
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = hF
	m.StepsLeft = b - 1
	ab = Fn760(m, bE, 0, 8224)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	J = m.T0[hI].(func(*base.Module, int32, int32, int32) int32)(m, 8539056, 9, 1)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bF = 0
	m.StepsLeft = b - 1
	bG = Fn249(m, ab+304, J, 1, base.B2i32(hK != 2), bF, bF)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if hM&64 != 0 {
		goto o
	}
	hN = *(*int32)(unsafe.Add(a, uint32(J)))
	bH = hN - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10608(m, J)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(bG)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(bG)+40)) = 32
	*(*int32)(unsafe.Add(a, _consts[76])) = ab
	m.StepsLeft = b - 1
	hO = Fn251(m, ab)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	base.MemoryCopy(m, int32(12621168), int32(10388308), int32(100))
	*(*int32)(unsafe.Add(a, _consts[77])) = 115
	ac = d + 356
	base.MemoryFill(m, ac, int32(0), int32(332))
	hQ = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	hR = m.T0[hQ].(func(*base.Module, int32, int32, int32) int32)(m, 8537735, 23, 1)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = 8764640
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = hR
	m.StepsLeft = b - 1
	at = Fn760(m, ac, 0, 536879136)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	cy = 4389456576512
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = cy
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = bI
	hU = *(*int32)(unsafe.Add(a, _consts[15]))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+92))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cy
	m.StepsLeft = b - 1
	hW = Fn771(m, at, hV, d+336, 132, bI, d+24)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = at
	*(*int32)(unsafe.Add(a, uint32(at)+240)) = 12621168
	base.MemoryFill(m, ac, int32(0), int32(332))
	hY = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	hZ = m.T0[hY].(func(*base.Module, int32, int32, int32) int32)(m, 8565282, 8, 1)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = 8764832
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = hZ
	m.StepsLeft = b - 1
	ad = Fn760(m, ac, 0, 8224)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	K = m.T0[h2].(func(*base.Module, int32, int32, int32) int32)(m, 8539056, 9, 1)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bJ = 0
	m.StepsLeft = b - 1
	bK = Fn249(m, ad+304, K, 1, base.B2i32(h4 != 2), bJ, bJ)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if h6&64 != 0 {
		goto p
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(K)))
	bL = h7 - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn10608(m, K)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(bK)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(bK)+40)) = 28
	*(*int32)(unsafe.Add(a, _consts[79])) = ad
	m.StepsLeft = b - 1
	h8 = Fn251(m, ad)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	bM = d + 356
	base.MemoryFill(m, bM, int32(0), int32(332))
	ia = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	ib = m.T0[ia].(func(*base.Module, int32, int32, int32) int32)(m, 8587043, 10, 1)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = 8764896
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = ib
	m.StepsLeft = b - 1
	u = Fn760(m, bM, 0, 8224)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	cz = 283467841536
	*(*int64)(unsafe.Add(a, uint32(d)+288)) = cz
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = bN
	ie = *(*int32)(unsafe.Add(a, _consts[15]))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cz
	m.StepsLeft = b - 1
	ih = Fn771(m, u, ig, d+336, 129, bN, d+16)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	cA = 283467841536
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = cA
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = bO
	ij = *(*int32)(unsafe.Add(a, _consts[15]))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+340))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cA
	m.StepsLeft = b - 1
	il = Fn771(m, u, ik, d+320, 129, bO, d+8)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	in = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	L = m.T0[in].(func(*base.Module, int32, int32, int32) int32)(m, 8539056, 9, 1)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bP = 0
	m.StepsLeft = b - 1
	bQ = Fn249(m, u+304, L, 1, base.B2i32(ip != 2), bP, bP)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if ir&64 != 0 {
		goto q
	}
	is = *(*int32)(unsafe.Add(a, uint32(L)))
	bR = is - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = bR
	if bR != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn10608(m, L)
	a = m.M
	b = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(bQ)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(bQ)+40)) = 87
	*(*int32)(unsafe.Add(a, _consts[80])) = u
	m.StepsLeft = b - 1
	it = Fn251(m, u)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(it)+8)) = 116
	bS = d + 356
	base.MemoryFill(m, bS, int32(0), int32(332))
	iv = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	iw = m.T0[iv].(func(*base.Module, int32, int32, int32) int32)(m, 8570969, 9, 1)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = 8765008
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = iw
	m.StepsLeft = b - 1
	N = Fn760(m, bS, 0, 8224)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	cB = 283467841536
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = cB
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = bT
	iz = *(*int32)(unsafe.Add(a, _consts[15]))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+112))
	*(*int64)(unsafe.Add(a, uint32(d))) = cB
	m.StepsLeft = b - 1
	iB = Fn771(m, N, iA, d+336, 129, bT, d)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	iD = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	O = m.T0[iD].(func(*base.Module, int32, int32, int32) int32)(m, 8539056, 9, 1)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bU = 0
	m.StepsLeft = b - 1
	bV = Fn249(m, N+304, O, 1, base.B2i32(iF != 2), bU, bU)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if iH&64 != 0 {
		goto r
	}
	iI = *(*int32)(unsafe.Add(a, uint32(O)))
	bW = iI - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bW
	if bW != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn10608(m, O)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(bV)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(bV)+40)) = 6
	*(*int32)(unsafe.Add(a, _consts[81])) = N
	m.StepsLeft = b - 1
	iJ = Fn251(m, N)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(iJ)+8)) = 117
	bX = d + 356
	base.MemoryFill(m, bX, int32(0), int32(332))
	iL = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	iM = m.T0[iL].(func(*base.Module, int32, int32, int32) int32)(m, 8492048, 23, 1)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = bY
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = iM
	m.StepsLeft = b - 1
	ae = Fn760(m, bX, bY, 8224)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	P = m.T0[iP].(func(*base.Module, int32, int32, int32) int32)(m, 8539056, 9, 1)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bZ = 0
	m.StepsLeft = b - 1
	b0 = Fn249(m, ae+304, P, 1, base.B2i32(iR != 2), bZ, bZ)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if iT&64 != 0 {
		goto s
	}
	iU = *(*int32)(unsafe.Add(a, uint32(P)))
	b1 = iU - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = b1
	if b1 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn10608(m, P)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(b0)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(b0)+40)) = 127
	*(*int32)(unsafe.Add(a, _consts[82])) = ae
	m.StepsLeft = b - 1
	iV = Fn251(m, ae)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	m.G0 = d + 688
	iX = m.G0
	n = iX - 336
	m.G0 = n
	af = n + 4
	base.MemoryFill(m, af, int32(0), int32(332))
	iY = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	iZ = m.T0[iY].(func(*base.Module, int32, int32, int32) int32)(m, 8505314, 8, 1)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+324)) = 8765408
	*(*int32)(unsafe.Add(a, uint32(n)+244)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = iZ
	m.StepsLeft = b - 1
	au = Fn763(m, af)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = au
	*(*int32)(unsafe.Add(a, uint32(au)+252)) = 128
	base.MemoryFill(m, af, int32(0), int32(332))
	i2 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	i3 = m.T0[i2].(func(*base.Module, int32, int32, int32) int32)(m, 8505353, 10, 1)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+324)) = 8765472
	*(*int32)(unsafe.Add(a, uint32(n)+244)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i3
	m.StepsLeft = b - 1
	av = Fn763(m, af)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	m.StepsLeft = b - 1
	Fn762(m, av, 1, n)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = av
	*(*int32)(unsafe.Add(a, uint32(av)+252)) = 129
	i7 = 12621288
	base.MemoryCopy(m, i7, int32(10388308), int32(104))
	*(*int32)(unsafe.Add(a, _consts[85])) = 130
	b2 = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = b2
	*(*int32)(unsafe.Add(a, _consts[87])) = 8
	b3 = 336
	m.G0 = n + b3
	i8 = m.G0
	p = i8 - b3
	m.G0 = p
	ag = p + 4
	base.MemoryFill(m, ag, b2, int32(332))
	i9 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	ja = m.T0[i9].(func(*base.Module, int32, int32, int32) int32)(m, 8475318, 5, 1)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+324)) = 8765568
	*(*int32)(unsafe.Add(a, uint32(p)+244)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ja
	m.StepsLeft = b - 1
	aw = Fn760(m, ag, 0, 536879136)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+252)) = 135
	b4 = 12621528
	*(*int32)(unsafe.Add(a, uint32(aw)+240)) = b4
	base.MemoryCopy(m, b4, int32(10388308), int32(104))
	*(*int32)(unsafe.Add(a, _consts[89])) = 136
	*(*int32)(unsafe.Add(a, _consts[90])) = 137
	*(*int32)(unsafe.Add(a, _consts[91])) = 138
	b5 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = b5
	jd = *(*int32)(unsafe.Add(a, _consts[20]))
	base.MemoryFill(m, ag, b5, int32(332))
	je = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	jf = m.T0[je].(func(*base.Module, int32, int32, int32) int32)(m, 8466489, 10, 1)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+324)) = 8766128
	*(*int32)(unsafe.Add(a, uint32(p)+244)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = jf
	m.StepsLeft = b - 1
	b6 = Fn760(m, ag, jd, 32)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = b6
	ji = *(*int32)(unsafe.Add(a, _consts[20]))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+252))
	*(*int32)(unsafe.Add(a, uint32(b6)+252)) = jj
	m.G0 = p + 336
	b7 = q + 4
	base.MemoryFill(m, b7, int32(0), int32(332))
	jk = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	jl = m.T0[jk].(func(*base.Module, int32, int32, int32) int32)(m, 8437481, 8, 1)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(q)+324)) = b8
	*(*int32)(unsafe.Add(a, uint32(q)+244)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = jl
	m.StepsLeft = b - 1
	ax = Fn760(m, b7, b8, 32768)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	jo = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	Q = m.T0[jo].(func(*base.Module, int32, int32, int32) int32)(m, 8451176, 22, 1)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	ay = 0
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	m.StepsLeft = b - 1
	jr = Fn249(m, ax+304, Q, ay, base.B2i32(jq != 2), ay, ay)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if jt&64 != 0 {
		goto t
	}
	ju = *(*int32)(unsafe.Add(a, uint32(Q)))
	b9 = ju - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b9
	if b9 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn10608(m, Q)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, _consts[94])) = ax
	m.G0 = q + 336
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
}
func Fn1102(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ds, r, bl, bm, dt, du, dv, bn, dw, bo, dx, dy, e, bp, l, bq int32
	var br, aa, ab, dz, J, dA, bs, ac, ad, dB, dC, dD, bt, c, dE, f int32
	var ae, af, bu, bv, bw, ag, bx, ah, dF, dG, dH, dI, ai, K, dJ, dK int32
	var by, dL, bz, bA, bB, aj, bC, bD, g, s, t, bE, bF, ak, bG, bH int32
	var bI, bJ, bK, j, al, am, bL, bM, bN, an, bO, bP, ao, ap, bQ, bR int32
	var bS, aq, bT, bU, ar, as, bV, bW, bX, at, bY, bZ, b0, b1, b2, au int32
	var b3, b4, h, u, v, b5, b6, av, b7, C, dM, b8, aw, ax, ay, L int32
	var az, aA, dN, aB, b9, dO, aC, ca, cb, cc, D, dP, cd, aD, aE, ce int32
	var cf, dQ, aF, aG, w, aH, dR, dS, cg, x, aI, dT, dU, dV, ch, dW int32
	var dX, dY, ci, dZ, d0, d1, d2, d3, aJ, d4, aK, N, E, d5, cj, aL int32
	var ck, cl, d6, aM, F, O, d7, aN, d8, cm, cn, d9, P, Q, ea, aO int32
	var co, R, aP, eb, ec, ed, S, T, ee, aQ, cp, U, aR, ef, eg, cq int32
	var eh, ei, V, W, X, ej, Y, ek, G, el, em, i, k, en, d, cr int32
	var eo, aS, ep, cs, ct, aT, eq, aU, er, es, aV, et, eu, cu, ev, cv int32
	var aW, aX, ew, cw, cx, aY, ex, aZ, ey, ez, a0, cy, eA, cz, cA, cB int32
	var cC, eB, cD, eC, cE, eD, eE, eF, eG, p, eH, cF, eI, a1, a2, eJ int32
	var a3, eK, eL, eM, eN, eO, cG, y, eP, eQ, eR, eS, eT, eU, cH, eV int32
	var a4, a5, eW, a6, eX, eY, eZ, e0, e1, cI, a7, e2, e3, e4, e5, e6 int32
	var e7, cJ, cK, cL, z, a8, a9, Z, ba, e8, e9, cM, fa, fb, bb, cN int32
	var fc, cO, fd, A, fe, ff, fg, fh, bc int32
	var cP, n, cQ, cR, cS, cT, cU, cV, cW, cX, fi, fj, cY, fk, fl, fm int64
	var o, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, fn, c9, da, db, fo int64
	var bd, dc, dd, de, H, df, dg, dh, di, be, bf, q, bg, dj, dk, dl int64
	var I, dm, dn, do, dp, bh, bi, B, fp, bj, fq, bk, dq int64
	var dr float64
	_ = fg
	ds = m.G0
	r = ds - 32
	m.G0 = r
	bl = *(*int32)(unsafe.Add(a, _consts[95]))
	if bl != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	bm = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = bm
	m.StepsLeft = b - 1
	Fn4504(m, bm, 4, 375, 0)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, _consts[95]))
	bn = dv
C:
	m.StepsLeft = b - 1
	dw = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bo = Fn4501(m, bn, l0, dw)
	a = m.M
	b = m.StepsLeft
	if bo != 0 {
		goto D
	}
	dy = m.G0
	e = dy - 16
	m.G0 = e
	bp = 12
	l = r + bp
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if br != 0 {
		goto E
	}
F:
	bt = 0
G:
	if bt != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	A = 0
i:
	m.G0 = e + 16
	if A == 0 {
		goto I
	}
	fe = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	ff = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = A
	m.StepsLeft = b - 1
	fg = Fn4543(m, fe, l0, ff, r+16)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	bc = A
l:
	m.G0 = r + 32
	m.StepsLeft = b
	return bc
B:
	bn = bl
	goto C
a:
	m.StepsLeft = b
	return 0
D:
	dx = *(*int32)(unsafe.Add(a, uint32(bo)))
	bc = dx
	goto l
c:
	m.StepsLeft = b - 1
	Fn946(m, c)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	A = 0
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(l))) = cO
	goto c
n:
	m.StepsLeft = b - 1
	Fn4930(m, C)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cO = cN
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	goto c
e:
	bb = 1
	goto j
J:
	*(*int32)(unsafe.Add(a, uint32(l))) = 8
	goto c
K:
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+J<<3)+4))
	*(*int32)(unsafe.Add(a, uint32(e+bp))) = dB + dD
	bt = 1
	goto G
E:
	aa = br - 1
	ab = bq
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = int32(uint32(aa+ab) >> 1)
	dA = *(*int32)(unsafe.Add(a, uint32(dz+J<<3)))
	m.StepsLeft = b - 1
	bs = Fn986(m, l0, dA)
	a = m.M
	b = m.StepsLeft
	if bs < 0 {
		goto M
	}
	if bs == 0 {
		goto K
	}
	ac = aa
	ad = J + 1
N:
	if ad <= ac {
		aa = ac
		ab = ad
		goto L
	}
	goto F
M:
	ac = J - 1
	ad = ab
	goto N
H:
	m.StepsLeft = b - 1
	c = Fn943(m, l0)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = f
	af = 8632560
	bu = 3
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bv == bw {
		goto P
	}
	ah = bv - bw
Q:
	if ah == 0 {
		goto R
	}
	dI = *(*int32)(unsafe.Add(a, uint32(f)))
	if dI != 1718180436 {
		goto o
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	switch ai - 50 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
	}
	if ai == 0 {
		K = ai
		goto f
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l))) = 5
	goto c
V:
	bz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+40))
	g = 16711935
	s = 8
	t = 24
	bE = base.I32_rotr(bD&g, s) | base.I32_rotr(bD, t)&g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bE
	bF = base.I32_rotr(bC, t)&g | base.I32_rotr(bC&g, s)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bF
	ak = base.I32_rotr(aj, t)&g | base.I32_rotr(aj&g, s)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	bG = base.I32_rotr(bB, t)&g | base.I32_rotr(bB&g, s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bG
	bH = base.I32_rotr(bA, t)&g | base.I32_rotr(bA&g, s)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bH
	bI = base.I32_rotr(bz, t)&g | base.I32_rotr(bz&g, s)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bI
	bJ = f + 44
	if aj != 0 {
		goto W
	}
	bK = bJ
X:
	j = bF*6 + bK + bE + bG<<3 + bH + bI
	al = j
	am = 8672817
	bL = 5
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bM == bN {
		goto Z
	}
	bP = bM - bN
aa:
	if bP == 0 {
		goto k
	}
	ao = j
	ap = 8671915
	bQ = 5
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bR == bS {
		goto ac
	}
	bU = bR - bS
ad:
	if bU == 0 {
		goto k
	}
	ar = j
	as = 8669478
	bV = 5
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bW == bX {
		goto af
	}
	bZ = bW - bX
ag:
	if bZ == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 3
	goto c
p:
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+106)) = uint8(dL)
	if 4294967292 < uint32(by-5) {
		goto V
	}
	goto o
P:
	ag = 1
	bx = bu - ag
	if bx != 0 {
		ae = ae + ag
		af = af + ag
		bu = bx
		goto O
	}
	ah = 0
	goto Q
R:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(base.B2i32(dG == 1))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+5)))
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(dH)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 4
	by = dF - 48
	goto p
f:
	dJ = 16191
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(dJ)
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(dK)
	by = K
	goto p
U:
	K = 4
	goto f
T:
	K = 3
	goto f
S:
	K = 2
	goto f
k:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	au = *(*int32)(unsafe.Add(a, uint32(j)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+40))
	h = 16711935
	u = 8
	v = 24
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_u(base.I32_rotr(b4&h, u) | base.I32_rotr(b4, v)&h)
	b5 = base.I32_rotr(b3, v)&h | base.I32_rotr(b3&h, u)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_extend_i32_u(b5)
	b6 = base.I32_rotr(au, v)&h | base.I32_rotr(au&h, u)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = base.I64_extend_i32_u(b6)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = base.I64_extend_i32_u(base.I32_rotr(b2, v)&h | base.I32_rotr(b2&h, u))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(base.I32_rotr(b1, v)&h | base.I32_rotr(b1&h, u))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(base.I32_rotr(b0, v)&h | base.I32_rotr(b0&h, u))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j + 20
	av = j + 44
	if au == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	C = Fn4978(m, b6<<3)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if C == 0 {
		goto ai
	}
	cP = *(*int64)(unsafe.Add(a, uint32(c)+56))
	b8 = base.I32_wrap_i64(cP)
	aw = b8 << 3
	if aw != 0 {
		goto aj
	}
ak:
	ax = aw + av
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	ay = C - 8
	L = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(base.I64_extend_i32_u(L)) < uint64(cP) {
		goto am
	}
	m.StepsLeft = b - 1
	aA = Fn4978(m, b8)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if aA == 0 {
		goto an
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aB != 0 {
		goto ao
	}
ap:
	b9 = aB + ax
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b9
	dO = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aC = b9
	ca = aA
	cb = C
	cc = dO
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ca
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cb
	m.StepsLeft = b - 1
	D = Fn4978(m, cc*6)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aD = cd * 6
	if aD != 0 {
		goto ar
	}
as:
	aE = aD + aC
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aE
	ce = 1
	m.StepsLeft = b - 1
	cf = Fn4986(m, ce, cd*20+40)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cf
	if cf == 0 {
		cq = D
		goto q
	}
	aF = 0
	aG = aF
	w = aF
	aH = aF
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if uint64(base.I64_extend_i32_u(aG)) < uint64(fj) {
		goto au
	}
	m.StepsLeft = b - 1
	Fn4930(m, D)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	aJ = Fn4978(m, d3)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aJ
	if aJ == 0 {
		goto av
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aK != 0 {
		goto aw
	}
ax:
	N = aK + aE
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	cY = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if base.B2i32(cY == 0) == 0 {
		goto ay
	}
	P = N
az:
	c6 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(c6 == 0) == 0 {
		goto aA
	}
	S = P
aB:
	c9 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if c9 == 0 {
		V = S
		goto r
	}
	m.StepsLeft = b - 1
	T = Fn4978(m, base.I32_wrap_i64(c9))
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if T == 0 {
		goto e
	}
	da = *(*int64)(unsafe.Add(a, uint32(c)+32))
	aQ = base.I32_wrap_i64(da)
	if aQ != 0 {
		goto aC
	}
aD:
	cp = aQ + S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cp
	U = 0
	aR = 16
	db = da
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(db) <= uint64(base.I64_extend_i32_u(U)) {
		goto aF
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+88))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(T+U))))
	*(*int32)(unsafe.Add(a, uint32(ef+aR))) = eg
	fo = *(*int64)(unsafe.Add(a, uint32(c)+32))
	U = U + 1
	aR = aR + 20
	db = fo
	goto aE
W:
	bK = bJ + ak<<2 + ak
	goto X
Z:
	an = 1
	bO = bL - an
	if bO != 0 {
		al = al + an
		am = am + an
		bL = bO
		goto Y
	}
	bP = 0
	goto aa
ac:
	aq = 1
	bT = bQ - aq
	if bT != 0 {
		ao = ao + aq
		ap = ap + aq
		bQ = bT
		goto ab
	}
	bU = 0
	goto ad
af:
	at = 1
	bY = bV - at
	if bY != 0 {
		ar = ar + at
		as = as + at
		bV = bY
		goto ae
	}
	bZ = 0
	goto ag
ah:
	b7 = 0
	aC = av
	ca = b7
	cb = b7
	cc = b5
	goto aq
ai:
	cO = 1
	goto m
aj:
	base.MemoryCopy(m, C, av, aw)
	goto ak
am:
	az = ay + 8
	n = *(*int64)(unsafe.Add(a, uint32(az)))
	cQ = 56
	cR = 65280
	cS = 40
	cT = 16711680
	cU = 24
	cV = 4278190080
	cW = 8
	cX = n<<(uint(cQ)%64) | n&cR<<(uint(cS)%64) | (n&cT<<(uint(cU)%64) | n&cV<<(uint(cW)%64)) | (int64(uint64(n)>>(uint(cW)%64))&cV | int64(uint64(n)>>(uint(cU)%64))&cT | (int64(uint64(n)>>(uint(cS)%64))&cR | int64(uint64(n)>>(uint(cQ)%64))))
	*(*int64)(unsafe.Add(a, uint32(az))) = cX
	if L == 0 {
		goto aG
	}
	fi = *(*int64)(unsafe.Add(a, uint32(ay)))
	if !(fi < cX) {
		cN = 2
		goto n
	}
aG:
	ay = az
	L = L + 1
	goto al
an:
	cN = 1
	goto n
ao:
	base.MemoryCopy(m, aA, ax, aB)
	goto ap
ar:
	base.MemoryCopy(m, D, aC, aD)
	goto as
r:
	W = -1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = W + 1
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(W+V+2))))
	if ej != 10 {
		W = X
		goto aH
	}
	m.StepsLeft = b - 1
	Y = Fn4986(m, 1, W+2)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = Y
	if X != 0 {
		goto aI
	}
aJ:
	G = X + V
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G + 2
	el = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if el == 0 {
		goto aK
	}
	em = m.G0
	i = em - 16
	m.G0 = i
	m.StepsLeft = b - 1
	k = Fn4986(m, 1, 48)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	d = i + 12
	m.StepsLeft = b - 1
	cr = Fn934(m, d)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	if cr == 0 {
		goto b
	}
	bd = 0
	dc = 4294967296
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	switch ep - 43 {
	case 0:
		dd = dc
		goto s
	default:
		ct = aS
		de = dc
	case 2:
		goto aL
	}
aM:
	H = -9999999
	m.StepsLeft = b - 1
	df = Fn937(m, d)
	a = m.M
	b = m.StepsLeft
	if df == H {
		q = H
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if eq != 58 {
		aV = aT
		be = bd
		bf = bd
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
	m.StepsLeft = b - 1
	dg = Fn937(m, d)
	a = m.M
	b = m.StepsLeft
	if dg == -9999999 {
		q = H
		goto g
	}
	dh = dg * 4294967236
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if er != 58 {
		aV = aU
		be = dh
		bf = bd
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aU + 1
	m.StepsLeft = b - 1
	di = Fn937(m, d)
	a = m.M
	b = m.StepsLeft
	if di == -9999999 {
		q = H
		goto g
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = es
	be = dh
	bf = di
t:
	if aV == ct {
		q = H
		goto g
	}
	q = de * (be + df*4294963696 - bf) >> 32
g:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = q
	if q == -9999999 {
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if eu == 0 {
		p = k
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = q + 3600
	m.StepsLeft = b - 1
	cu = Fn934(m, d)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cu
	if cu == 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if base.B2i32(aW == 0)|base.B2i32(aW == 44) != 0 {
		goto aN
	}
	bg = 0
	dj = 4294967296
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	switch ew - 43 {
	case 0:
		dk = dj
		goto v
	default:
		cx = aX
		dl = dj
	case 2:
		goto aO
	}
aP:
	I = -9999999
	m.StepsLeft = b - 1
	dm = Fn937(m, d)
	a = m.M
	b = m.StepsLeft
	if dm == I {
		B = I
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if ex != 58 {
		a0 = aY
		bh = bg
		bi = bg
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aY + 1
	m.StepsLeft = b - 1
	dn = Fn937(m, d)
	a = m.M
	b = m.StepsLeft
	if dn == -9999999 {
		B = I
		goto h
	}
	do = dn * 4294967236
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if ey != 58 {
		a0 = aZ
		bh = do
		bi = bg
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
	m.StepsLeft = b - 1
	dp = Fn937(m, d)
	a = m.M
	b = m.StepsLeft
	if dp == -9999999 {
		B = I
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = ez
	bh = do
	bi = dp
w:
	if a0 == cx {
		B = I
		goto h
	}
	B = dl * (bh + dm*4294963696 - bi) >> 32
h:
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = B
	if B == -9999999 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	cz = cy
	cA = eA
aQ:
	if cA&255 != 44 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cz + 1
	cB = i + 12
	m.StepsLeft = b - 1
	cC = Fn936(m, cB)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = cC
	if cC == 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if eC != 44 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cD + 1
	m.StepsLeft = b - 1
	cE = Fn936(m, cB)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = cE
	if cE == 0 {
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	if eF == 0 {
		p = k
		goto u
	}
b:
	m.StepsLeft = b - 1
	Fn933(m, k)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	p = 0
u:
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = p
	if p == 0 {
		goto J
	}
	eH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cF = 0
	eI = *(*int32)(unsafe.Add(a, uint32(p)))
	fp = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bj = fp
	a1 = 8
	a2 = cF
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj == 0 {
		goto aS
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a3 = eJ + a1
	eK = *(*int32)(unsafe.Add(a, uint32(a3-8)))
	if eH != eK {
		goto x
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a3-4)))
	if cF != eL {
		goto x
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+92))
	eN = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.StepsLeft = b - 1
	eO = Fn10589(m, eI, eM+eN)
	a = m.M
	b = m.StepsLeft
	if eO == 0 {
		cG = a2
		goto y
	}
x:
	bj = bj - 1
	a1 = a1 + 20
	a2 = a2 + 1
	goto aR
aF:
	m.StepsLeft = b - 1
	Fn4930(m, T)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	V = cp
	goto r
q:
	m.StepsLeft = b - 1
	Fn4930(m, cq)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bb = ce
	goto j
au:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(dR+w))) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cg = dS + w
	x = D + aH
	aI = 1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(x+aI))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	ch = 8
	dW = *(*int32)(unsafe.Add(a, uint32(cg)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(x+3))))
	*(*int32)(unsafe.Add(a, uint32(cg))) = dT<<16 | dU<<24 | dV<<(uint(ch)%32) + dW<<(uint(aI)%32) + dX
	dY = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ci = 4
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(x+ci))))
	*(*int32)(unsafe.Add(a, uint32(dY+w+ci))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(x+5))))
	*(*int32)(unsafe.Add(a, uint32(d0+w+ch))) = d1
	aG = aG + aI
	w = w + 20
	aH = aH + 6
	goto at
av:
	bb = 4
	goto j
aw:
	base.MemoryCopy(m, aJ, aE, aK)
	goto ax
ay:
	m.StepsLeft = b - 1
	E = Fn4978(m, base.I32_wrap_i64(cY)*12)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if E == 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aL = cj * 12
	if aL != 0 {
		goto aT
	}
aU:
	ck = aL + N
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ck
	m.StepsLeft = b - 1
	cl = Fn4978(m, cj<<4)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cl
	if cl == 0 {
		cq = E
		goto q
	}
	aM = 0
	F = E
	O = 8
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if uint64(base.I64_extend_i32_u(aM)) < uint64(fk) {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn4930(m, E)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	P = ck
	goto az
aT:
	base.MemoryCopy(m, E, N, aL)
	goto aU
aW:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aN = 8
	fl = int64(*(*int32)(unsafe.Add(a, uint32(F))))
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(F+4))))
	o = fl + fm<<32
	cZ = 56
	c0 = 65280
	c1 = 40
	c2 = 16711680
	c3 = 24
	c4 = 4278190080
	c5 = 8
	*(*int64)(unsafe.Add(a, uint32(d7+O-aN))) = o<<(uint(cZ)%64) | o&c0<<(uint(c1)%64) | (o&c2<<(uint(c3)%64) | o&c4<<(uint(c5)%64)) | (int64(uint64(o)>>(uint(c5)%64))&c4 | int64(uint64(o)>>(uint(c3)%64))&c2 | (int64(uint64(o)>>(uint(c1)%64))&c0 | int64(uint64(o)>>(uint(cZ)%64))))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cm = *(*int32)(unsafe.Add(a, uint32(F+aN)))
	cn = 16711935
	*(*int32)(unsafe.Add(a, uint32(d8+O))) = base.I32_rotr(cm&cn, aN) | base.I32_rotr(cm, int32(24))&cn
	aM = aM + 1
	F = F + 12
	O = O + 16
	goto aV
aA:
	m.StepsLeft = b - 1
	Q = Fn4978(m, base.I32_wrap_i64(c6))
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if Q == 0 {
		goto e
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	aO = base.I32_wrap_i64(c7)
	if aO != 0 {
		goto aX
	}
aY:
	co = aO + P
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = co
	R = 0
	aP = 12
	c8 = c7
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(base.I64_extend_i32_u(R)) < uint64(c8) {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn4930(m, Q)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	S = co
	goto aB
aX:
	base.MemoryCopy(m, Q, P, aO)
	goto aY
a0:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(Q+R))))
	*(*int32)(unsafe.Add(a, uint32(eb+aP))) = ec
	fn = *(*int64)(unsafe.Add(a, uint32(c)+40))
	R = R + 1
	aP = aP + 20
	c8 = fn
	goto aZ
aC:
	base.MemoryCopy(m, T, S, aQ)
	goto aD
aI:
	base.MemoryCopy(m, Y, V+1, X)
	goto aJ
d:
	if ah == 0 {
		goto a1
	}
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = dq
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = dq
	m.StepsLeft = b - 1
	cM = Fn4951(m)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = 63
	*(*uint16)(unsafe.Add(a, uint32(cM))) = uint16(fb)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cM
	A = c
	goto i
aK:
	*(*int32)(unsafe.Add(a, uint32(l))) = 9
	goto d
s:
	cs = aS + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	ct = cs
	de = dd
	goto aM
aL:
	dd = -4294967296
	goto s
aN:
	cz = cv
	cA = aW
	goto aQ
v:
	cw = aX + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	cx = cw
	dl = dk
	goto aP
aO:
	dk = -4294967296
	goto v
a2:
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = cG
	y = *(*int32)(unsafe.Add(a, uint32(c)+140))
	eP = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if eP == -9999999 {
		goto a3
	}
	cH = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if cH == 0 {
		goto d
	}
	eV = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fq = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bk = fq
	a4 = 8
	a5 = 0
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk == 0 {
		goto a5
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a6 = eW + a4
	eX = *(*int32)(unsafe.Add(a, uint32(a6-8)))
	if eV != eX {
		goto z
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a6-4)))
	if 1 != eY {
		goto z
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	e0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.StepsLeft = b - 1
	e1 = Fn10589(m, cH, eZ+e0)
	a = m.M
	b = m.StepsLeft
	if e1 == 0 {
		cI = a5
		goto A
	}
z:
	bk = bk - 1
	a4 = a4 + 20
	a5 = a5 + 1
	goto a4
y:
	goto a2
aS:
	cG = -9999999
	goto y
a3:
	eQ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	eS = Fn945(m, c, eQ, 0, eR)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(eU)+40)) = eS
	goto d
a6:
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = cI
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	e2 = *(*int32)(unsafe.Add(a, uint32(a7)+44))
	if e2 != -9999999 {
		goto d
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	e4 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	m.StepsLeft = b - 1
	e5 = Fn945(m, c, e3, 1, e4)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(e7)+44)) = e5
	goto d
A:
	goto a6
a5:
	cI = -9999999
	goto A
a1:
	cJ = *(*int32)(unsafe.Add(a, uint32(G+10)))
	cK = *(*int32)(unsafe.Add(a, uint32(G+6)))
	cL = *(*int32)(unsafe.Add(a, uint32(G+2)))
	z = 16711935
	a8 = 8
	a9 = 24
	dr = float64(100000)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_add(base.F64_div(base.F64_convert_i32_u(base.I32_rotr(cL&z, a8)|base.I32_rotr(cL, a9)&z), dr), float64(-90))
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = base.F64_add(base.F64_div(base.F64_convert_i32_u(base.I32_rotr(cK, a9)&z|base.I32_rotr(cK&z, a8)), dr), float64(-180))
	Z = base.I32_rotr(cJ, a9)&z | base.I32_rotr(cJ&z, a8)
	m.StepsLeft = b - 1
	ba = Fn4978(m, Z+1)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ba
	if Z != 0 {
		goto a7
	}
a8:
	e9 = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+ba))) = uint8(e9)
	A = c
	goto i
a7:
	base.MemoryCopy(m, ba, G+14, Z)
	goto a8
I:
	bc = 0
	goto l
}
func Fn2057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[96]))))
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
	*(*int32)(unsafe.Add(a, _consts[97])) = 28
	bO = 0
c:
	m.G0 = b + 4272
	m.StepsLeft = g
	return bO
d:
	*(*int32)(unsafe.Add(a, _consts[97])) = 68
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
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[98]))))
	if 63 < uint32(cf) {
		goto a
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(N+1))))
	cg = dx - 32
	if 95 < uint32(cg) {
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[98]))))
	if 63 < uint32(bS) {
		goto a
	}
	bT = b + 8 + bC
	dy = cf<<2 | int32(uint32(bS)>>4)
	*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[99]))) = uint8(dy)
	if 14 < uint32(bC) {
		goto g
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	ch = dz - 32
	if 95 < uint32(ch) {
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[98]))))
	if 63 < uint32(bU) {
		goto a
	}
	dA = bS<<4 | int32(uint32(bU)>>2)
	*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[100]))) = uint8(dA)
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(N+3))))
	ci = dB - 32
	if 95 < uint32(ci) {
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[98]))))
	if 63 < uint32(cj) {
		goto a
	}
	dC = cj | bU<<6
	*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[101]))) = uint8(dC)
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
	dH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	cy = 65536
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = dH ^ (cy-(bF&65535|int32(uint32(bF)>>16)))&(bP<<15&(bW<<9))&cy
	base.MemoryCopy(m, b+8, int32(9393516), int32(4096))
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
	kO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	dn = 8
	H = b + dn
	kP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	kT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	kU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	r = 2
	do = R + bI&r<<(uint(r)%32)
	k2 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	k4 = *(*int32)(unsafe.Add(a, uint32(do)))
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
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
	md = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	me = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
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
	*(*int32)(unsafe.Add(a, _consts[97])) = 28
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
		dG = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[120])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	cC = 8
	l = b + cC
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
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
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	bK = l + bJ
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	cD = e3 ^ ah
	*(*int32)(unsafe.Add(a, uint32(bK))) = cD
	cE = e2 ^ (eY + (eZ ^ (e1 + e0))) ^ ag
	*(*int32)(unsafe.Add(a, uint32(bK+4))) = cE
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	ai = fi ^ fj ^ cD
	fk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(n)%32))&c+l)))
	fl = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ai)>>(uint(o)%32))&c)))
	fm = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ai)>>(uint(p)%32))&c)))
	fn = *(*int32)(unsafe.Add(a, uint32(f+ai<<(uint(q)%32)&c)))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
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
	gp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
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
	gr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	b6 = 8
	s = b + b6
	gs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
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
	gK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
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
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	cM = b5 + s
	hK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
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
	hL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	cQ = 8
	t = b + cQ
	hM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	hX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	hY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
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
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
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
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	cR = bL + t
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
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
	je = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	js = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	ju = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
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
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(kB)+uint32(_consts[125]))))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(kC&48)+uint32(_consts[126]))))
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
	df = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[99]))))
	dg = 2
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(df)>>(uint(dg)%32)))+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+29))) = uint8(kE)
	dh = 4
	di = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[100]))))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(df<<(uint(dh)%32)&48|int32(uint32(di)>>(uint(dh)%32)))+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+30))) = uint8(kF)
	dj = di << (uint(dg) % 32) & 60
	if bN != 21 {
		goto D
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+31))) = uint8(kI)
	kJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+60)) = uint8(kJ)
	goto r
y:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	L = b + 4116
	b9 = 0
E:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if !(uint32(b9) <= 15) {
		jc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = jc ^ cV
		jd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = jd ^ cU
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
	jw = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[127])))
	c3 = (a4 | 1) << (uint(c1) % 32)
	jx = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[127])))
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
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[101]))))
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(dk&63)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+32))) = uint8(kG)
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(dj+int32(uint32(dk)>>6))+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+31))) = uint8(kH)
	ca = ca + 4
	bN = bN + 3
	goto C
}
func Fn4854(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn4776(m, b, 137, l0, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn5044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn5045(m, l3+16, f4, l2)
	a = m.M
	b = m.StepsLeft
	f5 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f5 == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn5045(m, l3+32, f5, l2)
	a = m.M
	b = m.StepsLeft
	f6 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if f6 == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn5045(m, l3+48, f6, l2)
	a = m.M
	b = m.StepsLeft
	f7 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if f7 == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn5045(m, l3 - -64, f7, l2)
	a = m.M
	b = m.StepsLeft
	f8 = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if f8 == 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn5045(m, l3+80, f8, l2)
	a = m.M
	b = m.StepsLeft
	f9 = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if f9 == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn5045(m, l3+96, f9, l2)
	a = m.M
	b = m.StepsLeft
	ga = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if ga == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn5045(m, l3+112, ga, l2)
	a = m.M
	b = m.StepsLeft
	gb = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if gb == 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn5045(m, l3+128, gb, l2)
	a = m.M
	b = m.StepsLeft
	gc = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if gc == 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn5045(m, l3+144, gc, l2)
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
	*(*int32)(unsafe.Add(a, _consts[97])) = 61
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
	Fn10560(m, c+496, kZ, l0)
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
	Fn10560(m, c+496, k1, l0)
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
	Fn10560(m, c+496, k3, l0)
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
	Fn10560(m, c+496, k5, l0)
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
	aX = 8399490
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
	Fn10620(m, c+240, lF, lE, 0, 4612530443357519872)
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
	Fn10612(m, c+96, I, z, bW, bV)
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
	Fn10612(m, bD, pS, pT, bW, bV^int64(-9223372036854775807-1))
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
	om = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[128]))))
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
	Fn10612(m, bI, cM, a2, p0, p1^int64(-9223372036854775807-1))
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
	Fn10620(m, c, p4, p5, v, 4612530443357519872)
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
	Fn10560(m, c+7872, kP, l0)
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
	Fn10560(m, c+7872, kR, l0)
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
	Fn10560(m, c+7872, kT, l0)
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
	Fn10560(m, c+7872, kV, l0)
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
	Fn10560(m, c+7872, j2, l0)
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
	Fn10560(m, 8686401, 1, l0)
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
	Fn5046(m, l0, 48, eA+j0, j0, 0)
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
	Fn10560(m, ef, F-ef, l0)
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
	aX = 8399490
	goto f
g:
	*(*int32)(unsafe.Add(a, _consts[97])) = 28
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
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b2*58+gr)+uint32(_consts[129]))))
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
	Fn10560(m, h, bY, l0)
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
	Fn5045(m, c+416, aG, l2)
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
	he = 8399501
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
	Fn10612(m, c+336, ll, lm, ll, lm)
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
	Fn10612(m, bk, cI, bU, pq, pr^int64(-9223372036854775807-1))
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
	Fn10620(m, c+272, pu, pv, u, 4619810130798575616)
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
	Fn10560(m, c+7872, jt, l0)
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
	Fn10560(m, c+7872, jv, l0)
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
	Fn10560(m, 8686401, 1, l0)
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
	Fn5046(m, l0, 48, cw+jS, jS, 0)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	goto x
k:
	m.StepsLeft = b - 1
	Fn5046(m, l0, 32, d, at, g^8192)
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
	Fn5046(m, l0, 32, d, L, g)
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
	Fn5046(m, l0, 32, d, gY, g)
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
	gW = Fn10582(m, aH, 0, df)
	a = m.M
	b = m.StepsLeft
	if gW != 0 {
		goto fz
	}
	b8 = df
fA:
	dg = b8 + aH
	dh = 0
	gX = 8399490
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
	gU = 8691201
fC:
	aH = gU
	goto an
c1:
	gO = *(*int32)(unsafe.Add(a, _consts[97]))
	gP = *(*int32)(unsafe.Add(a, _consts[130]))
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
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(gS<<1)+uint32(_consts[131]))))
	mx = *(*int32)(unsafe.Add(a, uint32(gR)+20))
	m.StepsLeft = b - 1
	my = Fn10499(m, mw+11740984, mx)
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
	gH = 8399490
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
	gD = 8399490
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
	gA = 8399490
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
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fc)&15)+uint32(_consts[128]))))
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
	ac = int32(uint32(c8)>>4) + 8399490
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
	ba = 8399490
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
	ba = 8399490
	goto v
fO:
	a9 = 1
	aZ = cD
	ba = 8399491
	goto v
fP:
	gH = 8399492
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
	gQ = 29503808
	*(*int32)(unsafe.Add(a, _consts[130])) = gQ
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
	g0 = *(*int32)(unsafe.Add(a, _consts[130]))
	if g0 != 0 {
		goto ga
	}
	g1 = 29503808
	*(*int32)(unsafe.Add(a, _consts[130])) = g1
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
	*(*int32)(unsafe.Add(a, _consts[97])) = 25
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
	g7 = *(*int32)(unsafe.Add(a, _consts[130]))
	if g7 != 0 {
		goto gi
	}
	g8 = 29503808
	*(*int32)(unsafe.Add(a, _consts[130])) = g8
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
	*(*int32)(unsafe.Add(a, _consts[97])) = 25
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
	Fn10560(m, s, dr, l0)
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
	aK = 8399500
	o = cF ^ int64(-9223372036854775807-1)
	ca = 0
	goto ab
du:
	ae = 1
	aK = 8399503
	o = cF
	ca = 0
	goto ab
dv:
	he = 8399506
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
	Fn10560(m, c+7872, hn, l0)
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
	Fn10560(m, aK, ae, l0)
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
	Fn10560(m, c+7872, hu, l0)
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
	Fn10560(m, c+7872, 256, l0)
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
	hq = 8634535
gT:
	if hp != 0 {
		goto gU
	}
	hr = 8640224
gV:
	if hk|hl != 0 {
		goto gW
	}
	hs = hr
gX:
	m.StepsLeft = b - 1
	Fn10560(m, hs, 3, l0)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto gG
gS:
	hq = 8502775
	goto gT
gU:
	hr = 8530702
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
	Fn10560(m, c+7872, 256, l0)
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
	ng = Fn10613(m, t, o, lk, lk)
	a = m.M
	b = m.StepsLeft
	if ng != 0 {
		m.StepsLeft = b - 1
		Fn10620(m, af, t, o, 0, 4645181540655955968)
		a = m.M
		b = m.StepsLeft
		pi = *(*int64)(unsafe.Add(a, uint32(af)))
		pj = *(*int64)(unsafe.Add(a, uint32(af)+8))
		m.StepsLeft = b - 1
		Fn10520(m, af+16, pi, pj, bf)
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
	Fn10620(m, c+320, I, z, 0, 4619285842798575616)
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
	Fn10623(m, bj, base.I64_extend_i32_u(aw), 0, 112-(hO^31))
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
	Fn10612(m, c+256, W, J, lB, fn)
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
	Fn10560(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto h3
eT:
	m.StepsLeft = b - 1
	Fn10560(m, aK, ae, l0)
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
	Fn10560(m, c+7872, 256, l0)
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
	Fn10560(m, aR, aq-aR, l0)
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
	Fn10560(m, et, jQ, l0)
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
	Fn10560(m, aS, 1, l0)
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
	Fn10560(m, aT, jY, l0)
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
	Fn10560(m, c+7872, 256, l0)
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
	Fn10620(m, c+224, lJ, lI, ao, ap)
	a = m.M
	b = m.StepsLeft
	py = *(*int64)(unsafe.Add(a, uint32(c)+224))
	pz = *(*int64)(unsafe.Add(a, uint32(c)+232))
	m.StepsLeft = b - 1
	Fn10620(m, c+208, py, pz, ao, ap)
	a = m.M
	b = m.StepsLeft
	pA = *(*int64)(unsafe.Add(a, uint32(c)+208))
	pB = *(*int64)(unsafe.Add(a, uint32(c)+216))
	m.StepsLeft = b - 1
	Fn10620(m, c+192, pA, pB, ao, ap)
	a = m.M
	b = m.StepsLeft
	pC = *(*int64)(unsafe.Add(a, uint32(c)+192))
	pD = *(*int64)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	Fn10620(m, c+176, pC, pD, ao, ap)
	a = m.M
	b = m.StepsLeft
	pE = *(*int64)(unsafe.Add(a, uint32(c)+176))
	pF = *(*int64)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn10620(m, c+160, pE, pF, ao, ap)
	a = m.M
	b = m.StepsLeft
	pG = *(*int64)(unsafe.Add(a, uint32(c)+160))
	pH = *(*int64)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn10620(m, c+144, pG, pH, ao, ap)
	a = m.M
	b = m.StepsLeft
	pI = *(*int64)(unsafe.Add(a, uint32(c)+144))
	pJ = *(*int64)(unsafe.Add(a, uint32(c)+152))
	m.StepsLeft = b - 1
	Fn10620(m, c+128, pI, pJ, ao, ap)
	a = m.M
	b = m.StepsLeft
	pK = *(*int64)(unsafe.Add(a, uint32(c)+128))
	pL = *(*int64)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	Fn10620(m, c+112, pK, pL, ao, ap)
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
	Fn10612(m, bC, I, z^lM, bW, bV^lM)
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
	Fn10612(m, c+48, bW, bV, pO, pP)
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
	Fn10623(m, bH, base.I64_extend_i32_u(kw), lO, kx+81)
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
	Fn10560(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	goto iy
bY:
	m.StepsLeft = b - 1
	Fn10560(m, j5, ko, l0)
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
	Fn10560(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	goto iB
b6:
	m.StepsLeft = b - 1
	Fn10560(m, c+448, bL, l0)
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
	Fn10560(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	goto iE
ce:
	m.StepsLeft = b - 1
	Fn10560(m, eH, kK, l0)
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
	Fn10560(m, c+7872, 256, l0)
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
	Fn10560(m, c+496, 256, l0)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	goto iK
aU:
	m.StepsLeft = b - 1
	Fn10560(m, aX, aj, l0)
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
	Fn10560(m, c+496, 256, l0)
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
	Fn10560(m, c+496, 256, l0)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	goto iQ
a8:
	m.StepsLeft = b - 1
	Fn10560(m, aA, bP, l0)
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
	Fn10560(m, c+496, 256, l0)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	goto aw
	goto aw
}
func Fn5603(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, f, c, k, z, A, B, C, g, l, n, o, p, j, D, E int32
	var F, h, G, q, r, H, I, J, K, d, L, N, O, i, s, t int32
	var u, v, w, P, x, Q, e, R, S, T int32
	_, _ = L, R
	y = m.G0
	f = y - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn5605(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = C
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	n = l - 9
	o = 0
	if base.B2i32(23 < uint32(n))|base.B2i32(int32(1)<<(uint(n)%32)&8388627 == o) == o {
		goto h
	}
	if l != 111 {
		goto c
	}
	j = g
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(j)+1)))
	if D != 114 {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(b, uint32(E)+12))
	h = j + 2
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	G = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	q = G - 9
	r = 0
	if base.B2i32(23 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&8388627 == r) == r {
		goto k
	}
	m.StepsLeft = a - 1
	Fn5605(m, l0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+12))
	d = 0
	m.StepsLeft = a - 1
	L = Fn5606(m, l0, F, K, 2, d, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = O
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	t = s - 9
	u = 0
	if base.B2i32(23 < uint32(t))|base.B2i32(int32(1)<<(uint(t)%32)&8388627 == u) == u {
		goto m
	}
	if s == 111 {
		j = i
		goto i
	}
c:
	if l1 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	P = *(*int32)(unsafe.Add(b, uint32(w)+8))
	x = *(*int32)(unsafe.Add(b, uint32(w)+12))
	Q = *(*int32)(unsafe.Add(b, uint32(P+x*40)))
	if Q == 11 {
		goto d
	}
	e = 0
	m.StepsLeft = a - 1
	R = Fn5606(m, l0, x, -1, 17, e, e, e, e, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	if c == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)+212))
	*(*int32)(unsafe.Add(b, uint32(c)+212)) = T - 10
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
e:
	k = *(*int32)(unsafe.Add(b, uint32(c)+212))
	if !(5000 <= k) {
		*(*int32)(unsafe.Add(b, uint32(c)+212)) = k + 10
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 8596430
	m.StepsLeft = a - 1
	Fn5521(m, l0, 26, 8736387, f)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
h:
	p = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = p
	g = p
	goto g
k:
	h = h + 1
	goto j
m:
	v = i + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = v
	i = v
	goto l
}
func Fn5605(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, u, d, h, i, j, k, e, v, w, x, y, f, z, l int32
	var n, A, B, C, D, c, E, F, G, g, o, p, q, r int32
	_ = E
	m.StepsLeft = a - 1
	Fn5612(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = u
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	i = h - 9
	j = 0
	if base.B2i32(23 < uint32(i))|base.B2i32(int32(1)<<(uint(i)%32)&8388627 == j) == j {
		goto d
	}
	if h != 97 {
		goto a
	}
	e = d
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if v != 110 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	if w != 100 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(b, uint32(x)+12))
	f = e + 3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	l = z - 9
	n = 0
	if base.B2i32(23 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&8388627 == n) == n {
		goto g
	}
	m.StepsLeft = a - 1
	Fn5612(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(b, uint32(C)+12))
	c = 0
	m.StepsLeft = a - 1
	E = Fn5606(m, l0, y, D, 1, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = G
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	p = o - 9
	q = 0
	if base.B2i32(23 < uint32(p))|base.B2i32(int32(1)<<(uint(p)%32)&8388627 == q) == q {
		goto i
	}
	if o == 97 {
		e = g
		goto e
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	k = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	d = k
	goto c
g:
	f = f + 1
	goto f
i:
	r = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	g = r
	goto h
}
func Fn5612(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, G, H, c, k, l, n, o, d, p, q, I, J, r, K, h int32
	var L, s, i, N, t, u, v, w, x, y, z, j, e, O, A, B int32
	var P, Q, R, S, f, T, U, V, g, C, D, E int32
	_ = T
	m.StepsLeft = a - 1
	Fn5613(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = H
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	l = k - 9
	n = 0
	if base.B2i32(23 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&8388627 == n) == n {
		goto f
	}
	d = c
	p = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = p & 255
	if q != 33 {
		goto h
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if K != 61 {
		goto a
	}
	h = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	L = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(b, uint32(L)+12))
	i = 0
	N = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if N == i {
		goto i
	}
	t = s
	u = 2
	v = i
j:
	w = d + u
	x = t
	y = v
	z = 0
k:
	j = z
	e = w
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		goto l
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	A = O - 9
	B = 0
	if base.B2i32(23 < uint32(A))|base.B2i32(int32(1)<<(uint(A)%32)&8388627 == B) == B {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5613(m, l0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(b, uint32(R)+12))
	f = 0
	m.StepsLeft = a - 1
	T = Fn5606(m, l0, x, S, 3, y, f, f, f, f)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = V
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	D = C - 9
	if base.B2i32(23 < uint32(D))|base.B2i32(int32(1)<<(uint(D)%32)&8388627 == 0) != 0 {
		d = g
		p = C
		goto g
	}
	E = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = E
	g = E
	goto m
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
f:
	o = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	c = o
	goto e
i:
	w = h
	x = s
	y = i
	z = 1
	goto k
h:
	if q != 61 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	J = *(*int32)(unsafe.Add(b, uint32(I)+12))
	r = 1
	t = J
	u = r
	v = r
	goto j
l:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	j = 1
	goto c
d:
	j = 0
	e = e + 1
	goto c
	goto d
}
func Fn5613(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, y, z, c, k, l, n, o, d, g, p, h, A, B, C, D int32
	var q, r, i, e, E, s, t, F, G, H, I, j, J, K, L, f int32
	var u, v, w int32
	_ = J
	m.StepsLeft = a - 1
	Fn5614(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = z
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	l = k - 9
	n = 0
	if base.B2i32(23 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&8388627 == n) == n {
		goto g
	}
	d = c
	g = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch g - 60 {
	case 0, 2:
		goto i
	default:
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
g:
	o = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	c = o
	goto f
i:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	h = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	A = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	B = *(*int32)(unsafe.Add(b, uint32(A)+12))
	C = base.B2i32(p != 61)
	if p != 61 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		goto c
	}
	q = d + 2
	r = 0
j:
	i = r
	e = q
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	s = E - 9
	t = 0
	if base.B2i32(23 < uint32(s))|base.B2i32(int32(1)<<(uint(s)%32)&8388627 == t) == t {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5614(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(b, uint32(H)+12))
	j = 0
	m.StepsLeft = a - 1
	J = Fn5606(m, l0, B, I, 4, base.B2i32(g == 60), C, j, j, j)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = L
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	v = u - 9
	if base.B2i32(23 < uint32(v))|base.B2i32(int32(1)<<(uint(v)%32)&8388627 == 0) != 0 {
		d = f
		g = u
		goto h
	}
	w = f + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = w
	f = w
	goto l
c:
	q = h
	r = 1
	goto j
k:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	i = 1
	goto d
e:
	i = 0
	e = e + 1
	goto d
	goto e
}
func Fn5614(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, u, c, h, i, j, k, l, g, v, w, d, x, n, o int32
	var y, z, A, B, e, C, D, E, f, p, q, r int32
	_ = C
	m.StepsLeft = a - 1
	Fn5615(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = u
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	i = h - 9
	j = 0
	if base.B2i32(23 < uint32(i))|base.B2i32(int32(1)<<(uint(i)%32)&8388627 == j) == j {
		goto d
	}
	l = c
	g = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch g - 43 {
	case 0, 2:
		goto f
	default:
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	k = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	c = k
	goto c
f:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(b, uint32(v)+12))
	d = l + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	n = x - 9
	o = 0
	if base.B2i32(23 < uint32(n))|base.B2i32(int32(1)<<(uint(n)%32)&8388627 == o) == o {
		goto h
	}
	m.StepsLeft = a - 1
	Fn5615(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	B = *(*int32)(unsafe.Add(b, uint32(A)+12))
	e = 0
	m.StepsLeft = a - 1
	C = Fn5606(m, l0, w, B, 5, base.B2i32(g == 43), e, e, e, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = E
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	q = p - 9
	if base.B2i32(23 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&8388627 == 0) != 0 {
		l = f
		g = p
		goto e
	}
	r = f + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	f = r
	goto i
h:
	d = d + 1
	goto g
}
func Fn5615(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, w, x, d, i, j, k, l, c, h, y, z, A, B, n, o int32
	var p, C, D, e, E, q, r, F, G, H, I, f, J, K, L, g int32
	var s, t, u int32
	_ = J
	m.StepsLeft = a - 1
	Fn5616(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = x
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	j = i - 9
	k = 0
	if base.B2i32(23 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&8388627 == k) == k {
		goto e
	}
	c = d
	h = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch h - 100 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto a
	case 9:
		goto h
	default:
	}
	if h != 42 {
		goto a
	}
	o = 0
	p = 1
i:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(b, uint32(C)+12))
	e = p + c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	q = E - 9
	r = 0
	if base.B2i32(23 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&8388627 == r) == r {
		goto k
	}
	m.StepsLeft = a - 1
	Fn5616(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(b, uint32(H)+12))
	f = 0
	m.StepsLeft = a - 1
	J = Fn5606(m, l0, D, I, 6, o, f, f, f, f)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = L
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	t = s - 9
	if base.B2i32(23 < uint32(t))|base.B2i32(int32(1)<<(uint(t)%32)&8388627 == 0) != 0 {
		c = g
		h = s
		goto f
	}
	u = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	g = u
	goto l
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	l = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	d = l
	goto d
c:
	o = n
	p = 3
	goto i
h:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if A != 111 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if B != 100 {
		goto a
	}
	n = 2
	goto c
g:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if y != 105 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if z != 118 {
		goto a
	}
	n = 1
	goto c
k:
	e = e + 1
	goto j
}
func Fn5616(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, e, h, o, p, q, r, i, s, f, t, u, v, w, N, O int32
	var P, j, x, y, z, A, Q, R, B, c, S, T, C, U, k, l int32
	var D, E, V, F, G, W, X, Y, d, Z, aa, ab, n, H, I, J int32
	var ac, K, ad, ae, g, af, ag int32
	_, _, _ = S, Z, af
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = L
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	o = h - 9
	if int32(1)<<(uint(o)%32)&8388627 != 0 {
		goto f
	}
	p = 0
g:
	if p != 0 {
		goto h
	}
	if h != 45 {
		w = 3
		goto i
	}
	r = e
	i = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = s + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	u = t - 9
	if 23 < uint32(u) {
		goto l
	}
	if int32(1)<<(uint(u)%32)&8388627 != 0 {
		s = f
		goto k
	}
l:
	if t == 45 {
		r = f
		i = i ^ 1
		goto j
	}
	if i == 1 {
		goto m
	}
	v = 2
n:
	w = v
i:
	m.StepsLeft = a - 1
	Fn5617(m, l0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = P
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	y = x - 9
	z = 0
	if base.B2i32(23 < uint32(y))|base.B2i32(int32(1)<<(uint(y)%32)&8388627 == z) == z {
		goto p
	}
	if x == 124 {
		goto c
	}
	K = 0
q:
	if K|base.B2i32(h != 45) != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	ae = *(*int32)(unsafe.Add(b, uint32(ad)+12))
	g = 0
	m.StepsLeft = a - 1
	af = Fn5606(m, l0, ae, -1, 5, w, g, g, g, g)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
f:
	p = base.B2i32(uint32(o) <= 23)
	goto g
h:
	q = e + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = q
	e = q
	goto e
m:
	v = 3
	goto n
a:
	m.StepsLeft = a
	return
p:
	A = j + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = A
	j = A
	goto o
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(b, uint32(Q)+12))
	B = -1
	c = 0
	m.StepsLeft = a - 1
	S = Fn5606(m, l0, B, B, 9, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	k = base.B2i32(U == 0)
	l = C
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto r
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	F = V - 9
	if int32(1)<<(uint(F)%32)&8388627 != 0 {
		goto s
	}
	G = 0
t:
	if G == 0 {
		goto u
	}
	k = 0
	goto d
v:
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	K = base.B2i32(ac != 0)
	goto q
w:
	if H == 124 {
		goto c
	}
	goto v
r:
	D = 1
	E = l + D
	*(*int32)(unsafe.Add(b, uint32(l0))) = E
	k = D
	l = E
	goto d
s:
	G = base.B2i32(uint32(F) <= 23)
	goto t
u:
	m.StepsLeft = a - 1
	Fn5617(m, l0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(b, uint32(X)+12))
	d = 0
	m.StepsLeft = a - 1
	Z = Fn5606(m, l0, R, Y, 7, d, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = ab
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	I = H - 9
	if base.B2i32(23 < uint32(I))|base.B2i32(int32(1)<<(uint(I)%32)&8388627 == 0) != 0 {
		goto w
	}
	J = n + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = J
	n = J
	goto x
}
func Fn5617(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var au, bo, bp, I, bq, br, dq, bs, dr, v, ds, bt float64
	var dt, c, du, g, w, bu, bv, bw, av, bx, dv, x, by, bz, bA, dw int32
	var r, bB, aw, dx, e, bC, bD, bE, bF, bG, dy, ax, n, ay, bH, bI int32
	var bJ, bK, dz, az, h, dA, aA, d, dB, J, dC, dD, dE, dF, bL, aB int32
	var bM, bN, bO, dG, i, bP, y, bQ, dH, bR, z, dI, dJ, dK, bS, bT int32
	var bU, bV, dL, K, aC, j, aD, bW, aE, aF, bX, dM, bY, L, bZ, aG int32
	var aH, b0, dN, b1, N, b2, aI, aJ, b3, dO, b4, O, b5, aK, aL, b6 int32
	var dP, b7, P, Q, b8, dQ, dR, R, S, dS, dT, aM, b9, T, dU, ca int32
	var cb, cc, A, dV, dW, dX, aN, dY, cd, U, dZ, d0, V, d1, ce, cf int32
	var d2, d3, aO, d4, d5, W, X, cg, ch, ci, d6, d7, B, k, o, Y int32
	var Z, d8, cj, ck, aa, d9, cl, ea, cm, eb, ec, ed, ee, ef, eg, cn int32
	var eh, ab, ei, co, ac, ej, ek, ad, cp, cq, cr, aP, cs, s, aQ, aR int32
	var C, aS, ct, aT, cu, ae, D, E, af, cv, cw, cx, cy, cz, aU, aV int32
	var aW, cA, ag, cB, cC, aX, el, aY, em, en, eo, aZ, ep, eq, er, es int32
	var et, eu, ah, ev, a0, ew, cD, ex, ey, cE, p, f, ai, ez, a1, cF int32
	var t, eA, cG, eB, eC, eD, eE, eF, cH, eG, cI, a2, a3, cJ, eH, cK int32
	var aj, eI, a4, ak, eJ, cL, a5, cM, eK, eL, cN, cO, eM, eN, F, eO int32
	var eP, cP, cQ, cR, eQ, eR, eS, eT, eU, al, eV, eW, eX, cS, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, cT, cU, cV, fa, fb, fc int32
	var fd, fe, ff, cW, fg, a6, a7, cX, cY, fh, cZ, q, am, c0, a8, c1 int32
	var fi, a9, c2, c3, an, ao, c4, ba, c5, bb, c6, c7, G, ap, fj, fk int32
	var fl, l, fm, aq, fn, fo, fp, H, c8, fq, fr, bc, fs, ft, fu, fv int32
	var fw, bd, be, fx, bf, bg, fy, fz, fA, fB, fC, fD, fE, bh, fF, c9 int32
	var da, db, dc, fG, fH, fI, bi, fJ, dd, de, fK, fL, ar, bj, df, dg int32
	var dh, fM, fN, as, bk, di, dj, dk, fO, bl, dl, fP, at, fQ, dm, dn int32
	var fR, fS, bm, fT, fU, fV, fW, bn, fX, do, dp int32
	var u int64
	_, _, _, _ = dV, d4, eO, fT
	au = float64(0)
	dt = m.G0
	c = dt - 160
	m.G0 = c
	du = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = du
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	bu = w - 9
	if uint32(bu) <= 31 {
		goto R
	}
S:
	if uint32((w-48)&255) < 10 {
		B = g
		goto d
	}
	bw = g + 1
	av = w - 34
	if 30 < uint32(av) {
		goto v
	}
	bx = int32(1) << (uint(av) % 32)
	if bx&1073750272 != 0 {
		ca = w
		goto T
	}
	if bx&33 != 0 {
		B = g
		goto d
	}
	if av != 12 {
		goto v
	}
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(bw))))
	if uint32((dv-48)&255) < 10 {
		B = g
		goto d
	}
	T = g
h:
	dU = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	ca = dU
T:
	cb = -1
	if ca&255 == 47 {
		goto U
	}
	cc = 9
V:
	A = 0
	m.StepsLeft = a - 1
	dV = Fn5606(m, l0, cb, cb, cc, A, A, A, A, A)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(b, uint32(l0)))
	aN = dX
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dY = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	switch dY - 9 {
	case 0, 1, 4, 23:
		goto X
	default:
	case 38:
		goto w
	}
x:
	m.StepsLeft = a - 1
	Fn5618(m, l0)
	b = m.M
	a = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
i:
	fW = *(*int32)(unsafe.Add(b, uint32(l0)))
	bn = fW
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fX = int32(*(*uint8)(unsafe.Add(b, uint32(bn))))
	do = fX - 9
	if base.B2i32(23 < uint32(do))|base.B2i32(int32(1)<<(uint(do)%32)&8388627 == 0) == 0 {
		dp = bn + 1
		*(*int32)(unsafe.Add(b, uint32(l0))) = dp
		bn = dp
		goto Y
	}
j:
	m.G0 = c + 160
	m.StepsLeft = a
	return
d:
	k = B
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	Y = o - 9
	if 31 < uint32(Y) {
		goto y
	}
	if int32(1)<<(uint(Y)%32)&8388627 == 0 {
		goto aa
	}
	ck = k + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = ck
	k = ck
	goto Z
ab:
	b9 = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = b9
	g = b9
	goto Q
R:
	bv = int32(1) << (uint(bu) % 32)
	if bv&8388627 != 0 {
		goto ab
	}
	if bv&-2013265920 != 0 {
		B = g
		goto d
	}
	goto S
v:
	x = bw
	by = w
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = by&255 - 9
	bA = 0
	if base.B2i32(23 < uint32(bz))|base.B2i32(int32(1)<<(uint(bz)%32)&8388627 == bA) == bA {
		goto ad
	}
	r = x - 1
	bB = 50000
	aw = 0
	dx = m.G0
	e = dx - 16
	m.G0 = e
	bC = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	if bC < aw {
		goto ae
	}
	bE = bC & 255
	if aw == bE {
		h = r
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 1
	bF = bE
af:
	bG = 0
	m.StepsLeft = a - 1
	dy = Fn6069(m, bF, bG)
	b = m.M
	a = m.StepsLeft
	if dy == 0 {
		h = r
		goto c
	}
	ax = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(bB) < uint32(ax) {
		goto z
	}
	n = r + ax
	ay = bB - ax
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	if 0 <= bH {
		goto ah
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 4
	m.StepsLeft = a - 1
	bJ = Fn5039(m, n, e+12)
	b = m.M
	a = m.StepsLeft
	if bJ < 0 {
		h = n
		goto c
	}
	bK = bJ
ai:
	m.StepsLeft = a - 1
	dz = Fn6068(m, bK, bG)
	b = m.M
	a = m.StepsLeft
	if dz == 0 {
		h = n
		goto c
	}
	az = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(ay) < uint32(az) {
		goto z
	}
	n = n + az
	ay = ay - az
	goto ag
ad:
	*(*int32)(unsafe.Add(b, uint32(l0))) = x
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	x = x + 1
	by = dw
	goto ac
aj:
	bL = 8665129
	if base.B2i32(d == 0)|0 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	aB = Fn10596(m, bL)
	b = m.M
	a = m.StepsLeft
	if aB <= 0 {
		goto ak
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bM == 0 {
		goto k
	}
	bN = 0
	if bN < aB {
		goto al
	}
	bO = bN
am:
	dG = int32(*(*uint8)(unsafe.Add(b, _consts[132])))
	i = d
	bP = bM
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bP&255 != dG {
		goto A
	}
	if i == bL {
		goto ao
	}
	y = 0
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(i+y))))
	dH = int32(*(*uint8)(unsafe.Add(b, uint32(y)+uint32(_consts[132]))))
	if bQ != dH {
		goto A
	}
	if y == bO-1 {
		goto aq
	}
	if bQ != 0 {
		y = y + 1
		goto ap
	}
	z = i
e:
	if z != 0 {
		goto ar
	}
	if d == 0 {
		goto as
	}
	m.StepsLeft = a - 1
	bS = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	bT = 0
	if bT < bS {
		goto at
	}
	bU = bT
au:
	bV = bU
av:
	dL = *(*int32)(unsafe.Add(b, uint32(l0)))
	K = bV
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(K+dL))))
	switch j - 32 {
	case 0:
		goto B
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto C
	case 15:
		R = j
		S = aC
		goto l
	default:
	}
	if j != 0 {
		goto C
	}
	R = j
	S = aC
l:
	dS = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[dS].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l0)))
	if R&255 == 0 {
		T = aM
		goto h
	}
	if S != 0 {
		B = aM
		goto d
	}
	T = aM
	goto h
f:
	*(*int32)(unsafe.Add(b, uint32(c)+128)) = 8493566
	m.StepsLeft = a - 1
	Fn5521(m, l0, 7, 8736387, c+128)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto j
ax:
	if h == 0 {
		goto ay
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == aA {
		goto f
	}
	m.StepsLeft = a - 1
	d = Fn5021(m, aA, h-aA)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if d != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	J = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if J == 0 {
		goto f
	}
	dC = *(*int32)(unsafe.Add(b, uint32(J)+132))
	dD = *(*int32)(unsafe.Add(b, uint32(J)+128))
	m.StepsLeft = a - 1
	Fn5484(m, dC, 0, dD, 12, J+136)
	b = m.M
	a = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto f
c:
	m.G0 = e + 16
	goto ax
ae:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 4
	m.StepsLeft = a - 1
	bD = Fn5039(m, r, e+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= bD {
		bF = bD
		goto af
	}
	h = r
	goto c
z:
	h = 0
	goto c
ah:
	bI = bH & 255
	if aw == bI {
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 1
	bK = bI
	goto ai
ay:
	*(*int32)(unsafe.Add(b, uint32(c)+144)) = 8493566
	m.StepsLeft = a - 1
	Fn5521(m, l0, 7, 8736387, c+144)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
k:
	z = 0
	goto e
ak:
	z = d
	goto e
al:
	bO = aB
	goto am
A:
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	if bR != 0 {
		i = i + 1
		bP = bR
		goto an
	}
	goto k
ao:
	z = i
	goto e
aq:
	z = i
	goto e
ar:
	dI = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[dI].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(b, uint32(l0)))
	T = dK
	goto h
as:
	bV = 0
	goto av
at:
	bU = bS
	goto au
B:
	K = K + 1
	goto aw
C:
	if base.B2i32(j == 13)|base.B2i32(uint32((j-9)&255) < 2) != 0 {
		goto B
	}
	if j != 40 {
		R = j
		S = aC
		goto l
	}
	if d != 0 {
		goto az
	}
	b8 = 0
aA:
	dQ = *(*int32)(unsafe.Add(b, uint32(l0)))
	dR = int32(*(*uint8)(unsafe.Add(b, uint32(dQ+K))))
	R = dR
	S = base.B2i32(b8 == 0)
	goto l
az:
	aD = 1
	bW = 8562308
	if d == bW {
		goto aB
	}
	if d == 0 {
		goto aC
	}
	aE = d
	aF = bW
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	dM = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if bX != dM {
		goto aE
	}
	bY = 1
	if bX != 0 {
		aE = aE + bY
		aF = aF + bY
		goto aD
	}
	L = 1
m:
	if L != 0 {
		Q = aD
		goto n
	}
	bZ = 8403975
	if d == bZ {
		goto aF
	}
	if d == 0 {
		goto aG
	}
	aG = d
	aH = bZ
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	dN = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if b0 != dN {
		goto aI
	}
	b1 = 1
	if b0 != 0 {
		aG = aG + b1
		aH = aH + b1
		goto aH
	}
	N = 1
o:
	if N != 0 {
		Q = aD
		goto n
	}
	b2 = 8416429
	if d == b2 {
		goto aJ
	}
	if d == 0 {
		goto aK
	}
	aI = d
	aJ = b2
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	dO = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if b3 != dO {
		goto aM
	}
	b4 = 1
	if b3 != 0 {
		aI = aI + b4
		aJ = aJ + b4
		goto aL
	}
	O = 1
p:
	if O != 0 {
		Q = aD
		goto n
	}
	b5 = 8488441
	if d == b5 {
		goto aN
	}
	if d == 0 {
		goto aO
	}
	aK = d
	aL = b5
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	dP = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if b6 != dP {
		goto aQ
	}
	b7 = 1
	if b6 != 0 {
		aK = aK + b7
		aL = aL + b7
		goto aP
	}
	P = 1
q:
	Q = base.B2i32(P != 0)
n:
	b8 = Q
	goto aA
aB:
	L = 1
	goto m
aC:
	L = 0
	goto m
aE:
	L = 0
	goto m
aF:
	N = 1
	goto o
aG:
	N = 0
	goto o
aI:
	N = 0
	goto o
aJ:
	O = 1
	goto p
aK:
	O = 0
	goto p
aM:
	O = 0
	goto p
aN:
	P = 1
	goto q
aO:
	P = 0
	goto q
aQ:
	P = 0
	goto q
U:
	cc = 8
	goto V
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)))
	dZ = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if dZ != 47 {
		goto i
	}
	d0 = int32(*(*uint8)(unsafe.Add(b, uint32(U)+1)))
	if d0 != 47 {
		goto aR
	}
	V = U + 2
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = V
	d1 = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	ce = d1 - 9
	cf = 0
	if base.B2i32(23 < uint32(ce))|base.B2i32(int32(1)<<(uint(ce)%32)&8388627 == cf) == cf {
		goto aT
	}
	d2 = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	d3 = *(*int32)(unsafe.Add(b, uint32(d2)+12))
	aO = 0
	m.StepsLeft = a - 1
	d4 = Fn5606(m, l0, d3, -1, 10, 6, 1, aO, aO, aO)
	b = m.M
	a = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
r:
	m.StepsLeft = a - 1
	Fn5618(m, l0)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
D:
	d7 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d7 == 0 {
		goto w
	}
	goto i
X:
	cd = aN + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = cd
	aN = cd
	goto W
aR:
	W = U + 1
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = W
	X = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	switch X {
	case 0:
		goto D
	default:
	case 9, 10, 13, 32:
		goto aV
	}
	cg = base.I32_extend8_s(X)
	if base.B2i32(cg < 0)|base.B2i32(uint32((cg|32-97)&255) < 26) != 0 {
		goto r
	}
	ch = X - 42
	if int32(1)<<(uint(ch)%32)&4194321 != 0 {
		goto aW
	}
	ci = 0
aX:
	if ci != 0 {
		goto r
	}
	if X != 95 {
		goto D
	}
	goto r
aT:
	V = V + 1
	goto aS
aV:
	W = W + 1
	goto aU
aW:
	ci = base.B2i32(uint32(ch) <= 22)
	goto aX
s:
	fK = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if fK != 0 {
		goto j
	}
	fL = *(*int32)(unsafe.Add(b, uint32(l0)))
	ar = fL
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	df = bj - 9
	dg = 0
	if base.B2i32(23 < uint32(df))|base.B2i32(int32(1)<<(uint(df)%32)&8388627 == dg) == dg {
		goto aZ
	}
	if bj == 91 {
		goto E
	}
	bl = ar
	dl = bj
a0:
	if dl != 47 {
		goto i
	}
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(bl)+1)))
	if fP != 47 {
		goto x
	}
	at = bl + 2
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = at
	fQ = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	dm = fQ - 9
	dn = 0
	if base.B2i32(23 < uint32(dm))|base.B2i32(int32(1)<<(uint(dm)%32)&8388627 == dn) == dn {
		goto a2
	}
	fR = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	fS = *(*int32)(unsafe.Add(b, uint32(fR)+12))
	bm = 0
	m.StepsLeft = a - 1
	fT = Fn5606(m, l0, fS, -1, 10, 6, 1, bm, bm, bm)
	b = m.M
	a = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto x
b:
	fI = *(*int32)(unsafe.Add(b, uint32(l0)))
	bi = fI
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fJ = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	dd = fJ - 9
	if base.B2i32(23 < uint32(dd))|base.B2i32(int32(1)<<(uint(dd)%32)&8388627 == 0) != 0 {
		goto s
	}
	de = bi + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = de
	bi = de
	goto a3
F:
	fx = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	bf = -1
	*(*int32)(unsafe.Add(b, uint32(fx)+12)) = bf
	bg = 0
	m.StepsLeft = a - 1
	fy = Fn5606(m, l0, bf, bf, 12, bg, bg, bg, be, bd)
	b = m.M
	a = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if fy == -1 {
		goto a4
	}
a5:
	fE = *(*int32)(unsafe.Add(b, uint32(l0)))
	bh = fE
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fF = int32(*(*uint8)(unsafe.Add(b, uint32(bh))))
	c9 = fF - 9
	da = 0
	if base.B2i32(23 < uint32(c9))|base.B2i32(int32(1)<<(uint(c9)%32)&8388627 == da) == da {
		goto a7
	}
	dc = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if dc == 0 {
		goto b
	}
	fG = int32(*(*uint8)(unsafe.Add(b, uint32(dc)+196)))
	if fG&2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = 8558678
	m.StepsLeft = a - 1
	Fn5521(m, l0, 24, 8736387, c+96)
	b = m.M
	a = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto b
G:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8528849
	m.StepsLeft = a - 1
	Fn5521(m, l0, 1, 8736387, c+16)
	b = m.M
	a = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto b
g:
	if (am|32)&255 == 101 {
		goto a8
	}
	bt = v
a9:
	c7 = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c7 == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(b, uint32(c7)+200))
	if G == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(b, uint32(G)+4))
	if ap == 0 {
		goto t
	}
	fj = *(*int32)(unsafe.Add(b, uint32(ap)+24))
	*(*int32)(unsafe.Add(b, uint32(G)+4)) = fj
	*(*int32)(unsafe.Add(b, uint32(ap)+24)) = 0
	fk = *(*int32)(unsafe.Add(b, uint32(G)+16))
	*(*int32)(unsafe.Add(b, uint32(G)+16)) = fk - 1
	H = ap
ba:
	*(*float64)(unsafe.Add(b, uint32(H)+16)) = bt
	c8 = 3
	*(*int32)(unsafe.Add(b, uint32(H))) = c8
	fq = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	fr = *(*int32)(unsafe.Add(b, uint32(fq)+12))
	bc = 0
	m.StepsLeft = a - 1
	fs = Fn5606(m, l0, fr, -1, 11, c8, bc, bc, H, bc)
	b = m.M
	a = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	if fs != -1 {
		goto b
	}
	fu = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5526(m, fu, H)
	b = m.M
	a = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto b
H:
	cV = 0
	m.StepsLeft = a - 1
	fa = Fn5606(m, l0, cU, -1, 13, cT, cV, cV, f, p)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa == -1 {
		goto bb
	}
bc:
	cW = *(*int32)(unsafe.Add(b, uint32(l0)))
	fg = int32(*(*uint8)(unsafe.Add(b, uint32(cW))))
	a6 = base.B2i32(fg == 0)
	a7 = cW
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a6 == 0 {
		goto bd
	}
	fh = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	cZ = fh - 9
	if base.B2i32(23 < uint32(cZ))|base.B2i32(int32(1)<<(uint(cZ)%32)&8388627 == 0) != 0 {
		goto b
	}
	a6 = 0
	goto I
be:
	*(*int32)(unsafe.Add(b, uint32(c)+112)) = 8493566
	m.StepsLeft = a - 1
	Fn5521(m, l0, 7, 8736387, c+112)
	b = m.M
	a = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto s
y:
	ac = o - 48
	if 10 <= uint32(ac&255) {
		goto bf
	}
bg:
	ek = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if ek != 0 {
		goto b
	}
	if base.B2i32(o != 46)&base.B2i32(uint32(o) < 48) != 0 {
		goto bh
	}
	if uint32(ac&255) <= 9 {
		goto bi
	}
	s = k
	aQ = o
	I = au
bj:
	if aQ&255 != 46 {
		goto bk
	}
	aR = s + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = aR
	C = int32(*(*uint8)(unsafe.Add(b, uint32(s)+1)))
	if 48 <= uint32(C) {
		goto bl
	}
	if 10 <= uint32(ac&255) {
		goto G
	}
	ae = aR
	D = C
	E = 0
J:
	if 9 < uint32((D-48)&255) {
		goto bm
	}
	af = ae + 1
	cv = D
	cw = E
	bq = au
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = af
	cx = 255
	cy = 48
	br = base.F64_add(base.F64_mul(bq, float64(10)), base.F64_convert_i32_u(cv&cx-cy))
	cz = 1
	aU = af + cz
	aV = cw + cz
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	cA = aW - cy
	if 9 < uint32(cA&cx) {
		goto bo
	}
	if uint32(aV) < uint32(E+20) {
		af = aU
		cv = aW
		cw = aV
		bq = br
		goto bn
	}
bo:
	m.StepsLeft = a - 1
	dq = Fn10526(m, float64(10), base.F64_convert_i32_u(aV))
	b = m.M
	a = m.StepsLeft
	bs = base.F64_add(I, base.F64_div(br, dq))
	if 9 < uint32(cA&255) {
		goto bp
	}
	ag = aU
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = ag
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	cC = ag + 1
	if uint32((cB-48)&255) < 10 {
		ag = cC
		goto bq
	}
	q = cC - 1
	am = cB
	v = bs
	goto g
br:
	m.StepsLeft = a - 1
	Fn5603(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if eg != 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(b, uint32(l0)))
	eh = int32(*(*uint8)(unsafe.Add(b, uint32(cn))))
	if eh != 41 {
		goto be
	}
	ab = cn + 1
bs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = ab
	ei = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	co = ei - 9
	if base.B2i32(23 < uint32(co))|base.B2i32(int32(1)<<(uint(co)%32)&8388627 == 0) != 0 {
		goto b
	}
	ab = ab + 1
	goto bs
bt:
	*(*int32)(unsafe.Add(b, uint32(l0))) = k + 1
	m.StepsLeft = a - 1
	aa = Fn5601(m, l0)
	b = m.M
	a = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if aa != 0 {
		goto bu
	}
bv:
	ec = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[ec].(func(*base.Module, int32))(m, aa)
	b = m.M
	a = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 8567438
	m.StepsLeft = a - 1
	Fn5521(m, l0, 4, 8736387, c+80)
	b = m.M
	a = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto b
aa:
	if Y == 27 {
		goto bt
	}
	if Y != 31 {
		goto y
	}
	Z = k + 1
bw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = Z
	d8 = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	cj = d8 - 9
	if base.B2i32(23 < uint32(cj))|base.B2i32(int32(1)<<(uint(cj)%32)&8388627 == 0) != 0 {
		goto br
	}
	Z = Z + 1
	goto bw
bu:
	cl = *(*int32)(unsafe.Add(b, uint32(l0)))
	ea = int32(*(*uint8)(unsafe.Add(b, uint32(cl))))
	if ea != 58 {
		goto bx
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = cl + 1
	m.StepsLeft = a - 1
	cm = Fn5601(m, l0)
	b = m.M
	a = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if cm != 0 {
		bd = aa
		be = cm
		goto F
	}
	goto bv
bx:
	bd = 0
	be = aa
	goto F
bh:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8528849
	m.StepsLeft = a - 1
	Fn5521(m, l0, 1, 8736387, c)
	b = m.M
	a = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto b
bm:
	m.StepsLeft = a - 1
	dr = Fn10526(m, float64(10), base.F64_convert_i32_u(E))
	b = m.M
	a = m.StepsLeft
	q = ae
	am = D
	v = base.F64_add(I, base.F64_div(float64(0), dr))
	goto g
K:
	m.StepsLeft = a - 1
	ah = Fn5601(m, l0)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if ah == 0 {
		goto L
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(l0)))
	ew = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	if ew != 58 {
		goto by
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = a0 + 1
	m.StepsLeft = a - 1
	cD = Fn5601(m, l0)
	b = m.M
	a = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if cD == 0 {
		goto L
	}
	ey = *(*int32)(unsafe.Add(b, uint32(l0)))
	cE = ey
	p = ah
	f = cD
bz:
	ai = cE
bA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ez = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	a1 = ez - 9
	if 31 < uint32(a1) {
		goto M
	}
	if int32(1)<<(uint(a1)%32)&8388627 != 0 {
		goto bB
	}
	if a1 != 31 {
		goto M
	}
	t = ai + 1
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
	eA = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	cG = eA - 9
	if base.B2i32(23 < uint32(cG))|base.B2i32(int32(1)<<(uint(cG)%32)&8388627 == 0) != 0 {
		goto bD
	}
	t = t + 1
	goto bC
bE:
	m.StepsLeft = a - 1
	aX = Fn5619(m, l0)
	b = m.M
	a = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	aY = Fn5552(m, l0, aX)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if aY == 0 {
		goto bF
	}
	en = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	eo = *(*int32)(unsafe.Add(b, uint32(en)+12))
	aZ = 0
	m.StepsLeft = a - 1
	ep = Fn5606(m, l0, eo, -1, 11, 4, aZ, aZ, aY, aZ)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep != -1 {
		goto N
	}
	er = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5526(m, er, aY)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
N:
	et = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[et].(func(*base.Module, int32))(m, aX)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto b
bf:
	switch o - 34 {
	case 0, 5:
		goto bE
	default:
		goto K
	case 12:
	}
	ej = int32(*(*uint8)(unsafe.Add(b, uint32(k+1))))
	if 9 < uint32((ej-48)&255) {
		goto K
	}
	goto bg
bi:
	ad = k + 1
	cp = o
	bo = au
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = ad
	cq = 255
	cr = 48
	bp = base.F64_add(base.F64_mul(bo, float64(10)), base.F64_convert_i32_u(cp&cq-cr))
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	cs = ad + 1
	if uint32((aP-cr)&cq) < 10 {
		ad = cs
		cp = aP
		bo = bp
		goto bG
	}
	s = cs - 1
	aQ = aP
	I = bp
	goto bj
bk:
	q = s
	am = aQ
	v = I
	goto g
bH:
	if C != 48 {
		goto bI
	}
	aS = 2
bJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ct = s + aS
	*(*int32)(unsafe.Add(b, uint32(l0))) = ct
	aT = aS + 1
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(ct))))
	if cu == 48 {
		aS = aT
		goto bJ
	}
	ae = s + aT - 1
	D = cu
	E = aT - 2
	goto J
bl:
	if base.B2i32(uint32(ac&255) < 10)|base.B2i32(uint32(C) < 58) != 0 {
		goto bH
	}
	goto G
bI:
	ae = aR
	D = C
	E = 0
	goto J
bp:
	q = aU - 1
	am = aW
	v = bs
	goto g
bF:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	goto N
L:
	e5 = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[e5].(func(*base.Module, int32))(m, ah)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8493566
	m.StepsLeft = a - 1
	Fn5521(m, l0, 7, 8736387, c+32)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto b
by:
	cE = a0
	p = 0
	f = ah
	goto bz
bD:
	cH = 1
	if p != 0 {
		a4 = t
		ak = cH
		goto O
	}
	eG = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if eG != 99 {
		a4 = t
		ak = cH
		goto O
	}
	cI = 8411465
	if f == cI {
		goto bK
	}
	if f == 0 {
		goto bL
	}
	a2 = f
	a3 = cI
bM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	eH = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	if cJ != eH {
		goto bN
	}
	cK = 1
	if cJ != 0 {
		a2 = a2 + cK
		a3 = a3 + cK
		goto bM
	}
	aj = 1
u:
	eI = *(*int32)(unsafe.Add(b, uint32(l0)))
	a4 = eI
	ak = base.B2i32(aj == 0)
O:
	eJ = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	cL = -1
	*(*int32)(unsafe.Add(b, uint32(eJ)+12)) = cL
	a5 = 0
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	if base.B2i32(cM == a5)|base.B2i32(cM == 41) != 0 {
		cT = a5
		cU = cL
		goto H
	}
	m.StepsLeft = a - 1
	Fn5603(m, l0, ak)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if eL == 0 {
		goto bO
	}
bP:
	e1 = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[e1].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[e3].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto b
bQ:
	eB = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[eB].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[eD].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8493566
	m.StepsLeft = a - 1
	Fn5521(m, l0, 7, 8736387, c+48)
	b = m.M
	a = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto b
M:
	goto bQ
bB:
	cF = ai + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = cF
	ai = cF
	goto bA
bK:
	aj = 1
	goto u
bL:
	aj = 0
	goto u
bN:
	aj = 0
	goto u
bO:
	cN = -1
	cO = a5
bR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eM = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	eN = *(*int32)(unsafe.Add(b, uint32(eM)+12))
	F = 0
	m.StepsLeft = a - 1
	eO = Fn5606(m, l0, cN, eN, 14, F, F, F, F, F)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cP = cO + 1
	cQ = *(*int32)(unsafe.Add(b, uint32(l0)))
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(cQ))))
	if cR != 44 {
		goto bS
	}
	al = cQ + 1
bT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = al
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	switch eV {
	case 0:
		goto P
	default:
	case 9, 10, 13, 32:
		goto bU
	}
	cS = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	eY = *(*int32)(unsafe.Add(b, uint32(cS)+12))
	*(*int32)(unsafe.Add(b, uint32(cS)+12)) = -1
	m.StepsLeft = a - 1
	Fn5603(m, l0, ak)
	b = m.M
	a = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e0 == 0 {
		cN = eY
		cO = cP
		goto bR
	}
	goto bP
P:
	eW = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	eX = *(*int32)(unsafe.Add(b, uint32(eW)+12))
	cT = cP
	cU = eX
	goto H
bS:
	if cR == 41 {
		goto P
	}
	eQ = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[eQ].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[eS].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 8493566
	m.StepsLeft = a - 1
	Fn5521(m, l0, 7, 8736387, c - -64)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto b
bU:
	al = al + 1
	goto bT
bb:
	fc = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[fc].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[fe].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto bc
bd:
	cX = 1
	cY = a7 + cX
	*(*int32)(unsafe.Add(b, uint32(l0))) = cY
	a6 = cX
	a7 = cY
	goto I
a8:
	c0 = q + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = c0
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(q)+1)))
	switch a8 - 43 {
	case 0, 2:
		goto bV
	default:
		a9 = a8
		c2 = c0
	}
bW:
	c3 = 0
	if uint32((a9-48)&255) <= 9 {
		goto bX
	}
	bb = c3
bY:
	if a8 == 45 {
		goto bZ
	}
	c6 = bb
b0:
	m.StepsLeft = a - 1
	ds = Fn10526(m, float64(10), base.F64_convert_i32_s(c6))
	b = m.M
	a = m.StepsLeft
	bt = base.F64_mul(v, ds)
	goto a9
bV:
	c1 = q + 2
	*(*int32)(unsafe.Add(b, uint32(l0))) = c1
	fi = int32(*(*uint8)(unsafe.Add(b, uint32(q)+2)))
	a9 = fi
	c2 = c1
	goto bW
bX:
	an = c3
	ao = c2 + 1
	c4 = a9
b1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = ao
	if an < 1000000 {
		goto b2
	}
	ba = an
b3:
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if uint32((c5-48)&255) < 10 {
		an = ba
		ao = ao + 1
		c4 = c5
		goto b1
	}
	bb = ba
	goto bY
b2:
	ba = an*10 + c4&255 - 48
	goto b3
bZ:
	c6 = 0 - bb
	goto b0
t:
	fl = *(*int32)(unsafe.Add(b, _consts[134]))
	m.StepsLeft = a - 1
	l = m.T0[fl].(func(*base.Module, int32) int32)(m, 48)
	b = m.M
	a = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if l != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	aq = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if aq != 0 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	goto b
b4:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(l)+40)) = u
	*(*int64)(unsafe.Add(b, uint32(l)+32)) = u
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = u
	*(*int64)(unsafe.Add(b, uint32(l)+16)) = u
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = u
	*(*int64)(unsafe.Add(b, uint32(l))) = u
	H = l
	goto ba
b5:
	fn = *(*int32)(unsafe.Add(b, uint32(aq)+132))
	fo = *(*int32)(unsafe.Add(b, uint32(aq)+128))
	m.StepsLeft = a - 1
	Fn5484(m, fn, 0, fo, 12, aq+136)
	b = m.M
	a = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto b6
a4:
	fA = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[fA].(func(*base.Module, int32))(m, bd)
	b = m.M
	a = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[fC].(func(*base.Module, int32))(m, be)
	b = m.M
	a = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto a5
a7:
	db = bh + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = db
	bh = db
	goto a6
aZ:
	dh = ar + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = dh
	ar = dh
	goto aY
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5620(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(b, uint32(l0)))
	as = fN
b7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	di = bk - 9
	dj = 0
	if base.B2i32(23 < uint32(di))|base.B2i32(int32(1)<<(uint(di)%32)&8388627 == dj) == dj {
		goto b8
	}
	if bk == 91 {
		goto E
	}
	fO = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if fO != 0 {
		goto j
	}
	bl = as
	dl = bk
	goto a0
b8:
	dk = as + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = dk
	as = dk
	goto b7
a2:
	at = at + 1
	goto a1
}
func Fn5618(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, d, y, n, e, z, o, p, A, B, k, C, D int32
	var E, F, G, f, H, g, I, h, J, q, i, K, r, s, L, N int32
	var l, O, P, Q, R, j, S, t, u int32
	_, _ = C, O
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = v + 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c-1))))
	switch w - 9 {
	case 0, 1, 4, 23:
		goto e
	default:
	case 38:
		goto f
	}
b:
	m.StepsLeft = a - 1
	Fn5621(m, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = G
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	switch H - 9 {
	case 0, 1, 4, 23:
		goto h
	default:
	case 38:
		goto i
	}
c:
	m.StepsLeft = a
	return
f:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if x != 47 {
		goto j
	}
	e = c + 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	z = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	o = z - 9
	p = 0
	if base.B2i32(23 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&8388627 == p) == p {
		goto l
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	B = *(*int32)(unsafe.Add(b, uint32(A)+12))
	k = 0
	m.StepsLeft = a - 1
	C = Fn5606(m, l0, B, -1, 10, 6, 1, k, k, k)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	c = c + 1
	goto d
j:
	d = c
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	n = y - 9
	if base.B2i32(23 < uint32(n))|base.B2i32(int32(1)<<(uint(n)%32)&8388627 == 0) != 0 {
		goto b
	}
	d = d + 1
	goto m
l:
	e = e + 1
	goto k
a:
	m.StepsLeft = a
	return
h:
	u = f + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	f = u
	goto g
i:
	g = f
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if I != 47 {
		goto o
	}
	i = g + 2
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	r = K - 9
	s = 0
	if base.B2i32(23 < uint32(r))|base.B2i32(int32(1)<<(uint(r)%32)&8388627 == s) == s {
		goto q
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	N = *(*int32)(unsafe.Add(b, uint32(L)+12))
	l = 0
	m.StepsLeft = a - 1
	O = Fn5606(m, l0, N, -1, 10, 6, 1, l, l, l)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
r:
	m.StepsLeft = a - 1
	Fn5621(m, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = R
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	switch S - 9 {
	case 0, 1, 4, 23:
		goto t
	default:
		goto c
	case 38:
		g = j
		goto n
	}
o:
	h = g + 1
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	q = J - 9
	if base.B2i32(23 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&8388627 == 0) != 0 {
		goto r
	}
	h = h + 1
	goto u
q:
	i = i + 1
	goto p
t:
	t = j + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
	j = t
	goto s
}
func Fn5620(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, d, x, i, y, e, j, k, l, n, f, z, o, p, A, B int32
	var C, D, E, F, q, c, G, H, r, I, J, s, g, h, t, u int32
	var K, v int32
	_ = G
	w = m.G0
	d = w - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(b, uint32(i)+12))
	e = x
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	k = j - 9
	l = 0
	if base.B2i32(23 < uint32(k))|base.B2i32(int32(1)<<(uint(k)%32)&8388627 == l) == l {
		goto f
	}
	if j != 91 {
		goto c
	}
	f = e + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	o = z - 9
	p = 0
	if base.B2i32(23 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&8388627 == p) == p {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = -1
	m.StepsLeft = a - 1
	Fn5603(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if D != 93 {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(b, uint32(E)+12))
	if l1 != 0 {
		goto i
	}
	q = 15
j:
	c = 0
	m.StepsLeft = a - 1
	G = Fn5606(m, l0, y, F, q, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if I == 0 {
		goto k
	}
	s = 0
l:
	g = r
	h = s
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	v = K - 9
	if base.B2i32(23 < uint32(v))|base.B2i32(int32(1)<<(uint(v)%32)&8388627 == 0) != 0 {
		goto b
	}
	h = 0
	goto d
f:
	n = e + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	e = n
	goto e
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
k:
	s = 1
	goto l
c:
	*(*int32)(unsafe.Add(b, uint32(d))) = 8541124
	m.StepsLeft = a - 1
	Fn5521(m, l0, 6, 8736387, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	f = f + 1
	goto g
a:
	m.StepsLeft = a
	return
i:
	q = 16
	goto j
m:
	t = 1
	u = g + t
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	g = u
	h = t
	goto d
}
func Fn5621(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, cr, g, cs, r, ct, cu, z, cv, aQ, A, cw, aR, aS, cx, cy int32
	var aT, X, cz, cA, c, cB, i, cC, aU, Y, Z, aV, cD, aW, B, aX int32
	var aa, ab, aY, cE, aZ, C, a0, ac, ad, a1, cF, a2, D, a3, ae, af int32
	var a4, cG, a5, E, a6, ag, ah, a7, cH, a8, v, a9, ai, aj, ba, cI int32
	var bb, F, bc, bd, ak, al, be, cJ, bf, w, bg, am, an, bh, cK, bi int32
	var G, bj, bk, ao, ap, bl, cL, bm, H, bn, aq, ar, bo, cM, bp, I int32
	var bq, as, at, br, cN, bs, J, bt, au, av, bu, cO, bv, K, bw, aw int32
	var bx, ax, ay, by, cP, bz, L, az, h, cQ, s, cR, cS, cT, cU, bA int32
	var bB, cV, bC, e, f, cW, cX, cY, cZ, x, aA, bD, bE, bF, bG, bH int32
	var c0, bI, c1, bJ, d, y, o, aB, aC, bK, aD, aE, bL, c2, bM, N int32
	var bN, aF, aG, bO, c3, bP, O, bQ, aH, aI, bR, c4, bS, P, bT, aJ int32
	var aK, bU, c5, bV, Q, bW, aL, R, c6, S, bX, bY, bZ, b0, b1, c7 int32
	var c8, b2, c9, da, db, dc, T, b3, b4, b5, b6, b7, U, b8, aM, b9 int32
	var ca, cb, dd, de, df, cc, dg, cd, ce, dh, di, t, u, j, dj, V int32
	var dk, dl, cf, W, cg, ch, dm, ci, dn, do, dp, aN, cj, dq, dr, aO int32
	var ds, dt, du, ck, dv, dw, dx, dy, dz, dA, k, l, p, q, cl, dB int32
	var dC, aP, cm, cn, co, cp, dD, dE, dF, dG, dH, cq, dI, dJ, dK, dL int32
	var dM, dN int32
	_ = cz
	n = 0
	cr = m.G0
	g = cr - 80
	m.G0 = g
	cs = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = cs + 1
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(r-1))))
	switch ct - 9 {
	case 0, 1, 4, 23:
		goto E
	default:
	case 33:
		bC = n
		goto w
	case 37:
		goto F
	}
	m.StepsLeft = a - 1
	c = Fn5601(m, l0)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if c != 0 {
		goto G
	}
	bA = 0
	bB = *(*int32)(unsafe.Add(b, uint32(l0)))
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	if cV != 64 {
		e = bA
		f = 4
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = bB + 1
	e = bA
	f = 3
b:
	cW = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if cW != 0 {
		goto H
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = cZ
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	bD = aA - 9
	bE = 0
	if base.B2i32(23 < uint32(bD))|base.B2i32(int32(1)<<(uint(bD)%32)&8388627 == bE) == bE {
		goto J
	}
	if e|base.B2i32(aA != 42) == 0 {
		goto K
	}
	if e == 0 {
		goto L
	}
	bJ = x
	d = e
	y = aA
M:
	o = bJ + 1
	aB = y
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = aB - 9
	if 31 < uint32(aC) {
		goto x
	}
	if int32(1)<<(uint(aC)%32)&8388627 != 0 {
		goto O
	}
	if aC != 31 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	bK = 8416429
	if d == bK {
		goto P
	}
	if d == 0 {
		goto Q
	}
	aD = d
	aE = bK
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if bL != c2 {
		goto S
	}
	bM = 1
	if bL != 0 {
		aD = aD + bM
		aE = aE + bM
		goto R
	}
	N = 1
f:
	if N != 0 {
		goto T
	}
	bN = 8562308
	if d == bN {
		goto U
	}
	if d == 0 {
		goto V
	}
	aF = d
	aG = bN
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	c3 = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if bO != c3 {
		goto X
	}
	bP = 1
	if bO != 0 {
		aF = aF + bP
		aG = aG + bP
		goto W
	}
	O = 1
g:
	if O != 0 {
		aL = 0
		R = n
		goto y
	}
	bQ = 8488441
	if d == bQ {
		goto Y
	}
	if d == 0 {
		goto Z
	}
	aH = d
	aI = bQ
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if bR != c4 {
		goto ab
	}
	bS = 1
	if bR != 0 {
		aH = aH + bS
		aI = aI + bS
		goto aa
	}
	P = 1
h:
	if P != 0 {
		goto ac
	}
	bT = 8403975
	if d == bT {
		goto ad
	}
	if d == 0 {
		goto ae
	}
	aJ = d
	aK = bT
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if bU != c5 {
		goto ag
	}
	bV = 1
	if bU != 0 {
		aJ = aJ + bV
		aK = aK + bV
		goto af
	}
	Q = 1
i:
	if Q == 0 {
		goto ah
	}
	bW = 3
ai:
	aL = 0
	R = bW
y:
	c6 = *(*int32)(unsafe.Add(b, uint32(l0)))
	S = c6
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	bY = bX - 9
	bZ = 0
	if base.B2i32(23 < uint32(bY))|base.B2i32(int32(1)<<(uint(bY)%32)&8388627 == bZ) == bZ {
		goto ak
	}
	b1 = 1
	if aL != 0 {
		goto al
	}
	b7 = S
	U = d
	b8 = bX
	aM = b1
am:
	if b8 != 41 {
		goto an
	}
	b9 = b7
	ca = U
	cb = aM
ao:
	*(*int32)(unsafe.Add(b, uint32(l0))) = b9 + 1
	k = ca
	l = 0
	p = cb
	q = R
d:
	cl = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	dB = *(*int32)(unsafe.Add(b, uint32(cl)+12))
	*(*int32)(unsafe.Add(b, uint32(cl)+12)) = -1
	dC = *(*int32)(unsafe.Add(b, uint32(l0)))
	aP = dC
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	cn = cm - 9
	co = 0
	if base.B2i32(23 < uint32(cn))|base.B2i32(int32(1)<<(uint(cn)%32)&8388627 == co) == co {
		goto aq
	}
	if cm == 91 {
		goto z
	}
	cq = -1
ar:
	m.StepsLeft = a - 1
	dI = Fn5606(m, l0, dB, cq, 10, f, p, q, l, k)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != -1 {
		goto e
	}
	dK = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[dK].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[dM].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
e:
	m.G0 = g + 80
	m.StepsLeft = a
	return
w:
	e = bC
	f = 4
	goto b
F:
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if cu != 46 {
		goto as
	}
	A = r + 1
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = A
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	aR = cw - 9
	aS = 0
	if base.B2i32(23 < uint32(aR))|base.B2i32(int32(1)<<(uint(aR)%32)&8388627 == aS) == aS {
		goto au
	}
	cx = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	cy = *(*int32)(unsafe.Add(b, uint32(cx)+12))
	aT = 10
	X = 0
	m.StepsLeft = a - 1
	cz = Fn5606(m, l0, cy, -1, aT, aT, 1, X, X, X)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto e
E:
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	r = r + 1
	goto D
as:
	z = r
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = z
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	aQ = cv - 9
	if base.B2i32(23 < uint32(aQ))|base.B2i32(int32(1)<<(uint(aQ)%32)&8388627 == 0) != 0 {
		goto e
	}
	z = z + 1
	goto av
au:
	A = A + 1
	goto at
a:
	m.StepsLeft = a
	return
G:
	i = 4
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch cC - 97 {
	case 0:
		goto aw
	default:
		e = c
		f = i
		goto b
	case 2:
		goto ax
	case 3:
		goto ay
	case 5:
		goto az
	case 13:
		goto aA
	case 15:
		goto aB
	case 18:
		goto aC
	}
c:
	cQ = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = cQ + 1
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(s-1))))
	switch cR - 9 {
	case 0, 1, 4, 23:
		goto aE
	default:
		e = c
		f = i
		goto b
	case 49:
		goto aF
	}
aG:
	h = 6
	goto c
aH:
	if C != 0 {
		goto aI
	}
	az = base.B2i32(B != 0)
aJ:
	if az != 0 {
		h = az
		goto c
	}
	e = c
	f = i
	goto b
aC:
	bx = 8531525
	if c == bx {
		goto aK
	}
	if c == 0 {
		goto aL
	}
	ax = c
	ay = bx
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	cP = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if by != cP {
		goto aN
	}
	bz = 1
	if by != 0 {
		ax = ax + bz
		ay = ay + bz
		goto aM
	}
	L = 1
j:
	if L == 0 {
		e = c
		f = i
		goto b
	}
	h = 13
	goto c
aB:
	bn = 8414724
	if c == bn {
		goto aO
	}
	if c == 0 {
		goto aP
	}
	aq = c
	ar = bn
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if bo != cM {
		goto aR
	}
	bp = 1
	if bo != 0 {
		aq = aq + bp
		ar = ar + bp
		goto aQ
	}
	I = 1
k:
	bq = 8529419
	if c == bq {
		goto aS
	}
	if c == 0 {
		goto aT
	}
	as = c
	at = bq
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if br != cN {
		goto aV
	}
	bs = 1
	if br != 0 {
		as = as + bs
		at = at + bs
		goto aU
	}
	J = 1
l:
	bt = 8527579
	if c == bt {
		goto aW
	}
	if c == 0 {
		goto aX
	}
	au = c
	av = bt
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if bu != cO {
		goto aZ
	}
	bv = 1
	if bu != 0 {
		au = au + bv
		av = av + bv
		goto aY
	}
	K = 1
m:
	if K == 0 {
		goto a0
	}
	h = 12
	goto c
aA:
	bk = 8568822
	if c == bk {
		goto a1
	}
	if c == 0 {
		goto a2
	}
	ao = c
	ap = bk
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if bl != cL {
		goto a4
	}
	bm = 1
	if bl != 0 {
		ao = ao + bm
		ap = ap + bm
		goto a3
	}
	H = 1
n:
	if H == 0 {
		e = c
		f = i
		goto b
	}
	h = 9
	goto c
az:
	bd = 8523359
	if c == bd {
		goto a5
	}
	if c == 0 {
		goto a6
	}
	ak = c
	al = bd
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if be != cJ {
		goto a8
	}
	bf = 1
	if be != 0 {
		ak = ak + bf
		al = al + bf
		goto a7
	}
	w = 1
o:
	bg = 8527561
	if c == bg {
		goto a9
	}
	if c == 0 {
		goto ba
	}
	am = c
	an = bg
bb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bh != cK {
		goto bc
	}
	bi = 1
	if bh != 0 {
		am = am + bi
		an = an + bi
		goto bb
	}
	G = 1
p:
	if G == 0 {
		goto bd
	}
	h = 8
	goto c
ay:
	a6 = 8419235
	if c == a6 {
		goto be
	}
	if c == 0 {
		goto bf
	}
	ag = c
	ah = a6
bg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if a7 != cH {
		goto bh
	}
	a8 = 1
	if a7 != 0 {
		ag = ag + a8
		ah = ah + a8
		goto bg
	}
	v = 1
q:
	a9 = 8531494
	if c == a9 {
		goto bi
	}
	if c == 0 {
		goto bj
	}
	ai = c
	aj = a9
bk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if ba != cI {
		goto bl
	}
	bb = 1
	if ba != 0 {
		ai = ai + bb
		aj = aj + bb
		goto bk
	}
	F = 1
r:
	if F != 0 {
		goto aG
	}
	if v != 0 {
		goto bm
	}
	bc = 0
bn:
	if v != 0 {
		h = bc
		goto c
	}
	e = c
	f = i
	goto b
ax:
	a3 = 8575201
	if c == a3 {
		goto bo
	}
	if c == 0 {
		goto bp
	}
	ae = c
	af = a3
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if a4 != cG {
		goto br
	}
	a5 = 1
	if a4 != 0 {
		ae = ae + a5
		af = af + a5
		goto bq
	}
	E = 1
s:
	if E != 0 {
		h = 4
		goto c
	}
	bC = c
	goto w
aw:
	aU = 8462318
	if c == aU {
		goto bs
	}
	if c == 0 {
		goto bt
	}
	Y = c
	Z = aU
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if aV != cD {
		goto bv
	}
	aW = 1
	if aV != 0 {
		Y = Y + aW
		Z = Z + aW
		goto bu
	}
	B = 1
t:
	aX = 8531513
	if c == aX {
		goto bw
	}
	if c == 0 {
		goto bx
	}
	aa = c
	ab = aX
by:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if aY != cE {
		goto bz
	}
	aZ = 1
	if aY != 0 {
		aa = aa + aZ
		ab = ab + aZ
		goto by
	}
	C = 1
u:
	a0 = 8538757
	if c == a0 {
		goto bA
	}
	if c == 0 {
		goto bB
	}
	ac = c
	ad = a0
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if a1 != cF {
		goto bD
	}
	a2 = 1
	if a1 != 0 {
		ac = ac + a2
		ad = ad + a2
		goto bC
	}
	D = 1
v:
	if D == 0 {
		goto aH
	}
	h = 3
	goto c
bs:
	B = 1
	goto t
bt:
	B = 0
	goto t
bv:
	B = 0
	goto t
bw:
	C = 1
	goto u
bx:
	C = 0
	goto u
bz:
	C = 0
	goto u
bA:
	D = 1
	goto v
bB:
	D = 0
	goto v
bD:
	D = 0
	goto v
bo:
	E = 1
	goto s
bp:
	E = 0
	goto s
br:
	E = 0
	goto s
be:
	v = 1
	goto q
bf:
	v = 0
	goto q
bh:
	v = 0
	goto q
bi:
	F = 1
	goto r
bj:
	F = 0
	goto r
bl:
	F = 0
	goto r
bm:
	bc = 5
	goto bn
a5:
	w = 1
	goto o
a6:
	w = 0
	goto o
a8:
	w = 0
	goto o
a9:
	G = 1
	goto p
ba:
	G = 0
	goto p
bc:
	G = 0
	goto p
bd:
	if w != 0 {
		goto bE
	}
	bj = 0
bF:
	if w != 0 {
		h = bj
		goto c
	}
	e = c
	f = i
	goto b
bE:
	bj = 7
	goto bF
a1:
	H = 1
	goto n
a2:
	H = 0
	goto n
a4:
	H = 0
	goto n
aO:
	I = 1
	goto k
aP:
	I = 0
	goto k
aR:
	I = 0
	goto k
aS:
	J = 1
	goto l
aT:
	J = 0
	goto l
aV:
	J = 0
	goto l
aW:
	K = 1
	goto m
aX:
	K = 0
	goto m
aZ:
	K = 0
	goto m
a0:
	if I != 0 {
		goto bG
	}
	bw = 0
bH:
	if J != 0 {
		goto bI
	}
	aw = bw
bJ:
	if aw != 0 {
		h = aw
		goto c
	}
	e = c
	f = i
	goto b
bG:
	bw = 10
	goto bH
bI:
	aw = 11
	goto bJ
aK:
	L = 1
	goto j
aL:
	L = 0
	goto j
aN:
	L = 0
	goto j
aI:
	az = 2
	goto aJ
aF:
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if cS != 58 {
		e = c
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = s + 1
	cT = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[cT].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	e = 0
	f = h
	goto b
aE:
	*(*int32)(unsafe.Add(b, uint32(l0))) = s
	s = s + 1
	goto aD
H:
	cX = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[cX].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto e
J:
	bF = x + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = bF
	x = bF
	goto I
K:
	*(*int32)(unsafe.Add(b, uint32(l0))) = x + 1
	bG = 0
	k = bG
	l = bG
	p = 3
	q = n
	goto d
bK:
	*(*int32)(unsafe.Add(b, uint32(g))) = 8493566
	m.StepsLeft = a - 1
	Fn5521(m, l0, 7, 8736387, g)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto e
L:
	m.StepsLeft = a - 1
	bH = Fn5601(m, l0)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if bH == 0 {
		goto bK
	}
	bI = *(*int32)(unsafe.Add(b, uint32(l0)))
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(bI))))
	bJ = bI
	d = bH
	y = c1
	goto M
ah:
	dx = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[dx].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+48)) = 8493566
	m.StepsLeft = a - 1
	Fn5521(m, l0, 7, 8736387, g+48)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto e
O:
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	o = o + 1
	aB = dw
	goto N
x:
	if base.B2i32(base.B2i32(y != 13)&base.B2i32(uint32((y-11)&255) < 254)&base.B2i32(y != 32) == 0)|base.B2i32(aB != 58) != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if dg == 42 {
		goto bM
	}
	cd = 5
	m.StepsLeft = a - 1
	ce = Fn5601(m, l0)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if ce != 0 {
		t = ce
		u = cd
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = 8493566
	m.StepsLeft = a - 1
	Fn5521(m, l0, 7, 8736387, g+32)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	t = 0
	u = cd
A:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j == 0 {
		k = t
		l = d
		p = u
		q = n
		goto d
	}
	dj = int32(*(*uint8)(unsafe.Add(b, uint32(j)+196)))
	if dj&1 == 0 {
		k = t
		l = d
		p = u
		q = n
		goto d
	}
	V = 0
	if base.B2i32(j == V)|base.B2i32(d == V) != 0 {
		aO = V
		goto B
	}
	m.StepsLeft = a - 1
	dk = Fn5025(m, d, 8509289)
	b = m.M
	a = m.StepsLeft
	if dk != 0 {
		aO = 8568525
		goto B
	}
	dl = *(*int32)(unsafe.Add(b, uint32(j)+56))
	if dl == 0 {
		goto C
	}
	cf = *(*int32)(unsafe.Add(b, uint32(j)+60))
	if cf <= 0 {
		goto C
	}
	W = 0
	cg = cf
	ch = V
bN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dm = *(*int32)(unsafe.Add(b, uint32(j)+56))
	ci = *(*int32)(unsafe.Add(b, uint32(dm+W)))
	if ci != 0 {
		goto bO
	}
	aN = cg
bP:
	cj = ch + 1
	if cj < aN {
		W = W + 4
		cg = aN
		ch = cj
		goto bN
	}
C:
	dq = *(*int32)(unsafe.Add(b, uint32(j)+88))
	m.StepsLeft = a - 1
	dr = Fn5112(m, dq, d)
	b = m.M
	a = m.StepsLeft
	aO = dr
B:
	ck = aO
bQ:
	if ck != 0 {
		k = t
		l = d
		p = u
		q = n
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = d
	m.StepsLeft = a - 1
	Fn5521(m, l0, 19, 8735533, g+16)
	b = m.M
	a = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	k = t
	l = d
	p = u
	q = n
	goto d
P:
	N = 1
	goto f
Q:
	N = 0
	goto f
S:
	N = 0
	goto f
T:
	bW = 8
	goto ai
U:
	O = 1
	goto g
V:
	O = 0
	goto g
X:
	O = 0
	goto g
Y:
	P = 1
	goto h
Z:
	P = 0
	goto h
ab:
	P = 0
	goto h
ac:
	aL = 1
	R = 7
	goto y
ad:
	Q = 1
	goto i
ae:
	Q = 0
	goto i
ag:
	Q = 0
	goto i
ak:
	b0 = S + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = b0
	S = b0
	goto aj
an:
	if U != 0 {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(b, uint32(g)+64)) = 8568334
	m.StepsLeft = a - 1
	Fn5521(m, l0, 8, 8736387, g - -64)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	cc = 0
	k = cc
	l = cc
	p = aM
	q = R
	goto d
al:
	c7 = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[c7].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(l0)))
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(b2))))
	if c9 == 41 {
		b9 = b2
		ca = 0
		cb = b1
		goto ao
	}
	m.StepsLeft = a - 1
	da = Fn5619(m, l0)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(b, uint32(l0)))
	T = dc
bT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	b4 = b3 - 9
	b5 = 0
	if base.B2i32(23 < uint32(b4))|base.B2i32(int32(1)<<(uint(b4)%32)&8388627 == b5) != b5 {
		b7 = T
		U = da
		b8 = b3
		aM = 2
		goto am
	}
	b6 = T + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = b6
	T = b6
	goto bT
bR:
	dd = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[dd].(func(*base.Module, int32))(m, U)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto bS
bL:
	k = d
	l = 0
	p = 5
	q = n
	goto d
bM:
	*(*int32)(unsafe.Add(b, uint32(l0))) = o + 1
	t = 0
	u = 3
	goto A
bU:
	ds = *(*int32)(unsafe.Add(b, uint32(j)+56))
	dt = *(*int32)(unsafe.Add(b, uint32(ds+W)))
	du = *(*int32)(unsafe.Add(b, uint32(dt)+8))
	ck = du
	goto bQ
bO:
	dn = *(*int32)(unsafe.Add(b, uint32(ci)+12))
	m.StepsLeft = a - 1
	do = Fn5025(m, dn, d)
	b = m.M
	a = m.StepsLeft
	if do != 0 {
		goto bU
	}
	dp = *(*int32)(unsafe.Add(b, uint32(j)+60))
	aN = dp
	goto bP
aq:
	cp = aP + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = cp
	aP = cp
	goto ap
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5620(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(b, uint32(l0)))
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(dE))))
	if dF == 91 {
		goto z
	}
	dG = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	dH = *(*int32)(unsafe.Add(b, uint32(dG)+12))
	cq = dH
	goto ar
}
func Fn5660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aA, aB, c, bS, aC, F, aD, G, H, aE, bT, aF, r, bU, I, aG int32
	var J, K, aH, bV, aI, s, bW, L, aJ, N, O, aK, bX, aL, t, bY int32
	var P, aM, Q, R, aN, bZ, aO, u, aP, f, i, b0, aQ, S, aR, T int32
	var U, aS, b1, aT, v, b2, V, aU, W, X, aV, b3, aW, w, Y, aX int32
	var Z, aa, aY, b4, aZ, x, b5, ab, a0, ac, ad, a1, b6, a2, y, j int32
	var a3, b7, ae, a4, af, ag, a5, b8, a6, z, ah, b9, a7, ai, a8, aj int32
	var ak, a9, ca, ba, A, cb, cc, al, bb, am, an, bc, cd, bd, B, ce int32
	var ao, be, ap, aq, bf, cf, bg, C, cg, bh, ch, bi, ci, k, bj, bk int32
	var D, bl, cj, e, ar, as, bm, at, h, ck, d, cl, g, bn, bo, cm int32
	var au, bp, cn, bq, br, bs, co, cp, l, bt, cq, cr, cs, ct, cu, cv int32
	var bu, E, bv, cw, cx, cy, cz, cA, n, cB, cC, cD, o, bw, cE, cF int32
	var bx, av, cG, by, bz, cH, bA, cI, cJ, bB, cK, cL, bC, cM, bD, cN int32
	var bE, cO, bF, cP, aw, bG, bH, bI, bJ, p, ax, bK, cQ, bL, ay, bM int32
	var bN, cR, q, bO, cS, cT, bP, cU, cV, bQ, cW, cX, cY, cZ, c0, az int32
	var bR int32
	aA = 0
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = l1
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if bS != 1 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if aC == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(aC)+8))
	aD = 8562028
	if F == aD {
		goto A
	}
	if F == 0 {
		goto B
	}
	G = F
	H = aD
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if aE != bT {
		goto D
	}
	aF = 1
	if aE != 0 {
		G = G + aF
		H = H + aF
		goto C
	}
	r = 1
e:
	if r == 0 {
		goto E
	}
F:
	bW = *(*int32)(unsafe.Add(b, uint32(c)+36))
	L = *(*int32)(unsafe.Add(b, uint32(bW)+8))
	aJ = 8562060
	if L == aJ {
		goto G
	}
	if L == 0 {
		goto H
	}
	N = L
	O = aJ
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if aK != bX {
		goto J
	}
	aL = 1
	if aK != 0 {
		N = N + aL
		O = O + aL
		goto I
	}
	t = 1
f:
	if t == 0 {
		goto u
	}
	bY = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if bY != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = 1
u:
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aM = 8562020
	if P == aM {
		goto K
	}
	if P == 0 {
		goto L
	}
	Q = P
	R = aM
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if aN != bZ {
		goto N
	}
	aO = 1
	if aN != 0 {
		Q = Q + aO
		R = R + aO
		goto M
	}
	u = 1
g:
	if u != 0 {
		goto O
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+8))
	a4 = 8515338
	if ae == a4 {
		goto P
	}
	if ae == 0 {
		goto Q
	}
	af = ae
	ag = a4
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if a5 != b8 {
		goto S
	}
	a6 = 1
	if a5 != 0 {
		af = af + a6
		ag = ag + a6
		goto R
	}
	z = 1
h:
	if z == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if ah == 0 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(ah)+4))
	if b9 != 1 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(ah)+36))
	if a7 == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(b, uint32(a7)+8))
	a8 = 8562028
	if ai == a8 {
		goto T
	}
	if ai == 0 {
		goto U
	}
	aj = ai
	ak = a8
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if a9 != ca {
		goto W
	}
	ba = 1
	if a9 != 0 {
		aj = aj + ba
		ak = ak + ba
		goto V
	}
	A = 1
i:
	if A == 0 {
		goto X
	}
Y:
	ce = *(*int32)(unsafe.Add(b, uint32(c)+20))
	ao = *(*int32)(unsafe.Add(b, uint32(ce)+8))
	be = 8562020
	if ao == be {
		goto Z
	}
	if ao == 0 {
		goto aa
	}
	ap = ao
	aq = be
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if bf != cf {
		goto ac
	}
	bg = 1
	if bf != 0 {
		ap = ap + bg
		aq = aq + bg
		goto ab
	}
	C = 1
j:
	if C != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn5661(m, l0, c, 1616, 8758352, 8515338)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
b:
	bi = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if bi == 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch ci - 1 {
	case 0, 8:
		D = bi
		goto l
	default:
	}
k:
	k = c
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 == k {
		goto ae
	}
	bj = *(*int32)(unsafe.Add(b, uint32(k)+24))
	if bj != 0 {
		D = bj
		goto l
	}
	bk = *(*int32)(unsafe.Add(b, uint32(k)+20))
	if bk != 0 {
		k = bk
		goto ad
	}
af:
	bl = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if aB < bl {
		goto ag
	}
	p = l0
	ax = bl
	bK = aA
ah:
	cQ = *(*int32)(unsafe.Add(b, uint32(p)+68))
	if cQ != 0 {
		goto ai
	}
aj:
	m.StepsLeft = a
	return bK
l:
	if l1 != D {
		c = D
		goto z
	}
	goto af
A:
	r = 1
	goto e
B:
	r = 0
	goto e
D:
	r = 0
	goto e
E:
	bU = *(*int32)(unsafe.Add(b, uint32(c)+36))
	I = *(*int32)(unsafe.Add(b, uint32(bU)+8))
	aG = 8562060
	if I == aG {
		goto ak
	}
	if I == 0 {
		goto al
	}
	J = I
	K = aG
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if aH != bV {
		goto an
	}
	aI = 1
	if aH != 0 {
		J = J + aI
		K = K + aI
		goto am
	}
	s = 1
m:
	if s == 0 {
		goto b
	}
	goto F
ak:
	s = 1
	goto m
al:
	s = 0
	goto m
an:
	s = 0
	goto m
G:
	t = 1
	goto f
H:
	t = 0
	goto f
J:
	t = 0
	goto f
v:
	m.StepsLeft = a - 1
	bh = Fn5662(m, l0, c)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if bh == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(bh)+32)) = 1
	goto k
K:
	u = 1
	goto g
L:
	u = 0
	goto g
N:
	u = 0
	goto g
O:
	aP = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aP == 0 {
		goto v
	}
	f = aP
	i = 0
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if b0 != 1 {
		j = i
		goto n
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(f)+36))
	if aQ == 0 {
		j = i
		goto n
	}
	S = *(*int32)(unsafe.Add(b, uint32(aQ)+8))
	aR = 8562028
	if S == aR {
		goto ap
	}
	if S == 0 {
		goto aq
	}
	T = S
	U = aR
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if aS != b1 {
		goto as
	}
	aT = 1
	if aS != 0 {
		T = T + aT
		U = U + aT
		goto ar
	}
	v = 1
o:
	if v == 0 {
		goto at
	}
au:
	Y = *(*int32)(unsafe.Add(b, uint32(f)+8))
	aX = 8562020
	if Y == aX {
		goto av
	}
	if Y == 0 {
		goto aw
	}
	Z = Y
	aa = aX
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if aY != b4 {
		goto ay
	}
	aZ = 1
	if aY != 0 {
		Z = Z + aZ
		aa = aa + aZ
		goto ax
	}
	x = 1
p:
	if x != 0 {
		goto az
	}
	ab = *(*int32)(unsafe.Add(b, uint32(f)+8))
	a0 = 8515338
	if ab == a0 {
		goto aA
	}
	if ab == 0 {
		goto aB
	}
	ac = ab
	ad = a0
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if a1 != b6 {
		goto aD
	}
	a2 = 1
	if a1 != 0 {
		ac = ac + a2
		ad = ad + a2
		goto aC
	}
	y = 1
q:
	j = i + base.B2i32(y != 0)
n:
	a3 = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if a3 != 0 {
		f = a3
		i = j
		goto ao
	}
	if j < 2 {
		goto v
	}
	m.StepsLeft = a - 1
	Fn5661(m, l0, c, 1615, 8738191, 8562020)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
ap:
	v = 1
	goto o
aq:
	v = 0
	goto o
as:
	v = 0
	goto o
at:
	b2 = *(*int32)(unsafe.Add(b, uint32(f)+36))
	V = *(*int32)(unsafe.Add(b, uint32(b2)+8))
	aU = 8562060
	if V == aU {
		goto aE
	}
	if V == 0 {
		goto aF
	}
	W = V
	X = aU
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if aV != b3 {
		goto aH
	}
	aW = 1
	if aV != 0 {
		W = W + aW
		X = X + aW
		goto aG
	}
	w = 1
r:
	if w == 0 {
		j = i
		goto n
	}
	goto au
aE:
	w = 1
	goto r
aF:
	w = 0
	goto r
aH:
	w = 0
	goto r
av:
	x = 1
	goto p
aw:
	x = 0
	goto p
ay:
	x = 0
	goto p
az:
	m.StepsLeft = a - 1
	Fn5661(m, l0, c, 1614, 8743055, 8562020)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
aA:
	y = 1
	goto q
aB:
	y = 0
	goto q
aD:
	y = 0
	goto q
P:
	z = 1
	goto h
Q:
	z = 0
	goto h
S:
	z = 0
	goto h
T:
	A = 1
	goto i
U:
	A = 0
	goto i
W:
	A = 0
	goto i
X:
	cb = *(*int32)(unsafe.Add(b, uint32(c)+20))
	cc = *(*int32)(unsafe.Add(b, uint32(cb)+36))
	al = *(*int32)(unsafe.Add(b, uint32(cc)+8))
	bb = 8562060
	if al == bb {
		goto aI
	}
	if al == 0 {
		goto aJ
	}
	am = al
	an = bb
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bc != cd {
		goto aL
	}
	bd = 1
	if bc != 0 {
		am = am + bd
		an = an + bd
		goto aK
	}
	B = 1
s:
	if B == 0 {
		goto c
	}
	goto Y
aI:
	B = 1
	goto s
aJ:
	B = 0
	goto s
aL:
	B = 0
	goto s
Z:
	C = 1
	goto j
aa:
	C = 0
	goto j
ac:
	C = 0
	goto j
ae:
	D = k
	goto l
ag:
	cj = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = l0
	ar = cj
	as = aB
	bm = aA
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = as << 2
	h = *(*int32)(unsafe.Add(b, uint32(ar+at)))
	ck = *(*int32)(unsafe.Add(b, uint32(h)+32))
	if ck != 0 {
		goto aN
	}
	bE = *(*int32)(unsafe.Add(b, uint32(h)+16))
	if bE == 0 {
		aw = ar
		goto w
	}
	m.StepsLeft = a - 1
	Fn5400(m, bE)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(b, uint32(e)+12))
	cP = *(*int32)(unsafe.Add(b, uint32(bF+at)))
	*(*int32)(unsafe.Add(b, uint32(cP)+16)) = 0
	aw = bF
w:
	bG = 1
	bH = bm + bG
	bI = as + bG
	bJ = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if bI < bJ {
		ar = aw
		as = bI
		bm = bH
		goto aM
	}
	p = e
	ax = bJ
	bK = bH
	goto ah
aN:
	d = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if d == 0 {
		goto d
	}
	cl = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if cl == 18 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(h)+16))
	bn = 0
	*(*int32)(unsafe.Add(b, uint32(h)+16)) = bn
	bo = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if bo == bn {
		goto t
	}
	cm = *(*int32)(unsafe.Add(b, uint32(bo)+4))
	if cm == 1 {
		goto t
	}
	if g == 0 {
		goto x
	}
	au = g
	bp = 0
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cn = *(*int32)(unsafe.Add(b, uint32(au)+4))
	bq = bp + base.B2i32(cn == 1)
	br = *(*int32)(unsafe.Add(b, uint32(au)+24))
	if br != 0 {
		au = br
		bp = bq
		goto aO
	}
	switch bq {
	case 0:
		goto x
	case 1:
		goto t
	default:
		bs = 8731534
	}
aP:
	m.StepsLeft = a - 1
	Fn5661(m, e, d, 1611, bs, 0)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bC = g
aQ:
	m.StepsLeft = a - 1
	Fn5400(m, bC)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
d:
	bD = *(*int32)(unsafe.Add(b, uint32(e)+12))
	cN = *(*int32)(unsafe.Add(b, uint32(bD+at)))
	*(*int32)(unsafe.Add(b, uint32(cN)+32)) = 0
	aw = bD
	goto w
t:
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(e)+57)))
	if cp&128 != 0 {
		goto aR
	}
	cu = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if cu != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 19
	bu = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if bu != 0 {
		goto aU
	}
aV:
	cy = *(*int32)(unsafe.Add(b, uint32(d)+32))
	cz = *(*int32)(unsafe.Add(b, uint32(d)+36))
	cA = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	n = Fn5414(m, cy, cz, cA, 0)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if n == 0 {
		bA = g
		goto aW
	}
	*(*int32)(unsafe.Add(b, uint32(n)+4)) = 20
	m.StepsLeft = a - 1
	cC = Fn5427(m, d, n)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto aX
	}
	o = g
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(b, uint32(o)+24))
	m.StepsLeft = a - 1
	cE = Fn5430(m, n, o)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		o = bw
		goto aY
	}
	bx = bw
	av = o
aZ:
	m.StepsLeft = a - 1
	Fn5434(m, av)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	by = bx
	bz = av
a0:
	m.StepsLeft = a - 1
	Fn5395(m, bz)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bA = by
aW:
	*(*int64)(unsafe.Add(b, uint32(e)+44)) = 8589934593
	cI = *(*int32)(unsafe.Add(b, uint32(e)+40))
	*(*int32)(unsafe.Add(b, uint32(e)+40)) = cI + 1
	cJ = *(*int32)(unsafe.Add(b, uint32(e)+76))
	bB = 0
	cK = *(*int32)(unsafe.Add(b, uint32(e)+80))
	m.StepsLeft = a - 1
	Fn5484(m, cJ, bB, cK, 11, bB)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bC = bA
	goto aQ
x:
	bs = 8742548
	goto aP
aR:
	l = g
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l != 0 {
		goto a2
	}
	m.StepsLeft = a - 1
	Fn5434(m, d)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5395(m, d)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto d
a2:
	bt = *(*int32)(unsafe.Add(b, uint32(l)+24))
	m.StepsLeft = a - 1
	cq = Fn5430(m, d, l)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 0 {
		l = bt
		goto a1
	}
	bx = bt
	av = l
	goto aZ
aS:
	m.StepsLeft = a - 1
	Fn5473(m, d, 8531906)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto aT
aU:
	E = bu
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = *(*int32)(unsafe.Add(b, uint32(E)+24))
	m.StepsLeft = a - 1
	Fn5434(m, E)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5395(m, E)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if bv != 0 {
		E = bv
		goto a3
	}
	goto aV
aX:
	by = g
	bz = n
	goto a0
ai:
	if 0 < ax {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = 0
	goto aj
a4:
	bL = 0
	ay = bL
	bM = ax
	bN = bL
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cR = *(*int32)(unsafe.Add(b, uint32(p)+12))
	q = *(*int32)(unsafe.Add(b, uint32(cR+ay)))
	if q != 0 {
		goto a7
	}
	az = bM
a8:
	bR = bN + 1
	if bR < az {
		ay = ay + 4
		bM = az
		bN = bR
		goto a6
	}
	goto a5
a7:
	bO = *(*int32)(unsafe.Add(b, uint32(q)))
	if bO != 0 {
		goto a9
	}
ba:
	bP = *(*int32)(unsafe.Add(b, uint32(q)+4))
	if bP != 0 {
		goto bb
	}
bc:
	bQ = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if bQ != 0 {
		goto bd
	}
y:
	cY = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[cY].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(b, uint32(p)+4))
	az = c0
	goto a8
a9:
	cS = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[cS].(func(*base.Module, int32))(m, bO)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto ba
bb:
	cU = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[cU].(func(*base.Module, int32))(m, bP)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto bc
bd:
	cW = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[cW].(func(*base.Module, int32))(m, bQ)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto y
	goto y
}
func Fn5662(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, hg, e, hh, hi, dm, hj, hk, bw, dn, bx, hl, do, hm, dp, hn int32
	var aM, z, ho, aq, hp, dq, hq, dr, hr, hs, by, ht, hu, hv, ds, dt int32
	var du, dv, dw, hw, A, i, hx, dx, bz, bA, dy, hy, dz, aN, dA, bB int32
	var bC, dB, hz, dC, aO, hA, ar, hB, hC, aP, hD, bD, hE, hF, hG, hH int32
	var bE, hI, hJ, hK, hL, hM, dD, bF, D, dE, dF, hN, hO, bG, hP, hQ int32
	var hR, bH, hS, hT, H, hU, hV, hW, hX, hY, dG, hZ, h0, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, as, h9, bI, bJ, bK, dH, ia, dI, at, dJ, aQ int32
	var ib, ic, aR, id, j, ie, bL, ig, dK, ih, dL, dM, ii, dN, au, ij int32
	var dO, bM, ik, il, bN, im, in, bO, dP, io, dQ, ip, iq, dR, ir, is int32
	var dS, it, iu, iv, iw, aS, aT, aU, dT, ix, r, s, d, t, iy, iz int32
	var dU, iA, iB, iC, iD, iE, iF, iG, iH, iI, dV, iJ, bP, iK, E, o int32
	var dW, dX, dY, bQ, bR, bS, dZ, iL, d0, av, iM, iN, d1, d2, aV, iO int32
	var bT, bU, bV, d3, iP, d4, aw, iQ, d5, iR, iS, iT, d6, d7, iU, d8 int32
	var iV, f, iW, iX, bW, iY, iZ, i0, d9, i1, ea, i2, i3, eb, ec, ed int32
	var i4, i5, i6, ax, i7, i8, I, i9, S, ee, ja, ef, eg, bX, bY, jb int32
	var jc, jd, je, jf, jg, bZ, jh, ji, eh, aW, jj, jk, jl, ei, ej, jm int32
	var jn, jo, n, ek, ay, jp, el, b0, jq, jr, b1, js, jt, ju, jv, em int32
	var en, aX, eo, jw, jx, jy, ep, jz, jA, jB, eq, er, aY, b2, b3, es int32
	var jC, et, eu, ad, ev, ew, aZ, jD, ex, b4, jE, ey, b5, jF, jG, jH int32
	var ez, jI, jJ, eA, b6, eB, eC, jK, a0, az, jL, b7, b8, b9, ca, eD int32
	var jM, eE, aA, cb, cc, cd, ce, eF, jN, eG, aB, jO, jP, jQ, jR, cf int32
	var jS, jT, jU, eH, a1, jV, eI, eJ, jW, jX, eK, jY, eL, cg, eM, jZ int32
	var j0, j1, eN, j2, j3, eO, j4, j5, j6, T, eP, a2, j7, eQ, a3, j8 int32
	var j9, ka, ch, kb, kc, kd, eR, ke, kf, eS, kg, kh, ki, kj, kk, ci int32
	var ae, kl, km, kn, eT, ko, kp, eU, kq, kr, u, eV, ks, cj, eW, kt int32
	var c, ku, kv, kw, kx, ky, kz, eX, kA, kB, kC, ck, kD, eY, cl, kE int32
	var kF, kG, kH, h, eZ, kI, kJ, kK, kL, cm, e0, e1, e2, cn, e3, kM int32
	var kN, kO, kP, kQ, l, kR, kS, J, af, ag, a4, e4, kT, kU, kV, kW int32
	var kX, kY, kZ, e5, e6, e7, k0, aC, ah, e8, co, k1, e9, k2, fa, cp int32
	var cq, fb, k3, fc, a5, fd, cr, cs, fe, k4, ff, a6, ct, k5, k6, fg int32
	var cu, cv, fh, k7, fi, a7, fj, fk, k8, k9, fl, la, lb, lc, ld, le int32
	var lf, fm, cw, cx, fn, lg, fo, a8, cy, cz, a9, lh, fp, cA, cB, fq int32
	var fr, fs, ft, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu int32
	var lv, lw, lx, aD, ly, fu, fv, lz, lA, lB, lC, lD, lE, fw, lF, lG int32
	var lH, lI, lJ, fx, fy, cC, lK, fz, lL, cD, ba, fA, fB, fC, lM, fD int32
	var fE, lN, bb, lO, lP, cE, lQ, fF, fG, fH, fI, lR, lS, fJ, lT, lU int32
	var cF, lV, fK, lW, fL, lX, fM, lY, fN, lZ, cG, bc, fO, fP, fQ, l2 int32
	var fR, fS, l3, cH, cI, cJ, bd, fT, fU, fV, l4, fW, fX, l5, be, cK int32
	var bf, l6, cL, l7, l8, l9, ma, cM, mb, cN, bg, fY, fZ, f0, mc, f1 int32
	var f2, md, bh, me, mf, mg, cO, f3, mh, f4, cP, mi, f5, f6, mj, mk int32
	var f7, ml, mm, f8, mn, mo, f9, mp, mq, mr, ga, v, ms, mt, mu, mv int32
	var gb, mw, mx, my, mz, gc, gd, mA, mB, mC, cQ, ge, mD, gf, cR, gg int32
	var bi, mE, mF, mG, mH, mI, mJ, gh, mK, aE, mL, aF, mM, ai, cS, aj int32
	var gi, mN, ak, gj, gk, gl, bj, mO, gm, cT, mP, mQ, mR, gn, al, mS int32
	var bk, gp, mT, mU, aG, am, gq, mV, bl, gr, mW, p, mX, B, U, mY int32
	var mZ, gs, bm, m0, cU, cV, cW, gt, m1, gu, aH, gv, m2, m3, m4, gw int32
	var m5, m6, m7, gx, m8, m9, gy, na, gz, an, nb, gA, cX, nc, nd, ne int32
	var nf, ng, gB, nh, ni, k, g, nj, nk, cY, nl, nm, nn, gC, no, gD int32
	var np, K, nq, V, gE, nr, gF, gG, bn, F, ns, aI, aJ, bo, gH, nt int32
	var cZ, W, gI, nu, nv, gJ, nw, G, nx, gK, ny, gL, gM, nz, c0, c1 int32
	var nA, nB, bp, c2, c3, nC, nD, ao, bq, w, L, c4, aK, br, bs, nE int32
	var nF, nG, gN, nH, c5, nI, gO, nJ, nK, gP, nL, gQ, nM, c6, x, nN int32
	var nO, nP, gR, nQ, nR, nS, aL, nT, gS, c7, nU, nV, gT, nW, nX, gU int32
	var nY, nZ, n0, n1, gV, gW, n2, n3, gX, n4, n5, n6, n7, n8, n9, c8 int32
	var c9, da, db, gY, gZ, oa, ob, oc, od, oe, of, X, Y, Z, aa, N int32
	var O, P, Q, R, og, oh, oi, oj, ok, ol, om, g0, C, on, oo, dc int32
	var g1, dd, de, g2, op, g3, bt, oq, df, g4, dg, dh, g5, or, g6, bu int32
	var os, di, g7, dj, dk, g8, ot, g9, bv, ou, ov, ha, ow, ox, oy, oz int32
	var oA, hb, hc, hd, he, hf, oB, oC, oD, oE, oF, q, y, oG, ab, ac int32
	var dl, oH int64
	_, _ = jf, jW
	ap = 0
	hg = m.G0
	e = hg - 16
	m.G0 = e
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if hh != 0 {
		ab = ap
		ac = e
		goto j
	}
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if hi <= 39 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn5661(m, l0, l1, 1600, 8744672, 0)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 1
	ab = ap
	ac = e
j:
	m.G0 = ac + 16
	m.StepsLeft = b
	return ab
Z:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aM
	if l1 == aM {
		ab = aM
		ac = e
		goto j
	}
	m.StepsLeft = b - 1
	z = Fn5663(m, l0, l1, 8468951)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aq = Fn5663(m, l0, l1, 8531906)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	if aq == 0 {
		goto aK
	}
	if aq == 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	ds = Fn10596(m, aq)
	a = m.M
	b = m.StepsLeft
	dt = 0
	if dt < ds {
		goto aM
	}
	du = dt
aN:
	dv = du
aO:
	if dv < 2001 {
		A = aq
		goto aa
	}
	dw = 0
	m.StepsLeft = b - 1
	Fn5661(m, l0, l1, 1605, 8739079, dw)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	r = aq
	s = z
	d = dw
	t = ap
d:
	iy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn5152(m, iy)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	dU = 0
	iA = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[iA].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[iC].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[iE].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	iG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iH = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[iH].(func(*base.Module, int32))(m, iG)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	if d == 0 {
		ab = dU
		ac = e
		goto j
	}
	dV = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dV
	iJ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = iJ + dV
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bP == 0 {
		q = d
		y = e
		goto e
	}
	iK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if iK != 0 {
		goto aP
	}
	p = 0
	mX = m.G0
	B = mX - 16
	m.G0 = B
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = p
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if mY != 0 {
		goto aQ
	}
	ob = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn5661(m, l0, ob, 1607, 8742281, 0)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	X = p
	Y = -1
	Z = p
	aa = p
k:
	N = X
	O = Y
	P = Z
	Q = 0
	R = aa
f:
	m.StepsLeft = b - 1
	Fn5395(m, Q)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6032(m, P)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6044(m, R)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	oj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	Fn5245(m, oj)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	ol = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[ol].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	m.G0 = B + 16
	if 0 <= O {
		q = d
		y = e
		goto e
	}
b:
	g0 = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if g0 == 0 {
		goto A
	}
	C = g0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	on = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if on != 1 {
		goto m
	}
	oo = *(*int32)(unsafe.Add(a, uint32(C)+36))
	if oo == 0 {
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(C)+8))
	g1 = 8515338
	if dc == g1 {
		goto aS
	}
	if dc == 0 {
		goto aT
	}
	dd = dc
	de = g1
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	op = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if g2 != op {
		goto aV
	}
	g3 = 1
	if g2 != 0 {
		dd = dd + g3
		de = de + g3
		goto aU
	}
	bt = 1
B:
	if bt == 0 {
		goto m
	}
	oq = *(*int32)(unsafe.Add(a, uint32(C)+36))
	df = *(*int32)(unsafe.Add(a, uint32(oq)+8))
	g4 = 8562028
	if df == g4 {
		goto aW
	}
	if df == 0 {
		goto aX
	}
	dg = df
	dh = g4
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	or = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if g5 != or {
		goto aZ
	}
	g6 = 1
	if g5 != 0 {
		dg = dg + g6
		dh = dh + g6
		goto aY
	}
	bu = 1
C:
	if bu == 0 {
		goto a0
	}
a1:
	ou = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ou != 18 {
		goto a2
	}
	he = -1
a3:
	if he < 0 {
		goto A
	}
	q = d
	y = e
e:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = oG - 1
	ab = q
	ac = y
	goto j
a4:
	bw = hj
	dn = dm
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	hl = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if l1 != hl {
		goto a6
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bx)+28))
	if hm == 0 {
		ab = bx
		ac = e
		goto j
	}
	dp = 0
	m.StepsLeft = b - 1
	Fn5661(m, l0, l1, 1600, 8743571, dp)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ab = dp
	ac = e
	goto j
aJ:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dm <= 0 {
		goto Z
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	goto a4
a:
	m.StepsLeft = b
	return 0
a6:
	do = dn - 1
	if do != 0 {
		bw = bw + 4
		dn = do
		goto a5
	}
	goto Z
ab:
	m.StepsLeft = b - 1
	Fn5664(m, l0)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	r = dT
	s = D
	d = 0
	t = i
	goto d
n:
	r = 0
	s = aS
	d = aT
	t = aU
	goto d
aa:
	m.StepsLeft = b - 1
	i = Fn5663(m, l0, l1, 8541829)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if i == 0 {
		goto a7
	}
	dx = 8509289
	if i == dx {
		goto a8
	}
	if i == 0 {
		goto a9
	}
	bz = i
	bA = dx
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if dy != hy {
		goto bb
	}
	dz = 1
	if dy != 0 {
		bz = bz + dz
		bA = bA + dz
		goto ba
	}
	aN = 1
D:
	if aN != 0 {
		ar = 1
		goto E
	}
	dA = 8403975
	if i == dA {
		goto bc
	}
	if i == 0 {
		goto bd
	}
	bB = i
	bC = dA
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if dB != hz {
		goto bf
	}
	dC = 1
	if dB != 0 {
		bB = bB + dC
		bC = bC + dC
		goto be
	}
	aO = 1
F:
	if aO != 0 {
		ar = 0
		goto E
	}
	m.StepsLeft = b - 1
	Fn5661(m, l0, l1, 1601, 8758281, i)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	r = A
	s = z
	d = 0
	t = i
	goto d
aK:
	if z == 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	dr = Fn5022(m, 8762000)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if dr != 0 {
		A = dr
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = hs + 1
	by = 0
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, ht, by, hu, 11, by)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	aS = z
	aT = by
	aU = ap
	goto n
bg:
	dq = 0
	m.StepsLeft = b - 1
	Fn5661(m, l0, l1, 1603, 8728875, dq)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	aS = 0
	aT = dq
	aU = ap
	goto n
aL:
	dv = 0
	goto aO
aM:
	du = ds
	goto aN
E:
	m.StepsLeft = b - 1
	hB = Fn5150(m, A, e+8)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aP == 0 {
		goto bh
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	if bE != 0 {
		goto bi
	}
	D = z
	dE = aP
bj:
	m.StepsLeft = b - 1
	dF = Fn5165(m, dE)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dF
	if dF == 0 {
		goto bk
	}
	bH = 0
	hS = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[hS].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	hU = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	hV = Fn5456(m, hU, l1, e+4)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if hV < 0 {
		goto bl
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if h1 != 0 {
		goto bm
	}
	if ar == 0 {
		aR = H
		goto G
	}
	aQ = H
bn:
	if D != 0 {
		goto bo
	}
bp:
	m.StepsLeft = b - 1
	Fn5661(m, l0, l1, 1600, 8733758, aQ)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	r = aQ
	s = D
	d = bH
	t = i
	goto d
a7:
	ar = 1
	goto E
a8:
	aN = 1
	goto D
a9:
	aN = 0
	goto D
bb:
	aN = 0
	goto D
bc:
	aO = 1
	goto F
bd:
	aO = 0
	goto F
bf:
	aO = 0
	goto F
bh:
	if hB < 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn5661(m, l0, l1, 1605, 8734283, A)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	r = A
	s = z
	d = 0
	t = i
	goto d
bq:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = hD + 1
	bD = 0
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, hE, bD, hF, 11, bD)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	r = A
	s = z
	d = bD
	t = i
	goto d
bi:
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if hI != 0 {
		goto br
	}
	m.StepsLeft = b - 1
	Fn5661(m, l0, l1, 1618, 8740529, A)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	r = A
	s = z
	d = 0
	t = i
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(bF)+32)) = 0
	D = dD
	dE = bF
	goto bj
bs:
	hK = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[hK].(func(*base.Module, int32))(m, bE)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dD = z
	bF = hM
	goto ac
br:
	if z != 0 {
		goto bs
	}
	dD = bE
	bF = aP
	goto ac
bk:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = hO + 1
	bG = 0
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, hP, bG, hQ, 11, bG)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	r = A
	s = D
	d = bG
	t = i
	goto d
bl:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = hX + 1
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	dG = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, hY, dG, hZ, 11, dG)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	r = H
	s = D
	d = bH
	t = i
	goto d
G:
	id = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	j = m.T0[id].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	if j == 0 {
		dT = aR
		goto ab
	}
	dl = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dl
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dl
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l1
	bL = j + 8
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+58)))
	if ig&4 != 0 {
		goto o
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if dK == 0 {
		goto o
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+90)))
	if ih&4 != 0 {
		goto o
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dL != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	dM = Fn5022(m, 8762000)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dM
	if dM == 0 {
		goto H
	}
o:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dN < au {
		goto bu
	}
	if au <= 0 {
		goto bv
	}
	if 536870911 < uint32(au) {
		goto H
	}
	dO = 1
	bM = int32(uint32(au+dO)>>(uint(dO)%32)) + au
bw:
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	il = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = b - 1
	bN = m.T0[il].(func(*base.Module, int32, int32) int32)(m, ik, bM<<2)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	if bN == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bN
	in = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bO = in
	dP = bN
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bO + 1
	*(*int32)(unsafe.Add(a, uint32(dP+bO<<2))) = j
	aS = 0
	aT = j
	aU = i
	goto n
by:
	h7 = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[h7].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if as == bI {
		goto bz
	}
	if as == 0 {
		goto bA
	}
	if bI == 0 {
		goto bB
	}
	bJ = as
	bK = bI
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if dH != ia {
		goto bD
	}
	dI = 1
	if dH != 0 {
		bJ = bJ + dI
		bK = bK + dI
		goto bC
	}
	at = 1
p:
	dJ = 0
	if ar&base.B2i32(at != dJ) == dJ {
		aR = as
		goto G
	}
	aQ = as
	goto bn
bm:
	h2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	h3 = Fn5169(m, H, h2, e)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	if h3 < 0 {
		dT = H
		goto ab
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if h5 != 0 {
		goto by
	}
	m.StepsLeft = b - 1
	Fn5661(m, l0, l1, 1605, 8745990, 0)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	r = H
	s = D
	d = bH
	t = i
	goto d
bz:
	at = 1
	goto p
bA:
	at = 0
	goto p
bB:
	at = 0
	goto p
bD:
	at = 0
	goto p
bo:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ib != 0 {
		aR = aQ
		goto G
	}
	goto bp
H:
	m.StepsLeft = b - 1
	Fn5664(m, l0)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if dQ != 0 {
		goto bE
	}
bF:
	dR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if dR != 0 {
		goto bG
	}
bH:
	dS = *(*int32)(unsafe.Add(a, uint32(bL)))
	if dS != 0 {
		goto bI
	}
bJ:
	iv = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[iv].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	aS = 0
	aT = 0
	aU = i
	goto n
bt:
	*(*int32)(unsafe.Add(a, uint32(bL))) = dL
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto o
bu:
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bO = dN
	dP = ij
	goto bx
bv:
	bM = 4
	goto bw
bE:
	ip = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[ip].(func(*base.Module, int32))(m, dQ)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	goto bF
bG:
	ir = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[ir].(func(*base.Module, int32))(m, dR)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	goto bH
bI:
	it = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[it].(func(*base.Module, int32))(m, dS)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	goto bJ
bK:
	oD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn5661(m, l0, oD, 1613, 8732296, E)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5523(m, v)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	q = d
	y = e
	goto e
aP:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dX = 0
	if base.B2i32(dW == dX)|base.B2i32(dW == 35) == dX {
		goto bL
	}
bM:
	iM = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = iM
ad:
	if E == 0 {
		goto bN
	}
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if kh == 0 {
		goto ae
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T != ki {
		goto ae
	}
	kj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn5661(m, l0, kj, 1612, 8742643, 0)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	goto b
af:
	iN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 0 < iN {
		goto bO
	}
bP:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if E != 0 {
		goto bQ
	}
bR:
	m.StepsLeft = b - 1
	Fn6010(m)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn6045(m)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	if f == 0 {
		goto bS
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if d9 != 0 {
		goto bT
	}
bU:
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ea != 0 {
		goto bV
	}
bW:
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+272)) = i3
	eb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eb == 0 {
		goto I
	}
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+80))
	if ec == 0 {
		goto I
	}
	ed = *(*int32)(unsafe.Add(a, uint32(f)+296))
	if ed != 0 {
		goto bX
	}
	ax = ec
bY:
	*(*int32)(unsafe.Add(a, uint32(f)+296)) = ax
	if ax == 0 {
		goto I
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = i7 + 1
I:
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = i8 | 4
	if f == 0 {
		goto ag
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if i9 != 0 {
		goto bZ
	}
	S = 1
	*(*int32)(unsafe.Add(a, uint32(f)+288)) = I & S
	ee = int32(uint32(I) >> (uint(S) % 32))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ee & S
	*(*int32)(unsafe.Add(a, uint32(f)+268)) = int32(uint32(I)>>7) & S
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = int32(uint32(I)>>4) & S
	ja = *(*int32)(unsafe.Add(a, uint32(f)+360))
	*(*int32)(unsafe.Add(a, uint32(f)+360)) = ja&8087648 | I&133921791
	ef = 8
	*(*int32)(unsafe.Add(a, uint32(f)+276)) = ee&6 | int32(uint32(I)>>24)&ef
	eg = I ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+364)) = int32(uint32(eg)>>12) & S
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = int32(uint32(eg)>>(uint(ef)%32)) & S
ag:
	bX = 0
	m.StepsLeft = b - 1
	bY = Fn6034(m, f, o, bX, 5)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if bY == 0 {
		aW = bX
		goto J
	}
	m.StepsLeft = b - 1
	jc = Fn6055(m, f, bY)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if jc < 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	jf = Fn6112(m, f)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	jh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if jh != 0 {
		aW = bZ
		goto J
	}
	if bZ != 0 {
		goto b1
	}
b2:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eh
	aW = eh
J:
	if f == 0 {
		goto b3
	}
	jj = *(*int32)(unsafe.Add(a, uint32(f)+396))
	jk = *(*int32)(unsafe.Add(a, uint32(f)+388))
	m.StepsLeft = b - 1
	jl = Fn5479(m, jj, jk)
	a = m.M
	b = m.StepsLeft
	ei = jl
b4:
	if ei != 0 {
		goto b5
	}
b6:
	m.StepsLeft = b - 1
	Fn6044(m, f)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	n = aW
b7:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d8
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ek < ay {
		goto b8
	}
	if ay <= 0 {
		goto b9
	}
	if 178956970 < uint32(ay) {
		goto ca
	}
	el = 1
	b0 = int32(uint32(ay+el)>>(uint(el)%32)) + ay
cb:
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	jr = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = b - 1
	b1 = m.T0[jr].(func(*base.Module, int32, int32) int32)(m, jq, b0*12)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	if b1 != 0 {
		goto cc
	}
ca:
	m.StepsLeft = b - 1
	Fn5664(m, l0)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5402(m, n)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	goto b
bL:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dY == 0 {
		goto af
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if o == bQ {
		goto cd
	}
	if o == 0 {
		goto ce
	}
	if bQ == 0 {
		goto cf
	}
	bR = o
	bS = bQ
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if dZ != iL {
		goto ch
	}
	d0 = 1
	if dZ != 0 {
		bR = bR + d0
		bS = bS + d0
		goto cg
	}
	av = 1
q:
	if av == 0 {
		goto af
	}
	goto bM
cd:
	av = 1
	goto q
ce:
	av = 0
	goto q
cf:
	av = 0
	goto q
ch:
	av = 0
	goto q
bO:
	d1 = 0
	d2 = d1
	aV = d1
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bT = *(*int32)(unsafe.Add(a, uint32(iO+aV+4)))
	if o == bT {
		goto cj
	}
	if o == 0 {
		goto ck
	}
	if bT == 0 {
		goto cl
	}
	bU = o
	bV = bT
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if d3 != iP {
		goto cn
	}
	d4 = 1
	if d3 != 0 {
		bU = bU + d4
		bV = bV + d4
		goto cm
	}
	aw = 1
r:
	if aw != 0 {
		goto co
	}
	d7 = d2 + 1
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d7 < iU {
		d2 = d7
		aV = aV + 12
		goto ci
	}
	goto bP
cj:
	aw = 1
	goto r
ck:
	aw = 0
	goto r
cl:
	aw = 0
	goto r
cn:
	aw = 0
	goto r
co:
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d5 = iQ + aV
	iR = *(*int32)(unsafe.Add(a, uint32(d5+8)))
	if iR != 0 {
		goto cp
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if d6 != 0 {
		T = d6
		goto ad
	}
	goto b
cp:
	iS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn5661(m, l0, iS, 1600, 8743571, 0)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	goto b
bQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d8 | 2
	goto bR
bS:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = iX + 1
	bW = 0
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, iY, bW, iZ, 11, bW)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	n = bW
	goto b7
bT:
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if f != 0 {
		goto cq
	}
cr:
	goto bU
cq:
	*(*int32)(unsafe.Add(a, uint32(f)+500)) = i1
	*(*int32)(unsafe.Add(a, uint32(f)+496)) = d9
	goto cr
bV:
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f != 0 {
		goto cs
	}
ct:
	goto bW
cs:
	*(*int32)(unsafe.Add(a, uint32(f)+508)) = i2
	*(*int32)(unsafe.Add(a, uint32(f)+504)) = ea
	goto ct
bX:
	m.StepsLeft = b - 1
	Fn5501(m, ed)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+80))
	ax = i6
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn5232(m, f, I)
	a = m.M
	b = m.StepsLeft
	goto ag
b0:
	m.StepsLeft = b - 1
	Fn6032(m, bY)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	aW = bX
	goto J
b1:
	m.StepsLeft = b - 1
	Fn5402(m, bZ)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto b2
b3:
	ei = 1
	goto b4
b5:
	ej = 0
	jm = *(*int32)(unsafe.Add(a, uint32(f)+84))
	m.StepsLeft = b - 1
	Fn5661(m, l0, ej, jm, 8465703, ej)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	goto b6
ah:
	aX = em + en*12
	*(*int32)(unsafe.Add(a, uint32(aX))) = n
	m.StepsLeft = b - 1
	eo = Fn5022(m, o)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = eo
	if eo == 0 {
		goto cu
	}
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = er + 1
	if n == eq {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if aY != 0 {
		goto cv
	}
cw:
	eu = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if eu == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ev = *(*int32)(unsafe.Add(a, uint32(ad)+44))
	if ev == 0 {
		goto cx
	}
	b6 = ev
	eB = eu
cy:
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+48))
	if eC == 0 {
		a0 = b6
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	m.StepsLeft = b - 1
	Fn5115(m, eC, 2955, e+8)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	a0 = b6
ai:
	az = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if az == 0 {
		goto g
	}
	jL = *(*int32)(unsafe.Add(a, uint32(az)+48))
	if jL == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	b7 = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	b8 = *(*int32)(unsafe.Add(a, uint32(az)+52))
	if b7 == b8 {
		goto cz
	}
	if b7 == 0 {
		goto cA
	}
	if b8 == 0 {
		goto cB
	}
	b9 = b7
	ca = b8
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if eD != jM {
		goto cD
	}
	eE = 1
	if eD != 0 {
		b9 = b9 + eE
		ca = ca + eE
		goto cC
	}
	aA = 1
s:
	if aA != 0 {
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(a0)+56))
	cc = *(*int32)(unsafe.Add(a, uint32(az)+56))
	if cb == cc {
		goto cE
	}
	if cb == 0 {
		goto cF
	}
	if cc == 0 {
		goto cG
	}
	cd = cb
	ce = cc
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if eF != jN {
		goto cI
	}
	eG = 1
	if eF != 0 {
		cd = cd + eG
		ce = ce + eG
		goto cH
	}
	aB = 1
t:
	if aB != 0 {
		goto g
	}
	jO = *(*int32)(unsafe.Add(a, uint32(az)+48))
	m.StepsLeft = b - 1
	Fn5115(m, jO, 2955, e+8)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = 1
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cf
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cf
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	if n == cf {
		goto aj
	}
	eH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if eH == 0 {
		goto aj
	}
	a1 = eH
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if jV == 1 {
		goto cK
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	if eI != 0 {
		a1 = eI
		goto cJ
	}
aj:
	eJ = 0
cL:
	m.StepsLeft = b - 1
	jW = Fn5660(m, l0, eJ)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if eK != 0 {
		goto cM
	}
cN:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jT
	*(*int32)(unsafe.Add(a, uint32(l0))) = jQ
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = jS
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = jR
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jU
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(j6+er*12)+8)) = 0
	T = n
	goto ad
b8:
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	em = jp
	en = ek
	goto ah
cc:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b0
	jv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	em = b1
	en = jv
	goto ah
b9:
	b0 = 8
	goto cb
cu:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = jx + 1
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ep = 0
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, jy, ep, jz, 11, ep)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5402(m, n)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto b
cv:
	if o == aY {
		goto u
	}
	if o == 0 {
		goto u
	}
	if aY == 0 {
		goto u
	}
	b2 = o
	b3 = aY
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if es != jC {
		goto u
	}
	et = 1
	if es != 0 {
		b2 = b2 + et
		b3 = b3 + et
		goto cO
	}
u:
	goto cw
cx:
	if ad == 0 {
		goto ak
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if ew == 0 {
		goto ak
	}
	aZ = ew
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if jD == 1 {
		goto cQ
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aZ)+24))
	if ex != 0 {
		aZ = ex
		goto cP
	}
ak:
	b4 = 0
cR:
	if b4 == 0 {
		goto g
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	ey = 0
	m.StepsLeft = b - 1
	b5 = Fn5397(m, ad, jE, ey, ey)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	if b5 == 0 {
		goto cS
	}
	eA = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if eA == 0 {
		a0 = b5
		goto ai
	}
	b6 = b5
	eB = eA
	goto cy
cQ:
	b4 = aZ
	goto cR
cS:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = jG + 1
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ez = 0
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, jH, ez, jI, 11, ez)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	goto g
cz:
	aA = 1
	goto s
cA:
	aA = 0
	goto s
cB:
	aA = 0
	goto s
cD:
	aA = 0
	goto s
cE:
	aB = 1
	goto t
cF:
	aB = 0
	goto t
cG:
	aB = 0
	goto t
cI:
	aB = 0
	goto t
cK:
	eJ = a1
	goto cL
cM:
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < jY {
		goto cT
	}
	eO = eK
cU:
	j4 = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[j4].(func(*base.Module, int32))(m, eO)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	goto cN
cT:
	eL = 0
	cg = eL
	eM = eL
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ+cg)))
	m.StepsLeft = b - 1
	Fn5343(m, j0)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	eN = eM + 1
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if eN < j2 {
		cg = cg + 4
		eM = eN
		goto cV
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eO = j3
	goto cU
bN:
	if T == 0 {
		goto al
	}
	eP = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if eP == 0 {
		goto al
	}
	a2 = eP
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if j7 == 1 {
		goto cX
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a2)+24))
	if eQ != 0 {
		a2 = eQ
		goto cW
	}
al:
	a3 = 0
cY:
	if a3 == 0 {
		goto cZ
	}
	ka = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ch = Fn5448(m, a3, ka, 1)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ch
	if ch == 0 {
		goto c0
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eS == 0 {
		q = d
		y = e
		goto e
	}
	m.StepsLeft = b - 1
	Fn5666(m, l0, a3, ch, eS)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	q = d
	y = e
	goto e
cX:
	a3 = a2
	goto cY
cZ:
	j8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn5661(m, l0, j8, 1, 8728461, 0)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	goto b
c0:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	kc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = kc + 1
	kd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	eR = 0
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, kd, eR, ke, 11, eR)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	goto b
ae:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ci == 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = T
	u = ci
am:
	eV = 0
	m.StepsLeft = b - 1
	Fn6010(m)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	cj = 0
	if base.B2i32(E == cj)|base.B2i32(u == cj) == cj {
		goto c2
	}
	ga = eV
c3:
	v = ga
c4:
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+140))
	switch mt {
	case 0:
		goto c5
	default:
	case 2:
		goto c6
	}
	my = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn5661(m, l0, my, 1612, 8732397, E)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	goto b
c1:
	m.StepsLeft = b - 1
	ae = Fn5544(m, T)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ae
	if ae == 0 {
		goto c7
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if eU == 0 {
		u = ae
		goto am
	}
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ae != 0 {
		goto c8
	}
c9:
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	u = kr
	goto am
c7:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	km = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = km + 1
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	eT = 0
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, kn, eT, ko, 11, eT)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	goto b
c8:
	*(*int32)(unsafe.Add(a, uint32(ae)+128)) = kq
	*(*int32)(unsafe.Add(a, uint32(ae)+132)) = eU
	goto c9
c2:
	eW = u + 136
	m.StepsLeft = b - 1
	Fn5486(m, eW)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn5546(m, E, u)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	if c == 0 {
		goto da
	}
	ky = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ky == 0 {
		goto db
	}
dc:
	kC = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = kC
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	switch kD - 9 {
	case 0, 1, 4, 23:
		goto de
	default:
	case 38:
		goto df
	}
	m.StepsLeft = b - 1
	cl = Fn5602(m, c)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	if cl == 0 {
		goto dg
	}
	kG = *(*int32)(unsafe.Add(a, uint32(c)))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(kG))))
	if kH != 40 {
		fJ = cl
		goto an
	}
	h = cl
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if kI != 40 {
		goto di
	}
	cm = eZ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm == 0 {
		goto dj
	}
	m.StepsLeft = b - 1
	e0 = Fn10596(m, cm)
	a = m.M
	b = m.StepsLeft
	e1 = 0
	if e1 < e0 {
		goto dk
	}
	e2 = e1
dl:
	cn = e2
dm:
	if cn != 0 {
		goto K
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if e3 == 0 {
		goto K
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if kM == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn5519(m, c)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	kO = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[kO].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
h:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fx != 0 {
		goto dn
	}
	fy = 0
do:
	if fy != 0 {
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cC == 0 {
		goto ao
	}
	lK = *(*int32)(unsafe.Add(a, uint32(cC)))
	if lK != 1 {
		goto L
	}
	fz = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if fz == 0 {
		goto L
	}
	lL = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 0 < lL {
		goto i
	}
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = 0
	if c == cD {
		bb = cD
		goto ap
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ba <= 0 {
		bb = cD
		goto ap
	}
	fA = 1
	fB = ba - fA
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ba != fA {
		goto dp
	}
	fD = 0
dq:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fD
	fE = fC + fB<<2
	lN = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	bb = lN
ap:
	if bb == 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn5523(m, bb)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	goto L
da:
	if u != 0 {
		goto dr
	}
ds:
	v = 0
	goto c4
dr:
	kv = *(*int32)(unsafe.Add(a, uint32(u)+132))
	kw = *(*int32)(unsafe.Add(a, uint32(u)+128))
	m.StepsLeft = b - 1
	Fn5484(m, kv, 0, kw, 12, eW)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	goto ds
i:
	fL = 0
	lX = *(*int32)(unsafe.Add(a, uint32(u)+140))
	if lX != 0 {
		cO = fL
		goto aq
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fM == 0 {
		goto ar
	}
	lY = *(*int32)(unsafe.Add(a, uint32(fM)))
	if lY == 1 {
		goto ar
	}
	fN = 0
	m.StepsLeft = b - 1
	Fn5657(m, c, 1902, 8729818, fN)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	cI = fN
dt:
	cJ = 0
	if c == cJ {
		be = cJ
		goto as
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bd <= 0 {
		be = cJ
		goto as
	}
	fT = 1
	fU = bd - fT
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bd != fT {
		goto du
	}
	fW = 0
dv:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fW
	fX = fV + fU<<2
	l5 = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	be = l5
as:
	if be == 0 {
		goto at
	}
	cK = 0
	bf = be
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if l6 != 1 {
		goto M
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if cL == 0 {
		goto M
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if l7 != 1 {
		goto M
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = *(*int32)(unsafe.Add(a, uint32(u)))
	if l9 == ma {
		cM = cK
		goto dx
	}
M:
	cM = cK + 1
dx:
	m.StepsLeft = b - 1
	Fn5523(m, bf)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	cN = 0
	if c == cN {
		bh = cN
		goto au
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bg <= 0 {
		bh = cN
		goto au
	}
	fY = 1
	fZ = bg - fY
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bg != fY {
		goto dy
	}
	f1 = 0
dz:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f1
	f2 = f0 + fZ<<2
	md = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = 0
	bh = md
au:
	if bh != 0 {
		cK = cM
		bf = bh
		goto dw
	}
	if cM == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn5657(m, c, 1903, 8738800, 0)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
at:
	mf = *(*int32)(unsafe.Add(a, uint32(u)+140))
	if mf == 0 {
		goto dA
	}
	m.StepsLeft = b - 1
	Fn5523(m, cI)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	cO = fL
aq:
	if c != 0 {
		goto dB
	}
dC:
	ga = cO
	goto c3
db:
	kz = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	eX = m.T0[kz].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eX
	if eX != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
		goto dc
	}
	m.StepsLeft = b - 1
	Fn5519(m, c)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	goto i
an:
	m.StepsLeft = b - 1
	Fn5658(m, c, fJ)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = lU
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	switch lV {
	case 0:
		goto i
	default:
	case 9, 10, 13, 32:
		goto dE
	}
	m.StepsLeft = b - 1
	Fn5520(m, c, 7)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	goto i
df:
	m.StepsLeft = b - 1
	Fn5571(m, c)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	fJ = eV
	goto an
de:
	eY = ck + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = eY
	ck = eY
	goto dd
dg:
	m.StepsLeft = b - 1
	Fn5520(m, c, 7)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	goto i
di:
	kJ = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[kJ].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5520(m, c, 7)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	goto h
K:
	kQ = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	l = m.T0[kQ].(func(*base.Module, int32) int32)(m, cn+1)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	if l != 0 {
		goto dF
	}
	m.StepsLeft = b - 1
	Fn5519(m, c)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	lk = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[lk].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	goto h
dj:
	cn = 0
	goto dm
dk:
	e2 = e0
	goto dl
v:
	lG = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[lG].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	lI = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[lI].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	goto h
av:
	m.StepsLeft = b - 1
	Fn5658(m, c, fw)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fk
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fj
	goto v
dG:
	if fq != 61 {
		goto dH
	}
	aD = cB
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	fu = ly - 9
	fv = 0
	if base.B2i32(23 < uint32(fu))|base.B2i32(int32(1)<<(uint(fu)%32)&8388627 == fv) == fv {
		goto dJ
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	lA = Fn5541(m, lz, a9, aD)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if lA < 0 {
		goto dK
	}
dL:
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cy
	lD = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[lD].(func(*base.Module, int32))(m, a9)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	goto v
dM:
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cy
	lm = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[lm].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	lo = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[lo].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5520(m, c, 16)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	goto h
dF:
	kS = *(*int32)(unsafe.Add(a, uint32(c)))
	J = 1
	af = kS
	ag = l
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	switch a4 - 40 {
	case 0:
		goto dN
	case 1:
		goto dO
	default:
	}
	if a4 == 94 {
		goto dP
	}
	if a4 != 0 {
		aC = a4
		ah = J
		goto l
	}
	e4 = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(e4)
	if J == e4 {
		goto N
	}
	kT = *(*int32)(unsafe.Add(a, uint32(c)))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(kT))))
	if kU != 0 {
		goto N
	}
	kV = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[kV].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	kX = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[kX].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5520(m, c, 16)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	goto h
N:
	fa = 8468951
	if h == fa {
		goto dQ
	}
	if h == 0 {
		goto dR
	}
	cp = h
	cq = fa
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if fb != k3 {
		goto dT
	}
	fc = 1
	if fb != 0 {
		cp = cp + fc
		cq = cq + fc
		goto dS
	}
	a5 = 1
O:
	if a5 == 0 {
		goto dU
	}
dV:
	oH = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(ct)+68)) = 4294967297
	k5 = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = k5
	m.StepsLeft = b - 1
	Fn5607(m, c)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = oH
	goto v
dW:
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
	k2 = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(k2)
	goto N
l:
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aC)
	e8 = ag + 1
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if k1 == 0 {
		J = ah
		af = co
		ag = e8
		goto aw
	}
	e9 = co + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e9
	J = ah
	af = e9
	ag = e8
	goto aw
dP:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if base.B2i32(uint32(e6-40) < 2)|base.B2i32(e6 == 94) == 0 {
		goto dX
	}
	e7 = af + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e7
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	aC = k0
	ah = J
	goto l
dN:
	aC = 40
	ah = J + 1
	goto l
dO:
	e5 = J - 1
	if e5 == 0 {
		goto dW
	}
	aC = 41
	ah = e5
	goto l
dX:
	aC = 94
	ah = J
	goto l
dY:
	fg = 8418064
	if h == fg {
		goto dZ
	}
	if h == 0 {
		goto d0
	}
	cu = h
	cv = fg
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if fh != k7 {
		goto d2
	}
	fi = 1
	if fh != 0 {
		cu = cu + fi
		cv = cv + fi
		goto d1
	}
	a7 = 1
P:
	if a7 != 0 {
		goto d3
	}
	fm = 8443007
	if h == fm {
		goto d4
	}
	if h == 0 {
		goto d5
	}
	cw = h
	cx = fm
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if fn != lg {
		goto d7
	}
	fo = 1
	if fn != 0 {
		cw = cw + fo
		cx = cx + fo
		goto d6
	}
	a8 = 1
Q:
	if a8 != 0 {
		goto d8
	}
	m.StepsLeft = b - 1
	Fn5657(m, c, 1900, 8757775, h)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	goto v
dQ:
	a5 = 1
	goto O
dR:
	a5 = 0
	goto O
dT:
	a5 = 0
	goto O
dU:
	fd = 8677135
	if h == fd {
		goto d9
	}
	if h == 0 {
		goto ea
	}
	cr = h
	cs = fd
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if fe != k4 {
		goto ec
	}
	ff = 1
	if fe != 0 {
		cr = cr + ff
		cs = cs + ff
		goto eb
	}
	a6 = 1
R:
	if a6 == 0 {
		goto dY
	}
	goto dV
d9:
	a6 = 1
	goto R
ea:
	a6 = 0
	goto R
ec:
	a6 = 0
	goto R
dZ:
	a7 = 1
	goto P
d0:
	a7 = 0
	goto P
d2:
	a7 = 0
	goto P
d3:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if k8 == 47 {
		goto ed
	}
	m.StepsLeft = b - 1
	fl = Fn5602(m, c)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	if fl != 0 {
		fw = fl
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fk
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fj
	lb = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[lb].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	ld = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[ld].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5520(m, c, 7)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	goto h
ed:
	m.StepsLeft = b - 1
	Fn5571(m, c)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	fw = 0
	goto av
d4:
	a8 = 1
	goto Q
d5:
	a8 = 0
	goto Q
d7:
	a8 = 0
	goto Q
d8:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	a9 = Fn5601(m, c)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	if a9 == 0 {
		goto dM
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)))
	cA = fp
	cB = fp + 1
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	fr = fq - 9
	if base.B2i32(23 < uint32(fr))|base.B2i32(int32(1)<<(uint(fr)%32)&8388627 == 0) != 0 {
		goto dG
	}
	fs = 1
	ft = cA + fs
	*(*int32)(unsafe.Add(a, uint32(c))) = ft
	cA = ft
	cB = cB + fs
	goto ee
dH:
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cy
	lr = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[lr].(func(*base.Module, int32))(m, a9)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	lt = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[lt].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	lv = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[lv].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5520(m, c, 16)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	goto h
dJ:
	aD = aD + 1
	goto dI
dK:
	m.StepsLeft = b - 1
	Fn5519(m, c)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	goto dL
dn:
	fy = base.B2i32(fx != 1900)
	goto do
ao:
	lP = *(*int32)(unsafe.Add(a, uint32(c)))
	cE = lP
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	fF = lQ - 9
	fG = 0
	if base.B2i32(23 < uint32(fF))|base.B2i32(int32(1)<<(uint(fF)%32)&8388627 == fG) == fG {
		goto eg
	}
	m.StepsLeft = b - 1
	fI = Fn5602(m, c)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	if fI != 0 {
		h = fI
		goto dh
	}
	goto i
dp:
	lM = *(*int32)(unsafe.Add(a, uint32(fC+ba<<2-8)))
	fD = lM
	goto dq
eg:
	fH = cE + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fH
	cE = fH
	goto ef
dE:
	fK = cF + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fK
	cF = fK
	goto dD
ar:
	cG = 0
	if c == cG {
		cH = cG
		goto ax
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bc <= 0 {
		cH = cG
		goto ax
	}
	fO = 1
	fP = bc - fO
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bc != fO {
		goto eh
	}
	fR = 0
ei:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fR
	fS = fQ + fP<<2
	l3 = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = 0
	cH = l3
ax:
	cI = cH
	goto dt
eh:
	l2 = *(*int32)(unsafe.Add(a, uint32(fQ+bc<<2-8)))
	fR = l2
	goto ei
du:
	l4 = *(*int32)(unsafe.Add(a, uint32(fV+bd<<2-8)))
	fW = l4
	goto dv
dy:
	mc = *(*int32)(unsafe.Add(a, uint32(f0+bg<<2-8)))
	f1 = mc
	goto dz
dA:
	cO = cI
	goto aq
dB:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if f3 != 0 {
		goto ej
	}
ek:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if f9 != 0 {
		goto el
	}
em:
	mq = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[mq].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	goto dC
ej:
	mh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < mh {
		goto en
	}
	f8 = f3
eo:
	mn = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[mn].(func(*base.Module, int32))(m, f8)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	goto ek
en:
	f4 = 0
	cP = 0
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f5 = *(*int32)(unsafe.Add(a, uint32(mi+cP)))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f6 != 0 {
		goto eq
	}
	m.StepsLeft = b - 1
	Fn5523(m, f5)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
er:
	f7 = f4 + 1
	ml = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f7 < ml {
		f4 = f7
		cP = cP + 4
		goto ep
	}
	mm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f8 = mm
	goto eo
eq:
	m.StepsLeft = b - 1
	Fn5526(m, f6, f5)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	goto er
el:
	m.StepsLeft = b - 1
	Fn5522(m, f9)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	goto em
c5:
	if v == 0 {
		q = d
		y = e
		goto e
	}
	gc = *(*int32)(unsafe.Add(a, uint32(v)))
	gd = 0
	if base.B2i32(9 < uint32(gc))|base.B2i32(int32(1)<<(uint(gc)%32)&797 == gd) == gd {
		goto es
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cQ == 0 {
		goto S
	}
	ge = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if ge <= 0 {
		goto S
	}
	mD = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	gf = ge
	cR = mD
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cR)))
	if gg == 0 {
		goto T
	}
	bi = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	if 20 < uint32(bi) {
		goto T
	}
	if int32(1)<<(uint(bi)%32)&1825792 == 0 {
		goto eu
	}
	mH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn5661(m, l0, mH, 1613, 8732256, E)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5523(m, v)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	q = d
	y = e
	goto e
c6:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = mu + 1
	mv = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	gb = 0
	mw = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, mv, gb, mw, 11, gb)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	goto b
es:
	mA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn5661(m, l0, mA, 1613, 8732332, E)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5523(m, v)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	goto b
S:
	mK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = 0
	mL = *(*int32)(unsafe.Add(a, uint32(v)))
	if mL != 1 {
		bl = aE
		goto U
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aF == 0 {
		bl = aE
		goto U
	}
	mM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if mM <= 0 {
		bl = aE
		goto U
	}
	ai = 0
	cS = aE
	aj = aE
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = cS << 2
	mN = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(gi+mN)))
	if ak == 0 {
		aG = ai
		am = aj
		goto w
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if 13 < uint32(gj) {
		goto ay
	}
	gk = int32(1) << (uint(gj) % 32)
	if gk&410 != 0 {
		gn = ak
		goto az
	}
	if gk&8704 == 0 {
		goto ay
	}
	if ak == 0 {
		goto aA
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if gl == 0 {
		goto aA
	}
	bj = gl
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mO = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if mO == 1 {
		goto ex
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	if gm != 0 {
		bj = gm
		goto ew
	}
aA:
	cT = 0
ey:
	if cT != 0 {
		gn = cT
		goto az
	}
	mP = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP+gi)))
	m.StepsLeft = b - 1
	Fn5661(m, l0, mQ, 1, 8728461, 0)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	aG = ai
	am = aj
w:
	gq = cS + 1
	mV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if gq < mV {
		ai = aG
		cS = gq
		aj = am
		goto ev
	}
	bl = am
U:
	gr = bl
ez:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gr
	m.StepsLeft = b - 1
	Fn5523(m, v)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	q = d
	y = e
	goto e
T:
	gh = gf - 1
	if gh != 0 {
		gf = gh
		cR = cR + 4
		goto et
	}
	goto S
eu:
	if bi == 2 {
		goto bK
	}
	if bi != 18 {
		goto T
	}
	mE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn5661(m, l0, mE, 1613, 8732362, E)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5523(m, v)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	q = d
	y = e
	goto e
ay:
	m.StepsLeft = b - 1
	Fn5661(m, l0, ak, 1613, 8729383, 0)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	aG = ai
	am = aj
	goto w
az:
	m.StepsLeft = b - 1
	al = Fn5667(m, l0, gn, 0, mK)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	if al != 0 {
		goto eA
	}
	m.StepsLeft = b - 1
	Fn5400(m, aj)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	gr = 0
	goto ez
ex:
	cT = bj
	goto ey
eA:
	if ai == 0 {
		goto eB
	}
	bk = ai
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bk)+24))
	if gp != 0 {
		bk = gp
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = bk
	aG = al
	am = aj
	goto w
eB:
	aG = al
	am = al
	goto w
aB:
	X = an
	Y = -1
	Z = gA
	aa = p
	goto k
eD:
	oe = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn5661(m, l0, oe, 1610, 8743510, an)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	goto aB
x:
	m.StepsLeft = b - 1
	Fn5664(m, l0)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	N = k
	O = -1
	P = F
	Q = G
	R = g
	goto f
aQ:
	mZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < mZ {
		goto eE
	}
eF:
	gz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if gz == 0 {
		k = p
		goto y
	}
	m.StepsLeft = b - 1
	an = Fn5663(m, l0, gz, 8529183)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	if an == 0 {
		k = p
		goto y
	}
	gA = 0
	m.StepsLeft = b - 1
	cX = Fn5240(m, an, gA, B+12)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	switch cX {
	case 0:
		k = an
		goto y
	case 1:
		goto eG
	case 2:
		goto eH
	default:
	}
	if cX == 32 {
		goto eD
	}
eG:
	nd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn5661(m, l0, nd, cX, 8745701, 0)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5664(m, l0)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	X = k
	Y = gY
	Z = gZ
	aa = g
	goto k
V:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = da
	X = c8
	Y = 0
	Z = c9
	aa = db
	goto k
eE:
	gs = p
	bm = dU
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(m0+bm+4)))
	if U == cU {
		goto eJ
	}
	if U == 0 {
		goto eK
	}
	if cU == 0 {
		goto eL
	}
	cV = U
	cW = cU
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if gt != m1 {
		goto eN
	}
	gu = 1
	if gt != 0 {
		cV = cV + gu
		cW = cW + gu
		goto eM
	}
	aH = 1
z:
	if aH != 0 {
		goto eO
	}
	gy = gs + 1
	na = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if gy < na {
		gs = gy
		bm = bm + 8
		goto eI
	}
	goto eF
eJ:
	aH = 1
	goto z
eK:
	aH = 0
	goto z
eL:
	aH = 0
	goto z
eN:
	aH = 0
	goto z
eO:
	gv = 0
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3+bm)))
	m.StepsLeft = b - 1
	gw = Fn5404(m, m2, m4)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	if gw != 0 {
		c8 = p
		c9 = gv
		da = gw
		db = p
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = m6 + 1
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	gx = 0
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, m7, gx, m8, 11, gx)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	c8 = p
	c9 = gv
	da = 0
	db = p
	goto V
y:
	m.StepsLeft = b - 1
	g = Fn6045(m)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	if g == 0 {
		goto eP
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if gC != 0 {
		goto eQ
	}
eR:
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if gD != 0 {
		goto eS
	}
eT:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if g == 0 {
		goto aD
	}
	nq = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if nq != 0 {
		goto eU
	}
	V = 1
	*(*int32)(unsafe.Add(a, uint32(g)+288)) = K & V
	gE = int32(uint32(K) >> (uint(V) % 32))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gE & V
	*(*int32)(unsafe.Add(a, uint32(g)+268)) = int32(uint32(K)>>7) & V
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = int32(uint32(K)>>4) & V
	nr = *(*int32)(unsafe.Add(a, uint32(g)+360))
	*(*int32)(unsafe.Add(a, uint32(g)+360)) = nr&8087648 | K&133921791
	gF = 8
	*(*int32)(unsafe.Add(a, uint32(g)+276)) = gE&6 | int32(uint32(K)>>24)&gF
	gG = K ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+364)) = int32(uint32(gG)>>12) & V
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = int32(uint32(gG)>>(uint(gF)%32)) & V
aD:
	bn = 0
	m.StepsLeft = b - 1
	F = Fn6034(m, g, U, bn, 6)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	if F == 0 {
		goto eV
	}
	cZ = -1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if W == 0 {
		N = k
		O = cZ
		P = F
		Q = bn
		R = g
		goto f
	}
	gI = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if gI != 0 {
		goto eW
	}
eX:
	nv = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = nv
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = gJ
	nw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	G = Fn5404(m, nw, gJ)
	a = m.M
	b = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	if G == 0 {
		gY = cZ
		gZ = F
		goto aC
	}
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gK = Fn5289(m, W, 4096)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	if 0 < gK {
		goto eY
	}
	if gK < 0 {
		goto eZ
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	c1 = 0
	if c0 == c1 {
		bp = c1
		goto aE
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+20)))
	if nA&3 != 0 {
		bp = c1
		goto aE
	}
	nB = *(*int32)(unsafe.Add(a, uint32(c0)))
	bp = nB
aE:
	c2 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	c3 = 0
	if c2 == c3 {
		ao = c3
		goto aF
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+20)))
	if nC&3 != 0 {
		ao = c3
		goto aF
	}
	nD = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	ao = nD
aF:
	if 0 < ao {
		goto e0
	}
e1:
	m.StepsLeft = b - 1
	nQ = Fn5461(m, G, bp, ao)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	if nQ < 0 {
		goto e2
	}
e3:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aL <= nT {
		goto e4
	}
e5:
	nX = *(*int32)(unsafe.Add(a, uint32(G)+40))
	m.StepsLeft = b - 1
	gU = Fn5022(m, nX)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(nZ+n0<<3))) = gU
	n1 = *(*int32)(unsafe.Add(a, uint32(G)+40))
	if gU != 0 {
		goto e6
	}
	gV = n1
e7:
	if gV != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	gW = Fn5022(m, U)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(n3+gX<<3)+4)) = gW
	if gW == 0 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gX + 1
	c8 = k
	c9 = F
	da = G
	db = g
	goto V
eH:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = nf + 1
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	gB = 0
	nh = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, ng, gB, nh, 11, gB)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	k = an
	goto y
eP:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	nk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = nk + 1
	cY = 0
	nl = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, nl, cY, nm, 11, cY)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	X = k
	Y = -1
	Z = cY
	aa = 0
	goto k
eQ:
	no = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if g != 0 {
		goto e9
	}
fa:
	goto eR
e9:
	*(*int32)(unsafe.Add(a, uint32(g)+500)) = no
	*(*int32)(unsafe.Add(a, uint32(g)+496)) = gC
	goto fa
eS:
	np = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g != 0 {
		goto fb
	}
fc:
	goto eT
fb:
	*(*int32)(unsafe.Add(a, uint32(g)+508)) = np
	*(*int32)(unsafe.Add(a, uint32(g)+504)) = gD
	goto fc
eU:
	m.StepsLeft = b - 1
	Fn5232(m, g, K)
	a = m.M
	b = m.StepsLeft
	goto aD
eV:
	aI = -1
	aJ = 0
	bo = *(*int32)(unsafe.Add(a, uint32(g)+84))
	switch bo {
	case 0:
		N = k
		O = aI
		P = aJ
		Q = bn
		R = g
		goto f
	case 1:
		goto aG
	case 2:
		gY = aI
		gZ = aJ
		goto aC
	default:
	}
	switch bo - 1524 {
	case 0, 19:
		N = k
		O = aI
		P = aJ
		Q = bn
		R = g
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto aG
	default:
	}
	if bo == 1500 {
		X = k
		Y = aI
		Z = aJ
		aa = g
		goto k
	}
aG:
	gH = 0
	m.StepsLeft = b - 1
	Fn5661(m, l0, gH, bo, 8466307, gH)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	X = k
	Y = aI
	Z = aJ
	aa = g
	goto k
eW:
	m.StepsLeft = b - 1
	Fn5245(m, gI)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	goto eX
eZ:
	gL = *(*int32)(unsafe.Add(a, uint32(W)+28))
	if gL == 2 {
		goto x
	}
	gM = 0
	m.StepsLeft = b - 1
	Fn5661(m, l0, gM, gL, 8466318, gM)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	N = k
	O = cZ
	P = F
	Q = G
	R = g
	goto f
e0:
	bq = 0
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ao - bq
	w = bq + bp
	L = B + 8
	c4 = 0
	if base.B2i32(w == c4)|base.B2i32(L == c4) == c4 {
		goto fe
	}
	if L == 0 {
		goto ff
	}
c:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
ff:
	c6 = -1
aH:
	x = c6
W:
	if x < 0 {
		goto aI
	}
	if uint32(x) <= 255 {
		goto fg
	}
	if base.B2i32(uint32(x) < 55296)|base.B2i32(uint32(x-57344) < 8190)|base.B2i32(uint32(x-65536) < 1048576) != 0 {
		goto X
	}
aI:
	nN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn5661(m, l0, nN, 1608, 8737058, U)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	N = k
	O = -1
	P = F
	Q = G
	R = g
	goto f
X:
	nP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gR = nP + bq
	if gR < ao {
		bq = gR
		goto fd
	}
	goto e1
fe:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	br = aK & 255
	bs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 0 <= aK {
		goto fh
	}
	if bs < 2 {
		goto c
	}
	nE = int32(*(*int8)(unsafe.Add(a, uint32(w)+1)))
	if -65 < nE {
		goto c
	}
	if uint32(aK) <= 4294967263 {
		goto fi
	}
	if bs == 2 {
		goto c
	}
	nG = int32(*(*int8)(unsafe.Add(a, uint32(w)+2)))
	if -65 < nG {
		goto c
	}
	if uint32(aK) <= 4294967279 {
		goto fj
	}
	if uint32(bs) < 4 {
		goto c
	}
	nJ = int32(*(*int8)(unsafe.Add(a, uint32(w)+3)))
	if -65 < nJ {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 4
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	gP = br<<18&1835008 | nK&63<<12
	if uint32(gP-1114112) < 4293918720 {
		goto c
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	gQ = 63
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	x = nL&gQ | nM&gQ<<6 | gP
	goto W
fh:
	if bs <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	x = br
	goto W
fi:
	if uint32(aK) < 4294967234 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 2
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	x = br<<6&1984 | nF&63
	goto W
fj:
	*(*int32)(unsafe.Add(a, uint32(L))) = 3
	gN = br << 12 & 61440
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	c5 = gN | nH&63<<6
	if uint32(c5) < 2048 {
		goto c
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	gO = c5 | nI&63
	if uint32(c5) < 55296 {
		c6 = gO
		goto aH
	}
	if uint32(gN) < 57344 {
		goto c
	}
	c6 = gO
	goto aH
fg:
	if 31 < uint32(x) {
		goto X
	}
	if base.B2i32(int32(1)<<(uint(x)%32)&9728 == 0)|base.B2i32(13 < uint32(x)) != 0 {
		goto aI
	}
	goto X
e2:
	m.StepsLeft = b - 1
	Fn5664(m, l0)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	goto e3
e4:
	if aL <= 0 {
		goto fk
	}
	if 268435455 < uint32(aL) {
		goto x
	}
	gS = 1
	c7 = int32(uint32(aL+gS)>>(uint(gS)%32)) + aL
fl:
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	nV = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = b - 1
	gT = m.T0[nV].(func(*base.Module, int32, int32) int32)(m, nU, c7<<3)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	if gT == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = gT
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c7
	goto e5
fk:
	c7 = 8
	goto fl
e6:
	gV = 0
	goto e7
e8:
	m.StepsLeft = b - 1
	Fn5664(m, l0)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n7 = *(*int32)(unsafe.Add(a, uint32(n5+n6<<3)))
	n8 = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[n8].(func(*base.Module, int32))(m, n7)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	N = k
	O = -1
	P = F
	Q = G
	R = g
	goto f
A:
	oB = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5661(m, l0, bP, 1604, 8742980, oB)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	q = d
	y = e
	goto e
m:
	hf = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if hf != 0 {
		C = hf
		goto aR
	}
	goto A
aS:
	bt = 1
	goto B
aT:
	bt = 0
	goto B
aV:
	bt = 0
	goto B
aW:
	bu = 1
	goto C
aX:
	bu = 0
	goto C
aZ:
	bu = 0
	goto C
a0:
	os = *(*int32)(unsafe.Add(a, uint32(C)+36))
	di = *(*int32)(unsafe.Add(a, uint32(os)+8))
	g7 = 8562060
	if di == g7 {
		goto fm
	}
	if di == 0 {
		goto fn
	}
	dj = di
	dk = g7
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if g8 != ot {
		goto fp
	}
	g9 = 1
	if g8 != 0 {
		dj = dj + g9
		dk = dk + g9
		goto fo
	}
	bv = 1
Y:
	if bv == 0 {
		goto m
	}
	goto a1
fm:
	bv = 1
	goto Y
fn:
	bv = 0
	goto Y
fp:
	bv = 0
	goto Y
a2:
	ov = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if ov == 0 {
		goto fq
	}
	ow = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ox = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	oy = Fn5667(m, l0, C, 1, ox)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ow < oA {
		goto fr
	}
	hb = 0
fs:
	hc = oy
	hd = hb
ft:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = hc
	he = hd
	goto a3
fq:
	ha = 0
	hc = ha
	hd = ha
	goto ft
fr:
	hb = -1
	goto fs
}
func Fn5667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, P, Q, u, v, d, w, k, R, S, h, c, e, aq, ar, x int32
	var T, y, z, U, as, V, n, at, A, W, B, C, X, au, Y, o int32
	var av, D, Z, E, F, aa, aw, ab, p, ac, ax, ad, q, r, s, ay int32
	var f, az, aA, G, ae, aB, g, aC, aD, H, aE, af, l, i, ag, ah int32
	var I, ai, J, j, K, aj, L, N, ak, al, am, an, aF, aG, ao, aH int32
	var aI, ap, aJ, O int32
	t = 0
	if l2 != 0 {
		goto n
	}
	Q = l1
o:
	u = 0
	v = Q
	d = t
	w = t
	k = t
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 0
	S = base.B2i32(k == R) & base.B2i32(l3 != R)
	h = u
	c = v
	e = w
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch aq - 1 {
	case 0:
		goto q
	default:
	case 8, 13:
		l = h
		i = e
		goto b
	}
c:
	aB = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	g = Fn5442(m, c, aB, d, 2)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if g == 0 {
		an = e
		goto i
	}
	if h != 0 {
		goto r
	}
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
j:
	if S != 0 {
		goto s
	}
t:
	if e != 0 {
		goto u
	}
	H = g
v:
	aE = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if aE != 5 {
		goto w
	}
x:
	l = g
	i = H
b:
	if l1 == c {
		O = i
		goto d
	}
	ag = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if ag != 0 {
		h = l
		c = ag
		e = i
		goto p
	}
	I = l
	J = c
	K = d
	L = k
	ah = I
	ai = J
	j = K
	aj = L
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 0 {
		goto z
	}
A:
	N = *(*int32)(unsafe.Add(b, uint32(ai)+20))
	if N == l1 {
		O = i
		goto d
	}
	ak = aj - 1
	al = *(*int32)(unsafe.Add(b, uint32(j)+20))
	am = *(*int32)(unsafe.Add(b, uint32(N)+24))
	if am == 0 {
		I = j
		J = N
		K = al
		L = ak
		ah = I
		ai = J
		j = K
		aj = L
		goto y
	}
	u = j
	v = am
	d = al
	w = i
	k = ak
	goto h
d:
	m.StepsLeft = a
	return O
k:
	O = 0
	goto d
n:
	P = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if P == 0 {
		goto k
	}
	Q = P
	goto o
B:
	u = 0
	v = af
	d = g
	w = H
	k = k + 1
	goto h
l:
	m.StepsLeft = a - 1
	Fn5400(m, ap)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto k
i:
	*(*int64)(unsafe.Add(b, uint32(l0)+44)) = 8589934593
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = aF + 1
	aG = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	ao = 0
	aH = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn5484(m, aG, ao, aH, 11, ao)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ap = an
	goto l
q:
	ar = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if ar == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+8))
	T = 8562020
	if x == T {
		goto C
	}
	if x == 0 {
		goto D
	}
	y = x
	z = T
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if U != as {
		goto F
	}
	V = 1
	if U != 0 {
		y = y + V
		z = z + V
		goto E
	}
	n = 1
e:
	if n == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(b, uint32(c)+36))
	A = *(*int32)(unsafe.Add(b, uint32(at)+8))
	W = 8562028
	if A == W {
		goto G
	}
	if A == 0 {
		goto H
	}
	B = A
	C = W
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if X != au {
		goto J
	}
	Y = 1
	if X != 0 {
		B = B + Y
		C = C + Y
		goto I
	}
	o = 1
f:
	if o == 0 {
		goto K
	}
L:
	m.StepsLeft = a - 1
	ac = Fn5662(m, l0, c)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if ac == 0 {
		ap = e
		goto l
	}
	ad = *(*int32)(unsafe.Add(b, uint32(ac)+16))
	if ad == 0 {
		l = h
		i = e
		goto b
	}
	q = h
	r = ad
	s = e
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn5442(m, r, ay, d, 1)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if f == 0 {
		an = s
		goto i
	}
	if q != 0 {
		goto N
	}
	if d == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = f
m:
	if S != 0 {
		goto O
	}
P:
	if s != 0 {
		goto Q
	}
	G = f
R:
	ae = *(*int32)(unsafe.Add(b, uint32(r)+24))
	if ae != 0 {
		q = f
		r = ae
		s = G
		goto M
	}
	l = f
	i = G
	goto b
C:
	n = 1
	goto e
D:
	n = 0
	goto e
F:
	n = 0
	goto e
G:
	o = 1
	goto f
H:
	o = 0
	goto f
J:
	o = 0
	goto f
K:
	av = *(*int32)(unsafe.Add(b, uint32(c)+36))
	D = *(*int32)(unsafe.Add(b, uint32(av)+8))
	Z = 8562060
	if D == Z {
		goto S
	}
	if D == 0 {
		goto T
	}
	E = D
	F = Z
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if aa != aw {
		goto V
	}
	ab = 1
	if aa != 0 {
		E = E + ab
		F = F + ab
		goto U
	}
	p = 1
g:
	if p == 0 {
		goto c
	}
	goto L
S:
	p = 1
	goto g
T:
	p = 0
	goto g
V:
	p = 0
	goto g
a:
	m.StepsLeft = a
	return 0
N:
	*(*int32)(unsafe.Add(b, uint32(f)+28)) = q
	*(*int32)(unsafe.Add(b, uint32(q)+24)) = f
	goto m
O:
	m.StepsLeft = a - 1
	Fn5666(m, l0, r, f, l3)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto P
Q:
	G = s
	goto R
r:
	*(*int32)(unsafe.Add(b, uint32(g)+28)) = h
	*(*int32)(unsafe.Add(b, uint32(h)+24)) = g
	goto j
s:
	m.StepsLeft = a - 1
	Fn5666(m, l0, c, g, l3)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto t
u:
	H = e
	goto v
w:
	af = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if af != 0 {
		goto B
	}
	goto x
z:
	*(*int32)(unsafe.Add(b, uint32(j)+16)) = ah
	goto A
}
func Fn5690(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, at, e, au, D, av, E, aw, ax, ay, az, F, aA, aB, r, G int32
	var s, t, H, aC, I, o, aD, u, J, v, w, K, aE, L, p, aF int32
	var N, aG, aH, aI, f, aJ, O, aK, P, aL, aM, aN, aO, i, Q, x int32
	var R, aP, aQ, aR, aS, aT, S, aU, aV, aW, aX, aY, T, U, V, j int32
	var aZ, a0, c, k, y, a1, W, X, a2, Y, Z, a3, z, a4, a5, a6 int32
	var aa, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var ab, bm, bn, bo, ac, bp, ad, bq, ae, br, bs, bt, bu, bv, bw, af int32
	var bx, by, bz, ag, bA, bB, ah, bC, bD, bE, bF, bG, bH, ai, bI, bJ int32
	var bK, bL, bM, bN, bO, aj, bP, bQ, bR, bS, bT, bU, ak, bV, al, bW int32
	var bX, bY, am, bZ, b0, b1, b2, b3, b4, an, b5, b6, b7, b8, b9, ca int32
	var ao, cb, A, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, d, l, ap, aq, ar, as, g, h, B int32
	var n, q int64
	_, _, _, _, _, _ = aP, aR, aU, bu, b2, b8
	C = 0
	at = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	e = m.T0[at].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	az = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = F
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aA == F {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aB != 1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = 8476090
	if r == G {
		goto m
	}
	if r == 0 {
		goto n
	}
	s = r
	t = G
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if H != aC {
		goto p
	}
	I = 1
	if H != 0 {
		s = s + I
		t = t + I
		goto o
	}
	o = 1
f:
	if o == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	J = 8679737
	if u == J {
		goto q
	}
	if u == 0 {
		goto r
	}
	v = u
	w = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if K != aE {
		goto t
	}
	L = 1
	if K != 0 {
		v = v + L
		w = w + L
		goto s
	}
	p = 1
g:
	if p == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	N = Fn5694(m, l0, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	if N != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5668(m, e)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
l:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if D == 0 {
		goto u
	}
	E = C
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aw + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, D, E, ax, 18, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
u:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = av
	goto v
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = az
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if S == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aU = Fn5696(m, l0, S, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aW&128 != 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	T = 0
	m.StepsLeft = b - 1
	Fn5697(m, l0, aY, T)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if V == T {
		goto e
	}
	j = V
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aZ == -1 {
		goto x
	}
y:
	c = j
	k = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	switch y {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 9:
		goto H
	case 11, 13:
		goto I
	case 15, 16:
		goto J
	case 17:
		goto K
	case 18:
		goto L
	case 19:
		goto M
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ck = Fn5698(m, l0, cj, 16, y)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d = ck
b:
	l = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k == -1 {
		goto N
	}
	if d == -1 {
		goto O
	}
	if k == 0 {
		goto P
	}
	if d == 0 {
		g = l
		h = k
		goto c
	}
	ap = -1
	aq = 2
	if d == aq {
		goto Q
	}
	ar = ap
R:
	if k != 2 {
		goto S
	}
	as = ar
T:
	g = l
	h = as
c:
	if g != 0 {
		c = g
		k = h
		goto z
	}
e:
	m.StepsLeft = b
	return e
d:
	aI = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	f = m.T0[aI].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if f == 0 {
		goto U
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	m.StepsLeft = b - 1
	aR = Fn5695(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto h
m:
	o = 1
	goto f
n:
	o = 0
	goto f
p:
	o = 0
	goto f
q:
	p = 1
	goto g
r:
	p = 0
	goto g
t:
	p = 0
	goto g
U:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == 0 {
		goto W
	}
	P = C
X:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aL + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, O, P, aM, 18, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = b - 1
	Fn5668(m, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
W:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = aK
	goto X
V:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Q == 0 {
		goto Y
	}
	x = Q
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if R != 0 {
		x = R
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	m.StepsLeft = b - 1
	aP = Fn5695(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	goto aa
ab:
	B = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = B
	if B != 0 {
		j = B
		goto w
	}
	goto e
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if a0 != 0 {
		goto ab
	}
	goto y
ac:
	d = base.I32_extend16_s(z + 15)
	goto b
j:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = cp
	h = -1
	goto c
ad:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, cm, 1016, 8736655, cn, 0)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto j
K:
	m.StepsLeft = b - 1
	Fn5701(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ch = Fn5698(m, l0, cf, 16, cg)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d = ch
	goto b
A:
	A = 0
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5687(m, l0, cc, 1090, 8726173, A, A)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	d = A
	goto b
C:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, ca, 1095, 8728066, ao, ao)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d = 2
	goto b
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, b4, 1096, 8739884, an, an)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	b8 = Fn5698(m, l0, b6, 16, b7)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	d = 1
	goto b
E:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bY, 1089, 8745361, am, am)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	b2 = Fn5698(m, l0, b0, 16, b1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d = 1
	goto b
B:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ak != 0 {
		goto ae
	}
af:
	al = 16
ag:
	m.StepsLeft = b - 1
	bW = Fn5698(m, l0, bU, al, 2)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d = bW
	goto b
M:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bO, 1073, 8739651, aj, aj)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bS = Fn5698(m, l0, bQ, 16, bR)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	d = bS
	goto b
L:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bH, 1091, 8737084, ai, ai)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bL = Fn5698(m, l0, bJ, 16, bK)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5699(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d = bL
	goto b
G:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bB, 1093, 8728358, ah, ah)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bF = Fn5698(m, l0, bD, 20, bE)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d = bF
	goto b
J:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bw, 1094, 8741020, af, af)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ag = Fn5698(m, l0, by, 18, bz)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	switch ag {
	case 0, 2:
		d = ag
		goto b
	default:
		goto j
	}
H:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, bl, 1088, 8740254, ab, ab)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bn != 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bo != 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bp == 0 {
		goto ah
	}
	ae = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, ac, 1056, 8736443, ae, ae)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
i:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bu = Fn5698(m, l0, bs, 17, bt)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	d = 0
	goto b
D:
	m.StepsLeft = b - 1
	Fn5699(m, l0, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bc = Fn5700(m, l0, ba, bb)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto ai
	}
aj:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bj = Fn5700(m, l0, bh, bi)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == -1 {
		goto ad
	}
	d = 2
	goto b
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a1 != 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y == 13 {
		goto ak
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y != 0 {
		goto al
	}
	Z = 8510066
am:
	m.StepsLeft = b - 1
	Fn5687(m, l0, W, 1101, 8734306, Z, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
k:
	z = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= z {
		goto an
	}
	if z != -4 {
		goto ac
	}
	d = 2
	goto b
ak:
	X = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, W, 1101, 8731300, X, X)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto k
al:
	Z = Y
	goto am
an:
	a4 = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aa = Fn5698(m, l0, a5, 16, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = aa - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(a8)
	d = aa
	goto b
ai:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, be, 1015, 8736692, bf, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto aj
ah:
	ad = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, ac, 1000, 8736391, ad, ad)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto i
ae:
	bV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bV == 5 {
		al = 24
		goto ag
	}
	goto af
N:
	g = l
	h = -1
	goto c
O:
	g = l
	h = -1
	goto c
P:
	g = l
	h = d
	goto c
Q:
	ar = aq
	goto R
S:
	as = ap
	goto T
}
func Fn5694(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ak, g, al, c, am, F, an, G, ao, ap, aq, h, H, r, I int32
	var ar, as, J, K, at, L, l, au, e, i, s, N, t, O, u, P int32
	var v, w, Q, av, R, n, S, x, T, aw, ax, d, ay, U, y, z int32
	var V, az, W, o, A, aA, aB, X, B, C, Y, aC, Z, p, aD, aa int32
	var aE, aF, aG, j, aH, aI, aJ, ab, aK, k, ac, ad, aL, f, aM, aN int32
	var aO, ae, aP, af, aQ, aR, ag, aS, ah, D, aT, aU, aV, aW, aX, aY int32
	var aZ, ai, a0, aj, a1 int32
	var q int64
	_, _, _ = ar, aO, aT
	E = 0
	ak = m.G0
	g = ak - 48
	m.G0 = g
	al = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	c = m.T0[al].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if H == 0 {
		goto l
	}
	r = H
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I != 0 {
		r = I
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	m.StepsLeft = b - 1
	ar = Fn5729(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J == 0 {
		goto n
	}
	l = J
o:
	au = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if au == 0 {
		goto b
	}
	e = l
	i = -1
	s = E
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 0
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t == N {
		x = N
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if O == 0 {
		x = t
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = 8409814
	if u == P {
		goto q
	}
	if u == 0 {
		goto r
	}
	v = u
	w = P
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if Q != av {
		goto t
	}
	R = 1
	if Q != 0 {
		v = v + R
		w = w + R
		goto s
	}
	n = 1
d:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n != 0 {
		goto u
	}
	x = S
h:
	T = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, x, 1107, 8742797, T, T)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
v:
	if s != 0 {
		goto w
	}
x:
	k = i
	ac = 1
y:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ad != 0 {
		e = ad
		i = k
		s = ac
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	f = Fn5692(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aN
	aO = base.B2i32(k == 1)
	if k == 1 {
		goto z
	}
	ae = 19
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if k == 1 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aP != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	af = Fn5100(m, 10)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = af
	if af != 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, aR, 1046, 8742208, ag, ag)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ai != 0 {
		goto B
	}
C:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aj != 0 {
		goto D
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
E:
	m.G0 = g + 48
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto F
	}
	G = E
G:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, F, G, ap, 18, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto E
F:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = an
	goto G
l:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	goto g
n:
	K = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1039, 8746937, K, K)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L == 0 {
		goto b
	}
	l = L
	goto o
u:
	ax = *(*int32)(unsafe.Add(a, uint32(S)+20))
	m.StepsLeft = b - 1
	d = Fn5470(m, ax, 8550752)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if d == 0 {
		goto v
	}
	U = 8568250
	if d == U {
		goto H
	}
	if d == 0 {
		goto I
	}
	y = d
	z = U
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if V != az {
		goto K
	}
	W = 1
	if V != 0 {
		y = y + W
		z = z + W
		goto J
	}
	o = 1
e:
	if o != 0 {
		goto L
	}
	X = 8535450
	if d == X {
		goto M
	}
	if d == 0 {
		goto N
	}
	B = d
	C = X
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if Y != aC {
		goto P
	}
	Z = 1
	if Y != 0 {
		B = B + Z
		C = C + Z
		goto O
	}
	p = 1
f:
	if p != 0 {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn5687(m, l0, aF, 1114, 8758886, d, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	j = i
c:
	aH = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	k = j
	ac = s
	goto y
q:
	n = 1
	goto d
r:
	n = 0
	goto d
t:
	n = 0
	goto d
H:
	o = 1
	goto e
I:
	o = 0
	goto e
K:
	o = 0
	goto e
L:
	if i != 0 {
		goto R
	}
	A = 0
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn5687(m, l0, aA, 1104, 8758237, A, A)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = A
	goto c
R:
	j = 1
	goto c
M:
	p = 1
	goto f
N:
	p = 0
	goto f
P:
	p = 0
	goto f
Q:
	if i != 1 {
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, aD, 1104, 8758237, aa, aa)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	j = 1
	goto c
S:
	j = 0
	goto c
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, aJ, 1054, 8740740, ab, ab)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto x
z:
	ae = 17
	goto A
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	D = g + 16
	m.StepsLeft = b - 1
	aT = Fn10564(m, D, 32, 8602932, g)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	aW = Fn5109(m, aV, D, f)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if 0 <= aW {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn5687(m, l0, aY, 1046, 8742249, D, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = b - 1
	Fn5115(m, ai, 2966, l0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn5115(m, aj, 2967, l0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn5695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, V, j, x, k, l, y, W, z, d, A, n, B, o, p, C int32
	var X, D, e, Y, E, Z, q, F, r, s, G, aa, H, f, ab, t int32
	var I, u, v, J, ac, K, g, h, ad, ae, L, af, i, ag, N, ah int32
	var O, ai, aj, ak, c, P, Q, w, R, S, T, al int32
	U = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if U == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if V != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	x = 8390356
	if j == x {
		goto i
	}
	if j == 0 {
		goto j
	}
	k = j
	l = x
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if y != W {
		goto l
	}
	z = 1
	if y != 0 {
		k = k + z
		l = l + z
		goto k
	}
	d = 1
d:
	A = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if d != 0 {
		goto m
	}
	E = A
n:
	if E == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if Z != 1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	F = 8578565
	if q == F {
		goto o
	}
	if q == 0 {
		goto p
	}
	r = q
	s = F
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if G != aa {
		goto r
	}
	H = 1
	if G != 0 {
		r = r + H
		s = s + H
		goto q
	}
	f = 1
e:
	if f == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	I = 8679737
	if t == I {
		goto s
	}
	if t == 0 {
		goto t
	}
	u = t
	v = I
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if J != ac {
		goto v
	}
	K = 1
	if J != 0 {
		u = u + K
		v = v + K
		goto u
	}
	g = 1
f:
	if g == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5692(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = 1
	ae = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if ae == 0 {
		c = h
		goto c
	}
	L = 0
	m.StepsLeft = a - 1
	Fn5687(m, l0, l1, 1055, 8726375, L, L)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	c = h
c:
	P = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(b, uint32(P)+12))
	if Q != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(P)+12)) = c
x:
	S = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if S == 0 {
		goto y
	}
	T = 0
	m.StepsLeft = a - 1
	Fn5687(m, l0, S, 1105, 8738295, T, T)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
h:
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a - 1
	aj = Fn5732(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	c = aj
	goto c
i:
	d = 1
	goto d
j:
	d = 0
	goto d
l:
	d = 0
	goto d
z:
	m.StepsLeft = a - 1
	i = Fn5692(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if i == 0 {
		goto h
	}
	N = 0
	*(*int32)(unsafe.Add(b, uint32(i))) = N
	ah = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if ah == N {
		c = i
		goto c
	}
	O = 0
	m.StepsLeft = a - 1
	Fn5687(m, l0, l1, 1024, 8726255, O, O)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	c = i
	goto c
m:
	n = *(*int32)(unsafe.Add(b, uint32(A)+8))
	B = 8679737
	if n == B {
		goto A
	}
	if n == 0 {
		goto B
	}
	o = n
	p = B
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if C != X {
		goto D
	}
	D = 1
	if C != 0 {
		o = o + D
		p = p + D
		goto C
	}
	e = 1
g:
	if e != 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	E = Y
	goto n
A:
	e = 1
	goto g
B:
	e = 0
	goto g
D:
	e = 0
	goto g
o:
	f = 1
	goto e
p:
	f = 0
	goto e
r:
	f = 0
	goto e
s:
	g = 1
	goto f
t:
	g = 0
	goto f
v:
	g = 0
	goto f
b:
	m.StepsLeft = a
	return 0
w:
	w = Q
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(w)+32))
	if R != 0 {
		w = R
		goto E
	}
	*(*int32)(unsafe.Add(b, uint32(w)+32)) = c
	goto x
y:
	m.StepsLeft = a
	return 0
}
func Fn5729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, bH, bI, z, ao, A, B, ap, bJ, aq, o, ar, C, as, D int32
	var E, at, bK, au, p, bL, av, bM, F, aw, G, H, ax, bN, ay, q int32
	var az, I, aA, J, K, aB, bO, aC, r, bP, aD, bQ, L, aE, N, O int32
	var aF, bR, aG, s, bS, P, aH, Q, R, aI, bT, aJ, t, bU, bV, aK int32
	var aL, bW, bX, bY, aM, d, bZ, aN, b0, aO, u, aP, b1, aQ, aR, j int32
	var aS, aT, S, aU, b2, l, v, T, U, V, aV, b3, aW, aX, aY, W int32
	var b4, b5, b6, k, b7, b8, b9, aZ, a0, ca, cb, cc, cd, ce, a1, X int32
	var cf, cg, a2, ch, a3, ci, cj, ck, n, h, a4, a5, a6, a7, a8, a9 int32
	var ba, Y, bb, Z, bc, bd, aa, be, bf, bg, bh, ab, ac, ad, ae, bi int32
	var bj, af, bk, bl, bm, g, ag, bn, cl, bo, cm, cn, co, cp, cq, bp int32
	var ah, ai, bq, cr, i, cs, aj, br, bs, bt, ct, bu, bv, w, cu, bw int32
	var x, bx, cv, ak, by, al, am, bz, cw, bA, y, bB, cx, bC, cy, cz int32
	var bD, bE, bF, cA, cB, e, bG, an, cC int32
	if l1 != 0 {
		goto u
	}
	an = 0
	m.StepsLeft = a - 1
	Fn5687(m, l0, an, 1037, 8738089, an, an)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
u:
	c = l1
	f = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if bH == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if bI != 1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ao = 8409814
	if z == ao {
		goto w
	}
	if z == 0 {
		goto x
	}
	A = z
	B = ao
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ap != bJ {
		goto z
	}
	aq = 1
	if ap != 0 {
		A = A + aq
		B = B + aq
		goto y
	}
	o = 1
e:
	ar = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if o != 0 {
		goto A
	}
	av = ar
B:
	if av == 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if bM != 1 {
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aw = 8550739
	if F == aw {
		goto C
	}
	if F == 0 {
		goto D
	}
	G = F
	H = aw
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if ax != bN {
		goto F
	}
	ay = 1
	if ax != 0 {
		G = G + ay
		H = H + ay
		goto E
	}
	q = 1
f:
	az = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if q != 0 {
		goto G
	}
	aD = az
H:
	if aD == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if bQ != 1 {
		goto c
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aE = 8562020
	if L == aE {
		goto I
	}
	if L == 0 {
		goto J
	}
	N = L
	O = aE
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if aF != bR {
		goto L
	}
	aG = 1
	if aF != 0 {
		N = N + aG
		O = O + aG
		goto K
	}
	s = 1
g:
	if s == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(b, uint32(c)+36))
	P = *(*int32)(unsafe.Add(b, uint32(bS)+8))
	aH = 8679737
	if P == aH {
		goto M
	}
	if P == 0 {
		goto N
	}
	Q = P
	R = aH
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if aI != bT {
		goto P
	}
	aJ = 1
	if aI != 0 {
		Q = Q + aJ
		R = R + aJ
		goto O
	}
	t = 1
h:
	if t != 0 {
		goto Q
	}
c:
	bU = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5687(m, l0, c, 1036, 8735132, bU, 0)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	e = -1
b:
	bG = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if bG != 0 {
		c = bG
		f = e
		goto v
	}
	m.StepsLeft = a
	return e
Q:
	bs = *(*int32)(unsafe.Add(b, uint32(c)+52))
	if bs == 0 {
		goto R
	}
	bu = *(*int32)(unsafe.Add(b, uint32(bs)+8))
	if bu == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(b, uint32(bu)+12))
	if bv == 0 {
		goto o
	}
	w = bv
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cu = *(*int32)(unsafe.Add(b, uint32(w)+4))
	if cu == 1 {
		goto T
	}
	bw = *(*int32)(unsafe.Add(b, uint32(w)+24))
	if bw != 0 {
		w = bw
		goto S
	}
o:
	x = 0
U:
	if x == 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(b, uint32(x)+8))
	by = 8476090
	if ak == by {
		goto W
	}
	if ak == 0 {
		goto X
	}
	al = ak
	am = by
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if bz != cw {
		goto Z
	}
	bA = 1
	if bz != 0 {
		al = al + bA
		am = am + bA
		goto Y
	}
	y = 1
i:
	if y == 0 {
		goto aa
	}
	bC = *(*int32)(unsafe.Add(b, uint32(x)+12))
	if bC != 0 {
		goto ab
	}
	bE = f
ac:
	bF = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if bF != 0 {
		goto ad
	}
p:
	e = bE
	goto b
ae:
	m.StepsLeft = a - 1
	d = Fn5470(m, c, 8553823)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if d == 0 {
		goto af
	}
	aO = 0
	if d == aO {
		goto j
	}
	u = aO
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = d + u
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	aQ = b1 - 9
	aR = 0
	if base.B2i32(23 < uint32(aQ))|base.B2i32(int32(1)<<(uint(aQ)%32)&8388627 == aR) == aR {
		goto ah
	}
	if u == 0 {
		goto ai
	}
	l = d
	v = aP
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	switch T {
	case 0:
		W = l
		goto k
	default:
		aW = T
		aX = v
	case 9, 10, 13, 32:
		goto ak
	}
al:
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(aW)
	aY = 1
	l = l + aY
	v = aX + aY
	goto aj
am:
	aK = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aK == 0 {
		goto an
	}
	m.StepsLeft = a - 1
	bX = Fn5695(m, l0, aK)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto ao
	}
	aM = f
ap:
	e = aM
	goto b
w:
	o = 1
	goto e
x:
	o = 0
	goto e
z:
	o = 0
	goto e
A:
	C = *(*int32)(unsafe.Add(b, uint32(ar)+8))
	as = 8679737
	if C == as {
		goto aq
	}
	if C == 0 {
		goto ar
	}
	D = C
	E = as
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if at != bK {
		goto at
	}
	au = 1
	if at != 0 {
		D = D + au
		E = E + au
		goto as
	}
	p = 1
l:
	if p != 0 {
		goto am
	}
	bL = *(*int32)(unsafe.Add(b, uint32(c)+36))
	av = bL
	goto B
aq:
	p = 1
	goto l
ar:
	p = 0
	goto l
at:
	p = 0
	goto l
C:
	q = 1
	goto f
D:
	q = 0
	goto f
F:
	q = 0
	goto f
G:
	I = *(*int32)(unsafe.Add(b, uint32(az)+8))
	aA = 8679737
	if I == aA {
		goto au
	}
	if I == 0 {
		goto av
	}
	J = I
	K = aA
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if aB != bO {
		goto ax
	}
	aC = 1
	if aB != 0 {
		J = J + aC
		K = K + aC
		goto aw
	}
	r = 1
m:
	if r != 0 {
		goto ae
	}
	bP = *(*int32)(unsafe.Add(b, uint32(c)+36))
	aD = bP
	goto H
au:
	r = 1
	goto m
av:
	r = 0
	goto m
ax:
	r = 0
	goto m
I:
	s = 1
	goto g
J:
	s = 0
	goto g
L:
	s = 0
	goto g
M:
	t = 1
	goto h
N:
	t = 0
	goto h
P:
	t = 0
	goto h
a:
	m.StepsLeft = a
	return 0
an:
	aL = 0
	m.StepsLeft = a - 1
	Fn5687(m, l0, c, 1106, 8738017, aL, aL)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	e = f
	goto b
ao:
	aM = -1
	goto ap
af:
	aN = 0
	m.StepsLeft = a - 1
	Fn5687(m, l0, c, 1014, 8741712, aN, aN)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	e = f
	goto b
ay:
	m.StepsLeft = a - 1
	b5 = Fn10729(m, d, 0, 1)
	b = m.M
	a = m.StepsLeft
	if b5 != 0 {
		goto az
	}
aA:
	m.StepsLeft = a - 1
	k = Fn5692(m, l0, c)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if k == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(k))) = 10
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aZ == 0 {
		goto aC
	}
	cb = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = d
	m.StepsLeft = a - 1
	cc = Fn5732(m, l0, aZ, 0)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = cb
	*(*int32)(unsafe.Add(b, uint32(k)+24)) = cc
aD:
	ce = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	a1 = *(*int32)(unsafe.Add(b, uint32(ce)+24))
	if a1 != 0 {
		a3 = a1
		goto q
	}
	m.StepsLeft = a - 1
	X = Fn5100(m, 10)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(cg)+24)) = X
	if X != 0 {
		a3 = X
		goto q
	}
	a2 = 0
	m.StepsLeft = a - 1
	Fn5687(m, l0, c, 1011, 8738925, a2, a2)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	e = -1
	goto b
j:
	goto ay
ah:
	u = u + 1
	goto ag
k:
	b4 = 0
	*(*uint8)(unsafe.Add(b, uint32(W))) = uint8(b4)
	goto j
ai:
	j = d
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	switch aS {
	case 0:
		goto j
	default:
	case 9, 10, 13, 32:
		goto aE
	}
	j = j + 1
	goto r
aE:
	aT = aS
	S = j
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch aT & 255 {
	case 0:
		W = j
		goto k
	default:
	case 9, 10, 13, 32:
		goto aG
	}
	j = S
	goto r
aG:
	aU = S + 1
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	aT = b2
	S = aU
	goto aF
ak:
	U = T
	V = v
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch U & 255 {
	case 0:
		W = l
		goto k
	default:
		aW = U
		aX = V
		goto al
	case 9, 10, 13, 32:
	}
	aV = V + 1
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(aV))))
	U = b3
	V = aV
	goto aH
az:
	m.StepsLeft = a - 1
	Fn5687(m, l0, c, 1049, 8742152, d, 0)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto aA
aB:
	b8 = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	m.T0[b8].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	e = -1
	goto b
aC:
	a0 = 0
	m.StepsLeft = a - 1
	Fn5687(m, l0, c, 1012, 8738167, a0, a0)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto aD
q:
	m.StepsLeft = a - 1
	ci = Fn5109(m, a3, d, k)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if 0 <= ci {
		e = f
		goto b
	}
	ck = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(b, uint32(ck)+24))
	h = 0
	if base.B2i32(n == h)|base.B2i32(d == h) != 0 {
		i = h
		goto d
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(n)+4))
	if a4 == 0 {
		i = h
		goto d
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(n)+16))
	a6 = base.I32_rotl(a5, int32(15))
	a7 = a5 ^ 15104
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if a8 != 0 {
		goto aI
	}
	aa = a7
	be = a6
aJ:
	bf = *(*int32)(unsafe.Add(b, uint32(n)))
	bg = aa * 81
	bh = 7
	ab = 5
	ac = base.I32_rotl(bg+base.I32_rotl(be+aa*9, bh)*ab, bh) * ab
	ad = ac ^ bg + base.I32_rotl(ac, int32(14))
	ae = ad ^ ac + base.I32_rotl(ad, int32(26))
	bi = ae ^ ad + base.I32_rotl(ae, ab)
	bj = bi ^ ae + base.I32_rotl(bi, int32(24))
	af = a4 - 1
	bk = bj & af
	bl = bf + bk*20
	bm = *(*int32)(unsafe.Add(b, uint32(bl)))
	if bm == 0 {
		i = h
		goto d
	}
	g = bl
	ag = 0
	bn = bm
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bn != bj|-2147483648 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(b, uint32(n)+12))
	bo = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if base.B2i32(cl == 0)|base.B2i32(bo != d) != 0 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if cm != 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if cn == 0 {
		goto t
	}
s:
	m.StepsLeft = a - 1
	co = Fn10589(m, bo, d)
	b = m.M
	a = m.StepsLeft
	if co != 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if cp != 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if cq == 0 {
		goto t
	}
n:
	bp = ag + (bk + 1)
	if bp&af != 0 {
		goto aL
	}
	ah = bf
aM:
	ai = *(*int32)(unsafe.Add(b, uint32(ah)))
	if ai == 0 {
		i = h
		goto d
	}
	bq = ag + 1
	if uint32(bq) <= uint32((bp-ai)&af) {
		g = ah
		ag = bq
		bn = ai
		goto aK
	}
	i = h
d:
	if i == 0 {
		goto aN
	}
	aj = i
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	br = *(*int32)(unsafe.Add(b, uint32(aj)+44))
	if br != 0 {
		aj = br
		goto aO
	}
	*(*int32)(unsafe.Add(b, uint32(aj)+44)) = k
	e = f
	goto b
aI:
	a9 = a8
	ba = a7
	Y = d + 1
	bb = a6
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = (ba + a9&255) * 9
	bc = base.I32_rotl(Z+bb, int32(7)) * 5
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if bd != 0 {
		a9 = bd
		ba = Z
		Y = Y + 1
		bb = bc
		goto aP
	}
	aa = Z
	be = bc
	goto aJ
aQ:
	cr = *(*int32)(unsafe.Add(b, uint32(g)+16))
	i = cr
	goto d
t:
	goto aQ
aL:
	ah = g + 20
	goto aM
aN:
	m.StepsLeft = a - 1
	Fn5687(m, l0, c, 1011, 8734159, d, 0)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	e = -1
	goto b
R:
	bt = 0
	m.StepsLeft = a - 1
	Fn5687(m, l0, c, 1042, 8745517, bt, bt)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	e = -1
	goto b
T:
	x = w
	goto U
V:
	bx = 0
	m.StepsLeft = a - 1
	Fn5687(m, l0, c, 1022, 8726408, bx, bx)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	e = -1
	goto b
W:
	y = 1
	goto i
X:
	y = 0
	goto i
Z:
	y = 0
	goto i
aa:
	bB = 0
	m.StepsLeft = a - 1
	Fn5687(m, l0, c, 1038, 8736962, bB, bB)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	e = -1
	goto b
ab:
	m.StepsLeft = a - 1
	cy = Fn5729(m, l0, bC)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		goto aR
	}
	bD = f
aS:
	bE = bD
	goto ac
aR:
	bD = -1
	goto aS
ad:
	m.StepsLeft = a - 1
	cA = Fn5729(m, l0, bF)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != 0 {
		e = -1
		goto b
	}
	goto p
	goto p
}
func Fn5732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, I, d, c, f, J, K, q, x, r, s, y, L, z, h, N int32
	var t, A, u, v, B, O, C, i, D, e, P, Q, j, R, k, S int32
	var l, g, n, o, E, F, G, H, w int32
	p = 0
	if l1 == p {
		goto h
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	d = l1
	c = p
	f = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if J == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if K != 1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+8))
	x = 8418064
	if q == x {
		goto j
	}
	if q == 0 {
		goto k
	}
	r = q
	s = x
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if y != L {
		goto m
	}
	z = 1
	if y != 0 {
		r = r + z
		s = s + z
		goto l
	}
	h = 1
b:
	if h == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(d)+36))
	t = *(*int32)(unsafe.Add(b, uint32(N)+8))
	A = 8679737
	if t == A {
		goto n
	}
	if t == 0 {
		goto o
	}
	u = t
	v = A
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if B != O {
		goto q
	}
	C = 1
	if B != 0 {
		u = u + C
		v = v + C
		goto p
	}
	i = 1
c:
	if i == 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	e = Fn5733(m, l0, d)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	if e == 0 {
		w = D
		goto f
	}
	if c == 0 {
		n = e
		o = e
		goto g
	}
	if l2 == 0 {
		l = c
		g = e
		goto e
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)))
	if base.B2i32(Q != 4)|base.B2i32(c != f) != 0 {
		l = c
		g = e
		goto e
	}
	m.StepsLeft = a - 1
	j = Fn5692(m, l0, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	if j == 0 {
		w = D
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(j)+24)) = f
	*(*int32)(unsafe.Add(b, uint32(j))) = 18
	l = j
	g = e
e:
	*(*int32)(unsafe.Add(b, uint32(f)+32)) = g
	n = g
	o = l
g:
	*(*int32)(unsafe.Add(b, uint32(n)+28)) = I
	E = o
	F = o
	G = n
r:
	H = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if H != 0 {
		d = H
		c = E
		f = G
		goto i
	}
	w = F
f:
	m.StepsLeft = a
	return w
h:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	k = Fn5734(m, l0, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	if k == 0 {
		goto s
	}
	if c == 0 {
		n = k
		o = k
		goto g
	}
	l = c
	g = k
	goto e
j:
	h = 1
	goto b
k:
	h = 0
	goto b
m:
	h = 0
	goto b
n:
	i = 1
	goto c
o:
	i = 0
	goto c
q:
	i = 0
	goto c
d:
	m.StepsLeft = a
	return 0
s:
	E = c
	F = c
	G = f
	goto r
}
func Fn5733(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, u, g, j, v, w, x, k, l, y, n, z, d, i, e int32
	var A, B, C, D, h, E, F, o, G, p, H, q, I, r, J, f int32
	var s int32
	m.StepsLeft = b - 1
	c = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	w = Fn5735(m, l0, g, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		n = g
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if k != 0 {
		n = k
		goto d
	}
	l = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1020, 8728686, l, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
g:
	j = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1017, 8738040, j, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	d = 0
	i = n
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	e = Fn5734(m, l0, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	switch B + 1 {
	case 0:
		goto i
	case 1, 2, 4, 5, 6, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		goto j
	case 3:
		goto k
	case 7:
		goto l
	case 10:
		goto m
	case 21:
		goto n
	default:
		f = d
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if s != 0 {
		d = f
		i = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = z
	goto f
i:
	r = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1018, 8729224, r, r)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = d
	goto b
k:
	q = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1018, 8729179, q, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = d
	goto b
l:
	p = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1018, 8729267, p, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = d
	goto b
n:
	o = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1018, 8729135, o, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = d
	goto b
m:
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	f = d
	goto b
j:
	if d == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != 4 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D != d {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	if h != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
c:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	f = e
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	f = e
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(h))) = 18
	goto c
}
func Fn5734(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, kT, N, kU, kV, bm, eR, bn, bo, eS, kW, eT, ag, eU, bp, eV int32
	var bq, br, eW, kX, eX, ah, kY, eY, kZ, bs, eZ, bt, bu, e0, k0, e1 int32
	var ai, e2, bv, e3, bw, bx, e4, k1, e5, aj, k2, e6, k3, by, e7, bz int32
	var bA, e8, k4, e9, ak, fa, bB, fb, bC, bD, fc, k5, fd, al, k6, fe int32
	var k7, bE, ff, bF, bG, fg, k8, fh, am, fi, bH, fj, bI, bJ, fk, k9 int32
	var fl, an, la, fm, lb, bK, fn, bL, bM, fo, lc, fp, ao, fq, bN, fr int32
	var bO, bP, fs, ld, ft, ap, le, fu, lf, bQ, fv, bR, bS, fw, lg, fx int32
	var aq, fy, bT, fz, bU, bV, fA, lh, fB, ar, li, fC, lj, bW, fD, bX int32
	var bY, fE, lk, fF, as, fG, bZ, fH, b0, b1, fI, ll, fJ, at, lm, fK int32
	var ln, b2, fL, b3, b4, fM, lo, fN, au, fO, b5, fP, b6, b7, fQ, lp int32
	var fR, av, lq, fS, lr, b8, fT, b9, ca, fU, ls, fV, aw, fW, cb, fX int32
	var cc, cd, fY, lt, fZ, ax, lu, f0, lv, ce, f1, cf, cg, f2, lw, f3 int32
	var ay, f4, ch, f5, ci, cj, f6, lx, f7, az, ly, f8, lz, ck, f9, cl int32
	var cm, ga, lA, gb, aA, gc, cn, gd, co, cp, ge, lB, gf, aB, lC, gg int32
	var lD, cq, gh, cr, cs, gi, lE, gj, aC, gk, ct, gl, cu, cv, gm, lF int32
	var gn, aD, lG, gp, lH, cw, gq, cx, cy, gr, lI, gs, aE, gt, cz, gu int32
	var cA, cB, gv, lJ, gw, aF, lK, gx, lL, cC, gy, cD, cE, gz, lM, gA int32
	var aG, gB, cF, gC, cG, cH, gD, lN, gE, aH, lO, gF, lP, cI, gG, cJ int32
	var cK, gH, lQ, gI, aI, gJ, cL, gK, cM, cN, gL, lR, gM, aJ, lS, gN int32
	var lT, cO, gO, cP, cQ, gP, lU, gQ, aK, gR, cR, gS, cS, cT, gT, lV int32
	var gU, aL, lW, gV, lX, cU, gW, cV, cW, gX, lY, gY, aM, gZ, cX, g0 int32
	var cY, cZ, g1, lZ, g2, aN, l2, g3, l3, c0, g4, c1, c2, g5, l4, g6 int32
	var aO, g7, c3, g8, c4, c5, g9, l5, ha, aP, l6, hb, l7, c6, hc, c7 int32
	var c8, hd, l8, he, aQ, l9, c9, hf, da, db, hg, ma, hh, aR, mb, mc int32
	var p, md, me, aS, hi, mf, hj, mg, mh, hk, dc, aT, mi, mj, hl, hm int32
	var hn, mk, ho, ml, aU, mm, hp, mn, hq, mo, aV, mp, mq, hr, mr, O int32
	var ms, hs, mt, mu, mv, mw, P, mx, ht, my, mz, mA, mB, Q, mC, hu int32
	var mD, mE, mF, mG, D, mH, hv, mI, mJ, mK, mL, R, mM, hw, mN, mO int32
	var mP, mQ, h, mR, E, mS, hx, mT, hy, aW, hz, mU, hA, hB, F, hC int32
	var hD, dd, hE, mV, S, aX, de, df, dg, hF, mW, hG, hH, hI, dh, mX int32
	var mY, mZ, m0, m1, m2, hJ, m3, m4, hK, di, m5, m6, dj, m7, hL, m8 int32
	var m9, na, nb, T, U, z, hM, hN, hO, hP, hQ, hR, hS, dk, hT, dl int32
	var hU, hV, dm, hW, hX, hY, hZ, dn, do, dp, dq, h0, h1, dr, h2, h3 int32
	var h4, q, ds, h5, nc, h6, nd, ne, nf, ng, nh, h7, dt, du, h8, ni int32
	var r, h9, ia, nj, dv, nk, nl, n, nm, ib, nn, ic, aY, id, no, ie int32
	var ig, G, ih, ii, dw, ij, np, V, aZ, dx, dy, dz, ik, nq, il, im int32
	var in, dA, nr, ns, nt, io, nu, nv, nw, e, f, nx, ny, nz, nA, nB int32
	var W, A, ip, iq, ir, is, it, iu, iv, dB, iw, dC, ix, iy, dD, iz int32
	var iA, iB, iC, dE, dF, dG, dH, iD, iE, dI, iF, iG, iH, s, dJ, iI int32
	var nC, iJ, nD, nE, nF, nG, nH, iK, dK, dL, iL, nI, o, nJ, iM, nK int32
	var nL, nM, nN, nO, nP, nQ, iN, dM, dN, iO, nR, iP, a0, dO, iQ, dP int32
	var dQ, iR, nS, iS, a1, dR, iT, dS, dT, iU, nT, iV, a2, iW, i, X int32
	var dU, iX, dV, dW, iY, nU, iZ, a3, i0, dX, dY, i1, nV, i2, a4, nW int32
	var i3, a5, dZ, i4, d0, d1, i5, nX, i6, a6, B, nY, i7, nZ, i8, n0 int32
	var n1, n2, i9, n3, d2, ja, d3, jb, d4, d5, jc, n4, jd, a7, a8, n5 int32
	var je, jf, n6, d6, a9, ba, n7, jg, jh, ji, d7, n8, n9, d, oa, t int32
	var ob, jj, bb, jk, oc, jl, jm, H, jn, jo, d8, jp, od, Y, bc, d9 int32
	var ea, eb, jq, oe, jr, js, jt, ec, of, og, oh, ju, oi, oj, ok, j int32
	var u, Z, jv, jw, jx, jy, jz, jA, jB, ed, jC, ee, jD, jE, ef, jF int32
	var jG, jH, jI, eg, eh, ei, ej, jJ, jK, ek, jL, jM, jN, v, el, jO int32
	var ol, jP, om, on, oo, op, oq, jQ, em, en, jR, or, k, os, jS, ot int32
	var ou, ov, ow, ox, oy, oz, eo, aa, ep, eq, oA, oB, oC, oD, jT, oE int32
	var er, oF, jU, oG, jV, oH, oI, oJ, oK, oL, oM, oN, jW, ab, oO, jX int32
	var oP, oQ, oR, oS, bd, oT, oU, jY, oV, oW, es, oX, jZ, oY, oZ, o0 int32
	var j0, o1, g, o2, I, o3, j1, o4, j2, be, j3, o5, j4, j5, J, j6 int32
	var j7, et, j8, o6, ac, bf, eu, ev, ew, j9, o7, ka, kb, kc, ex, o8 int32
	var o9, pa, pb, pc, pd, kd, pe, pf, ke, ey, pg, ph, ez, pi, kf, kg int32
	var pj, pk, pl, ad, ae, C, kh, ki, kj, kk, kl, km, kn, eA, ko, eB int32
	var kp, kq, eC, kr, ks, kt, ku, eD, eE, eF, eG, kv, kw, eH, kx, ky int32
	var kz, w, eI, kA, pm, kB, pn, po, pp, pq, pr, kC, eJ, eK, kD, ps int32
	var x, pt, kE, pu, pv, pw, kF, px, y, py, kG, pz, bg, pA, pB, bh int32
	var pC, pD, pE, pF, pG, pH, af, K, bi, pI, pJ, kH, kI, bj, pK, kJ int32
	var L, pL, pM, eL, pN, bk, pO, eM, pP, kK, pQ, pR, kL, pS, pT, eN int32
	var kM, eO, pU, bl, pV, kN, kO, pW, kP, pX, pY, pZ, kQ, p0, eP, p1 int32
	var p2, p3, eQ, kR, p4, kS, p5, c int32
	_ = pQ
	l = 0
	kT = m.G0
	N = kT - 16
	m.G0 = N
	kU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if kU == l {
		goto c
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if kV != 1 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eR = 8418064
	if bm == eR {
		goto aN
	}
	if bm == 0 {
		goto aO
	}
	bn = bm
	bo = eR
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if eS != kW {
		goto aQ
	}
	eT = 1
	if eS != 0 {
		bn = bn + eT
		bo = bo + eT
		goto aP
	}
	ag = 1
k:
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ag != 0 {
		goto aR
	}
	eY = eU
aS:
	if eY == 0 {
		goto c
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if kZ != 1 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eZ = 8538757
	if bs == eZ {
		goto aT
	}
	if bs == 0 {
		goto aU
	}
	bt = bs
	bu = eZ
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if e0 != k0 {
		goto aW
	}
	e1 = 1
	if e0 != 0 {
		bt = bt + e1
		bu = bu + e1
		goto aV
	}
	ai = 1
l:
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ai != 0 {
		goto aX
	}
	e6 = e2
aY:
	if e6 == 0 {
		goto c
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k3 != 1 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e7 = 8390356
	if by == e7 {
		goto aZ
	}
	if by == 0 {
		goto a0
	}
	bz = by
	bA = e7
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if e8 != k4 {
		goto a2
	}
	e9 = 1
	if e8 != 0 {
		bz = bz + e9
		bA = bA + e9
		goto a1
	}
	ak = 1
m:
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ak != 0 {
		goto a3
	}
	fe = fa
a4:
	if fe == 0 {
		goto c
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k7 != 1 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ff = 8403975
	if bE == ff {
		goto a5
	}
	if bE == 0 {
		goto a6
	}
	bF = bE
	bG = ff
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if fg != k8 {
		goto a8
	}
	fh = 1
	if fg != 0 {
		bF = bF + fh
		bG = bG + fh
		goto a7
	}
	am = 1
n:
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if am != 0 {
		goto a9
	}
	fm = fi
ba:
	if fm == 0 {
		goto c
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lb != 1 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fn = 8544460
	if bK == fn {
		goto bb
	}
	if bK == 0 {
		goto bc
	}
	bL = bK
	bM = fn
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if fo != lc {
		goto be
	}
	fp = 1
	if fo != 0 {
		bL = bL + fp
		bM = bM + fp
		goto bd
	}
	ao = 1
o:
	fq = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ao != 0 {
		goto bf
	}
	fu = fq
bg:
	if fu == 0 {
		goto c
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lf != 1 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fv = 8544471
	if bQ == fv {
		goto bh
	}
	if bQ == 0 {
		goto bi
	}
	bR = bQ
	bS = fv
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if fw != lg {
		goto bk
	}
	fx = 1
	if fw != 0 {
		bR = bR + fx
		bS = bS + fx
		goto bj
	}
	aq = 1
p:
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aq != 0 {
		goto bl
	}
	fC = fy
bm:
	if fC == 0 {
		goto c
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lj != 1 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fD = 8512930
	if bW == fD {
		goto bn
	}
	if bW == 0 {
		goto bo
	}
	bX = bW
	bY = fD
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if fE != lk {
		goto bq
	}
	fF = 1
	if fE != 0 {
		bX = bX + fF
		bY = bY + fF
		goto bp
	}
	as = 1
q:
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if as != 0 {
		goto br
	}
	fK = fG
bs:
	if fK == 0 {
		goto c
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ln != 1 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fL = 8568250
	if b2 == fL {
		goto bt
	}
	if b2 == 0 {
		goto bu
	}
	b3 = b2
	b4 = fL
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if fM != lo {
		goto bw
	}
	fN = 1
	if fM != 0 {
		b3 = b3 + fN
		b4 = b4 + fN
		goto bv
	}
	au = 1
r:
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if au != 0 {
		goto bx
	}
	fS = fO
by:
	if fS == 0 {
		goto c
	}
	lr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lr != 1 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fT = 8478345
	if b8 == fT {
		goto bz
	}
	if b8 == 0 {
		goto bA
	}
	b9 = b8
	ca = fT
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if fU != ls {
		goto bC
	}
	fV = 1
	if fU != 0 {
		b9 = b9 + fV
		ca = ca + fV
		goto bB
	}
	aw = 1
s:
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aw != 0 {
		goto bD
	}
	f0 = fW
bE:
	if f0 == 0 {
		goto c
	}
	lv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lv != 1 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f1 = 8531931
	if ce == f1 {
		goto bF
	}
	if ce == 0 {
		goto bG
	}
	cf = ce
	cg = f1
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if f2 != lw {
		goto bI
	}
	f3 = 1
	if f2 != 0 {
		cf = cf + f3
		cg = cg + f3
		goto bH
	}
	ay = 1
t:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ay != 0 {
		goto bJ
	}
	f8 = f4
bK:
	if f8 == 0 {
		goto c
	}
	lz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lz != 1 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f9 = 8610482
	if ck == f9 {
		goto bL
	}
	if ck == 0 {
		goto bM
	}
	cl = ck
	cm = f9
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if ga != lA {
		goto bO
	}
	gb = 1
	if ga != 0 {
		cl = cl + gb
		cm = cm + gb
		goto bN
	}
	aA = 1
u:
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aA != 0 {
		goto bP
	}
	gg = gc
bQ:
	if gg == 0 {
		goto c
	}
	lD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lD != 1 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gh = 8537581
	if cq == gh {
		goto bR
	}
	if cq == 0 {
		goto bS
	}
	cr = cq
	cs = gh
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if gi != lE {
		goto bU
	}
	gj = 1
	if gi != 0 {
		cr = cr + gj
		cs = cs + gj
		goto bT
	}
	aC = 1
v:
	gk = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aC != 0 {
		goto bV
	}
	gp = gk
bW:
	if gp == 0 {
		goto c
	}
	lH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lH != 1 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gq = 8407834
	if cw == gq {
		goto bX
	}
	if cw == 0 {
		goto bY
	}
	cx = cw
	cy = gq
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if gr != lI {
		goto b0
	}
	gs = 1
	if gr != 0 {
		cx = cx + gs
		cy = cy + gs
		goto bZ
	}
	aE = 1
w:
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aE != 0 {
		goto b1
	}
	gx = gt
b2:
	if gx == 0 {
		goto c
	}
	lL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lL != 1 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gy = 8535450
	if cC == gy {
		goto b3
	}
	if cC == 0 {
		goto b4
	}
	cD = cC
	cE = gy
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if gz != lM {
		goto b6
	}
	gA = 1
	if gz != 0 {
		cD = cD + gA
		cE = cE + gA
		goto b5
	}
	aG = 1
x:
	gB = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aG != 0 {
		goto b7
	}
	gF = gB
b8:
	if gF == 0 {
		goto c
	}
	lP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lP != 1 {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gG = 8531964
	if cI == gG {
		goto b9
	}
	if cI == 0 {
		goto ca
	}
	cJ = cI
	cK = gG
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if gH != lQ {
		goto cc
	}
	gI = 1
	if gH != 0 {
		cJ = cJ + gI
		cK = cK + gI
		goto cb
	}
	aI = 1
y:
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aI != 0 {
		goto cd
	}
	gN = gJ
ce:
	if gN == 0 {
		goto c
	}
	lT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lT != 1 {
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gO = 8578565
	if cO == gO {
		goto cf
	}
	if cO == 0 {
		goto cg
	}
	cP = cO
	cQ = gO
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if gP != lU {
		goto ci
	}
	gQ = 1
	if gP != 0 {
		cP = cP + gQ
		cQ = cQ + gQ
		goto ch
	}
	aK = 1
z:
	gR = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aK != 0 {
		goto cj
	}
	gV = gR
ck:
	if gV == 0 {
		goto c
	}
	lX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lX != 1 {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gW = 8476090
	if cU == gW {
		goto cl
	}
	if cU == 0 {
		goto cm
	}
	cV = cU
	cW = gW
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if gX != lY {
		goto co
	}
	gY = 1
	if gX != 0 {
		cV = cV + gY
		cW = cW + gY
		goto cn
	}
	aM = 1
A:
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aM != 0 {
		goto cp
	}
	g3 = gZ
cq:
	if g3 == 0 {
		goto c
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l3 != 1 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g4 = 8531954
	if c0 == g4 {
		goto cr
	}
	if c0 == 0 {
		goto cs
	}
	c1 = c0
	c2 = g4
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if g5 != l4 {
		goto cu
	}
	g6 = 1
	if g5 != 0 {
		c1 = c1 + g6
		c2 = c2 + g6
		goto ct
	}
	aO = 1
B:
	g7 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aO != 0 {
		goto cv
	}
	hb = g7
cw:
	if hb == 0 {
		goto c
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l7 != 1 {
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hc = 8577206
	if c6 == hc {
		goto cx
	}
	if c6 == 0 {
		goto cy
	}
	c7 = c6
	c8 = hc
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if hd != l8 {
		goto cA
	}
	he = 1
	if hd != 0 {
		c7 = c7 + he
		c8 = c8 + he
		goto cz
	}
	aQ = 1
C:
	if aQ == 0 {
		goto c
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c9 = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	hf = 8679737
	if c9 == hf {
		goto cB
	}
	if c9 == 0 {
		goto cC
	}
	da = c9
	db = hf
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if hg != ma {
		goto cE
	}
	hh = 1
	if hg != 0 {
		da = da + hh
		db = db + hh
		goto cD
	}
	aR = 1
D:
	if aR != 0 {
		goto cF
	}
c:
	mb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1115, 8737238, mb, 0)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	c = l
b:
	m.G0 = N + 16
	m.StepsLeft = b
	return c
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = hj
	c = p
	goto b
d:
	p4 = *(*int32)(unsafe.Add(a, uint32(dc)+24))
	if p4 == 0 {
		goto E
	}
	kS = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1002, 8738325, kS, kS)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	goto E
cG:
	af = 0
	K = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if K == af {
		eQ = af
		goto au
	}
	m.StepsLeft = b - 1
	bi = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	if bi == 0 {
		eQ = af
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = 12
	pJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if pJ != 0 {
		goto av
	}
	kH = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if kH == 0 {
		goto aw
	}
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+12))
	if kI == 0 {
		goto aw
	}
	bj = kI
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pK = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if pK == 1 {
		goto cI
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	if kJ != 0 {
		bj = kJ
		goto cH
	}
aw:
	L = 0
cJ:
	if L == 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	eL = Fn5470(m, L, 8443297)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	if eL == 0 {
		goto cL
	}
	kL = eL
cM:
	pS = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[pS].(func(*base.Module, int32))(m, kL)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	eN = base.B2i32(eL == 0)
ax:
	kM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = kM | 128
	m.StepsLeft = b - 1
	eO = Fn5690(m, l0, L)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = kM
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = eO
	if eO == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	if bl == 0 {
		goto e
	}
	pV = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = pV
	kN = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	if kN == 0 {
		goto e
	}
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kO == 0 {
		goto e
	}
	pW = *(*int32)(unsafe.Add(a, uint32(kO)+28))
	if pW != 0 {
		goto cN
	}
	m.StepsLeft = b - 1
	kP = Fn5100(m, 10)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(pY)+28)) = kP
	if kP == 0 {
		goto cO
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	kQ = pZ
cP:
	m.StepsLeft = b - 1
	Fn5115(m, kQ, 2969, l0)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
e:
	if eN == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn5473(m, L, 8443297)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
av:
	p3 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(bi)+24)) = p3
	eQ = bi
au:
	kR = eQ
cQ:
	c = kR
	goto b
cR:
	m.StepsLeft = b - 1
	pG = Fn5737(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	c = pG
	goto b
cS:
	*(*int32)(unsafe.Add(a, uint32(aT)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aT
	goto d
cT:
	m.StepsLeft = b - 1
	pE = Fn5733(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	c = pE
	goto b
cF:
	pw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if pw == 0 {
		goto cU
	}
	m.StepsLeft = b - 1
	y = Fn5737(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	if y == 0 {
		goto cV
	}
	kG = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if kG == 0 {
		goto F
	}
	pz = *(*int32)(unsafe.Add(a, uint32(kG)+32))
	if pz == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	bg = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	if bg == 0 {
		goto F
	}
	pB = *(*int32)(unsafe.Add(a, uint32(y)+24))
	*(*int32)(unsafe.Add(a, uint32(bg)+24)) = pB
	*(*int32)(unsafe.Add(a, uint32(bg))) = 18
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bg
F:
	m.StepsLeft = b - 1
	bh = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	if bh == 0 {
		c = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = 3
	pD = *(*int32)(unsafe.Add(a, uint32(y)+24))
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+32)) = pD
	c = y
	goto b
cW:
	o0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o0 == 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	g = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	if g == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 13
	m.StepsLeft = b - 1
	I = Fn5470(m, l1, 8553823)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	if I == 0 {
		goto cZ
	}
	j2 = 0
	if I == j2 {
		goto G
	}
	be = j2
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = I + be
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(j3))))
	j4 = o5 - 9
	j5 = 0
	if base.B2i32(23 < uint32(j4))|base.B2i32(int32(1)<<(uint(j4)%32)&8388627 == j5) == j5 {
		goto c1
	}
	if be == 0 {
		goto c2
	}
	ac = I
	bf = j3
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	switch eu {
	case 0:
		ex = ac
		goto H
	default:
		ka = eu
		kb = bf
	case 9, 10, 13, 32:
		goto c4
	}
c5:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(ka)
	kc = 1
	ac = ac + kc
	bf = kb + kc
	goto c3
c6:
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = es
	oX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	jZ = Fn5694(m, l0, oX)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	if es != 0 {
		goto c7
	}
c8:
	if jZ == 0 {
		c = l
		goto b
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(jZ)+12))
	c = oZ
	goto b
c9:
	m.StepsLeft = b - 1
	bd = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	if bd == 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = 1
	oU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if oU == 0 {
		c = bd
		goto b
	}
	jY = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1055, 8726283, jY, jY)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	c = bd
	goto b
db:
	m.StepsLeft = b - 1
	ab = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	if ab == 0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 8
	jX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if jX == 0 {
		goto dd
	}
	m.StepsLeft = b - 1
	oR = Fn5732(m, l0, jX, 0)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = oR
	c = ab
	goto b
de:
	m.StepsLeft = b - 1
	d = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	if d == 0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	m.StepsLeft = b - 1
	t = Fn5470(m, l1, 8548588)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	if t == 0 {
		goto dg
	}
	jj = 0
	if t == jj {
		goto I
	}
	bb = jj
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = t + bb
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	jl = oc - 9
	jm = 0
	if base.B2i32(23 < uint32(jl))|base.B2i32(int32(1)<<(uint(jl)%32)&8388627 == jm) == jm {
		goto di
	}
	if bb == 0 {
		goto dj
	}
	Y = t
	bc = jk
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	switch d9 {
	case 0:
		ec = Y
		goto J
	default:
		jr = d9
		js = bc
	case 9, 10, 13, 32:
		goto dl
	}
dm:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(jr)
	jt = 1
	Y = Y + jt
	bc = js + jt
	goto dk
dn:
	m.StepsLeft = b - 1
	n = Fn5470(m, l1, 8548588)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	if n == 0 {
		goto do
	}
	ic = 0
	if n == ic {
		goto K
	}
	aY = ic
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = n + aY
	no = int32(*(*uint8)(unsafe.Add(a, uint32(id))))
	ie = no - 9
	ig = 0
	if base.B2i32(23 < uint32(ie))|base.B2i32(int32(1)<<(uint(ie)%32)&8388627 == ig) == ig {
		goto dq
	}
	if aY == 0 {
		goto dr
	}
	V = n
	aZ = id
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	switch dx {
	case 0:
		dA = V
		goto L
	default:
		il = dx
		im = aZ
	case 9, 10, 13, 32:
		goto dt
	}
du:
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(il)
	in = 1
	V = V + in
	aZ = im + in
	goto ds
dv:
	m.StepsLeft = b - 1
	h = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	if h == 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 11
	m.StepsLeft = b - 1
	E = Fn5470(m, l1, 8553823)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	if E == 0 {
		goto dx
	}
	hy = 0
	if E == hy {
		goto M
	}
	aW = hy
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = E + aW
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	hA = mU - 9
	hB = 0
	if base.B2i32(23 < uint32(hA))|base.B2i32(int32(1)<<(uint(hA)%32)&8388627 == hB) == hB {
		goto dz
	}
	if aW == 0 {
		goto dA
	}
	S = E
	aX = hz
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	switch de {
	case 0:
		dh = S
		goto N
	default:
		hG = de
		hH = aX
	case 9, 10, 13, 32:
		goto dC
	}
dD:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(hG)
	hI = 1
	S = S + hI
	aX = hH + hI
	goto dB
dE:
	m.StepsLeft = b - 1
	R = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	if R == 0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 18
	hw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hw == 0 {
		goto dG
	}
	m.StepsLeft = b - 1
	mP = Fn5732(m, l0, hw, 0)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = mP
	c = R
	goto b
dH:
	m.StepsLeft = b - 1
	D = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	if D == 0 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 17
	hv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hv == 0 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = D
	m.StepsLeft = b - 1
	mK = Fn5732(m, l0, hv, 0)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = mK
	c = D
	goto b
dK:
	m.StepsLeft = b - 1
	Q = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	if Q == 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 14
	hu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hu == 0 {
		goto dM
	}
	m.StepsLeft = b - 1
	mF = Fn5732(m, l0, hu, 1)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = mF
	c = Q
	goto b
dN:
	m.StepsLeft = b - 1
	P = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	if P == 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 16
	ht = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ht == 0 {
		goto dP
	}
	m.StepsLeft = b - 1
	mA = Fn5732(m, l0, ht, 1)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = mA
	c = P
	goto b
dQ:
	m.StepsLeft = b - 1
	O = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	if O == 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 15
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hs == 0 {
		goto dS
	}
	m.StepsLeft = b - 1
	mv = Fn5732(m, l0, hs, 1)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = mv
	c = O
	goto b
dT:
	m.StepsLeft = b - 1
	aV = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	if aV == 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 3
	mq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if mq == 0 {
		c = aV
		goto b
	}
	hr = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1109, 8742619, hr, hr)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	c = aV
	goto b
dV:
	m.StepsLeft = b - 1
	aU = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if aU == 0 {
		goto dW
	}
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(aU))) = hp
	mn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if mn == hp {
		c = aU
		goto b
	}
	hq = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1025, 8742594, hq, hq)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	c = aU
	goto b
dX:
	m.StepsLeft = b - 1
	p = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	if p == 0 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 9
	me = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = me
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aS == 0 {
		goto dZ
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = hj | 1
	m.StepsLeft = b - 1
	mg = Fn5735(m, l0, aS, p)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	if mg != 0 {
		goto d0
	}
	dc = aS
d1:
	m.StepsLeft = b - 1
	aT = Fn5734(m, l0, dc)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	if aT == 0 {
		goto d
	}
	mj = *(*int32)(unsafe.Add(a, uint32(aT)))
	hl = mj + 1
	if 21 < uint32(hl) {
		goto d
	}
	hm = int32(1) << (uint(hl) % 32)
	if hm&2097014 != 0 {
		goto cS
	}
	if hm&2097288 != 0 {
		goto d2
	}
	ho = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1005, 8740595, ho, ho)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	goto d
aN:
	ag = 1
	goto k
aO:
	ag = 0
	goto k
aQ:
	ag = 0
	goto k
aR:
	bp = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	eV = 8679737
	if bp == eV {
		goto d3
	}
	if bp == 0 {
		goto d4
	}
	bq = bp
	br = eV
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if eW != kX {
		goto d6
	}
	eX = 1
	if eW != 0 {
		bq = bq + eX
		br = br + eX
		goto d5
	}
	ah = 1
O:
	if ah != 0 {
		goto cT
	}
	kY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	eY = kY
	goto aS
d3:
	ah = 1
	goto O
d4:
	ah = 0
	goto O
d6:
	ah = 0
	goto O
aT:
	ai = 1
	goto l
aU:
	ai = 0
	goto l
aW:
	ai = 0
	goto l
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	e3 = 8679737
	if bv == e3 {
		goto d7
	}
	if bv == 0 {
		goto d8
	}
	bw = bv
	bx = e3
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if e4 != k1 {
		goto ea
	}
	e5 = 1
	if e4 != 0 {
		bw = bw + e5
		bx = bx + e5
		goto d9
	}
	aj = 1
P:
	if aj != 0 {
		goto dX
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e6 = k2
	goto aY
d7:
	aj = 1
	goto P
d8:
	aj = 0
	goto P
ea:
	aj = 0
	goto P
aZ:
	ak = 1
	goto m
a0:
	ak = 0
	goto m
a2:
	ak = 0
	goto m
a3:
	bB = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	fb = 8679737
	if bB == fb {
		goto eb
	}
	if bB == 0 {
		goto ec
	}
	bC = bB
	bD = fb
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if fc != k5 {
		goto ee
	}
	fd = 1
	if fc != 0 {
		bC = bC + fd
		bD = bD + fd
		goto ed
	}
	al = 1
Q:
	if al != 0 {
		goto dV
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fe = k6
	goto a4
eb:
	al = 1
	goto Q
ec:
	al = 0
	goto Q
ee:
	al = 0
	goto Q
a5:
	am = 1
	goto n
a6:
	am = 0
	goto n
a8:
	am = 0
	goto n
a9:
	bH = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	fj = 8679737
	if bH == fj {
		goto ef
	}
	if bH == 0 {
		goto eg
	}
	bI = bH
	bJ = fj
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if fk != k9 {
		goto ei
	}
	fl = 1
	if fk != 0 {
		bI = bI + fl
		bJ = bJ + fl
		goto eh
	}
	an = 1
R:
	if an != 0 {
		goto dT
	}
	la = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fm = la
	goto ba
ef:
	an = 1
	goto R
eg:
	an = 0
	goto R
ei:
	an = 0
	goto R
bb:
	ao = 1
	goto o
bc:
	ao = 0
	goto o
be:
	ao = 0
	goto o
bf:
	bN = *(*int32)(unsafe.Add(a, uint32(fq)+8))
	fr = 8679737
	if bN == fr {
		goto ej
	}
	if bN == 0 {
		goto ek
	}
	bO = bN
	bP = fr
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if fs != ld {
		goto em
	}
	ft = 1
	if fs != 0 {
		bO = bO + ft
		bP = bP + ft
		goto el
	}
	ap = 1
S:
	if ap != 0 {
		goto dQ
	}
	le = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fu = le
	goto bg
ej:
	ap = 1
	goto S
ek:
	ap = 0
	goto S
em:
	ap = 0
	goto S
bh:
	aq = 1
	goto p
bi:
	aq = 0
	goto p
bk:
	aq = 0
	goto p
bl:
	bT = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	fz = 8679737
	if bT == fz {
		goto en
	}
	if bT == 0 {
		goto eo
	}
	bU = bT
	bV = fz
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if fA != lh {
		goto eq
	}
	fB = 1
	if fA != 0 {
		bU = bU + fB
		bV = bV + fB
		goto ep
	}
	ar = 1
T:
	if ar != 0 {
		goto dN
	}
	li = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fC = li
	goto bm
en:
	ar = 1
	goto T
eo:
	ar = 0
	goto T
eq:
	ar = 0
	goto T
bn:
	as = 1
	goto q
bo:
	as = 0
	goto q
bq:
	as = 0
	goto q
br:
	bZ = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	fH = 8679737
	if bZ == fH {
		goto er
	}
	if bZ == 0 {
		goto es
	}
	b0 = bZ
	b1 = fH
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if fI != ll {
		goto eu
	}
	fJ = 1
	if fI != 0 {
		b0 = b0 + fJ
		b1 = b1 + fJ
		goto et
	}
	at = 1
U:
	if at != 0 {
		goto dK
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fK = lm
	goto bs
er:
	at = 1
	goto U
es:
	at = 0
	goto U
eu:
	at = 0
	goto U
bt:
	au = 1
	goto r
bu:
	au = 0
	goto r
bw:
	au = 0
	goto r
bx:
	b5 = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	fP = 8679737
	if b5 == fP {
		goto ev
	}
	if b5 == 0 {
		goto ew
	}
	b6 = b5
	b7 = fP
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if fQ != lp {
		goto ey
	}
	fR = 1
	if fQ != 0 {
		b6 = b6 + fR
		b7 = b7 + fR
		goto ex
	}
	av = 1
V:
	if av != 0 {
		goto dH
	}
	lq = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fS = lq
	goto by
ev:
	av = 1
	goto V
ew:
	av = 0
	goto V
ey:
	av = 0
	goto V
bz:
	aw = 1
	goto s
bA:
	aw = 0
	goto s
bC:
	aw = 0
	goto s
bD:
	cb = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	fX = 8679737
	if cb == fX {
		goto ez
	}
	if cb == 0 {
		goto eA
	}
	cc = cb
	cd = fX
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if fY != lt {
		goto eC
	}
	fZ = 1
	if fY != 0 {
		cc = cc + fZ
		cd = cd + fZ
		goto eB
	}
	ax = 1
W:
	if ax != 0 {
		goto dE
	}
	lu = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f0 = lu
	goto bE
ez:
	ax = 1
	goto W
eA:
	ax = 0
	goto W
eC:
	ax = 0
	goto W
bF:
	ay = 1
	goto t
bG:
	ay = 0
	goto t
bI:
	ay = 0
	goto t
bJ:
	ch = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	f5 = 8679737
	if ch == f5 {
		goto eD
	}
	if ch == 0 {
		goto eE
	}
	ci = ch
	cj = f5
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if f6 != lx {
		goto eG
	}
	f7 = 1
	if f6 != 0 {
		ci = ci + f7
		cj = cj + f7
		goto eF
	}
	az = 1
X:
	if az != 0 {
		goto dv
	}
	ly = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f8 = ly
	goto bK
eD:
	az = 1
	goto X
eE:
	az = 0
	goto X
eG:
	az = 0
	goto X
bL:
	aA = 1
	goto u
bM:
	aA = 0
	goto u
bO:
	aA = 0
	goto u
bP:
	cn = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	gd = 8679737
	if cn == gd {
		goto eH
	}
	if cn == 0 {
		goto eI
	}
	co = cn
	cp = gd
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if ge != lB {
		goto eK
	}
	gf = 1
	if ge != 0 {
		co = co + gf
		cp = cp + gf
		goto eJ
	}
	aB = 1
Y:
	if aB != 0 {
		goto dn
	}
	lC = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gg = lC
	goto bQ
eH:
	aB = 1
	goto Y
eI:
	aB = 0
	goto Y
eK:
	aB = 0
	goto Y
bR:
	aC = 1
	goto v
bS:
	aC = 0
	goto v
bU:
	aC = 0
	goto v
bV:
	ct = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	gl = 8679737
	if ct == gl {
		goto eL
	}
	if ct == 0 {
		goto eM
	}
	cu = ct
	cv = gl
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if gm != lF {
		goto eO
	}
	gn = 1
	if gm != 0 {
		cu = cu + gn
		cv = cv + gn
		goto eN
	}
	aD = 1
Z:
	if aD != 0 {
		goto de
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gp = lG
	goto bW
eL:
	aD = 1
	goto Z
eM:
	aD = 0
	goto Z
eO:
	aD = 0
	goto Z
bX:
	aE = 1
	goto w
bY:
	aE = 0
	goto w
b0:
	aE = 0
	goto w
b1:
	cz = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	gu = 8679737
	if cz == gu {
		goto eP
	}
	if cz == 0 {
		goto eQ
	}
	cA = cz
	cB = gu
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if gv != lJ {
		goto eS
	}
	gw = 1
	if gv != 0 {
		cA = cA + gw
		cB = cB + gw
		goto eR
	}
	aF = 1
aa:
	if aF != 0 {
		goto db
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gx = lK
	goto b2
eP:
	aF = 1
	goto aa
eQ:
	aF = 0
	goto aa
eS:
	aF = 0
	goto aa
b3:
	aG = 1
	goto x
b4:
	aG = 0
	goto x
b6:
	aG = 0
	goto x
b7:
	cF = *(*int32)(unsafe.Add(a, uint32(gB)+8))
	gC = 8679737
	if cF == gC {
		goto eT
	}
	if cF == 0 {
		goto eU
	}
	cG = cF
	cH = gC
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if gD != lN {
		goto eW
	}
	gE = 1
	if gD != 0 {
		cG = cG + gE
		cH = cH + gE
		goto eV
	}
	aH = 1
ab:
	if aH != 0 {
		goto cR
	}
	lO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gF = lO
	goto b8
eT:
	aH = 1
	goto ab
eU:
	aH = 0
	goto ab
eW:
	aH = 0
	goto ab
b9:
	aI = 1
	goto y
ca:
	aI = 0
	goto y
cc:
	aI = 0
	goto y
cd:
	cL = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	gK = 8679737
	if cL == gK {
		goto eX
	}
	if cL == 0 {
		goto eY
	}
	cM = cL
	cN = gK
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if gL != lR {
		goto e0
	}
	gM = 1
	if gL != 0 {
		cM = cM + gM
		cN = cN + gM
		goto eZ
	}
	aJ = 1
ac:
	if aJ != 0 {
		goto cG
	}
	lS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gN = lS
	goto ce
eX:
	aJ = 1
	goto ac
eY:
	aJ = 0
	goto ac
e0:
	aJ = 0
	goto ac
cf:
	aK = 1
	goto z
cg:
	aK = 0
	goto z
ci:
	aK = 0
	goto z
cj:
	cR = *(*int32)(unsafe.Add(a, uint32(gR)+8))
	gS = 8679737
	if cR == gS {
		goto e1
	}
	if cR == 0 {
		goto e2
	}
	cS = cR
	cT = gS
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if gT != lV {
		goto e4
	}
	gU = 1
	if gT != 0 {
		cS = cS + gU
		cT = cT + gU
		goto e3
	}
	aL = 1
ad:
	if aL != 0 {
		goto c9
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gV = lW
	goto ck
e1:
	aL = 1
	goto ad
e2:
	aL = 0
	goto ad
e4:
	aL = 0
	goto ad
cl:
	aM = 1
	goto A
cm:
	aM = 0
	goto A
co:
	aM = 0
	goto A
cp:
	cX = *(*int32)(unsafe.Add(a, uint32(gZ)+8))
	g0 = 8679737
	if cX == g0 {
		goto e5
	}
	if cX == 0 {
		goto e6
	}
	cY = cX
	cZ = g0
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if g1 != lZ {
		goto e8
	}
	g2 = 1
	if g1 != 0 {
		cY = cY + g2
		cZ = cZ + g2
		goto e7
	}
	aN = 1
ae:
	if aN != 0 {
		goto c6
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	g3 = l2
	goto cq
e5:
	aN = 1
	goto ae
e6:
	aN = 0
	goto ae
e8:
	aN = 0
	goto ae
cr:
	aO = 1
	goto B
cs:
	aO = 0
	goto B
cu:
	aO = 0
	goto B
cv:
	c3 = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	g8 = 8679737
	if c3 == g8 {
		goto e9
	}
	if c3 == 0 {
		goto fa
	}
	c4 = c3
	c5 = g8
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if g9 != l5 {
		goto fc
	}
	ha = 1
	if g9 != 0 {
		c4 = c4 + ha
		c5 = c5 + ha
		goto fb
	}
	aP = 1
af:
	if aP != 0 {
		goto cW
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	hb = l6
	goto cw
e9:
	aP = 1
	goto af
fa:
	aP = 0
	goto af
fc:
	aP = 0
	goto af
cx:
	aQ = 1
	goto C
cy:
	aQ = 0
	goto C
cA:
	aQ = 0
	goto C
cB:
	aR = 1
	goto D
cC:
	aR = 0
	goto D
cE:
	aR = 0
	goto D
a:
	m.StepsLeft = b
	return 0
dY:
	c = 0
	goto b
dZ:
	hi = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1004, 8738114, hi, hi)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	c = p
	goto b
d0:
	hk = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	if hk == 0 {
		goto E
	}
	dc = hk
	goto d1
d2:
	hn = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1003, 8728844, hn, hn)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	goto d
dW:
	c = 0
	goto b
dU:
	c = 0
	goto b
dR:
	c = 0
	goto b
dS:
	mt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1023, 8726435, mt, 0)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	c = O
	goto b
dO:
	c = 0
	goto b
dP:
	my = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1023, 8726435, my, 0)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	c = P
	goto b
dL:
	c = 0
	goto b
dM:
	mD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1023, 8726435, mD, 0)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	c = Q
	goto b
dI:
	c = 0
	goto b
dJ:
	mI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1023, 8726435, mI, 0)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	c = D
	goto b
dF:
	c = 0
	goto b
dG:
	mN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1023, 8726435, mN, 0)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	c = R
	goto b
dw:
	c = 0
	goto b
ag:
	m2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if m2 != 0 {
		goto fd
	}
fe:
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	hK = *(*int32)(unsafe.Add(a, uint32(m4)+28))
	if hK != 0 {
		hL = hK
		goto ay
	}
	m.StepsLeft = b - 1
	di = Fn5100(m, 10)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(m6)+28)) = di
	if di != 0 {
		hL = di
		goto ay
	}
	dj = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1098, 8738891, dj, dj)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	c = dj
	goto b
dx:
	hx = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1102, 8741672, hx, hx)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto ag
ff:
	mY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	mZ = Fn10729(m, mY, 0, 1)
	a = m.M
	b = m.StepsLeft
	if mZ == 0 {
		goto ag
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1100, 8742082, m0, 0)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	goto ag
M:
	goto ff
dz:
	aW = aW + 1
	goto dy
N:
	mX = 0
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(mX)
	goto M
dA:
	F = E
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch hC {
	case 0:
		goto M
	default:
	case 9, 10, 13, 32:
		goto fg
	}
	F = F + 1
	goto az
fg:
	hD = hC
	dd = F
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch hD & 255 {
	case 0:
		dh = F
		goto N
	default:
	case 9, 10, 13, 32:
		goto fi
	}
	F = dd
	goto az
fi:
	hE = dd + 1
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	hD = mV
	dd = hE
	goto fh
dC:
	df = de
	dg = aX
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch df & 255 {
	case 0:
		dh = S
		goto N
	default:
		hG = df
		hH = dg
		goto dD
	case 9, 10, 13, 32:
	}
	hF = dg + 1
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	df = mW
	dg = hF
	goto fj
fd:
	hJ = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1103, 8726333, hJ, hJ)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	goto fe
ay:
	m8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	m9 = Fn5109(m, hL, m8, h)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	if 0 <= m9 {
		c = h
		goto b
	}
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = *(*int32)(unsafe.Add(a, uint32(nb)+28))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = 0
	if base.B2i32(T == z)|base.B2i32(U == z) != 0 {
		r = z
		goto f
	}
	hM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if hM == 0 {
		r = z
		goto f
	}
	hN = *(*int32)(unsafe.Add(a, uint32(T)+16))
	hO = base.I32_rotl(hN, int32(15))
	hP = hN ^ 15104
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if hQ != 0 {
		goto fk
	}
	dm = hP
	hW = hO
fl:
	hX = *(*int32)(unsafe.Add(a, uint32(T)))
	hY = dm * 81
	hZ = 7
	dn = 5
	do = base.I32_rotl(hY+base.I32_rotl(hW+dm*9, hZ)*dn, hZ) * dn
	dp = do ^ hY + base.I32_rotl(do, int32(14))
	dq = dp ^ do + base.I32_rotl(dp, int32(26))
	h0 = dq ^ dp + base.I32_rotl(dq, dn)
	h1 = h0 ^ dq + base.I32_rotl(h0, int32(24))
	dr = hM - 1
	h2 = h1 & dr
	h3 = hX + h2*20
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	if h4 == 0 {
		r = z
		goto f
	}
	q = h3
	ds = 0
	h5 = h4
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h5 != h1|-2147483648 {
		goto ah
	}
	nc = *(*int32)(unsafe.Add(a, uint32(T)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if base.B2i32(nc == 0)|base.B2i32(h6 != U) != 0 {
		goto aA
	}
	nd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if nd != 0 {
		goto aA
	}
	ne = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ne == 0 {
		goto aB
	}
aA:
	m.StepsLeft = b - 1
	nf = Fn10589(m, h6, U)
	a = m.M
	b = m.StepsLeft
	if nf != 0 {
		goto ah
	}
	ng = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ng != 0 {
		goto ah
	}
	nh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if nh == 0 {
		goto aB
	}
ah:
	h7 = ds + (h2 + 1)
	if h7&dr != 0 {
		goto fn
	}
	dt = hX
fo:
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if du == 0 {
		r = z
		goto f
	}
	h8 = ds + 1
	if uint32(h8) <= uint32((h7-du)&dr) {
		q = dt
		ds = h8
		h5 = du
		goto fm
	}
	r = z
f:
	if r == 0 {
		goto fp
	}
	nl = *(*int32)(unsafe.Add(a, uint32(r)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = nl
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = h
	c = h
	goto b
fk:
	hR = hQ
	hS = hP
	dk = U + 1
	hT = hO
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = (hS + hR&255) * 9
	hU = base.I32_rotl(dl+hT, int32(7)) * 5
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if hV != 0 {
		hR = hV
		hS = dl
		dk = dk + 1
		hT = hU
		goto fq
	}
	dm = dl
	hW = hU
	goto fl
fr:
	ni = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = ni
	goto f
aB:
	goto fr
fn:
	dt = q + 20
	goto fo
fp:
	h9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if h9 != 0 {
		goto fs
	}
	dv = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1098, 8730922, dv, dv)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	c = dv
	goto b
fs:
	ia = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1098, 8757443, h9, ia)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	c = ia
	goto b
do:
	ib = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1110, 8741206, ib, ib)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	c = l
	goto b
ft:
	m.StepsLeft = b - 1
	ns = Fn10729(m, n, 0, 1)
	a = m.M
	b = m.StepsLeft
	if ns != 0 {
		goto fu
	}
fv:
	m.StepsLeft = b - 1
	io = Fn5736(m, l1)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	if io == 0 {
		goto fw
	}
	e = io
fx:
	m.StepsLeft = b - 1
	f = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	if f == 0 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	W = *(*int32)(unsafe.Add(a, _consts[136]))
	A = 0
	if base.B2i32(W == A)|base.B2i32(e == A) != 0 {
		o = A
		goto g
	}
	ip = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if ip == 0 {
		o = A
		goto g
	}
	iq = *(*int32)(unsafe.Add(a, uint32(W)+16))
	ir = base.I32_rotl(iq, int32(15))
	is = iq ^ 15104
	it = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if it != 0 {
		goto fz
	}
	dD = is
	iz = ir
fA:
	iA = *(*int32)(unsafe.Add(a, uint32(W)))
	iB = dD * 81
	iC = 7
	dE = 5
	dF = base.I32_rotl(iB+base.I32_rotl(iz+dD*9, iC)*dE, iC) * dE
	dG = dF ^ iB + base.I32_rotl(dF, int32(14))
	dH = dG ^ dF + base.I32_rotl(dG, int32(26))
	iD = dH ^ dG + base.I32_rotl(dH, dE)
	iE = iD ^ dH + base.I32_rotl(iD, int32(24))
	dI = ip - 1
	iF = iE & dI
	iG = iA + iF*20
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	if iH == 0 {
		o = A
		goto g
	}
	s = iG
	dJ = 0
	iI = iH
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iI != iE|-2147483648 {
		goto ai
	}
	nC = *(*int32)(unsafe.Add(a, uint32(W)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if base.B2i32(nC == 0)|base.B2i32(iJ != e) != 0 {
		goto aC
	}
	nD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if nD != 0 {
		goto aC
	}
	nE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if nE == 0 {
		goto aD
	}
aC:
	m.StepsLeft = b - 1
	nF = Fn10589(m, iJ, e)
	a = m.M
	b = m.StepsLeft
	if nF != 0 {
		goto ai
	}
	nG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if nG != 0 {
		goto ai
	}
	nH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if nH == 0 {
		goto aD
	}
ai:
	iK = dJ + (iF + 1)
	if iK&dI != 0 {
		goto fC
	}
	dK = iA
fD:
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if dL == 0 {
		o = A
		goto g
	}
	iL = dJ + 1
	if uint32(iL) <= uint32((iK-dL)&dI) {
		s = dK
		dJ = iL
		iI = dL
		goto fB
	}
	o = A
g:
	if o == 0 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	iM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if iM == 0 {
		goto fF
	}
	nL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	nN = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, nL, nM)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	if nN != 1 {
		goto fG
	}
	iN = 8449285
	if e == iN {
		goto fH
	}
	if e == 0 {
		goto fI
	}
	dM = e
	dN = iN
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if iO != nR {
		goto fK
	}
	iP = 1
	if iO != 0 {
		dM = dM + iP
		dN = dN + iP
		goto fJ
	}
	a0 = 1
aj:
	if a0 == 0 {
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iQ = 8640530
	if dO == iQ {
		goto fL
	}
	if dO == 0 {
		goto fM
	}
	dP = dO
	dQ = iQ
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if iR != nS {
		goto fO
	}
	iS = 1
	if iR != 0 {
		dP = dP + iS
		dQ = dQ + iS
		goto fN
	}
	a1 = 1
ak:
	if a1 == 0 {
		goto fP
	}
fQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 1
h:
	iW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if iW == 0 {
		c = f
		goto b
	}
	i = iW
	X = 0
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	iX = 8507108
	if dU == iX {
		goto fS
	}
	if dU == 0 {
		goto fT
	}
	dV = dU
	dW = iX
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if iY != nU {
		goto fV
	}
	iZ = 1
	if iY != 0 {
		dV = dV + iZ
		dW = dW + iZ
		goto fU
	}
	a3 = 1
al:
	if a3 != 0 {
		goto fW
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	jb = 8410568
	if d3 == jb {
		goto fX
	}
	if d3 == 0 {
		goto fY
	}
	d4 = d3
	d5 = jb
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if jc != n4 {
		goto f0
	}
	jd = 1
	if jc != 0 {
		d4 = d4 + jd
		d5 = d5 + jd
		goto fZ
	}
	a7 = 1
am:
	if a7 != 0 {
		goto f1
	}
	d7 = i
f2:
	n8 = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, d7, 1009, 8732922, n8, 0)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	c = f
	goto b
K:
	goto ft
dq:
	aY = aY + 1
	goto dp
L:
	nr = 0
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(nr)
	goto K
dr:
	G = n
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch ih {
	case 0:
		goto K
	default:
	case 9, 10, 13, 32:
		goto f3
	}
	G = G + 1
	goto aE
f3:
	ii = ih
	dw = G
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ii & 255 {
	case 0:
		dA = G
		goto L
	default:
	case 9, 10, 13, 32:
		goto f5
	}
	G = dw
	goto aE
f5:
	ij = dw + 1
	np = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	ii = np
	dw = ij
	goto f4
dt:
	dy = dx
	dz = aZ
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch dy & 255 {
	case 0:
		dA = V
		goto L
	default:
		il = dy
		im = dz
		goto du
	case 9, 10, 13, 32:
	}
	ik = dz + 1
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(ik))))
	dy = nq
	dz = ik
	goto f6
fu:
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1112, 8742010, n, 0)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	goto fv
fw:
	m.StepsLeft = b - 1
	nv = Fn5022(m, 8679737)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	e = nv
	goto fx
fy:
	ny = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[ny].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[nA].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	c = 0
	goto b
fz:
	iu = it
	iv = is
	dB = e + 1
	iw = ir
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = (iv + iu&255) * 9
	ix = base.I32_rotl(dC+iw, int32(7)) * 5
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if iy != 0 {
		iu = iy
		iv = dC
		dB = dB + 1
		iw = ix
		goto f7
	}
	dD = dC
	iz = ix
	goto fA
f8:
	nI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	o = nI
	goto g
aD:
	goto f8
fC:
	dK = s + 20
	goto fD
fE:
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1116, 8757404, e, 0)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	goto h
fF:
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1026, 8758136, e, 0)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	goto h
fG:
	nP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1111, 8757350, nP, e)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	goto h
fH:
	a0 = 1
	goto aj
fI:
	a0 = 0
	goto aj
fK:
	a0 = 0
	goto aj
fL:
	a1 = 1
	goto ak
fM:
	a1 = 0
	goto ak
fO:
	a1 = 0
	goto ak
fP:
	dR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iT = 8627283
	if dR == iT {
		goto f9
	}
	if dR == 0 {
		goto ga
	}
	dS = dR
	dT = iT
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if iU != nT {
		goto gc
	}
	iV = 1
	if iU != 0 {
		dS = dS + iV
		dT = dT + iV
		goto gb
	}
	a2 = 1
an:
	if a2 == 0 {
		goto h
	}
	goto fQ
f9:
	a2 = 1
	goto an
ga:
	a2 = 0
	goto an
gc:
	a2 = 0
	goto an
fS:
	a3 = 1
	goto al
fT:
	a3 = 0
	goto al
fV:
	a3 = 0
	goto al
fW:
	i0 = 8679737
	if e == i0 {
		goto gd
	}
	if e == 0 {
		goto ge
	}
	dX = e
	dY = i0
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if i1 != nV {
		goto gg
	}
	i2 = 1
	if i1 != 0 {
		dX = dX + i2
		dY = dY + i2
		goto gf
	}
	a4 = 1
ao:
	if a4 != 0 {
		goto gh
	}
	m.StepsLeft = b - 1
	B = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	if B != 0 {
		goto gi
	}
	i9 = X
gj:
	n3 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	d2 = n3
	ja = i9
gk:
	if d2 != 0 {
		i = d2
		X = ja
		goto fR
	}
	c = f
	goto b
gd:
	a4 = 1
	goto ao
ge:
	a4 = 0
	goto ao
gg:
	a4 = 0
	goto ao
gh:
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1058, 8730872, e, 0)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	i3 = i
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i3)+24))
	if a5 == 0 {
		c = f
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	i4 = 8507108
	if dZ == i4 {
		goto gm
	}
	if dZ == 0 {
		goto gn
	}
	d0 = dZ
	d1 = i4
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if i5 != nX {
		goto gq
	}
	i6 = 1
	if i5 != 0 {
		d0 = d0 + i6
		d1 = d1 + i6
		goto gp
	}
	a6 = 1
ap:
	if a6 != 0 {
		i3 = a5
		goto gl
	}
	d2 = a5
	ja = X
	goto gk
gm:
	a6 = 1
	goto ap
gn:
	a6 = 0
	goto ap
gq:
	a6 = 0
	goto ap
gi:
	*(*int32)(unsafe.Add(a, uint32(B))) = 6
	m.StepsLeft = b - 1
	i7 = Fn5470(m, i, 8553823)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i7
	if i7 == 0 {
		goto gr
	}
gs:
	m.StepsLeft = b - 1
	n1 = Fn5441(m, i)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n1
	if X == 0 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = B
gu:
	i9 = B
	goto gj
gr:
	i8 = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1059, 8741653, i8, i8)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	goto gs
gt:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	goto gu
fX:
	a7 = 1
	goto am
fY:
	a7 = 0
	goto am
f0:
	a7 = 0
	goto am
f1:
	m.StepsLeft = b - 1
	a8 = Fn5692(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	if a8 == 0 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a8
	je = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if je == 0 {
		goto gv
	}
	d6 = je
	a9 = 0
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ba = Fn5734(m, l0, d6)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	if ba != 0 {
		goto gx
	}
	jg = a9
gy:
	jh = *(*int32)(unsafe.Add(a, uint32(d6)+24))
	if jh != 0 {
		d6 = jh
		a9 = jg
		goto gw
	}
gz:
	ji = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ji == 0 {
		c = f
		goto b
	}
	d7 = ji
	goto f2
gv:
	jf = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, i, 1030, 8728663, jf, jf)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	goto gz
gx:
	if a9 == 0 {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+32)) = ba
gB:
	jg = ba
	goto gy
gA:
	*(*int32)(unsafe.Add(a, uint32(a8)+24)) = ba
	goto gB
df:
	c = 0
	goto b
aq:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if eq == 0 {
		goto gC
	}
	oC = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	if uint32(oC-3) <= 1 {
		goto gD
	}
gE:
	jT = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1108, 8728484, jT, jT)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	c = d
	goto b
dg:
	aa = 0
	ep = l
	goto aq
gF:
	m.StepsLeft = b - 1
	og = Fn10729(m, t, 0, 1)
	a = m.M
	b = m.StepsLeft
	if og != 0 {
		goto gG
	}
gH:
	m.StepsLeft = b - 1
	ju = Fn5736(m, l1)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	if ju == 0 {
		goto gI
	}
	j = ju
gJ:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	u = 0
	Z = *(*int32)(unsafe.Add(a, _consts[136]))
	if base.B2i32(Z == u)|base.B2i32(j == u) != 0 {
		k = u
		goto i
	}
	jv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if jv == 0 {
		k = u
		goto i
	}
	jw = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	jx = base.I32_rotl(jw, int32(15))
	jy = jw ^ 15104
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if jz != 0 {
		goto gK
	}
	ef = jy
	jF = jx
gL:
	jG = *(*int32)(unsafe.Add(a, uint32(Z)))
	jH = ef * 81
	jI = 7
	eg = 5
	eh = base.I32_rotl(jH+base.I32_rotl(jF+ef*9, jI)*eg, jI) * eg
	ei = eh ^ jH + base.I32_rotl(eh, int32(14))
	ej = ei ^ eh + base.I32_rotl(ei, int32(26))
	jJ = ej ^ ei + base.I32_rotl(ej, eg)
	jK = jJ ^ ej + base.I32_rotl(jJ, int32(24))
	ek = jv - 1
	jL = jK & ek
	jM = jG + jL*20
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	if jN == 0 {
		k = u
		goto i
	}
	v = jM
	el = 0
	jO = jN
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jO != jK|-2147483648 {
		goto ar
	}
	ol = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if base.B2i32(ol == 0)|base.B2i32(jP != j) != 0 {
		goto aF
	}
	om = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if om != 0 {
		goto aF
	}
	on = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if on == 0 {
		goto aG
	}
aF:
	m.StepsLeft = b - 1
	oo = Fn10589(m, jP, j)
	a = m.M
	b = m.StepsLeft
	if oo != 0 {
		goto ar
	}
	op = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if op != 0 {
		goto ar
	}
	oq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if oq == 0 {
		goto aG
	}
ar:
	jQ = el + (jL + 1)
	if jQ&ek != 0 {
		goto gN
	}
	em = jG
gO:
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	if en == 0 {
		k = u
		goto i
	}
	jR = el + 1
	if uint32(jR) <= uint32((jQ-en)&ek) {
		v = em
		el = jR
		jO = en
		goto gM
	}
	k = u
i:
	if k == 0 {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	jS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jS == 0 {
		goto gQ
	}
	ou = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	ow = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, ou, ov)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if ow == 1 {
		eo = 1
		goto aH
	}
	oy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1111, 8757350, oy, j)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	eo = 0
aH:
	aa = k
	ep = eo
	goto aq
I:
	goto gF
di:
	bb = bb + 1
	goto dh
J:
	of = 0
	*(*uint8)(unsafe.Add(a, uint32(ec))) = uint8(of)
	goto I
dj:
	H = t
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	switch jn {
	case 0:
		goto I
	default:
	case 9, 10, 13, 32:
		goto gR
	}
	H = H + 1
	goto aI
gR:
	jo = jn
	d8 = H
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch jo & 255 {
	case 0:
		ec = H
		goto J
	default:
	case 9, 10, 13, 32:
		goto gT
	}
	H = d8
	goto aI
gT:
	jp = d8 + 1
	od = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	jo = od
	d8 = jp
	goto gS
dl:
	ea = d9
	eb = bc
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ea & 255 {
	case 0:
		ec = Y
		goto J
	default:
		jr = ea
		js = eb
		goto dm
	case 9, 10, 13, 32:
	}
	jq = eb + 1
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(jq))))
	ea = oe
	eb = jq
	goto gU
gG:
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1112, 8741976, t, 0)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	goto gH
gI:
	m.StepsLeft = b - 1
	oj = Fn5022(m, 8679737)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	j = oj
	goto gJ
gK:
	jA = jz
	jB = jy
	ed = j + 1
	jC = jx
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = (jB + jA&255) * 9
	jD = base.I32_rotl(ee+jC, int32(7)) * 5
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if jE != 0 {
		jA = jE
		jB = ee
		ed = ed + 1
		jC = jD
		goto gV
	}
	ef = ee
	jF = jD
	goto gL
gW:
	or = *(*int32)(unsafe.Add(a, uint32(v)+16))
	k = or
	goto i
aG:
	goto gW
gN:
	em = v + 20
	goto gO
gP:
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1116, 8757404, j, 0)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	aa = u
	ep = l
	goto aq
gQ:
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1026, 8758136, j, 0)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	eo = l
	goto aH
gC:
	m.StepsLeft = b - 1
	oA = Fn5022(m, 8762000)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = oA
	c = d
	goto b
gX:
	m.StepsLeft = b - 1
	er = Fn5441(m, l1)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = er
	if er == 0 {
		goto gY
	}
	if aa == 0 {
		c = d
		goto b
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if base.B2i32(jV == 0)|(ep^1) != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
	oH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	oJ = m.T0[jV].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, oH, oI, er, N+12, l1)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	if oJ != 1 {
		goto gZ
	}
	jW = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if jW == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = jW
	c = d
	goto b
gD:
	oD = *(*int32)(unsafe.Add(a, uint32(eq)+24))
	if oD == 0 {
		goto gX
	}
	goto gE
gY:
	jU = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1120, 8728734, jU, jU)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	c = d
	goto b
gZ:
	oL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	oM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1051, 8757731, oL, oM)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	c = d
	goto b
dc:
	c = 0
	goto b
dd:
	oP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1023, 8726435, oP, 0)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	c = ab
	goto b
da:
	c = 0
	goto b
c7:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = oW
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = es
	goto c8
cX:
	j0 = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1063, 8736785, j0, j0)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	c = l
	goto b
cY:
	c = 0
	goto b
as:
	pd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if pd != 0 {
		goto g0
	}
g1:
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ke = *(*int32)(unsafe.Add(a, uint32(pf)+28))
	if ke != 0 {
		kf = ke
		goto aJ
	}
	m.StepsLeft = b - 1
	ey = Fn5100(m, 10)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(ph)+28)) = ey
	if ey != 0 {
		kf = ey
		goto aJ
	}
	ez = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1060, 8738891, ez, ez)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	c = ez
	goto b
cZ:
	j1 = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1062, 8741689, j1, j1)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	goto as
g2:
	o9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	pa = Fn10729(m, o9, 0, 1)
	a = m.M
	b = m.StepsLeft
	if pa == 0 {
		goto as
	}
	pb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1061, 8742114, pb, 0)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	goto as
G:
	goto g2
c1:
	be = be + 1
	goto c0
H:
	o8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(o8)
	goto G
c2:
	J = I
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	switch j6 {
	case 0:
		goto G
	default:
	case 9, 10, 13, 32:
		goto g3
	}
	J = J + 1
	goto aK
g3:
	j7 = j6
	et = J
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch j7 & 255 {
	case 0:
		ex = J
		goto H
	default:
	case 9, 10, 13, 32:
		goto g5
	}
	J = et
	goto aK
g5:
	j8 = et + 1
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(j8))))
	j7 = o6
	et = j8
	goto g4
c4:
	ev = eu
	ew = bf
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ev & 255 {
	case 0:
		ex = ac
		goto H
	default:
		ka = ev
		kb = ew
		goto c5
	case 9, 10, 13, 32:
	}
	j9 = ew + 1
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(j9))))
	ev = o7
	ew = j9
	goto g6
g0:
	kd = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1064, 8726351, kd, kd)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	goto g1
aJ:
	kg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kg == 0 {
		c = g
		goto b
	}
	m.StepsLeft = b - 1
	pj = Fn5109(m, kf, kg, g)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	if 0 <= pj {
		c = g
		goto b
	}
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(pl)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = 0
	if base.B2i32(ad == C)|base.B2i32(ae == C) != 0 {
		x = C
		goto j
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if kh == 0 {
		x = C
		goto j
	}
	ki = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	kj = base.I32_rotl(ki, int32(15))
	kk = ki ^ 15104
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if kl != 0 {
		goto g7
	}
	eC = kk
	kr = kj
g8:
	ks = *(*int32)(unsafe.Add(a, uint32(ad)))
	kt = eC * 81
	ku = 7
	eD = 5
	eE = base.I32_rotl(kt+base.I32_rotl(kr+eC*9, ku)*eD, ku) * eD
	eF = eE ^ kt + base.I32_rotl(eE, int32(14))
	eG = eF ^ eE + base.I32_rotl(eF, int32(26))
	kv = eG ^ eF + base.I32_rotl(eG, eD)
	kw = kv ^ eG + base.I32_rotl(kv, int32(24))
	eH = kh - 1
	kx = kw & eH
	ky = ks + kx*20
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	if kz == 0 {
		x = C
		goto j
	}
	w = ky
	eI = 0
	kA = kz
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kA != kw|-2147483648 {
		goto at
	}
	pm = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	kB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if base.B2i32(pm == 0)|base.B2i32(kB != ae) != 0 {
		goto aL
	}
	pn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if pn != 0 {
		goto aL
	}
	po = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if po == 0 {
		goto aM
	}
aL:
	m.StepsLeft = b - 1
	pp = Fn10589(m, kB, ae)
	a = m.M
	b = m.StepsLeft
	if pp != 0 {
		goto at
	}
	pq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if pq != 0 {
		goto at
	}
	pr = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if pr == 0 {
		goto aM
	}
at:
	kC = eI + (kx + 1)
	if kC&eH != 0 {
		goto ha
	}
	eJ = ks
hb:
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if eK == 0 {
		x = C
		goto j
	}
	kD = eI + 1
	if uint32(kD) <= uint32((kC-eK)&eH) {
		w = eJ
		eI = kD
		kA = eK
		goto g9
	}
	x = C
j:
	if x == 0 {
		goto hc
	}
	pv = *(*int32)(unsafe.Add(a, uint32(x)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = pv
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = g
	c = g
	goto b
g7:
	km = kl
	kn = kk
	eA = ae + 1
	ko = kj
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = (kn + km&255) * 9
	kp = base.I32_rotl(eB+ko, int32(7)) * 5
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if kq != 0 {
		km = kq
		kn = eB
		eA = eA + 1
		ko = kp
		goto hd
	}
	eC = eB
	kr = kp
	goto g8
he:
	ps = *(*int32)(unsafe.Add(a, uint32(w)+16))
	x = ps
	goto j
aM:
	goto he
ha:
	eJ = w + 20
	goto hb
hc:
	pt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	kE = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1060, 8757472, pt, kE)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	c = kE
	goto b
cU:
	kF = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1023, 8726540, kF, kF)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	c = l
	goto b
cV:
	c = 0
	goto b
cI:
	L = bj
	goto cJ
cK:
	pL = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	Fn5687(m, l0, l1, 1031, 8726456, pL, 0)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	kR = 0
	goto cQ
cL:
	bk = l1
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if pO != 1 {
		eN = af
		goto ax
	}
	m.StepsLeft = b - 1
	eM = Fn5470(m, bk, 8443297)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	if eM == 0 {
		goto hg
	}
	m.StepsLeft = b - 1
	pQ = Fn5474(m, L, 8443297, eM)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	kL = eM
	goto cM
hg:
	kK = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if kK != 0 {
		bk = kK
		goto hf
	}
	eN = af
	goto ax
cO:
	eP = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, eP, 1098, 8738891, eP, eP)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	goto e
cN:
	kQ = kN
	goto cP
}
func Fn5737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, f, d, G, H, r, I, s, J, t, K, L, N, u, j, O int32
	var P, Q, R, S, T, v, w, U, g, c, V, W, k, x, l, n int32
	var y, X, z, h, Y, o, A, p, q, B, Z, C, i, aa, ab, ac int32
	var ad, e, D, E int32
	_ = O
	F = m.G0
	f = F - 48
	m.G0 = f
	m.StepsLeft = a - 1
	d = Fn5692(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 19
	H = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if H != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	r = Fn5100(m, 10)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = r
	if r != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if s == 0 {
		goto h
	}
	t = 0
i:
	K = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = K + 1
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5484(m, s, t, L, 18, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	v = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if v == 0 {
		goto j
	}
	g = 0
	c = v
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if V == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if W != 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	x = 8418064
	if k == x {
		goto l
	}
	if k == 0 {
		goto m
	}
	l = k
	n = x
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if y != X {
		goto o
	}
	z = 1
	if y != 0 {
		l = l + z
		n = n + z
		goto n
	}
	h = 1
c:
	if h == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+36))
	o = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	A = 8679737
	if o == A {
		goto p
	}
	if o == 0 {
		goto q
	}
	p = o
	q = A
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if B != Z {
		goto s
	}
	C = 1
	if B != 0 {
		p = p + C
		q = q + C
		goto r
	}
	i = 1
d:
	if i == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	aa = Fn5733(m, l0, c)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = aa
t:
	if e != 0 {
		goto u
	}
	D = g
v:
	E = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if E != 0 {
		g = D
		c = E
		goto k
	}
e:
	m.G0 = f + 48
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
f:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = u + 1
	*(*int32)(unsafe.Add(b, uint32(f))) = u
	j = f + 16
	m.StepsLeft = a - 1
	O = Fn10564(m, j, 32, 8602932, f)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	R = Fn5109(m, Q, j, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 0 <= R {
		goto g
	}
	m.StepsLeft = a - 1
	Fn5687(m, l0, l1, 1045, 8742249, j, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
h:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	t = J
	goto i
j:
	w = 0
	m.StepsLeft = a - 1
	Fn5687(m, l0, l1, 1048, 8726486, w, w)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
b:
	m.StepsLeft = a - 1
	ac = Fn5734(m, l0, c)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = ac
	goto t
l:
	h = 1
	goto c
m:
	h = 0
	goto c
o:
	h = 0
	goto c
p:
	i = 1
	goto d
q:
	i = 0
	goto d
s:
	i = 0
	goto d
u:
	*(*int32)(unsafe.Add(b, uint32(e)+28)) = d
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = e
x:
	D = e
	goto v
w:
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = e
	goto x
}
func Fn5887(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b1, h, c, dP, ik, il, im, b2, dQ, b3, dR, dS, in, dT, dU, b4 int32
	var dV, io, dW, aa, ip, b5, aN, dX, iq, ab, dY, dZ, d0, ac, d1, d2 int32
	var ir, is, it, iu, iv, d3, b6, ad, d4, d5, d6, ae, d7, d8, iw, ix int32
	var d9, iy, iz, ea, iA, eb, iB, aO, iC, ec, iD, iE, iF, iG, af, iH int32
	var ed, g, iI, iJ, iK, iL, b7, iM, iN, ee, aP, iO, iP, iQ, iR, iS int32
	var iT, iU, iV, b8, iW, iX, ef, aQ, iY, iZ, i0, Q, b9, eg, eh, ei int32
	var i1, bl, ej, i2, ca, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd int32
	var je, cb, aR, jf, jg, jh, ji, ag, bm, ek, jj, ah, jk, jl, el, jm int32
	var em, jn, bn, jo, en, jp, jq, eo, jr, ep, js, eq, jt, er, ju, es int32
	var jv, jw, cc, jx, jy, cd, ce, jz, cf, jA, jB, jC, jD, cg, jE, et int32
	var jF, eu, aS, jG, jH, jI, ch, ev, jJ, ai, jK, jL, jM, ew, jN, y int32
	var ci, ex, cj, ey, jO, jP, ez, jQ, eA, jR, eB, aj, jS, eC, jT, jU int32
	var jV, eD, eE, bo, jW, aT, eF, ck, cl, jX, jY, jZ, eG, j0, j1, j2 int32
	var eH, eI, j3, j4, j5, cm, aU, eJ, eK, j6, cn, eL, eM, j7, eN, eO int32
	var j8, j9, ka, eP, kb, kc, eQ, kd, eR, ke, eS, ak, kf, eT, kg, kh int32
	var ki, eU, eV, eW, eX, co, kj, B, cp, kk, kl, km, kn, ko, bp, kp int32
	var kq, eY, kr, ks, eZ, kt, e0, ku, al, kv, e1, kw, kx, am, ky, kz int32
	var e2, e3, kA, an, R, ao, bq, aV, S, cq, i, ap, br, kB, e4, kC int32
	var e5, aW, aq, cr, bs, e6, cs, kD, kE, kF, e7, kG, kH, kI, T, U int32
	var kJ, kK, ar, kL, kM, as, w, ct, e8, aX, cu, kN, cv, e9, kO, kP int32
	var kQ, kR, kS, fa, kT, kU, kV, cw, kW, fb, t, cx, kX, at, K, cy int32
	var z, fc, bt, fd, kY, kZ, k0, fe, k1, k2, k3, ff, k4, fg, k5, C int32
	var D, aY, au, cz, bu, fh, cA, k6, k7, k8, fi, k9, la, lb, aZ, a0 int32
	var lc, ld, le, lf, lg, lh, a1, bv, a2, li, lj, cB, lk, ll, lm, ln int32
	var lo, lp, bw, fj, lq, lr, a3, fk, cC, cD, ls, lt, lu, fl, lv, lw int32
	var lx, fm, fn, ly, lz, lA, cE, av, fo, fp, lB, lC, fq, lD, fr, lE int32
	var cF, aw, lF, fs, lG, lH, a4, cG, lI, lJ, a5, cH, cI, lK, lL, lM int32
	var ft, lN, lO, lP, fu, fv, lQ, lR, lS, cJ, a6, lT, fw, lU, lV, fx int32
	var lW, fy, lX, ax, lY, fz, lZ, l1, cK, fA, l2, cL, fB, fC, l3, fD int32
	var l4, l5, l6, l7, l8, l9, ma, mb, fE, fF, mc, cM, fG, md, L, me int32
	var fH, mf, mg, fI, mh, fJ, mi, ay, mj, fK, mk, ml, cN, mm, a7, fL int32
	var mn, mo, fM, mp, fN, mq, cO, az, mr, fO, ms, mt, fP, mu, cP, fQ int32
	var bx, mv, fR, mw, mx, my, fS, fT, fU, mz, mA, mB, mC, mD, mE, aA int32
	var mF, cQ, cR, mG, mH, cS, mI, mJ, aB, mK, fV, mL, fW, mM, cT, fX int32
	var fY, mN, fZ, mO, mP, f0, f1, mQ, a8, f2, f3, mR, f4, aC, cU, mS int32
	var mT, f5, mU, f6, a9, mV, f7, f8, f9, ba, mW, by, mX, mY, V, mZ int32
	var m0, E, m1, m2, m3, m4, m5, m6, m7, ga, m8, cV, m9, na, nb, nc int32
	var nd, ne, nf, cW, ng, nh, gb, bb, ni, nj, nk, nl, N, cX, nm, gc int32
	var nn, no, gd, np, ge, nq, cY, aD, nr, gf, ns, nt, nu, nv, gg, nw int32
	var nx, gh, ny, gi, nz, cZ, aE, nA, gj, nB, nC, nD, nE, nF, gk, gl int32
	var nG, bz, nH, nI, nJ, nK, nL, f, gm, aF, nM, aG, aH, gn, c0, nN int32
	var aI, A, gp, c1, nO, W, nP, bA, nQ, bB, nR, c2, c3, gq, nS, gr int32
	var bc, c4, c5, c6, c7, gs, nT, gt, bd, nU, gu, nV, bC, nW, nX, nY int32
	var nZ, X, n0, n1, n2, n3, n4, gv, n5, bD, n6, gw, gx, c8, j, n7 int32
	var O, n8, bE, n9, Y, gy, c9, da, db, dc, gz, oa, gA, be, gB, gC int32
	var dd, de, df, gD, ob, gE, bf, oc, od, bg, dg, dh, oe, of, og, gF int32
	var oh, oi, oj, gG, gH, ok, ol, om, di, aJ, dj, bF, gI, dk, gJ, gK int32
	var on, dl, oo, op, gL, bG, gM, dm, gN, gO, gP, oq, or, gQ, bH, bI int32
	var k, gR, gS, gT, bJ, os, ot, ou, gU, dn, ov, gV, F, do, ow, gW int32
	var d, gX, ox, oy, gY, oz, oA, gZ, bK, g0, g1, g2, oB, g3, g4, bL int32
	var oC, g5, e, bM, g6, bh, oD, n, oE, g7, g8, oF, oG, oH, l, oI int32
	var g9, oJ, oK, ha, oL, oM, oN, o, oO, hb, hc, oP, oQ, oR, p, oS int32
	var hd, he, oT, oU, oV, q, oW, hf, hg, oX, oY, oZ, u, o0, s, dp int32
	var hh, o1, dq, o2, dr, ds, o3, hi, hj, dt, o4, o5, o6, o7, v, du int32
	var hk, o8, o9, pa, pb, pc, pd, hl, pe, bN, hm, pf, pg, ph, pi, pj int32
	var pk, pl, pm, pn, po, pp, hn, pq, pr, ps, pt, pu, ho, pv, hp, pw int32
	var px, hq, py, dv, dw, pz, pA, pB, pC, hr, pD, pE, pF, pG, pH, dx int32
	var pI, pJ, hs, ht, pK, dy, dz, hu, hv, pL, pM, hw, hx, pN, pO, pP int32
	var pQ, pR, pS, pT, hy, dA, hz, G, dB, pU, hA, hB, dC, pV, bO, dD int32
	var pW, dE, hC, hD, hE, hF, hG, pX, pY, pZ, p0, hH, hI, dF, p1, P int32
	var dG, hJ, p2, p3, p4, hK, bP, hL, hM, p5, p6, p7, p8, hN, p9, qa int32
	var qb, hO, qc, qd, hP, qe, hQ, qf, aK, qg, hR, qh, qi, qj, qk, hS int32
	var ql, qm, hT, qn, hU, qo, bQ, qp, hV, qq, qr, hW, qs, qt, hX, qu int32
	var hY, qv, aL, qw, hZ, qx, qy, qz, qA, qB, qC, h0, qD, qE, dH, dI int32
	var h1, h2, qF, qG, h3, qH, h4, qI, bi, qJ, h5, qK, qL, qM, qN, h6 int32
	var qO, qP, qQ, qR, bR, bS, bT, dJ, qS, h7, dK, h8, dL, h9, qT, dM int32
	var qU, qV, qW, dN, ia, qX, qY, qZ, H, bU, bj, q0, ib, ic, dO, id int32
	var q1, r, q2, ie, q3, q4, ig, q5, q6, q7, ih, q8, q9, ii, ra, ij int32
	var rb, rc, aM, rd, x, re, I, J int32
	var bk, bV, rf, rg, rh, ri, bW, rj, rk, rl, rm, bX, rn, ro, rp, rq int64
	var bY, rr, rs, rt, ru, bZ, rv, rw, rx, ry, b0, rz, rA, rB, rC, Z int64
	_, _, _ = jv, pf, pr
	b1 = 0
	h = m.G0
	c = h + -64
	m.G0 = c
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if dP == -1 {
		goto W
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ik < dP {
		goto W
	}
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8506988, 8540229)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	aM = c
o:
	I = -1
	J = aM
j:
	m.G0 = J - -64
	m.StepsLeft = b
	return I
d:
	re = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = re
	I = x
	J = c
	goto j
aQ:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8506988, 8700864)
	a = m.M
	b = m.StepsLeft
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	I = gl
	J = c
	goto j
W:
	im = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if im != 0 {
		goto aR
	}
aS:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if 0 < ew {
		goto aT
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cC = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(fk)+16))
	if a3 == 0 {
		goto aU
	}
	if cC == 0 {
		goto aV
	}
	ls = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	m.StepsLeft = b - 1
	lt = Fn5025(m, cD, ls)
	a = m.M
	b = m.StepsLeft
	if lt != 0 {
		goto aW
	}
aX:
	lv = *(*int32)(unsafe.Add(a, uint32(a3)+48))
	m.StepsLeft = b - 1
	lw = Fn5119(m, lv)
	a = m.M
	b = m.StepsLeft
	if lw < 2 {
		goto aY
	}
	lx = *(*int32)(unsafe.Add(a, uint32(a3)+48))
	if cD != 0 {
		goto aZ
	}
	fm = 8708092
a0:
	m.StepsLeft = b - 1
	fn = Fn5112(m, lx, fm)
	a = m.M
	b = m.StepsLeft
	if fn == 0 {
		cE = 0
		goto X
	}
	ly = *(*int32)(unsafe.Add(a, uint32(fn)+52))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+40))
	m.StepsLeft = b - 1
	lA = Fn5112(m, lz, cC)
	a = m.M
	b = m.StepsLeft
	cE = lA
X:
	av = cE
F:
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(fo)+44)) = av
	if av != 0 {
		a4 = av
		cG = fo
		goto Y
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fp
	m.StepsLeft = b - 1
	Fn5832(m, h+-48, l0, fp)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	lC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	fq = Fn5036(m, lC, 8410722)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fq
	m.StepsLeft = b - 1
	fr = Fn5036(m, fq, 8756649)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fr
	cF = 1845
	aw = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, cF, aw, aw, fr, aw, aw, aw, aw)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fs == 0 {
		x = cF
		goto d
	}
	lG = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[lG].(func(*base.Module, int32))(m, fs)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH == 0 {
		x = cF
		goto d
	}
a:
	m.StepsLeft = b
	return 0
aR:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if b2 <= 0 {
		goto Z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	b3 = dQ
	dR = b2
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b3)))
	in = *(*int32)(unsafe.Add(a, uint32(dS)+48))
	if in == 3 {
		aa = dS
		goto aa
	}
	dT = dR - 1
	if dT != 0 {
		b3 = b3 + 4
		dR = dT
		goto a1
	}
	dU = b2
	b4 = dQ
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b4)))
	io = *(*int32)(unsafe.Add(a, uint32(dV)+48))
	if io == 4 {
		aa = dV
		goto aa
	}
	dW = dU - 1
	if dW != 0 {
		dU = dW
		b4 = b4 + 4
		goto a2
	}
Z:
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+48))
	m.StepsLeft = b - 1
	Fn5115(m, jL, 2982, l0)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto aS
aa:
	ip = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	b5 = ip
	aN = b1
	dX = b1
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if iq != 3 {
		goto a4
	}
	ab = b5
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	dZ = dY - 9
	d0 = 0
	if base.B2i32(23 < uint32(dZ))|base.B2i32(int32(1)<<(uint(dZ)%32)&8388627 == d0) == d0 {
		goto a6
	}
	ac = 0
	d1 = dY
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch d1 & 255 {
	case 0, 9, 10, 13, 32:
		goto a8
	default:
	}
	d2 = 1
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(ac+ab+d2))))
	ac = ac + d2
	d1 = ir
	goto a7
a9:
	if ai == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	I = ai
	J = c
	goto j
p:
	goto a9
ab:
	ad = d3
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	d5 = d4 - 9
	if int32(1)<<(uint(d5)%32)&8388627 != 0 {
		goto bb
	}
	d6 = 0
bc:
	if d6 != 0 {
		goto bd
	}
	ae = 0
	d7 = d4
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch d7 & 255 {
	case 0, 9, 10, 13, 32:
		goto bf
	default:
	}
	d8 = 1
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(ad+ae+d8))))
	ae = ae + d8
	d7 = iw
	goto be
a4:
	d3 = b5
	b6 = dX
	goto ab
a6:
	ab = ab + 1
	goto a5
a8:
	if ac == 0 {
		ai = aN
		goto p
	}
	is = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	it = *(*int32)(unsafe.Add(a, uint32(is)+60))
	m.StepsLeft = b - 1
	iu = Fn5506(m, it, ab, ac)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	d3 = ac + ab
	b6 = iu
	goto ab
ac:
	ev = ad + ae
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if jJ != 0 {
		b5 = ev
		aN = ch
		dX = b6
		goto a3
	}
	ai = ch
	goto p
bg:
	ch = 0
	goto ac
bb:
	d6 = base.B2i32(uint32(d5) <= 23)
	goto bc
bd:
	ad = ad + 1
	goto ba
t:
	goto bg
bf:
	if ae == 0 {
		goto bh
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+60))
	m.StepsLeft = b - 1
	af = Fn5506(m, iG, ad, ae)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	if l0 == 0 {
		goto k
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ed == 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g == 0 {
		goto bi
	}
	iR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if iR == 0 {
		goto bj
	}
	Q = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if Q == 0 {
		goto bk
	}
	if af == 0 {
		goto bl
	}
	ej = *(*int32)(unsafe.Add(a, uint32(g)+80))
	i2 = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	m.StepsLeft = b - 1
	ca = Fn5457(m, i2, Q)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	if ca == 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	i8 = Fn5170(m, af, ca)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[ja].(func(*base.Module, int32))(m, ca)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	cb = ej
	aR = i8
ad:
	if aR == 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	jf = Fn5506(m, cb, aR, -1)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[jh].(func(*base.Module, int32))(m, aR)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	ag = jf
u:
	bm = 0
	m.StepsLeft = b - 1
	ek = Fn5835(m, g, 1, ag, bm, bm, bm, Q, bm, b6, h+-52)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	if ek == 0 {
		goto bo
	}
	cf = ek
bp:
	if cf == -1 {
		goto k
	}
	ch = cf
	goto ac
bh:
	ix = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if ix != 3 {
		ai = aN
		goto p
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	Fn5832(m, h+-48, l0, d9)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ea = Fn5036(m, iz, 8637350)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ea
	m.StepsLeft = b - 1
	eb = Fn5036(m, ea, 8756649)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eb
	aO = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 1, 1879, d9, aO, eb, aO, aO, aO, aO)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ec == 0 {
		ai = aN
		goto p
	}
	iD = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[iD].(func(*base.Module, int32))(m, ec)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	ai = aN
	goto p
k:
	m.StepsLeft = b - 1
	jA = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jC = Fn5036(m, jA, 8609067)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cg = Fn5036(m, jC, 8756649)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	et = -1
	jF = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch jF - 1 {
	case 0:
		goto bq
	case 1:
		eu = 1818
		goto ae
	default:
	}
br:
	if cg == 0 {
		I = et
		J = c
		goto j
	}
	jH = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[jH].(func(*base.Module, int32))(m, cg)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	I = et
	J = c
	goto j
bi:
	m.StepsLeft = b - 1
	iI = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iK = Fn5036(m, iI, 8557890)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b7 = Fn5036(m, iK, 8756649)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch iN - 1 {
	case 0:
		goto bs
	case 1:
		ee = 1818
		goto af
	default:
	}
bt:
	if b7 == 0 {
		goto k
	}
	iP = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[iP].(func(*base.Module, int32))(m, b7)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto k
af:
	aP = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, ee, aP, aP, b7, 8492178, aP, aP, aP)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto bt
bs:
	ee = 3069
	goto af
bj:
	m.StepsLeft = b - 1
	iS = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iU = Fn5036(m, iS, 8463056)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b8 = Fn5036(m, iU, 8756649)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(g)))
	switch iX - 1 {
	case 0:
		goto bu
	case 1:
		ef = 1818
		goto ag
	default:
	}
bv:
	if b8 == 0 {
		goto k
	}
	iZ = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[iZ].(func(*base.Module, int32))(m, b8)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto k
ag:
	aQ = 0
	m.StepsLeft = b - 1
	Fn5823(m, g, 2, ef, aQ, aQ, b8, 8492178, aQ, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	goto bv
bu:
	ef = 3069
	goto ag
bw:
	jc = *(*int32)(unsafe.Add(a, uint32(g)+80))
	m.StepsLeft = b - 1
	jd = Fn5170(m, af, bl)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	cb = jc
	aR = jd
	goto ad
bk:
	b9 = 0
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if eg == b9 {
		bl = b9
		goto ah
	}
	eh = 0
	ei = *(*int32)(unsafe.Add(a, uint32(eg)+36))
	if ei == eh {
		bl = eh
		goto ah
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	bl = i1
ah:
	if af == 0 {
		ag = b9
		goto u
	}
	if bl != 0 {
		goto bw
	}
	ag = af
	goto u
bl:
	ag = 0
	goto u
bm:
	i4 = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	m.StepsLeft = b - 1
	i6 = Fn5170(m, af, i5)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	cb = ej
	aR = i6
	goto ad
bn:
	ag = 0
	goto u
bx:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	goto k
bo:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah == 0 {
		goto by
	}
	eo = *(*int32)(unsafe.Add(a, uint32(g)+28))
	jr = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	if jr == 0 {
		goto bz
	}
bA:
	ep = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if ep == 0 {
		goto t
	}
	js = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	if js != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ep
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	m.StepsLeft = b - 1
	eq = Fn5836(m, g, ed, ah)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	switch eq + 1 {
	case 0:
		goto bx
	case 1:
		goto bB
	default:
	}
	es = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if es != 0 {
		cd = es
		ce = eq
		goto ai
	}
bC:
	m.StepsLeft = b - 1
	jv = Fn5837(m, g, ah)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cc == 0 {
		goto aj
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if jx != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cc
aj:
	jy = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cd = jy
	ce = cc
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = jz + cd
	cf = ce
	goto bp
by:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	Fn5832(m, h+-48, l0, Q)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	el = Fn5036(m, jl, 8589248)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = el
	m.StepsLeft = b - 1
	em = Fn5036(m, el, 8756649)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = em
	bn = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 1, 1879, Q, bn, em, ag, bn, bn, bn)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if en == 0 {
		goto t
	}
	jp = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[jp].(func(*base.Module, int32))(m, en)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto t
bz:
	*(*int32)(unsafe.Add(a, uint32(eo)+16)) = ah
	goto bA
bB:
	er = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if er == 0 {
		goto bC
	}
	ju = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cd = er
	ce = ju
	goto ai
ae:
	aS = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, eu, aS, aS, cg, 8637203, aS, aS, aS)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	goto br
bq:
	eu = 3069
	goto ae
v:
	cX = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if cX == 0 {
		goto bD
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+50)))
	if nu&16 != 0 {
		goto bE
	}
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if nD != 0 {
		goto bF
	}
	bz = cX
bG:
	nH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if nH != 5 {
		goto bH
	}
bI:
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if nJ != 0 {
		goto ak
	}
	nK = *(*int32)(unsafe.Add(a, uint32(bz)+116))
	if nK != 0 {
		goto ak
	}
	H = l0
	bU = 0
	bj = c
G:
	q0 = *(*int32)(unsafe.Add(a, uint32(H)+168))
	if q0 != 0 {
		goto bJ
	}
bK:
	if bU == 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	Fn5820(m, H, 8506988, 8491959)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	aM = bj
	goto o
Y:
	lI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if lI != 2 {
		L = a4
		goto al
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	if lJ != 1 {
		goto bM
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = l9
	I = 0
	J = c
	goto j
aT:
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	y = *(*int32)(unsafe.Add(a, uint32(jN+ew<<2-4)))
	ci = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if ci&32 != 0 {
		goto bN
	}
	cj = ci
bO:
	if cj&4 != 0 {
		goto bP
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)+28))
	jW = *(*int32)(unsafe.Add(a, uint32(bo)+88))
	if jW == 45 {
		goto bQ
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bo)+52))
	switch ka - 1 {
	case 0:
		goto bR
	case 1, 2:
		goto bS
	case 3, 5:
		goto bT
	default:
	}
q:
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if lo == lp {
		goto bU
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	fj = *(*int32)(unsafe.Add(a, uint32(bw)+44))
	if fj != 0 {
		a4 = fj
		cG = bw
		goto Y
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bw)+28))
	if lq != 0 {
		N = bw
		goto v
	}
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8506988, 8422817)
	a = m.M
	b = m.StepsLeft
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	aM = c
	goto o
bN:
	ex = ci & -33
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = ex
	cj = ex
	goto bO
am:
	m.StepsLeft = b - 1
	ll = Fn5983(m, 45)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(ln)+28)) = ll
	goto q
H:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8506988, 8697807)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	aM = c
	goto o
an:
	if 0 <= cB {
		x = cB
		goto d
	}
	goto H
w:
	li = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	*(*int32)(unsafe.Add(a, uint32(a1)+32)) = li | 512
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = bv
	lj = *(*int32)(unsafe.Add(a, uint32(y)+32))
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = lj | 256
	if a2 == 0 {
		goto q
	}
	cB = a2
	goto an
bP:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = y
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ey
	m.StepsLeft = b - 1
	Fn5832(m, h+-48, l0, ey)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	jP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ez = Fn5036(m, jP, 8706843)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ez
	m.StepsLeft = b - 1
	eA = Fn5036(m, ez, 8756649)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eA
	eB = 1848
	aj = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, eB, aj, aj, eA, aj, aj, aj, aj)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eC != 0 {
		goto bV
	}
bW:
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	eE = *(*int32)(unsafe.Add(a, uint32(jV+eD<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eE
	a1 = eE
	bv = eD
	a2 = eB
	goto w
bV:
	jT = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[jT].(func(*base.Module, int32))(m, eC)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	goto bW
bQ:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ck = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(eF)+16))
	if aT == 0 {
		goto bX
	}
	if ck == 0 {
		goto bY
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	jY = Fn5025(m, cl, jX)
	a = m.M
	b = m.StepsLeft
	if jY != 0 {
		goto bZ
	}
b0:
	j0 = *(*int32)(unsafe.Add(a, uint32(aT)+48))
	m.StepsLeft = b - 1
	j1 = Fn5119(m, j0)
	a = m.M
	b = m.StepsLeft
	if j1 < 2 {
		goto b1
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aT)+48))
	if cl != 0 {
		goto b2
	}
	eH = 8708092
b3:
	m.StepsLeft = b - 1
	eI = Fn5112(m, j2, eH)
	a = m.M
	b = m.StepsLeft
	if eI == 0 {
		cm = 0
		goto ao
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(eI)+52))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+40))
	m.StepsLeft = b - 1
	j5 = Fn5112(m, j4, ck)
	a = m.M
	b = m.StepsLeft
	cm = j5
ao:
	aU = cm
I:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(eJ)+44)) = aU
	if aU != 0 {
		goto q
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if eK <= 0 {
		goto am
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cn = j6
	eL = eK
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cn)))
	j7 = *(*int32)(unsafe.Add(a, uint32(eM)+48))
	if j7 != 1 {
		goto b5
	}
	m.StepsLeft = b - 1
	eO = Fn5967(m, l0, eM, eJ+28, 0)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	switch eO + 1 {
	case 0:
		goto b6
	case 1:
		goto q
	default:
		cB = eO
		goto an
	}
bX:
	aU = 0
	goto I
bY:
	aU = 0
	goto I
bZ:
	jZ = *(*int32)(unsafe.Add(a, uint32(aT)+40))
	m.StepsLeft = b - 1
	eG = Fn5112(m, jZ, ck)
	a = m.M
	b = m.StepsLeft
	if eG != 0 {
		cm = eG
		goto ao
	}
	goto b0
b1:
	aU = 0
	goto I
b2:
	eH = cl
	goto b3
b5:
	eN = eL - 1
	if eN != 0 {
		cn = cn + 4
		eL = eN
		goto b4
	}
	goto am
b6:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8507010, 8705368)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	goto H
b7:
	if 0 <= km {
		goto q
	}
	an = h + -48
	if B != 0 {
		goto b8
	}
b9:
	lc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ld = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5969(m, l0, 8581908, lc, ld, an)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	a1 = lg
	bv = lh
	a2 = lf
	goto w
bT:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = y
	kq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if kq == 5 {
		goto ca
	}
	am = 0
	m.StepsLeft = b - 1
	Fn5822(m, l0, 1828, am, am, 8554530, am, am, am, am)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
ap:
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	e3 = *(*int32)(unsafe.Add(a, uint32(kz+e2<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e3
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a1 = e3
	bv = e2
	a2 = kA
	goto w
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10
	eW = *(*int32)(unsafe.Add(a, uint32(bo)+108))
	if eW == 0 {
		bp = 8511663
		goto J
	}
	if cj&256 != 0 {
		bp = 8575617
		goto J
	}
	eX = *(*int32)(unsafe.Add(a, uint32(y)+60))
	if eX == 0 {
		goto cb
	}
	B = eX
cc:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	kk = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	m.StepsLeft = b - 1
	km = Fn5054(m, B, kk, kl, cp)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ko != 1818 {
		goto b7
	}
	bp = 8701777
J:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8507010, bp)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	goto H
bR:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = y
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eP
	m.StepsLeft = b - 1
	Fn5832(m, h+-48, l0, eP)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	kc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	eQ = Fn5036(m, kc, 8389856)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eQ
	m.StepsLeft = b - 1
	eR = Fn5036(m, eQ, 8756649)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eR
	eS = 1841
	ak = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, eS, ak, ak, eR, ak, ak, ak, ak)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eT != 0 {
		goto cd
	}
ce:
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	eV = *(*int32)(unsafe.Add(a, uint32(ki+eU<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eV
	a1 = eV
	bv = eU
	a2 = eS
	goto w
cd:
	kg = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[kg].(func(*base.Module, int32))(m, eT)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	goto ce
cb:
	m.StepsLeft = b - 1
	co = Fn5048(m, eW, 2983, l0)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if co == 0 {
		bp = 8402618
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = co
	B = co
	goto cc
ca:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eY
	m.StepsLeft = b - 1
	Fn5832(m, h+-48, l0, eY)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	eZ = Fn5036(m, ks, 8487470)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eZ
	m.StepsLeft = b - 1
	e0 = Fn5036(m, eZ, 8756649)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e0
	al = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, 1842, al, al, e0, al, al, al, al)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e1 == 0 {
		goto ap
	}
	kw = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[kw].(func(*base.Module, int32))(m, e1)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	goto ap
b8:
	R = h + -56
	ao = h + -60
	bq = h + -52
	aV = 0
	if base.B2i32(B == aV)|base.B2i32(R == aV)|(base.B2i32(ao == aV)|base.B2i32(an == aV)) != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S <= 0 {
		goto e
	}
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	*(*int32)(unsafe.Add(a, uint32(ao))) = cq
	i = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if i == cq {
		goto aq
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if ap == 0 {
		goto aq
	}
	br = *(*int32)(unsafe.Add(a, uint32(B)+72))
	if br != -1 {
		goto cf
	}
e:
	goto b9
ar:
	if base.B2i32(T <= 0)|base.B2i32(S <= U) != 0 {
		goto e
	}
	aY = T
	au = U
	cz = 1
	bu = 0
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = aY + 1
	cA = *(*int32)(unsafe.Add(a, uint32(ap+4+(bu+br<<2*fh))))
	if cA <= 0 {
		aZ = aY
		a0 = au
		goto K
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if k6 < cA {
		aZ = aY
		a0 = au
		goto K
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(ap+(cA-1)*fh<<2)))
	if k7 != 4 {
		aZ = aY
		a0 = au
		goto K
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	fi = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = k8 + fi
	k9 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	la = *(*int32)(unsafe.Add(a, uint32(k9+bu)))
	*(*int32)(unsafe.Add(a, uint32(an+au<<2))) = la
	lb = *(*int32)(unsafe.Add(a, uint32(i)+48))
	aZ = lb
	a0 = au + fi
K:
	if aZ <= cz {
		goto e
	}
	if a0 < S {
		aY = aZ
		au = a0
		cz = cz + 1
		bu = bu + 4
		goto cg
	}
	goto e
aq:
	if bq != 0 {
		goto ch
	}
ci:
	ar = *(*int32)(unsafe.Add(a, uint32(B)+76))
	if ar == 0 {
		goto e
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	if kL <= 0 {
		goto e
	}
	kM = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	as = kM
	w = 0
	ct = 1
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if e8 < 0 {
		t = w
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(as)))
	if aX == 0 {
		t = w
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if cu == 0 {
		t = w
		goto l
	}
	kN = *(*int32)(unsafe.Add(a, uint32(as+12)))
	if kN&-2 == 1193046 {
		t = w
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(as+8)))
	if 0 <= cv {
		goto ck
	}
	if i == 0 {
		t = w
		goto l
	}
	kS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(kS+e8<<2)))
	if fa == 0 {
		t = w
		goto l
	}
	kT = *(*int32)(unsafe.Add(a, uint32(fa)))
	if kT == 4 {
		t = w
		goto l
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	if kU == 0 {
		cw = cu
		goto as
	}
cl:
	kV = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	cw = kV
as:
	*(*int32)(unsafe.Add(a, uint32(an+w<<2))) = cw
	kW = *(*int32)(unsafe.Add(a, uint32(R)))
	fb = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = kW + fb
	t = w + fb
l:
	cx = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	if ct < cx {
		goto cm
	}
cn:
	if base.B2i32(cx <= 0)|base.B2i32(S <= t) != 0 {
		goto e
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	at = kX
	K = cx
	cy = 1
	z = t
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if fc < 0 {
		C = K
		D = z
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(at)))
	if bt == 0 {
		C = K
		D = z
		goto m
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	if fd == 0 {
		C = K
		D = z
		goto m
	}
	kY = *(*int32)(unsafe.Add(a, uint32(at+12)))
	if kY&-2 == 1193046 {
		C = K
		D = z
		goto m
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(at+8)))
	if 0 <= kZ {
		C = K
		D = z
		goto m
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(k0+fc<<2)))
	if fe == 0 {
		C = K
		D = z
		goto m
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if k1 != 4 {
		C = K
		D = z
		goto m
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	if k2 != 0 {
		goto cp
	}
	ff = fd
cq:
	k4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	fg = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = k4 + fg
	*(*int32)(unsafe.Add(a, uint32(an+z<<2))) = ff
	k5 = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	C = k5
	D = z + fg
m:
	if C <= cy {
		goto e
	}
	if D < S {
		at = at + 20
		K = C
		cy = cy + 1
		z = D
		goto co
	}
	goto e
cf:
	if bq != 0 {
		goto cr
	}
cs:
	e5 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if e5 <= 0 {
		goto e
	}
	aW = e5
	aq = 0
	cr = 1
	bs = aV
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = aW + 1
	cs = *(*int32)(unsafe.Add(a, uint32(ap+4+(bs+br<<2*e6))))
	if cs <= 0 {
		T = aW
		U = aq
		goto L
	}
	kD = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if kD < cs {
		T = aW
		U = aq
		goto L
	}
	kE = *(*int32)(unsafe.Add(a, uint32(ap+(cs-1)*e6<<2)))
	if kE == 4 {
		T = aW
		U = aq
		goto L
	}
	kF = *(*int32)(unsafe.Add(a, uint32(R)))
	e7 = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = kF + e7
	kG = *(*int32)(unsafe.Add(a, uint32(i)+52))
	kH = *(*int32)(unsafe.Add(a, uint32(kG+bs)))
	*(*int32)(unsafe.Add(a, uint32(an+aq<<2))) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(i)+48))
	T = kI
	U = aq + e7
L:
	if T <= cr {
		goto ar
	}
	if U < S {
		aW = T
		aq = U
		cr = cr + 1
		bs = bs + 4
		goto ct
	}
	goto ar
cr:
	kB = *(*int32)(unsafe.Add(a, uint32(i)+48))
	e4 = 2
	kC = *(*int32)(unsafe.Add(a, uint32(ap+(kB+1)*br<<(uint(e4)%32))))
	*(*int32)(unsafe.Add(a, uint32(bq))) = base.B2i32(kC == e4)
	goto cs
ch:
	kJ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = base.B2i32(kK == 2)
	goto ci
ck:
	if i == 0 {
		goto at
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if e9 == 0 {
		goto at
	}
	kO = *(*int32)(unsafe.Add(a, uint32(B+84)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO+cv<<2)))
	kQ = *(*int32)(unsafe.Add(a, uint32(e9+cv<<3)+4))
	if kQ <= kP {
		t = w
		goto l
	}
at:
	kR = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	if kR != 0 {
		goto cl
	}
	cw = cu
	goto as
cm:
	if t < S {
		as = as + 20
		w = t
		ct = ct + 1
		goto cj
	}
	goto cn
cp:
	k3 = *(*int32)(unsafe.Add(a, uint32(bt)+24))
	ff = k3
	goto cq
bU:
	I = 0
	J = c
	goto j
aU:
	av = 0
	goto F
aV:
	av = 0
	goto F
aW:
	lu = *(*int32)(unsafe.Add(a, uint32(a3)+40))
	m.StepsLeft = b - 1
	fl = Fn5112(m, lu, cC)
	a = m.M
	b = m.StepsLeft
	if fl != 0 {
		cE = fl
		goto X
	}
	goto aX
aY:
	av = 0
	goto F
aZ:
	fm = cD
	goto a0
al:
	me = int32(*(*uint8)(unsafe.Add(a, uint32(L)+48)))
	if me&16 != 0 {
		goto cu
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+28))
	if a7 == 0 {
		goto cv
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if fP <= 0 {
		a8 = a7
		goto x
	}
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cP = mu
	fQ = fP
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(cP)))
	mv = *(*int32)(unsafe.Add(a, uint32(bx)+48))
	if mv != 2 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bx
	m.StepsLeft = b - 1
	mw = Fn5983(m, 15)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	my = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	fS = bx + 24
	fT = 0
	m.StepsLeft = b - 1
	fU = Fn5821(m, l0, 0, mw, my, fS, 1, fT, fT)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	mC = *(*int32)(unsafe.Add(a, uint32(mA+mB<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = mC
	if fU < 0 {
		goto cy
	}
	if fU != 0 {
		goto r
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+48)))
	if mE&1 == 0 {
		goto cz
	}
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, uint32(fS)))
	if cR == cQ {
		cS = cQ
		goto au
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cR)))
	if mG != 15 {
		cS = cQ
		goto au
	}
	mH = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	cS = mH
au:
	if cS == 0 {
		goto r
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(L)+48)))
	if mI&8 == 0 {
		goto av
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(L)+76))
	if mJ == 0 {
		goto av
	}
	aB = 0
	m.StepsLeft = b - 1
	Fn5822(m, l0, 1849, aB, aB, 8420925, aB, aB, aB, aB)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
r:
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if fW <= 0 {
		a8 = a7
		goto x
	}
	mM = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cT = mM
	fX = fW
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cT)))
	mN = *(*int32)(unsafe.Add(a, uint32(fY)+48))
	if mN != 1 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	mO = Fn5967(m, l0, fY, h+-48, L)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	if mO == -1 {
		goto cC
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f0 == 0 {
		a8 = a7
		goto x
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	mQ = *(*int32)(unsafe.Add(a, uint32(f1)+32))
	*(*int32)(unsafe.Add(a, uint32(f1)+32)) = mQ | 8
	a8 = f0
x:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f3 = *(*int32)(unsafe.Add(a, uint32(L)+100))
	if f3 != 0 {
		goto cD
	}
	cV = f2
cE:
	*(*int32)(unsafe.Add(a, uint32(cV)+28)) = a8
	N = cV
	goto v
M:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	fG = *(*int32)(unsafe.Add(a, uint32(cM)+44))
	md = *(*int32)(unsafe.Add(a, uint32(fG)))
	if md == 14 {
		L = fG
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(cM)+44)) = 0
	N = cM
	goto v
aw:
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(mc+fF))) = fE
	goto M
ax:
	m.StepsLeft = b - 1
	ma = Fn5983(m, 45)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	fE = ma
	fF = 28
	goto aw
bM:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(cG)+16))
	if a5 == 0 {
		goto cF
	}
	if cH == 0 {
		goto cG
	}
	lK = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	m.StepsLeft = b - 1
	lL = Fn5025(m, cI, lK)
	a = m.M
	b = m.StepsLeft
	if lL != 0 {
		goto cH
	}
cI:
	lN = *(*int32)(unsafe.Add(a, uint32(a5)+48))
	m.StepsLeft = b - 1
	lO = Fn5119(m, lN)
	a = m.M
	b = m.StepsLeft
	if lO < 2 {
		goto cJ
	}
	lP = *(*int32)(unsafe.Add(a, uint32(a5)+48))
	if cI != 0 {
		goto cK
	}
	fu = 8708092
cL:
	m.StepsLeft = b - 1
	fv = Fn5112(m, lP, fu)
	a = m.M
	b = m.StepsLeft
	if fv == 0 {
		cJ = 0
		goto ay
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(fv)+52))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+40))
	m.StepsLeft = b - 1
	lS = Fn5112(m, lR, cH)
	a = m.M
	b = m.StepsLeft
	cJ = lS
ay:
	a6 = cJ
N:
	if a6 != 0 {
		fE = a6
		fF = 44
		goto aw
	}
	lT = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	if lT == 3 {
		goto cM
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if fA <= 0 {
		goto ax
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cL = l2
	fB = fA
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cL)))
	l3 = *(*int32)(unsafe.Add(a, uint32(fC)+48))
	if l3 != 1 {
		goto cO
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = b - 1
	l5 = Fn5967(m, l0, fC, l4+28, 0)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	if l5 != -1 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8571153, 8705368)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
cP:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8506988, 8700999)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	aM = c
	goto o
cF:
	a6 = 0
	goto N
cG:
	a6 = 0
	goto N
cH:
	lM = *(*int32)(unsafe.Add(a, uint32(a5)+40))
	m.StepsLeft = b - 1
	ft = Fn5112(m, lM, cH)
	a = m.M
	b = m.StepsLeft
	if ft != 0 {
		cJ = ft
		goto ay
	}
	goto cI
cJ:
	a6 = 0
	goto N
cK:
	fu = cI
	goto cL
cM:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fw
	m.StepsLeft = b - 1
	Fn5832(m, h+-48, l0, fw)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	lV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	fx = Fn5036(m, lV, 8570979)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fx
	m.StepsLeft = b - 1
	fy = Fn5036(m, fx, 8756649)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fy
	ax = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, 1845, ax, ax, fy, ax, ax, ax, ax)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fz != 0 {
		goto cQ
	}
cR:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cK == 0 {
		goto M
	}
	if cK < 0 {
		goto cP
	}
	x = cK
	goto d
cQ:
	lZ = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[lZ].(func(*base.Module, int32))(m, fz)
	a = m.M
	b = m.StepsLeft
	l1 = m.ExcPending
	if l1 != 0 {
		goto a
	}
	goto cR
cO:
	fD = fB - 1
	if fD != 0 {
		cL = cL + 4
		fB = fD
		goto cN
	}
	goto ax
h:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8506988, 8700315)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	aM = c
	goto o
cS:
	m.StepsLeft = b - 1
	nc = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ne = Fn5036(m, nc, 8390312)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cW = Fn5036(m, ne, 8756649)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	nh = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch nh - 1 {
	case 0:
		goto cT
	case 1:
		gb = 1818
		goto az
	default:
	}
cU:
	if cW == 0 {
		goto h
	}
	nj = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[nj].(func(*base.Module, int32))(m, cW)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	goto h
cV:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8439890, 8488255)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	goto h
cW:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8439890, 8488255)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	goto h
cC:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8511968, 8706437)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto h
cX:
	if 0 <= cN {
		x = cN
		goto d
	}
	goto h
cu:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fH
	m.StepsLeft = b - 1
	Fn5832(m, h+-48, l0, fH)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	fI = Fn5036(m, mg, 8426685)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fI
	m.StepsLeft = b - 1
	fJ = Fn5036(m, fI, 8756649)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fJ
	ay = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, 1846, ay, ay, fJ, ay, ay, ay, ay)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fK != 0 {
		goto cY
	}
cZ:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cN != 0 {
		goto cX
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	N = mm
	goto v
cY:
	mk = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[mk].(func(*base.Module, int32))(m, fK)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	goto cZ
cv:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fL
	m.StepsLeft = b - 1
	Fn5832(m, h+-48, l0, fL)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	fM = Fn5036(m, mo, 8413420)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fM
	m.StepsLeft = b - 1
	fN = Fn5036(m, fM, 8756649)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fN
	cO = 1875
	az = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, cO, az, az, fN, az, az, az, az)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fO == 0 {
		x = cO
		goto d
	}
	ms = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[ms].(func(*base.Module, int32))(m, fO)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	x = cO
	goto d
cx:
	fR = fQ - 1
	if fR != 0 {
		cP = cP + 4
		fQ = fR
		goto cw
	}
	goto r
cy:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8511968, 8705437)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	goto h
cz:
	aA = 0
	m.StepsLeft = b - 1
	Fn5822(m, l0, 1847, aA, aA, 8706640, aA, aA, aA, aA)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	goto r
av:
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	mL = *(*int32)(unsafe.Add(a, uint32(fV)+32))
	*(*int32)(unsafe.Add(a, uint32(fV)+32)) = mL | 4
	goto r
cB:
	fZ = fX - 1
	if fZ != 0 {
		cT = cT + 4
		fX = fZ
		goto cA
	}
	a8 = a7
	goto x
cD:
	mR = *(*int32)(unsafe.Add(a, uint32(f2)+56))
	if mR != 0 {
		goto cS
	}
	f4 = l0 + 112
	aC = f3
	cU = 0
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if mS != 24 {
		goto O
	}
	mT = *(*int32)(unsafe.Add(a, uint32(aC)+36))
	f5 = *(*int32)(unsafe.Add(a, uint32(mT)+4))
	if f5 == 0 {
		goto O
	}
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(mU)+76)) = 1
	f6 = f4
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if a9 == 0 {
		goto cW
	}
	mV = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if mV != f5 {
		f6 = a9
		goto c1
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if base.B2i32(f7 != -1)&base.B2i32(f7 <= f8) != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = f8
O:
	f9 = f4
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f9)))
	if ba == 0 {
		goto cV
	}
	mW = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if mW != aC {
		f9 = ba
		goto c2
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if by != 0 {
		goto c3
	}
	mY = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	V = m.T0[mY].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if V == 0 {
		goto c4
	}
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = bk
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = bk
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(V))) = bk
	E = V
c5:
	if cU == 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = E
c7:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ba
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	m.StepsLeft = b - 1
	m6 = Fn5970(m, l0, E, m5, 1)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	if m6 == -1 {
		goto h
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if ga != 0 {
		aC = ga
		cU = E
		goto c0
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cV = m8
	goto cE
c3:
	mX = *(*int32)(unsafe.Add(a, uint32(by)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = mX
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = 0
	E = by
	goto c5
c4:
	m.StepsLeft = b - 1
	Fn5882(m, l0)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	goto h
c6:
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(m1)+56)) = E
	goto c7
az:
	bb = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, gb, bb, bb, cW, 8439890, bb, bb, bb)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	goto cU
cT:
	gb = 3069
	goto az
bD:
	nm = *(*int32)(unsafe.Add(a, uint32(N)+32))
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = nm | 1024
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gc
	m.StepsLeft = b - 1
	Fn5832(m, h+-48, l0, gc)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	no = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	gd = Fn5036(m, no, 8413420)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gd
	m.StepsLeft = b - 1
	ge = Fn5036(m, gd, 8756649)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ge
	cY = 1875
	aD = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, cY, aD, aD, ge, aD, aD, aD, aD)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gf == 0 {
		x = cY
		goto d
	}
	ns = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[ns].(func(*base.Module, int32))(m, gf)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	x = cY
	goto d
bE:
	nv = *(*int32)(unsafe.Add(a, uint32(N)+32))
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = nv | 1024
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gg
	m.StepsLeft = b - 1
	Fn5832(m, h+-48, l0, gg)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	nx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	gh = Fn5036(m, nx, 8426653)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gh
	m.StepsLeft = b - 1
	gi = Fn5036(m, gh, 8756649)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gi
	cZ = 1876
	aE = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, cZ, aE, aE, gi, aE, aE, aE, aE)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gj == 0 {
		x = cZ
		goto d
	}
	nB = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[nB].(func(*base.Module, int32))(m, gj)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	x = cZ
	goto d
bF:
	m.StepsLeft = b - 1
	nE = Fn5971(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(gk)+80)) = 1
	gl = -1
	if nE == gl {
		goto aQ
	}
	nG = *(*int32)(unsafe.Add(a, uint32(gk)+28))
	bz = nG
	goto bG
c8:
	dJ = 0
	qS = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if qS == dJ {
		H = l0
		bU = dJ
		bj = c
		goto G
	}
	h7 = 0
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if dK != 0 {
		goto c9
	}
da:
	H = l0
	bU = dJ
	bj = c
	goto G
bH:
	nI = *(*int32)(unsafe.Add(a, uint32(bz)+88))
	if nI != 45 {
		goto c8
	}
	goto bI
ak:
	nL = m.G0
	f = nL - 32
	m.G0 = f
	gm = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aG = *(*int32)(unsafe.Add(a, uint32(nM)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+116))
	if aH == gm {
		bD = aF
		goto aA
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if gn <= 0 {
		bD = aF
		goto aA
	}
	c0 = b1
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nN = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(nN+c0<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if base.B2i32(aF <= 0) == 0 {
		goto dc
	}
dd:
	nV = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	switch nV - 1 {
	case 0:
		goto de
	case 1:
		goto df
	default:
	}
y:
	gv = c0 + 1
	if gv != gn {
		c0 = gv
		goto db
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bD = n5
aA:
	if bD == 0 {
		bR = l0
		bS = c
		bT = gm
		goto P
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	gw = 0
	if base.B2i32(n6 == gw)|base.B2i32(aF <= gw) != 0 {
		gT = bD
		goto aB
	}
	gx = 0
	c8 = gx
	j = gx
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	O = *(*int32)(unsafe.Add(a, uint32(n7+c8<<2)))
	n8 = *(*int32)(unsafe.Add(a, uint32(O)+44))
	if n8 != 1 {
		k = j
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if bE == 0 {
		k = j
		goto b
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bE)+28))
	if n9 != 0 {
		goto aC
	}
	Y = *(*int32)(unsafe.Add(a, uint32(O)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(bE)+32))
	if gy != 0 {
		goto dh
	}
	if Y == 0 {
		k = j
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bE)+36))
	if gC == 0 {
		k = j
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	if dd == Y {
		goto di
	}
	if dd == 0 {
		goto dj
	}
	if Y == 0 {
		goto dk
	}
	de = dd
	df = Y
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if gD != ob {
		goto dm
	}
	gE = 1
	if gD != 0 {
		de = de + gE
		df = df + gE
		goto dl
	}
	bf = 1
z:
	if bf != 0 {
		k = j
		goto b
	}
aC:
	oc = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+24))
	if od == 1 {
		bH = j
		bI = 13
		goto Q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if bg == 0 {
		goto dn
	}
	if dg == 0 {
		goto do
	}
	oe = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	m.StepsLeft = b - 1
	of = Fn5025(m, dh, oe)
	a = m.M
	b = m.StepsLeft
	if of != 0 {
		goto dp
	}
dq:
	oh = *(*int32)(unsafe.Add(a, uint32(bg)+48))
	m.StepsLeft = b - 1
	oi = Fn5119(m, oh)
	a = m.M
	b = m.StepsLeft
	if oi < 2 {
		goto dr
	}
	oj = *(*int32)(unsafe.Add(a, uint32(bg)+48))
	if dh != 0 {
		goto ds
	}
	gG = 8708092
dt:
	m.StepsLeft = b - 1
	gH = Fn5112(m, oj, gG)
	a = m.M
	b = m.StepsLeft
	if gH == 0 {
		di = 0
		goto aD
	}
	ok = *(*int32)(unsafe.Add(a, uint32(gH)+52))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+32))
	m.StepsLeft = b - 1
	om = Fn5112(m, ol, dg)
	a = m.M
	b = m.StepsLeft
	di = om
aD:
	aJ = di
R:
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = aJ
	if aJ != 0 {
		goto du
	}
	oq = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	or = *(*int32)(unsafe.Add(a, uint32(oq)+24))
	if or == 2 {
		goto dv
	}
	gQ = 10
dw:
	bH = j
	bI = gQ
Q:
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = bI
	k = bH
b:
	gR = c8 + 1
	if gR != aF {
		c8 = gR
		j = k
		goto dg
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if gS != 0 {
		gT = gS
		goto aB
	}
	bR = l0
	bS = c
	bT = 0
P:
	m.G0 = f + 32
	H = bR
	bU = base.B2i32(bT == -1)
	bj = bS
	goto G
S:
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	qR = *(*int32)(unsafe.Add(a, uint32(qP+qQ<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = qR
	bR = l0
	bS = c
	bT = 0
	goto P
dx:
	if hG <= 0 {
		goto S
	}
	hH = 0
	hI = hH
	dF = hH
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	P = *(*int32)(unsafe.Add(a, uint32(p1+dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(P)+44))
	if int32(1)<<(uint(dG)%32)&155652 != 0 {
		goto dz
	}
	hJ = 0
dA:
	if hJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = P
	switch dG - 1 {
	case 0:
		goto dB
	default:
	case 3:
		goto dC
	case 5:
		goto dD
	case 6:
		goto dE
	case 9:
		goto dF
	}
c:
	h6 = hI + 1
	qO = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if h6 < qO {
		hI = h6
		dF = dF + 4
		goto dy
	}
	goto S
T:
	bR = l0
	bS = c
	bT = -1
	goto P
dc:
	gp = aF
	c1 = 0
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	W = *(*int32)(unsafe.Add(a, uint32(nO+c1)))
	nP = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if nP != 0 {
		goto U
	}
	bA = *(*int32)(unsafe.Add(a, uint32(W)+12))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if nQ != nR {
		goto U
	}
	if bA == bB {
		goto dH
	}
	if bA == 0 {
		goto dI
	}
	if bB == 0 {
		goto dJ
	}
	c2 = bA
	c3 = bB
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if gq != nS {
		goto dL
	}
	gr = 1
	if gq != 0 {
		c2 = c2 + gr
		c3 = c3 + gr
		goto dK
	}
	bc = 1
A:
	if bc == 0 {
		goto U
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(A)+56))
	if c4 == c5 {
		goto dM
	}
	if c4 == 0 {
		goto dN
	}
	if c5 == 0 {
		goto dO
	}
	c6 = c4
	c7 = c5
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if gs != nT {
		goto dQ
	}
	gt = 1
	if gs != 0 {
		c6 = c6 + gt
		c7 = c7 + gt
		goto dP
	}
	bd = 1
B:
	if bd != 0 {
		*(*int32)(unsafe.Add(a, uint32(W)+40)) = aI
		*(*int32)(unsafe.Add(a, uint32(W)+44)) = 2
		*(*int32)(unsafe.Add(a, uint32(W)+36)) = A
		nU = *(*int32)(unsafe.Add(a, uint32(A)+48))
		*(*int32)(unsafe.Add(a, uint32(W)+28)) = nU
		goto y
	}
U:
	gu = gp - 1
	if gu != 0 {
		gp = gu
		c1 = c1 + 4
		goto dG
	}
	goto dd
dH:
	bc = 1
	goto A
dI:
	bc = 0
	goto A
dJ:
	bc = 0
	goto A
dL:
	bc = 0
	goto A
dM:
	bd = 1
	goto B
dN:
	bd = 0
	goto B
dO:
	bd = 0
	goto B
dQ:
	bd = 0
	goto B
df:
	nY = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	if nY == 0 {
		goto dR
	}
dS:
	m.StepsLeft = b - 1
	X = Fn5966(m, l0)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	if X == 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = aI
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = 8
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = A
	n2 = *(*int32)(unsafe.Add(a, uint32(A)+48))
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(A)+56))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = n4
	goto y
de:
	m.StepsLeft = b - 1
	bC = Fn5966(m, l0)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	if bC != 0 {
		*(*int32)(unsafe.Add(a, uint32(bC)+40)) = aI
		*(*int32)(unsafe.Add(a, uint32(bC)+44)) = 4
		*(*int32)(unsafe.Add(a, uint32(bC)+36)) = A
		goto y
	}
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8399062, 8700008)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	goto T
dR:
	nZ = *(*int32)(unsafe.Add(a, uint32(A)+44))
	if nZ == 0 {
		goto y
	}
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8399062, 8700008)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	goto T
aB:
	bJ = 0
	os = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if os&1 == bJ {
		F = bJ
		goto V
	}
	ot = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	gU = *(*int32)(unsafe.Add(a, uint32(ot+ou<<2)))
	if gU == 0 {
		F = bJ
		goto V
	}
	dn = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	if dn == 0 {
		F = bJ
		goto V
	}
	ov = *(*int32)(unsafe.Add(a, uint32(dn)+32))
	if ov != 0 {
		goto dU
	}
	gV = 0
dV:
	F = gV
V:
	if gT <= 0 {
		goto S
	}
	do = 0
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ow = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	gW = 2
	d = *(*int32)(unsafe.Add(a, uint32(ow+do<<(uint(gW)%32))))
	gX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	switch gX - gW {
	case 0, 6:
		goto dX
	default:
	}
s:
	hF = do + 1
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if hF < hG {
		do = hF
		goto dW
	}
	goto dx
dh:
	c9 = gy
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if da == Y {
		goto dZ
	}
	if da == 0 {
		goto d0
	}
	if Y == 0 {
		goto d1
	}
	db = da
	dc = Y
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if gz != oa {
		goto d3
	}
	gA = 1
	if gz != 0 {
		db = db + gA
		dc = dc + gA
		goto d2
	}
	be = 1
C:
	if be != 0 {
		goto aC
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c9)))
	if gB != 0 {
		c9 = gB
		goto dY
	}
	k = j
	goto b
dZ:
	be = 1
	goto C
d0:
	be = 0
	goto C
d1:
	be = 0
	goto C
d3:
	be = 0
	goto C
di:
	bf = 1
	goto z
dj:
	bf = 0
	goto z
dk:
	bf = 0
	goto z
dm:
	bf = 0
	goto z
dn:
	aJ = 0
	goto R
do:
	aJ = 0
	goto R
dp:
	og = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	m.StepsLeft = b - 1
	gF = Fn5112(m, og, dg)
	a = m.M
	b = m.StepsLeft
	if gF != 0 {
		di = gF
		goto aD
	}
	goto dq
dr:
	aJ = 0
	goto R
ds:
	gG = dh
	goto dt
d4:
	bH = 1
	bI = 16
	goto Q
du:
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = 2
	dj = *(*int32)(unsafe.Add(a, uint32(aJ)+48))
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = dj
	if dj == 0 {
		k = j
		goto b
	}
	bF = dj
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gI == 5 {
		k = j
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bF)+88))
	if dk == 45 {
		k = j
		goto b
	}
	if gI == 1 {
		goto d6
	}
d7:
	gJ = *(*int32)(unsafe.Add(a, uint32(bF)+28))
	if gJ != 0 {
		bF = gJ
		goto d5
	}
	k = j
	goto b
d8:
	if j != 0 {
		goto d9
	}
	if aH == 0 {
		goto ea
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if gK <= 0 {
		k = 1
		goto b
	}
	on = *(*int32)(unsafe.Add(a, uint32(aH)))
	dl = 0
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oo = *(*int32)(unsafe.Add(a, uint32(on+dl<<2)))
	op = *(*int32)(unsafe.Add(a, uint32(oo)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(op)+48))
	if gL == 0 {
		goto D
	}
	bG = gL
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if gM == 5 {
		goto D
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bG)+88))
	if dm == 45 {
		goto D
	}
	if gM == 1 {
		goto ed
	}
ee:
	gN = *(*int32)(unsafe.Add(a, uint32(bG)+28))
	if gN != 0 {
		bG = gN
		goto ec
	}
D:
	gO = 1
	gP = dl + gO
	if gP != gK {
		dl = gP
		goto eb
	}
	k = gO
	goto b
d6:
	if dk == 23 {
		goto d8
	}
	if dk == 46 {
		k = j
		goto b
	}
	goto d7
d9:
	bH = 1
	bI = 15
	goto Q
ea:
	k = 1
	goto b
ed:
	if dm == 23 {
		goto d4
	}
	if dm == 46 {
		goto D
	}
	goto ee
dv:
	gQ = 14
	goto dw
dU:
	gV = dn
	goto dV
i:
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	pZ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	p0 = *(*int32)(unsafe.Add(a, uint32(pY+pZ<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = p0
	goto T
ef:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8399062, 8700864)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	goto i
dX:
	ox = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ox == 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d
	oy = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if oy == 0 {
		goto eh
	}
	m.StepsLeft = b - 1
	gY = Fn5971(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	if gY == -1 {
		goto ef
	}
	oA = *(*int32)(unsafe.Add(a, uint32(d)+44))
	gZ = oA
	bK = gY
ei:
	if gZ == 8 {
		goto ej
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ho != 0 {
		goto ek
	}
el:
	hp = 1
	pw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	px = int32(*(*uint8)(unsafe.Add(a, uint32(pw)+61)))
	if px&2 != 0 {
		dw = hp
		goto aE
	}
	hq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if hq != 0 {
		goto em
	}
en:
	dv = 0
	if bK == dv {
		goto eo
	}
	dw = dv
aE:
	pz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = pz | 16
	pA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	pC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hr = 1
	m.StepsLeft = b - 1
	pD = Fn5821(m, l0, pA, pB, pC, d+24, hr, hr, 0)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	hs = dw
	ht = pD
ep:
	switch ht + 1 {
	case 0:
		goto eq
	case 1:
		goto er
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 5
f:
	if bK == 0 {
		goto aF
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	pR = Fn5973(m, l0, pQ+1)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	if pR != -1 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8399062, 8700864)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	goto i
eg:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 6
	goto s
eh:
	gZ = gX
	bK = 0
	goto ei
aF:
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if hy == 0 {
		goto s
	}
	dA = hy
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(dA)+32))
	if hz == 0 {
		goto et
	}
	G = hz
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(G)+16))
	pU = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if dB == pU {
		goto ev
	}
ew:
	if dB == 0 {
		goto ex
	}
	hA = dB - 1
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = hA
	hB = hA
ey:
	dC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if dC <= 0 {
		goto aG
	}
	pV = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bO = dC - 1
	dD = pV + dC<<3 - 4
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pW = *(*int32)(unsafe.Add(a, uint32(dD)))
	if pW <= hB {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bO
	dE = 1
	if uint32(dE) < uint32(bO+dE) {
		bO = bO - dE
		dD = dD - 8
		goto ez
	}
aG:
	hC = *(*int32)(unsafe.Add(a, uint32(G)))
	if hC != 0 {
		G = hC
		goto eu
	}
	hD = 0
eA:
	if hD == -1 {
		goto s
	}
	hE = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if hE != 0 {
		dA = hE
		goto es
	}
	goto s
ej:
	if bK|F == 0 {
		goto aF
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+28))
	if g1 != 0 {
		goto eB
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	oB = *(*int32)(unsafe.Add(a, uint32(g2)+44))
	g3 = oB
	g4 = g2 + 68
eC:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g3
	bL = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bL
	if bL == 0 {
		goto eD
	}
	g5 = 0
	if bL != 0 {
		goto eE
	}
eF:
	dq = 0
eG:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dq
	if dq == 0 {
		goto eH
	}
	if F == 0 {
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+28))
	o3 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if o3 == 1 {
		goto eI
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+48))
	if dt&64 != 0 {
		goto aH
	}
	if dt&16777600 != 256 {
		v = 0
		goto E
	}
	if dt&33554432 != 0 {
		goto aI
	}
aH:
	m.StepsLeft = b - 1
	o4 = Fn5990(m, dr)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	v = o4
E:
	if v != 0 {
		goto eJ
	}
	du = dr
eK:
	hk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if hk == 0 {
		goto eL
	}
	m.StepsLeft = b - 1
	hl = Fn5466(m, F, hk)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	if hl != 0 {
		goto eM
	}
	bN = 0
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	hm = f + 16
	m.StepsLeft = b - 1
	pf = Fn10564(m, hm, 13, 8602928, f)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ph = Fn5465(m, F, hm)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	if bN == 1000 {
		goto eO
	}
	if ph != 0 {
		bN = bN + 1
		goto eN
	}
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	pn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	po = Fn5389(m, pm, pn, f+16)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	hn = po
eP:
	pq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	pr = Fn5410(m, F, hn, pq, du)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
eQ:
	if v == 0 {
		goto f
	}
	pt = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[pt].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	goto f
eB:
	g3 = g1
	g4 = g0 + 32
	goto eC
eD:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8399062, 8578837)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	goto i
eE:
	e = bL
	bM = g5
	g6 = g5
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	switch bh - 1 {
	case 0, 1, 15, 16, 17, 19, 21, 22, 23, 25, 28, 45:
		goto eS
	case 2, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41:
		goto eT
	default:
	case 18, 24, 26, 44:
		goto n
	case 20, 27:
		goto eU
	case 42:
		goto eV
	case 43:
		goto eW
	}
	oZ = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	u = m.T0[oZ].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	if u == 0 {
		goto n
	}
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = b0
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = b0
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = b0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	rz = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(u))) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = rC
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	s = u
g:
	if bM != 0 {
		goto eX
	}
	dp = s
eY:
	hh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hh != 0 {
		e = hh
		bM = dp
		g6 = s
		goto eR
	}
	dq = dp
	goto eG
eZ:
	m.StepsLeft = b - 1
	Fn5987(m, bM)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	goto eF
n:
	goto eZ
eT:
	oV = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	q = m.T0[oV].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	if q == 0 {
		goto n
	}
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = bZ
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bZ
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bZ
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	rv = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(q))) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ry
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hg == hf {
		s = q
		goto g
	}
	m.StepsLeft = b - 1
	oX = Fn5022(m, hg)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = oX
	s = q
	goto g
eW:
	oR = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	p = m.T0[oR].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	if p == 0 {
		goto n
	}
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = bY
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bY
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bY
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(p))) = 44
	rr = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(p))) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ru
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if he == hd {
		s = p
		goto g
	}
	m.StepsLeft = b - 1
	oT = Fn5022(m, he)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = oT
	s = p
	goto g
eV:
	oN = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	o = m.T0[oN].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	if o == 0 {
		goto n
	}
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = bX
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bX
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bX
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(o))) = 43
	rn = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(o))) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = rq
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hc == hb {
		s = o
		goto g
	}
	m.StepsLeft = b - 1
	oP = Fn5022(m, hc)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = oP
	s = o
	goto g
eU:
	oH = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	l = m.T0[oH].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	if l == 0 {
		goto n
	}
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = bW
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bW
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bW
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	rj = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l))) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = rm
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g9 != 0 {
		goto e0
	}
e1:
	ha = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ha == 0 {
		s = l
		goto g
	}
	m.StepsLeft = b - 1
	oL = Fn5022(m, ha)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = oL
	s = l
	goto g
eS:
	oD = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	n = m.T0[oD].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	if n == 0 {
		goto n
	}
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = bV
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bV
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bV
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	rf = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(n))) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ri
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g8 == g7 {
		s = n
		goto g
	}
	m.StepsLeft = b - 1
	oF = Fn5022(m, g8)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = oF
	s = n
	goto g
e0:
	m.StepsLeft = b - 1
	oJ = Fn5022(m, g9)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = oJ
	goto e1
eX:
	*(*int32)(unsafe.Add(a, uint32(g6)+4)) = s
	dp = bM
	goto eY
eH:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8399062, 8700744)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	goto i
aI:
	m.StepsLeft = b - 1
	o6 = Fn5989(m, dr)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	v = o6
	goto E
eI:
	hi = 0
	hj = *(*int32)(unsafe.Add(a, uint32(ds)+88))
	switch hj - 1 {
	case 0:
		v = hi
		goto E
	case 1:
		goto aI
	default:
	}
	if hj != 46 {
		goto aH
	}
	v = hi
	goto E
eJ:
	du = v
	goto eK
eL:
	o8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	o9 = Fn5408(m, F, o8, du)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	if o9 != 0 {
		goto eQ
	}
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8399062, 8699954)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	if v == 0 {
		goto i
	}
	pc = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[pc].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	goto i
eM:
	hn = hl
	goto eP
eO:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8399062, 8538645)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	if v == 0 {
		goto i
	}
	pk = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[pk].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	goto i
ek:
	m.StepsLeft = b - 1
	Fn5987(m, ho)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto el
er:
	if hs == 0 {
		goto f
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dy == 0 {
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if dz == 0 {
		goto aJ
	}
	hu = *(*int32)(unsafe.Add(a, uint32(dz)+28))
	if hu == 0 {
		goto aJ
	}
	hv = *(*int32)(unsafe.Add(a, uint32(dz)+32))
	if hv == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hu
	m.StepsLeft = b - 1
	pL = Fn5952(m, dy, hv)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	if pL == 0 {
		goto aK
	}
	goto f
eq:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8399062, 8700773)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	goto i
eo:
	pF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	pH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dx = 0
	m.StepsLeft = b - 1
	pI = Fn5821(m, l0, pF, pG, pH, dx, 1, dx, dx)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	hs = dv
	ht = pI
	goto ep
em:
	py = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+17)))
	if py&2 != 0 {
		dw = hp
		goto aE
	}
	goto en
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 7
	goto f
aJ:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+68))
	if hx == 0 {
		goto f
	}
	pN = *(*int32)(unsafe.Add(a, uint32(hw)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = pN
	m.StepsLeft = b - 1
	pO = Fn5952(m, dy, hx)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	if pO != 0 {
		goto f
	}
	goto aK
et:
	hD = -1
	goto eA
ev:
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = -1
	goto ew
ex:
	hB = 0
	goto ey
dz:
	hJ = base.B2i32(uint32(dG) <= 17)
	goto dA
aL:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h2
	m.StepsLeft = b - 1
	Fn5832(m, f+16, l0, h2)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	qG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	h3 = Fn5036(m, qG, 8524128)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h3
	m.StepsLeft = b - 1
	h4 = Fn5036(m, h3, 8756649)
	a = m.M
	b = m.StepsLeft
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h4
	bi = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, 1868, bi, bi, h4, h1, bi, bi, bi)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if h5 != 0 {
		goto e2
	}
e3:
	if dI == 0 {
		goto c
	}
	qM = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[qM].(func(*base.Module, int32))(m, dI)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	goto c
aM:
	dI = dH
	h1 = dH
	goto aL
aN:
	m.StepsLeft = b - 1
	qD = Fn5036(m, h0, 8695286)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	dH = qD
	goto aM
dB:
	qz = *(*int32)(unsafe.Add(a, uint32(P)+48))
	if qz != 0 {
		goto c
	}
	qA = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if qA == 0 {
		goto e4
	}
	m.StepsLeft = b - 1
	Fn5977(m, l0, 1867, P)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	goto c
dF:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hW
	m.StepsLeft = b - 1
	Fn5832(m, f+16, l0, hW)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	qt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	hX = Fn5036(m, qt, 8571065)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hX
	m.StepsLeft = b - 1
	hY = Fn5036(m, hX, 8756649)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hY
	aL = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, 1878, aL, aL, hY, aL, aL, aL, aL)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if hZ == 0 {
		goto c
	}
	qx = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[qx].(func(*base.Module, int32))(m, hZ)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	goto c
dE:
	qj = *(*int32)(unsafe.Add(a, uint32(P)+52))
	qk = *(*int32)(unsafe.Add(a, uint32(P)+20))
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hS
	m.StepsLeft = b - 1
	Fn5832(m, f+16, l0, hS)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	qm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	hT = Fn5036(m, qm, 8703440)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hT
	m.StepsLeft = b - 1
	hU = Fn5036(m, hT, 8756649)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hU
	bQ = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, 1874, bQ, bQ, hU, qk, qj, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if hV == 0 {
		goto c
	}
	qq = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[qq].(func(*base.Module, int32))(m, hV)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	goto c
dD:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hO
	m.StepsLeft = b - 1
	Fn5832(m, f+16, l0, hO)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	qd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	hP = Fn5036(m, qd, 8413420)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hP
	m.StepsLeft = b - 1
	hQ = Fn5036(m, hP, 8756649)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hQ
	aK = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, 1862, aK, aK, hQ, aK, aK, aK, aK)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if hR == 0 {
		goto c
	}
	qh = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[qh].(func(*base.Module, int32))(m, hR)
	a = m.M
	b = m.StepsLeft
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	goto c
dC:
	p2 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	p4 = *(*int32)(unsafe.Add(a, uint32(p2+p3<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = p4
	hK = *(*int32)(unsafe.Add(a, uint32(P)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(hK)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+56))
	if hL == 0 {
		goto e5
	}
	m.StepsLeft = b - 1
	p5 = Fn5022(m, 8389038)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p7 = Fn5036(m, p5, hL)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hN = Fn5036(m, p7, 8388869)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	if bP == 0 {
		h0 = hN
		goto aN
	}
	m.StepsLeft = b - 1
	qa = Fn5036(m, hN, bP)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	dH = qa
	goto aM
e5:
	hM = 0
	if bP != 0 {
		dI = hM
		h1 = bP
		goto aL
	}
	h0 = hM
	goto aN
e4:
	m.StepsLeft = b - 1
	Fn5977(m, l0, 1866, P)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	goto c
e2:
	qK = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[qK].(func(*base.Module, int32))(m, h5)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	goto e3
c9:
	if 0 < dK {
		goto e6
	}
e7:
	qX = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	qY = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	qZ = *(*int32)(unsafe.Add(a, uint32(qX+qY<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = qZ
	goto da
e6:
	h8 = dK
	dL = h7
	h9 = h7
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qT = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	dM = *(*int32)(unsafe.Add(a, uint32(qT+dL)))
	qU = *(*int32)(unsafe.Add(a, uint32(dM)+48))
	if qU == 0 {
		goto e9
	}
	dN = h8
fa:
	ia = h9 + 1
	if ia < dN {
		h8 = dN
		dL = dL + 4
		h9 = ia
		goto e8
	}
	goto e7
e9:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = dM
	m.StepsLeft = b - 1
	Fn5977(m, l0, 1827, dM)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	qW = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	dN = qW
	goto fa
bJ:
	ib = 0
	ic = *(*int32)(unsafe.Add(a, uint32(H)+168))
	if ic != 0 {
		goto fb
	}
fc:
	goto bK
fb:
	if 0 < ic {
		goto fd
	}
fe:
	*(*int32)(unsafe.Add(a, uint32(H)+168)) = 0
	goto fc
fd:
	dO = ib
	id = ib
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(H)+164))
	r = *(*int32)(unsafe.Add(a, uint32(q1+dO)))
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	if q2&1 == 0 {
		goto aO
	}
	ie = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ie != 0 {
		goto fg
	}
fh:
	ig = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if ig == 0 {
		goto aO
	}
	q5 = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[q5].(func(*base.Module, int32))(m, ig)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
aO:
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	if q7&2 == 0 {
		goto aP
	}
	ih = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if ih == 0 {
		goto aP
	}
	q8 = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[q8].(func(*base.Module, int32))(m, ih)
	a = m.M
	b = m.StepsLeft
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
aP:
	ii = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ii != 0 {
		goto fi
	}
fj:
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = 0
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(r))) = Z
	ij = id + 1
	rb = *(*int32)(unsafe.Add(a, uint32(H)+168))
	if ij < rb {
		dO = dO + 4
		id = ij
		goto ff
	}
	goto fe
fg:
	q3 = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[q3].(func(*base.Module, int32))(m, ie)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	goto fh
fi:
	m.StepsLeft = b - 1
	Fn5987(m, ii)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	goto fj
bL:
	I = 0
	J = bj
	goto j
}
