//go:build !arm64 && !amd64

package p9

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p3"
	"unsafe"
)

func Fn577(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	m.StepsLeft = a - 1
	c = Fn576(m, 24)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 3
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l0
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	m.StepsLeft = a
	return c
}
func Fn1907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, gM, c, i, gN, ag, cZ, ah, gO, ai, gP, gQ, c0, gR, c1, c2 int32
	var c3, c4, gS, gT, gU, aj, c5, ak, gV, al, gW, gX, c6, gY, c7, c8 int32
	var c9, gZ, am, da, an, g0, ao, g1, g2, db, g3, dc, dd, de, g4, z int32
	var g5, A, ap, df, dg, g6, B, dh, g7, aq, ar, di, as, g8, at, g9 int32
	var ha, dj, hb, dk, dl, dm, hc, au, dn, av, hd, aw, he, hf, do, hg int32
	var dp, dq, dr, hh, hi, ds, dt, C, ax, du, dv, hj, ay, hk, hl, D int32
	var dw, az, dx, dy, hm, aA, E, aB, dz, aC, hn, aD, ho, hp, dA, hq int32
	var dB, dC, dD, hr, hs, ht, hu, p, hv, hw, q, hx, aE, hy, aF, hz int32
	var aG, hA, hB, hC, aH, dE, hD, hE, F, aI, dF, aJ, hF, aK, hG, hH int32
	var dG, hI, dH, dI, dJ, dK, hJ, aL, hK, aM, hL, aN, hM, hN, hO, aO int32
	var dL, hP, hQ, dM, hR, aP, dN, hS, g, aQ, aR, dO, aS, hT, aT, hU int32
	var hV, dP, hW, dQ, dR, dS, hX, dT, hY, hZ, aU, h0, aV, h1, aW, h2 int32
	var h3, h4, aX, dU, h5, h6, G, h7, h8, aY, dV, aZ, h9, a0, ia, ib int32
	var dW, ic, dX, dY, dZ, id, ie, ig, a1, d0, a2, ih, a3, ii, ij, d1 int32
	var ik, d2, d3, d4, il, d5, d6, im, in, H, l, a4, d7, io, ip, iq int32
	var I, d8, J, d9, ir, K, is, it, a5, ea, a6, iu, a7, iv, iw, eb int32
	var ix, ec, ed, ee, iy, iz, iA, ef, L, a8, eg, eh, iB, a9, iC, iD int32
	var N, ei, ba, ej, ek, iE, bb, O, bc, el, bd, iF, be, iG, iH, em int32
	var iI, en, eo, ep, iJ, bf, eq, bg, iK, bh, iL, iM, er, iN, es, et int32
	var eu, iO, r, iP, iQ, s, iR, ev, P, iS, iT, bi, ew, bj, iU, bk int32
	var iV, iW, ex, iX, ey, ez, eA, iY, iZ, i0, bl, i1, bm, i2, bn, i3 int32
	var i4, i5, bo, eB, i6, i7, Q, bp, eC, bq, i8, br, i9, ja, eD, jb int32
	var eE, eF, eG, eH, jc, bs, eI, bt, jd, bu, je, jf, eJ, jg, eK, eL int32
	var eM, eN, jh, ji, jj, eO, jk, eP, jl, jm, jn, bv, jo, bw, jp, bx int32
	var jq, jr, js, by, eQ, jt, ju, bz, jv, bA, jw, bB, jx, jy, jz, bC int32
	var eR, jA, jB, eS, eT, jC, eU, jD, R, jE, jF, bD, eV, bE, jG, bF int32
	var jH, jI, eW, jJ, eX, eY, eZ, jK, jL, jM, bG, jN, bH, jO, bI, jP int32
	var jQ, jR, bJ, e0, jS, jT, h, e1, jU, jV, f, e2, e3, bK, e4, bL int32
	var jW, bM, jX, jY, e5, jZ, e6, e7, e8, j0, e9, j1, d, j2, j3, j4 int32
	var j5, S, j6, j7, fa, j8, bN, j9, bO, ka, bP, kb, kc, kd, bQ, fb int32
	var ke, kf, T, kg, kh, bR, fc, bS, ki, bT, kj, kk, fd, kl, fe, ff int32
	var fg, km, kn, ko, kp, U, kq, V, n, kr, fh, bU, ks, bV, kt, ku int32
	var fi, kv, fj, fk, fl, fm, kw, kx, bW, ky, bX, kz, kA, kB, fn, bY int32
	var kC, kD, fo, W, bZ, fp, b0, kE, b1, kF, kG, fq, kH, fr, fs, ft int32
	var fu, kI, kJ, b2, fv, b3, kK, b4, kL, kM, fw, kN, fx, fy, fz, kO int32
	var kP, fA, X, b5, fB, b6, kQ, b7, kR, kS, fC, kT, fD, fE, fF, fG int32
	var kU, b8, fH, b9, kV, ca, kW, kX, fI, kY, fJ, fK, fL, cb, kZ, fM int32
	var fN, k0, k1, j, t, cc, fO, k2, fP, fQ, fR, k3, k4, u, v, cd int32
	var ce, w, fS, Y, k5, k6, k7, k8, k9, la, fT, x, k, lb, fU, lc int32
	var ld, le, lf, lg, lh, fV, li, lj, lk, ll, lm, ln, fW, Z, aa, lo int32
	var lp, cf, fX, cg, lq, ch, lr, ls, fY, lt, fZ, f0, f1, lu, lv, lw int32
	var lx, ly, lz, lA, o, lB, ci, lC, cj, lD, ck, lE, lF, lG, cl, f2 int32
	var lH, lI, ab, cm, f3, cn, lJ, co, lK, lL, f4, lM, f5, f6, f7, f8 int32
	var lN, cp, lO, cq, lP, cr, lQ, lR, lS, cs, f9, lT, lU, lV, lW, ga int32
	var lX, gb, ac, ct, gc, gd, lY, cu, lZ, l3, ad, ge, cv, gf, gg, l4 int32
	var cw, ae, cx, gh, cy, l5, cz, l6, l7, gi, l8, gj, gk, gl, l9, cA int32
	var gm, cB, ma, cC, mb, mc, gn, md, gp, gq, gr, me, mf, mg, cD, mh int32
	var cE, mi, cF, mj, mk, ml, cG, gs, mm, mn, cH, mo, cI, mp, cJ, mq int32
	var mr, ms, cK, gt, mt, mu, mv, mw, mx, my, mz, gu, mA, mB, cL, gv int32
	var cM, mC, cN, mD, mE, gw, mF, gx, gy, gz, mG, mH, mI, gA, mJ, mK int32
	var mL, af, mM, mN, cO, gB, cP, mO, cQ, mP, mQ, gC, mR, gD, gE, gF int32
	var mS, mT, mU, cR, mV, cS, mW, cT, mX, cU, mY, mZ, m0, cV, gG, m1 int32
	var m2, cW, gH, cX, m3, cY, m4, m5, gI, m6, gJ, gK, gL, m7, m8, e int32
	var m9 float64
	var na, nb, nc, nd, ne int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gP, gW, g1, g9, he, ho, hA, hG, hM, hU, h2, ia, ii, iv, iG, iL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iV, i3, i9, je, jq, jx, jH, jP, jX, kb, kj, kt, kz, kF, kL, kR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kW, k9, lr, lx, lE, lK, lQ, l6, mb, mj, mq, mD, mP, mY, m4
	y = 0
	gM = m.G0
	c = gM - 160
	m.G0 = c
	i = l0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch gN - 1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	default:
	case 9:
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cL == 0 {
		goto B
	}
	gv = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	cM = gv + 4
	mC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cM) < uint32(mC) {
		gx = cL
		gy = cM
		gz = gv
		goto C
	}
	cN = cM
D:
	m.StepsLeft = b - 1
	mD = Fn5011(m, l2, cN, 0)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l2)))
	mF = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	gx = gw
	gy = cN
	gz = mF
C:
	*(*int32)(unsafe.Add(a, uint32(gx+gz)+16)) = 1280070990
	mG = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(mG)+12)) = gy
c:
	e = 0
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return e
d:
	if f != 0 {
		goto E
	}
	mL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = mL & -33
F:
	if base.B2i32(l1 < 2)|V == 0 {
		goto G
	}
H:
	cR = 0
	mV = *(*int32)(unsafe.Add(a, _consts[1]))
	if mV == U {
		goto I
	}
	if V != 0 {
		e = cR
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cW == 0 {
		goto J
	}
	gH = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	cX = gH + 2
	m3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cX) < uint32(m3) {
		gJ = cW
		gK = cX
		gL = gH
		goto K
	}
	cY = cX
L:
	m.StepsLeft = b - 1
	m4 = Fn5011(m, l2, cY, 0)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l2)))
	m6 = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	gJ = gI
	gK = cY
	gL = m6
K:
	m7 = 10537
	*(*uint16)(unsafe.Add(a, uint32(gJ+gL)+16)) = uint16(m7)
	m8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(m8)+12)) = gK
	e = cR
	goto b
f:
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if mH&64 != 0 {
		goto d
	}
	mI = *(*int32)(unsafe.Add(a, uint32(d)))
	gA = mI - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = gA
	if gA != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4565(m, d)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	goto d
A:
	mB = *(*int32)(unsafe.Add(a, uint32(i)))
	i = mB + 8
	goto r
z:
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+19)))
	if jU&64 != 0 {
		goto M
	}
	f = 0
N:
	if f != 0 {
		goto O
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if e3&32 == 0 {
		goto P
	}
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bK == 0 {
		goto R
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = e4 + 4
	jW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bL) < uint32(jW) {
		e6 = bK
		e7 = bL
		e8 = e4
		goto S
	}
	bM = bL
T:
	m.StepsLeft = b - 1
	jX = Fn5011(m, l2, bM, 0)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	jZ = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	e6 = e5
	e7 = bM
	e8 = jZ
S:
	*(*int32)(unsafe.Add(a, uint32(e6+e8)+16)) = 1280070990
	j0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(j0)+12)) = e7
	e9 = 0
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8452011, e9)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	e = e9
	goto b
y:
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aQ&64 == 0 {
		goto U
	}
V:
	if 2 <= l1 {
		goto W
	}
X:
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a1 == 0 {
		goto Y
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = d0 + 8
	ih = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(a2) < uint32(ih) {
		d2 = a1
		d3 = a2
		d4 = d0
		goto Z
	}
	a3 = a2
aa:
	m.StepsLeft = b - 1
	ii = Fn5011(m, l2, a3, 0)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ik = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	d2 = d1
	d3 = a3
	d4 = ik
Z:
	*(*int64)(unsafe.Add(a, uint32(d2+d4)+16)) = 731870645145727585
	il = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(il)+12)) = d3
	d5 = l1 + 1
	d6 = c + 159
	im = *(*int32)(unsafe.Add(a, uint32(g)+20))
	in = *(*int32)(unsafe.Add(a, uint32(g)+16))
	H = 0
	l = in
	a4 = im
	d7 = y
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 != 0 {
		goto ac
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if eU&64 == 0 {
		goto ad
	}
ae:
	if 2 <= l1 {
		goto af
	}
ag:
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bG == 0 {
		goto ah
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = jN + 1
	jO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bH) < uint32(jO) {
		bJ = bH
		e0 = bG
		goto ai
	}
	bI = bH
aj:
	m.StepsLeft = b - 1
	jP = Fn5011(m, l2, bI, 0)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l2)))
	bJ = bI
	e0 = jR
ai:
	jS = 41
	*(*uint8)(unsafe.Add(a, uint32(bJ+e0+15))) = uint8(jS)
	jT = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jT)+12)) = bJ
	goto c
x:
	hu = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	p = Fn1644(m, hu)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	q = Fn1627(m, p+16, hw)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aE != 0 {
		goto ak
	}
	aG = 1
al:
	m.StepsLeft = b - 1
	hA = Fn5011(m, l2, aG, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = aG
	dE = hC
am:
	hD = 39
	*(*uint8)(unsafe.Add(a, uint32(aH+dE+15))) = uint8(hD)
	hE = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hE)+12)) = aH
	F = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aI != 0 {
		goto an
	}
	aK = F
ao:
	m.StepsLeft = b - 1
	hG = Fn5011(m, l2, aK, 0)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l2)))
	hI = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	dH = aK
	dI = dG
	dJ = hI
ap:
	if F != 0 {
		goto aq
	}
ar:
	hJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hJ)+12)) = dH
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aL == 0 {
		goto as
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aM = hK + 1
	hL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aM) < uint32(hL) {
		aO = aM
		dL = aL
		goto at
	}
	aN = aM
au:
	m.StepsLeft = b - 1
	hM = Fn5011(m, l2, aN, 0)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l2)))
	aO = aN
	dL = hO
at:
	hP = 39
	*(*uint8)(unsafe.Add(a, uint32(aO+dL+15))) = uint8(hP)
	hQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hQ)+12)) = aO
	dM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dM&64 != 0 {
		goto j
	}
	if dM&128 != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
j:
	aP = 0
	dN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dN&64 != 0 {
		e = aP
		goto b
	}
	if dN&128 != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn4930(m, q)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	e = aP
	goto b
w:
	m9 = *(*float64)(unsafe.Add(a, uint32(i)))
	hs = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn5013(m, l2, m9, hs, 1)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto c
v:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if z == -2147483648 {
		goto ax
	}
	ds = c + 159
	if z < 0 {
		goto ay
	}
	hl = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(hl)
	D = z
	dw = ds
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = dw - 1
	dx = 10
	dy = base.I32_div_u_s(D, dx)
	hm = D - dy*dx | 48
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(hm)
	if 9 < uint32(D) {
		D = dy
		dw = az
		goto az
	}
	aA = az
aA:
	E = ds - aA
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aB != 0 {
		goto aB
	}
	aD = E
aC:
	m.StepsLeft = b - 1
	ho = Fn5011(m, l2, aD, 0)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l2)))
	hq = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	dB = aD
	dC = dA
	dD = hq
aD:
	if E != 0 {
		goto aE
	}
aF:
	hr = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hr)+12)) = dB
	goto c
s:
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if am == 0 {
		goto aG
	}
	da = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = da + 4
	g0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(an) < uint32(g0) {
		dc = am
		dd = an
		de = da
		goto aH
	}
	ao = an
aI:
	m.StepsLeft = b - 1
	g1 = Fn5011(m, l2, ao, 0)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(db)+12))
	dc = db
	dd = ao
	de = g3
aH:
	*(*int32)(unsafe.Add(a, uint32(dc+de)+16)) = 1280070990
	g4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(g4)+12)) = dd
	goto c
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aj == 0 {
		goto aJ
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = c5 + 4
	gV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(ak) < uint32(gV) {
		c7 = aj
		c8 = ak
		c9 = c5
		goto aK
	}
	al = ak
aL:
	m.StepsLeft = b - 1
	gW = Fn5011(m, l2, al, 0)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	gY = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	c7 = c6
	c8 = al
	c9 = gY
aK:
	*(*int32)(unsafe.Add(a, uint32(c7+c9)+16)) = 1702195828
	gZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(gZ)+12)) = c8
	goto c
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ag == 0 {
		goto aM
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = cZ + 5
	gO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(ah) < uint32(gO) {
		c1 = ag
		c2 = ah
		c3 = cZ
		goto aN
	}
	ai = ah
aO:
	m.StepsLeft = b - 1
	gP = Fn5011(m, l2, ai, 0)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	gR = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	c1 = c0
	c2 = ai
	c3 = gR
aN:
	c4 = c1 + c3
	gS = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(c4)+20)) = uint8(gS)
	gT = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c4)+16)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(gU)+12)) = c2
	e = 0
	goto b
aM:
	ai = 5
	goto aO
a:
	m.StepsLeft = b
	return 0
aJ:
	al = 4
	goto aL
aG:
	ao = 4
	goto aI
ax:
	g5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(g5)
	A = 2147483647
	ap = y
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = 10
	dg = base.I32_div_u_s(A, df)
	g6 = A - dg*df | 48
	*(*uint8)(unsafe.Add(a, uint32(ap+(c+158)))) = uint8(g6)
	B = ap - 1
	if 9 < uint32(A) {
		A = dg
		ap = B
		goto aP
	}
	dh = B + c + 158
	g7 = 45
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(g7)
	aq = 1 - B
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ar == 0 {
		goto aQ
	}
	di = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = di - B + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(as) < uint32(g8) {
		dk = as
		dl = ar
		dm = di
		goto aR
	}
	at = as
aS:
	m.StepsLeft = b - 1
	g9 = Fn5011(m, l2, at, 0)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l2)))
	hb = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	dk = at
	dl = dj
	dm = hb
aR:
	if aq != 0 {
		goto aT
	}
aU:
	hc = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hc)+12)) = dk
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	if au == 0 {
		goto aV
	}
	dn = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = dn + 2
	hd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(av) < uint32(hd) {
		dp = au
		dq = av
		dr = dn
		goto aW
	}
	aw = av
aX:
	m.StepsLeft = b - 1
	he = Fn5011(m, l2, aw, 0)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l2)))
	hg = *(*int32)(unsafe.Add(a, uint32(do)+12))
	dp = do
	dq = aw
	dr = hg
aW:
	hh = 12589
	*(*uint16)(unsafe.Add(a, uint32(dp+dr)+16)) = uint16(hh)
	hi = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hi)+12)) = dq
	goto c
aQ:
	at = aq
	goto aS
aT:
	base.MemoryCopy(m, dl+dm+16, dh, aq)
	goto aU
aV:
	aw = 2
	goto aX
ay:
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(dt)
	C = dt - z
	ax = c + 158
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = 10
	dv = base.I32_div_u_s(C, du)
	hj = C - dv*du | 48
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(hj)
	ay = ax - 1
	if 9 < uint32(C) {
		C = dv
		ax = ay
		goto aY
	}
	hk = 45
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(hk)
	aA = ay
	goto aA
aB:
	dz = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = dz + E
	hn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aC) < uint32(hn) {
		dB = aC
		dC = aB
		dD = dz
		goto aD
	}
	aD = aC
	goto aC
aE:
	base.MemoryCopy(m, dC+dD+16, aA, E)
	goto aF
ak:
	hy = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = hy + 1
	hz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aF) < uint32(hz) {
		aH = aF
		dE = aE
		goto am
	}
	aG = aF
	goto al
an:
	dF = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = dF + F
	hF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aJ) < uint32(hF) {
		dH = aJ
		dI = aI
		dJ = dF
		goto ap
	}
	aK = aJ
	goto ao
aq:
	dK = 16
	base.MemoryCopy(m, dI+dJ+dK, q+dK, F)
	goto ar
as:
	aN = 1
	goto au
av:
	m.StepsLeft = b - 1
	Fn10608(m, p)
	a = m.M
	b = m.StepsLeft
	goto j
aw:
	m.StepsLeft = b - 1
	Fn10608(m, q)
	a = m.M
	b = m.StepsLeft
	e = aP
	goto b
U:
	if aQ&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = aQ | 32
		hZ = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = hZ + 1
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aR == 0 {
		goto aZ
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = dO + 4
	hT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aS) < uint32(hT) {
		dQ = aR
		dR = aS
		dS = dO
		goto a0
	}
	aT = aS
a1:
	m.StepsLeft = b - 1
	hU = Fn5011(m, l2, aT, 0)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l2)))
	hW = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	dQ = dP
	dR = aT
	dS = hW
a0:
	*(*int32)(unsafe.Add(a, uint32(dQ+dS)+16)) = 1280070990
	hX = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hX)+12)) = dR
	dT = 0
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8452011, dT)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	e = dT
	goto b
aZ:
	aT = 4
	goto a1
W:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aU == 0 {
		goto a2
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = h0 + 1
	h1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aV) < uint32(h1) {
		aX = aV
		dU = aU
		goto a3
	}
	aW = aV
a4:
	m.StepsLeft = b - 1
	h2 = Fn5011(m, l2, aW, 0)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	aX = aW
	dU = h4
a3:
	h5 = 10
	*(*uint8)(unsafe.Add(a, uint32(aX+dU+15))) = uint8(h5)
	h6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(h6)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 32
	m.StepsLeft = b - 1
	G = Fn4445(m, c+128, 0, 8607125, c+48)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aY != 0 {
		goto a5
	}
	a0 = G
a6:
	m.StepsLeft = b - 1
	ia = Fn5011(m, l2, a0, 0)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l2)))
	ic = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	dX = a0
	dY = dW
	dZ = ic
a7:
	if G != 0 {
		goto a8
	}
a9:
	id = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(id)+12)) = dX
	ie = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4930(m, ie)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	goto X
a2:
	aW = 1
	goto a4
a5:
	dV = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = dV + G
	h9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aZ) < uint32(h9) {
		dX = aZ
		dY = aY
		dZ = dV
		goto a7
	}
	a0 = aZ
	goto a6
a8:
	base.MemoryCopy(m, dY+dZ+16, h8, G)
	goto a9
Y:
	a3 = 8
	goto aa
ac:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if io&4 != 0 {
		goto ba
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l)+20))
	iq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	I = iq
	d8 = H
	J = ip
	d9 = l + 24
bb:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ir == 0 {
		goto k
	}
	if J == 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	r = Fn1644(m, J)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	s = Fn1627(m, r+16, iQ)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d5
	ev = 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ev
	m.StepsLeft = b - 1
	P = Fn4445(m, c+128, 0, 8607125, c+ev)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bi != 0 {
		goto bd
	}
	bk = P
be:
	m.StepsLeft = b - 1
	iV = Fn5011(m, l2, bk, 0)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l2)))
	iX = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	ey = iX
	ez = bk
	eA = ex
bf:
	if P != 0 {
		goto bg
	}
bh:
	iY = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(iY)+12)) = ez
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4930(m, iZ)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bl == 0 {
		goto bi
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = i1 + 1
	i2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bm) < uint32(i2) {
		bo = bm
		eB = bl
		goto bj
	}
	bn = bm
bk:
	m.StepsLeft = b - 1
	i3 = Fn5011(m, l2, bn, 0)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	bo = bn
	eB = i5
bj:
	i6 = 39
	*(*uint8)(unsafe.Add(a, uint32(bo+eB+15))) = uint8(i6)
	i7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(i7)+12)) = bo
	Q = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bp != 0 {
		goto bl
	}
	br = Q
bm:
	m.StepsLeft = b - 1
	i9 = Fn5011(m, l2, br, 0)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l2)))
	jb = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	eE = jb
	eF = br
	eG = eD
bn:
	if Q != 0 {
		goto bo
	}
bp:
	jc = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jc)+12)) = eF
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bs == 0 {
		goto bq
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = eI + 5
	jd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bt) < uint32(jd) {
		eK = bs
		eL = bt
		eM = eI
		goto br
	}
	bu = bt
bs:
	m.StepsLeft = b - 1
	je = Fn5011(m, l2, bu, 0)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	jg = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	eK = eJ
	eL = bu
	eM = jg
br:
	eN = eK + eM
	jh = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint8)(unsafe.Add(a, uint32(eN)+20)) = uint8(jh)
	ji = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(eN)+16)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jj)+12)) = eL
	eO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if eO&64 != 0 {
		goto l
	}
	if eO&128 != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn4930(m, r)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
l:
	eP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if eP&64 != 0 {
		goto g
	}
	if eP&128 != 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn4930(m, s)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	jm = Fn1907(m, l, l1+2, l2)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bv == 0 {
		goto bv
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = jo + 1
	jp = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bw) < uint32(jp) {
		by = bw
		eQ = bv
		goto bw
	}
	bx = bw
bx:
	m.StepsLeft = b - 1
	jq = Fn5011(m, l2, bx, 0)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(l2)))
	by = bx
	eQ = js
bw:
	jt = 44
	*(*uint8)(unsafe.Add(a, uint32(by+eQ+15))) = uint8(jt)
	ju = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ju)+12)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bz == 0 {
		goto by
	}
	jv = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bA = jv + 1
	jw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bA) < uint32(jw) {
		bC = bA
		eR = bz
		goto bz
	}
	bB = bA
bA:
	m.StepsLeft = b - 1
	jx = Fn5011(m, l2, bB, 0)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l2)))
	bC = bB
	eR = jz
bz:
	jA = 10
	*(*uint8)(unsafe.Add(a, uint32(bC+eR+15))) = uint8(jA)
	jB = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jB)+12)) = bC
	if jm != -1 {
		goto k
	}
	eS = -1
	eT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if eT&64 != 0 {
		e = eS
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eT & -97
	jC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = jC - 1
	e = eS
	goto b
ba:
	I = H
	d8 = H + 1
	J = d7
	d9 = l + 16
	goto bb
k:
	H = d8
	l = d9
	a4 = a4 - 1
	d7 = J
	goto ab
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 32
	m.StepsLeft = b - 1
	K = Fn4445(m, c+128, 0, 8607125, c+16)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)+128))
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a5 != 0 {
		goto bB
	}
	a7 = K
bC:
	m.StepsLeft = b - 1
	iv = Fn5011(m, l2, a7, 0)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l2)))
	ix = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	ec = a7
	ed = eb
	ee = ix
bD:
	if K != 0 {
		goto bE
	}
bF:
	iy = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(iy)+12)) = ec
	iz = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4930(m, iz)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if I < 0 {
		goto bG
	}
	iD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(iD)
	N = I
	ei = d6
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = ei - 1
	ej = 10
	ek = base.I32_div_u_s(N, ej)
	iE = N - ek*ej | 48
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(iE)
	if 9 < uint32(N) {
		N = ek
		ei = ba
		goto bH
	}
	bb = ba
bI:
	O = d6 - bb
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bc != 0 {
		goto bJ
	}
	be = O
bK:
	m.StepsLeft = b - 1
	iG = Fn5011(m, l2, be, 0)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(l2)))
	iI = *(*int32)(unsafe.Add(a, uint32(em)+12))
	en = be
	eo = em
	ep = iI
bL:
	if O != 0 {
		goto bM
	}
bN:
	iJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(iJ)+12)) = en
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bf == 0 {
		goto bO
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = eq + 4
	iK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bg) < uint32(iK) {
		es = bf
		et = bg
		eu = eq
		goto bP
	}
	bh = bg
bQ:
	m.StepsLeft = b - 1
	iL = Fn5011(m, l2, bh, 0)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(l2)))
	iN = *(*int32)(unsafe.Add(a, uint32(er)+12))
	es = er
	et = bh
	eu = iN
bP:
	*(*int32)(unsafe.Add(a, uint32(es+eu)+16)) = 540949792
	iO = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(iO)+12)) = et
	goto g
bB:
	ea = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = ea + K
	iu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(a6) < uint32(iu) {
		ec = a6
		ed = a5
		ee = ea
		goto bD
	}
	a7 = a6
	goto bC
bE:
	base.MemoryCopy(m, ed+ee+16, it, K)
	goto bF
bG:
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(ef)
	L = ef - I
	a8 = c + 158
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = 10
	eh = base.I32_div_u_s(L, eg)
	iB = L - eh*eg | 48
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(iB)
	a9 = a8 - 1
	if 9 < uint32(L) {
		L = eh
		a8 = a9
		goto bR
	}
	iC = 45
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(iC)
	bb = a9
	goto bI
bJ:
	el = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bd = el + O
	iF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bd) < uint32(iF) {
		en = bd
		eo = bc
		ep = el
		goto bL
	}
	be = bd
	goto bK
bM:
	base.MemoryCopy(m, eo+ep+16, bb, O)
	goto bN
bO:
	bh = 4
	goto bQ
bd:
	ew = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = ew + P
	iU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bj) < uint32(iU) {
		ey = ew
		ez = bj
		eA = bi
		goto bf
	}
	bk = bj
	goto be
bg:
	base.MemoryCopy(m, ey+eA+16, iT, P)
	goto bh
bi:
	bn = 1
	goto bk
bl:
	eC = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = eC + Q
	i8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bq) < uint32(i8) {
		eE = eC
		eF = bq
		eG = bp
		goto bn
	}
	br = bq
	goto bm
bo:
	eH = 16
	base.MemoryCopy(m, eE+eG+eH, s+eH, Q)
	goto bp
bq:
	bu = 5
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn10608(m, r)
	a = m.M
	b = m.StepsLeft
	goto l
bu:
	m.StepsLeft = b - 1
	Fn10608(m, s)
	a = m.M
	b = m.StepsLeft
	goto g
bv:
	bx = 1
	goto bx
by:
	bB = 1
	goto bA
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eU & -97
	jD = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = jD - 1
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 32
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 - 1
	m.StepsLeft = b - 1
	R = Fn4445(m, c+128, 0, 8607125, c)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	jF = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bD != 0 {
		goto bS
	}
	bF = R
bT:
	m.StepsLeft = b - 1
	jH = Fn5011(m, l2, bF, 0)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l2)))
	jJ = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	eX = bF
	eY = eW
	eZ = jJ
bU:
	if R != 0 {
		goto bV
	}
bW:
	jK = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jK)+12)) = eX
	jL = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4930(m, jL)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto ag
bS:
	eV = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bE = eV + R
	jG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bE) < uint32(jG) {
		eX = bE
		eY = bD
		eZ = eV
		goto bU
	}
	bF = bE
	goto bT
bV:
	base.MemoryCopy(m, eY+eZ+16, jF, R)
	goto bW
ah:
	bI = 1
	goto aj
m:
	m.StepsLeft = b - 1
	d = Fn4440(m, i, 3)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, _consts[7]))
	if j3 != 0 {
		goto bX
	}
	if 2 <= l1 {
		goto bY
	}
bZ:
	kp = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(kp)+16))
	kq = *(*int32)(unsafe.Add(a, uint32(U)+16))
	V = kq & 268435456
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	kr = *(*int32)(unsafe.Add(a, _consts[1]))
	if kr == U {
		goto b0
	}
	if n == 0 {
		goto b1
	}
	kx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bW = kx + 1
	ky = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bW) < uint32(ky) {
		fn = n
		bY = bW
		goto b2
	}
	bX = bW
b3:
	m.StepsLeft = b - 1
	kz = Fn5011(m, l2, bX, 0)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	kB = *(*int32)(unsafe.Add(a, uint32(l2)))
	fn = kB
	bY = bX
b2:
	kC = 92
	*(*uint8)(unsafe.Add(a, uint32(fn+bY+15))) = uint8(kC)
	kD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kD)+12)) = bY
	fo = *(*int32)(unsafe.Add(a, uint32(U)+4))
	W = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bZ != 0 {
		goto b4
	}
	b1 = W
b5:
	m.StepsLeft = b - 1
	kF = Fn5011(m, l2, b1, 0)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l2)))
	kH = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	fr = b1
	fs = fq
	ft = kH
b6:
	if W != 0 {
		goto b7
	}
b8:
	kI = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kI)+12)) = fr
	if V != 0 {
		goto b9
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b8 == 0 {
		goto ca
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	b9 = fH + 21
	kV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(b9) < uint32(kV) {
		fJ = b8
		fK = b9
		fL = fH
		goto cb
	}
	ca = b9
cc:
	m.StepsLeft = b - 1
	kW = Fn5011(m, l2, ca, 0)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l2)))
	kY = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	fJ = fI
	fK = ca
	fL = kY
cb:
	cb = fJ + fL
	nc = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(cb)+29)) = nc
	nd = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(cb)+24)) = nd
	ne = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(cb)+16)) = ne
	kZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kZ)+12)) = fK
	if d == 0 {
		goto d
	}
cd:
	fM = l1 + 2
	fN = c + 159
	k0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = k1
	t = y
	cc = k0
	fO = y
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cc == 0 {
		goto f
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k2&4 != 0 {
		goto cf
	}
	fP = j + 24
	fQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if k3 != 12 {
		u = fR
		v = j
		cd = fP
		ce = t
		w = fQ
		goto n
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(j)))
	u = fR
	v = k4
	cd = fP
	ce = t
	w = fQ
n:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if fS == 0 {
		goto h
	}
	if fS != 13 {
		Z = v
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+5)))
	if k5&2 != 0 {
		goto cg
	}
ch:
	k8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	m.StepsLeft = b - 1
	k9 = Fn4767(m, k8, c+128, c+124, 0)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	x = Fn10596(m, fT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn4978(m, x&-8+24)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	fU = k + 16
	if x != 0 {
		goto ci
	}
cj:
	lc = 0
	*(*uint8)(unsafe.Add(a, uint32(x+fU))) = uint8(lc)
	ld = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	m.StepsLeft = b - 1
	le = Fn793(m, ld, h, k, 1, c+104)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if lg&64 != 0 {
		goto p
	}
	lh = *(*int32)(unsafe.Add(a, uint32(k)))
	fV = lh - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = fV
	if fV != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
p:
	lj = *(*int32)(unsafe.Add(a, _consts[7]))
	if lj == 0 {
		Z = le
		goto o
	}
	if f != 0 {
		goto ck
	}
	ll = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ll & -33
cl:
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if lm&64 != 0 {
		goto e
	}
	ln = *(*int32)(unsafe.Add(a, uint32(d)))
	fW = ln - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fW
	if fW == 0 {
		goto q
	}
e:
	e = -1
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e3 | 32
	goto m
M:
	jV = *(*int32)(unsafe.Add(a, uint32(e1)+24))
	f = h + jV<<4 + 44
	goto N
O:
	e2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if e2&64 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e2 | 64
	goto m
R:
	bM = 4
	goto T
bX:
	if f != 0 {
		goto cm
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j5 & -33
cn:
	S = -1
	if d == 0 {
		e = S
		goto b
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if j6&64 != 0 {
		e = S
		goto b
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(d)))
	fa = j7 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fa
	if fa != 0 {
		e = S
		goto b
	}
	m.StepsLeft = b - 1
	Fn4565(m, d)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	e = S
	goto b
cm:
	j4 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j4 & -65
	goto cn
bY:
	bN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bN == 0 {
		goto co
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	bO = j9 + 1
	ka = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bO) < uint32(ka) {
		bQ = bO
		fb = bN
		goto cp
	}
	bP = bO
cq:
	m.StepsLeft = b - 1
	kb = Fn5011(m, l2, bP, 0)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	kd = *(*int32)(unsafe.Add(a, uint32(l2)))
	bQ = bP
	fb = kd
cp:
	ke = 10
	*(*uint8)(unsafe.Add(a, uint32(bQ+fb+15))) = uint8(ke)
	kf = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kf)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l1 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 32
	m.StepsLeft = b - 1
	T = Fn4445(m, c+128, 0, 8607125, c+96)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	kh = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bR != 0 {
		goto cr
	}
	bT = T
cs:
	m.StepsLeft = b - 1
	kj = Fn5011(m, l2, bT, 0)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l2)))
	kl = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	fe = bT
	ff = fd
	fg = kl
ct:
	if T != 0 {
		goto cu
	}
cv:
	km = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(km)+12)) = fe
	kn = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4930(m, kn)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto bZ
co:
	bP = 1
	goto cq
cr:
	fc = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	bS = fc + T
	ki = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bS) < uint32(ki) {
		fe = bS
		ff = bR
		fg = fc
		goto ct
	}
	bT = bS
	goto cs
cu:
	base.MemoryCopy(m, ff+fg+16, kh, T)
	goto cv
b0:
	if n == 0 {
		goto cw
	}
	fh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bU = fh + 16
	ks = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bU) < uint32(ks) {
		fj = bU
		fk = n
		fl = fh
		goto cx
	}
	bV = bU
cy:
	m.StepsLeft = b - 1
	kt = Fn5011(m, l2, bV, 0)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l2)))
	kv = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	fj = bV
	fk = fi
	fl = kv
cx:
	fm = fk + fl
	na = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(fm)+24)) = na
	nb = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(fm)+16)) = nb
	kw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kw)+12)) = fj
	if d == 0 {
		goto d
	}
	if V == 0 {
		goto cd
	}
	goto f
cw:
	bV = 16
	goto cy
b1:
	bX = 1
	goto b3
b4:
	fp = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = fp + W
	kE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(b0) < uint32(kE) {
		fr = b0
		fs = bZ
		ft = fp
		goto b6
	}
	b1 = b0
	goto b5
b7:
	fu = 16
	base.MemoryCopy(m, fs+ft+fu, fo+fu, W)
	goto b8
b9:
	kJ = *(*int32)(unsafe.Add(a, uint32(i)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b2 == 0 {
		goto cz
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	b3 = fv + 2
	kK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(b3) < uint32(kK) {
		fx = b2
		fy = b3
		fz = fv
		goto cA
	}
	b4 = b3
cB:
	m.StepsLeft = b - 1
	kL = Fn5011(m, l2, b4, 0)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l2)))
	kN = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	fx = fw
	fy = b4
	fz = kN
cA:
	kO = 14906
	*(*uint16)(unsafe.Add(a, uint32(fx+fz)+16)) = uint16(kO)
	kP = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kP)+12)) = fy
	fA = *(*int32)(unsafe.Add(a, uint32(kJ)+32))
	X = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b5 != 0 {
		goto cC
	}
	b7 = X
cD:
	m.StepsLeft = b - 1
	kR = Fn5011(m, l2, b7, 0)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l2)))
	kT = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	fD = b7
	fE = fC
	fF = kT
cE:
	if X != 0 {
		goto cF
	}
cG:
	kU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kU)+12)) = fD
	if d != 0 {
		goto f
	}
	goto d
cz:
	b4 = 2
	goto cB
cC:
	fB = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = fB + X
	kQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(b6) < uint32(kQ) {
		fD = b6
		fE = b5
		fF = fB
		goto cE
	}
	b7 = b6
	goto cD
cF:
	fG = 16
	base.MemoryCopy(m, fE+fF+fG, fA+fG, X)
	goto cG
ca:
	ca = 21
	goto cc
cf:
	u = t
	v = j
	cd = j + 16
	ce = t + 1
	w = fO
	goto n
h:
	j = cd
	t = ce
	cc = cc - 1
	fO = w
	goto ce
q:
	m.StepsLeft = b - 1
	Fn4565(m, d)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fM
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 32
	m.StepsLeft = b - 1
	aa = Fn4445(m, c+128, 0, 8607125, c+80)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	lp = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cf != 0 {
		goto cH
	}
	ch = aa
cI:
	m.StepsLeft = b - 1
	lr = Fn5011(m, l2, ch, 0)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l2)))
	lt = *(*int32)(unsafe.Add(a, uint32(fY)+12))
	fZ = ch
	f0 = fY
	f1 = lt
cJ:
	if aa != 0 {
		goto cK
	}
cL:
	lu = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lu)+12)) = fZ
	lv = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4930(m, lv)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	if w != 0 {
		goto cM
	}
	if u < 0 {
		goto cN
	}
	l3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(l3)
	ad = u
	ge = fN
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = ge - 1
	gf = 10
	gg = base.I32_div_u_s(ad, gf)
	l4 = ad - gg*gf | 48
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(l4)
	if 9 < uint32(ad) {
		ad = gg
		ge = cv
		goto cO
	}
	cw = cv
cP:
	ae = fN - cw
	cx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cx != 0 {
		goto cQ
	}
	cz = ae
cR:
	m.StepsLeft = b - 1
	l6 = Fn5011(m, l2, cz, 0)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l2)))
	l8 = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	gj = cz
	gk = gi
	gl = l8
cS:
	if ae != 0 {
		goto cT
	}
cU:
	l9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l9)+12)) = gj
i:
	cA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cA == 0 {
		goto cV
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	cB = gm + 4
	ma = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cB) < uint32(ma) {
		gp = cA
		gq = cB
		gr = gm
		goto cW
	}
	cC = cB
cX:
	m.StepsLeft = b - 1
	mb = Fn5011(m, l2, cC, 0)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l2)))
	md = *(*int32)(unsafe.Add(a, uint32(gn)+12))
	gp = gn
	gq = cC
	gr = md
cW:
	*(*int32)(unsafe.Add(a, uint32(gp+gr)+16)) = 540949792
	me = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(me)+12)) = gq
	m.StepsLeft = b - 1
	mf = Fn1907(m, Z, fM, l2)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cD == 0 {
		goto cY
	}
	mh = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cE = mh + 1
	mi = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cE) < uint32(mi) {
		cG = cE
		gs = cD
		goto cZ
	}
	cF = cE
c0:
	m.StepsLeft = b - 1
	mj = Fn5011(m, l2, cF, 0)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	ml = *(*int32)(unsafe.Add(a, uint32(l2)))
	cG = cF
	gs = ml
cZ:
	mm = 44
	*(*uint8)(unsafe.Add(a, uint32(cG+gs+15))) = uint8(mm)
	mn = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(mn)+12)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cH == 0 {
		goto c1
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	cI = mo + 1
	mp = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cI) < uint32(mp) {
		cK = cI
		gt = cH
		goto c2
	}
	cJ = cI
c3:
	m.StepsLeft = b - 1
	mq = Fn5011(m, l2, cJ, 0)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	ms = *(*int32)(unsafe.Add(a, uint32(l2)))
	cK = cJ
	gt = ms
c2:
	mt = 10
	*(*uint8)(unsafe.Add(a, uint32(cK+gt+15))) = uint8(mt)
	mu = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(mu)+12)) = cK
	if c+104 == Z {
		goto c4
	}
c5:
	if mf != -1 {
		goto h
	}
	if f != 0 {
		goto c6
	}
	mx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = mx & -33
c7:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if my&64 != 0 {
		goto e
	}
	mz = *(*int32)(unsafe.Add(a, uint32(d)))
	gu = mz - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = gu
	if gu != 0 {
		goto e
	}
	goto q
cg:
	k6 = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if k7 == 0 {
		goto h
	}
	goto ch
ci:
	base.MemoryCopy(m, fU, fT, x)
	goto cj
ck:
	lk = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = lk & -65
	goto cl
cH:
	fX = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	cg = fX + aa
	lq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cg) < uint32(lq) {
		fZ = cg
		f0 = cf
		f1 = fX
		goto cJ
	}
	ch = cg
	goto cI
cK:
	base.MemoryCopy(m, f0+f1+16, lp, aa)
	goto cL
cM:
	m.StepsLeft = b - 1
	lx = Fn4767(m, w, c+128, c+124, c+120)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c)+124))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	o = Fn1639(m, lz, lA, 8614318, 2)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ci == 0 {
		goto c8
	}
	lC = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	cj = lC + 1
	lD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cj) < uint32(lD) {
		cl = cj
		f2 = ci
		goto c9
	}
	ck = cj
da:
	m.StepsLeft = b - 1
	lE = Fn5011(m, l2, ck, 0)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l2)))
	cl = ck
	f2 = lG
c9:
	lH = 39
	*(*uint8)(unsafe.Add(a, uint32(cl+f2+15))) = uint8(lH)
	lI = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lI)+12)) = cl
	ab = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cm != 0 {
		goto db
	}
	co = ab
dc:
	m.StepsLeft = b - 1
	lK = Fn5011(m, l2, co, 0)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	lM = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	f5 = co
	f6 = f4
	f7 = lM
dd:
	if ab != 0 {
		goto de
	}
df:
	lN = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lN)+12)) = f5
	cp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cp == 0 {
		goto dg
	}
	lO = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cq = lO + 1
	lP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cq) < uint32(lP) {
		cs = cq
		f9 = cp
		goto dh
	}
	cr = cq
di:
	m.StepsLeft = b - 1
	lQ = Fn5011(m, l2, cr, 0)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(l2)))
	cs = cr
	f9 = lS
dh:
	lT = 39
	*(*uint8)(unsafe.Add(a, uint32(cs+f9+15))) = uint8(lT)
	lU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lU)+12)) = cs
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if lV&64 != 0 {
		goto i
	}
	lW = *(*int32)(unsafe.Add(a, uint32(o)))
	ga = lW - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ga
	if ga != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, o)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	goto i
c8:
	ck = 1
	goto da
db:
	f3 = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = f3 + ab
	lJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cn) < uint32(lJ) {
		f5 = cn
		f6 = cm
		f7 = f3
		goto dd
	}
	co = cn
	goto dc
de:
	f8 = 16
	base.MemoryCopy(m, f6+f7+f8, o+f8, ab)
	goto df
dg:
	cr = 1
	goto di
cN:
	gb = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(gb)
	ac = gb - u
	ct = c + 158
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = 10
	gd = base.I32_div_u_s(ac, gc)
	lY = ac - gd*gc | 48
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(lY)
	cu = ct - 1
	if 9 < uint32(ac) {
		ac = gd
		ct = cu
		goto dj
	}
	lZ = 45
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(lZ)
	cw = cu
	goto cP
cQ:
	gh = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = gh + ae
	l5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cy) < uint32(l5) {
		gj = cy
		gk = cx
		gl = gh
		goto cS
	}
	cz = cy
	goto cR
cT:
	base.MemoryCopy(m, gk+gl+16, cw, ae)
	goto cU
cV:
	cC = 4
	goto cX
cY:
	cF = 1
	goto c0
c1:
	cJ = 1
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn4647(m, Z)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	goto c5
c6:
	mw = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = mw & -65
	goto c7
B:
	cN = 4
	goto D
E:
	mK = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = mK & -65
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1 - 1
	m.StepsLeft = b - 1
	af = Fn4445(m, c+128, 0, 8607125, c - -64)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	mN = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cO != 0 {
		goto dk
	}
	cQ = af
dl:
	m.StepsLeft = b - 1
	mP = Fn5011(m, l2, cQ, 0)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l2)))
	mR = *(*int32)(unsafe.Add(a, uint32(gC)+12))
	gD = cQ
	gE = gC
	gF = mR
dm:
	if af != 0 {
		goto dn
	}
do:
	mS = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(mS)+12)) = gD
	mT = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4930(m, mT)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	goto H
dk:
	gB = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cP = gB + af
	mO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cP) < uint32(mO) {
		gD = cP
		gE = cO
		gF = gB
		goto dm
	}
	cQ = cP
	goto dl
dn:
	base.MemoryCopy(m, gE+gF+16, mN, af)
	goto do
I:
	cS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cS == 0 {
		goto dp
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	cT = mW + 1
	mX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cT) < uint32(mX) {
		cV = cT
		gG = cS
		goto dq
	}
	cU = cT
dr:
	m.StepsLeft = b - 1
	mY = Fn5011(m, l2, cU, 0)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cV = cU
	gG = m0
dq:
	m1 = 41
	*(*uint8)(unsafe.Add(a, uint32(cV+gG+15))) = uint8(m1)
	m2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(m2)+12)) = cV
	e = cR
	goto b
dp:
	cU = 1
	goto dr
J:
	cY = 2
	goto L
}
func Fn2093(m *base.Module, l0 int32, l1 int32) int32 {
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
	MB = Fn2094(m, y, I, C-B)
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8515122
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
	Du = Fn2087(m, oc, oc, oc)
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8428092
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
	LH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[13])))
	mZ = BR
	m0 = BS
	BW = int32(uint32(BT) >> (uint(bD) % 32))
	m1 = LF
	BX = BU - bD
	g6 = BV
	BY = LG
	BZ = LH + bD
co:
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[13]))) = BZ + g6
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
	Lz = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[13]))) = Lz + cf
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
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[14]))) = Br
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
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[13]))) = 0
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
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[13]))) = A1 + gZ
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8515145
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
	it = ir<<1 + 9405488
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
	Gj = Fn2087(m, Gi, i+12, 2)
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
	Ge = Fn2087(m, Gd, i+12, 2)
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
	F8 = Fn2087(m, F7, i+12, 4)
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
	F0 = Fn2087(m, FZ, i+12, 2)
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8532381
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
	pd = Fn2087(m, fr, fr, fr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = pd
	FO = 35615
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(FO)
	m.StepsLeft = b - 1
	FP = Fn2087(m, pd, i+12, 2)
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8515099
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8571611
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8571611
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8422770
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8546983
	ie = 16209
	goto as
eu:
	ie = 16196
	goto as
et:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 21474836489
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 9403312
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 9405360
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8445181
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8443795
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
	GM = Fn2087(m, iF, cr, aW)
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
	jb = cs<<1 + 9405488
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
	de = jd<<1 + 9405488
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
	fT = 9403184
	fU = 9403248
	fV = 1
	fW = bc
	goto v
dF:
	if 9 < uint32(bJ) {
		al = 1
		goto d
	}
	dh = 257
	fT = 9403056
	fU = 9403120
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8422745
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8428092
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8514975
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
	gh = 9403184
	gi = 9403248
	gj = 1
	gk = be
	goto C
gH:
	if 9 < uint32(bN) {
		am = 1
		goto e
	}
	dt = 257
	gh = 9403056
	gi = 9403120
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8422717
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
	gx = 9403184
	gy = 9403248
	gz = 1
	gA = bf
	goto E
hm:
	if 9 < uint32(bP) {
		an = 1
		goto f
	}
	dx = 257
	gx = 9403056
	gy = 9403120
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8422795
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
	lE = 8564295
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
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[13]))) = -1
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
	Ks = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[15])))
	if Ks == 0 {
		goto aN
	}
	lB = bX
	lC = cM
	lD = cN
	lE = 8515492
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
	lE = 8564323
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
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[13]))) = -1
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
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 8564295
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
	LD = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[13])))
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
	*(*int32)(unsafe.Add(a, uint32(dH)+24)) = 8564323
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
	LK = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[13]))) = LK + ch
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
	LN = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[15])))
	if LN != 0 {
		*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 16209
		*(*int32)(unsafe.Add(a, uint32(dM)+24)) = 8515492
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
	Ma = Fn2087(m, L8, dP, ci)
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
	Mh = Fn2087(m, Mg, cj, cS)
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
	Mn = Fn2087(m, Mm, ck, cU)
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8520486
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
	ML = Fn2087(m, oo, cW, ba)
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
func Fn2762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, rf, c, rg, aH, dc, hI, rh, bK, ri, bL, dd, de, hJ, rj, df int32
	var rk, hK, hL, hM, rl, dg, hN, rm, rn, d, ro, dh, hO, hP, hQ, di int32
	var dj, dk, dl, rp, rq, hR, hS, dm, hT, rr, hU, hV, hW, hX, dn, do int32
	var dp, dq, rs, rt, hY, hZ, dr, ru, h0, h1, rv, rw, h2, rx, ry, rz int32
	var bM, rA, ai, rB, rC, rD, rE, h3, rF, rG, rH, h4, rI, h5, rJ, ds int32
	var h6, h7, rK, rL, h8, rM, rN, rO, dt, rP, rQ, aI, h9, rR, ia, ib int32
	var du, dv, dw, dx, rS, rT, ic, id, dy, ie, rU, bN, rV, C, rW, ig int32
	var ih, rX, rY, ii, rZ, r0, r1, bO, r2, N, r3, r4, dz, r5, ij, ik int32
	var il, r6, t, aJ, aK, im, in, r7, io, ip, iq, r8, ir, r9, sa, is int32
	var sb, it, sc, dA, dB, dC, dD, D, bP, bQ, bR, sd, iu, iv, se, sf int32
	var iw, sg, sh, si, aL, ix, iy, iz, iA, iB, sj, sk, sl, iC, sm, iD int32
	var O, iE, bS, j, aj, sn, iF, iG, E, so, sp, sq, iH, sr, bT, ss int32
	var st, iI, su, iJ, sv, iK, sw, sx, sy, iL, iM, iN, sz, sA, iO, sB int32
	var sC, sD, iP, bU, sE, sF, iQ, iR, sG, iS, iT, sH, sI, dE, dF, iU int32
	var dG, sJ, dH, sK, sL, iV, sM, iW, iX, bV, iY, iZ, dI, bW, sN, sO int32
	var sP, i0, sQ, i1, i2, i3, i4, bX, sR, sS, sT, sU, i5, sV, dJ, sW int32
	var i6, dK, i7, bY, i8, i9, sX, ja, jb, bZ, jc, aM, sY, sZ, s0, jd int32
	var s1, je, jf, jg, dL, s2, s3, s4, jh, s5, ji, dM, jj, s6, jk, jl int32
	var s7, s8, jm, s9, ta, tb, aN, tc, dN, td, te, tf, dO, b0, tg, th int32
	var ti, tj, jn, tk, tl, tm, dP, jo, dQ, tn, dR, to, tp, jp, tq, jq int32
	var jr, dS, tr, js, ts, tt, jt, tu, ju, tv, jv, tw, dT, tx, ty, tz int32
	var jw, aO, P, tA, tB, jx, tC, tD, tE, jy, jz, tF, jA, tG, tH, tI int32
	var tJ, jB, tK, tL, tM, jC, tN, f, jD, jE, jF, jG, tO, tP, u, jH int32
	var tQ, tR, aP, tS, jI, jJ, tT, tU, jK, tV, tW, tX, aQ, tY, tZ, t0 int32
	var t1, v, jL, jM, t2, t3, jN, t4, t5, t6, b1, t7, b2, ak, dU, dV int32
	var jO, jP, jQ, dW, jR, jS, t8, dX, jT, dY, t9, dZ, ua, ub, jU, uc int32
	var d0, jV, jW, jX, jY, b3, ud, ue, uf, ug, jZ, uh, X, d1, j0, d2 int32
	var ui, d3, uj, uk, j1, ul, j2, j3, j4, d4, Y, b4, d5, b5, um, un int32
	var uo, j5, up, j6, j7, d6, b6, b7, uq, ur, us, j8, ut, j9, ka, kb int32
	var b8, uu, uv, uw, ux, kc, uy, b9, d7, uz, al, uA, uB, uC, uD, kd int32
	var uE, ke, kf, d8, ca, uF, uG, uH, kg, uI, kh, ki, kj, cb, kk, kl int32
	var km, kn, uJ, uK, ko, uL, uM, uN, aR, aS, kp, d9, uO, ea, uP, uQ int32
	var kq, uR, kr, ks, kt, ku, uS, uT, uU, uV, uW, uX, eb, kv, ec, uY int32
	var ed, uZ, u0, kw, u1, kx, ky, kz, u2, u3, ee, kA, ef, u4, eg, u5 int32
	var u6, kB, u7, eh, kC, kD, ei, kE, u8, kF, kG, u9, va, kH, vb, vc int32
	var vd, aT, kI, ve, ej, vf, vg, vh, cc, ek, Q, vi, kJ, cd, kK, el int32
	var vj, em, vk, vl, kL, vm, ce, kM, kN, kO, kP, en, vn, vo, vp, kQ int32
	var vq, kR, kS, vr, kT, kU, eo, vs, kV, cf, vt, aU, vu, vv, kW, vw int32
	var kX, vx, vy, vz, i, kY, kZ, ep, o, vA, vB, am, aV, vC, k0, vD int32
	var k1, vE, an, aW, vF, k2, vG, eq, q, e, aX, vH, vI, k3, k4, w int32
	var vJ, vK, er, es, k5, aY, et, aZ, k6, vL, ao, vM, cg, eu, vN, vO int32
	var k7, k8, x, vP, vQ, ev, ew, k9, a0, ex, a1, la, vR, ap, vS, ch int32
	var ey, vT, vU, lb, lc, y, vV, vW, ez, eA, ld, a2, eB, a3, le, vX int32
	var aq, vY, ci, eC, vZ, v0, lf, lg, z, v1, v2, eD, eE, lh, a4, eF int32
	var a5, li, v3, ar, v4, cj, eG, v5, v6, lj, lk, A, v7, v8, eH, eI int32
	var ll, a6, eJ, a7, lm, v9, as, wa, ck, eK, wb, wc, wd, we, F, ln int32
	var at, lo, wf, wg, eL, lp, au, lq, wh, wi, lr, eM, ls, av, lt, wj int32
	var wk, lu, eN, lv, aw, lw, wl, wm, lx, eO, ly, ax, lz, wn, wo, lA int32
	var eP, lB, ay, lC, wp, wq, lD, eQ, lE, az, lF, wr, ws, lG, R, aA int32
	var wt, lH, a8, cl, lI, lJ, cm, eR, eS, lK, eT, eU, lL, lM, lN, lO int32
	var wu, wv, lP, eV, eW, lQ, ww, wx, wy, r, G, B, wz, wA, lR, wB int32
	var lS, Z, aa, wC, wD, eX, wE, cn, eY, lT, eZ, wF, e0, wG, wH, lU int32
	var wI, lV, lW, lX, lY, wJ, wK, e1, wL, e2, wM, e3, wN, wO, wP, lZ int32
	var e4, wQ, l8, l9, e5, wR, co, e6, ma, e7, wS, e8, wT, wU, mb, wV int32
	var mc, md, me, mf, wW, wX, mg, e9, wY, fa, s, H, wZ, w0, w1, a9 int32
	var w2, w3, ab, w4, mh, mi, mj, mk, w5, w6, w7, fb, fc, fd, w8, cp int32
	var w9, ba, xa, fe, ml, ff, mm, fg, xb, xc, mn, xd, xe, cq, mo, mp int32
	var cr, fh, fi, bb, xf, xg, mq, xh, mr, ms, mt, mu, fj, xi, xj, xk int32
	var mv, xl, mw, mx, xm, xn, xo, bc, xp, xq, my, xr, S, p, xs, fk int32
	var mz, fl, xt, fm, xu, xv, mA, xw, mB, mC, mD, mE, xx, xy, xz, xA int32
	var xB, fn, mF, fo, xC, fp, xD, xE, mG, xF, mH, mI, mJ, xG, xH, fq int32
	var mK, fr, xI, fs, xJ, xK, mL, xL, cs, mM, mN, mO, xM, xN, mP, mQ int32
	var ft, ct, xO, xP, xQ, mR, xR, mS, mT, mU, bd, cu, cv, xS, xT, xU int32
	var xV, mV, xW, fu, xX, mW, cw, fv, mX, mY, mZ, xY, m0, m1, cx, m2 int32
	var fw, xZ, x0, x1, m3, x2, m4, m5, m6, be, m7, fx, x3, x4, x5, m8 int32
	var x6, m9, na, x7, x8, fy, nb, fz, x9, fA, ya, yb, nc, yc, fB, nd int32
	var ne, fC, yd, nf, ng, ye, yf, nh, yg, yh, yi, cy, yj, ni, fD, yk int32
	var fE, nj, fF, yl, fG, ym, yn, nk, yo, fH, nl, nm, nn, yp, yq, fI int32
	var no, fJ, yr, fK, ys, yt, np, yu, nq, nr, ns, yv, yw, nt, fL, nu int32
	var nv, yx, yy, nw, yz, yA, yB, bf, yC, yD, yE, fM, nx, fN, yF, fO int32
	var yG, yH, ny, yI, nz, nA, bg, nB, nC, yJ, yK, cz, fP, nD, nE, nF int32
	var yL, nG, nH, cA, nI, bh, yM, yN, yO, nJ, yP, nK, nL, nM, fQ, yQ int32
	var yR, yS, nN, yT, nO, nP, yU, nQ, yV, cB, nR, cC, nS, fR, yW, fS int32
	var yX, yY, nT, yZ, cD, nU, nV, nW, fT, y0, y1, y2, nX, y3, nY, nZ int32
	var y4, y5, y6, fU, n0, n1, n2, y7, y8, n3, y9, za, zb, aB, zc, zd int32
	var ze, n4, cE, n5, fV, zf, fW, zg, zh, n6, zi, n7, n8, bi, n9, oa int32
	var zj, zk, cF, fX, ob, oc, od, zl, oe, of, cG, og, bj, zm, zn, zo int32
	var oh, zp, oi, oj, ok, fY, zq, zr, zs, ol, zt, om, on, zu, oo, bk int32
	var op, fZ, zv, f0, zw, zx, oq, zy, or, os, f1, ot, zz, zA, cH, ou int32
	var f2, zB, f3, zC, zD, ov, zE, ow, cI, ox, zF, oy, oz, f4, cJ, zG int32
	var zH, zI, oA, zJ, oB, oC, oD, f5, oE, f6, zK, f7, zL, zM, oF, zN int32
	var oG, oH, oI, zO, cK, oJ, zP, zQ, zR, zS, zT, I, zU, zV, oK, zW int32
	var zX, f8, zY, f9, cL, ga, oL, oM, oN, zZ, oO, oP, oQ, oR, oS, gb int32
	var oT, oU, oV, oW, z0, oX, gc, oY, cM, oZ, o0, z1, z2, o1, z3, z4 int32
	var z5, gd, z6, z7, ge, gf, z8, z9, o2, Aa, Ab, o3, o4, o5, gg, bl int32
	var gh, bm, gi, o6, Ac, Ad, gj, o7, o8, o9, gk, gl, Ae, Af, Ag, Ah int32
	var gm, gn, cN, gp, pa, pb, pc, Ai, pd, pe, pf, pg, ph, gq, pi, pj int32
	var pk, pl, Aj, pm, gr, pn, bn, po, cO, Ak, pp, gs, Al, Am, pq, An int32
	var Ao, pr, Ap, gt, gu, bo, cP, ps, Aq, gv, Ar, pt, gw, As, At, Au int32
	var Av, T, bp, Aw, pu, Ax, Ay, Az, AA, bq, AB, AC, AD, pv, k, AE int32
	var gx, AF, AG, AH, pw, AI, AJ, AK, AL, AM, px, AN, ac, cQ, br, py int32
	var cR, AO, cS, gy, pz, gz, AP, gA, AQ, AR, pA, AS, pB, pC, pD, AT int32
	var J, AU, pE, AV, AW, AX, AY, AZ, pF, pG, A0, cT, A1, A2, A3, pH int32
	var A4, l, pI, pJ, pK, gB, bs, gC, bt, gD, pL, A5, A6, gE, pM, pN int32
	var pO, gF, gG, A7, A8, A9, pP, pQ, gH, bu, gI, bv, gJ, pR, Ba, Bb int32
	var gK, pS, pT, pU, gL, gM, Bc, Bd, Be, pV, pW, gN, bw, gO, bx, gP int32
	var pX, Bf, Bg, gQ, pY, pZ, p0, gR, gS, Bh, Bi, Bj, p1, p2, gT, by int32
	var gU, bz, gV, p3, Bk, Bl, gW, p4, p5, p6, gX, gY, Bm, Bn, Bo, Bp int32
	var p7, bA, Bq, gZ, p8, Br, Bs, Bt, Bu, Bv, Bw, g0, Bx, By, Bz, p9 int32
	var BA, BB, BC, BD, BE, qa, BF, cU, cV, cW, BG, BH, BI, qb, BJ, BK int32
	var BL, BM, BN, g1, U, BO, K, BP, BQ, BR, g2, g3, aC, BS, qc, qd int32
	var qe, g4, g5, g6, g7, BT, BU, qf, qg, g8, g9, ha, aD, BV, qh, qi int32
	var qj, hb, hc, hd, he, BW, BX, qk, ql, hf, qm, hg, qn, qo, qp, L int32
	var BY, bB, qq, qr, hh, bC, hi, bD, hj, qs, BZ, B0, hk, qt, qu, qv int32
	var hl, hm, B1, B2, B3, qw, qx, hn, bE, ho, bF, hp, qy, B4, B5, hq int32
	var qz, qA, qB, hr, hs, B6, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg int32
	var Ch, Ci, qC, ht, qD, Cj, Ck, Cl, Cm, hu, hv, Cn, Co, qE, Cp, Cq int32
	var qF, Cr, V, g, ad, ae, af, bG, Cs, Ct, qG, Cu, bH, Cv, Cw, qH int32
	var Cx, Cy, qI, Cz, CA, hw, CB, qJ, CC, qK, qL, CD, qM, qN, CE, CF int32
	var cX, CG, CH, CI, CJ, bI, hx, qO, qP, qQ, hy, cY, qR, qS, hz, cZ int32
	var qT, qU, qV, hA, c0, qW, W, ag, bJ, ah, CK, c1, c2, hB, hC, qX int32
	var hD, qY, qZ, hE, c3, c4, c5, aE, aF, aG, c6, c7, q0, q1, hF, q2 int32
	var q3, q4, c8, c9, CL, CM, q5, CN, q6, q7, da, CO, CP, hG, q8, CQ int32
	var CR, CS, hH, q9, CT, n int32
	var ra, CU, CV, rb, rc, CW, rd, CX, CY, CZ, C0, C1, C2, C3, C4, C5 int64
	var C6, C7 int64
	var C8, C9, db, Da, Db, re float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sp, sK, sO, sS, sZ, s3, tl, to, ty, tL, ua, ue, uj, un, ur, uv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = uB, uG, uP, uZ, u5, vk, vo, wG, wN, wT, xb, xf, xj, xu, xD, xJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xP, xT, x0, x4, ya, ym, ys, yG, yN, yR, yX, y1, zg, zn, zr, zw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zC, zH, zL, zP, Az, AL, AQ, AV, A2, Br, Bt, Bv, BA, BD, BJ, Cp
	_, _ = CH, CM
	h = 0
	ra = 0
	rf = m.G0
	c = rf - 1440
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+1416)) = ra
	*(*int32)(unsafe.Add(a, uint32(c)+1260)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+1264)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+1232)) = ra
	if l5 <= h {
		goto bo
	}
	aH = 0
	if l4 == aH {
		bK = aH
		goto t
	}
	m.StepsLeft = b - 1
	dc = Fn3164(m, l4, 8478602, 8436357)
	a = m.M
	b = m.StepsLeft
	if dc == 0 {
		bK = aH
		goto t
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+8)))
	if hI == 1 {
		bK = aH
		goto t
	}
	if hI != 6 {
		bL = aH
		goto bp
	}
	rh = *(*int32)(unsafe.Add(a, uint32(dc)))
	bK = rh
t:
	m.StepsLeft = b - 1
	ri = Fn2669(m, bK)
	a = m.M
	b = m.StepsLeft
	bL = ri
bp:
	if bL == 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	rn = Fn10596(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn2671(m, bL, l1, rn)
	a = m.M
	b = m.StepsLeft
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	if d == 0 {
		n = h
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	hO = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	if hO == 4 {
		goto br
	}
	hU = dh
	hV = hO
bs:
	if hV == 5 {
		goto bt
	}
bu:
	if l4 == 0 {
		goto u
	}
	ru = *(*int32)(unsafe.Add(a, uint32(l0)))
	h0 = *(*int32)(unsafe.Add(a, uint32(ru)+20))
	h1 = 8389270
	rv = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	rw = Fn10596(m, h0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h2 = Fn4501(m, rv, h0, rw)
	a = m.M
	b = m.StepsLeft
	if h2 == 0 {
		goto bv
	}
	rx = *(*int32)(unsafe.Add(a, uint32(h2)))
	m.StepsLeft = b - 1
	ry = Fn10596(m, h1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rz = Fn4501(m, rx, h1, ry)
	a = m.M
	b = m.StepsLeft
	bM = rz
bw:
	if bM == 0 {
		goto u
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+8)))
	if rA != 6 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(bM)))
	rB = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if rB != 0 {
		goto bx
	}
u:
	m.StepsLeft = b - 1
	Fn2672(m, d)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rD = Fn3160(m, l1, l2, 8, 0, l4)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	n = rD
b:
	m.G0 = c + 1440
	m.StepsLeft = b
	return n
bo:
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 65, 8523825, 0)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg == 0 {
		n = h
		goto b
	}
a:
	m.StepsLeft = b
	return 0
bq:
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[16]))
	if de == dd {
		dg = dd
		goto S
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(de)+12))
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	if rj == 1 {
		hM = hJ
		goto T
	}
	m.StepsLeft = b - 1
	df = Fn3189(m, de)
	a = m.M
	b = m.StepsLeft
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	switch rk - 1 {
	case 0:
		hM = df
		goto T
	case 1:
		goto by
	default:
		dg = dd
	}
S:
	hN = dg
bz:
	*(*int32)(unsafe.Add(a, uint32(c))) = hN
	m.StepsLeft = b - 1
	Fn4474(m, 8485265, c)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	n = h
	goto b
T:
	rl = *(*int32)(unsafe.Add(a, uint32(hM)+8))
	dg = rl + 16
	goto S
by:
	hK = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if hK != 0 {
		goto bA
	}
	hL = 8496529
bB:
	hN = hL
	goto bz
bA:
	hL = hK + 16
	goto bB
l:
	iL = 0
	if bS&base.B2i32(E != iL)&aj == iL {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1392)) = 0
	if j != 0 {
		goto bD
	}
bE:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+1424)) = bU
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+4)))
	if sE&64 != 0 {
		goto bF
	}
	sF = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = sF + 1
	iQ = 262
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+1432)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if iR != 0 {
		goto bH
	}
	iS = 0
bI:
	iT = c + 1424
	m.StepsLeft = b - 1
	Fn3165(m, iS, 8508648, 8552416, iT)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, iT)
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	dE = 1
bJ:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if dF == 0 {
		goto bK
	}
	iU = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	dG = iU + 8
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(dG) < uint32(sJ) {
		iW = dF
		iX = iU
		bV = dG
		goto bL
	}
	dH = dG
bM:
	m.StepsLeft = b - 1
	sK = Fn5011(m, c+1392, dH, 0)
	a = m.M
	b = m.StepsLeft
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	sM = *(*int32)(unsafe.Add(a, uint32(iV)+12))
	iW = iV
	iX = sM
	bV = dH
bL:
	*(*int64)(unsafe.Add(a, uint32(iW+iX)+16)) = 2329560872202948419
	iY = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(iY)+12)) = bV
	iZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(iZ)+12))
	bW = dI + bV
	sN = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(sN) <= uint32(bW) {
		goto bN
	}
	i1 = bV
	i2 = iY
bO:
	if dI != 0 {
		goto bP
	}
bQ:
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(i4)+12)) = bW
	bX = bW + 1
	sR = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(sR) <= uint32(bX) {
		goto bR
	}
	i5 = i4
bS:
	sV = 58
	*(*uint8)(unsafe.Add(a, uint32(i5+bX+15))) = uint8(sV)
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = bX
	sW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+239)) = uint8(i6)
	dK = c + 208
	i7 = i6
	bY = sW
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = 10
	i9 = base.I32_div_u_s(bY, i8)
	sX = bY - i9*i8 | 48
	*(*uint8)(unsafe.Add(a, uint32(dK+30))) = uint8(sX)
	ja = 1
	jb = dK - ja
	bZ = i7 + ja
	if 9 < uint32(bY) {
		dK = jb
		i7 = bZ
		bY = i9
		goto bT
	}
	jc = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	aM = jc + bZ
	sY = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(sY) <= uint32(aM) {
		goto bU
	}
	je = jc
	jf = dJ
bV:
	if bZ != 0 {
		goto bW
	}
bX:
	jg = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(jg)+12)) = aM
	dL = aM + 11
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(s2) <= uint32(dL) {
		goto bY
	}
	ji = aM
	dM = jg
bZ:
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = dL
	jj = ji + dM
	s6 = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(jj)+23)) = s6
	CW = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(jj)+16)) = CW
	if j == 0 {
		goto f
	}
	jk = 8478602
	jl = 8474526
	s7 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	s8 = Fn10596(m, jk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jm = Fn4501(m, s7, jk, s8)
	a = m.M
	b = m.StepsLeft
	if jm == 0 {
		goto b0
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(jm)))
	m.StepsLeft = b - 1
	ta = Fn10596(m, jl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	tb = Fn4501(m, s9, jl, ta)
	a = m.M
	b = m.StepsLeft
	aN = tb
b1:
	if aN == 0 {
		goto f
	}
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+8)))
	switch tc - 6 {
	case 0:
		goto b2
	case 1:
		goto b3
	default:
	}
f:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if dP == 0 {
		goto b4
	}
	jo = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	dQ = jo + 2
	tn = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(dQ) < uint32(tn) {
		jq = dP
		jr = jo
		dS = dQ
		goto b5
	}
	dR = dQ
b6:
	m.StepsLeft = b - 1
	to = Fn5011(m, c+1392, dR, 0)
	a = m.M
	b = m.StepsLeft
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	tq = *(*int32)(unsafe.Add(a, uint32(jp)+12))
	jq = jp
	jr = tq
	dS = dR
b5:
	tr = 2573
	*(*uint16)(unsafe.Add(a, uint32(jq+jr)+16)) = uint16(tr)
	js = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(js)+12)) = dS
	m.StepsLeft = b - 1
	ts = Fn3130(m, E, js+16, dS)
	a = m.M
	b = m.StepsLeft
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	tu = *(*int32)(unsafe.Add(a, uint32(jt)+12))
	if ts == tu {
		goto b7
	}
	if dE != 0 {
		goto b8
	}
b9:
	dT = 0
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 60, 8389231, dT)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ty = Fn3120(m, E, 3)
	a = m.M
	b = m.StepsLeft
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if jw == 0 {
		f = dT
		goto v
	}
	aO = jw
	P = dT
ca:
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	if tA&64 != 0 {
		goto U
	}
	tB = *(*int32)(unsafe.Add(a, uint32(aO)))
	jx = tB - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jx
	if jx != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn4930(m, aO)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
U:
	*(*int64)(unsafe.Add(a, uint32(c)+1392)) = 0
	if P == 0 {
		goto cb
	}
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	tD = Fn3135(m, P, c+208, 1023, 0)
	a = m.M
	b = m.StepsLeft
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	if tD == 0 {
		goto W
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	switch jy - 10 {
	case 0, 3:
		goto W
	case 1, 2:
		goto V
	default:
	}
	if jy != 0 {
		goto V
	}
W:
	jz = *(*int32)(unsafe.Add(a, uint32(P)+100))
	if jz != 0 {
		goto cc
	}
	jA = 0
cd:
	m.StepsLeft = b - 1
	tG = Fn815(m, P, 57, 0)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	if tG < 0 {
		goto X
	}
	m.StepsLeft = b - 1
	tI = Fn816(m, P, 1)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	if tI < 0 {
		goto X
	}
	jC = P
ce:
	if dE != 0 {
		goto cf
	}
cg:
	f = jC
v:
	jD = 1
	jE = l6 & jD
	rd = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1400)) = rd
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1408)) = jF
	*(*int64)(unsafe.Add(a, uint32(c)+1392)) = rd
	*(*uint8)(unsafe.Add(a, uint32(c)+1401)) = uint8(jD)
	if f == jF {
		goto ch
	}
	if l3&32 != 0 {
		goto ci
	}
	u = h
cj:
	jH = *(*int32)(unsafe.Add(a, uint32(f)+84))
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = jH & -13
	m.StepsLeft = b - 1
	Fn3161(m, f, l4)
	a = m.M
	b = m.StepsLeft
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	if j == 0 {
		X = l5
		goto g
	}
	tR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if tR != 0 {
		goto ck
	}
cl:
	if jE == 0 {
		v = l5
		goto w
	}
	jI = 8478602
	jJ = 8434577
	tT = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	tU = Fn10596(m, jI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jK = Fn4501(m, tT, jI, tU)
	a = m.M
	b = m.StepsLeft
	if jK == 0 {
		goto cm
	}
	tV = *(*int32)(unsafe.Add(a, uint32(jK)))
	m.StepsLeft = b - 1
	tW = Fn10596(m, jJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	tX = Fn4501(m, tV, jJ, tW)
	a = m.M
	b = m.StepsLeft
	aQ = tX
cn:
	if aQ == 0 {
		v = l5
		goto w
	}
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+8)))
	if tY == 4 {
		goto co
	}
	m.StepsLeft = b - 1
	t0 = Fn4660(m, aQ, 0)
	a = m.M
	b = m.StepsLeft
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	v = t0
w:
	jL = 8478602
	jM = 8571824
	t2 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	t3 = Fn10596(m, jL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jN = Fn4501(m, t2, jL, t3)
	a = m.M
	b = m.StepsLeft
	if jN == 0 {
		goto cp
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(jN)))
	m.StepsLeft = b - 1
	t5 = Fn10596(m, jM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t6 = Fn4501(m, t4, jM, t5)
	a = m.M
	b = m.StepsLeft
	b1 = t6
cq:
	if b1 == 0 {
		X = v
		goto g
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+8)))
	if t7 != 6 {
		X = v
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ak = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if ak == 0 {
		X = v
		goto g
	}
	if l6&6 != 2 {
		goto x
	}
	switch ak - 3 {
	case 0:
		goto cr
	case 1:
		goto cs
	default:
		X = v
	}
g:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if d1 == 0 {
		goto ct
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	d2 = j0 + 4
	ui = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(d2) < uint32(ui) {
		j2 = d2
		j3 = d1
		j4 = j0
		goto cu
	}
	d3 = d2
cv:
	m.StepsLeft = b - 1
	uj = Fn5011(m, c+1232, d3, 0)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	ul = *(*int32)(unsafe.Add(a, uint32(j1)+12))
	j2 = d3
	j3 = j1
	j4 = ul
cu:
	*(*int32)(unsafe.Add(a, uint32(j3+j4)+16)) = 542393671
	d4 = X
	Y = j2
cw:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = Y
	if iE != 0 {
		goto cx
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if d6 == 0 {
		goto Y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	if b6 == 0 {
		goto Y
	}
	b7 = b6 + Y
	uq = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(uq) <= uint32(b7) {
		goto cy
	}
	j9 = Y
	ka = b4
cz:
	if b6 == 0 {
		b9 = b7
		goto Z
	}
	kb = 16
	base.MemoryCopy(m, j9+ka+kb, d6+kb, b6)
	b9 = b7
Z:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(d7)+12)) = b9
	uz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uz == 0 {
		kl = d7
		goto cA
	}
	al = b9 + 1
	uA = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(uA) <= uint32(al) {
		goto cB
	}
	kd = d7
cC:
	uE = 63
	*(*uint8)(unsafe.Add(a, uint32(kd+al+15))) = uint8(uE)
	ke = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(ke)+12)) = al
	kf = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(kf)+12))
	ca = d8 + al
	uF = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(uF) <= uint32(ca) {
		goto cD
	}
	kh = al
	ki = ke
cE:
	if d8 == 0 {
		cb = ca
		goto y
	}
	kj = 16
	base.MemoryCopy(m, kh+ki+kj, kf+kj, d8)
	cb = ca
y:
	kk = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(kk)+12)) = cb
	kl = kk
cA:
	if j == 0 {
		ee = kl
		goto aa
	}
	km = 8478602
	kn = 8494663
	uJ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	uK = Fn10596(m, km)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ko = Fn4501(m, uJ, km, uK)
	a = m.M
	b = m.StepsLeft
	if ko == 0 {
		goto cF
	}
	uL = *(*int32)(unsafe.Add(a, uint32(ko)))
	m.StepsLeft = b - 1
	uM = Fn10596(m, kn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uN = Fn4501(m, uL, kn, uM)
	a = m.M
	b = m.StepsLeft
	aR = uN
cG:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if aR != 0 {
		goto cH
	}
	if aS != 0 {
		ee = aS
		goto aa
	}
	eg = 11
cI:
	m.StepsLeft = b - 1
	u5 = Fn5011(m, c+1232, eg, 0)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	kB = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	u7 = *(*int32)(unsafe.Add(a, uint32(kB)+12))
	eh = kB
	kC = eg
	kD = u7
cJ:
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = kC
	ei = 0
	kE = eh + kD
	u8 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(kE)+23)) = u8
	CX = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(kE)+16)) = CX
	if j == ei {
		Z = ei
		aa = ei
		goto z
	}
cK:
	kF = 8478602
	kG = 8474526
	u9 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	va = Fn10596(m, kF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kH = Fn4501(m, u9, kF, va)
	a = m.M
	b = m.StepsLeft
	if kH == 0 {
		goto cL
	}
	vb = *(*int32)(unsafe.Add(a, uint32(kH)))
	m.StepsLeft = b - 1
	vc = Fn10596(m, kG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	vd = Fn4501(m, vb, kG, vc)
	a = m.M
	b = m.StepsLeft
	aT = vd
cM:
	if aT == 0 {
		goto A
	}
	kI = 0
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+8)))
	switch ve - 6 {
	case 0:
		goto cN
	case 1:
		goto cO
	default:
		Z = kI
		aa = kI
	}
z:
	wC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if wC == 0 {
		S = Z
		p = aa
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 0
	wD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	eX = Fn2766(m, wD)
	a = m.M
	b = m.StepsLeft
	wE = m.ExcPending
	if wE != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if eY != 0 {
		goto cP
	}
	e0 = cn
cQ:
	m.StepsLeft = b - 1
	wG = Fn5011(m, c+208, e0, 0)
	a = m.M
	b = m.StepsLeft
	wH = m.ExcPending
	if wH != 0 {
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(c)+208))
	wI = *(*int32)(unsafe.Add(a, uint32(lU)+12))
	lV = e0
	lW = lU
	lX = wI
cR:
	if cn != 0 {
		goto cS
	}
cT:
	wJ = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(wJ)+12)) = lV
	m.StepsLeft = b - 1
	Fn4930(m, eX)
	a = m.M
	b = m.StepsLeft
	wK = m.ExcPending
	if wK != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if e1 == 0 {
		goto cU
	}
	wL = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	e2 = wL + 1
	wM = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(e2) < uint32(wM) {
		lZ = e1
		e4 = e2
		goto cV
	}
	e3 = e2
cW:
	m.StepsLeft = b - 1
	wN = Fn5011(m, c+208, e3, 0)
	a = m.M
	b = m.StepsLeft
	wO = m.ExcPending
	if wO != 0 {
		goto a
	}
	wP = *(*int32)(unsafe.Add(a, uint32(c)+208))
	lZ = wP
	e4 = e3
cV:
	wQ = 58
	*(*uint8)(unsafe.Add(a, uint32(lZ+e4+15))) = uint8(wQ)
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(l8)+12)) = e4
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l9 != 0 {
		goto cX
	}
	e9 = l8
cY:
	wY = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	fa = 0
	*(*uint8)(unsafe.Add(a, uint32(e9+wY)+16)) = uint8(fa)
	s = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if s == fa {
		fd = fa
		goto ab
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+12))
	wZ = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(wZ) <= uint32(H) {
		goto cZ
	}
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if w0&64 != 0 {
		goto ac
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if w1 != 1 {
		goto ac
	}
	m.StepsLeft = b - 1
	a9 = Fn4983(m, s, 1, H, 24)
	a = m.M
	b = m.StepsLeft
	w2 = m.ExcPending
	if w2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = H
	w3 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = w3 & -513
	fb = a9
	fc = H
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = fc
	fd = fb
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 0
	cp = fd
c0:
	w9 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	m.StepsLeft = b - 1
	ba = Fn908(m, cp+16, w9)
	a = m.M
	b = m.StepsLeft
	xa = m.ExcPending
	if xa != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fe == 0 {
		goto c1
	}
	ml = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	ff = ml + 21
	mm = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(ff) < uint32(mm) {
		cq = fe
		mo = ml
		mp = mm
		cr = ff
		goto c2
	}
	fg = ff
c3:
	m.StepsLeft = b - 1
	xb = Fn5011(m, c+1232, fg, 0)
	a = m.M
	b = m.StepsLeft
	xc = m.ExcPending
	if xc != 0 {
		goto a
	}
	mn = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xd = *(*int32)(unsafe.Add(a, uint32(mn)+12))
	xe = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	cq = mn
	mo = xd
	mp = xe
	cr = fg
c2:
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = cr
	fh = cq + mo
	CY = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(fh)+29)) = CY
	CZ = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(fh)+24)) = CZ
	C0 = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(fh)+16)) = C0
	fi = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = fi + cr
	if uint32(mp) <= uint32(bb) {
		goto c4
	}
	mr = cq
	ms = cr
c5:
	if fi != 0 {
		goto c6
	}
c7:
	mu = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(mu)+12)) = bb
	fj = bb + 2
	xi = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(xi) <= uint32(fj) {
		goto c8
	}
	mw = mu
	mx = bb
c9:
	xm = 2573
	*(*uint16)(unsafe.Add(a, uint32(mw+mx)+16)) = uint16(xm)
	xn = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(xn)+12)) = fj
	if j == 0 {
		goto ae
	}
	xo = *(*int32)(unsafe.Add(a, uint32(l4)))
	if xo == 0 {
		goto ae
	}
	bc = 0
	m.StepsLeft = b - 1
	Fn3125(m, l4, 3, bc, bc, bc, bc, bc)
	a = m.M
	b = m.StepsLeft
	xp = m.ExcPending
	if xp != 0 {
		goto a
	}
ae:
	m.StepsLeft = b - 1
	Fn4930(m, cp)
	a = m.M
	b = m.StepsLeft
	xq = m.ExcPending
	if xq != 0 {
		goto a
	}
	my = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if my&64 != 0 {
		S = Z
		p = aa
		goto m
	}
	if my&128 != 0 {
		goto da
	}
	m.StepsLeft = b - 1
	Fn4930(m, ba)
	a = m.M
	b = m.StepsLeft
	xr = m.ExcPending
	if xr != 0 {
		goto a
	}
	S = Z
	p = aa
m:
	if p&8 != 0 {
		goto af
	}
	xs = *(*int32)(unsafe.Add(a, _consts[24]))
	if xs == 0 {
		goto af
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fk == 0 {
		goto db
	}
	mz = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	fl = mz + 6
	xt = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fl) < uint32(xt) {
		mB = fk
		mC = fl
		mD = mz
		goto dc
	}
	fm = fl
dd:
	m.StepsLeft = b - 1
	xu = Fn5011(m, c+1232, fm, 0)
	a = m.M
	b = m.StepsLeft
	xv = m.ExcPending
	if xv != 0 {
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xw = *(*int32)(unsafe.Add(a, uint32(mA)+12))
	mB = mA
	mC = fm
	mD = xw
dc:
	mE = mB + mD
	xx = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(mE)+20)) = uint16(xx)
	xy = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(mE)+16)) = xy
	xz = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(xz)+12)) = mC
	xA = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	Fn2767(m, c+1232, xA, 8505873)
	a = m.M
	b = m.StepsLeft
	xB = m.ExcPending
	if xB != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fn == 0 {
		goto de
	}
	mF = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	fo = mF + 2
	xC = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fo) < uint32(xC) {
		mH = fn
		mI = fo
		mJ = mF
		goto df
	}
	fp = fo
dg:
	m.StepsLeft = b - 1
	xD = Fn5011(m, c+1232, fp, 0)
	a = m.M
	b = m.StepsLeft
	xE = m.ExcPending
	if xE != 0 {
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xF = *(*int32)(unsafe.Add(a, uint32(mG)+12))
	mH = mG
	mI = fp
	mJ = xF
df:
	xG = 2573
	*(*uint16)(unsafe.Add(a, uint32(mH+mJ)+16)) = uint16(xG)
	xH = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(xH)+12)) = mI
af:
	if p&2 == 0 {
		goto dh
	}
di:
	if p&64 == 0 {
		goto dj
	}
dk:
	if j == 0 {
		goto ag
	}
	nf = 8478602
	ng = 8418585
	ye = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	yf = Fn10596(m, nf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nh = Fn4501(m, ye, nf, yf)
	a = m.M
	b = m.StepsLeft
	if nh == 0 {
		goto dl
	}
	yg = *(*int32)(unsafe.Add(a, uint32(nh)))
	m.StepsLeft = b - 1
	yh = Fn10596(m, ng)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yi = Fn4501(m, yg, ng, yh)
	a = m.M
	b = m.StepsLeft
	cy = yi
dm:
	if cy == 0 {
		goto ag
	}
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+8)))
	if yj == 6 {
		ni = cy
		goto dn
	}
ag:
	ni = 12712300
dn:
	if p&1 != 0 {
		goto B
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ni)))
	if fD == 0 {
		goto B
	}
	yk = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	if yk == 0 {
		goto B
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fE == 0 {
		goto do
	}
	nj = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	fF = nj + 12
	yl = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fF) < uint32(yl) {
		fH = fE
		nl = fF
		nm = nj
		goto dp
	}
	fG = fF
dq:
	m.StepsLeft = b - 1
	ym = Fn5011(m, c+1232, fG, 0)
	a = m.M
	b = m.StepsLeft
	yn = m.ExcPending
	if yn != 0 {
		goto a
	}
	nk = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yo = *(*int32)(unsafe.Add(a, uint32(nk)+12))
	fH = nk
	nl = fG
	nm = yo
dp:
	*(*int32)(unsafe.Add(a, uint32(fH)+12)) = nl
	nn = fH + nm
	yp = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(nn)+24)) = yp
	C3 = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(nn)+16)) = C3
	m.StepsLeft = b - 1
	Fn2767(m, c+1232, fD, 8418596)
	a = m.M
	b = m.StepsLeft
	yq = m.ExcPending
	if yq != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fI == 0 {
		goto dr
	}
	no = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	fJ = no + 2
	yr = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fJ) < uint32(yr) {
		nq = fI
		nr = fJ
		ns = no
		goto ds
	}
	fK = fJ
dt:
	m.StepsLeft = b - 1
	ys = Fn5011(m, c+1232, fK, 0)
	a = m.M
	b = m.StepsLeft
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	np = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yu = *(*int32)(unsafe.Add(a, uint32(np)+12))
	nq = np
	nr = fK
	ns = yu
ds:
	yv = 2573
	*(*uint16)(unsafe.Add(a, uint32(nq+ns)+16)) = uint16(yv)
	yw = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(yw)+12)) = nr
B:
	nt = l6 & 5
	if S != 0 {
		goto du
	}
	fU = p
dv:
	n0 = 0
	if base.B2i32(nt == n0)|base.B2i32(j == n0) != 0 {
		goto n
	}
	n1 = 8478602
	n2 = 8412904
	y7 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	y8 = Fn10596(m, n1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n3 = Fn4501(m, y7, n1, y8)
	a = m.M
	b = m.StepsLeft
	if n3 == 0 {
		goto dw
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(n3)))
	m.StepsLeft = b - 1
	za = Fn10596(m, n2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zb = Fn4501(m, y9, n2, za)
	a = m.M
	b = m.StepsLeft
	aB = zb
dx:
	if aB == 0 {
		goto n
	}
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if zc != 6 {
		goto n
	}
	zd = *(*int32)(unsafe.Add(a, uint32(aB)))
	ze = *(*int32)(unsafe.Add(a, uint32(zd)+12))
	if ze == 0 {
		goto n
	}
	n4 = 16
	cE = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fU&n4 == 0 {
		goto dy
	}
	bk = cE
dz:
	if fU&32 == 0 {
		goto dA
	}
	cH = bk
dB:
	if cH == 0 {
		goto dC
	}
	ou = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	f2 = ou + 2
	zB = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(f2) < uint32(zB) {
		ow = ou
		cI = f2
		ox = cH
		goto dD
	}
	f3 = f2
dE:
	m.StepsLeft = b - 1
	zC = Fn5011(m, c+1232, f3, 0)
	a = m.M
	b = m.StepsLeft
	zD = m.ExcPending
	if zD != 0 {
		goto a
	}
	ov = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zE = *(*int32)(unsafe.Add(a, uint32(ov)+12))
	ow = zE
	cI = f3
	ox = ov
dD:
	zF = 2573
	*(*uint16)(unsafe.Add(a, uint32(ow+ox)+16)) = uint16(zF)
	oy = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(oy)+12)) = cI
	oz = *(*int32)(unsafe.Add(a, uint32(aB)))
	f4 = *(*int32)(unsafe.Add(a, uint32(oz)+12))
	cJ = f4 + cI
	zG = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(zG) <= uint32(cJ) {
		goto dF
	}
	oB = cI
	oC = oy
dG:
	if f4 == 0 {
		cK = cJ
		goto ah
	}
	oD = 16
	base.MemoryCopy(m, oB+oC+oD, oz+oD, f4)
	cK = cJ
ah:
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(oJ)+12)) = cK
	m.StepsLeft = b - 1
	zP = Fn3130(m, f, oJ+16, cK)
	a = m.M
	b = m.StepsLeft
	zQ = m.ExcPending
	if zQ != 0 {
		goto a
	}
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+8)))
	if zR == 0 {
		goto dH
	}
dI:
	I = jH & 12
	m.StepsLeft = b - 1
	zU = Fn3128(m, f)
	a = m.M
	b = m.StepsLeft
	zV = m.ExcPending
	if zV != 0 {
		goto a
	}
	if zU != 0 {
		goto ai
	}
	oK = c + 1264
	m.StepsLeft = b - 1
	zW = Fn3135(m, f, oK, 127, c+204)
	a = m.M
	b = m.StepsLeft
	zX = m.ExcPending
	if zX != 0 {
		goto a
	}
	if zW == 0 {
		goto ai
	}
	f8 = 0
	zY = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if 10 <= uint32(zY) {
		goto dJ
	}
	cM = f8
dK:
	if j == 0 {
		ge = f8
		goto aj
	}
	oZ = 8478602
	o0 = 8438113
	z1 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	z2 = Fn10596(m, oZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o1 = Fn4501(m, z1, oZ, z2)
	a = m.M
	b = m.StepsLeft
	if o1 == 0 {
		goto dL
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(o1)))
	m.StepsLeft = b - 1
	z4 = Fn10596(m, o0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	z5 = Fn4501(m, z3, o0, z4)
	a = m.M
	b = m.StepsLeft
	gd = z5
dM:
	if gd == 0 {
		ge = f8
		goto aj
	}
	m.StepsLeft = b - 1
	z6 = Fn4685(m, gd)
	a = m.M
	b = m.StepsLeft
	z7 = m.ExcPending
	if z7 != 0 {
		goto a
	}
	ge = z6
aj:
	gf = int32(uint32(l3&512)>>9) | ge
	if base.B2i32(cM == 101)|base.B2i32(99 < uint32(cM-100)) == 0 {
		goto C
	}
	bn = cM
dN:
	po = 200
	if uint32(bn-po) < uint32(po) {
		goto dO
	}
	cO = 403
	if bn == cO {
		goto dP
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(c)+204))
	pp = Ak
	gs = bn
dQ:
	if pp == 0 {
		goto dR
	}
dS:
	if j == 0 {
		goto ak
	}
	Am = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Am == 0 {
		goto ak
	}
	pq = 0
	m.StepsLeft = b - 1
	Fn3125(m, l4, 9, 2, c+1264, gs, pq, pq)
	a = m.M
	b = m.StepsLeft
	An = m.ExcPending
	if An != 0 {
		goto a
	}
ak:
	gt = gs
al:
	gu = gf
	bo = gt
am:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if cP == 0 {
		goto an
	}
	ps = c + 1264 + cP
	Aq = int32(*(*uint8)(unsafe.Add(a, uint32(ps-1))))
	if Aq != 10 {
		goto an
	}
	gv = cP - 1
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = gv
	if gv == 0 {
		goto dT
	}
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(ps-2))))
	if Ar != 13 {
		T = gv
		goto D
	}
	pt = cP - 2
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = pt
	T = pt
D:
	m.StepsLeft = b - 1
	bp = Fn4978(m, T&-8+24)
	a = m.M
	b = m.StepsLeft
	Aw = m.ExcPending
	if Aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bp))) = 94489280513
	pu = bp + 16
	if T != 0 {
		goto dU
	}
dV:
	Ax = 0
	*(*uint8)(unsafe.Add(a, uint32(T+pu))) = uint8(Ax)
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = bp
	Ay = *(*int32)(unsafe.Add(a, uint32(l7)))
	m.StepsLeft = b - 1
	Az = Fn4551(m, Ay, c+208)
	a = m.M
	b = m.StepsLeft
	AA = m.ExcPending
	if AA != 0 {
		goto a
	}
	bq = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	AB = Fn3128(m, f)
	a = m.M
	b = m.StepsLeft
	AC = m.ExcPending
	if AC != 0 {
		goto a
	}
	if AB != 0 {
		J = bq
		goto o
	}
	if bq != 0 {
		goto dW
	}
dX:
	pv = 0
	m.StepsLeft = b - 1
	k = Fn3135(m, f, pv, pv, c+208)
	a = m.M
	b = m.StepsLeft
	AE = m.ExcPending
	if AE != 0 {
		goto a
	}
	if k == 0 {
		J = k
		goto o
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch gx - 10 {
	case 0:
		goto ap
	default:
	case 3:
		goto dY
	}
	AH = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if AH == 0 {
		goto dZ
	}
	pw = 0
d0:
	m.StepsLeft = b - 1
	AI = Fn2768(m, l0, f, l4, l3, c+1416, k, c+208, bo, l7, c+1392)
	a = m.M
	b = m.StepsLeft
	AJ = m.ExcPending
	if AJ != 0 {
		goto a
	}
	if AI != 0 {
		bq = k
		goto ao
	}
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1400)))
	if AK&1 == 0 {
		goto d1
	}
	m.StepsLeft = b - 1
	AL = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	AM = m.ExcPending
	if AM != 0 {
		goto a
	}
	cU = k
	cV = I
	cW = u
E:
	V = cU
	g = 0
	ad = d
	ae = cV
	af = cW
h:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if bG != 0 {
		goto d2
	}
d3:
	*(*int32)(unsafe.Add(a, uint32(c)+1236)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if bH != 0 {
		goto d4
	}
d5:
	*(*int32)(unsafe.Add(a, uint32(c)+1420)) = 0
	if V != 0 {
		goto d6
	}
d7:
	qI = *(*int32)(unsafe.Add(a, uint32(c)+1404))
	if qI != 0 {
		goto d8
	}
d9:
	m.StepsLeft = b - 1
	Fn2672(m, ad)
	a = m.M
	b = m.StepsLeft
	CA = m.ExcPending
	if CA != 0 {
		goto a
	}
	if g != 0 {
		goto ea
	}
	hH = 0
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if q9 == hH {
		n = hH
		goto b
	}
	m.StepsLeft = b - 1
	Fn1384(m, q9)
	a = m.M
	b = m.StepsLeft
	CT = m.ExcPending
	if CT != 0 {
		goto a
	}
	n = hH
	goto b
eb:
	m.StepsLeft = b - 1
	Fn4930(m, O)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	goto l
i:
	m.StepsLeft = b - 1
	Fn2672(m, d)
	a = m.M
	b = m.StepsLeft
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	n = h
	goto b
ec:
	m.StepsLeft = b - 1
	Fn4930(m, D)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	goto i
aq:
	*(*int64)(unsafe.Add(a, uint32(c)+1248)) = rc
	sn = *(*int32)(unsafe.Add(a, uint32(O)+12))
	iF = 0
	iG = c + 1240
	m.StepsLeft = b - 1
	E = Fn814(m, O+16, sn, l3, 2, iF, iG, l4, c+1260, iF)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	if E != 0 {
		goto ed
	}
ee:
	iH = *(*int32)(unsafe.Add(a, uint32(c)+1260))
	if iH != 0 {
		goto ef
	}
eg:
	iJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if iJ&64 != 0 {
		goto l
	}
	sv = *(*int32)(unsafe.Add(a, uint32(O)))
	iK = sv - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = iK
	if iK != 0 {
		goto l
	}
	if iJ&128 == 0 {
		goto eb
	}
	m.StepsLeft = b - 1
	Fn10608(m, O)
	a = m.M
	b = m.StepsLeft
	goto l
eh:
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if sj == 5 {
		goto ei
	}
	m.StepsLeft = b - 1
	C9 = Fn4670(m, aL)
	a = m.M
	b = m.StepsLeft
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	db = C9
ej:
	if base.F64_gt(db, float64(1.844674407370955e+13)) != 0 {
		goto ek
	}
	rb = base.I64_trunc_sat_f64_s(db)
	*(*int64)(unsafe.Add(a, uint32(c)+1240)) = rb
	O = D
	iE = bP
	bS = bQ
	j = 1
	aj = bR
	rc = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_sub(db, base.F64_convert_i64_s(rb)), float64(1e+06))))
	goto aq
ar:
	CV = int64(*(*int32)(unsafe.Add(a, _consts[29])))
	*(*int64)(unsafe.Add(a, uint32(c)+1240)) = CV
	O = ix
	iE = iy
	bS = iz
	j = iB
	aj = iA
	rc = 0
	goto aq
F:
	sd = *(*int32)(unsafe.Add(a, uint32(l0)))
	iu = *(*int32)(unsafe.Add(a, uint32(sd)+20))
	iv = 8404393
	se = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	sf = Fn10596(m, iu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iw = Fn4501(m, se, iu, sf)
	a = m.M
	b = m.StepsLeft
	if iw == 0 {
		goto el
	}
	sg = *(*int32)(unsafe.Add(a, uint32(iw)))
	m.StepsLeft = b - 1
	sh = Fn10596(m, iv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	si = Fn4501(m, sg, iv, sh)
	a = m.M
	b = m.StepsLeft
	aL = si
em:
	if aL != 0 {
		goto eh
	}
	ix = D
	iy = bP
	iz = bQ
	iA = bR
	iB = 1
	goto ar
as:
	if l4 != 0 {
		D = dA
		bP = dB
		bQ = dC
		bR = dD
		goto F
	}
	ix = dA
	iy = dB
	iz = dC
	iA = dD
	iB = 0
	goto ar
j:
	im = 10
	m.StepsLeft = b - 1
	in = Fn10588(m, l1, im)
	a = m.M
	b = m.StepsLeft
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(in))))
	if r7 == im {
		goto en
	}
	io = 0
eo:
	if io != 0 {
		goto at
	}
	ip = 13
	m.StepsLeft = b - 1
	iq = Fn10588(m, l1, ip)
	a = m.M
	b = m.StepsLeft
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	if r8 == ip {
		goto ep
	}
	ir = 0
eq:
	if ir != 0 {
		goto at
	}
	dA = t
	dB = 1
	dC = aJ
	dD = aK
	goto as
au:
	m.StepsLeft = b - 1
	rH = Fn10591(m, l2, 8686472)
	a = m.M
	b = m.StepsLeft
	h4 = rH + l2
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	if rI != 0 {
		goto er
	}
	h5 = 0
es:
	if h5 != 0 {
		goto et
	}
	ds = 0
	if l4 == ds {
		aI = ds
		goto av
	}
	h6 = 8478602
	h7 = 8515902
	rK = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	rL = Fn10596(m, h6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h8 = Fn4501(m, rK, h6, rL)
	a = m.M
	b = m.StepsLeft
	if h8 == 0 {
		goto eu
	}
	rM = *(*int32)(unsafe.Add(a, uint32(h8)))
	m.StepsLeft = b - 1
	rN = Fn10596(m, h7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rO = Fn4501(m, rM, h7, rN)
	a = m.M
	b = m.StepsLeft
	dt = rO
ev:
	if dt == 0 {
		aI = ds
		goto av
	}
	m.StepsLeft = b - 1
	rP = Fn4685(m, dt)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	aI = rP
av:
	h9 = *(*int32)(unsafe.Add(a, uint32(d)))
	rR = *(*int32)(unsafe.Add(a, uint32(h9)+12))
	if rR != 5 {
		bN = h
		goto G
	}
	ia = h9 + 16
	ib = 8441208
	if ia == ib {
		goto ew
	}
	du = ia
	dv = ib
	dw = 5
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dw == 0 {
		goto ey
	}
	dx = 1
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(rT)+uint32(_consts[30]))))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(rS)+uint32(_consts[30]))))
	if ic == id {
		du = du + dx
		dv = dv + dx
		dw = dw - dx
		goto ex
	}
	dy = ic - id
aw:
	if dy != 0 {
		bN = h
		goto G
	}
	ie = 1
	rU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if rU != 0 {
		bN = ie
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 443
	C = ie
ax:
	if l4 == 0 {
		goto p
	}
	rW = *(*int32)(unsafe.Add(a, uint32(l0)))
	ig = *(*int32)(unsafe.Add(a, uint32(rW)+20))
	ih = 8389270
	rX = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	rY = Fn10596(m, ig)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ii = Fn4501(m, rX, ig, rY)
	a = m.M
	b = m.StepsLeft
	if ii == 0 {
		goto ez
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(ii)))
	m.StepsLeft = b - 1
	r0 = Fn10596(m, ih)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	r1 = Fn4501(m, rZ, ih, r0)
	a = m.M
	b = m.StepsLeft
	bO = r1
eA:
	if bO == 0 {
		goto p
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+8)))
	if r2 != 6 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(bO)))
	r3 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if r3 == 0 {
		goto p
	}
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if r4&64 == 0 {
		goto eB
	}
	ij = 1
	if aI == 0 {
		D = N
		bP = h
		bQ = ij
		bR = C
		goto F
	}
	t = N
	aJ = ij
	aK = C
	goto j
br:
	hP = dh + 16
	hQ = 8478602
	if hP == hQ {
		goto eC
	}
	di = hP
	dj = hQ
	dk = 4
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dk == 0 {
		goto eE
	}
	dl = 1
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(rq)+uint32(_consts[30]))))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(rp)+uint32(_consts[30]))))
	if hR == hS {
		di = di + dl
		dj = dj + dl
		dk = dk - dl
		goto eD
	}
	dm = hR - hS
ay:
	if dm == 0 {
		goto au
	}
	hT = *(*int32)(unsafe.Add(a, uint32(d)))
	rr = *(*int32)(unsafe.Add(a, uint32(hT)+12))
	hU = hT
	hV = rr
	goto bs
eC:
	dm = 0
	goto ay
eE:
	dm = 0
	goto ay
bt:
	hW = hU + 16
	hX = 8441208
	if hW == hX {
		goto eF
	}
	dn = hW
	do = hX
	dp = 5
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dp == 0 {
		goto eH
	}
	dq = 1
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(rt)+uint32(_consts[30]))))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(rs)+uint32(_consts[30]))))
	if hY == hZ {
		dn = dn + dq
		do = do + dq
		dp = dp - dq
		goto eG
	}
	dr = hY - hZ
az:
	if dr == 0 {
		goto au
	}
	goto bu
eF:
	dr = 0
	goto az
eH:
	dr = 0
	goto az
bx:
	h3 = 1
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if rF&64 != 0 {
		t = ai
		aJ = h3
		aK = h
		goto j
	}
	rG = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = rG + 1
	t = ai
	aJ = h3
	aK = h
	goto j
bv:
	bM = 0
	goto bw
er:
	h5 = h4
	goto es
et:
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 36, 8442255, 0)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	goto i
eu:
	dt = 0
	goto ev
G:
	rV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if rV != 0 {
		C = bN
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 80
	C = bN
	goto ax
ew:
	dy = 0
	goto aw
ey:
	dy = 0
	goto aw
p:
	CU = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = CU
	if C != 0 {
		goto eI
	}
	ik = 8480321
eJ:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = ik
	m.StepsLeft = b - 1
	il = Fn4447(m, 0, 8603163, c+192)
	a = m.M
	b = m.StepsLeft
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	if aI == 0 {
		dA = il
		dB = h
		dC = h
		dD = C
		goto as
	}
	t = il
	aJ = h
	aK = C
	goto j
ez:
	bO = 0
	goto eA
eB:
	dz = 1
	r5 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = r5 + dz
	if aI != 0 {
		t = N
		aJ = dz
		aK = C
		goto j
	}
	D = N
	bP = h
	bQ = dz
	bR = C
	goto F
eI:
	ik = 8508648
	goto eJ
at:
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 61, 8439049, 0)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2672(m, d)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	is = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if is&64 != 0 {
		n = h
		goto b
	}
	sb = *(*int32)(unsafe.Add(a, uint32(t)))
	it = sb - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = it
	if it != 0 {
		n = h
		goto b
	}
	if is&128 != 0 {
		goto eK
	}
	m.StepsLeft = b - 1
	Fn4930(m, t)
	a = m.M
	b = m.StepsLeft
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	n = h
	goto b
en:
	io = in
	goto eo
ep:
	ir = iq
	goto eq
eK:
	m.StepsLeft = b - 1
	Fn10608(m, t)
	a = m.M
	b = m.StepsLeft
	n = h
	goto b
el:
	aL = 0
	goto em
ei:
	C8 = *(*float64)(unsafe.Add(a, uint32(aL)))
	db = C8
	goto ej
ek:
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 64, 8402271, c+176)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if iC&64 != 0 {
		goto i
	}
	sm = *(*int32)(unsafe.Add(a, uint32(D)))
	iD = sm - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = iD
	if iD != 0 {
		goto i
	}
	if iC&128 == 0 {
		goto ec
	}
	m.StepsLeft = b - 1
	Fn10608(m, D)
	a = m.M
	b = m.StepsLeft
	goto i
ed:
	m.StepsLeft = b - 1
	sp = Fn3129(m, E, 4, 0, iG)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	goto ee
ef:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = iH + 16
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 60, 8461360, c+160)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+1260))
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+4)))
	if ss&64 != 0 {
		goto aA
	}
	st = *(*int32)(unsafe.Add(a, uint32(bT)))
	iI = st - 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iI
	if iI != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn4930(m, bT)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+1260)) = 0
	goto eg
bC:
	f = E
	goto v
bD:
	iM = 8508648
	iN = 8552416
	sz = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	sA = Fn10596(m, iM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iO = Fn4501(m, sz, iM, sA)
	a = m.M
	b = m.StepsLeft
	if iO == 0 {
		goto eL
	}
	sB = *(*int32)(unsafe.Add(a, uint32(iO)))
	m.StepsLeft = b - 1
	sC = Fn10596(m, iN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	sD = Fn4501(m, sB, iN, sC)
	a = m.M
	b = m.StepsLeft
	iP = sD
eM:
	if iP != 0 {
		dE = h
		goto bJ
	}
	goto bE
eL:
	iP = 0
	goto eM
bF:
	iQ = 6
	goto bG
bH:
	sG = *(*int32)(unsafe.Add(a, uint32(iR)+16))
	iS = sG
	goto bI
bK:
	dH = 8
	goto bM
bN:
	m.StepsLeft = b - 1
	sO = Fn5011(m, c+1392, bW, 0)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	sQ = *(*int32)(unsafe.Add(a, uint32(i0)+12))
	i1 = sQ
	i2 = i0
	goto bO
bP:
	i3 = 16
	base.MemoryCopy(m, i1+i2+i3, iZ+i3, dI)
	goto bQ
bR:
	m.StepsLeft = b - 1
	sS = Fn5011(m, c+1392, bX, 0)
	a = m.M
	b = m.StepsLeft
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	sU = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	i5 = sU
	goto bS
bU:
	m.StepsLeft = b - 1
	sZ = Fn5011(m, c+1392, aM, 0)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	s1 = *(*int32)(unsafe.Add(a, uint32(jd)+12))
	je = s1
	jf = jd
	goto bV
bW:
	base.MemoryCopy(m, je+jf+16, jb+31, bZ)
	goto bX
bY:
	m.StepsLeft = b - 1
	s3 = Fn5011(m, c+1392, dL, 0)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	s5 = *(*int32)(unsafe.Add(a, uint32(jh)+12))
	ji = s5
	dM = jh
	goto bZ
b0:
	aN = 0
	goto b1
b2:
	jn = *(*int32)(unsafe.Add(a, uint32(aN)))
	tk = *(*int32)(unsafe.Add(a, uint32(jn)+12))
	if tk == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	tl = Fn2763(m, jn+16, c+1392)
	a = m.M
	b = m.StepsLeft
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	goto f
b3:
	dN = *(*int32)(unsafe.Add(a, uint32(aN)))
	td = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	te = *(*int32)(unsafe.Add(a, uint32(dN)+16))
	tf = *(*int32)(unsafe.Add(a, uint32(dN)+20))
	dO = tf
	b0 = te
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dO == 0 {
		goto f
	}
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(b0+8))))
	if tg == 6 {
		goto eO
	}
eP:
	dO = dO - 1
	b0 = b0 + (td<<1&8 ^ 24)
	goto eN
eO:
	th = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.StepsLeft = b - 1
	ti = Fn2763(m, th+16, c+1392)
	a = m.M
	b = m.StepsLeft
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	if ti == 0 {
		goto f
	}
	goto eP
b4:
	dR = 2
	goto b6
b7:
	aO = jt
	P = E
	goto ca
b8:
	ju = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if ju != 0 {
		goto eQ
	}
	jv = 0
eR:
	m.StepsLeft = b - 1
	Fn3166(m, jv)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	goto b9
eQ:
	tv = *(*int32)(unsafe.Add(a, uint32(ju)+16))
	jv = tv
	goto eR
cb:
	f = 0
	goto v
cc:
	tF = *(*int32)(unsafe.Add(a, uint32(jz)+16))
	jA = tF
	goto cd
X:
	jB = 0
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 56, 8389231, jB)
	a = m.M
	b = m.StepsLeft
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tL = Fn3120(m, P, 3)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	jC = jB
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn3166(m, jA)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	goto cg
aB:
	m.StepsLeft = b - 1
	Cp = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	Cq = m.ExcPending
	if Cq != 0 {
		goto a
	}
	qF = 0
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 62, qE, qF)
	a = m.M
	b = m.StepsLeft
	Cr = m.ExcPending
	if Cr != 0 {
		goto a
	}
	V = k
	g = qF
	ad = d
	ae = I
	af = u
	goto h
aC:
	U = 0
	m.StepsLeft = b - 1
	BO = Fn10596(m, g1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	K = Fn2671(m, bL, g1, BO)
	a = m.M
	b = m.StepsLeft
	BP = m.ExcPending
	if BP != 0 {
		goto a
	}
	if K == 0 {
		goto eS
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if g2 == 0 {
		L = U
		goto c
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if g3 == 0 {
		L = U
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	BS = *(*int32)(unsafe.Add(a, uint32(g2)+12))
	if aC != BS {
		L = U
		goto c
	}
	qc = 16
	qd = g2 + qc
	qe = g3 + qc
	if qd == qe {
		goto eT
	}
	g4 = qd
	g5 = qe
	g6 = aC
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g6 == 0 {
		goto eV
	}
	g7 = 1
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(BU)+uint32(_consts[30]))))
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(BT)+uint32(_consts[30]))))
	if qf == qg {
		g4 = g4 + g7
		g5 = g5 + g7
		g6 = g6 - g7
		goto eU
	}
	g8 = qf - qg
aD:
	if g8 != 0 {
		L = U
		goto c
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g9 == 0 {
		L = U
		goto c
	}
	ha = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if ha == 0 {
		L = U
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	BV = *(*int32)(unsafe.Add(a, uint32(g9)+12))
	if aD != BV {
		L = U
		goto c
	}
	qh = 16
	qi = g9 + qh
	qj = ha + qh
	if qi == qj {
		goto eW
	}
	hb = qi
	hc = qj
	hd = aD
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hd == 0 {
		goto eY
	}
	he = 1
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	BX = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(BX)+uint32(_consts[30]))))
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(BW)+uint32(_consts[30]))))
	if qk == ql {
		hb = hb + he
		hc = hc + he
		hd = hd - he
		goto eX
	}
	hf = qk - ql
aE:
	if hf != 0 {
		L = U
		goto c
	}
	qm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aj != 0 {
		goto eZ
	}
	hg = 80
e0:
	if qm != 0 {
		goto e1
	}
	qn = hg
e2:
	qo = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if qo != 0 {
		goto e3
	}
	qp = hg
e4:
	L = base.B2i32(qn == qp)
c:
	m.StepsLeft = b - 1
	Fn2672(m, d)
	a = m.M
	b = m.StepsLeft
	BY = m.ExcPending
	if BY != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+208))
	qq = 8682348
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if qr != 0 {
		goto e5
	}
	qv = qq
e6:
	hl = qv
	hm = 0
aF:
	m.StepsLeft = b - 1
	B1 = Fn10497(m, hm)
	a = m.M
	b = m.StepsLeft
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(hl))))
	m.StepsLeft = b - 1
	B3 = Fn10497(m, B2)
	a = m.M
	b = m.StepsLeft
	if B1-B3 == 0 {
		goto e7
	}
e8:
	B9 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.StepsLeft = b - 1
	Ca = Fn2770(m, B9)
	a = m.M
	b = m.StepsLeft
	Cb = m.ExcPending
	if Cb != 0 {
		goto a
	}
	if Ca != 0 {
		goto H
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	Cd = Fn2770(m, Cc)
	a = m.M
	b = m.StepsLeft
	Ce = m.ExcPending
	if Ce != 0 {
		goto a
	}
	if Cd != 0 {
		goto H
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(K)+20))
	m.StepsLeft = b - 1
	Cg = Fn2770(m, Cf)
	a = m.M
	b = m.StepsLeft
	Ch = m.ExcPending
	if Ch != 0 {
		goto a
	}
	if Cg != 0 {
		goto H
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(c)+208))
	qC = Ci
e9:
	if L != 0 {
		goto fa
	}
	ht = 10
fb:
	if uint32(bo-307) < 2 {
		goto fc
	}
	qD = ht
fd:
	m.StepsLeft = b - 1
	Cj = Fn2762(m, l0, qC, l2, l3, l4, d4-1, qD, l7)
	a = m.M
	b = m.StepsLeft
	Ck = m.ExcPending
	if Ck != 0 {
		goto a
	}
	hu = K
	hv = Cj
aG:
	Cn = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	Fn4930(m, Cn)
	a = m.M
	b = m.StepsLeft
	Co = m.ExcPending
	if Co != 0 {
		goto a
	}
	V = J
	g = hv
	ad = hu
	ae = I
	af = u
	goto h
aH:
	BL = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	Fn4930(m, BL)
	a = m.M
	b = m.StepsLeft
	BM = m.ExcPending
	if BM != 0 {
		goto a
	}
	BN = *(*int32)(unsafe.Add(a, uint32(c)+208))
	g1 = BN
	goto aC
aI:
	BG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	BH = *(*int32)(unsafe.Add(a, uint32(d)))
	BI = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = BI
	qb = 16
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = BH + qb
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = BG + qb
	m.StepsLeft = b - 1
	BJ = Fn4445(m, c+208, 0, 8454550, c - -64)
	a = m.M
	b = m.StepsLeft
	BK = m.ExcPending
	if BK != 0 {
		goto a
	}
	goto aH
ch:
	jG = 0
	cU = jG
	cV = jG
	cW = h
	goto E
ci:
	m.StepsLeft = b - 1
	tO = Fn3129(m, f, 5, 1, 0)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	u = tO
	goto cj
ck:
	aP = 0
	m.StepsLeft = b - 1
	Fn3125(m, l4, 2, aP, aP, aP, aP, aP)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	goto cl
cm:
	aQ = 0
	goto cn
co:
	tZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	v = tZ
	goto w
cp:
	b1 = 0
	goto cq
x:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if dX != 0 {
		goto fe
	}
	dZ = ak
ff:
	m.StepsLeft = b - 1
	ua = Fn5011(m, c+1232, dZ, 0)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	uc = *(*int32)(unsafe.Add(a, uint32(jU)+12))
	d0 = dZ
	jV = jU
	jW = uc
fg:
	if ak != 0 {
		goto fh
	}
fi:
	jY = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(jY)+12)) = d0
	b3 = d0 + 1
	ud = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(ud) <= uint32(b3) {
		goto fj
	}
	jZ = jY
fk:
	uh = 32
	*(*uint8)(unsafe.Add(a, uint32(b3+jZ+15))) = uint8(uh)
	d4 = v
	Y = b3
	goto cw
cs:
	t8 = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	if t8 != 1145128264 {
		X = v
		goto g
	}
	goto x
cr:
	dU = b2 + 16
	dV = 8618646
	jO = 3
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if jP == jQ {
		goto fm
	}
	jS = jP - jQ
fn:
	if jS == 0 {
		goto x
	}
	X = v
	goto g
fm:
	dW = 1
	jR = jO - dW
	if jR != 0 {
		dU = dU + dW
		dV = dV + dW
		jO = jR
		goto fl
	}
	jS = 0
	goto fn
fe:
	jT = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	dY = jT + ak
	t9 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(dY) < uint32(t9) {
		d0 = dY
		jV = dX
		jW = jT
		goto fg
	}
	dZ = dY
	goto ff
fh:
	jX = 16
	base.MemoryCopy(m, jV+jW+jX, b2+jX, ak)
	goto fi
fj:
	m.StepsLeft = b - 1
	ue = Fn5011(m, c+1232, b3, 0)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	ug = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	jZ = ug
	goto fk
ct:
	d3 = 4
	goto cv
cx:
	m.StepsLeft = b - 1
	d5 = Fn10596(m, l1)
	a = m.M
	b = m.StepsLeft
	b5 = Y + d5
	um = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(um) <= uint32(b5) {
		goto fo
	}
	j6 = Y
	j7 = b4
fp:
	if d5 == 0 {
		cb = b5
		goto y
	}
	base.MemoryCopy(m, j6+j7+16, l1, d5)
	cb = b5
	goto y
fo:
	m.StepsLeft = b - 1
	un = Fn5011(m, c+1232, b5, 0)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	up = *(*int32)(unsafe.Add(a, uint32(j5)+12))
	j6 = up
	j7 = j5
	goto fp
Y:
	b8 = Y + 1
	uu = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(uu) <= uint32(b8) {
		goto fq
	}
	kc = b4
fr:
	uy = 47
	*(*uint8)(unsafe.Add(a, uint32(kc+b8+15))) = uint8(uy)
	b9 = b8
	goto Z
cy:
	m.StepsLeft = b - 1
	ur = Fn5011(m, c+1232, b7, 0)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	ut = *(*int32)(unsafe.Add(a, uint32(j8)+12))
	j9 = ut
	ka = j8
	goto cz
fq:
	m.StepsLeft = b - 1
	uv = Fn5011(m, c+1232, b8, 0)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	ux = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	kc = ux
	goto fr
cB:
	m.StepsLeft = b - 1
	uB = Fn5011(m, c+1232, al, 0)
	a = m.M
	b = m.StepsLeft
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	uD = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	kd = uD
	goto cC
cD:
	m.StepsLeft = b - 1
	uG = Fn5011(m, c+1232, ca, 0)
	a = m.M
	b = m.StepsLeft
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	kg = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	uI = *(*int32)(unsafe.Add(a, uint32(kg)+12))
	kh = uI
	ki = kg
	goto cE
aa:
	kA = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	ef = kA + 11
	u4 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(ef) < uint32(u4) {
		eh = ee
		kC = ef
		kD = kA
		goto cJ
	}
	eg = ef
	goto cI
cF:
	aR = 0
	goto cG
cH:
	if aS == 0 {
		goto fs
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	d9 = kp + 6
	uO = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(d9) < uint32(uO) {
		kr = aS
		ks = d9
		kt = kp
		goto ft
	}
	ea = d9
fu:
	m.StepsLeft = b - 1
	uP = Fn5011(m, c+1232, ea, 0)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	kq = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	uR = *(*int32)(unsafe.Add(a, uint32(kq)+12))
	kr = kq
	ks = ea
	kt = uR
ft:
	ku = kr + kt
	uS = int32(*(*uint16)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(ku)+20)) = uint16(uS)
	uT = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(ku)+16)) = uT
	uU = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(uU)+12)) = ks
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if uV == 5 {
		goto fv
	}
	m.StepsLeft = b - 1
	Db = Fn4670(m, aR)
	a = m.M
	b = m.StepsLeft
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	re = Db
fw:
	*(*float64)(unsafe.Add(a, uint32(c)+144)) = re
	m.StepsLeft = b - 1
	Fn5014(m, c+1232, 8640636, c+144)
	a = m.M
	b = m.StepsLeft
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if eb == 0 {
		goto fx
	}
	kv = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	ec = kv + 2
	uY = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(ec) < uint32(uY) {
		kx = eb
		ky = ec
		kz = kv
		goto fy
	}
	ed = ec
fz:
	m.StepsLeft = b - 1
	uZ = Fn5011(m, c+1232, ed, 0)
	a = m.M
	b = m.StepsLeft
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	kw = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	u1 = *(*int32)(unsafe.Add(a, uint32(kw)+12))
	kx = kw
	ky = ed
	kz = u1
fy:
	u2 = 2573
	*(*uint16)(unsafe.Add(a, uint32(kx+kz)+16)) = uint16(u2)
	u3 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(u3)+12)) = ky
	goto cK
fs:
	ea = 6
	goto fu
fv:
	Da = *(*float64)(unsafe.Add(a, uint32(aR)))
	re = Da
	goto fw
fx:
	ed = 2
	goto fz
A:
	lS = 0
	Z = lS
	aa = lS
	goto z
cL:
	aT = 0
	goto cM
e:
	if i == 0 {
		goto A
	}
	kY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if kY == 0 {
		goto fA
	}
	ep = i + 16
	m.StepsLeft = b - 1
	o = Fn4988(m, ep, kY)
	a = m.M
	b = m.StepsLeft
	vA = m.ExcPending
	if vA != 0 {
		goto a
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if vB&64 != 0 {
		goto fB
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(k1) <= 1 {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k1 - 1
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	aW = Fn4978(m, an&-8+24)
	a = m.M
	b = m.StepsLeft
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = 94489280513
	k2 = aW + 16
	if an != 0 {
		goto fD
	}
fE:
	vG = 0
	*(*uint8)(unsafe.Add(a, uint32(an+k2))) = uint8(vG)
	eq = an
	q = aW
aJ:
	e = q + 16
	aX = e
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aX) < uint32(e+eq) {
		goto fG
	}
	if l6&5 == 0 {
		goto fH
	}
fI:
	if uint32(l6) < 8 {
		goto aK
	}
	lb = 8489616
	m.StepsLeft = b - 1
	lc = Fn10596(m, lb)
	a = m.M
	b = m.StepsLeft
	y = e
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if vV != 0 {
		goto fJ
	}
	lf = 8559712
	m.StepsLeft = b - 1
	lg = Fn10596(m, lf)
	a = m.M
	b = m.StepsLeft
	z = e
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if v1 != 0 {
		goto fK
	}
	if bS != 0 {
		goto aK
	}
	lj = 8489610
	m.StepsLeft = b - 1
	lk = Fn10596(m, lj)
	a = m.M
	b = m.StepsLeft
	A = e
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if v7 != 0 {
		goto fL
	}
aK:
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if wd == 0 {
		goto fM
	}
	F = o
fN:
	ln = e
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	at = Fn10604(m, ln, 8664734)
	a = m.M
	b = m.StepsLeft
	lo = 0
	if base.B2i32(at == lo)|base.B2i32(e == at) != 0 {
		goto fP
	}
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(at-1))))
	if wf != 10 {
		goto aL
	}
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(at-2))))
	if wg != 13 {
		goto aL
	}
	eL = 1
fQ:
	lp = e
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	au = Fn10604(m, lp, 8664728)
	a = m.M
	b = m.StepsLeft
	lq = 0
	if base.B2i32(au == lq)|base.B2i32(e == au) != 0 {
		goto fS
	}
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(au-1))))
	if wh != 10 {
		goto aM
	}
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(au-2))))
	if wi != 13 {
		goto aM
	}
	lr = 1
fT:
	if lr != 0 {
		goto fU
	}
	eM = eL
fV:
	ls = e
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	av = Fn10604(m, ls, 8664905)
	a = m.M
	b = m.StepsLeft
	lt = 0
	if base.B2i32(av == lt)|base.B2i32(e == av) != 0 {
		goto fX
	}
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(av-1))))
	if wj != 10 {
		goto aN
	}
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(av-2))))
	if wk != 13 {
		goto aN
	}
	lu = 1
fY:
	if lu != 0 {
		goto fZ
	}
	eN = eM
f0:
	lv = e
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aw = Fn10604(m, lv, 8664859)
	a = m.M
	b = m.StepsLeft
	lw = 0
	if base.B2i32(aw == lw)|base.B2i32(e == aw) != 0 {
		goto f2
	}
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(aw-1))))
	if wl != 10 {
		goto aO
	}
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(aw-2))))
	if wm != 13 {
		goto aO
	}
	lx = 1
f3:
	if lx != 0 {
		goto f4
	}
	eO = eN
f5:
	ly = e
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ax = Fn10604(m, ly, 8664945)
	a = m.M
	b = m.StepsLeft
	lz = 0
	if base.B2i32(ax == lz)|base.B2i32(e == ax) != 0 {
		goto f7
	}
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(ax-1))))
	if wn != 10 {
		goto aP
	}
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(ax-2))))
	if wo != 13 {
		goto aP
	}
	lA = 1
f8:
	if lA != 0 {
		goto f9
	}
	eP = eO
ga:
	lB = e
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ay = Fn10604(m, lB, 8664996)
	a = m.M
	b = m.StepsLeft
	lC = 0
	if base.B2i32(ay == lC)|base.B2i32(e == ay) != 0 {
		goto gc
	}
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(ay-1))))
	if wp != 10 {
		goto aQ
	}
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(ay-2))))
	if wq != 13 {
		goto aQ
	}
	lD = 1
gd:
	if lD != 0 {
		goto ge
	}
	eQ = eP
gf:
	lE = e
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	az = Fn10604(m, lE, 8664841)
	a = m.M
	b = m.StepsLeft
	lF = 0
	if base.B2i32(az == lF)|base.B2i32(e == az) != 0 {
		goto gh
	}
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(az-1))))
	if wr != 10 {
		goto aR
	}
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(az-2))))
	if ws != 13 {
		goto aR
	}
	lG = 1
gi:
	if lG != 0 {
		goto gj
	}
	R = eQ
gk:
	if bS&aj == 0 {
		r = q
		G = F
		B = R
		goto d
	}
	m.StepsLeft = b - 1
	aA = Fn10604(m, e, 8664853)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		r = q
		G = F
		B = R
		goto d
	}
	if aA != e {
		goto gl
	}
gm:
	lH = aA - q + F
	a8 = aA
	cl = lH - 16
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a8) <= uint32(e) {
		goto aS
	}
	lI = a8 - 1
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(lI))))
	if base.B2i32(lJ != 32)&base.B2i32(lJ != 9) != 0 {
		goto aS
	}
	a8 = lI
	cl = cl - 1
	goto gn
cN:
	kX = *(*int32)(unsafe.Add(a, uint32(aT)))
	vx = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	if vx == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	vy = Fn1566(m, kX, 3)
	a = m.M
	b = m.StepsLeft
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
	i = vy
	goto e
cO:
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(aT)))
	vf = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	vg = *(*int32)(unsafe.Add(a, uint32(ej)+16))
	vh = *(*int32)(unsafe.Add(a, uint32(ej)+20))
	cc = vg
	ek = vh
	Q = 0
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ek != 0 {
		goto gq
	}
	if Q == 0 {
		goto gr
	}
	eo = 0
	vs = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*uint8)(unsafe.Add(a, uint32(Q+vs)+16)) = uint8(eo)
	kV = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if kV == eo {
		i = eo
		goto e
	}
	m.StepsLeft = b - 1
	cf = Fn1566(m, kV, 3)
	a = m.M
	b = m.StepsLeft
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if aU == 0 {
		i = cf
		goto e
	}
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+4)))
	if vu&64 != 0 {
		i = cf
		goto e
	}
	vv = *(*int32)(unsafe.Add(a, uint32(aU)))
	kW = vv - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kW
	if kW != 0 {
		i = cf
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, aU)
	a = m.M
	b = m.StepsLeft
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	i = cf
	goto e
gq:
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(cc+8))))
	if vi == 6 {
		goto gs
	}
	kU = Q
gt:
	cc = cc + (vf<<1&8 ^ 24)
	ek = ek - 1
	Q = kU
	goto gp
gs:
	kJ = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(kJ)+12))
	if Q != 0 {
		goto gu
	}
	em = cd
gv:
	m.StepsLeft = b - 1
	vk = Fn5011(m, c+208, em, 0)
	a = m.M
	b = m.StepsLeft
	vl = m.ExcPending
	if vl != 0 {
		goto a
	}
	kL = *(*int32)(unsafe.Add(a, uint32(c)+208))
	vm = *(*int32)(unsafe.Add(a, uint32(kL)+12))
	ce = em
	kM = kL
	kN = vm
gw:
	if cd != 0 {
		goto gx
	}
gy:
	kP = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(kP)+12)) = ce
	en = ce + 2
	vn = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(vn) <= uint32(en) {
		goto gz
	}
	kR = kP
	kS = ce
gA:
	vr = 2573
	*(*uint16)(unsafe.Add(a, uint32(kS+kR)+16)) = uint16(vr)
	kT = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(kT)+12)) = en
	kU = kT
	goto gt
gu:
	kK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	el = kK + cd
	vj = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(el) < uint32(vj) {
		ce = el
		kM = Q
		kN = kK
		goto gw
	}
	em = el
	goto gv
gx:
	kO = 16
	base.MemoryCopy(m, kM+kN+kO, kJ+kO, cd)
	goto gy
gz:
	m.StepsLeft = b - 1
	vo = Fn5011(m, c+208, en, 0)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+208))
	vq = *(*int32)(unsafe.Add(a, uint32(kQ)+12))
	kR = kQ
	kS = vq
	goto gA
gr:
	i = 0
	goto e
d:
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if wz&64 != 0 {
		goto aT
	}
	wA = *(*int32)(unsafe.Add(a, uint32(r)))
	lR = wA - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = lR
	if lR != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn4930(m, r)
	a = m.M
	b = m.StepsLeft
	wB = m.ExcPending
	if wB != 0 {
		goto a
	}
aT:
	if B&4 != 0 {
		S = G
		p = B
		goto m
	}
	Z = G
	aa = B
	goto z
fA:
	kZ = 0
	r = i
	G = kZ
	B = kZ
	goto d
fB:
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	aV = Fn4978(m, am&-8+24)
	a = m.M
	b = m.StepsLeft
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aV))) = 94489280513
	k0 = aV + 16
	if am != 0 {
		goto gB
	}
gC:
	vD = 0
	*(*uint8)(unsafe.Add(a, uint32(am+k0))) = uint8(vD)
	eq = am
	q = aV
	goto aJ
gB:
	base.MemoryCopy(m, k0, ep, am)
	goto gC
fC:
	vE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eq = vE
	q = i
	goto aJ
fD:
	base.MemoryCopy(m, k2, ep, an)
	goto fE
fG:
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(vH)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(vI)
	aX = aX + 1
	goto fF
fH:
	k3 = 8518493
	m.StepsLeft = b - 1
	k4 = Fn10596(m, k3)
	a = m.M
	b = m.StepsLeft
	w = e
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if vJ != 0 {
		goto gD
	}
	k7 = 8545324
	m.StepsLeft = b - 1
	k8 = Fn10596(m, k7)
	a = m.M
	b = m.StepsLeft
	x = e
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if vP != 0 {
		goto gE
	}
	goto fI
aU:
	m.StepsLeft = b - 1
	vO = Fn2771(m, w)
	a = m.M
	b = m.StepsLeft
	w = vO
	goto L
gD:
	m.StepsLeft = b - 1
	vK = Fn10598(m, w, k3, k4)
	a = m.M
	b = m.StepsLeft
	if vK != 0 {
		goto aU
	}
	er = w + k4
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if base.B2i32(es == 9)|base.B2i32(es == 32) != 0 {
		goto gG
	}
	if es != 58 {
		goto aU
	}
	k5 = w
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aY = Fn2771(m, k5)
	a = m.M
	b = m.StepsLeft
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if base.B2i32(et == 9)|base.B2i32(et == 32) != 0 {
		k5 = aY
		goto gH
	}
	if et != 0 {
		ao = w
		goto aV
	}
	aZ = w
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aZ) <= uint32(e) {
		ao = aZ
		goto aV
	}
	k6 = aZ - 1
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(k6))))
	switch vL - 10 {
	case 0, 3:
		aZ = k6
		goto gI
	default:
		ao = aZ
	}
aV:
	m.StepsLeft = b - 1
	vM = Fn10596(m, aY)
	a = m.M
	b = m.StepsLeft
	cg = vM + 1
	eu = 0
	vN = base.B2i32(cg == eu)
	if vN == eu {
		goto gJ
	}
gK:
	if cg == eu {
		w = ao
		goto L
	}
	base.MemoryCopy(m, ao, aY, cg)
	w = ao
	goto L
gG:
	er = er + 1
	goto gF
gJ:
	base.MemoryCopy(m, o+(ao-e), o+(aY-e), cg)
	goto gK
aW:
	m.StepsLeft = b - 1
	vU = Fn2771(m, x)
	a = m.M
	b = m.StepsLeft
	x = vU
	goto M
gE:
	m.StepsLeft = b - 1
	vQ = Fn10598(m, x, k7, k8)
	a = m.M
	b = m.StepsLeft
	if vQ != 0 {
		goto aW
	}
	ev = x + k8
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if base.B2i32(ew == 9)|base.B2i32(ew == 32) != 0 {
		goto gM
	}
	if ew != 58 {
		goto aW
	}
	k9 = x
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a0 = Fn2771(m, k9)
	a = m.M
	b = m.StepsLeft
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if base.B2i32(ex == 9)|base.B2i32(ex == 32) != 0 {
		k9 = a0
		goto gN
	}
	if ex != 0 {
		ap = x
		goto aX
	}
	a1 = x
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a1) <= uint32(e) {
		ap = a1
		goto aX
	}
	la = a1 - 1
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(la))))
	switch vR - 10 {
	case 0, 3:
		a1 = la
		goto gO
	default:
		ap = a1
	}
aX:
	m.StepsLeft = b - 1
	vS = Fn10596(m, a0)
	a = m.M
	b = m.StepsLeft
	ch = vS + 1
	ey = 0
	vT = base.B2i32(ch == ey)
	if vT == ey {
		goto gP
	}
gQ:
	if ch == ey {
		x = ap
		goto M
	}
	base.MemoryCopy(m, ap, a0, ch)
	x = ap
	goto M
gM:
	ev = ev + 1
	goto gL
gP:
	base.MemoryCopy(m, o+(ap-e), o+(a0-e), ch)
	goto gQ
aY:
	m.StepsLeft = b - 1
	v0 = Fn2771(m, y)
	a = m.M
	b = m.StepsLeft
	y = v0
	goto I
fJ:
	m.StepsLeft = b - 1
	vW = Fn10598(m, y, lb, lc)
	a = m.M
	b = m.StepsLeft
	if vW != 0 {
		goto aY
	}
	ez = y + lc
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if base.B2i32(eA == 9)|base.B2i32(eA == 32) != 0 {
		goto gS
	}
	if eA != 58 {
		goto aY
	}
	ld = y
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a2 = Fn2771(m, ld)
	a = m.M
	b = m.StepsLeft
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if base.B2i32(eB == 9)|base.B2i32(eB == 32) != 0 {
		ld = a2
		goto gT
	}
	if eB != 0 {
		aq = y
		goto aZ
	}
	a3 = y
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a3) <= uint32(e) {
		aq = a3
		goto aZ
	}
	le = a3 - 1
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(le))))
	switch vX - 10 {
	case 0, 3:
		a3 = le
		goto gU
	default:
		aq = a3
	}
aZ:
	m.StepsLeft = b - 1
	vY = Fn10596(m, a2)
	a = m.M
	b = m.StepsLeft
	ci = vY + 1
	eC = 0
	vZ = base.B2i32(ci == eC)
	if vZ == eC {
		goto gV
	}
gW:
	if ci == eC {
		y = aq
		goto I
	}
	base.MemoryCopy(m, aq, a2, ci)
	y = aq
	goto I
gS:
	ez = ez + 1
	goto gR
gV:
	base.MemoryCopy(m, o+(aq-e), o+(a2-e), ci)
	goto gW
a0:
	m.StepsLeft = b - 1
	v6 = Fn2771(m, z)
	a = m.M
	b = m.StepsLeft
	z = v6
	goto J
fK:
	m.StepsLeft = b - 1
	v2 = Fn10598(m, z, lf, lg)
	a = m.M
	b = m.StepsLeft
	if v2 != 0 {
		goto a0
	}
	eD = z + lg
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if base.B2i32(eE == 9)|base.B2i32(eE == 32) != 0 {
		goto gY
	}
	if eE != 58 {
		goto a0
	}
	lh = z
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a4 = Fn2771(m, lh)
	a = m.M
	b = m.StepsLeft
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if base.B2i32(eF == 9)|base.B2i32(eF == 32) != 0 {
		lh = a4
		goto gZ
	}
	if eF != 0 {
		ar = z
		goto a1
	}
	a5 = z
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a5) <= uint32(e) {
		ar = a5
		goto a1
	}
	li = a5 - 1
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	switch v3 - 10 {
	case 0, 3:
		a5 = li
		goto g0
	default:
		ar = a5
	}
a1:
	m.StepsLeft = b - 1
	v4 = Fn10596(m, a4)
	a = m.M
	b = m.StepsLeft
	cj = v4 + 1
	eG = 0
	v5 = base.B2i32(cj == eG)
	if v5 == eG {
		goto g1
	}
g2:
	if cj == eG {
		z = ar
		goto J
	}
	base.MemoryCopy(m, ar, a4, cj)
	z = ar
	goto J
gY:
	eD = eD + 1
	goto gX
g1:
	base.MemoryCopy(m, o+(ar-e), o+(a4-e), cj)
	goto g2
a2:
	m.StepsLeft = b - 1
	wc = Fn2771(m, A)
	a = m.M
	b = m.StepsLeft
	A = wc
	goto K
fL:
	m.StepsLeft = b - 1
	v8 = Fn10598(m, A, lj, lk)
	a = m.M
	b = m.StepsLeft
	if v8 != 0 {
		goto a2
	}
	eH = A + lk
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if base.B2i32(eI == 9)|base.B2i32(eI == 32) != 0 {
		goto g4
	}
	if eI != 58 {
		goto a2
	}
	ll = A
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a6 = Fn2771(m, ll)
	a = m.M
	b = m.StepsLeft
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if base.B2i32(eJ == 9)|base.B2i32(eJ == 32) != 0 {
		ll = a6
		goto g5
	}
	if eJ != 0 {
		as = A
		goto a3
	}
	a7 = A
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a7) <= uint32(e) {
		as = a7
		goto a3
	}
	lm = a7 - 1
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	switch v9 - 10 {
	case 0, 3:
		a7 = lm
		goto g6
	default:
		as = a7
	}
a3:
	m.StepsLeft = b - 1
	wa = Fn10596(m, a6)
	a = m.M
	b = m.StepsLeft
	ck = wa + 1
	eK = 0
	wb = base.B2i32(ck == eK)
	if wb == eK {
		goto g7
	}
g8:
	if ck == eK {
		A = as
		goto K
	}
	base.MemoryCopy(m, as, a6, ck)
	A = as
	goto K
g4:
	eH = eH + 1
	goto g3
g7:
	base.MemoryCopy(m, o+(as-e), o+(a6-e), ck)
	goto g8
fM:
	m.StepsLeft = b - 1
	Fn4930(m, o)
	a = m.M
	b = m.StepsLeft
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	F = 0
	goto fN
aL:
	ln = at + 1
	goto fO
fP:
	eL = base.B2i32(at != lo)
	goto fQ
aM:
	lp = au + 1
	goto fR
fS:
	lr = base.B2i32(au != lq)
	goto fT
fU:
	eM = eL | 2
	goto fV
aN:
	ls = av + 1
	goto fW
fX:
	lu = base.B2i32(av != lt)
	goto fY
fZ:
	eN = eM | 8
	goto f0
aO:
	lv = aw + 1
	goto f1
f2:
	lx = base.B2i32(aw != lw)
	goto f3
f4:
	eO = eN | 4
	goto f5
aP:
	ly = ax + 1
	goto f6
f7:
	lA = base.B2i32(ax != lz)
	goto f8
f9:
	eP = eO | 16
	goto ga
aQ:
	lB = ay + 1
	goto gb
gc:
	lD = base.B2i32(ay != lC)
	goto gd
ge:
	eQ = eP | 32
	goto gf
aR:
	lE = az + 1
	goto gg
gh:
	lG = base.B2i32(az != lF)
	goto gi
gj:
	R = eQ | 64
	goto gk
gl:
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(aA-1))))
	if wt != 10 {
		r = q
		G = F
		B = R
		goto d
	}
	goto gm
g9:
	cm = aA + 20
	eR = lH + 4
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	switch eS - 10 {
	case 0, 3:
		goto a4
	case 1, 2:
		goto hb
	default:
	}
	if eS == 0 {
		goto a4
	}
hb:
	lK = 1
	cm = cm + lK
	eR = eR + lK
	goto ha
aS:
	goto g9
hc:
	eT = cm
	eU = eR
	lL = eS
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lM = lL & 255
	switch lM - 10 {
	case 0, 3:
		goto he
	case 1, 2:
		goto hf
	default:
	}
	if lM == 0 {
		goto hg
	}
hf:
	m.StepsLeft = b - 1
	wv = Fn10596(m, eT)
	a = m.M
	b = m.StepsLeft
	lP = wv + 1
	if lP == 0 {
		r = q
		G = F
		B = R
		goto d
	}
	base.MemoryCopy(m, cl, eU, lP)
	r = q
	G = F
	B = R
	goto d
a4:
	goto hc
hg:
	if a8 != e {
		goto hh
	}
	m.StepsLeft = b - 1
	Fn4930(m, F)
	a = m.M
	b = m.StepsLeft
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	r = q
	G = 0
	B = R
	goto d
he:
	lN = 1
	lO = eT + lN
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(lO))))
	eT = lO
	eU = eU + lN
	lL = wu
	goto hd
hh:
	eV = a8
	eW = cl
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eV) <= uint32(e) {
		goto hj
	}
	lQ = eV - 1
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(lQ))))
	switch ww - 10 {
	case 0, 3:
		goto hk
	default:
	}
hj:
	wx = 0
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(wx)
	r = q
	G = F
	B = R
	goto d
hk:
	eV = lQ
	eW = eW - 1
	goto hi
cP:
	lT = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	eZ = lT + cn
	wF = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(eZ) < uint32(wF) {
		lV = eZ
		lW = eY
		lX = lT
		goto cR
	}
	e0 = eZ
	goto cQ
cS:
	lY = 16
	base.MemoryCopy(m, lW+lX+lY, eX+lY, cn)
	goto cT
cU:
	e3 = 1
	goto cW
hl:
	w8 = *(*int32)(unsafe.Add(a, _consts[33]))
	cp = w8
	goto c0
cX:
	m.StepsLeft = b - 1
	e5 = Fn2766(m, l9)
	a = m.M
	b = m.StepsLeft
	wR = m.ExcPending
	if wR != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if e6 != 0 {
		goto hm
	}
	e8 = co
hn:
	m.StepsLeft = b - 1
	wT = Fn5011(m, c+208, e8, 0)
	a = m.M
	b = m.StepsLeft
	wU = m.ExcPending
	if wU != 0 {
		goto a
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c)+208))
	wV = *(*int32)(unsafe.Add(a, uint32(mb)+12))
	mc = e8
	md = mb
	me = wV
ho:
	if co != 0 {
		goto hp
	}
hq:
	wW = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(wW)+12)) = mc
	m.StepsLeft = b - 1
	Fn4930(m, e5)
	a = m.M
	b = m.StepsLeft
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if mg == 0 {
		goto hl
	}
	e9 = mg
	goto cY
hm:
	ma = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	e7 = ma + co
	wS = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(e7) < uint32(wS) {
		mc = e7
		md = e6
		me = ma
		goto ho
	}
	e8 = e7
	goto hn
hp:
	mf = 16
	base.MemoryCopy(m, md+me+mf, e5+mf, co)
	goto hq
cZ:
	fd = s
	goto ab
ac:
	m.StepsLeft = b - 1
	ab = Fn4978(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	w4 = m.ExcPending
	if w4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ab))) = 94489280513
	mh = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(H) < uint32(mh) {
		goto hr
	}
	mi = mh
hs:
	mj = mi + 1
	if mj != 0 {
		goto ht
	}
hu:
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if w5&64 != 0 {
		fb = ab
		fc = H
		goto ad
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = w6 - 1
	w7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	fb = ab
	fc = w7
	goto ad
hr:
	mi = H
	goto hs
ht:
	mk = 16
	base.MemoryCopy(m, ab+mk, s+mk, mj)
	goto hu
c1:
	fg = 21
	goto c3
c4:
	m.StepsLeft = b - 1
	xf = Fn5011(m, c+1232, bb, 0)
	a = m.M
	b = m.StepsLeft
	xg = m.ExcPending
	if xg != 0 {
		goto a
	}
	mq = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xh = *(*int32)(unsafe.Add(a, uint32(mq)+12))
	mr = mq
	ms = xh
	goto c5
c6:
	mt = 16
	base.MemoryCopy(m, mr+ms+mt, ba+mt, fi)
	goto c7
c8:
	m.StepsLeft = b - 1
	xj = Fn5011(m, c+1232, fj, 0)
	a = m.M
	b = m.StepsLeft
	xk = m.ExcPending
	if xk != 0 {
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xl = *(*int32)(unsafe.Add(a, uint32(mv)+12))
	mw = mv
	mx = xl
	goto c9
da:
	m.StepsLeft = b - 1
	Fn10608(m, ba)
	a = m.M
	b = m.StepsLeft
	S = Z
	p = aa
	goto m
db:
	fm = 6
	goto dd
de:
	fp = 2
	goto dg
dh:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fq == 0 {
		goto hv
	}
	mK = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	fr = mK + 6
	xI = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fr) < uint32(xI) {
		cs = fr
		mM = fq
		mN = mK
		goto hw
	}
	fs = fr
hx:
	m.StepsLeft = b - 1
	xJ = Fn5011(m, c+1232, fs, 0)
	a = m.M
	b = m.StepsLeft
	xK = m.ExcPending
	if xK != 0 {
		goto a
	}
	mL = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xL = *(*int32)(unsafe.Add(a, uint32(mL)+12))
	cs = fs
	mM = mL
	mN = xL
hw:
	mO = mM + mN
	xM = int32(*(*uint16)(unsafe.Add(a, _consts[34])))
	*(*uint16)(unsafe.Add(a, uint32(mO)+20)) = uint16(xM)
	xN = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(mO)+16)) = xN
	mP = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(mP)+12)) = cs
	mQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(mQ)+12))
	ct = ft + cs
	xO = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(xO) <= uint32(ct) {
		goto hy
	}
	mS = cs
	mT = mP
hz:
	if ft != 0 {
		goto hA
	}
hB:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aj != 0 {
		goto hC
	}
	if base.B2i32(cu == 0)|base.B2i32(cu == 80) != 0 {
		be = bd
		goto N
	}
hD:
	cv = ct + 1
	xS = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(xS) <= uint32(cv) {
		goto hE
	}
	mV = bd
hF:
	xW = 58
	*(*uint8)(unsafe.Add(a, uint32(mV+cv+15))) = uint8(xW)
	fu = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(fu)+12)) = cv
	xX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+239)) = uint8(mW)
	cw = xX
	fv = c + 208
	mX = mW
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mY = 10
	mZ = base.I32_div_u_s(cw, mY)
	xY = cw - mZ*mY | 48
	*(*uint8)(unsafe.Add(a, uint32(fv+30))) = uint8(xY)
	m0 = 1
	m1 = fv - m0
	cx = mX + m0
	if 9 < uint32(cw) {
		cw = mZ
		fv = m1
		mX = cx
		goto hG
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	fw = m2 + cx
	xZ = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(xZ) <= uint32(fw) {
		goto hH
	}
	m4 = m2
	m5 = fu
hI:
	if cx != 0 {
		goto hJ
	}
hK:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(m6)+12)) = fw
	be = m6
N:
	m7 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	fx = m7 + 2
	x3 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(x3) <= uint32(fx) {
		goto hL
	}
	m9 = be
	na = m7
hM:
	x7 = 2573
	*(*uint16)(unsafe.Add(a, uint32(m9+na)+16)) = uint16(x7)
	x8 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(x8)+12)) = fx
	goto di
hv:
	fs = 6
	goto hx
hy:
	m.StepsLeft = b - 1
	xP = Fn5011(m, c+1232, ct, 0)
	a = m.M
	b = m.StepsLeft
	xQ = m.ExcPending
	if xQ != 0 {
		goto a
	}
	mR = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xR = *(*int32)(unsafe.Add(a, uint32(mR)+12))
	mS = xR
	mT = mR
	goto hz
hA:
	mU = 16
	base.MemoryCopy(m, mS+mT+mU, mQ+mU, ft)
	goto hB
hC:
	if cu == 0 {
		be = bd
		goto N
	}
	if cu != 443 {
		goto hD
	}
	be = bd
	goto N
hE:
	m.StepsLeft = b - 1
	xT = Fn5011(m, c+1232, cv, 0)
	a = m.M
	b = m.StepsLeft
	xU = m.ExcPending
	if xU != 0 {
		goto a
	}
	xV = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	mV = xV
	goto hF
hH:
	m.StepsLeft = b - 1
	x0 = Fn5011(m, c+1232, fw, 0)
	a = m.M
	b = m.StepsLeft
	x1 = m.ExcPending
	if x1 != 0 {
		goto a
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	x2 = *(*int32)(unsafe.Add(a, uint32(m3)+12))
	m4 = x2
	m5 = m3
	goto hI
hJ:
	base.MemoryCopy(m, m4+m5+16, m1+31, cx)
	goto hK
hL:
	m.StepsLeft = b - 1
	x4 = Fn5011(m, c+1232, fx, 0)
	a = m.M
	b = m.StepsLeft
	x5 = m.ExcPending
	if x5 != 0 {
		goto a
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	x6 = *(*int32)(unsafe.Add(a, uint32(m8)+12))
	m9 = m8
	na = x6
	goto hM
dj:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fy == 0 {
		goto hN
	}
	nb = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	fz = nb + 19
	x9 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fz) < uint32(x9) {
		fB = fy
		nd = fz
		ne = nb
		goto hO
	}
	fA = fz
hP:
	m.StepsLeft = b - 1
	ya = Fn5011(m, c+1232, fA, 0)
	a = m.M
	b = m.StepsLeft
	yb = m.ExcPending
	if yb != 0 {
		goto a
	}
	nc = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yc = *(*int32)(unsafe.Add(a, uint32(nc)+12))
	fB = nc
	nd = fA
	ne = yc
hO:
	*(*int32)(unsafe.Add(a, uint32(fB)+12)) = nd
	fC = fB + ne
	yd = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(fC)+31)) = yd
	C1 = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(fC)+24)) = C1
	C2 = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(fC)+16)) = C2
	goto dk
hN:
	fA = 19
	goto hP
dl:
	cy = 0
	goto dm
do:
	fG = 12
	goto dq
dr:
	fK = 2
	goto dt
du:
	fL = 0
	if j&(base.B2i32(p&16 == fL)&base.B2i32(nt != fL)) == fL {
		goto q
	}
	nu = 8478602
	nv = 8412904
	yx = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	yy = Fn10596(m, nu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nw = Fn4501(m, yx, nu, yy)
	a = m.M
	b = m.StepsLeft
	if nw == 0 {
		goto hQ
	}
	yz = *(*int32)(unsafe.Add(a, uint32(nw)))
	m.StepsLeft = b - 1
	yA = Fn10596(m, nv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yB = Fn4501(m, yz, nv, yA)
	a = m.M
	b = m.StepsLeft
	bf = yB
hR:
	if bf == 0 {
		goto q
	}
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+8)))
	if yC != 6 {
		goto q
	}
	yD = *(*int32)(unsafe.Add(a, uint32(bf)))
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+12))
	if yE == 0 {
		goto q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fM == 0 {
		goto hS
	}
	nx = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	fN = nx + 16
	yF = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fN) < uint32(yF) {
		nz = fN
		nA = nx
		bg = fM
		goto hT
	}
	fO = fN
hU:
	m.StepsLeft = b - 1
	yG = Fn5011(m, c+1232, fO, 0)
	a = m.M
	b = m.StepsLeft
	yH = m.ExcPending
	if yH != 0 {
		goto a
	}
	ny = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yI = *(*int32)(unsafe.Add(a, uint32(ny)+12))
	nz = fO
	nA = yI
	bg = ny
hT:
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = nz
	nB = 0
	nC = nA + bg
	C4 = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(nC)+24)) = C4
	C5 = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(nC)+16)) = C5
	yJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)+12))
	*(*uint8)(unsafe.Add(a, uint32(c)+239)) = uint8(nB)
	cz = yK
	fP = c + 208
	nD = nB
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nE = 10
	nF = base.I32_div_u_s(cz, nE)
	yL = cz - nF*nE | 48
	*(*uint8)(unsafe.Add(a, uint32(fP+30))) = uint8(yL)
	nG = 1
	nH = fP - nG
	cA = nD + nG
	if 9 < uint32(cz) {
		cz = nF
		fP = nH
		nD = cA
		goto hV
	}
	nI = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = nI + cA
	yM = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(yM) <= uint32(bh) {
		goto hW
	}
	nK = nI
	nL = bg
hX:
	if cA != 0 {
		goto hY
	}
hZ:
	nM = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(nM)+12)) = bh
	fQ = bh + 2
	yQ = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(yQ) <= uint32(fQ) {
		goto h0
	}
	nO = nM
	nP = bh
h1:
	yU = 2573
	*(*uint16)(unsafe.Add(a, uint32(nO+nP)+16)) = uint16(yU)
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(nQ)+12)) = fQ
	cB = nQ
	nR = p | 16
h2:
	m.StepsLeft = b - 1
	cC = Fn10596(m, S)
	a = m.M
	b = m.StepsLeft
	if cB != 0 {
		goto h3
	}
	fS = cC
h4:
	m.StepsLeft = b - 1
	yX = Fn5011(m, c+1232, fS, 0)
	a = m.M
	b = m.StepsLeft
	yY = m.ExcPending
	if yY != 0 {
		goto a
	}
	nT = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yZ = *(*int32)(unsafe.Add(a, uint32(nT)+12))
	cD = fS
	nU = nT
	nV = yZ
h5:
	if cC != 0 {
		goto h6
	}
h7:
	nW = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(nW)+12)) = cD
	fT = cD + 2
	y0 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(y0) <= uint32(fT) {
		goto h8
	}
	nY = nW
	nZ = cD
h9:
	y4 = 2573
	*(*uint16)(unsafe.Add(a, uint32(nZ+nY)+16)) = uint16(y4)
	y5 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(y5)+12)) = fT
	m.StepsLeft = b - 1
	Fn4930(m, S)
	a = m.M
	b = m.StepsLeft
	y6 = m.ExcPending
	if y6 != 0 {
		goto a
	}
	fU = nR
	goto dv
q:
	yV = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	cB = yV
	nR = p
	goto h2
hQ:
	bf = 0
	goto hR
hS:
	fO = 16
	goto hU
hW:
	m.StepsLeft = b - 1
	yN = Fn5011(m, c+1232, bh, 0)
	a = m.M
	b = m.StepsLeft
	yO = m.ExcPending
	if yO != 0 {
		goto a
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yP = *(*int32)(unsafe.Add(a, uint32(nJ)+12))
	nK = yP
	nL = nJ
	goto hX
hY:
	base.MemoryCopy(m, nK+nL+16, nH+31, cA)
	goto hZ
h0:
	m.StepsLeft = b - 1
	yR = Fn5011(m, c+1232, fQ, 0)
	a = m.M
	b = m.StepsLeft
	yS = m.ExcPending
	if yS != 0 {
		goto a
	}
	nN = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yT = *(*int32)(unsafe.Add(a, uint32(nN)+12))
	nO = nN
	nP = yT
	goto h1
h3:
	nS = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	fR = nS + cC
	yW = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fR) < uint32(yW) {
		cD = fR
		nU = cB
		nV = nS
		goto h5
	}
	fS = fR
	goto h4
h6:
	base.MemoryCopy(m, nU+nV+16, S, cC)
	goto h7
h8:
	m.StepsLeft = b - 1
	y1 = Fn5011(m, c+1232, fT, 0)
	a = m.M
	b = m.StepsLeft
	y2 = m.ExcPending
	if y2 != 0 {
		goto a
	}
	nX = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	y3 = *(*int32)(unsafe.Add(a, uint32(nX)+12))
	nY = nX
	nZ = y3
	goto h9
n:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if f5 == 0 {
		goto ia
	}
	oE = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	f6 = oE + 2
	zK = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(f6) < uint32(zK) {
		oG = f6
		oH = f5
		oI = oE
		goto ib
	}
	f7 = f6
ic:
	m.StepsLeft = b - 1
	zL = Fn5011(m, c+1232, f7, 0)
	a = m.M
	b = m.StepsLeft
	zM = m.ExcPending
	if zM != 0 {
		goto a
	}
	oF = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zN = *(*int32)(unsafe.Add(a, uint32(oF)+12))
	oG = f7
	oH = oF
	oI = zN
ib:
	zO = 2573
	*(*uint16)(unsafe.Add(a, uint32(oH+oI)+16)) = uint16(zO)
	cK = oG
	goto ah
dw:
	aB = 0
	goto dx
dy:
	if cE != 0 {
		goto id
	}
	fW = n4
ie:
	m.StepsLeft = b - 1
	zg = Fn5011(m, c+1232, fW, 0)
	a = m.M
	b = m.StepsLeft
	zh = m.ExcPending
	if zh != 0 {
		goto a
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zi = *(*int32)(unsafe.Add(a, uint32(n6)+12))
	n7 = fW
	n8 = zi
	bi = n6
ig:
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = n7
	n9 = 0
	oa = n8 + bi
	C6 = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(oa)+24)) = C6
	C7 = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(oa)+16)) = C7
	zj = *(*int32)(unsafe.Add(a, uint32(aB)))
	zk = *(*int32)(unsafe.Add(a, uint32(zj)+12))
	*(*uint8)(unsafe.Add(a, uint32(c)+239)) = uint8(n9)
	cF = zk
	fX = c + 208
	ob = n9
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = 10
	od = base.I32_div_u_s(cF, oc)
	zl = cF - od*oc | 48
	*(*uint8)(unsafe.Add(a, uint32(fX+30))) = uint8(zl)
	oe = 1
	of = fX - oe
	cG = ob + oe
	if 9 < uint32(cF) {
		cF = od
		fX = of
		ob = cG
		goto ih
	}
	og = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = og + cG
	zm = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(zm) <= uint32(bj) {
		goto ii
	}
	oi = og
	oj = bi
ij:
	if cG != 0 {
		goto ik
	}
il:
	ok = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(ok)+12)) = bj
	fY = bj + 2
	zq = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(zq) <= uint32(fY) {
		goto im
	}
	om = ok
	on = bj
in:
	zu = 2573
	*(*uint16)(unsafe.Add(a, uint32(om+on)+16)) = uint16(zu)
	oo = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(oo)+12)) = fY
	bk = oo
	goto dz
id:
	n5 = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	fV = n5 + 16
	zf = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fV) < uint32(zf) {
		n7 = fV
		n8 = n5
		bi = cE
		goto ig
	}
	fW = fV
	goto ie
ii:
	m.StepsLeft = b - 1
	zn = Fn5011(m, c+1232, bj, 0)
	a = m.M
	b = m.StepsLeft
	zo = m.ExcPending
	if zo != 0 {
		goto a
	}
	oh = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zp = *(*int32)(unsafe.Add(a, uint32(oh)+12))
	oi = zp
	oj = oh
	goto ij
ik:
	base.MemoryCopy(m, oi+oj+16, of+31, cG)
	goto il
im:
	m.StepsLeft = b - 1
	zr = Fn5011(m, c+1232, fY, 0)
	a = m.M
	b = m.StepsLeft
	zs = m.ExcPending
	if zs != 0 {
		goto a
	}
	ol = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zt = *(*int32)(unsafe.Add(a, uint32(ol)+12))
	om = ol
	on = zt
	goto in
dA:
	if bk == 0 {
		goto io
	}
	op = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	fZ = op + 49
	zv = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fZ) < uint32(zv) {
		or = fZ
		os = op
		f1 = bk
		goto ip
	}
	f0 = fZ
iq:
	m.StepsLeft = b - 1
	zw = Fn5011(m, c+1232, f0, 0)
	a = m.M
	b = m.StepsLeft
	zx = m.ExcPending
	if zx != 0 {
		goto a
	}
	oq = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zy = *(*int32)(unsafe.Add(a, uint32(oq)+12))
	or = f0
	os = zy
	f1 = oq
ip:
	base.MemoryCopy(m, os+f1+16, int32(8761645), int32(49))
	*(*int32)(unsafe.Add(a, uint32(f1)+12)) = or
	ot = 0
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, l3, 8, ot, 63, 8595803, ot)
	a = m.M
	b = m.StepsLeft
	zz = m.ExcPending
	if zz != 0 {
		goto a
	}
	zA = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	cH = zA
	goto dB
io:
	f0 = 49
	goto iq
dC:
	f3 = 2
	goto dE
dF:
	m.StepsLeft = b - 1
	zH = Fn5011(m, c+1232, cJ, 0)
	a = m.M
	b = m.StepsLeft
	zI = m.ExcPending
	if zI != 0 {
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zJ = *(*int32)(unsafe.Add(a, uint32(oA)+12))
	oB = zJ
	oC = oA
	goto dG
ia:
	f7 = 2
	goto ic
dH:
	m.StepsLeft = b - 1
	zS = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	zT = m.ExcPending
	if zT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l7))) = zS
	goto dI
ai:
	m.StepsLeft = b - 1
	BD = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	BE = m.ExcPending
	if BE != 0 {
		goto a
	}
	qa = 0
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 60, 8719212, qa)
	a = m.M
	b = m.StepsLeft
	BF = m.ExcPending
	if BF != 0 {
		goto a
	}
	cU = qa
	cV = I
	cW = u
	goto E
dJ:
	f9 = oK | 9
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = f9 + 1
	ga = int32(*(*int8)(unsafe.Add(a, uint32(f9))))
	oL = ga & 255
	if base.B2i32(oL == 32)|base.B2i32(4294967290 < uint32(ga-14)) != 0 {
		f9 = cL
		goto ir
	}
	oM = 1
	switch oL - 43 {
	case 0:
		oN = oM
		goto a5
	default:
	case 2:
		goto is
	}
	oO = cL - 1
	oP = ga
	oQ = oM
it:
	oR = 0
	oS = oP - 48
	if uint32(oS) <= 9 {
		goto iu
	}
	gc = oR
iv:
	if oQ != 0 {
		goto iw
	}
	oY = gc
ix:
	cM = oY
	goto dK
a5:
	zZ = int32(*(*int8)(unsafe.Add(a, uint32(cL))))
	oO = cL
	oP = zZ
	oQ = oN
	goto it
is:
	oN = 0
	goto a5
iu:
	gb = oO + 1
	oT = oS
	oU = oR
iy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oV = 10
	oW = oU*oV - oT
	z0 = int32(*(*int8)(unsafe.Add(a, uint32(gb))))
	oX = z0 - 48
	if uint32(oX) < uint32(oV) {
		gb = gb + 1
		oT = oX
		oU = oW
		goto iy
	}
	gc = oW
	goto iv
iw:
	oY = 0 - gc
	goto ix
dL:
	gd = 0
	goto dM
dP:
	if j == 0 {
		gt = cO
		goto al
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Ao == 0 {
		gu = gf
		bo = cO
		goto am
	}
	pr = 0
	m.StepsLeft = b - 1
	Fn3125(m, l4, 10, 2, c+1264, 403, pr, pr)
	a = m.M
	b = m.StepsLeft
	Ap = m.ExcPending
	if Ap != 0 {
		goto a
	}
	gt = cO
	goto al
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	z8 = Fn3128(m, f)
	a = m.M
	b = m.StepsLeft
	z9 = m.ExcPending
	if z9 != 0 {
		goto a
	}
	if z8 != 0 {
		goto a6
	}
	o2 = c + 1264
	m.StepsLeft = b - 1
	Aa = Fn3135(m, f, o2, 127, c+204)
	a = m.M
	b = m.StepsLeft
	Ab = m.ExcPending
	if Ab != 0 {
		goto a
	}
	if Aa == 0 {
		goto a6
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if uint32(o3) < 6 {
		goto C
	}
	o4 = 8677655
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(o2))))
	if o5 != 0 {
		goto iz
	}
	o9 = o4
iA:
	gk = o9
	gl = 0
a7:
	m.StepsLeft = b - 1
	Ae = Fn10497(m, gl)
	a = m.M
	b = m.StepsLeft
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	m.StepsLeft = b - 1
	Ag = Fn10497(m, Af)
	a = m.M
	b = m.StepsLeft
	if Ae-Ag != 0 {
		goto C
	}
	gm = o3
iB:
	if uint32(gm) < 10 {
		pp = gm
		gs = 0
		goto dQ
	}
	gn = c + 1264 | 9
iC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = gn + 1
	gp = int32(*(*int8)(unsafe.Add(a, uint32(gn))))
	pa = gp & 255
	if base.B2i32(pa == 32)|base.B2i32(4294967290 < uint32(gp-14)) != 0 {
		gn = cN
		goto iC
	}
	pb = 1
	switch pa - 43 {
	case 0:
		pc = pb
		goto a8
	default:
	case 2:
		goto iD
	}
	pd = cN - 1
	pe = gp
	pf = pb
iE:
	pg = 0
	ph = pe - 48
	if uint32(ph) <= 9 {
		goto iF
	}
	gr = pg
iG:
	if pf != 0 {
		goto iH
	}
	pn = gr
iI:
	bn = pn
	goto dN
iJ:
	Ah = *(*int32)(unsafe.Add(a, uint32(c)+204))
	gm = Ah
	goto iB
a6:
	goto iJ
iz:
	gg = c + 1265
	bl = o4
	gh = 5
	bm = o5
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	o6 = 0
	if base.B2i32(gi == o6)|base.B2i32(gh == o6) != 0 {
		gk = bl
		gl = bm
		goto a7
	}
	if bm != gi {
		goto iL
	}
iM:
	gj = 1
	o7 = bl + gj
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(gg))))
	if o8 != 0 {
		gg = gg + gj
		bl = o7
		gh = gh - gj
		bm = o8
		goto iK
	}
	o9 = o7
	goto iA
iL:
	m.StepsLeft = b - 1
	Ac = Fn10497(m, bm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ad = Fn10497(m, gi)
	a = m.M
	b = m.StepsLeft
	if Ac != Ad {
		gk = bl
		gl = bm
		goto a7
	}
	goto iM
a8:
	Ai = int32(*(*int8)(unsafe.Add(a, uint32(cN))))
	pd = cN
	pe = Ai
	pf = pc
	goto iE
iD:
	pc = 0
	goto a8
iF:
	gq = pd + 1
	pi = ph
	pj = pg
iN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pk = 10
	pl = pj*pk - pi
	Aj = int32(*(*int8)(unsafe.Add(a, uint32(gq))))
	pm = Aj - 48
	if uint32(pm) < uint32(pk) {
		gq = gq + 1
		pi = pm
		pj = pl
		goto iN
	}
	gr = pl
	goto iG
iH:
	pn = 0 - gr
	goto iI
dO:
	gu = 1
	bo = bn
	goto am
dR:
	Al = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1264)) = uint8(Al)
	goto dS
an:
	gw = 0
	m.StepsLeft = b - 1
	As = Fn3135(m, f, gw, gw, gw)
	a = m.M
	b = m.StepsLeft
	At = m.ExcPending
	if At != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, As)
	a = m.M
	b = m.StepsLeft
	Au = m.ExcPending
	if Au != 0 {
		goto a
	}
	Av = *(*int32)(unsafe.Add(a, uint32(c)+204))
	T = Av
	goto D
dT:
	T = 0
	goto D
dU:
	base.MemoryCopy(m, pu, c+1264, T)
	goto dV
iO:
	AU = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if AU != 0 {
		goto iP
	}
iQ:
	if gu&1 != 0 {
		goto iR
	}
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1401)))
	if AZ != 1 {
		V = J
		g = f
		ad = d
		ae = I
		af = u
		goto h
	}
iS:
	if gf&base.B2i32(d4 < 2) != 0 {
		V = J
		g = f
		ad = d
		ae = I
		af = u
		goto h
	}
	pF = 0
	pG = *(*int32)(unsafe.Add(a, uint32(c)+1404))
	if base.B2i32(j == pF)|base.B2i32(pG == pF) != 0 {
		goto a9
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A0 == 0 {
		goto a9
	}
	cT = 0
	m.StepsLeft = b - 1
	Fn3125(m, l4, 6, cT, pG, cT, cT, cT)
	a = m.M
	b = m.StepsLeft
	A1 = m.ExcPending
	if A1 != 0 {
		goto a
	}
a9:
	m.StepsLeft = b - 1
	A2 = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	A3 = m.ExcPending
	if A3 != 0 {
		goto a
	}
	pH = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if pH != 0 {
		goto iT
	}
iU:
	l = *(*int32)(unsafe.Add(a, uint32(c)+1404))
	if l != 0 {
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 1264
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 60, 8461138, c+16)
	a = m.M
	b = m.StepsLeft
	BC = m.ExcPending
	if BC != 0 {
		goto a
	}
	cU = J
	cV = I
	cW = u
	goto E
o:
	goto iO
dW:
	m.StepsLeft = b - 1
	Fn4930(m, bq)
	a = m.M
	b = m.StepsLeft
	AD = m.ExcPending
	if AD != 0 {
		goto a
	}
	goto dX
ba:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+208))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if gy != 0 {
		goto iW
	}
	gA = cS
iX:
	m.StepsLeft = b - 1
	AQ = Fn5011(m, c+1416, gA, 0)
	a = m.M
	b = m.StepsLeft
	AR = m.ExcPending
	if AR != 0 {
		goto a
	}
	pA = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	AS = *(*int32)(unsafe.Add(a, uint32(pA)+12))
	pB = gA
	pC = pA
	pD = AS
iY:
	if cS != 0 {
		goto iZ
	}
i0:
	AT = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	*(*int32)(unsafe.Add(a, uint32(AT)+12)) = pB
	bq = k
	goto ao
d1:
	if pw != 0 {
		J = k
		goto o
	}
	goto ba
dZ:
	if base.B2i32(gx == 9)|base.B2i32(gx == 32) != 0 {
		qE = 8719349
		goto aB
	}
	px = c + 208
	AN = *(*int32)(unsafe.Add(a, uint32(px)))
	ac = AN + k - 1
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if uint32(ac) < uint32(k) {
		goto i2
	}
	switch cQ - 9 {
	case 0:
		goto O
	case 1, 4:
		goto i3
	case 2, 3:
		goto i4
	default:
	}
	if cQ == 32 {
		goto O
	}
i4:
	cR = ac + 1
bb:
	AO = 0
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(AO)
	*(*int32)(unsafe.Add(a, uint32(px))) = cR - k
	goto ba
ap:
	AG = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if AG == 0 {
		J = k
		goto o
	}
	pw = 1
	goto d0
dY:
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if AF == 10 {
		goto ap
	}
	qE = 8719409
	goto aB
O:
	br = ac - 1
i5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(br) < uint32(k) {
		goto bc
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if base.B2i32(py != 32)&base.B2i32(py != 9) != 0 {
		goto bc
	}
	br = br - 1
	goto i5
i2:
	if base.B2i32(cQ == 9)|base.B2i32(cQ == 32) != 0 {
		goto O
	}
	cR = ac + 1
	goto bb
i3:
	ac = ac - 1
	goto i1
i6:
	cR = br + 1
	goto bb
bc:
	goto i6
iW:
	pz = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	gz = pz + cS
	AP = *(*int32)(unsafe.Add(a, uint32(c)+1420))
	if uint32(gz) < uint32(AP) {
		pB = gz
		pC = gy
		pD = pz
		goto iY
	}
	gA = gz
	goto iX
iZ:
	base.MemoryCopy(m, pC+pD+16, k, cS)
	goto i0
iP:
	pE = 0
	m.StepsLeft = b - 1
	AV = Fn2768(m, l0, f, l4, l3, c+1416, pE, pE, bo, l7, c+1392)
	a = m.M
	b = m.StepsLeft
	AW = m.ExcPending
	if AW != 0 {
		goto a
	}
	goto iQ
iR:
	AX = *(*int32)(unsafe.Add(a, uint32(c)+1404))
	if AX == 0 {
		V = J
		g = f
		ad = d
		ae = I
		af = u
		goto h
	}
	AY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1401)))
	if AY&1 != 0 {
		goto iS
	}
	V = J
	g = f
	ad = d
	ae = I
	af = u
	goto h
iT:
	m.StepsLeft = b - 1
	Fn1384(m, pH)
	a = m.M
	b = m.StepsLeft
	A4 = m.ExcPending
	if A4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1392)) = 0
	goto iU
iV:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 0
	pI = *(*int32)(unsafe.Add(a, uint32(c)+1408))
	if 8 <= uint32(pI) {
		goto i7
	}
i8:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 0
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Bp != 47 {
		goto i9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1404)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = l
P:
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aj != 0 {
		goto ja
	}
	if g0 == 80 {
		goto aI
	}
jb:
	Bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	By = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = g0
	Bz = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Bz
	p9 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = By + p9
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Bx + p9
	m.StepsLeft = b - 1
	BA = Fn4445(m, c+208, 0, 8454700, c+80)
	a = m.M
	b = m.StepsLeft
	BB = m.ExcPending
	if BB != 0 {
		goto a
	}
	goto aH
r:
	*(*int32)(unsafe.Add(a, uint32(c)+1404)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l
	g1 = l
	goto aC
i7:
	pJ = 8682348
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if pK != 0 {
		goto jc
	}
	pO = pJ
jd:
	gF = pO
	gG = 0
bd:
	m.StepsLeft = b - 1
	A7 = Fn10497(m, gG)
	a = m.M
	b = m.StepsLeft
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	m.StepsLeft = b - 1
	A9 = Fn10497(m, A8)
	a = m.M
	b = m.StepsLeft
	if A7-A9 == 0 {
		goto r
	}
	pP = 8682207
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if pQ != 0 {
		goto je
	}
	pU = pP
jf:
	gL = pU
	gM = 0
be:
	m.StepsLeft = b - 1
	Bc = Fn10497(m, gM)
	a = m.M
	b = m.StepsLeft
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	m.StepsLeft = b - 1
	Be = Fn10497(m, Bd)
	a = m.M
	b = m.StepsLeft
	if Bc-Be == 0 {
		goto r
	}
	pV = 8682356
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if pW != 0 {
		goto jg
	}
	p0 = pV
jh:
	gR = p0
	gS = 0
bf:
	m.StepsLeft = b - 1
	Bh = Fn10497(m, gS)
	a = m.M
	b = m.StepsLeft
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	m.StepsLeft = b - 1
	Bj = Fn10497(m, Bi)
	a = m.M
	b = m.StepsLeft
	if Bh-Bj == 0 {
		goto r
	}
	p1 = 8682216
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if p2 != 0 {
		goto ji
	}
	p6 = p1
jj:
	gX = p6
	gY = 0
bg:
	m.StepsLeft = b - 1
	Bm = Fn10497(m, gY)
	a = m.M
	b = m.StepsLeft
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	m.StepsLeft = b - 1
	Bo = Fn10497(m, Bn)
	a = m.M
	b = m.StepsLeft
	if Bm-Bo == 0 {
		goto r
	}
	goto i8
jc:
	gB = l + 1
	bs = pJ
	gC = 6
	bt = pK
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	pL = 0
	if base.B2i32(gD == pL)|base.B2i32(gC == pL) != 0 {
		gF = bs
		gG = bt
		goto bd
	}
	if bt != gD {
		goto jl
	}
jm:
	gE = 1
	pM = bs + gE
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	if pN != 0 {
		gB = gB + gE
		bs = pM
		gC = gC - gE
		bt = pN
		goto jk
	}
	pO = pM
	goto jd
jl:
	m.StepsLeft = b - 1
	A5 = Fn10497(m, bt)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	A6 = Fn10497(m, gD)
	a = m.M
	b = m.StepsLeft
	if A5 != A6 {
		gF = bs
		gG = bt
		goto bd
	}
	goto jm
je:
	gH = l + 1
	bu = pP
	gI = 7
	bv = pQ
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	pR = 0
	if base.B2i32(gJ == pR)|base.B2i32(gI == pR) != 0 {
		gL = bu
		gM = bv
		goto be
	}
	if bv != gJ {
		goto jo
	}
jp:
	gK = 1
	pS = bu + gK
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	if pT != 0 {
		gH = gH + gK
		bu = pS
		gI = gI - gK
		bv = pT
		goto jn
	}
	pU = pS
	goto jf
jo:
	m.StepsLeft = b - 1
	Ba = Fn10497(m, bv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Bb = Fn10497(m, gJ)
	a = m.M
	b = m.StepsLeft
	if Ba != Bb {
		gL = bu
		gM = bv
		goto be
	}
	goto jp
jg:
	gN = l + 1
	bw = pV
	gO = 5
	bx = pW
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	pX = 0
	if base.B2i32(gP == pX)|base.B2i32(gO == pX) != 0 {
		gR = bw
		gS = bx
		goto bf
	}
	if bx != gP {
		goto jr
	}
js:
	gQ = 1
	pY = bw + gQ
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	if pZ != 0 {
		gN = gN + gQ
		bw = pY
		gO = gO - gQ
		bx = pZ
		goto jq
	}
	p0 = pY
	goto jh
jr:
	m.StepsLeft = b - 1
	Bf = Fn10497(m, bx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Bg = Fn10497(m, gP)
	a = m.M
	b = m.StepsLeft
	if Bf != Bg {
		gR = bw
		gS = bx
		goto bf
	}
	goto js
ji:
	gT = l + 1
	by = p1
	gU = 6
	bz = p2
jt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	p3 = 0
	if base.B2i32(gV == p3)|base.B2i32(gU == p3) != 0 {
		gX = by
		gY = bz
		goto bg
	}
	if bz != gV {
		goto ju
	}
jv:
	gW = 1
	p4 = by + gW
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	if p5 != 0 {
		gT = gT + gW
		by = p4
		gU = gU - gW
		bz = p5
		goto jt
	}
	p6 = p4
	goto jj
ju:
	m.StepsLeft = b - 1
	Bk = Fn10497(m, bz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Bl = Fn10497(m, gV)
	a = m.M
	b = m.StepsLeft
	if Bk != Bl {
		gX = by
		gY = bz
		goto bg
	}
	goto jv
i9:
	if uint32(pI) < 2 {
		goto bh
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p7 == 0 {
		goto bh
	}
	bA = p7 + 16
	m.StepsLeft = b - 1
	Bq = Fn10596(m, bA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gZ = Fn10584(m, bA, 47, Bq+1)
	a = m.M
	b = m.StepsLeft
	if gZ != bA {
		goto jw
	}
	p8 = 0
jx:
	if p8 == 0 {
		goto jy
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = gZ - bA + 1
	m.StepsLeft = b - 1
	Bt = Fn4445(m, c+204, 0, 8454923, c+128)
	a = m.M
	b = m.StepsLeft
	Bu = m.ExcPending
	if Bu != 0 {
		goto a
	}
	goto P
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l
	m.StepsLeft = b - 1
	Bv = Fn4445(m, c+204, 0, 8454954, c+96)
	a = m.M
	b = m.StepsLeft
	Bw = m.ExcPending
	if Bw != 0 {
		goto a
	}
	goto P
jw:
	p8 = gZ
	goto jx
jy:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l
	m.StepsLeft = b - 1
	Br = Fn4445(m, c+204, 0, 8454954, c+112)
	a = m.M
	b = m.StepsLeft
	Bs = m.ExcPending
	if Bs != 0 {
		goto a
	}
	goto P
ja:
	if g0 != 443 {
		goto jb
	}
	goto aI
eS:
	BQ = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = BQ
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 61, 8461162, c+32)
	a = m.M
	b = m.StepsLeft
	BR = m.ExcPending
	if BR != 0 {
		goto a
	}
	hu = d
	hv = 0
	goto aG
eT:
	g8 = 0
	goto aD
eV:
	g8 = base.B2i32(uint32(aC) < uint32(aC)) - base.B2i32(uint32(aC) < uint32(aC))
	goto aD
eW:
	hf = 0
	goto aE
eY:
	hf = base.B2i32(uint32(aD) < uint32(aD)) - base.B2i32(uint32(aD) < uint32(aD))
	goto aE
eZ:
	hg = 443
	goto e0
e1:
	qn = qm
	goto e2
e3:
	qp = qo
	goto e4
H:
	Cl = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Cl
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 61, 8461162, c+48)
	a = m.M
	b = m.StepsLeft
	Cm = m.ExcPending
	if Cm != 0 {
		goto a
	}
	hu = K
	hv = 0
	goto aG
e5:
	hh = bB + 1
	bC = qq
	hi = 6
	bD = qr
jz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	qs = 0
	if base.B2i32(hj == qs)|base.B2i32(hi == qs) != 0 {
		hl = bC
		hm = bD
		goto aF
	}
	if bD != hj {
		goto jA
	}
jB:
	hk = 1
	qt = bC + hk
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(hh))))
	if qu != 0 {
		hh = hh + hk
		bC = qt
		hi = hi - hk
		bD = qu
		goto jz
	}
	qv = qt
	goto e6
jA:
	m.StepsLeft = b - 1
	BZ = Fn10497(m, bD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B0 = Fn10497(m, hj)
	a = m.M
	b = m.StepsLeft
	if BZ != B0 {
		hl = bC
		hm = bD
		goto aF
	}
	goto jB
e7:
	qw = 8682207
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if qx != 0 {
		goto jC
	}
	qB = qw
jD:
	hr = qB
	hs = 0
bi:
	m.StepsLeft = b - 1
	B6 = Fn10497(m, hs)
	a = m.M
	b = m.StepsLeft
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	m.StepsLeft = b - 1
	B8 = Fn10497(m, B7)
	a = m.M
	b = m.StepsLeft
	if B6-B8 == 0 {
		qC = bB
		goto e9
	}
	goto e8
jC:
	hn = bB + 1
	bE = qw
	ho = 7
	bF = qx
jE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	qy = 0
	if base.B2i32(hp == qy)|base.B2i32(ho == qy) != 0 {
		hr = bE
		hs = bF
		goto bi
	}
	if bF != hp {
		goto jF
	}
jG:
	hq = 1
	qz = bE + hq
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	if qA != 0 {
		hn = hn + hq
		bE = qz
		ho = ho - hq
		bF = qA
		goto jE
	}
	qB = qz
	goto jD
jF:
	m.StepsLeft = b - 1
	B4 = Fn10497(m, bF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B5 = Fn10497(m, hp)
	a = m.M
	b = m.StepsLeft
	if B4 != B5 {
		hr = bE
		hs = bF
		goto bi
	}
	goto jG
fa:
	ht = l6&8 | 2
	goto fb
fc:
	qD = ht | 4
	goto fd
d2:
	Cs = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+4)))
	if Cs&64 != 0 {
		goto bj
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(bG)))
	qG = Ct - 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qG
	if qG != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn4930(m, bG)
	a = m.M
	b = m.StepsLeft
	Cu = m.ExcPending
	if Cu != 0 {
		goto a
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+1232)) = 0
	goto d3
d4:
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+4)))
	if Cv&64 != 0 {
		goto bk
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(bH)))
	qH = Cw - 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = qH
	if qH != 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn4930(m, bH)
	a = m.M
	b = m.StepsLeft
	Cx = m.ExcPending
	if Cx != 0 {
		goto a
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+1416)) = 0
	goto d5
d6:
	m.StepsLeft = b - 1
	Fn4930(m, V)
	a = m.M
	b = m.StepsLeft
	Cy = m.ExcPending
	if Cy != 0 {
		goto a
	}
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn4930(m, qI)
	a = m.M
	b = m.StepsLeft
	Cz = m.ExcPending
	if Cz != 0 {
		goto a
	}
	goto d9
ea:
	if jE == 0 {
		goto bl
	}
	hw = *(*int32)(unsafe.Add(a, uint32(l7)))
	CB = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	qJ = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = qJ
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = CB
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = hw
	if qJ&65280 == 0 {
		goto bl
	}
	CC = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = CC + 1
bl:
	if j == 0 {
		goto Q
	}
	qK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if qK == 0 {
		goto Q
	}
	qL = 0
	*(*int32)(unsafe.Add(a, uint32(qK)+16)) = qL
	CD = *(*int32)(unsafe.Add(a, uint32(l4)))
	qM = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	*(*int32)(unsafe.Add(a, uint32(CD)+20)) = qM
	qN = *(*int32)(unsafe.Add(a, uint32(l4)))
	CE = *(*int32)(unsafe.Add(a, uint32(qN)+12))
	*(*int32)(unsafe.Add(a, uint32(qN)+12)) = CE | 1
	CF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if CF == qL {
		goto Q
	}
	cX = 0
	m.StepsLeft = b - 1
	Fn3125(m, l4, 7, cX, cX, cX, cX, qM)
	a = m.M
	b = m.StepsLeft
	CG = m.ExcPending
	if CG != 0 {
		goto a
	}
Q:
	if l3&32 != 0 {
		goto jH
	}
jI:
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = 0
	CJ = *(*int32)(unsafe.Add(a, uint32(g)+84))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = CJ | ae
	bI = g + 66
	hx = 15
	if (bI^l2)&3 != 0 {
		goto jJ
	}
	qO = 0
	if base.B2i32(l2&3 == qO)|0 == qO {
		goto jK
	}
	W = l2
	ag = hx
	bJ = 1
	ah = bI
s:
	if bJ == 0 {
		c8 = W
		c9 = ah
		goto R
	}
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if base.B2i32(CK == 0)|base.B2i32(uint32(ag) < 4) != 0 {
		c3 = W
		c4 = ah
		c5 = ag
		goto bm
	}
	c1 = W
	c2 = ah
	hB = ag
jL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c1)))
	qX = -2139062144
	if (16843008-hC|hC)&qX != qX {
		aE = c1
		aF = c2
		aG = hB
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = hC
	hD = 4
	qY = c2 + hD
	qZ = c1 + hD
	hE = hB - hD
	if 3 < uint32(hE) {
		c1 = qZ
		c2 = qY
		hB = hE
		goto jL
	}
	c3 = qZ
	c4 = qY
	c5 = hE
bm:
	if c5 == 0 {
		c8 = c3
		c9 = c4
		goto R
	}
	aE = c3
	aF = c4
	aG = c5
k:
	c6 = aE
	c7 = aF
	q0 = aG
jM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(q1)
	if q1 == 0 {
		c8 = c6
		c9 = c7
		goto R
	}
	hF = 1
	q2 = c7 + hF
	q3 = c6 + hF
	q4 = q0 - hF
	if q4 != 0 {
		c6 = q3
		c7 = q2
		q0 = q4
		goto jM
	}
	c8 = q3
	c9 = q2
R:
	CL = 0
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(CL)
	m.StepsLeft = b - 1
	CM = Fn10596(m, c8)
	a = m.M
	b = m.StepsLeft
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if q5 != 0 {
		goto jN
	}
bn:
	q6 = *(*int32)(unsafe.Add(a, uint32(g)+120))
	q7 = *(*int32)(unsafe.Add(a, uint32(g)+116))
	if base.B2i32(j == 0)|base.B2i32(q6 <= q7) != 0 {
		n = g
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(l4)))
	if da == 0 {
		n = g
		goto b
	}
	CO = int32(*(*uint8)(unsafe.Add(a, uint32(da)+12)))
	if CO&1 == 0 {
		n = g
		goto b
	}
	CP = *(*int32)(unsafe.Add(a, uint32(da)+16))
	*(*int32)(unsafe.Add(a, uint32(da)+16)) = CP + (q6 - q7)
	hG = 0
	q8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	CQ = *(*int32)(unsafe.Add(a, uint32(q8)+16))
	CR = *(*int32)(unsafe.Add(a, uint32(q8)+20))
	m.StepsLeft = b - 1
	Fn3125(m, l4, 7, hG, hG, hG, CQ, CR)
	a = m.M
	b = m.StepsLeft
	CS = m.ExcPending
	if CS != 0 {
		goto a
	}
	n = g
	goto b
jH:
	m.StepsLeft = b - 1
	CH = Fn3129(m, g, 5, af, 0)
	a = m.M
	b = m.StepsLeft
	CI = m.ExcPending
	if CI != 0 {
		goto a
	}
	goto jI
jJ:
	c3 = l2
	c4 = bI
	c5 = hx
	goto bm
jK:
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(qP)
	if qP == 0 {
		goto jO
	}
	qQ = 14
	hy = g + 67
	cY = l2 + 1
	if base.B2i32(cY&3 == 0)|0 != 0 {
		W = cY
		ag = qQ
		bJ = 1
		ah = hy
		goto s
	}
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(qR)
	if qR == 0 {
		aE = cY
		aF = hy
		aG = qQ
		goto k
	}
	qS = 13
	hz = g + 68
	cZ = l2 + 2
	if base.B2i32(cZ&3 == 0)|0 != 0 {
		W = cZ
		ag = qS
		bJ = 1
		ah = hz
		goto s
	}
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	*(*uint8)(unsafe.Add(a, uint32(hz))) = uint8(qT)
	if qT == 0 {
		aE = cZ
		aF = hz
		aG = qS
		goto k
	}
	qU = 12
	qV = 3
	hA = g + 69
	c0 = l2 + qV
	if base.B2i32(c0&qV == 0)|0 != 0 {
		W = c0
		ag = qU
		bJ = 1
		ah = hA
		goto s
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(qW)
	if qW == 0 {
		aE = c0
		aF = hA
		aG = qU
		goto k
	}
	W = l2 + 4
	ag = 11
	bJ = 1
	ah = g + 70
	goto s
jO:
	aE = l2
	aF = bI
	aG = hx
	goto k
jN:
	m.StepsLeft = b - 1
	Fn1387(m, g+8, q5)
	a = m.M
	b = m.StepsLeft
	CN = m.ExcPending
	if CN != 0 {
		goto a
	}
	goto bn
	goto bn
}
func Fn4803(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, kM, c, kN, kO, F, kP, p, bq, br, kQ, kR, kS, at, kT, kU int32
	var kV, kW, kX, au, kY, bs, kZ, k0, bt, k1, bu, eG, k2, eH, k3, W int32
	var eI, eJ, k4, k5, k6, k7, eK, eL, k8, k9, la, bv, lb, lc, ld, le int32
	var lf, lg, lh, li, f, lj, bw, bx, lk, eM, by, bz, bA, eN, eO, eP int32
	var bB, eQ, bC, eR, eS, bD, ll, eT, lm, ln, bE, eU, lo, lp, bF, bG int32
	var lq, eV, bH, eW, av, aw, lr, eX, ls, lt, eY, bI, eZ, bJ, e0, lu int32
	var ax, lv, ay, lw, e1, lx, ly, lz, lA, lB, lC, e2, lD, lE, lF, bK int32
	var lG, lH, lI, lJ, e3, e4, lK, e5, bL, lL, lM, lN, lO, e6, lP, e7 int32
	var lQ, e8, lR, j, lS, lT, lU, lV, e9, fa, lW, lX, lY, lZ, fb, l1 int32
	var l2, l3, az, l4, bM, l5, l6, bN, l7, bO, fc, l8, fd, l9, X, fe int32
	var ff, ma, mb, fg, mc, md, fh, me, mf, mg, fi, mh, mi, mj, fj, mk int32
	var ml, mm, bP, mn, mo, mp, mq, fk, Y, k, fl, mr, ms, fm, mt, fn int32
	var mu, mv, mw, mx, my, fo, mz, fp, mA, fq, mB, mC, fr, mD, fs, ft int32
	var bQ, bR, bS, bT, mE, mF, fu, fv, bU, mG, mH, mI, mJ, mK, fw, mL int32
	var mM, fx, mN, mO, bV, mP, aA, aB, fy, fz, fA, mQ, mR, fB, mS, mT int32
	var aC, mU, fC, mV, mW, mX, bW, mY, fD, mZ, fE, m0, bX, bY, m1, m2 int32
	var fF, m3, m4, aD, fG, m5, m6, bZ, fH, fI, b0, fJ, m7, fK, b1, fL int32
	var m8, m9, fM, na, nb, aE, nc, nd, fN, l, ne, nf, ng, fO, fP, nh int32
	var b2, b3, ni, fQ, nj, fR, nk, fS, nl, nm, nn, no, b4, np, fT, nq int32
	var fU, nr, ns, nt, nu, nv, fV, fW, nw, nx, ny, nz, nA, fX, fY, fZ int32
	var nB, nC, nD, b5, nE, nF, nG, f0, nH, nI, nJ, nK, nL, nM, nN, aF int32
	var nO, nP, nQ, nR, b6, nS, nT, nU, nV, f1, nW, f2, nX, f3, f4, f5 int32
	var nY, nZ, n0, n1, n2, n3, b7, n4, n5, n6, n7, n8, b8, n9, oa, ob int32
	var oc, od, oe, f6, of, og, oh, oi, oj, ok, b9, ol, om, on, oo, op int32
	var oq, G, or, os, ot, ou, ov, ca, ow, ox, oy, oz, oA, oB, oC, oD int32
	var f7, oE, f8, oF, f9, oG, oH, oI, oJ, oK, oL, oM, oN, cb, oO, oP int32
	var oQ, cc, aG, oR, aH, H, ga, Z, aI, aJ, gb, oS, oT, gc, oU, cd int32
	var ce, gd, ge, oV, oW, gf, oX, n, gg, gh, cf, aK, cg, oY, aL, gi int32
	var oZ, o0, gj, gk, gl, I, gm, o1, o2, o3, o4, gn, o5, o6, o7, o8 int32
	var gp, gq, gr, o9, pa, aM, gs, J, pb, aN, pc, ch, pd, pe, ci, pf int32
	var cj, gt, pg, gu, ph, aa, gv, pi, pj, pk, gw, pl, pm, pn, gx, gy int32
	var aO, gz, gA, po, pp, gB, pq, gC, pr, gD, ps, pt, pu, pv, gE, pw int32
	var px, py, pz, pA, pB, pC, pD, gF, pE, gG, pF, gH, pG, pH, pI, pJ int32
	var pK, ck, pL, pM, pN, gI, pO, pP, gJ, pQ, pR, aP, ab, aQ, cl, cm int32
	var gK, cn, pS, pT, gL, pU, pV, pW, pX, pY, pZ, p0, p1, gM, p2, gN int32
	var p3, gO, p4, p5, co, gP, cp, p6, gQ, p7, gR, p8, gS, p9, qa, qb int32
	var K, gT, qc, qd, qe, gU, gV, qf, cq, ac, cr, cs, gW, gX, qg, gY int32
	var qh, aR, ct, qi, aS, gZ, cu, cv, qj, qk, ad, ql, qm, cw, aT, qn int32
	var aU, qo, g0, cx, qp, qq, g1, qr, qs, g2, cy, qt, cz, qu, qv, qw int32
	var g3, qx, g4, qy, qz, cA, qA, qB, o, t, qC, cB, qD, g5, aV, cC int32
	var aW, qE, aX, g6, qF, qG, qH, g7, qI, qJ, qK, g8, qL, qM, qN, qO int32
	var qP, g9, aY, qQ, ha, qR, qS, qT, hb, qU, qV, qW, qX, hc, qY, hd int32
	var qZ, q0, q1, cD, he, hf, hg, q2, aZ, cE, q3, hh, q4, a0, q5, hi int32
	var q6, hj, q7, hk, q8, q9, ra, hl, rb, rc, rd, re, rf, rg, rh, hm int32
	var ri, hn, rj, ho, rk, hp, rl, rm, rn, hq, ro, hr, rp, hs, rq, ht int32
	var rr, rs, rt, hu, ru, rv, rw, cF, rx, hv, hw, ry, rz, rA, hx, rB int32
	var hy, rC, rD, rE, cG, rF, hz, hA, rG, hB, rH, hC, rI, hD, rJ, rK int32
	var rL, rM, rN, rO, hE, rP, rQ, hF, rR, hG, rS, rT, rU, rV, rW, rX int32
	var rY, rZ, hH, r0, h, r1, hI, hJ, r2, r3, cH, cI, r4, hK, cJ, hL int32
	var a1, a2, r5, hM, r6, r7, hN, cK, hO, cL, hP, r8, hQ, r9, sa, sb int32
	var sc, hR, sd, se, ae, hS, sf, A, hT, sg, sh, si, sj, hU, hV, sk int32
	var hW, cM, cN, cO, sl, cP, sm, sn, hX, so, v, sp, hY, hZ, cQ, cR int32
	var cS, cT, sq, sr, h0, h1, cU, ss, st, cV, su, sv, sw, sx, sy, sz int32
	var sA, sB, cW, cX, cY, cZ, h2, a3, sC, sD, q, h3, sE, h4, r, L int32
	var af, sF, sG, sH, sI, sJ, sK, sL, sM, ag, sN, sO, sP, sQ, sR, s int32
	var c0, sS, sT, sU, B, sV, c1, h5, sW, sX, c2, c3, sY, h6, c4, h7 int32
	var a4, a5, sZ, h8, s0, s1, h9, c5, ia, c6, c7, c8, c9, s2, ib, da int32
	var db, dc, ic, id, ie, dd, ig, de, s3, s4, s5, ih, s6, s7, ii, ij int32
	var df, s8, s9, ta, tb, tc, td, te, ik, tf, tg, th, ti, tj, il, tk int32
	var im, dg, dh, tl, tm, di, dj, N, tn, in, to, tp, tq, io, tr, ts int32
	var ip, iq, tt, ir, tu, is, tv, it, tw, dk, i, tx, dl, ty, tz, tA int32
	var tB, dm, dn, tC, iu, tD, tE, tF, tG, tH, iv, tI, tJ, tK, tL, tM int32
	var tN, tO, tP, iw, a6, tQ, a7, O, ix, tR, iy, tS, a8, tT, tU, iz int32
	var a9, iA, do, tV, tW, tX, tY, dp, ba, tZ, t0, ah, t1, t2, dq, iB int32
	var iC, t3, iD, dr, ds, iE, iF, t4, iG, iH, iI, t5, iJ, t6, t7, t8 int32
	var t9, ua, iK, w, iL, iM, ub, iN, iO, dt, du, dv, iP, uc, bb, ud int32
	var iQ, ai, ue, uf, dw, ug, iR, iS, iT, uh, iU, ui, uj, uk, P, ul int32
	var iV, iW, um, un, uo, up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz int32
	var uA, uB, uC, dx, iX, iY, uD, iZ, bc, uE, uF, uG, uH, dy, uI, uJ int32
	var g, i0, Q, i1, i2, dz, i3, uK, i4, i5, dA, aj, dB, bd, i6, ak int32
	var uL, e, uM, uN, uO, uP, uQ, uR, uS, uT, i7, uU, i8, R, al, uV int32
	var uW, dC, i9, uX, uY, dD, dE, uZ, ja, dF, jb, be, bf, u0, jc, u1 int32
	var u2, jd, dG, je, dH, jf, jg, u3, jh, u4, u5, u6, u7, ji, u8, u9 int32
	var dI, jj, jk, va, jl, dJ, vb, vc, vd, ve, jm, bg, vf, vg, vh, jn int32
	var dK, am, vi, vj, jo, vk, vl, vm, vn, vo, vp, vq, vr, vs, vt, vu int32
	var vv, vw, vx, vy, vz, vA, vB, vC, vD, vE, vF, vG, vH, u, vI, vJ int32
	var C, vK, S, vL, vM, jp, vN, vO, dL, vP, vQ, jq, jr, bh, dM, vR int32
	var js, vS, vT, vU, vV, jt, vW, vX, vY, vZ, ju, v0, v1, dN, jv, jw int32
	var jx, jy, v2, v3, jz, v4, jA, an, v5, v6, dO, x, v7, v8, v9, wa int32
	var jB, jC, jD, wb, wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm, wn int32
	var jE, jF, jG, dP, dQ, wo, dR, wp, y, wq, wr, jH, jI, jJ, jK, dS int32
	var dT, dU, dV, ws, wt, jL, jM, dW, wu, wv, ww, wx, wy, jN, wz, jO int32
	var wA, jP, wB, wC, wD, dX, jQ, jR, dY, dZ, d0, d1, wE, wF, jS, jT int32
	var d2, wG, jU, jV, jW, d3, d4, d5, d6, wH, wI, jX, jY, d7, wJ, jZ int32
	var wK, d8, d9, ea, eb, wL, bi, wM, j0, wN, j1, ec, ed, ee, wO, ef int32
	var wP, wQ, wR, j2, j3, wS, wT, wU, wV, wW, wX, ao, wY, D, wZ, bj int32
	var w0, j4, w1, w2, eg, j5, w3, eh, j6, j7, w4, j8, w5, w6, w7, w8 int32
	var w9, xa, xb, ap, E, j9, xc, xd, ka, xe, ei, ej, kb, xf, ek, el int32
	var xg, xh, xi, xj, xk, xl, xm, T, em, en, eo, kc, xn, kd, xo, ke int32
	var xp, kf, xq, xr, bk, xs, bl, kg, kh, xt, xu, xv, U, ep, xw, eq int32
	var xx, xy, aq, er, bm, ki, bn, es, et, kj, xz, kk, xA, kl, xB, km int32
	var xC, xD, bo, xE, xF, xG, xH, kn, ko, eu, kp, ev, kq, xI, z, xJ int32
	var xK, xL, xM, xN, xO, kr, ks, xP, ew, ex, xQ, ey, ez, eA, kt, ku int32
	var kv, eB, kw, eC, xR, xS, xT, xU, kx, xV, xW, xX, ky, xY, xZ, x0 int32
	var x1, x2, x3, kz, x4, x5, x6, kA, x7, x8, x9, ya, yb, yc, yd, bp int32
	var ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, kB, yp, yq, yr, kC int32
	var ys, yt, eD, yu, yv, yw, kD, yx, kE, yy, kF, yz, yA, yB, yC, yD int32
	var kG, V, kH, kI, yE, yF, kJ, yG, yH, yI, yJ, yK, yL int32
	var yM, kK, ar, eE, yN, yO, as, eF, yP, yQ, kL int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lo, mc, mu, mM, mQ, mS, nZ, n2, og, oj, oJ, oM, o1, pB, pD, pJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pO, qo, rd, rg, rv, r2, r9, sW, td, uP, uX, wm, xh, x7, yb, yl
	_, _ = yp, yA
	d = 0
	kM = m.G0
	c = kM - 592
	m.G0 = c
	if l0 == d {
		goto f
	}
	kN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = kN
	kO = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if kO&1 == 0 {
		goto C
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if base.B2i32(F == 70)|base.B2i32(F == 132)|(base.B2i32(F == 138)|base.B2i32(F == 279))|(base.B2i32(F == 539)|base.B2i32(F == 776)) != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4813(m, 0)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
C:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch p - 262 {
	case 0:
		goto aJ
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 18:
		goto h
	case 14:
		goto aK
	case 15:
		goto aL
	case 16:
		goto aM
	case 17:
		goto aN
	case 19:
		goto aO
	case 20:
		goto aP
	case 21:
		goto aQ
	case 22:
		goto aR
	case 23, 24:
		goto aS
	default:
	}
	switch p - 532 {
	case 0:
		goto aT
	case 1:
		goto aU
	case 2:
		goto aV
	case 3, 5, 8, 9, 11, 12:
		goto h
	case 4:
		goto aW
	case 6:
		goto aX
	case 7:
		goto aY
	case 10:
		goto aZ
	case 13:
		goto a0
	default:
	}
	switch p - 68 {
	case 0, 2:
		goto a1
	case 1:
		goto h
	case 3:
		goto a2
	default:
	}
	switch p - 772 {
	case 0:
		goto a3
	case 1, 3:
		goto h
	case 2:
		goto a4
	case 4:
		goto a5
	default:
	}
	switch p - 1024 {
	case 0:
		goto a6
	case 1:
		goto a7
	case 2:
		goto a8
	default:
	}
	switch p - 132 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	switch p - 139 {
	case 0:
		goto bb
	case 1, 2, 3:
		goto h
	case 4:
		goto bc
	default:
	}
	switch p - 518 {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
h:
	hE = c + 568
	m.StepsLeft = b - 1
	Fn4814(m, hE, l0)
	a = m.M
	b = m.StepsLeft
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4843(m, hE)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
b:
	yD = *(*int32)(unsafe.Add(a, _consts[42]))
	kG = yD
bf:
	if kG == 0 {
		goto f
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if base.B2i32(V == 70)|base.B2i32(V == 132)|(base.B2i32(V == 138)|base.B2i32(V == 279))|(base.B2i32(V == 539)|base.B2i32(V == 776)) != 0 {
		goto f
	}
	kH = *(*int32)(unsafe.Add(a, _consts[43]))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+64))
	if kI != 0 {
		goto bg
	}
D:
	m.StepsLeft = b - 1
	kJ = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	yG = m.ExcPending
	if yG != 0 {
		goto a
	}
	yH = 105
	*(*uint8)(unsafe.Add(a, uint32(kJ)+24)) = uint8(yH)
	yI = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(kJ)+16)) = yI
f:
	m.G0 = c + 592
	m.StepsLeft = b
	return
E:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8444941, 0)
	a = m.M
	b = m.StepsLeft
	yL = m.ExcPending
	if yL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8417428, 0)
	a = m.M
	b = m.StepsLeft
	yK = m.ExcPending
	if yK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8395144, 0)
	a = m.M
	b = m.StepsLeft
	yJ = m.ExcPending
	if yJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
a3:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	wZ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	m.StepsLeft = b - 1
	bj = Fn4981(m, 4, wZ, 0)
	a = m.M
	b = m.StepsLeft
	w0 = m.ExcPending
	if w0 != 0 {
		goto a
	}
	j4 = *(*int32)(unsafe.Add(a, _consts[44]))
	w1 = *(*int32)(unsafe.Add(a, _consts[45]))
	w2 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if w2|ao == 0 {
		goto bh
	}
	eg = *(*int32)(unsafe.Add(a, _consts[46]))
	if eg == 0 {
		goto s
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(eg)+20))
	w3 = *(*int32)(unsafe.Add(a, uint32(eg)+16))
	eh = w3 + j5*24 - 16
	j6 = j5 + 1
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = j6 - 1
	if j7 == 0 {
		goto s
	}
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	j8 = eh - 24
	if w4 == 0 {
		eh = j8
		j6 = j7
		goto bi
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(j8+16)))
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)+4))
	w7 = *(*int32)(unsafe.Add(a, _consts[43]))
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)+64))
	if w6 != w8 {
		goto s
	}
	m.StepsLeft = b - 1
	w9 = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	xa = m.ExcPending
	if xa != 0 {
		goto a
	}
	xb = 0
	*(*uint8)(unsafe.Add(a, uint32(w9)+24)) = uint8(xb)
s:
	ap = *(*int32)(unsafe.Add(a, _consts[43]))
	E = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	j9 = E + 1
	*(*int32)(unsafe.Add(a, uint32(ap)+92)) = j9
	xc = *(*int32)(unsafe.Add(a, uint32(ap)+64))
	xd = *(*int32)(unsafe.Add(a, uint32(ap)+100))
	m.StepsLeft = b - 1
	ka = Fn4983(m, xd, 16, j9, 0)
	a = m.M
	b = m.StepsLeft
	xe = m.ExcPending
	if xe != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+100)) = ka
	ei = ka + E<<4
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ei)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ei))) = xc
	if ao != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, _consts[44])) = E
	m.StepsLeft = b - 1
	Fn4803(m, wY)
	a = m.M
	b = m.StepsLeft
	xj = m.ExcPending
	if xj != 0 {
		goto a
	}
	xk = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if xk != 0 {
		goto bl
	}
bm:
	T = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(em) <= uint32(T) {
		goto bn
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D+12+T<<2)))
	xs = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	kg = 0
	kh = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if kh != 0 {
		goto bo
	}
	U = kg
	ep = em
bp:
	xw = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	m.StepsLeft = b - 1
	eq = Fn4981(m, 4, xw-1, 0)
	a = m.M
	b = m.StepsLeft
	xx = m.ExcPending
	if xx != 0 {
		goto a
	}
	xy = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = xy
	aq = T + 1
	er = 0
	bm = kg
	ki = -1
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if uint32(bn) <= uint32(er) {
		goto br
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bm+(bl+12))))
	xE = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	if xE != 64 {
		goto F
	}
	xF = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+2)))
	if xF == 0 {
		goto bs
	}
	xG = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	m.StepsLeft = b - 1
	xH = Fn4768(m, xG)
	a = m.M
	b = m.StepsLeft
	kn = xH
bt:
	if kn != 0 {
		goto F
	}
	ko = *(*int32)(unsafe.Add(a, _consts[43]))
	eu = *(*int32)(unsafe.Add(a, uint32(ko)+64))
	kp = 1
	ev = er + kp
	kq = ev - kp
	if kq|T == 0 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	z = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	xJ = m.ExcPending
	if xJ != 0 {
		goto a
	}
	xK = 363
	*(*uint16)(unsafe.Add(a, uint32(z)+24)) = uint16(xK)
	m.StepsLeft = b - 1
	xL = Fn4794(m, bo)
	a = m.M
	b = m.StepsLeft
	xM = m.ExcPending
	if xM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	xN = Fn4862(m, xL)
	a = m.M
	b = m.StepsLeft
	xO = m.ExcPending
	if xO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = xN
	kr = *(*int32)(unsafe.Add(a, _consts[43]))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+56))
	*(*int32)(unsafe.Add(a, uint32(kr)+56)) = ks + 4
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ks
	if U != 0 {
		goto bw
	}
	xU = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+27)) = uint8(xU)
	kx = -1
bx:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = kx
	if base.B2i32(aq != ep)|base.B2i32(bn != ev) == 0 {
		goto by
	}
bz:
	if bn != ev {
		goto bA
	}
bB:
	er = kq + 1
	bm = bm + 4
	ki = eu
	goto bq
aX:
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jF = *(*int32)(unsafe.Add(a, _consts[42]))
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dP = jE + 12
	dQ = d
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wo = *(*int32)(unsafe.Add(a, uint32(jE)+8))
	if uint32(dQ) < uint32(wo) {
		goto bD
	}
	if jG == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4803(m, jG)
	a = m.M
	b = m.StepsLeft
	wT = m.ExcPending
	if wT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = jF
	kG = jF
	goto bf
a1:
	m.StepsLeft = b - 1
	wm = Fn4800(m, 0, l0, 1)
	a = m.M
	b = m.StepsLeft
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	goto b
a8:
	u = *(*int32)(unsafe.Add(a, _consts[47]))
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+19)))
	if vI&16 != 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8443329, 0)
	a = m.M
	b = m.StepsLeft
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	g = *(*int32)(unsafe.Add(a, _consts[47]))
	i0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if i0&268435456 == 0 {
		goto bF
	}
	vo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = vo
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8450772, c+336)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ub = *(*int32)(unsafe.Add(a, uint32(iK)+8))
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	iO = 36
	dt = iK + 12
	du = ub
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if du == 0 {
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(dt)))
	iP = *(*int32)(unsafe.Add(a, uint32(dv)+16))
	uc = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	m.StepsLeft = b - 1
	bb = Fn4751(m, uc+8)
	a = m.M
	b = m.StepsLeft
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	iQ = 0
	if iP == iQ {
		dw = iQ
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(iP)+8))
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if ue&64 != 0 {
		dw = ai
		goto H
	}
	uf = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = uf + 1
	dw = ai
H:
	kK = 0
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = kK
	if iL != 0 {
		goto bH
	}
	iS = 0
	eE = kK
bI:
	if base.B2i32(iN&iO != iO) == 0 {
		goto bJ
	}
	iT = c + 568
	m.StepsLeft = b - 1
	Fn4784(m, iT, dv+12, 0)
	a = m.M
	b = m.StepsLeft
	uh = m.ExcPending
	if uh != 0 {
		goto a
	}
	iU = 0
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if base.B2i32(iS&33554431 == iU)|base.B2i32(ui == 11) == iU {
		goto bK
	}
bL:
	yO = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = yO
	m.StepsLeft = b - 1
	P = Fn782(m, w, bb, c+568, iN, dw, c+360)
	a = m.M
	b = m.StepsLeft
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	if iM == 0 {
		goto I
	}
	iV = P + 20
	iW = 0
	m.StepsLeft = b - 1
	Fn4808(m, iV, iM, iW, 16, iW)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	un = *(*int32)(unsafe.Add(a, uint32(P)+20))
	m.StepsLeft = b - 1
	uo = Fn244(m, un, 8587030, 10, 0)
	a = m.M
	b = m.StepsLeft
	if uo != 0 {
		goto bM
	}
bN:
	ur = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.StepsLeft = b - 1
	us = Fn244(m, ur, 8565273, 8, 0)
	a = m.M
	b = m.StepsLeft
	if us == 0 {
		goto I
	}
	ut = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ut | 268435456
	uu = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = uu&-16781313 | 16777216
I:
	dt = dt + 4
	du = du - 1
	goto bG
aY:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, _consts[47]))
	tx = *(*int32)(unsafe.Add(a, uint32(i)+292))
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	tz = *(*int32)(unsafe.Add(a, uint32(i)+276))
	m.StepsLeft = b - 1
	tA = Fn4979(m, tx, (ty+tz)<<3)
	a = m.M
	b = m.StepsLeft
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+292)) = tA
	dm = dl + 12
	dn = d
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tC = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	if uint32(dn) < uint32(tC) {
		goto bP
	}
	if dk == 0 {
		goto b
	}
	a6 = 0
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	if uint32(tQ) <= uint32(a6) {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(dk+12+a6<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if tR == 540 {
		goto bR
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+2)))
	if dp&16 != 0 {
		goto bS
	}
	if dp&64 != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	ba = Fn4952(m)
	a = m.M
	b = m.StepsLeft
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4857(m, ix, ba)
	a = m.M
	b = m.StepsLeft
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = dp
	if O == 0 {
		goto bU
	}
	ah = *(*int32)(unsafe.Add(a, uint32(O)+8))
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if t1&64 != 0 {
		dq = ah
		goto J
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = t2 + 1
	dq = ah
J:
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = dq
	iB = ba
	iC = 296
bV:
	t3 = *(*int32)(unsafe.Add(a, _consts[47]))
	iD = iC + t3
	dr = *(*int32)(unsafe.Add(a, uint32(iD)))
	if dr == 0 {
		goto bW
	}
	ds = dr
	iE = -1
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = iE + 1
	t4 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if t4 != 0 {
		ds = ds + 4
		iE = iF
		goto bX
	}
	iG = iF
bY:
	iH = iG << 2
	m.StepsLeft = b - 1
	iI = Fn4979(m, dr, iH+8)
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	iJ = iI + iH
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iB
	*(*int32)(unsafe.Add(a, uint32(iJ+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(iD))) = iI
	a6 = a6 + 1
	goto bQ
a2:
	it = 0
	m.StepsLeft = b - 1
	Fn4802(m, it, l0, it)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	goto b
a0:
	il = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	tk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	im = *(*int32)(unsafe.Add(a, uint32(tk)+8))
	dg = il + 12
	dh = d
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tl = *(*int32)(unsafe.Add(a, uint32(il)+8))
	if uint32(tl) <= uint32(dh) {
		goto b
	}
	tm = *(*int32)(unsafe.Add(a, uint32(im)+12))
	di = *(*int32)(unsafe.Add(a, uint32(dg)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+8))
	N = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	tn = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.StepsLeft = b - 1
	in = Fn4856(m, im+16, tm, N+16, tn)
	a = m.M
	b = m.StepsLeft
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if tp&64 != 0 {
		goto K
	}
	tq = *(*int32)(unsafe.Add(a, uint32(N)))
	io = tq - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = io
	if io != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn4930(m, N)
	a = m.M
	b = m.StepsLeft
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
K:
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = in
	ts = *(*int32)(unsafe.Add(a, uint32(in)+4))
	if ts&64 != 0 {
		goto b0
	}
	ip = 262
b1:
	*(*int32)(unsafe.Add(a, uint32(dj)+16)) = ip
	m.StepsLeft = b - 1
	iq = Fn591(m, 143, di)
	a = m.M
	b = m.StepsLeft
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if ir != 0 {
		goto b2
	}
	tu = int32(*(*uint16)(unsafe.Add(a, uint32(di)+2)))
	is = tu
b3:
	*(*uint16)(unsafe.Add(a, uint32(iq)+2)) = uint16(is)
	m.StepsLeft = b - 1
	Fn4855(m, iq)
	a = m.M
	b = m.StepsLeft
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	dg = dg + 4
	dh = dh + 1
	goto bZ
bc:
	m.StepsLeft = b - 1
	Fn4855(m, l0)
	a = m.M
	b = m.StepsLeft
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	goto b
bb:
	cW = d
	cX = d
	cY = d
	cZ = l0 + 12
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(cW) < uint32(h2) {
		goto b5
	}
	if cY == 0 {
		goto b
	}
	if 3 <= uint32(h2) {
		goto b6
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = df
	s8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4808(m, c+544, s8, df, 64, df)
	a = m.M
	b = m.StepsLeft
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	ta = 210
	*(*uint8)(unsafe.Add(a, uint32(cX)+24)) = uint8(ta)
	tb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(tb)
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = 13
	tc = *(*int32)(unsafe.Add(a, uint32(c)+544))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = tc
	m.StepsLeft = b - 1
	td = Fn4854(m, c+568)
	a = m.M
	b = m.StepsLeft
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, _consts[43]))
	tf = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	*(*int32)(unsafe.Add(a, uint32(ik)+4)) = tf | 268435456
	goto b
aZ:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	sf = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if sf == 0 {
		goto b7
	}
	if ae == 0 {
		goto b8
	}
	sh = *(*int32)(unsafe.Add(a, _consts[49]))
	if sh == 0 {
		goto b9
	}
ca:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8579327, 0)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	rW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+8))
	rY = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if rY == 1 {
		goto cb
	}
cc:
	hH = *(*int32)(unsafe.Add(a, _consts[50]))
	r0 = *(*int32)(unsafe.Add(a, uint32(hH)+12))
	m.StepsLeft = b - 1
	h = Fn4766(m, 10399200, 24, hH+16, r0, 0)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, _consts[51]))
	hJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hJ == 0 {
		goto cd
	}
	cH = hJ
ce:
	cI = *(*int32)(unsafe.Add(a, uint32(hI)+16))
	r4 = *(*int32)(unsafe.Add(a, uint32(hI)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(cI+(r4|cH)<<2)))
	if hK == -1 {
		goto L
	}
	cJ = hK + cI
	hL = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	if hL == h {
		cL = cJ
		goto M
	}
	a1 = cJ
	a2 = hL
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if base.B2i32(a2 == 0)|base.B2i32(r5 != cH) != 0 {
		goto N
	}
	hM = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	r6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if hM != r6 {
		goto N
	}
	m.StepsLeft = b - 1
	r7 = Fn10583(m, a2+16, h+16, hM)
	a = m.M
	b = m.StepsLeft
	if r7 == 0 {
		cL = a1
		goto M
	}
N:
	hN = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if hN == -1 {
		goto L
	}
	cK = hN + cI
	hO = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	if hO != h {
		a1 = cK
		a2 = hO
		goto cf
	}
	cL = cK
M:
	hP = cL
cg:
	if hP == 0 {
		goto ch
	}
ci:
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if sb&64 != 0 {
		goto b
	}
	sc = *(*int32)(unsafe.Add(a, uint32(h)))
	hR = sc - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = hR
	if hR != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	goto b
aQ:
	m.StepsLeft = b - 1
	Fn4814(m, 0, l0)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	goto b
aJ:
	m.StepsLeft = b - 1
	Fn4852(m, l0)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	goto b
bd:
	hG = c + 568
	m.StepsLeft = b - 1
	Fn4851(m, hG, l0, 1, 0)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4843(m, hG)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	goto f
be:
	hF = 0
	m.StepsLeft = b - 1
	Fn4850(m, hF, l0, hF)
	a = m.M
	b = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	goto f
cj:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8558777, 0)
	a = m.M
	b = m.StepsLeft
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8558832, 0)
	a = m.M
	b = m.StepsLeft
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8627762, c)
	a = m.M
	b = m.StepsLeft
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8523417, 0)
	a = m.M
	b = m.StepsLeft
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8444922, 0)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	if p == 285 {
		goto co
	}
	hD = 8535609
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = hD
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8580199, c+112)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if p == 285 {
		goto cq
	}
	hC = 8535609
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hC
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8439919, c+96)
	a = m.M
	b = m.StepsLeft
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	if p == 285 {
		goto ct
	}
	hB = 8535609
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hB
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8403547, c+16)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l
	if l == 1 {
		goto cw
	}
	hz = 8461380
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hz
	if fO == 285 {
		goto cy
	}
	hA = 8535609
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hA
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8454677, c+80)
	a = m.M
	b = m.StepsLeft
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8444941, 0)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gT = c + 568
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4814(m, gT, qc)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4839(m, 70, gT, 1)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, _consts[43]))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+44))
	*(*int32)(unsafe.Add(a, uint32(gU)+44)) = gV + 1
	qf = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(qf)
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = gV
	cq = K + 12
	ac = 0
	cr = d
	cs = cq
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cr) < uint32(gW) {
		goto cC
	}
	cw = -1
	aT = ac & 255
	if aT == 0 {
		o = d
		t = cw
		goto e
	}
	qn = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if qn&1 != 0 {
		o = d
		t = cw
		goto e
	}
	aU = 4
	qo = base.B2i32(aT == aU)
	if aT == aU {
		goto cD
	}
	g0 = 1
cE:
	if uint32(gW) <= uint32(g0) {
		o = d
		t = cw
		goto e
	}
	m.StepsLeft = b - 1
	cx = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	qq = *(*int32)(unsafe.Add(a, uint32(K)+8))
	g1 = 0
	m.StepsLeft = b - 1
	Fn4504(m, cx, qq, g1, g1)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = cx
	qs = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(qs)
	if aT == aU {
		goto cF
	}
	g2 = 188
cG:
	m.StepsLeft = b - 1
	cy = Fn4776(m, 0, g2, c+568, c+512)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, _consts[43]))
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+25)))
	if qu != 1 {
		cA = cz
		goto Q
	}
	qv = *(*int32)(unsafe.Add(a, uint32(cz)+124))
	qw = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	g3 = qv + qw<<4
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(g3)+9)))
	if qx == 0 {
		cA = cz
		goto Q
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	qy = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = qy + 1
	qz = *(*int32)(unsafe.Add(a, _consts[43]))
	cA = qz
Q:
	qA = *(*int32)(unsafe.Add(a, uint32(cA)+68))
	qB = base.I32_div_s(cy-qA, int32(28))
	o = cx
	t = qB
e:
	qC = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	cB = Fn4981(m, 4, qC, 0)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	g5 = 0
	aV = g5
	cC = g5
	aW = d
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qE = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cC) < uint32(qE) {
		goto cI
	}
	hf = 0
	m.StepsLeft = b - 1
	hg = Fn4838(m, hf)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	aZ = hf
	cE = 0
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cE) < uint32(q3) {
		goto cK
	}
	if aW&1 != 0 {
		goto R
	}
	hq = *(*int32)(unsafe.Add(a, _consts[43]))
	ro = *(*int32)(unsafe.Add(a, uint32(hq)+68))
	hr = ro + hg*28
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+24)))
	if rp == 42 {
		goto cL
	}
	hs = 8
cM:
	rq = *(*int32)(unsafe.Add(a, uint32(hq)+64))
	*(*int32)(unsafe.Add(a, uint32(hr+hs))) = rq
	if o == 0 {
		goto R
	}
	ht = *(*int32)(unsafe.Add(a, _consts[43]))
	rr = *(*int32)(unsafe.Add(a, uint32(ht)+68))
	rs = *(*int32)(unsafe.Add(a, uint32(ht)+64))
	*(*int32)(unsafe.Add(a, uint32(rr+t*28)+16)) = rs
R:
	rt = *(*int32)(unsafe.Add(a, _consts[43]))
	hu = *(*int32)(unsafe.Add(a, uint32(rt)+64))
	ru = *(*int32)(unsafe.Add(a, _consts[53]))
	rv = 12715576
	rw = *(*int32)(unsafe.Add(a, _consts[54]))
	cF = ru + rw*20
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = hu
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = hu
	rx = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	*(*int32)(unsafe.Add(a, _consts[54])) = rx
	m.StepsLeft = b - 1
	Fn417(m, 12715448)
	a = m.M
	b = m.StepsLeft
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if hv&6 != 0 {
		goto cN
	}
	if hv != 1 {
		goto l
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+585)))
	if rA == 0 {
		goto l
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c)+576))
	rB = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = rB - 1
	*(*int32)(unsafe.Add(a, uint32(hx))) = hy
	if hy != 0 {
		goto l
	}
	rC = *(*int32)(unsafe.Add(a, uint32(c)+576))
	m.StepsLeft = b - 1
	Fn4646(m, rC)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn4930(m, cB)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	goto b
ba:
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 <= uint32(gJ) {
		goto cO
	}
	aP = d
cP:
	ab = d
	aQ = d
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ab) < uint32(cl) {
		goto cR
	}
	if uint32(cl) < 2 {
		goto b
	}
	co = 0
	gP = cl
	cp = aP
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(co) < uint32(gP-1) {
		goto cT
	}
	m.StepsLeft = b - 1
	Fn4930(m, aP)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	goto b
a7:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if base.B2i32(uint32(ga-512) < 4)|base.B2i32(ga == 256) != 0 {
		goto cU
	}
cV:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	gd = base.B2i32(uint32(ce-768) < 3) | base.B2i32(ce == 516) | base.B2i32(ce == 550)
cW:
	if aH == 0 {
		goto S
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if ge != 129 {
		goto cX
	}
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8417874, 0)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	oo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	op = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = c + 568
	or = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4842(m, G, or)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4843(m, G)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ou = Fn4838(m, 0)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	ca = 0
	m.StepsLeft = b - 1
	Fn4839(m, ca, ca, ca)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	ox = *(*int32)(unsafe.Add(a, _consts[43]))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+64))
	m.StepsLeft = b - 1
	Fn4803(m, oq)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, _consts[43]))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+64))
	m.StepsLeft = b - 1
	Fn4842(m, G, op)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4843(m, G)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[43]))
	oE = *(*int32)(unsafe.Add(a, uint32(f7)+68))
	f8 = oE + ou*28
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+24)))
	if oF == 42 {
		goto cY
	}
	f9 = 8
cZ:
	oG = *(*int32)(unsafe.Add(a, uint32(f7)+64))
	*(*int32)(unsafe.Add(a, uint32(f8+f9))) = oG
	m.StepsLeft = b - 1
	Fn4842(m, G, oo)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4813(m, 0)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oJ = Fn4840(m, 44, G, oy)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	oL = *(*int32)(unsafe.Add(a, _consts[53]))
	oM = 12715576
	oN = *(*int32)(unsafe.Add(a, _consts[54]))
	cb = oL + oN*20
	oO = *(*int32)(unsafe.Add(a, _consts[43]))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+64))
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = oP
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = oB
	oQ = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	*(*int32)(unsafe.Add(a, _consts[54])) = oQ
	m.StepsLeft = b - 1
	Fn417(m, 12715448)
	a = m.M
	b = m.StepsLeft
	goto b
aV:
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b8 = 0
	m.StepsLeft = b - 1
	Fn4839(m, b8, b8, b8)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	oa = *(*int32)(unsafe.Add(a, _consts[43]))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+64))
	m.StepsLeft = b - 1
	Fn4803(m, n8)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	od = *(*int32)(unsafe.Add(a, _consts[43]))
	oe = *(*int32)(unsafe.Add(a, uint32(od)+64))
	f6 = c + 568
	m.StepsLeft = b - 1
	Fn4814(m, f6, n7)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	og = Fn4840(m, 44, f6, ob)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	oi = *(*int32)(unsafe.Add(a, _consts[53]))
	oj = 12715576
	ok = *(*int32)(unsafe.Add(a, _consts[54]))
	b9 = oi + ok*20
	ol = *(*int32)(unsafe.Add(a, _consts[43]))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+64))
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = om
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = oe
	on = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	*(*int32)(unsafe.Add(a, _consts[54])) = on
	m.StepsLeft = b - 1
	Fn417(m, 12715448)
	a = m.M
	b = m.StepsLeft
	goto b
aU:
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	nQ = Fn4838(m, 0)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	b6 = 0
	m.StepsLeft = b - 1
	Fn4839(m, b6, b6, b6)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	nT = *(*int32)(unsafe.Add(a, _consts[43]))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+64))
	m.StepsLeft = b - 1
	Fn4803(m, nP)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[43]))
	nW = *(*int32)(unsafe.Add(a, uint32(f1)+68))
	f2 = nW + nQ*28
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+24)))
	if nX == 42 {
		goto c0
	}
	f3 = 8
c1:
	f4 = *(*int32)(unsafe.Add(a, uint32(f1)+64))
	*(*int32)(unsafe.Add(a, uint32(f2+f3))) = f4
	f5 = c + 568
	m.StepsLeft = b - 1
	Fn4814(m, f5, nO)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nZ = Fn4840(m, 44, f5, nU)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	n1 = *(*int32)(unsafe.Add(a, _consts[53]))
	n2 = 12715576
	n3 = *(*int32)(unsafe.Add(a, _consts[54]))
	b7 = n1 + n3*20
	n4 = *(*int32)(unsafe.Add(a, _consts[43]))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+64))
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = n5
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = f4
	n6 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	*(*int32)(unsafe.Add(a, _consts[54])) = n6
	m.StepsLeft = b - 1
	Fn417(m, 12715448)
	a = m.M
	b = m.StepsLeft
	goto b
aN:
	nA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(nA)+8))
	fY = *(*int32)(unsafe.Add(a, _consts[46]))
	if fY == 0 {
		goto c2
	}
	b5 = fY
c3:
	nE = *(*int32)(unsafe.Add(a, _consts[54]))
	nF = *(*int32)(unsafe.Add(a, _consts[43]))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 0
	m.StepsLeft = b - 1
	f0 = Fn4536(m, b5, fX, c+568)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if f0 != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = fX
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8590672, c+128)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	fU = c + 568
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4814(m, fU, nr)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	nt = *(*int32)(unsafe.Add(a, _consts[43]))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+64))
	m.StepsLeft = b - 1
	Fn4832(m, 0)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	fV = 0
	m.StepsLeft = b - 1
	fW = Fn4776(m, fV, 253, fV, fU)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	nx = *(*int32)(unsafe.Add(a, _consts[43]))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+64))
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = ny + (nu ^ -1)
	nz = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(fW)+16)) = nz
	goto b
aS:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aE == 0 {
		goto c5
	}
	nc = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if nc != 64 {
		goto cn
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	if nd != 4 {
		goto P
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if fN <= 0 {
		goto P
	}
	l = fN
c6:
	ne = *(*int32)(unsafe.Add(a, _consts[54]))
	if ne == -1 {
		goto cs
	}
	m.StepsLeft = b - 1
	nf = Fn4836(m, l, 0)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if nf == 0 {
		goto cv
	}
	if fO != 286 {
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, _consts[53]))
	nh = *(*int32)(unsafe.Add(a, _consts[54]))
	b2 = l
	b3 = nh
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= b2 {
		goto c8
	}
	fQ = fP + b3*20
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+16)))
	if nj != 1 {
		goto i
	}
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	if l == 1 {
		goto c9
	}
	if fR == -1 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l + 1
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8648622, c - -64)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
i:
	no = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	b4 = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	if no == 285 {
		goto db
	}
	fT = -1
dc:
	*(*uint8)(unsafe.Add(a, uint32(b4)+24)) = uint8(fT)
	nq = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = nq
	goto b
aP:
	fL = c + 568
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4814(m, fL, m8)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	fM = 0
	m.StepsLeft = b - 1
	na = Fn4776(m, fM, 136, fL, fM)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(na)+16)) = 0
	goto b
aM:
	mq = *(*int32)(unsafe.Add(a, _consts[43]))
	fk = *(*int32)(unsafe.Add(a, uint32(mq)+4))
	Y = fk & 16781312
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto dd
	}
	if Y != 4096 {
		goto T
	}
	m.StepsLeft = b - 1
	mr = Fn4834(m, k)
	a = m.M
	b = m.StepsLeft
	if mr != 0 {
		goto de
	}
	m.StepsLeft = b - 1
	ms = Fn4833(m, k)
	a = m.M
	b = m.StepsLeft
	fm = ms
df:
	if fm == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn4828(m, k)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	fn = 1
	m.StepsLeft = b - 1
	mu = Fn4829(m, c+568, k, fn, fn)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
dg:
	mx = *(*int32)(unsafe.Add(a, _consts[47]))
	if mx == 0 {
		goto j
	}
	my = *(*int32)(unsafe.Add(a, _consts[43]))
	fo = *(*int32)(unsafe.Add(a, uint32(my)+8))
	mz = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	if mz == 11 {
		goto dh
	}
	fq = 1
di:
	if fq == 0 {
		goto dj
	}
	mC = *(*int32)(unsafe.Add(a, _consts[43]))
	fr = *(*int32)(unsafe.Add(a, uint32(mC)+8))
	mD = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	if mD != 10 {
		goto j
	}
	fs = fr + 16
	ft = 8424028
	if fs == ft {
		goto dk
	}
	bQ = fs
	bR = ft
	bS = 10
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS == 0 {
		goto dm
	}
	bT = 1
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(mF)+uint32(_consts[30]))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(mE)+uint32(_consts[30]))))
	if fu == fv {
		bQ = bQ + bT
		bR = bR + bT
		bS = bS - bT
		goto dl
	}
	bU = fu - fv
U:
	if bU != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8584602, 0)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
j:
	mH = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if mH == 1 {
		goto dn
	}
do:
	mJ = *(*int32)(unsafe.Add(a, _consts[43]))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(mJ)+5)))
	if mK&128 == 0 {
		goto d
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if base.B2i32(fw != 8)&base.B2i32(base.B2i32(Y == 4096)&base.B2i32(fw == 4) == 0) != 0 {
		goto d
	}
	mL = *(*int32)(unsafe.Add(a, _consts[56]))
	mM = 12715448
	fx = *(*int32)(unsafe.Add(a, _consts[56]))
	if fx <= 0 {
		goto dp
	}
	mN = *(*int32)(unsafe.Add(a, _consts[57]))
	mO = *(*int32)(unsafe.Add(a, _consts[58]))
	bV = mN + mO*(fx-1)
dq:
	if bV == 0 {
		goto d
	}
	mP = *(*int32)(unsafe.Add(a, _consts[57]))
	aA = bV
	aB = mL + 1
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aA) < uint32(mP) {
		goto d
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	switch fy - 159 {
	case 0:
		fz = aB
		goto ds
	case 1, 2:
		goto dt
	case 3:
		goto du
	default:
	}
	if fy == 62 {
		goto d
	}
dt:
	if aB < 2 {
		goto d
	}
	fz = aB - 1
ds:
	aA = aA - 12
	aB = fz
	goto dr
aL:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4821(m, j)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	lT = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if lT == 512 {
		goto dv
	}
	e9 = 0
dw:
	if e9 != 0 {
		goto dx
	}
	l3 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	switch l3 - 512 {
	case 0:
		goto dy
	case 1, 2:
		goto dz
	case 3:
		goto dA
	default:
	}
	az = 0
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if l4 != 256 {
		X = az
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if l5 != 64 {
		X = az
		goto m
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+16)))
	if l6 != 6 {
		X = az
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	l7 = *(*int32)(unsafe.Add(a, _consts[59]))
	bO = *(*int32)(unsafe.Add(a, uint32(l7)+88))
	if bN == bO {
		goto dB
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	l8 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if fc != l8 {
		X = az
		goto m
	}
	fd = 16
	m.StepsLeft = b - 1
	l9 = Fn10583(m, bN+fd, bO+fd, fc)
	a = m.M
	b = m.StepsLeft
	X = base.B2i32(l9 == 0)
m:
	fe = X
dC:
	if fe != 0 {
		goto cm
	}
	ff = c + 568
	m.StepsLeft = b - 1
	ma = Fn4816(m, ff, j, 5)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if ma == 0 {
		goto dD
	}
	fh = 0
	m.StepsLeft = b - 1
	me = Fn4823(m, fh, j, 5, fh)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	mg = 74
	*(*uint8)(unsafe.Add(a, uint32(me)+24)) = uint8(mg)
	goto b
aT:
	li = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(li)+8))
	lj = *(*int32)(unsafe.Add(a, _consts[59]))
	bw = *(*int32)(unsafe.Add(a, uint32(lj)+88))
	if f == bw {
		goto O
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	lk = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if bx == lk {
		goto dE
	}
dF:
	eR = *(*int32)(unsafe.Add(a, _consts[43]))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+76))
	if eS == 0 {
		goto dG
	}
	bE = eS
dH:
	eU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eU == 0 {
		goto dI
	}
	bF = eU
dJ:
	bG = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	lq = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(bG+(lq|bF)<<2)))
	if eV == -1 {
		goto V
	}
	bH = eV + bG
	eW = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	if eW == f {
		bJ = bH
		goto W
	}
	av = bH
	aw = eW
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lr = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if base.B2i32(aw == 0)|base.B2i32(lr != bF) != 0 {
		goto X
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eX != ls {
		goto X
	}
	m.StepsLeft = b - 1
	lt = Fn10583(m, aw+16, f+16, eX)
	a = m.M
	b = m.StepsLeft
	if lt == 0 {
		bJ = av
		goto W
	}
X:
	eY = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if eY == -1 {
		goto V
	}
	bI = eY + bG
	eZ = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if eZ != f {
		av = bI
		aw = eZ
		goto dK
	}
	bJ = bI
W:
	e0 = bJ
dL:
	if e0 != 0 {
		goto ck
	}
	m.StepsLeft = b - 1
	Fn4785(m, l0+12)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ax != 0 {
		goto dM
	}
	ay = 12715888
dN:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+9)))
	if lw != 0 {
		goto dO
	}
dP:
	m.StepsLeft = b - 1
	Fn4818(m, f, ay, 1)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	goto b
aK:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kT = *(*int32)(unsafe.Add(a, uint32(at)+8))
	m.StepsLeft = b - 1
	Fn4814(m, c+568, kT)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if kV != 1 {
		goto Y
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if kW == 6 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4664(m, c+576)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
Y:
	au = 0
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if kY != 256 {
		W = au
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(at)+8))
	kZ = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	if kZ != 64 {
		W = au
		goto n
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+16)))
	if k0 != 6 {
		W = au
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	k1 = *(*int32)(unsafe.Add(a, _consts[59]))
	bu = *(*int32)(unsafe.Add(a, uint32(k1)+88))
	if bt == bu {
		goto dQ
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	k2 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if eG != k2 {
		W = au
		goto n
	}
	eH = 16
	m.StepsLeft = b - 1
	k3 = Fn10583(m, bt+eH, bu+eH, eG)
	a = m.M
	b = m.StepsLeft
	W = base.B2i32(k3 == 0)
n:
	eI = W
dR:
	if eI != 0 {
		goto cj
	}
	eJ = c + 544
	m.StepsLeft = b - 1
	k4 = Fn4816(m, eJ, at, 0)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	if k4 == 0 {
		goto dS
	}
	m.StepsLeft = b - 1
	k8 = Fn4776(m, c+544, 83, c+568, 0)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k8)+16)) = 8
	la = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if la != 1 {
		goto Z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+576))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	if lb&64 != 0 {
		goto Z
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = lc + 1
Z:
	m.StepsLeft = b - 1
	ld = Fn575(m, c+568)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lf = Fn582(m, 256, ld)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4817(m, lf, c+544)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	goto b
a9:
	bq = d
	br = l0 + 12
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(kQ) <= uint32(bq) {
		goto b
	}
	kR = *(*int32)(unsafe.Add(a, uint32(br)))
	m.StepsLeft = b - 1
	Fn4803(m, kR)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	bq = bq + 1
	br = br + 4
	goto dT
dQ:
	eI = 1
	goto dR
dS:
	m.StepsLeft = b - 1
	k6 = Fn4776(m, 0, 168, eJ, c+568)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, _consts[43]))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+56))
	*(*int32)(unsafe.Add(a, uint32(eK)+56)) = eL + 4
	*(*int32)(unsafe.Add(a, uint32(k6)+16)) = eL
	goto b
dE:
	eM = 16
	by = 0
	if bx == by {
		bC = by
		goto aa
	}
	bz = f + eM
	bA = bw + eM
	eN = bx
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if eO == eP {
		goto dV
	}
	bC = eO - eP
aa:
	if bC == 0 {
		goto O
	}
	goto dF
dV:
	bB = 1
	eQ = eN - bB
	if eQ != 0 {
		bz = bz + bB
		bA = bA + bB
		eN = eQ
		goto dU
	}
	bC = by
	goto aa
dG:
	bD = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	if bD != 0 {
		goto dW
	}
dX:
	m.StepsLeft = b - 1
	eT = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	ln = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(ln)+76)) = eT
	bE = eT
	goto dH
dW:
	ll = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = ll | 16384
	goto dX
dI:
	m.StepsLeft = b - 1
	lo = Fn4485(m, f)
	a = m.M
	b = m.StepsLeft
	lp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bF = lp
	goto dJ
V:
	e0 = 0
	goto dL
dY:
	lz = *(*int32)(unsafe.Add(a, _consts[43]))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+76))
	m.StepsLeft = b - 1
	lB = Fn4537(m, lA, f, 12715888)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[43]))
	lD = *(*int32)(unsafe.Add(a, uint32(e2)+64))
	lE = *(*int32)(unsafe.Add(a, uint32(e2)+76))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+16))
	m.StepsLeft = b - 1
	bK = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	lH = 2251
	*(*uint16)(unsafe.Add(a, uint32(bK)+24)) = uint16(lH)
	m.StepsLeft = b - 1
	lI = Fn4819(m, f)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	e3 = lB - lF
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = e3
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = lI
	e4 = c + 568
	m.StepsLeft = b - 1
	Fn4814(m, e4, ax)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	e5 = 0
	m.StepsLeft = b - 1
	bL = Fn4776(m, e5, 183, e5, e4)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	lM = 8
	*(*uint8)(unsafe.Add(a, uint32(bL)+25)) = uint8(lM)
	m.StepsLeft = b - 1
	lN = Fn4819(m, f)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = e3 | 1
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = lN
	e6 = *(*int32)(unsafe.Add(a, _consts[43]))
	lP = *(*int32)(unsafe.Add(a, uint32(e6)+68))
	e7 = lP + lD*28
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+24)))
	if lQ == 42 {
		goto dZ
	}
	e8 = 8
d0:
	lR = *(*int32)(unsafe.Add(a, uint32(e6)+64))
	*(*int32)(unsafe.Add(a, uint32(e7+e8))) = lR
	goto b
dM:
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if lv != 64 {
		goto dY
	}
	ay = ax + 8
	goto dN
dO:
	e1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	lx = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = lx + 1
	goto dP
dZ:
	e8 = 4
	goto d0
dv:
	lU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	lV = Fn4888(m, lU)
	a = m.M
	b = m.StepsLeft
	e9 = lV
	goto dw
dx:
	fa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if fa == 0 {
		goto cl
	}
	m.StepsLeft = b - 1
	Fn4814(m, c+568, fa)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if lX != 1 {
		goto ab
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if lY == 6 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn4664(m, c+576)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
ab:
	fb = 0
	m.StepsLeft = b - 1
	l1 = Fn4776(m, fb, 74, c+568, fb)
	a = m.M
	b = m.StepsLeft
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto b
dA:
	bP = 0
	m.StepsLeft = b - 1
	mn = Fn4826(m, bP, j, 5, bP, bP)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	mp = 179
	*(*uint8)(unsafe.Add(a, uint32(mn)+24)) = uint8(mp)
	goto b
dz:
	fj = 0
	m.StepsLeft = b - 1
	mk = Fn4825(m, fj, j, 5, fj)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	mm = 76
	*(*uint8)(unsafe.Add(a, uint32(mk)+24)) = uint8(mm)
	goto b
dy:
	fi = 0
	m.StepsLeft = b - 1
	mh = Fn4824(m, fi, j, 5, fi)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	mj = 75
	*(*uint8)(unsafe.Add(a, uint32(mh)+24)) = uint8(mj)
	goto b
dB:
	fe = 1
	goto dC
dD:
	fg = 0
	m.StepsLeft = b - 1
	mc = Fn4776(m, fg, 153, ff, fg)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	goto b
dd:
	fl = 1
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = fl
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(fl)
	goto j
T:
	m.StepsLeft = b - 1
	Fn4814(m, c+568, k)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	goto dg
de:
	fm = 1
	goto df
dh:
	fp = 11
	m.StepsLeft = b - 1
	mA = Fn4695(m, fo+16, fp, 8424016, fp)
	a = m.M
	b = m.StepsLeft
	fq = mA
	goto di
dj:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8584551, 0)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	goto j
dk:
	bU = 0
	goto U
dm:
	bU = 0
	goto U
dn:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8585014, 0)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto do
d:
	aC = *(*int32)(unsafe.Add(a, _consts[43]))
	if fk&16777216 != 0 {
		bW = aC
		goto ac
	}
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+5)))
	if mU&32 == 0 {
		bW = aC
		goto ac
	}
	if k != 0 {
		goto d1
	}
	fC = 0
d2:
	mV = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	m.StepsLeft = b - 1
	Fn4775(m, fC, mV-20, 0)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	mX = *(*int32)(unsafe.Add(a, _consts[43]))
	bW = mX
ac:
	mY = *(*int32)(unsafe.Add(a, uint32(bW)+64))
	fD = c + 568
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if mZ&6 != 0 {
		goto d3
	}
	fE = 0
d4:
	m.StepsLeft = b - 1
	Fn4832(m, fE)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	if Y != 4096 {
		aD = 62
		goto t
	}
	bX = 111
	bY = *(*int32)(unsafe.Add(a, _consts[43]))
	m1 = *(*int32)(unsafe.Add(a, uint32(bY)+64))
	if mY == m1 {
		aD = bX
		goto t
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+5)))
	if m2&32 == 0 {
		aD = bX
		goto t
	}
	if k != 0 {
		goto d5
	}
	fF = 0
d6:
	m3 = *(*int32)(unsafe.Add(a, uint32(bY)+28))
	m.StepsLeft = b - 1
	Fn4775(m, fF, m3-20, 0)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	aD = bX
t:
	fG = 0
	m.StepsLeft = b - 1
	m5 = Fn4776(m, fG, aD, c+568, fG)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	if base.B2i32(k == 0)|base.B2i32(Y != 4096) != 0 {
		goto b
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if base.B2i32(uint32(bZ-768) < 3)|base.B2i32(bZ == 516)|base.B2i32(bZ == 550) != 0 {
		b1 = 1
		goto ad
	}
	fH = 2
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if base.B2i32(uint32(fI-512) < 4)|base.B2i32(fI == 256) == 0 {
		b1 = fH
		goto ad
	}
	b0 = k
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	switch fJ - 512 {
	case 0, 1, 3:
		goto ae
	case 2:
		goto af
	default:
	}
	switch fJ - 768 {
	case 0, 2:
		goto ae
	case 1:
		goto af
	default:
	}
	fK = 0
d8:
	if fK == 0 {
		goto b
	}
	b1 = fH
ad:
	*(*int32)(unsafe.Add(a, uint32(m5)+16)) = b1
	goto b
dp:
	bV = 0
	goto dq
du:
	if Y == 4096 {
		goto d9
	}
	fB = c + 568
	m.StepsLeft = b - 1
	mS = Fn4831(m, fB, 31, fB, 0)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto d
d9:
	fA = c + 568
	m.StepsLeft = b - 1
	mQ = Fn4776(m, fA, 140, fA, 0)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto d
d1:
	fC = c + 568
	goto d2
d3:
	fE = fD
	goto d4
d5:
	fF = fD
	goto d6
ea:
	fK = 1
	goto d8
af:
	goto ea
ae:
	m7 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	b0 = m7
	goto d7
c5:
	l = 1
	goto c6
c8:
	ni = *(*int32)(unsafe.Add(a, uint32(fP+b3*20)+12))
	b2 = b2 - 1
	b3 = ni
	goto c7
c9:
	if fR == -1 {
		goto eb
	}
	fS = 2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fS
	m.StepsLeft = b - 1
	Fn4464(m, fS, 8648533, c+32)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	goto i
eb:
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8714665, 0)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	goto i
da:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8714935, c+48)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	goto i
db:
	fT = -2
	goto dc
c2:
	m.StepsLeft = b - 1
	fZ = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = fZ
	m.StepsLeft = b - 1
	Fn4504(m, fZ, 8, 2810, 0)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	nD = *(*int32)(unsafe.Add(a, _consts[46]))
	b5 = nD
	goto c3
ag:
	*(*int32)(unsafe.Add(a, uint32(f0))) = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = nG
	*(*int32)(unsafe.Add(a, uint32(aF))) = nE
	goto b
ec:
	m.StepsLeft = b - 1
	nM = Fn4951(m)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	aF = nM
	goto ag
c4:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+4)))
	if nI&128 == 0 {
		goto ec
	}
	m.StepsLeft = b - 1
	nJ = Fn4928(m, 8)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	aF = nJ
	goto ag
c0:
	f3 = 4
	goto c1
cY:
	f9 = 4
	goto cZ
cU:
	Z = H
	aI = 0
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if 2 <= uint32(aJ-512) {
		goto ee
	}
	oU = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	Z = oU
	aI = aI | base.B2i32(aJ == 513)
	goto ed
u:
	if cd != 0 {
		gd = 1
		goto cW
	}
	goto cV
ef:
	cd = gc
	goto u
ee:
	if aJ != 257 {
		goto eg
	}
	gb = 1
	if aI&gb != 0 {
		gc = gb
		goto eh
	}
ei:
	m.StepsLeft = b - 1
	oS = Fn4827(m, Z)
	a = m.M
	b = m.StepsLeft
	if oS == 0 {
		goto ej
	}
	m.StepsLeft = b - 1
	oT = Fn4835(m, Z)
	a = m.M
	b = m.StepsLeft
	gc = oT ^ 1
eh:
	goto ef
eg:
	if base.B2i32(aJ == 517)&aI == 0 {
		goto ei
	}
	cd = 1
	goto u
ej:
	cd = 0
	goto u
S:
	if aG != 280 {
		goto ek
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	oX = int32(*(*uint16)(unsafe.Add(a, uint32(gf))))
	n = gf
	gg = oX
el:
	if gg&65535 != 129 {
		goto em
	}
	gh = 0
	cf = n + 12
	aK = gh
	cg = gh
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(cg) < uint32(oY) {
		goto eo
	}
	I = aK | base.B2i32(aG == 280)
ep:
	if gd&I == 1 {
		goto eq
	}
	m.StepsLeft = b - 1
	Fn4814(m, c+568, H)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
er:
	if I != 0 {
		goto es
	}
	gn = 77
et:
	o5 = *(*int32)(unsafe.Add(a, _consts[43]))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+64))
	m.StepsLeft = b - 1
	o7 = Fn4776(m, c+544, gn, c+568, 0)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	if I == 0 {
		goto eu
	}
	gq = 126
ev:
	gr = c + 544
	m.StepsLeft = b - 1
	Fn4839(m, 127, gr, 0)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	pa = *(*int32)(unsafe.Add(a, _consts[43]))
	aM = *(*int32)(unsafe.Add(a, uint32(pa)+64))
	gs = 0
	m.StepsLeft = b - 1
	J = Fn4776(m, gs, gq, gr, gs)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	aN = 0
	pc = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if pc != 256 {
		aa = aN
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)+8))
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	if pd != 64 {
		aa = aN
		goto o
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+16)))
	if pe != 6 {
		aa = aN
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	pf = *(*int32)(unsafe.Add(a, _consts[59]))
	cj = *(*int32)(unsafe.Add(a, uint32(pf)+88))
	if ci == cj {
		goto ew
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	pg = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	if gt != pg {
		aa = aN
		goto o
	}
	gu = 16
	m.StepsLeft = b - 1
	ph = Fn10583(m, ci+gu, cj+gu, gt)
	a = m.M
	b = m.StepsLeft
	aa = base.B2i32(ph == 0)
o:
	gv = aa
ex:
	if gv != 0 {
		goto cA
	}
	pi = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if pi != 256 {
		goto ah
	}
	m.StepsLeft = b - 1
	pj = Fn4816(m, c+512, n, 0)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	if pj != 0 {
		goto ah
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+512)))
	*(*uint8)(unsafe.Add(a, uint32(J)+26)) = uint8(gw)
	if gw == 1 {
		goto ey
	}
	pn = *(*int32)(unsafe.Add(a, uint32(c)+520))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = pn
p:
	if aH != 0 {
		goto ez
	}
eA:
	m.StepsLeft = b - 1
	Fn4803(m, oR)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = pA
	m.StepsLeft = b - 1
	pB = Fn4838(m, aM)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	pD = 12715476
	gF = *(*int32)(unsafe.Add(a, _consts[43]))
	pE = *(*int32)(unsafe.Add(a, uint32(gF)+68))
	gG = 28
	pF = *(*int32)(unsafe.Add(a, uint32(gF)+64))
	*(*int32)(unsafe.Add(a, uint32(pE+o6*gG)+8)) = pF
	gH = *(*int32)(unsafe.Add(a, _consts[43]))
	pG = *(*int32)(unsafe.Add(a, uint32(gH)+68))
	pH = *(*int32)(unsafe.Add(a, uint32(gH)+64))
	*(*int32)(unsafe.Add(a, uint32(pG+aM*gG)+16)) = pH
	pI = *(*int32)(unsafe.Add(a, _consts[53]))
	pJ = 12715576
	pK = *(*int32)(unsafe.Add(a, _consts[54]))
	ck = pI + pK*20
	pL = *(*int32)(unsafe.Add(a, _consts[43]))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+64))
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = pM
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = aM
	pN = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	*(*int32)(unsafe.Add(a, _consts[54])) = pN
	m.StepsLeft = b - 1
	Fn417(m, 12715448)
	a = m.M
	b = m.StepsLeft
	gI = 0
	m.StepsLeft = b - 1
	pO = Fn4776(m, gI, 127, c+544, gI)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	goto b
cX:
	if ge != 280 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8567472, 0)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	n = cc
	gg = aG
	goto el
em:
	I = base.B2i32(aG == 280)
	goto ep
eo:
	aL = *(*int32)(unsafe.Add(a, uint32(cf)))
	if aL != 0 {
		goto eB
	}
	gl = aK
eC:
	cf = cf + 4
	aK = gl
	cg = cg + 1
	goto en
eB:
	gi = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(gi))))
	if oZ != 129 {
		goto eD
	}
	m.StepsLeft = b - 1
	gj = Fn4845(m, gi)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(aL)+2)) = uint16(gj)
	gk = gj
eE:
	gl = base.B2i32((gk|aK)&65535 != 0)
	goto eC
eD:
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+2)))
	gk = o0
	goto eE
eq:
	gm = 1
	m.StepsLeft = b - 1
	o1 = Fn4829(m, c+568, H, gm, gm)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	goto er
es:
	m.StepsLeft = b - 1
	Fn4846(m, c+568, H, 1)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	gn = 125
	goto et
eu:
	gp = 2
	*(*uint8)(unsafe.Add(a, uint32(o7)+27)) = uint8(gp)
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(gp)
	gq = 78
	goto ev
ew:
	gv = 1
	goto ex
ah:
	if I != 0 {
		goto eF
	}
	gx = 2
eG:
	*(*uint8)(unsafe.Add(a, uint32(J)+26)) = uint8(gx)
	gy = *(*int32)(unsafe.Add(a, _consts[43]))
	aO = *(*int32)(unsafe.Add(a, uint32(gy)+44))
	gz = 1
	*(*int32)(unsafe.Add(a, uint32(gy)+44)) = aO + gz
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aO
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(J)+26)))
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(gA)
	if gA == gz {
		goto eH
	}
	gC = aO
eI:
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = gC
	pr = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if pr == 129 {
		goto eJ
	}
	if I != 0 {
		goto eK
	}
	m.StepsLeft = b - 1
	Fn4848(m, n, c+512)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	goto p
ey:
	m.StepsLeft = b - 1
	pl = Fn4778(m, c+520)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = pl
	goto p
eF:
	gx = 4
	goto eG
eH:
	po = *(*int32)(unsafe.Add(a, _consts[43]))
	pp = *(*int32)(unsafe.Add(a, uint32(po)+124))
	gB = pp + aO<<4
	pq = *(*int32)(unsafe.Add(a, uint32(gB)))
	yM = *(*int64)(unsafe.Add(a, uint32(gB)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+524)) = yM
	gC = pq
	goto eI
eJ:
	gD = 0
	ps = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	m.StepsLeft = b - 1
	Fn4847(m, gD, n, c+512, ps, gD)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	goto p
eK:
	m.StepsLeft = b - 1
	Fn4817(m, n, c+512)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	goto p
ez:
	gE = c + 488
	pw = *(*int32)(unsafe.Add(a, _consts[43]))
	px = *(*int32)(unsafe.Add(a, uint32(pw)+68))
	m.StepsLeft = b - 1
	Fn10726(m, gE, px+aM*28, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4848(m, aH, gE)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	goto eA
cO:
	m.StepsLeft = b - 1
	pQ = Fn4981(m, 4, gJ-1, 0)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	aP = pQ
	goto cP
cR:
	cm = *(*int32)(unsafe.Add(a, uint32(l0+12+aQ)))
	gK = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if cn != 0 {
		goto eL
	}
	m.StepsLeft = b - 1
	Fn4803(m, gK)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
eM:
	ab = ab + 1
	aQ = aQ + 4
	goto cQ
eL:
	if ab != 0 {
		goto eN
	}
eO:
	gL = c + 568
	m.StepsLeft = b - 1
	Fn4814(m, gL, cn)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pV = Fn4840(m, 43, gL, 0)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4803(m, gK)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if pY-1 != ab {
		goto eP
	}
eQ:
	gM = *(*int32)(unsafe.Add(a, _consts[43]))
	p2 = *(*int32)(unsafe.Add(a, uint32(gM)+68))
	gN = p2 + pV*28
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(gN)+24)))
	if p3 == 42 {
		goto eR
	}
	gO = 8
eS:
	p4 = *(*int32)(unsafe.Add(a, uint32(gM)+64))
	*(*int32)(unsafe.Add(a, uint32(gN+gO))) = p4
	goto eM
eN:
	pS = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = pS
	m.StepsLeft = b - 1
	Fn4813(m, 0)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	goto eO
eP:
	pZ = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = pZ
	m.StepsLeft = b - 1
	p0 = Fn4838(m, 0)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP+aQ))) = p0
	goto eQ
eR:
	gO = 4
	goto eS
cT:
	p6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	gQ = *(*int32)(unsafe.Add(a, _consts[43]))
	p7 = *(*int32)(unsafe.Add(a, uint32(gQ)+68))
	gR = p7 + p6*28
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+24)))
	if p8 == 42 {
		goto eT
	}
	gS = 8
eU:
	p9 = *(*int32)(unsafe.Add(a, uint32(gQ)+64))
	*(*int32)(unsafe.Add(a, uint32(gR+gS))) = p9
	qa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	co = co + 1
	gP = qa
	cp = cp + 4
	goto cS
eT:
	gS = 4
	goto eU
v:
	ac = cG
	cr = cr + 1
	cs = cs + 4
	goto cB
ai:
	cG = cu
	goto v
cC:
	gX = *(*int32)(unsafe.Add(a, uint32(cs)))
	qg = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	if qg == 0 {
		cG = ac
		goto v
	}
	gY = gX + 8
	m.StepsLeft = b - 1
	Fn4785(m, gY)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	aR = -1
	ct = *(*int32)(unsafe.Add(a, uint32(gY)))
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	if qi != 64 {
		o = d
		t = aR
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+16)))
	switch aS - 4 {
	case 0, 2:
	default:
		o = d
		t = aR
		goto e
	}
	gZ = ac & 255
	if gZ != 0 {
		goto eV
	}
	cu = aS
eW:
	if aS != 6 {
		goto ai
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	qj = int32(*(*int8)(unsafe.Add(a, uint32(cv)+16)))
	if 57 < qj {
		goto ai
	}
	qk = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	ad = 0
	m.StepsLeft = b - 1
	ql = Fn4653(m, cv+16, qk, ad, ad, ad, ad, ad)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if ql != 0 {
		o = d
		t = aR
		goto e
	}
	cG = cu
	goto v
eV:
	if aS != gZ {
		o = d
		t = aR
		goto e
	}
	cu = ac
	goto eW
cD:
	g0 = aU
	goto cE
cF:
	g2 = 187
	goto cG
cI:
	aX = *(*int32)(unsafe.Add(a, uint32(aV+cq)))
	g6 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+2)))
	if qF == 2 {
		goto eX
	}
eY:
	if g6 == 0 {
		goto eZ
	}
	m.StepsLeft = b - 1
	Fn4814(m, c+512, g6)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if g8 != 1 {
		goto e0
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	switch qL - 2 {
	case 0:
		goto e1
	case 1:
		goto e2
	default:
	}
e0:
	if g8&6 != 0 {
		goto e3
	}
	g9 = 18
e4:
	m.StepsLeft = b - 1
	aY = Fn4776(m, 0, g9, c+568, c+512)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(c)+544)))
	*(*uint8)(unsafe.Add(a, uint32(aY)+27)) = uint8(ha)
	if ha == 1 {
		goto e5
	}
	qT = *(*int32)(unsafe.Add(a, uint32(c)+552))
	hb = qT
e6:
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = hb
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+25)))
	if qU != 1 {
		goto aj
	}
	qV = *(*int32)(unsafe.Add(a, _consts[43]))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+124))
	qX = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	hc = qW + qX<<4
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(hc)+9)))
	if qY == 0 {
		goto aj
	}
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	qZ = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = qZ + 1
aj:
	m.StepsLeft = b - 1
	q0 = Fn4840(m, 44, c+544, 0)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	cD = q0
ak:
	*(*int32)(unsafe.Add(a, uint32(aV+cB))) = cD
	he = aW
e7:
	aV = aV + 4
	cC = cC + 1
	aW = he
	goto cH
eX:
	qG = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = qG
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8600503, 0)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	goto eY
eZ:
	g7 = 1
	if aW&g7 == 0 {
		he = g7
		goto e7
	}
	qI = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = qI
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8541202, 0)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	m.StepsLeft = b - 1
	qO = Fn4840(m, 44, c+512, 0)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	cD = qO
	goto ak
e1:
	m.StepsLeft = b - 1
	qM = Fn4840(m, 43, c+512, 0)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	cD = qM
	goto ak
e3:
	g9 = 48
	goto e4
e5:
	m.StepsLeft = b - 1
	qR = Fn4778(m, c+552)
	a = m.M
	b = m.StepsLeft
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	hb = qR
	goto e6
cK:
	hh = *(*int32)(unsafe.Add(a, uint32(aZ+cq)))
	q4 = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	if a0 != 0 {
		goto e8
	}
	hm = *(*int32)(unsafe.Add(a, _consts[43]))
	ri = *(*int32)(unsafe.Add(a, uint32(hm)+68))
	hn = ri + hg*28
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+24)))
	if rj == 42 {
		goto e9
	}
	ho = 8
fa:
	rk = *(*int32)(unsafe.Add(a, uint32(hm)+64))
	*(*int32)(unsafe.Add(a, uint32(hn+ho))) = rk
	if o == 0 {
		goto q
	}
	hp = *(*int32)(unsafe.Add(a, _consts[43]))
	rl = *(*int32)(unsafe.Add(a, uint32(hp)+68))
	rm = *(*int32)(unsafe.Add(a, uint32(hp)+64))
	*(*int32)(unsafe.Add(a, uint32(rl+t*28)+16)) = rm
q:
	m.StepsLeft = b - 1
	Fn4803(m, q4)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	aZ = aZ + 4
	cE = cE + 1
	goto cJ
e8:
	q5 = *(*int32)(unsafe.Add(a, uint32(aZ+cB)))
	hi = *(*int32)(unsafe.Add(a, _consts[43]))
	q6 = *(*int32)(unsafe.Add(a, uint32(hi)+68))
	hj = q6 + q5*28
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+24)))
	if q7 == 42 {
		goto fb
	}
	hk = 8
fc:
	q8 = *(*int32)(unsafe.Add(a, uint32(hi)+64))
	*(*int32)(unsafe.Add(a, uint32(hj+hk))) = q8
	if o == 0 {
		goto q
	}
	q9 = *(*int32)(unsafe.Add(a, _consts[43]))
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = ra
	hl = 4
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = hl
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+16)))
	if rb == hl {
		goto fd
	}
	rf = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	m.StepsLeft = b - 1
	rg = Fn4536(m, o, rf, c+512)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	goto q
fb:
	hk = 4
	goto fc
fd:
	rc = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	m.StepsLeft = b - 1
	rd = Fn4548(m, o, rc, c+512)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	goto q
e9:
	ho = 4
	goto fa
cL:
	hs = 4
	goto cM
cN:
	hw = 0
	m.StepsLeft = b - 1
	ry = Fn4776(m, hw, 70, c+568, hw)
	a = m.M
	b = m.StepsLeft
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ry)+16)) = 2
	goto l
cw:
	hz = 8762000
	goto cx
cy:
	hA = 8515543
	goto cz
ct:
	hB = 8515543
	goto cu
cq:
	hC = 8515543
	goto cr
co:
	hD = 8515543
	goto cp
fe:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8549318, 0)
	a = m.M
	b = m.StepsLeft
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	rZ = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if rZ&1 != 0 {
		goto fe
	}
	goto cc
cd:
	m.StepsLeft = b - 1
	r2 = Fn4485(m, h)
	a = m.M
	b = m.StepsLeft
	r3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cH = r3
	goto ce
L:
	hP = 0
	goto cg
ch:
	r8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hQ = 0
	m.StepsLeft = b - 1
	r9 = Fn400(m, h+16, r8, rX, hQ, hQ)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	goto ci
ff:
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = v
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8553711, c+480)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fg:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8410433, 0)
	a = m.M
	b = m.StepsLeft
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8442471, 0)
	a = m.M
	b = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if hS == 0 {
		cV = d
		goto al
	}
	v = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	sp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if sp == 9 {
		goto fh
	}
fi:
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ss&64 != 0 {
		cV = v
		goto al
	}
	st = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = st + 1
	cV = v
al:
	*(*int32)(unsafe.Add(a, _consts[49])) = cV
	m.StepsLeft = b - 1
	Fn4746(m)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	sv = 1
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(sv)
	if ae == 0 {
		goto b
	}
	sw = 1
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(sw)
	m.StepsLeft = b - 1
	Fn4801(m, ae)
	a = m.M
	b = m.StepsLeft
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4745(m)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	goto b
fj:
	if A != 0 {
		goto fk
	}
	hU = 1
fl:
	if hU != 0 {
		goto fm
	}
fn:
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if sm&64 != 0 {
		goto k
	}
	sn = *(*int32)(unsafe.Add(a, uint32(A)))
	hX = sn - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = hX
	if hX != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4930(m, A)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	goto k
b7:
	A = *(*int32)(unsafe.Add(a, _consts[49]))
	hT = 0
	if base.B2i32(A == hT)|base.B2i32(ae == hT) != 0 {
		goto fj
	}
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8442471, 0)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	si = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if si&1 == 0 {
		goto k
	}
	goto ca
fk:
	hU = ae
	goto fl
fm:
	hV = *(*int32)(unsafe.Add(a, _consts[61]))
	sk = *(*int32)(unsafe.Add(a, uint32(hV)+8))
	hW = -1
	cM = sk
	cN = hV + 12
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cM == 0 {
		cP = hW
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if l0 == cO {
		goto fp
	}
	if cO == 0 {
		goto fq
	}
	sl = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	if sl != 538 {
		cP = hW
		goto w
	}
fq:
	cM = cM - 1
	cN = cN + 4
	goto fo
fr:
	if cP == -1 {
		goto fg
	}
	if A == 0 {
		goto k
	}
	goto fn
w:
	goto fr
fp:
	cP = 0
	goto w
fh:
	hY = v + 16
	hZ = 8568822
	if hY == hZ {
		goto fs
	}
	cQ = hY
	cR = hZ
	cS = 9
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cS == 0 {
		goto fu
	}
	cT = 1
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(sr)+uint32(_consts[30]))))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(sq)+uint32(_consts[30]))))
	if h0 == h1 {
		cQ = cQ + cT
		cR = cR + cT
		cS = cS - cT
		goto ft
	}
	cU = h0 - h1
am:
	if cU == 0 {
		goto ff
	}
	goto fi
fs:
	cU = 0
	goto am
fu:
	cU = 0
	goto am
b6:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8565991, 0)
	a = m.M
	b = m.StepsLeft
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = B
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8541525, c+448)
	a = m.M
	b = m.StepsLeft
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fv:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = q
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8707216, c+464)
	a = m.M
	b = m.StepsLeft
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	a3 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	sC = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if sC == 146 {
		goto fw
	}
	sD = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	q = *(*int32)(unsafe.Add(a, uint32(sD)+8))
	h3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(h3)
	m.StepsLeft = b - 1
	Fn4784(m, c+552, a3+12, h3)
	a = m.M
	b = m.StepsLeft
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if h4&-2 == 4 {
		goto fx
	}
fy:
	m.StepsLeft = b - 1
	sS = Fn4805(m, q)
	a = m.M
	b = m.StepsLeft
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	sU = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	B = m.T0[sU].(func(*base.Module, int32) int32)(m, sS)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[63]))
	if c1 == 0 {
		goto x
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if h5 == 0 {
		goto fz
	}
	c2 = h5
fA:
	c3 = *(*int32)(unsafe.Add(a, uint32(c1)+16))
	sY = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(c3+(sY|c2)<<2)))
	if h6 == -1 {
		goto ao
	}
	c4 = h6 + c3
	h7 = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	if h7 == q {
		c6 = c4
		goto ap
	}
	a4 = c4
	a5 = h7
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if base.B2i32(a5 == 0)|base.B2i32(sZ != c2) != 0 {
		goto aq
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	s0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if h8 != s0 {
		goto aq
	}
	m.StepsLeft = b - 1
	s1 = Fn10583(m, a5+16, q+16, h8)
	a = m.M
	b = m.StepsLeft
	if s1 == 0 {
		c6 = a4
		goto ap
	}
aq:
	h9 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if h9 == -1 {
		goto ao
	}
	c5 = h9 + c3
	ia = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if ia != q {
		a4 = c5
		a5 = ia
		goto fB
	}
	c6 = c5
ap:
	c7 = c6
fC:
	if c7 == 0 {
		goto x
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if c8 == B {
		goto x
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	s2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if c9 != s2 {
		goto an
	}
	ib = 16
	da = 0
	if c9 == da {
		de = da
		goto ar
	}
	db = c8 + ib
	dc = B + ib
	ic = c9
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if id == ie {
		goto fE
	}
	de = id - ie
ar:
	if de != 0 {
		goto an
	}
x:
	m.StepsLeft = b - 1
	Fn4806(m, B, 4)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = B
	s4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(s4)
	s5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if s5&64 != 0 {
		goto fF
	}
	ih = 262
fG:
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = ih
	m.StepsLeft = b - 1
	s6 = Fn4776(m, 0, 143, c+568, c+544)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	ii = s6
	ij = cY
fH:
	cW = cW + 1
	cX = ii
	cY = ij
	cZ = cZ + 4
	goto b4
fw:
	ii = cX
	ij = a3
	goto fH
fx:
	r = q + 16
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if h4 == 4 {
		goto fI
	}
	ag = 0
	if L|32 != 102 {
		s = ag
		goto c
	}
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if sN|32 != 97 {
		s = ag
		goto c
	}
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if sO|32 != 108 {
		s = ag
		goto c
	}
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if sP|32 != 115 {
		s = ag
		goto c
	}
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if sQ|32 != 101 {
		s = ag
		goto c
	}
	sR = *(*int32)(unsafe.Add(a, _consts[64]))
	s = sR
c:
	c0 = s
as:
	if c0 != 0 {
		goto fv
	}
	goto fy
fI:
	af = 0
	if L != 78 {
		goto fJ
	}
fK:
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if sF|32 != 117 {
		goto y
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if sG|32 != 108 {
		goto y
	}
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if sH|32 != 108 {
		goto y
	}
	sI = *(*int32)(unsafe.Add(a, _consts[65]))
	c0 = sI
	goto as
at:
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if sJ|32 != 114 {
		s = af
		goto c
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if sK|32 != 117 {
		s = af
		goto c
	}
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if sL|32 != 101 {
		s = af
		goto c
	}
	sM = *(*int32)(unsafe.Add(a, _consts[66]))
	c0 = sM
	goto as
fJ:
	if base.B2i32(L == 84)|base.B2i32(L == 116) != 0 {
		goto at
	}
	if L != 110 {
		s = af
		goto c
	}
	goto fK
y:
	if L != 84 {
		s = af
		goto c
	}
	goto at
fz:
	m.StepsLeft = b - 1
	sW = Fn4485(m, q)
	a = m.M
	b = m.StepsLeft
	sX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c2 = sX
	goto fA
ao:
	c7 = 0
	goto fC
fE:
	dd = 1
	ig = ic - dd
	if ig != 0 {
		db = db + dd
		dc = dc + dd
		ic = ig
		goto fD
	}
	de = da
	goto ar
fF:
	ih = 6
	goto fG
b0:
	ip = 6
	goto b1
b2:
	is = ir
	goto b3
bT:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8453600, 0)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8453656, 0)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	t6 = *(*int32)(unsafe.Add(a, uint32(iu)+8))
	t7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = t7
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = t6
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8623449, c+432)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	iu = *(*int32)(unsafe.Add(a, uint32(dm)))
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if tD&1 != 0 {
		goto fL
	}
	m.StepsLeft = b - 1
	tE = Fn4807(m, iu, 8553177)
	a = m.M
	b = m.StepsLeft
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	tG = *(*int32)(unsafe.Add(a, uint32(i)+292))
	tH = *(*int32)(unsafe.Add(a, uint32(i)+276))
	iv = 3
	*(*int32)(unsafe.Add(a, uint32(tG+tH<<(uint(iv)%32)))) = tE
	tI = *(*int32)(unsafe.Add(a, uint32(i)+292))
	tJ = *(*int32)(unsafe.Add(a, uint32(i)+276))
	tK = *(*int32)(unsafe.Add(a, uint32(tI+tJ<<(uint(iv)%32))))
	m.StepsLeft = b - 1
	tL = Fn4729(m, tK, 0)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	tN = *(*int32)(unsafe.Add(a, uint32(i)+292))
	tO = *(*int32)(unsafe.Add(a, uint32(i)+276))
	*(*int32)(unsafe.Add(a, uint32(tN+tO<<3)+4)) = tL
	tP = *(*int32)(unsafe.Add(a, uint32(i)+276))
	iw = 1
	*(*int32)(unsafe.Add(a, uint32(i)+276)) = tP + iw
	dm = dm + 4
	dn = dn + iw
	goto bO
bR:
	iy = 12
	tS = *(*int32)(unsafe.Add(a, uint32(O)+8))
	m.StepsLeft = b - 1
	a8 = Fn4978(m, tS<<2+iy)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4857(m, ix, a8)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = iz
	a9 = iy
	iA = iz
	do = 0
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(iA) <= uint32(do) {
		iB = a8
		iC = 300
		goto bV
	}
	tV = *(*int32)(unsafe.Add(a, uint32(a9+O)))
	m.StepsLeft = b - 1
	tW = Fn4807(m, tV, 8553177)
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8+a9))) = tW
	tY = *(*int32)(unsafe.Add(a, uint32(O)+8))
	a9 = a9 + 4
	iA = tY
	do = do + 1
	goto fM
bU:
	dq = 0
	goto J
bW:
	iG = 0
	goto bY
fN:
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = eE
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = eE
	m.StepsLeft = b - 1
	uB = Fn4761(m, c+384, 0)
	a = m.M
	b = m.StepsLeft
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	dx = c + 568
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+8)))
	if iX == 10 {
		goto fO
	}
	iZ = dx
	bc = iX
fP:
	if bc == 0 {
		goto fQ
	}
	if bc == 8 {
		goto fR
	}
	m.StepsLeft = b - 1
	uH = Fn667(m, bc)
	a = m.M
	b = m.StepsLeft
	dy = uH
au:
	uI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = uB
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = uI
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = dy
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8624745, c+368)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	uz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = uz
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8448861, c+352)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = ar
	m.StepsLeft = b - 1
	uv = Fn4761(m, c+424, 0)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	ux = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = uv
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = ux
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8625054, c+400)
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fT:
	goto fS
bH:
	m.StepsLeft = b - 1
	Fn4809(m, c+568, iL)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(c)+568))
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = ar
	iR = base.I32_wrap_i64(int64(uint64(ar) >> 32))
	if iR&151552 != 0 {
		goto fT
	}
	iS = iR
	eE = ar
	goto bI
bK:
	yN = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = yN
	m.StepsLeft = b - 1
	uj = Fn4858(m, c+392, iT)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	if uj == 0 {
		goto fN
	}
	goto bL
bM:
	up = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = up | 2048
	uq = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = uq&-16781313 | 16777216
	goto bN
fO:
	iY = *(*int32)(unsafe.Add(a, uint32(dx)))
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+16)))
	iZ = iY + 8
	bc = uD
	goto fP
fQ:
	dy = 8510066
	goto au
fR:
	uE = *(*int32)(unsafe.Add(a, uint32(iZ)))
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+16))
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+4))
	dy = uG + 16
	goto au
fU:
	vG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = vG
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8394650, c+224)
	a = m.M
	b = m.StepsLeft
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fV:
	vE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = vE
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8547031, c+208)
	a = m.M
	b = m.StepsLeft
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fW:
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = R | 2
	kL = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = kL
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = kL
	m.StepsLeft = b - 1
	vB = Fn4761(m, c+248, 0)
	a = m.M
	b = m.StepsLeft
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = ji
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = vB
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8535882, c+240)
	a = m.M
	b = m.StepsLeft
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	vz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = vz
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8621252, c+288)
	a = m.M
	b = m.StepsLeft
	vA = m.ExcPending
	if vA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fY:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = as
	m.StepsLeft = b - 1
	vv = Fn4761(m, c+328, 0)
	a = m.M
	b = m.StepsLeft
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	vx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = vv
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = vx
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8625099, c+304)
	a = m.M
	b = m.StepsLeft
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fZ:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8450912, 0)
	a = m.M
	b = m.StepsLeft
	vu = m.ExcPending
	if vu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f0:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8426554, 0)
	a = m.M
	b = m.StepsLeft
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f1:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8539786, 0)
	a = m.M
	b = m.StepsLeft
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8512994, 0)
	a = m.M
	b = m.StepsLeft
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f3:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8539985, 0)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	i1 = 36
	if Q&i1 == i1 {
		goto f3
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uK = *(*int32)(unsafe.Add(a, uint32(i3)+8))
	if i0&1 != 0 {
		goto f4
	}
	i4 = Q
f5:
	i5 = g + 88
	dA = i3 + 12
	aj = i4
	dB = uK
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dB == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(dA)))
	i6 = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	uL = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	m.StepsLeft = b - 1
	e = Fn4751(m, uL+8)
	a = m.M
	b = m.StepsLeft
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = 0
	m.StepsLeft = b - 1
	uN = Fn4859(m, g, e, ak)
	a = m.M
	b = m.StepsLeft
	uO = m.ExcPending
	if uO != 0 {
		goto a
	}
	uP = 12715592
	uQ = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = e
	if ak == 0 {
		goto f7
	}
	if aj&64 == 0 {
		goto av
	}
	uT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = uT | 16
av:
	i7 = 0
	if dz == i7 {
		goto f8
	}
	m.StepsLeft = b - 1
	Fn4809(m, c+568, dz)
	a = m.M
	b = m.StepsLeft
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(c)+568))
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = as
	i8 = base.I32_wrap_i64(int64(uint64(as) >> 32))
	if i8&151552 != 0 {
		goto fY
	}
	R = i8
	eF = as
f9:
	if i6 == 0 {
		dC = i7
		goto aw
	}
	al = *(*int32)(unsafe.Add(a, uint32(i6)+8))
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if uV&64 != 0 {
		dC = al
		goto aw
	}
	uW = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = uW + 1
	dC = al
aw:
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i9 == 0 {
		goto ga
	}
	dD = i9
gb:
	dE = *(*int32)(unsafe.Add(a, uint32(i5)+16))
	uZ = *(*int32)(unsafe.Add(a, uint32(i5)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(dE+(uZ|dD)<<2)))
	if ja == -1 {
		goto ax
	}
	dF = ja + dE
	jb = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	if jb == e {
		dH = dF
		goto ay
	}
	be = dF
	bf = jb
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if base.B2i32(bf == 0)|base.B2i32(u0 != dD) != 0 {
		goto az
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	u1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if jc != u1 {
		goto az
	}
	m.StepsLeft = b - 1
	u2 = Fn10583(m, bf+16, e+16, jc)
	a = m.M
	b = m.StepsLeft
	if u2 == 0 {
		dH = be
		goto ay
	}
az:
	jd = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if jd == -1 {
		goto ax
	}
	dG = jd + dE
	je = *(*int32)(unsafe.Add(a, uint32(dG)+20))
	if je != e {
		be = dG
		bf = je
		goto gc
	}
	dH = dG
ay:
	jf = dH
gd:
	if jf != 0 {
		goto fX
	}
	jg = bd + 12
	u3 = *(*int32)(unsafe.Add(a, uint32(jg)))
	if u3 != 0 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = base.B2i32(ak|R&33554431 == 0)
z:
	vh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uN != 0 {
		goto gf
	}
	jn = 0
gg:
	dK = int32(uint32(vh)>>9)&128 | jn | aj
	if dK&128 != 0 {
		goto gh
	}
gi:
	yQ = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = yQ
	m.StepsLeft = b - 1
	am = Fn771(m, g, e, c+568, dK, dC, c+200)
	a = m.M
	b = m.StepsLeft
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	if ak != 0 {
		goto gj
	}
gk:
	if i2 == 0 {
		goto aA
	}
	jo = 0
	m.StepsLeft = b - 1
	Fn4808(m, am+16, i2, jo, 8, jo)
	a = m.M
	b = m.StepsLeft
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	vl = *(*int32)(unsafe.Add(a, uint32(am)+16))
	m.StepsLeft = b - 1
	vm = Fn244(m, vl, 8565273, 8, 0)
	a = m.M
	b = m.StepsLeft
	if vm == 0 {
		goto aA
	}
	vn = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = vn | 268435456
aA:
	*(*int32)(unsafe.Add(a, _consts[67])) = uQ
	dA = dA + 4
	aj = dK
	dB = dB - 1
	goto f6
f4:
	if Q&32 != 0 {
		goto f2
	}
	if Q&6 != 0 {
		goto f1
	}
	if Q&64 != 0 {
		goto f0
	}
	i4 = Q | 64
	goto f5
f7:
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if uR&1 != 0 {
		goto fZ
	}
	if aj&64 == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8426857, 0)
	a = m.M
	b = m.StepsLeft
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	R = 0
	eF = 0
	goto f9
ga:
	m.StepsLeft = b - 1
	uX = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	uY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dD = uY
	goto gb
ax:
	jf = 0
	goto gd
ge:
	jh = c + 568
	m.StepsLeft = b - 1
	Fn4784(m, jh, jg, 0)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	if R&33554431 == 0 {
		goto z
	}
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if u5 == 11 {
		goto z
	}
	yP = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = yP
	m.StepsLeft = b - 1
	u6 = Fn4858(m, c+280, jh)
	a = m.M
	b = m.StepsLeft
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	if u6 != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = eF
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = eF
	m.StepsLeft = b - 1
	ji = Fn4761(m, c+272, 0)
	a = m.M
	b = m.StepsLeft
	u8 = m.ExcPending
	if u8 != 0 {
		goto a
	}
	if R&524288 == 0 {
		goto gl
	}
gm:
	dI = c + 568
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+8)))
	if jj == 10 {
		goto gn
	}
	jl = dI
	dJ = jj
gp:
	switch dJ {
	case 0:
		jm = 8510066
		goto aB
	default:
	case 2:
		goto gq
	case 3:
		goto gr
	case 8:
		goto gs
	}
	m.StepsLeft = b - 1
	ve = Fn667(m, dJ)
	a = m.M
	b = m.StepsLeft
	bg = ve
A:
	vf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ji
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = vf
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = bg
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8624926, c+256)
	a = m.M
	b = m.StepsLeft
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gl:
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if u9 == 1 {
		goto fW
	}
	goto gm
gn:
	jk = *(*int32)(unsafe.Add(a, uint32(dI)))
	va = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+16)))
	jl = jk + 8
	dJ = va
	goto gp
aB:
	bg = jm
	goto A
gr:
	jm = 8535465
	goto aB
gq:
	bg = 8542427
	goto A
gs:
	vb = *(*int32)(unsafe.Add(a, uint32(jl)))
	vc = *(*int32)(unsafe.Add(a, uint32(vb)+16))
	vd = *(*int32)(unsafe.Add(a, uint32(vc)+4))
	bg = vd + 16
	goto A
gf:
	jn = 512
	goto gg
gh:
	if R&33554431 == 0 {
		goto fV
	}
	if aj&16 != 0 {
		goto fU
	}
	goto gi
gj:
	m.StepsLeft = b - 1
	Fn4860(m, am, e, dz, ak)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	goto gk
gt:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = C
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8537533, c+192)
	a = m.M
	b = m.StepsLeft
	wl = m.ExcPending
	if wl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gu:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = C
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8537487, c+176)
	a = m.M
	b = m.StepsLeft
	wk = m.ExcPending
	if wk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	vJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	C = Fn4751(m, vJ+8)
	a = m.M
	b = m.StepsLeft
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = S
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if vL&64 != 0 {
		goto gv
	}
	vM = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = vM + 1
	jp = 262
gw:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = jp
	m.StepsLeft = b - 1
	vN = Fn578(m, c+568)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	dL = 1
	vP = *(*int32)(unsafe.Add(a, uint32(u)+148))
	vQ = *(*int32)(unsafe.Add(a, uint32(u)+140))
	jq = vQ<<(uint(dL)%32)&8 ^ 24
	jr = *(*int32)(unsafe.Add(a, uint32(u)+152))
	bh = vP + jq*(jr-dL)
	dM = jr
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dM == 0 {
		jt = dL
		goto aC
	}
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(bh+8))))
	if vR != 0 {
		goto gy
	}
gz:
	bh = bh + (0 - jq)
	dM = dM - 1
	goto gx
gv:
	jp = 6
	goto gw
gA:
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = jt
	m.StepsLeft = b - 1
	vW = Fn578(m, c+544)
	a = m.M
	b = m.StepsLeft
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = C
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if vY&64 != 0 {
		goto gB
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = vZ + 1
	ju = 262
gC:
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = ju
	m.StepsLeft = b - 1
	v0 = Fn578(m, c+512)
	a = m.M
	b = m.StepsLeft
	v1 = m.ExcPending
	if v1 != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(u)+308))
	if dN != 0 {
		goto gD
	}
	jx = jw
gE:
	if jx != 0 {
		goto gu
	}
	if dN != 0 {
		goto gF
	}
	jy = 1
gG:
	if jy == 0 {
		goto gt
	}
	m.StepsLeft = b - 1
	v2 = Fn587(m, 1028, vN, vW, v0, dN)
	a = m.M
	b = m.StepsLeft
	v3 = m.ExcPending
	if v3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = v2
	jz = 0
	m.StepsLeft = b - 1
	Fn4784(m, c+488, c+540, jz)
	a = m.M
	b = m.StepsLeft
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if jA == 0 {
		dO = jz
		goto aD
	}
	an = *(*int32)(unsafe.Add(a, uint32(jA)+8))
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if v5&64 != 0 {
		dO = an
		goto aD
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = v6 + 1
	dO = an
aD:
	m.StepsLeft = b - 1
	x = Fn783(m, u, C, c+488, dO)
	a = m.M
	b = m.StepsLeft
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v8 | 64
	v9 = *(*int32)(unsafe.Add(a, uint32(c)+540))
	m.StepsLeft = b - 1
	Fn602(m, v9)
	a = m.M
	b = m.StepsLeft
	wa = m.ExcPending
	if wa != 0 {
		goto a
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if jB == 0 {
		goto b
	}
	jC = x + 20
	jD = 0
	m.StepsLeft = b - 1
	Fn4808(m, jC, jB, jD, 16, jD)
	a = m.M
	b = m.StepsLeft
	wb = m.ExcPending
	if wb != 0 {
		goto a
	}
	wc = *(*int32)(unsafe.Add(a, uint32(x)+20))
	m.StepsLeft = b - 1
	wd = Fn244(m, wc, 8587030, 10, 0)
	a = m.M
	b = m.StepsLeft
	if wd != 0 {
		goto gH
	}
gI:
	wf = *(*int32)(unsafe.Add(a, uint32(jC)))
	m.StepsLeft = b - 1
	wg = Fn244(m, wf, 8565273, 8, 0)
	a = m.M
	b = m.StepsLeft
	if wg == 0 {
		goto b
	}
	wh = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = wh | 268435456
	wi = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = wi&-16781313 | 16777216
	goto b
aC:
	goto gA
gJ:
	vT = *(*int32)(unsafe.Add(a, uint32(js)))
	vU = *(*int32)(unsafe.Add(a, uint32(vT)+20))
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+8))
	jt = vV + 1
	goto aC
gy:
	js = *(*int32)(unsafe.Add(a, uint32(bh)))
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(js)+12)))
	if vS&64 != 0 {
		goto gJ
	}
	goto gz
gB:
	ju = 6
	goto gC
gD:
	jx = jv
	goto gE
gF:
	jy = jw
	goto gG
gH:
	we = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = we | 2048
	goto gI
aE:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8536211, 0)
	a = m.M
	b = m.StepsLeft
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8563294, 0)
	a = m.M
	b = m.StepsLeft
	wW = m.ExcPending
	if wW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gL:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8410286, 0)
	a = m.M
	b = m.StepsLeft
	wV = m.ExcPending
	if wV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gM:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = y
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8512724, c+160)
	a = m.M
	b = m.StepsLeft
	wU = m.ExcPending
	if wU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	dR = *(*int32)(unsafe.Add(a, uint32(dP)))
	wp = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	y = *(*int32)(unsafe.Add(a, uint32(wp)+8))
	wq = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	wr = int32(*(*uint16)(unsafe.Add(a, uint32(wq))))
	if wr != 64 {
		goto gM
	}
	jH = dR + 12
	jI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if jI == 5 {
		goto gN
	}
	dX = jI
gO:
	if dX == 8 {
		goto gP
	}
	jU = dX
gQ:
	if jU == 12 {
		goto gR
	}
gS:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = y
	m.StepsLeft = b - 1
	Fn4464(m, 128, 8707326, c+144)
	a = m.M
	b = m.StepsLeft
	wJ = m.ExcPending
	if wJ != 0 {
		goto a
	}
g:
	dP = dP + 4
	dQ = dQ + 1
	goto bC
gN:
	jJ = y + 16
	jK = 8444608
	if jJ == jK {
		goto gT
	}
	dS = jJ
	dT = jK
	dU = 5
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dU == 0 {
		goto gV
	}
	dV = 1
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(wt)+uint32(_consts[30]))))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(ws)+uint32(_consts[30]))))
	if jL == jM {
		dS = dS + dV
		dT = dT + dV
		dU = dU - dV
		goto gU
	}
	dW = jL - jM
aF:
	if dW == 0 {
		goto gW
	}
	wD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dX = wD
	goto gO
gT:
	dW = 0
	goto aF
gV:
	dW = 0
	goto aF
gW:
	m.StepsLeft = b - 1
	Fn4784(m, c+568, jH, 0)
	a = m.M
	b = m.StepsLeft
	wu = m.ExcPending
	if wu != 0 {
		goto a
	}
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if wv == 4 {
		goto gX
	}
	m.StepsLeft = b - 1
	wx = Fn4660(m, c+568, 0)
	a = m.M
	b = m.StepsLeft
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	jN = wx
gY:
	*(*int32)(unsafe.Add(a, _consts[42])) = jN
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+577)))
	if wz == 0 {
		goto g
	}
	jO = *(*int32)(unsafe.Add(a, uint32(c)+568))
	wA = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = wA - 1
	*(*int32)(unsafe.Add(a, uint32(jO))) = jP
	if jP != 0 {
		goto g
	}
	wB = *(*int32)(unsafe.Add(a, uint32(c)+568))
	m.StepsLeft = b - 1
	Fn4646(m, wB)
	a = m.M
	b = m.StepsLeft
	wC = m.ExcPending
	if wC != 0 {
		goto a
	}
	goto g
gX:
	ww = *(*int32)(unsafe.Add(a, uint32(c)+568))
	jN = ww
	goto gY
gZ:
	j0 = *(*int32)(unsafe.Add(a, _consts[61]))
	wN = *(*int32)(unsafe.Add(a, uint32(j0)+8))
	j1 = -1
	ec = wN
	ed = j0 + 12
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ec == 0 {
		ef = j1
		goto B
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	if l0 == ee {
		goto g1
	}
	if ee == 0 {
		goto g2
	}
	wO = int32(*(*uint16)(unsafe.Add(a, uint32(ee))))
	if wO != 538 {
		ef = j1
		goto B
	}
g2:
	ec = ec - 1
	ed = ed + 4
	goto g0
g3:
	jZ = *(*int32)(unsafe.Add(a, _consts[61]))
	wK = *(*int32)(unsafe.Add(a, uint32(jZ)+8))
	d8 = -1
	d9 = wK
	ea = jZ + 12
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d9 == 0 {
		bi = d8
		goto r
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if l0 == eb {
		goto g5
	}
	if eb == 0 {
		goto g6
	}
	wL = int32(*(*uint16)(unsafe.Add(a, uint32(eb))))
	if wL != 538 {
		bi = d8
		goto r
	}
	d9 = d9 - 1
	ea = ea + 4
	goto g4
gP:
	jQ = y + 16
	jR = 8529183
	if jQ == jR {
		goto g7
	}
	dY = jQ
	dZ = jR
	d0 = 8
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d0 == 0 {
		goto g9
	}
	d1 = 1
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(wF)+uint32(_consts[30]))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(wE)+uint32(_consts[30]))))
	if jS == jT {
		dY = dY + d1
		dZ = dZ + d1
		d0 = d0 - d1
		goto g8
	}
	d2 = jS - jT
aG:
	if d2 == 0 {
		goto g3
	}
	wG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jU = wG
	goto gQ
g7:
	d2 = 0
	goto aG
g9:
	d2 = 0
	goto aG
gR:
	jV = y + 16
	jW = 8449328
	if jV == jW {
		goto ha
	}
	d3 = jV
	d4 = jW
	d5 = 12
hb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d5 == 0 {
		goto hc
	}
	d6 = 1
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(wI)+uint32(_consts[30]))))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(wH)+uint32(_consts[30]))))
	if jX == jY {
		d3 = d3 + d6
		d4 = d4 + d6
		d5 = d5 - d6
		goto hb
	}
	d7 = jX - jY
aH:
	if d7 == 0 {
		goto gZ
	}
	goto gS
ha:
	d7 = 0
	goto aH
hc:
	d7 = 0
	goto aH
hd:
	if bi != -1 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8410358, 0)
	a = m.M
	b = m.StepsLeft
	wM = m.ExcPending
	if wM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
he:
	goto hd
r:
	goto he
g5:
	bi = 0
	goto r
g6:
	bi = d8
	goto r
hf:
	if ef == -1 {
		goto gL
	}
	wP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if wP != 0 {
		goto gK
	}
	m.StepsLeft = b - 1
	Fn4784(m, c+568, jH, 0)
	a = m.M
	b = m.StepsLeft
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if wR != 4 {
		goto aE
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+568))
	if 2 <= uint32(j2) {
		goto aE
	}
	if j2 != 1 {
		goto g
	}
	j3 = *(*int32)(unsafe.Add(a, _consts[43]))
	wS = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	*(*int32)(unsafe.Add(a, uint32(j3)+4)) = wS | -2147483648
	goto g
B:
	goto hf
g1:
	ef = 0
	goto B
bj:
	ej = *(*int32)(unsafe.Add(a, _consts[43]))
	kb = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	if kb&32768 == 0 {
		goto hg
	}
	ek = ej
hh:
	el = *(*int32)(unsafe.Add(a, uint32(ek)+44))
	*(*int32)(unsafe.Add(a, uint32(ek)+44)) = el + 1
	*(*int32)(unsafe.Add(a, _consts[45])) = el
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = E
	xg = 674
	*(*uint16)(unsafe.Add(a, uint32(c)+568)) = uint16(xg)
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = el
	m.StepsLeft = b - 1
	xh = Fn415(m, 12715448, c+568)
	a = m.M
	b = m.StepsLeft
	xi = m.ExcPending
	if xi != 0 {
		goto a
	}
	goto bk
hg:
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = kb | 32768
	xf = *(*int32)(unsafe.Add(a, _consts[43]))
	ek = xf
	goto hh
bl:
	m.StepsLeft = b - 1
	xl = Fn4838(m, 0)
	a = m.M
	b = m.StepsLeft
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = xl
	goto bm
hi:
	if ao != 0 {
		goto hj
	}
hk:
	*(*int32)(unsafe.Add(a, _consts[44])) = j4
	m.StepsLeft = b - 1
	Fn4930(m, bj)
	a = m.M
	b = m.StepsLeft
	yC = m.ExcPending
	if yC != 0 {
		goto a
	}
	goto b
bn:
	en = 0
	eo = bj
	kc = em
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kc) <= uint32(en) {
		goto hi
	}
	xn = *(*int32)(unsafe.Add(a, uint32(eo)))
	kd = *(*int32)(unsafe.Add(a, _consts[43]))
	xo = *(*int32)(unsafe.Add(a, uint32(kd)+68))
	ke = xo + xn*28
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+24)))
	if xp == 42 {
		goto hm
	}
	kf = 8
hn:
	xq = *(*int32)(unsafe.Add(a, uint32(kd)+64))
	*(*int32)(unsafe.Add(a, uint32(ke+kf))) = xq
	xr = *(*int32)(unsafe.Add(a, uint32(D)+8))
	en = en + 1
	eo = eo + 4
	kc = xr
	goto hl
hm:
	kf = 4
	goto hn
bo:
	m.StepsLeft = b - 1
	xt = Fn4751(m, kh+8)
	a = m.M
	b = m.StepsLeft
	xu = m.ExcPending
	if xu != 0 {
		goto a
	}
	xv = *(*int32)(unsafe.Add(a, uint32(D)+8))
	U = xt
	ep = xv
	goto bp
ho:
	m.StepsLeft = b - 1
	Fn4930(m, eq)
	a = m.M
	b = m.StepsLeft
	x0 = m.ExcPending
	if x0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4803(m, xs)
	a = m.M
	b = m.StepsLeft
	x1 = m.ExcPending
	if x1 != 0 {
		goto a
	}
	if aq == ep {
		T = aq
		goto G
	}
	m.StepsLeft = b - 1
	x2 = Fn4838(m, 0)
	a = m.M
	b = m.StepsLeft
	x3 = m.ExcPending
	if x3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bj+aq<<2))) = x2
	kz = *(*int32)(unsafe.Add(a, _consts[43]))
	x4 = *(*int32)(unsafe.Add(a, uint32(kz)+68))
	x5 = *(*int32)(unsafe.Add(a, uint32(kz)+64))
	*(*int32)(unsafe.Add(a, uint32(x4+ki*28)+8)) = x5
	T = aq
	goto G
br:
	es = 0
	et = eq
	kj = bn
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kj-1) <= uint32(es) {
		goto ho
	}
	xz = *(*int32)(unsafe.Add(a, uint32(et)))
	kk = *(*int32)(unsafe.Add(a, _consts[43]))
	xA = *(*int32)(unsafe.Add(a, uint32(kk)+68))
	kl = xA + xz*28
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(kl)+24)))
	if xB == 42 {
		goto hq
	}
	km = 8
hr:
	xC = *(*int32)(unsafe.Add(a, uint32(kk)+64))
	*(*int32)(unsafe.Add(a, uint32(kl+km))) = xC
	xD = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	es = es + 1
	et = et + 4
	kj = xD
	goto hp
hq:
	km = 4
	goto hr
bs:
	kn = 0
	goto bt
bu:
	xI = *(*int32)(unsafe.Add(a, uint32(ko)+100))
	*(*int32)(unsafe.Add(a, uint32(xI+E<<4)+4)) = eu
	goto bv
bw:
	xP = *(*int32)(unsafe.Add(a, _consts[59]))
	ew = *(*int32)(unsafe.Add(a, uint32(xP)+88))
	if U == ew {
		goto E
	}
	ex = *(*int32)(unsafe.Add(a, uint32(U)+12))
	xQ = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	if ex == xQ {
		goto hs
	}
ht:
	xR = 8
	*(*uint8)(unsafe.Add(a, uint32(z)+27)) = uint8(xR)
	m.StepsLeft = b - 1
	xS = Fn4819(m, U)
	a = m.M
	b = m.StepsLeft
	xT = m.ExcPending
	if xT != 0 {
		goto a
	}
	kx = xS
	goto bx
hs:
	ey = 0
	if ex == ey {
		eC = ey
		goto aI
	}
	ez = U + 16
	eA = ew + 16
	kt = ex
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if ku == kv {
		goto hv
	}
	eC = ku - kv
aI:
	if eC == 0 {
		goto E
	}
	goto ht
hv:
	eB = 1
	kw = kt - eB
	if kw != 0 {
		ez = ez + eB
		eA = eA + eB
		kt = kw
		goto hu
	}
	eC = ey
	goto aI
by:
	xV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = xV | 1
	goto bz
bA:
	m.StepsLeft = b - 1
	xW = Fn4838(m, 0)
	a = m.M
	b = m.StepsLeft
	xX = m.ExcPending
	if xX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bm+eq))) = xW
	ky = *(*int32)(unsafe.Add(a, _consts[43]))
	xY = *(*int32)(unsafe.Add(a, uint32(ky)+68))
	xZ = *(*int32)(unsafe.Add(a, uint32(ky)+64))
	*(*int32)(unsafe.Add(a, uint32(xY+eu*28)+8)) = xZ
	goto bB
hj:
	x6 = *(*int32)(unsafe.Add(a, _consts[43]))
	kA = *(*int32)(unsafe.Add(a, uint32(x6)+64))
	x7 = 12715448
	x8 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = x8 - 1
	x9 = 671
	*(*uint16)(unsafe.Add(a, uint32(c)+568)) = uint16(x9)
	ya = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = ya
	m.StepsLeft = b - 1
	yb = Fn415(m, 12715448, c+568)
	a = m.M
	b = m.StepsLeft
	yc = m.ExcPending
	if yc != 0 {
		goto a
	}
	yd = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = yd
	m.StepsLeft = b - 1
	bp = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	ye = m.ExcPending
	if ye != 0 {
		goto a
	}
	yf = 2
	*(*uint8)(unsafe.Add(a, uint32(bp)+27)) = uint8(yf)
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = E
	yg = 162
	*(*uint8)(unsafe.Add(a, uint32(bp)+24)) = uint8(yg)
	yh = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = yh
	m.StepsLeft = b - 1
	yi = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	yj = m.ExcPending
	if yj != 0 {
		goto a
	}
	yk = 42
	*(*uint8)(unsafe.Add(a, uint32(yi)+24)) = uint8(yk)
	yl = 12715601
	ym = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	yn = 1
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(yn)
	m.StepsLeft = b - 1
	Fn4803(m, ao)
	a = m.M
	b = m.StepsLeft
	yo = m.ExcPending
	if yo != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(ym)
	kB = E << 4
	yp = 12715476
	yq = *(*int32)(unsafe.Add(a, _consts[43]))
	yr = *(*int32)(unsafe.Add(a, uint32(yq)+100))
	*(*int32)(unsafe.Add(a, uint32(kB+yr)+8)) = kA + 2
	kC = *(*int32)(unsafe.Add(a, _consts[43]))
	ys = *(*int32)(unsafe.Add(a, uint32(kC)+100))
	yt = *(*int32)(unsafe.Add(a, uint32(kC)+64))
	*(*int32)(unsafe.Add(a, uint32(kB+ys)+12)) = yt
	m.StepsLeft = b - 1
	eD = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	yu = m.ExcPending
	if yu != 0 {
		goto a
	}
	yv = 675
	*(*uint16)(unsafe.Add(a, uint32(eD)+24)) = uint16(yv)
	yw = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(eD)+8)) = j4
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = yw
	kD = *(*int32)(unsafe.Add(a, _consts[43]))
	yx = *(*int32)(unsafe.Add(a, uint32(kD)+68))
	kE = yx + (kA+1)*28
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(kE)+24)))
	if yy == 42 {
		goto hw
	}
	kF = 8
hx:
	yz = *(*int32)(unsafe.Add(a, uint32(kD)+64))
	*(*int32)(unsafe.Add(a, uint32(kE+kF))) = yz
	*(*int32)(unsafe.Add(a, _consts[45])) = w1
	yA = 12715448
	yB = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = yB - 1
	goto hk
hw:
	kF = 4
	goto hx
bg:
	yE = *(*int32)(unsafe.Add(a, uint32(kH)+68))
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(yE+kI*28-4))))
	if yF == 105 {
		goto f
	}
	goto D
	goto D
}
func Fn6232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bZ, oz, bR, cj, cU, hJ, hK, oA, oB, oC, oD, oE, hL, oF, oG, hM int32
	var oH, hN, oI, fh, fi, fj, cV, fk, hO, hP, hQ, ck, hR, hS, hT, hU int32
	var hV, hW, hX, hY, hZ, fl, h0, fm, h1, cu, fn, dE, bS, h2, h3, h4 int32
	var h5, dF, h6, h7, h8, h9, fo, fp, ia, ib, fq, ic, oJ, oK, oL, oM int32
	var id, fr, ie, dG, bC, ig, ih, fs, cW, ac, n, B, G, i, H, I int32
	var J, K, L, cX, C, e, k, cv, j, c, ft, h, ii, bh, o, l int32
	var ah, r, be, s, ai, D, dH, bf, w, q, N, O, x, u, dI, y int32
	var aj, p, U, z, V, E, v, F, ad, ae, P, Q, af, W, X, R int32
	var S, Y, bB, bv, oN, oO, ij, ik, dJ, il, im, g, d, Z, bi, in int32
	var io, ip, T, f, iq, ir, bj, oP, is, it, iu, oQ, iv, iw, ix, iy int32
	var iz, iA, iB, iC, iD, iE, bl, dK, iF, fu, iG, iH, oR, oS, fv, oT int32
	var oU, iI, iJ, dL, iK, fw, iL, fx, dM, fy, oV, dN, dO, dP, oW, oX int32
	var oY, iM, oZ, o0, o1, iN, o2, iO, o3, dQ, b8, cw, iP, o4, o5, o6 int32
	var o7, iQ, iR, o8, iS, iT, iU, iV, o9, pa, pb, pc, pd, iW, fz, iX int32
	var iY, dR, cx, fA, dS, pe, iZ, i0, fB, i1, fC, i2, fD, dT, fE, pf int32
	var dU, dV, dW, pg, ph, pi, cy, i3, i4, i5, dX, i6, i7, i8, pj, i9 int32
	var cl, dY, b9, pk, dZ, cz, pl, pm, pn, fF, fG, fH, ja, jb, jc, fI int32
	var jd, po, je, fJ, pp, pq, pr, jf, jg, ps, pt, fK, jh, d0, fL, cY int32
	var pu, ji, jj, pv, pw, fM, px, jk, fN, py, cZ, cA, pz, pA, pB, pC int32
	var pD, pE, d1, d2, pF, jl, pG, pH, d3, jm, pI, pJ, pK, jn, jo, pL int32
	var pM, jp, pN, pO, jq, d4, pP, jr, pQ, pR, pS, js, c0, pT, pU, pV int32
	var pW, fO, pX, pY, jt, pZ, ju, jv, p0, p1, jw, p2, p3, p4, p5, p6 int32
	var p7, jx, p8, p9, jy, qa, qb, jz, qc, qd, jA, qe, qf, fP, c1, qg int32
	var d5, cB, qh, fQ, fR, cC, d6, c2, qi, qj, qk, fS, fT, fU, jB, jC int32
	var jD, fV, jE, cm, jF, ql, jG, jH, qm, d7, d8, d9, qn, c3, cD, qo int32
	var qp, qq, qr, qs, qt, ea, eb, qu, jI, qv, qw, ec, jJ, qx, qy, qz int32
	var jK, jL, qA, qB, jM, jN, qC, jO, qD, qE, qF, qG, qH, jP, jQ, qI int32
	var qJ, qK, jR, qL, qM, qN, qO, qP, qQ, fW, qR, qS, qT, jS, qU, qV int32
	var qW, fX, qX, qY, qZ, q0, q1, q2, fY, q3, fZ, q4, jT, f0, jU, q5 int32
	var ed, ee, c4, f1, ef, jV, jW, q6, jX, jY, jZ, j0, j1, j2, q7, q8 int32
	var q9, t, A, f2, f3, aa, ag, j3, j4, cE, bD, f4, ra, bH, f5, j5 int32
	var f6, j6, j7, rb, j8, j9, rc, rd, re, rf, f7, rg, f8, ka, kb, cF int32
	var f9, ga, gb, eg, gc, rh, ri, kc, kd, gd, ge, gf, ke, kf, gg, gh int32
	var bI, gi, gj, rj, rk, gk, kg, rl, bT, b0, gl, bd, ca, c5, bU, gm int32
	var rm, rn, ro, rp, bV, kh, cb, gn, ki, rq, rr, kj, kk, rs, rt, gp int32
	var gq, gr, kl, eh, gs, ru, km, kn, ko, kp, kq, ei, ej, ek, el, c6 int32
	var em, gt, en, kr, gu, gv, c7, ks, rv, b1, c8, eo, rw, kt, gw, rx int32
	var ku, gx, kv, kw, kx, ry, cn, ky, kz, rz, kA, rA, kB, kC, kD, kE int32
	var kF, rB, kG, rC, gy, kH, rD, rE, kI, kJ, kK, kL, rF, kM, kN, gz int32
	var ep, kO, kP, kQ, rG, kR, kS, rH, kT, kU, rI, kV, kW, eq, rJ, c9 int32
	var rK, co, er, kX, kY, kZ, rL, rM, gA, rN, rO, k0, k1, k2, gB, gC int32
	var rP, k3, k4, k5, gD, es, et, k6, k7, k8, gE, k9, la, eu, ev, ew int32
	var ex, rQ, gF, da, rR, rS, gG, rT, gH, lb, lc, ld, le, lf, rU, lg int32
	var rV, lh, li, rW, rX, lj, rY, rZ, lk, ll, lm, ln, lo, lp, lq, lr int32
	var r0, ls, lt, lu, ey, lv, cp, db, gI, gJ, ez, r1, r2, gK, lw, lx int32
	var r3, ly, lz, gL, lA, lB, lC, lD, lE, lF, dc, bJ, dd, gM, de, df int32
	var lG, eA, r4, r5, lH, bE, gN, lI, r6, dg, r7, r8, r9, gO, cG, lJ int32
	var lK, lL, lM, lN, gP, lO, sa, sb, sc, gQ, sd, se, lP, gR, gS, lQ int32
	var lR, gT, lS, dh, sf, gU, lT, lU, sg, lV, lW, lX, lY, sh, si, bF int32
	var cH, cI, cc, b2, b3, cd, lZ, ma, sj, sk, sl, sm, sn, mb, so, sp int32
	var sq, sr, gV, bW, ss, gW, st, su, sv, bt, bK, bL, bM, bN, bO, bP int32
	var eB, ce, eC, eD, eE, eF, b4, cJ, mc, md, sw, me, sx, mf, sy, di int32
	var mg, sz, sA, sB, dj, b5, eG, mh, mi, sC, sD, eH, gX, sE, sF, sG int32
	var mj, mk, bm, bn, bo, bp, bq, br, gY, sH, ml, eI, eJ, mm, mn, mo int32
	var mp, eK, sI, mq, cK, cL, gZ, g0, g1, g2, g3, mr, ms, mt, mu, mv int32
	var mw, mx, g4, g5, g6, g7, g8, cf, g9, ha, sJ, sK, sL, sM, cq, sN int32
	var sO, sP, dk, sQ, sR, my, eL, eM, sS, sT, mz, sU, sV, mA, cM, sW int32
	var sX, mB, cN, mC, sY, sZ, mD, s0, mE, mF, s1, mG, mH, dl, mI, mJ int32
	var mK, mL, s2, mM, s3, mN, mO, mP, s4, mQ, mR, s5, mS, mT, s6, mU int32
	var s7, hb, s8, s9, hc, mV, mW, cO, dm, cP, cg, mX, hd, mY, he, eN int32
	var hf, ta, eO, eP, eQ, tb, tc, td, bG, eR, ch, mZ, eS, m0, m1, m2 int32
	var m3, m4, m5, cr, b6, bX, hg, bu, bs, bk, bQ, bY, hh, m6, hi, m7 int32
	var dn, m8, m9, na, nb, nc, nd, te, ne, nf, hj, tf, eT, hk, ng, nh int32
	var do, ni, tg, th, ti, dp, nj, tj, tk, tl, nk, tm, tn, to, tp, dq int32
	var nl, tq, tr, ts, dr, nm, tt, tu, tv, b7, nn, ds, no, tw, tx, ty int32
	var dt, np, tz, tA, tB, du, nq, tC, tD, tE, dv, nr, tF, tG, tH, dw int32
	var ns, tI, tJ, tK, dx, nt, tL, tM, tN, eU, hl, nu, nv, nw, eV, tO int32
	var nx, tP, tQ, ny, nz, tR, nA, tS, nB, hm, nC, nD, nE, nF, hn, eW int32
	var nG, tT, eX, ho, nH, nI, nJ, eY, tU, nK, tV, tW, nL, nM, tX, nN int32
	var tY, nO, hp, nP, nQ, nR, nS, hq, eZ, nT, tZ, nU, nV, nW, hr, t0 int32
	var nX, t1, ci, cs, t2, t3, nY, t4, e0, nZ, t5, t6, t7, n0, hs, n1 int32
	var n2, n3, t8, t9, ua, n4, e1, e2, n5, ub, uc, n6, n7, ht, n8, hu int32
	var e3, hv, ud, e4, e5, e6, ue, uf, ug, uh, hw, n9, hx, oa, hy, e7 int32
	var hz, ui, e8, e9, fa, uj, uk, ul, um, fb, un, ob, hA, uo, up, oc int32
	var od, fc, oe, uq, ur, us, hB, of, og, ut, oh, oi, oj, bw, bx, by int32
	var bz, bA, fd, uu, ok, cQ, ol, om, hC, uv, hD, on, hE, oo, uw, ux int32
	var uy, uz, dy, dz, dA, dB, dC, dD, op, oq, hF, hG, hH, cR, cS, cT int32
	var ct, or, os, hI, ot, ou, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, ab, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, uA, ov int32
	var bg, fe, ff int32
	var ow, ox, oy, fg, uB, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM int64
	_, _, _, _, _, _, _ = s2, tQ, tS, tT, tW, tY, tZ
	bZ = 0
	oz = m.G0
	bR = oz - 144
	m.G0 = bR
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	cU = *(*int32)(unsafe.Add(a, uint32(l3)))
	hJ = *(*int32)(unsafe.Add(a, uint32(l12)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+12))
	if hK == bZ {
		goto K
	}
	oA = int32(*(*uint16)(unsafe.Add(a, uint32(l12)+92)))
	oB = *(*int32)(unsafe.Add(a, uint32(hJ)+16))
	m.StepsLeft = b - 1
	oC = m.T0[hK].(func(*base.Module, int32, int32) int32)(m, oA, oB)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto L
	}
	if oC == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 133
	bg = bR
b:
	fe = 0
	ff = bg
r:
	m.G0 = ff + 144
	m.StepsLeft = b
	return fe
K:
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = l10
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = cj
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	switch oE - 129 {
	case 0, 1, 3:
		goto aL
	default:
		fh = l11
		fi = bZ
		fj = cU
		cV = bZ
		fk = bZ
	case 8:
		goto aM
	}
M:
	hO = 0
	*(*uint16)(unsafe.Add(a, uint32(cj)+1)) = uint16(hO)
	if l13 != 0 {
		goto aN
	}
	hP = hO
aO:
	hQ = -1
	ck = l0
	hR = l1
	hS = l2
	hT = l3
	hU = l4
	hV = l5
	hW = l6
	hX = l7
	hY = l8
	hZ = l9
	fl = l5 + 6
	h0 = fh
	fm = l12
	h1 = l13
	cu = fi
	fn = fj
	dE = bR
	bS = l5 + cj + 3
	h2 = cj
	h3 = cj
	h4 = hQ
	h5 = hQ
	dF = cV
	h6 = bZ
	h7 = 1
	h8 = bZ
	h9 = base.B2i32(l13 == 0)
	fo = fk
	fp = int32(uint32(cV) >> 8)
	ia = hP
	ib = l12 + 44
	fq = base.B2i32(cV == 65535)
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(cu != 0)&fo != 0 {
		goto aQ
	}
	ie = fl
	dG = bS
aR:
	*(*int32)(unsafe.Add(a, uint32(dE)+140)) = fn
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(dE)+136)) = bC
	ig = 1
	ih = int32(uint32(ck)>>18) & ig
	fs = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	cW = -1
	ac = ck
	n = hR
	B = hS
	G = hT
	i = hU
	H = hV
	I = hW
	J = hX
	K = hY
	L = hZ
	cX = ie
	C = h0
	e = fm
	k = h1
	cv = dG
	j = fn
	c = dE
	ft = bC
	h = cW
	ii = bC
	bh = cW
	o = bC
	l = ck
	ah = bC
	r = cW
	be = cW
	s = bC
	ai = bC
	D = dG
	dH = cW
	bf = bC
	w = h2
	q = ck & 524288
	N = int32(uint32(ck)>>3) & ig
	O = h3
	x = h4
	u = h5
	dI = dG
	y = fs
	aj = bC
	p = bC
	U = dF
	z = h6
	V = h7
	E = ck & 655360
	v = h8
	F = h9
	ad = ih
	ae = base.B2i32(ih == bC)
	P = fs - -64
	Q = fs + 160
	af = bC
	W = fo
	X = fp
	R = ia
	S = ib
	Y = fq
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	bv = bB & -65536
	if k == 0 {
		g = cX
		d = cv
		Z = dI
		goto s
	}
	oN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	oO = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ij = oN + oO
	if uint32(ij-100) < uint32(cv) {
		goto aT
	}
	if uint32(cv) < uint32(dI) {
		goto aU
	}
	dJ = cv
aV:
	if base.B2i32(uint32(bB) < 2150891520)|base.B2i32(2151612417 <= uint32(bv)) == 0 {
		goto aW
	}
	il = dJ - D
	if uint32(2147483627-cX) < uint32(il) {
		goto aX
	}
	im = cX + il
	if uint32(im) < 65537 {
		g = im
		d = D
		Z = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
L:
	m.StepsLeft = b
	return 0
aM:
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+3)))
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(l12)+94)))
	*(*uint16)(unsafe.Add(a, uint32(bR)+26)) = uint16(oH)
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = l11
	hN = 8
	oI = hM<<(uint(hN)%32) | int32(uint32(hM)>>(uint(hN)%32))
	*(*uint16)(unsafe.Add(a, uint32(bR)+24)) = uint16(oI)
	fh = bR + 20
	fi = bZ
	fj = cU
	cV = bZ
	fk = bZ
	goto M
aL:
	hL = 4
	oF = int32(*(*uint16)(unsafe.Add(a, uint32(cU-hL))))
	oG = *(*int32)(unsafe.Add(a, uint32(cU)))
	fh = l11
	fi = oF
	fj = cU + hL
	cV = oG
	fk = 1
	goto M
aN:
	hP = bR + 136
	goto aO
aQ:
	ic = 0
	if base.B2i32(fq == ic)&base.B2i32(cu != dF) == ic {
		goto aY
	}
	*(*uint8)(unsafe.Add(a, uint32(bS)+2)) = uint8(dF)
	*(*uint8)(unsafe.Add(a, uint32(bS)+1)) = uint8(fp)
	oL = 126
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(oL)
	oM = int32(uint32(cu) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bS)+3)) = uint8(oM)
	id = 4
	fr = 5
aZ:
	*(*uint8)(unsafe.Add(a, uint32(id+bS))) = uint8(cu)
	ie = fl + fr
	dG = fr + bS
	goto aR
aY:
	oJ = 125
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(oJ)
	oK = int32(uint32(cu) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bS)+1)) = uint8(oK)
	id = 2
	fr = 3
	goto aZ
s:
	bi = bB & 65535
	if af != 0 {
		goto a0
	}
	in = 1
a1:
	if ft != 0 {
		goto a2
	}
	io = dH
a3:
	ip = base.B2i32(uint32(bB) < 2150891520) | base.B2i32(2151612416 < uint32(bv))
	if ip != 0 {
		goto a4
	}
	T = dH
a5:
	if ip != 0 {
		goto a6
	}
	f = ii
a7:
	iq = 65536
	ir = 139
	bj = 0
	switch int32(uint32(bB)>>16) - 32768 {
	case 0, 1, 25:
		goto a8
	case 2:
		goto a9
	case 3:
		goto ba
	case 4, 33:
		goto bb
	case 5:
		goto bc
	case 6:
		goto bd
	case 7:
		goto be
	case 8:
		goto bf
	case 9:
		goto bg
	case 10, 14:
		goto bh
	case 11, 12:
		goto bi
	default:
	case 15:
		g4 = F
		g5 = bj
		g6 = ir
		g7 = bj
		g8 = bj
		cf = ai
		g9 = bj
		ha = 1
		goto t
	case 16:
		goto bj
	case 17, 19, 20:
		goto bk
	case 18:
		goto bl
	case 21:
		goto bm
	case 22:
		goto bn
	case 23:
		goto bo
	case 24:
		goto bp
	case 26:
		goto bq
	case 27:
		goto br
	case 32:
		goto bs
	case 34:
		goto bt
	case 35:
		goto bu
	case 36:
		goto bv
	case 37:
		goto bw
	case 38:
		goto bx
	case 39:
		goto by
	case 40:
		goto bz
	case 41, 45:
		goto u
	case 42:
		goto bA
	case 43, 44:
		goto N
	case 46, 48:
		goto bB
	case 47, 49:
		goto bC
	case 50:
		goto bD
	case 51:
		goto bE
	case 52, 53, 54:
		t = iq
		A = bj
		goto j
	case 55, 56, 57:
		goto bF
	case 58, 59, 60:
		goto bG
	case 61, 62, 63:
		goto bH
	}
	if 0 <= bB {
		co = bB
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 189
	bg = c
	goto b
aT:
	if uint32(cv) < uint32(ij) {
		goto bI
	}
	ik = 152
bJ:
	*(*int32)(unsafe.Add(a, uint32(i))) = ik
	bg = c
	goto b
bI:
	ik = 186
	goto bJ
aU:
	dJ = dI
	goto aV
aW:
	g = cX
	d = dJ
	Z = dJ
	goto s
aX:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
a0:
	in = dH
	goto a1
a2:
	io = in
	goto a3
a4:
	T = io
	goto a5
a6:
	f = d
	goto a7
a:
	uA = *(*int32)(unsafe.Add(a, uint32(ab)+140))
	ov = uA + 4
	*(*int32)(unsafe.Add(a, uint32(ab)+140)) = ov
	ac = ak
	n = al
	B = am
	G = an
	i = ao
	H = ap
	I = aq
	J = ar
	K = as
	L = at
	cX = au
	C = av
	e = aw
	k = ax
	cv = ay
	j = ov
	c = ab
	ft = az
	h = aA
	ii = aB
	bh = aC
	o = aD
	l = aE
	ah = aF
	r = aG
	be = aH
	s = aI
	ai = aJ
	D = aK
	dH = aL
	bf = aM
	w = aN
	q = aO
	N = aP
	O = aQ
	x = aR
	u = aS
	dI = aT
	y = aU
	aj = aV
	p = aW
	U = aX
	z = aY
	V = aZ
	E = a0
	v = a1
	F = a2
	ad = a3
	ae = a4
	P = a5
	Q = a6
	af = a7
	W = a8
	X = a9
	R = ba
	S = bb
	Y = bc
	goto aS
O:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = or
	ab = c
	az = os
	aA = hI
	aB = f
	aC = hI
	aD = o
	aE = l
	aF = o
	aG = r
	aH = be
	aI = s
	aJ = ot
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = ou
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
g:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = cR
	av = C
	aw = e
	ax = k
	ay = cS
	ab = c
	az = cT
	aA = ct
	aB = f
	aC = ct
	aD = o
	aE = l
	aF = o
	aG = r
	aH = r
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = s
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
w:
	cR = hF
	cS = hG
	cT = 1
	ct = hH
	goto g
P:
	if cP&8 != 0 {
		goto bK
	}
	ol = 29
bL:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ol)
	om = d + 1
	if cQ != 0 {
		goto bM
	}
bN:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	switch hC - 10 {
	case 0, 3:
		goto bO
	default:
	}
bP:
	hD = cQ + om
	on = base.B2i32(cg == 0) | base.B2i32(cQ == 1)
	if h == -1 {
		goto bQ
	}
	if on == 0 {
		goto bR
	}
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(hD-1))))
	uz = *(*int32)(unsafe.Add(a, uint32(e)+160))
	dy = uy
	dz = h
	dA = h
	dB = o
	dC = o
	dD = uz | cg
k:
	if dm != 0 {
		goto bS
	}
	op = 0
bT:
	if dm != 0 {
		goto bU
	}
	oq = cP & -9
bV:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = hD
	ab = c
	az = 1
	aA = dz
	aB = f
	aC = dA
	aD = dB
	aE = oq
	aF = dC
	aG = dD
	aH = r
	aI = dy
	aJ = ai
	aK = D
	aL = T
	aM = s
	aN = w
	aO = q
	aP = op
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bW:
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(cO)
	cQ = 1
	goto P
i:
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = fg
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = fg
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = fg
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = fg
	bG = d + 4
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bG
	eR = 0
	ch = l & -9
	mZ = l & 131072
	eS = g
	m0 = eR
	m1 = j
	m2 = eR
	m3 = iE
	m4 = eR
	m5 = bj
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = m0
	b6 = m1
	bX = bG
	hg = m2
	bu = m3
	bs = m4
	bk = m5
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = b6 + 4
	bY = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if bY != -2146631680 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bQ
	n0 = -2
	if uint32(n0) <= uint32(h) {
		goto b0
	}
	hs = h
b1:
	if bu != 0 {
		goto b2
	}
	n1 = 1
b3:
	n2 = 0
	if base.B2i32(hg == 0)|base.B2i32(n1 == n2) == n2 {
		goto b4
	}
	if bu == base.B2i32(bv == -2146566144) {
		goto b5
	}
	n4 = 111
b6:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n4)
	if k == 0 {
		goto b7
	}
b8:
	cR = eS
	cS = d + 33
	cT = 1
	ct = hs
	goto g
l:
	if q == 0 {
		goto bW
	}
	mX = c + 68
	hd = 0
	mY = *(*int32)(unsafe.Add(a, _consts[68]))
	if hd < mY {
		goto b9
	}
	he = hd
ca:
	eN = hd
	hf = 10469120
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eN != he {
		goto cc
	}
	eO = he
cd:
	eP = cO
	eQ = eO
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < eQ {
		goto cf
	}
	tc = *(*int32)(unsafe.Add(a, uint32(eO<<2)+uint32(_consts[69])))
	td = tc | eP
	*(*uint8)(unsafe.Add(a, uint32(mX))) = uint8(td)
	cQ = eO + 1
	goto P
Q:
	if base.B2i32(bl == hc)|base.B2i32(dK != hc) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 12
	mV = l & 8
	if mV != 0 {
		goto cg
	}
	mW = 1
ch:
	cO = bl
	dm = int32(uint32(mV) >> 3)
	cP = l | 8
	cg = mW
	goto l
R:
	s8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(s8+bl))))
	hc = s9
	goto Q
x:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = hb
	bg = c
	goto b
t:
	sJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+92)))
	sK = sJ + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+92)) = uint16(sK)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(g6)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	sL = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = sL + 4
	sM = *(*int32)(unsafe.Add(a, uint32(e)+160))
	m.StepsLeft = b - 1
	cq = Fn6232(m, l, n, c+132, c+140, i, g5, c+84, c+76, c+88, c+80, c+12, C, e, R)
	a = m.M
	b = m.StepsLeft
	sN = m.ExcPending
	if sN != 0 {
		goto L
	}
	if cq == 0 {
		bg = c
		goto b
	}
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(e)+92)))
	sP = sO - 1
	*(*uint16)(unsafe.Add(a, uint32(e)+92)) = uint16(sP)
	dk = g8 & base.B2i32(0 < cq)
	if g7 != 0 {
		goto ci
	}
	if g4 == 0 {
		cM = dk
		goto y
	}
	my = 1
	eL = d
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = my - 1
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+2)))
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+1)))
	mz = sS + (eL + sT<<8)
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(mz))))
	if sU != 121 {
		my = eM
		eL = mz
		goto cj
	}
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if sV == 168 {
		goto ck
	}
	if 2 <= uint32(0-eM) {
		goto cl
	}
	if eM == 0 {
		goto cm
	}
	cM = base.B2i32(0 < cq)
y:
	if k == 0 {
		goto cn
	}
	mT = cM
co:
	s6 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	mU = s6 - 6
	if uint32(2147483627-g) < uint32(mU) {
		goto cp
	}
	s7 = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(s7)
	*(*int32)(unsafe.Add(a, uint32(d)+1)) = 7930624
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g + mU
	av = C
	aw = e
	ax = k
	ay = d + 6
	ab = c
	az = mT
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = cf
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = cq
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
S:
	g4 = mr
	g5 = ms
	g6 = mt
	g7 = mu
	g8 = mv
	cf = mw
	g9 = bj
	ha = mx
	goto t
z:
	mr = g3
	ms = gZ
	mt = g0
	mu = bj
	mv = g1
	mw = g2
	mx = 1
	goto S
h:
	gZ = cK
	g0 = ir
	g1 = bj
	g2 = cL
	g3 = F
	goto z
T:
	cK = 1
	cL = mq
	goto h
m:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(eK)
	sI = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = sI + 12
	mq = ai
	goto T
U:
	eK = 149
	goto m
V:
	mp = 0
	g4 = mp
	g5 = bj
	g6 = mn
	g7 = mo
	g8 = bj
	cf = ai
	g9 = 1
	ha = mp
	goto t
n:
	mm = 0
	mr = mm
	ms = bj
	mt = eI
	mu = eJ
	mv = bj
	mw = ai
	mx = mm
	goto S
c:
	gY = 0
	sH = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if t == A {
		goto cq
	}
	ml = 2
cr:
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = sH | ml
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = bm
	av = C
	aw = e
	ax = k
	ay = bn
	ab = c
	az = base.B2i32(ft != gY) & base.B2i32(A != gY)
	aA = f2
	aB = bo
	aC = bh
	aD = f3
	aE = l
	aF = ah
	aG = bp
	aH = be
	aI = bq
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = br
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
W:
	bm = g
	bn = f
	bo = f
	bp = mj
	bq = mk
	br = p
	goto c
X:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	mc = cJ - 29
	if int32(1)<<(uint(mc)%32)&33558543 != 0 {
		goto cs
	}
	md = 0
ct:
	if md != 0 {
		goto Y
	}
	switch cJ - 110 {
	case 0, 1:
		goto cu
	case 2:
		goto cv
	default:
	}
	if base.B2i32(cJ == 67)|base.B2i32(cJ == 80) != 0 {
		goto Y
	}
	if cJ != 93 {
		b5 = b4
		goto A
	}
	sw = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	me = 2
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+3)))
	if uint32((sx-15)&255) < uint32(me) {
		goto cw
	}
	mf = 0
cx:
	dj = sw + (b4 + mf)
B:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dj
	b5 = dj
A:
	eG = ce - b5
	if eG <= 0 {
		bm = eB
		bn = ce
		bo = eC
		bp = eD
		bq = eE
		br = eF
		goto c
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if 117 < uint32(mh) {
		goto Z
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(mh)+uint32(_consts[71]))))
	if mi == 0 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(mi)
	bm = eB
	bn = ce
	bo = eC
	bp = eD
	bq = eE
	br = eF
	goto c
e:
	if f4 != 0 {
		bm = bK
		bn = bL
		bo = bM
		bp = bN
		bq = bO
		br = bP
		goto c
	}
	eB = bK
	ce = bL
	eC = bM
	eD = bN
	eE = bO
	eF = bP
	goto X
aa:
	if 4 <= uint32(bH-29) {
		goto cy
	}
	lP = 1
	if base.B2i32(t == lP)&base.B2i32(A == lP) != 0 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	gR = -1
	gS = *(*int32)(unsafe.Add(a, uint32(bH<<2)+uint32(_consts[72])))
	lQ = 0
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	gT = base.I32_extend8_s(lR)
	if base.B2i32(q == lQ)|base.B2i32(-65 < gT) == lQ {
		goto cz
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(gT)
	lT = 255
	lU = 1
	if base.B2i32(uint32(A) < 2)|base.B2i32(30 < uint32(bH)) != 0 {
		bF = lU
		cH = lT
		cI = gS
		cc = gR
		b2 = aa
		b3 = ag
		goto o
	}
	sg = *(*int32)(unsafe.Add(a, uint32(e)+160))
	bF = lU
	cH = lT
	cI = gS
	cc = gR
	b2 = sg | base.B2i32(bH == 30)
	b3 = lR
o:
	if t == 0 {
		mj = b2
		mk = b3
		goto W
	}
	cd = cI + bD
	if A == 0 {
		goto cA
	}
	if A == 1 {
		goto cB
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(A)
	sq = int32(uint32(A) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(sq)
	sr = cI + 41
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sr)
	gV = f + 3
	if t == A {
		bt = gV
		goto f
	}
	if bF != 0 {
		goto cC
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(bH)
	if cc < 0 {
		bW = f + 4
		goto ab
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(cH)
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(cc)
	bW = f + 6
ab:
	if t == 65536 {
		goto cD
	}
	gW = t - A
	if gW == 1 {
		goto cE
	}
	*(*uint8)(unsafe.Add(a, uint32(bW)+2)) = uint8(gW)
	su = int32(uint32(gW) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bW)+1)) = uint8(su)
	sv = cd + 39
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(sv)
	bt = bW + 3
f:
	if bF != 0 {
		goto cF
	}
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(bH)
	if cc < 0 {
		goto cG
	}
	*(*uint8)(unsafe.Add(a, uint32(bt)+2)) = uint8(cH)
	*(*uint8)(unsafe.Add(a, uint32(bt)+1)) = uint8(cc)
	bK = g
	bL = bt + 3
	bM = f
	bN = b2
	bO = b3
	bP = p
	goto e
ac:
	lG = 1
	eA = bJ - 3
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ-lG))))
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ-2))))
	lH = r4 | r5<<8
	bE = eA - lH
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if cE^lG|base.B2i32(gN != 133) == 0 {
		goto cH
	}
	if 1 < uint32((gN+123)&255) {
		dg = gN
		goto ad
	}
	r6 = bD + 122
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(r6)
	bK = dc
	bL = bJ
	bM = dd
	bN = de
	bO = df
	bP = bU
	goto e
ae:
	dc = lA
	bJ = lB
	dd = lC
	gM = lD
	de = lE
	df = lF
	goto ac
af:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
ag:
	cp = ey
	db = lv
	gI = ey + 1
	gJ = ey ^ -1
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if db != 0 {
		goto cJ
	}
	bK = lu
	bL = cp
	bM = en
	bN = gu
	bO = gv
	bP = bU
	goto e
cK:
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	oy = base.I64_extend_i32_s(r0+7) * base.I64_extend_i32_s(c7)
	if oy <= 4294967295 {
		goto cL
	}
	ls = 1
cM:
	if ls != 0 {
		goto af
	}
	lt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(2147483633-c6) < uint32(lt) {
		goto af
	}
	lu = c6 + lt - 6
	ey = em
	lv = gt
	goto ag
ah:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 3
	ab = c
	az = 0
	aA = kE
	aB = f
	aC = kF
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ky
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
a8:
	gB = 0
	if T == gB {
		fe = gB
		ff = c
		goto r
	}
	if T < 0 {
		goto cN
	}
	gC = V
cO:
	if k == 0 {
		goto cP
	}
	lb = *(*int32)(unsafe.Add(a, uint32(j)))
	if lb&-65536 == -2147418112 {
		goto cQ
	}
	lc = u
	ld = x
	le = z
	lf = v
cR:
	rU = 121
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rU)
	lg = d - O
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(lg)
	rV = int32(uint32(lg) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rV)
	*(*int32)(unsafe.Add(a, uint32(B))) = d + 3
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(I))) = lf
	*(*int32)(unsafe.Add(a, uint32(J))) = lc
	*(*int32)(unsafe.Add(a, uint32(K))) = le
	*(*int32)(unsafe.Add(a, uint32(L))) = ld
	if k == 0 {
		goto cS
	}
	lh = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(2147483627-lh) < uint32(g) {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = lh + g
cS:
	fe = gC
	ff = c
	goto r
ai:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
v:
	er = 1
	kX = 0
	if base.B2i32(E == kX)|base.B2i32(l&8 == kX) != 0 {
		cO = co
		dm = er
		cP = l
		cg = N
		goto l
	}
	kY = base.I32_div_s(co, int32(128))
	kZ = 1
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(kY<<(uint(kZ)%32))+uint32(_consts[73]))))
	rM = int32(*(*uint16)(unsafe.Add(a, uint32(rL<<8+10513408+(co-kY<<7)<<(uint(kZ)%32)))))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(rM*12)+uint32(_consts[74]))))
	if gA == 0 {
		cO = co
		dm = er
		cP = l
		cg = N
		goto l
	}
	if n&128 != 0 {
		goto cU
	}
cV:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(gA)
	rO = 2576
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(rO)
	if h == -1 {
		goto cW
	}
	k0 = bh
cX:
	k1 = -2
	if uint32(k1) <= uint32(h) {
		goto cY
	}
	k2 = h
cZ:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 3
	ab = c
	az = er
	aA = k2
	aB = f
	aC = k0
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	rK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = rK
	goto v
bp:
	kM = -2
	if uint32(kM) <= uint32(h) {
		goto c0
	}
	kN = h
c1:
	gz = base.B2i32(uint32(bi-6) < 17)
	if uint32(bi-6) < 17 {
		goto c2
	}
	ep = h
c3:
	if uint32(bi-15) <= 1 {
		goto c4
	}
	rH = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	kT = 0
	if n&64|(base.B2i32(rH == kT)|base.B2i32(bi != 3)) == kT {
		goto c5
	}
	kU = bB & 65535
	switch kU - 1 {
	case 0:
		eq = bi
		goto C
	case 1, 2:
		c9 = bi
		goto p
	case 3, 4:
		goto c6
	default:
	}
	if kU != 14 {
		c9 = bi
		goto p
	}
	rI = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = rI | 4194304
	if q != 0 {
		goto c7
	}
	kV = 13
c8:
	c9 = kV
p:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c9)
	cR = g
	cS = d + 1
	cT = gz
	ct = ep
	goto g
bf:
	kL = 8
	rF = bB<<(uint(kL)%32) | int32(uint32(bB&65280)>>(uint(kL)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(rF)
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = bi
	gZ = 2
	g0 = 137
	g1 = 1
	g2 = ai
	g3 = 0
	goto z
aj:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(gy)
	rD = 117
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rD)
	rE = int32(uint32(gy) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rE)
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = 1
	kI = -2
	if uint32(kI) <= uint32(h) {
		goto c9
	}
	kJ = h
da:
	kK = 0
	or = d + 3
	os = kK
	hI = kJ
	ot = kH
	ou = kK
	goto O
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	kG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rC = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(bi) <= uint32(rC) {
		gy = bi
		kH = kG
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = kG
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	bg = c
	goto b
ak:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(cn)
	kz = 8
	rz = int32(uint32(cn) >> (uint(kz) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rz)
	if l&kz != 0 {
		goto db
	}
	kA = 113
dc:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(kA)
	rA = *(*int32)(unsafe.Add(a, uint32(e)+136))
	kB = 1
	if 32 <= uint32(cn) {
		goto dd
	}
	kC = kB << (uint(cn) % 32)
de:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = rA | kC
	kD = -2
	if uint32(kD) <= uint32(h) {
		goto df
	}
	kE = h
dg:
	if h == -1 {
		goto dh
	}
	kF = bh
di:
	rB = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(cn) <= uint32(rB) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = cn
	goto ah
ba:
	if uint32(bi) <= 9 {
		goto dj
	}
	kv = j + 4
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = kv
	kw = kv
dk:
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ry = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(bi) <= uint32(ry) {
		cn = bi
		ky = kx
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = kx
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	bg = c
	goto b
j:
	if A == 0 {
		goto dl
	}
	f2 = h
	f3 = o
	aa = r
	ag = s
dm:
	j3 = int32(uint32(bB+2144010240) >> 16)
	if 10 < uint32(j3) {
		goto al
	}
	j4 = int32(1) << (uint(j3) % 32)
	if j4&585 != 0 {
		goto dn
	}
	if j4&1170 == 0 {
		goto al
	}
	cE = 0
	bD = ae
	f4 = 1
am:
	ra = base.B2i32(t == A)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = f
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	f5 = bH - 110
	if 29 < uint32(f5) {
		goto aa
	}
	j5 = int32(1) << (uint(f5) % 32)
	if j5&738066432 != 0 {
		goto do
	}
	if j5&127 == 0 {
		goto dp
	}
	if t == 0 {
		mj = aa
		mk = ag
		goto W
	}
	j7 = 1
	if base.B2i32(t == j7)&base.B2i32(A == j7) != 0 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	if A|base.B2i32(t != 65536) == 0 {
		goto dq
	}
	j8 = 1
	j9 = d + j8
	if base.B2i32(A != j8)|base.B2i32(t != 65536) == 0 {
		goto dr
	}
	if base.B2i32(t != 1)|A == 0 {
		goto ds
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(A)
	re = int32(uint32(A) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(re)
	rf = bD + 104
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rf)
	if t != 65536 {
		goto dt
	}
	f7 = 0
du:
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(f7)
	rg = int32(uint32(f7) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(rg)
	bK = g
	bL = d + 5
	bM = f
	bN = aa
	bO = ag
	bP = p
	goto e
bG:
	t = 1
	A = bj
	goto j
bF:
	t = iq
	A = 1
	goto j
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	q8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	q9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = q8
	A = q9
	goto j
be:
	jS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != 0 {
		goto dv
	}
	qU = 119
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(qU)
	qV = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+4))
	fX = 8
	qX = int32(uint32(qW) >> (uint(fX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(qX)
	qY = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+4))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(qZ)
	q0 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+8))
	q2 = int32(uint32(q1) >> (uint(fX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(q2)
	fY = *(*int32)(unsafe.Add(a, uint32(c)+140))
	q3 = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(q3)
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+16))
	q4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	jT = fZ + q4
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(jT))))
	jU = fZ + 1
	q5 = int32(uint32(jU) >> (uint(fX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(q5)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(jU)
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(f0)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = fY + 16
	if f0 == 123 {
		goto dw
	}
	ed = f0
dx:
	ee = 0
	c4 = jT + 1
	f1 = jS
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = ee + d
	jV = f1 - 1
	if 2 <= uint32(jV) {
		goto dz
	}
	j0 = 0
	*(*uint8)(unsafe.Add(a, uint32(ef+10))) = uint8(j0)
	j1 = 11
	j2 = ee + j1
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(j2)
	q7 = int32(uint32(j2) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(q7)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = ef + j1
	ab = c
	az = j0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = fZ
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bd:
	qI = 118
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(qI)
	qJ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+4))
	jR = 8
	qL = int32(uint32(qK) >> (uint(jR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(qL)
	qM = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+4))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(qN)
	qO = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+8))
	qQ = int32(uint32(qP) >> (uint(jR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(qQ)
	fW = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qR = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(qR)
	qS = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(qS)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = fW + 12
	qT = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + qT
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	qg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d5 = c1 + qg
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(e)+96))
	fQ = 0
	fR = fQ
	cC = qh
	d6 = fQ
	c2 = fQ
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(fR) < uint32(qi) {
		goto dB
	}
	if c2 == 0 {
		goto dC
	}
	if d6 == 0 {
		cn = c2
		ky = c1
		goto ak
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d9
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d9
	if k == d9 {
		goto dD
	}
dE:
	if l&8 != 0 {
		goto dF
	}
	jN = 115
dG:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jN)
	qC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jO = 8
	qD = int32(uint32(qC) >> (uint(jO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(qD)
	qE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(qE)
	qF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	qG = int32(uint32(qF) >> (uint(jO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(qG)
	qH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(qH)
	jP = -2
	if uint32(jP) <= uint32(h) {
		goto dH
	}
	jQ = h
dI:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 5
	ab = c
	az = d9
	aA = jQ
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = c1
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
D:
	gZ = bj
	g0 = fP
	g1 = 1
	g2 = ai
	g3 = 0
	goto z
bq:
	fP = 135
	goto D
bt:
	fP = 134
	goto D
a9:
	fP = 133
	goto D
bz:
	jA = 1
	qe = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	qf = qe + jA
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(qf)
	eI = 132
	eJ = jA
	goto n
bx:
	jz = 1
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	qd = qc + jz
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(qd)
	eI = 130
	eJ = jz
	goto n
bw:
	jy = 1
	qa = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	qb = qa + jy
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(qb)
	eI = 129
	eJ = jy
	goto n
bv:
	p4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if p4 != -2145845248 {
		goto an
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 4294246398 < uint32(p5+2143354879) {
		goto an
	}
	p6 = 163
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(p6)
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = p7 + 4
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
by:
	jw = 1
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	p3 = p2 + jw
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(p3)
	mn = 131
	mo = jw
	goto V
bu:
	jv = 1
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	p1 = p0 + jv
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(p1)
	mn = 127
	mo = jv
	goto V
bm:
	fO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	pX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if pX != 0 {
		goto dJ
	}
	if fO != 10 {
		goto U
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if pZ == 44 {
		goto dK
	}
	ju = -107
dL:
	eK = ju
	goto m
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	js = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	pT = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(pT) < uint32(c0) {
		goto dM
	}
	pU = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(pU) < uint32(c0) {
		goto dN
	}
dO:
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(c0)
	pV = 145
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pV)
	pW = int32(uint32(c0) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(pW)
	cK = 3
	cL = js - 2
	goto h
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	pR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pS = 168
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pS)
	mq = pR
	goto T
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dY = i9 + cl
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(e)+96))
	dZ = 0
	cz = pk
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pl = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(pl) <= uint32(dZ) {
		goto ao
	}
	pm = int32(*(*uint16)(unsafe.Add(a, uint32(cz+8))))
	if b9 != pm {
		goto ap
	}
	pn = *(*int32)(unsafe.Add(a, uint32(cz)))
	fF = dY
	fG = pn
	fH = b9
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fH == 0 {
		goto dR
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	if ja != jb {
		goto dS
	}
	fI = 1
	fF = fF + fI
	fG = fG + fI
	fH = fH - fI
	goto dQ
br:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	dX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i6 = 1
	i7 = int32(uint32(dX)>>18) & i6
	i8 = 0
	pj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = dX
	al = pj
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d
	ab = c
	az = i8
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = dX
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = int32(uint32(dX)>>3) & i6
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = i7
	a4 = base.B2i32(i7 == i8)
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
u:
	pd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB+2144796672)>>14)&262140)+uint32(_consts[76])))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(pd)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = d + 1
	iW = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = iW + 4
	fz = 0
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+4))
	if fz < iX {
		goto dT
	}
	iY = fz
dU:
	dR = g
	cx = d + 2
	fA = iY
	dS = fz
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fA == 0 {
		goto dW
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i0 + 4
	fB = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	if q != 0 {
		goto dX
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(fB)
	cy = 1
dY:
	if k != 0 {
		goto dZ
	}
	if cy != 0 {
		goto d0
	}
d1:
	i3 = dR
	i4 = cx + cy
	i5 = cy + dS
d2:
	dR = i3
	cx = i4
	fA = fA - 1
	dS = i5
	goto dV
bC:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = 1
	goto u
bE:
	pc = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = pc | 4096
	goto u
bD:
	pa = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = pa | 4096
	pb = 159
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(pb)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
N:
	o9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB+2144796672)>>14)&262140)+uint32(_consts[76])))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(o9)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bB:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = 1
	goto N
bA:
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = 1
	dQ = g
	b8 = d
	cw = C
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	if cw == 0 {
		goto aq
	}
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(cw)+6)))
	if uint32(o4) < uint32(iP) {
		goto aq
	}
	if k != 0 {
		goto d4
	}
	o5 = 166
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(o5)
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b8)+1)) = uint8(o6)
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b8)+2)) = uint8(o7)
	iQ = dQ
	iR = b8 + 3
d5:
	o8 = *(*int32)(unsafe.Add(a, uint32(cw)))
	dQ = iQ
	b8 = iR
	cw = o8
	goto d3
bh:
	iE = 0
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bl < iE {
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dK == -2146631680 {
		goto d6
	}
	if base.B2i32(bv != -2146828288)|base.B2i32(dK < 0) != 0 {
		goto i
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if oZ != -2146631680 {
		goto i
	}
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bl)>>6)&67108862)+uint32(_consts[73]))))
	o1 = int32(*(*uint16)(unsafe.Add(a, uint32(o0<<8+10513408+bl&127<<1))))
	iN = o1 * 12
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+uint32(_consts[74]))))
	if o2 != 0 {
		goto d7
	}
	if base.B2i32(E == 0)|base.B2i32(uint32(bl) < 128) != 0 {
		goto R
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[77])))
	hc = o3 + bl
	goto Q
bi:
	if bv == -2146697216 {
		goto d8
	}
	iA = -93
d9:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iA)
	iB = -2
	if uint32(iB) <= uint32(h) {
		goto ea
	}
	iC = h
eb:
	iD = 1
	or = d + iD
	os = iD
	hI = iC
	ot = ai
	ou = aj
	goto O
bo:
	if l&32 != 0 {
		goto ec
	}
	iw = 12
ed:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iw)
	ix = -2
	if uint32(ix) <= uint32(h) {
		goto ee
	}
	iy = h
ef:
	iz = 1
	cR = g
	cS = d + iz
	cT = iz
	ct = iy
	goto g
bn:
	if l&1024 != 0 {
		goto eg
	}
	iv = 25
eh:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iv)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bg:
	if l&1024 == 0 {
		oQ = 27
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(oQ)
		ak = ac
		al = n
		am = B
		an = G
		ao = i
		ap = H
		aq = I
		ar = J
		as = K
		at = L
		au = g
		av = C
		aw = e
		ax = k
		ay = d + 1
		ab = c
		az = 0
		aA = h
		aB = f
		aC = bh
		aD = o
		aE = l
		aF = ah
		aG = r
		aH = be
		aI = s
		aJ = ai
		aK = D
		aL = T
		aM = bf
		aN = w
		aO = q
		aP = N
		aQ = O
		aR = x
		aS = u
		aT = Z
		aU = y
		aV = aj
		aW = p
		aX = U
		aY = z
		aZ = V
		a0 = E
		a1 = v
		a2 = F
		a3 = ad
		a4 = ae
		a5 = P
		a6 = Q
		a7 = af
		a8 = W
		a9 = X
		ba = R
		bb = S
		bc = Y
		goto a
	}
	oP = 28
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(oP)
	if h == -1 {
		goto ei
	}
	is = bh
ej:
	it = -2
	if uint32(it) <= uint32(h) {
		goto ek
	}
	iu = h
el:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = iu
	aB = f
	aC = is
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
ei:
	is = -2
	goto ej
ek:
	iu = it
	goto el
eg:
	iv = 26
	goto eh
ec:
	iw = 13
	goto ed
ee:
	iy = ix
	goto ef
d8:
	iA = 13
	goto d9
ea:
	iC = iB
	goto eb
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	if bv == -2146828288 {
		co = bl
		goto v
	}
	iF = -2
	if uint32(iF) <= uint32(h) {
		goto em
	}
	fu = h
en:
	iG = 0
	iH = l & 8
	if base.B2i32(E == iG)|base.B2i32(iH == iG) != 0 {
		goto E
	}
	oR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bl)>>6)&67108862)+uint32(_consts[73]))))
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(oR<<8+10513408+bl&127<<1))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(oS*12)+uint32(_consts[74]))))
	if fv == 0 {
		goto E
	}
	if n&128 != 0 {
		goto eo
	}
ep:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(fv)
	oU = 2575
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(oU)
	hF = g
	hG = d + 3
	hH = fu
	goto w
em:
	fu = iF
	goto en
E:
	if iH != 0 {
		goto eq
	}
	iI = 31
er:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iI)
	iJ = 1
	dL = d + iJ
	iK = 0
	if base.B2i32(q == iK)|base.B2i32(uint32(bl) < 128) == iK {
		goto es
	}
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(bl)
	iM = iJ
et:
	hF = g
	hG = iM + dL
	hH = fu
	goto w
eo:
	oT = *(*int32)(unsafe.Add(a, uint32(fv<<2)+uint32(_consts[78])))
	if uint32(oT) < 128 {
		goto E
	}
	goto ep
eq:
	iI = 32
	goto er
es:
	fw = 0
	iL = *(*int32)(unsafe.Add(a, _consts[68]))
	if fw < iL {
		goto eu
	}
	fx = fw
ev:
	dM = fw
	fy = 10469120
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dM != fx {
		goto ex
	}
	dN = fx
ey:
	dO = bl
	dP = dN
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < dP {
		goto eA
	}
	oX = *(*int32)(unsafe.Add(a, uint32(dN<<2)+uint32(_consts[69])))
	oY = oX | dO
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(oY)
	iM = dN + 1
	goto et
eu:
	fx = iL
	goto ev
eB:
	dM = dM + 1
	fy = fy + 4
	goto ew
ex:
	oV = *(*int32)(unsafe.Add(a, uint32(fy)))
	if oV < bl {
		goto eB
	}
	dN = dM
	goto ey
eA:
	oW = dO&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(dL+dP))) = uint8(oW)
	dO = int32(uint32(dO) >> 6)
	dP = dP - 1
	goto ez
d7:
	iO = 128
	if base.B2i32(n&iO == 0)|base.B2i32(uint32(iO) <= uint32(bl|dK)) != 0 {
		goto i
	}
	goto R
eC:
	if iP != 0 {
		goto eD
	}
	iS = -92
eE:
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(iS)
	iT = -2
	if uint32(iT) <= uint32(h) {
		goto eF
	}
	iU = h
eG:
	iV = 1
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = dQ
	av = C
	aw = e
	ax = k
	ay = b8 + iV
	ab = c
	az = 0
	aA = iU
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = iV
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
aq:
	goto eC
d4:
	iQ = dQ + 3
	iR = b8
	goto d5
eD:
	iS = -91
	goto eE
eF:
	iU = iT
	goto eG
dT:
	iY = iX
	goto dU
dW:
	pe = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*uint8)(unsafe.Add(a, uint32(pe))) = uint8(dS)
	iZ = 0
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(iZ)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = dR
	av = C
	aw = e
	ax = k
	ay = cx + 1
	ab = c
	az = iZ
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
dX:
	i1 = c + 68
	fC = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[68]))
	if fC < i2 {
		goto eH
	}
	fD = fC
eI:
	dT = fC
	fE = 10469120
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dT != fD {
		goto eK
	}
	dU = fD
eL:
	dV = fB
	dW = dU
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < dW {
		goto eN
	}
	ph = *(*int32)(unsafe.Add(a, uint32(dU<<2)+uint32(_consts[69])))
	pi = ph | dV
	*(*uint8)(unsafe.Add(a, uint32(i1))) = uint8(pi)
	cy = dU + 1
	goto dY
eH:
	fD = i2
	goto eI
eO:
	dT = dT + 1
	fE = fE + 4
	goto eJ
eK:
	pf = *(*int32)(unsafe.Add(a, uint32(fE)))
	if pf < fB {
		goto eO
	}
	dU = dT
	goto eL
eN:
	pg = dV&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(i1+dW))) = uint8(pg)
	dV = int32(uint32(dV) >> 6)
	dW = dW - 1
	goto eM
dZ:
	i3 = dR + cy
	i4 = cx
	i5 = dS
	goto d2
d0:
	base.MemoryCopy(m, cx, c+68, cy)
	goto d1
eP:
	if bv == -2146238464 {
		goto eQ
	}
	jk = -111
eR:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(jk)
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fN
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fN
	if k == fN {
		goto eS
	}
eT:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	pO = pN + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pO)
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	d4 = 8
	pP = jq<<(uint(d4)%32) | int32(uint32(jq)>>(uint(d4)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(pP)
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(c)+32)))
	pQ = jr<<(uint(d4)%32) | int32(uint32(jr)>>(uint(d4)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(pQ)
	cK = 5
	cL = cl
	goto h
ao:
	if bv == -2146172928 {
		goto eU
	}
eV:
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	hb = cl
	goto x
eW:
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(dZ) < uint32(pt) {
		goto eP
	}
	goto ao
ap:
	dZ = dZ + 1
	cz = cz + 12
	goto dP
ar:
	if jd != 0 {
		goto ap
	}
	po = int32(*(*uint16)(unsafe.Add(a, uint32(cz+10))))
	if po != 0 {
		goto eW
	}
	if bv == -2146238464 {
		goto eX
	}
	je = -111
eY:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(je)
	fJ = cz + 4
	pp = *(*int32)(unsafe.Add(a, uint32(fJ)))
	pq = int32(uint32(pp) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(pq)
	pr = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(pr)
	jf = 3
	jg = *(*int32)(unsafe.Add(a, uint32(fJ)))
	ps = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(jg) <= uint32(ps) {
		cK = jf
		cL = cl
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = jg
	cK = jf
	cL = cl
	goto h
eZ:
	jd = jc
	goto ar
dR:
	jd = 0
	goto ar
dS:
	if uint32(jb) < uint32(ja) {
		goto e0
	}
	jc = -1
e1:
	goto eZ
e0:
	jc = 1
	goto e1
eX:
	je = -109
	goto eY
e2:
	pw = 147
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pw)
	if cY != 0 {
		goto e3
	}
	fM = 65535
e4:
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(fM)
	px = int32(uint32(fM) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(px)
	cK = 3
	cL = cl
	goto h
eU:
	fK = 1
	if uint32(b9) <= uint32(fK) {
		goto e5
	}
	jh = b9
e6:
	d0 = cl + fK
	fL = jh - 1
	cY = 0
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fL != 0 {
		goto e8
	}
	pv = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(cY) <= uint32(pv) {
		goto e2
	}
	goto eV
e5:
	jh = fK
	goto e6
e8:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(d0+i9))))
	ji = pu + cY*10 - 48
	if !(65536 <= uint32(ji)) {
		jj = 1
		d0 = d0 + jj
		fL = fL - jj
		cY = ji
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 161
	hb = d0
	goto x
e3:
	fM = cY
	goto e4
eQ:
	jk = -109
	goto eR
eS:
	py = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cZ = py
	cA = 0
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(pz) <= uint32(cA) {
		goto as
	}
	m.StepsLeft = b - 1
	pA = Fn6203(m, dY, cZ+2, b9)
	a = m.M
	b = m.StepsLeft
	if pA == 0 {
		goto fa
	}
fb:
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	cZ = cZ + pC
	cA = cA + 1
	goto e9
at:
	if jp == 0 {
		bg = c
		goto b
	}
	goto eT
fc:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cA
	d1 = 1
	d2 = cZ
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pF = *(*int32)(unsafe.Add(a, uint32(e)+136))
	jl = 1
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+1)))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	d3 = pG | pH<<8
	if 32 <= uint32(d3) {
		goto fe
	}
	jm = jl << (uint(d3) % 32)
ff:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = pF | jm
	pI = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(pI) < uint32(d3) {
		goto fg
	}
fh:
	pJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(pJ) <= uint32(d1+cA) {
		goto au
	}
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	jn = d2 + pK
	jo = jn + 2
	m.StepsLeft = b - 1
	pL = Fn6203(m, dY, jo, b9)
	a = m.M
	b = m.StepsLeft
	if pL != 0 {
		goto au
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(b9+jo))))
	if pM == 0 {
		d1 = d1 + 1
		d2 = jn
		goto fd
	}
au:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = d1
	jp = 1
	goto at
as:
	*(*int32)(unsafe.Add(a, uint32(i))) = 153
	pE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = dY - pE
	jp = 0
	goto at
fi:
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(cA) < uint32(pD) {
		goto fc
	}
	goto as
fa:
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(b9+cZ+2))))
	if pB == 0 {
		goto fi
	}
	goto fb
fe:
	jm = jl
	goto ff
fg:
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = d3
	goto fh
dM:
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = js
	bg = c
	goto b
dN:
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = c0
	goto dO
dJ:
	if uint32(fO) < 10 {
		eK = 150
		goto m
	}
	if fO != 10 {
		goto U
	}
	pY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(pY) < 45 {
		goto fj
	}
	jt = -107
fk:
	eK = jt
	goto m
fj:
	jt = -106
	goto fk
dK:
	ju = -106
	goto dL
an:
	jx = 1
	p8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	p9 = p8 + jx
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(p9)
	eI = 128
	eJ = jx
	goto n
dB:
	qj = int32(*(*uint16)(unsafe.Add(a, uint32(cC+8))))
	if cB != qj {
		d7 = d6
		d8 = c2
		goto q
	}
	qk = *(*int32)(unsafe.Add(a, uint32(cC)))
	fS = d5
	fT = qk
	fU = cB
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fU == 0 {
		goto fm
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if jB != jC {
		goto fn
	}
	fV = 1
	fS = fS + fV
	fT = fT + fV
	fU = fU - fV
	goto fl
q:
	fR = fR + 1
	cC = cC + 12
	d6 = d7
	c2 = d8
	goto dA
av:
	if jE != 0 {
		d7 = d6
		d8 = c2
		goto q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cC+4)))
	if bv == -2145320960 {
		gy = cm
		kH = c1
		goto aj
	}
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(cC+10))))
	ql = *(*int32)(unsafe.Add(a, uint32(e)+136))
	jG = 1
	if 32 <= uint32(cm) {
		goto fo
	}
	jH = jG << (uint(cm) % 32)
fp:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = ql | jH
	qm = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(cm) <= uint32(qm) {
		d7 = jF
		d8 = cm
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = cm
	d7 = jF
	d8 = cm
	goto q
fq:
	jE = jD
	goto av
fm:
	jE = 0
	goto av
fn:
	if uint32(jC) < uint32(jB) {
		goto fr
	}
	jD = -1
fs:
	goto fq
fr:
	jD = 1
	goto fs
fo:
	jH = jG
	goto fp
dC:
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	hb = c1
	goto x
dD:
	qn = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c3 = qn
	cD = 0
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(qo) <= uint32(cD) {
		goto aw
	}
	m.StepsLeft = b - 1
	qp = Fn6203(m, d5, c3+2, cB)
	a = m.M
	b = m.StepsLeft
	if qp == 0 {
		goto fu
	}
fv:
	qr = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	c3 = c3 + qr
	cD = cD + 1
	goto ft
ax:
	if jM == 0 {
		bg = c
		goto b
	}
	goto dE
fw:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cD
	ea = 1
	eb = c3
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qu = *(*int32)(unsafe.Add(a, uint32(e)+136))
	jI = 1
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+1)))
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ec = qv | qw<<8
	if 32 <= uint32(ec) {
		goto fy
	}
	jJ = jI << (uint(ec) % 32)
fz:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = qu | jJ
	qx = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(qx) < uint32(ec) {
		goto fA
	}
fB:
	qy = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(qy) <= uint32(ea+cD) {
		goto ay
	}
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	jK = eb + qz
	jL = jK + 2
	m.StepsLeft = b - 1
	qA = Fn6203(m, d5, jL, cB)
	a = m.M
	b = m.StepsLeft
	if qA != 0 {
		goto ay
	}
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(cB+jL))))
	if qB == 0 {
		ea = ea + 1
		eb = jK
		goto fx
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = ea
	jM = 1
	goto ax
aw:
	*(*int32)(unsafe.Add(a, uint32(i))) = 153
	qt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = d5 - qt
	jM = 0
	goto ax
fC:
	qs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(cD) < uint32(qs) {
		goto fw
	}
	goto aw
fu:
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(cB+c3+2))))
	if qq == 0 {
		goto fC
	}
	goto fv
fy:
	jJ = jI
	goto fz
fA:
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = ec
	goto fB
dF:
	jN = 116
	goto dG
dH:
	jQ = jP
	goto dI
dv:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 16
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g + jS + 9
	av = C
	aw = e
	ax = k
	ay = d
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
dw:
	ed = 125
	goto dx
dz:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if jW != ed {
		goto az
	}
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+1)))
	if q6 != ed {
		goto az
	}
	*(*uint8)(unsafe.Add(a, uint32(ef+10))) = uint8(ed)
	jX = 2
	jY = f1 - jX
	jZ = c4 + jX
fD:
	ee = ee + 1
	c4 = jZ
	f1 = jY
	goto dy
az:
	*(*uint8)(unsafe.Add(a, uint32(ef+10))) = uint8(jW)
	jY = jV
	jZ = c4 + 1
	goto fD
dl:
	f2 = bh
	f3 = ah
	aa = be
	ag = bf
	goto dm
al:
	cE = 0
	bD = ad
	f4 = 1
	goto am
dn:
	cE = 1
	bD = bj
	f4 = 0
	goto am
aA:
	gm = 1
	if cE|(base.B2i32(c5 != gm)|base.B2i32(ca != gm)) != gm {
		bm = bT
		bn = b0
		bo = bd
		bp = aa
		bq = ag
		br = bU
		goto c
	}
	if gl != 139 {
		goto aB
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+3)))
	if rm != 149 {
		goto aB
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+2)))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+1)))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(rn+(bd+ro<<8)))))
	if rp != 120 {
		bm = bT
		bn = b0
		bo = bd
		bp = aa
		bq = ag
		br = bU
		goto c
	}
aB:
	bV = b0 - bd
	if c5 == 65536 {
		goto fE
	}
	kh = c5
fF:
	if uint32(gl) < 133 {
		goto fG
	}
	cb = c5
fH:
	switch ca {
	case 0:
		goto fI
	case 1:
		ei = bT
		ej = b0
		ek = aa
		el = ag
		goto aC
	default:
	}
	if k == 0 {
		goto fJ
	}
	ru = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ox = base.I64_extend_i32_s(ru) * base.I64_extend_i32_s(ca-1)
	if ox <= 4294967295 {
		goto fK
	}
	km = 1
fL:
	if km != 0 {
		goto aD
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(2147483627-bT) < uint32(kn) {
		goto aD
	}
	ei = bT + kn
	ej = b0
	ek = aa
	el = ag
aC:
	if cb == 65536 {
		goto fM
	}
	c6 = ei
	em = ej
	gt = 0
	en = bd
	kr = 0
	gu = ek
	gv = el
	c7 = cb - ca
fN:
	if c7 == 65536 {
		lA = c6
		lB = em
		lC = en
		lD = kr
		lE = gu
		lF = gv
		goto ae
	}
	if c7 != 0 {
		goto fO
	}
	ks = 0
fP:
	if ks != 0 {
		goto cK
	}
	rv = bD - 105
	b1 = em
	c8 = gt
	eo = c7
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eo == 0 {
		lu = c6
		ey = b1
		lv = c8
		goto ag
	}
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(rv)
	if eo == 1 {
		goto fR
	}
	rw = 135
	*(*uint8)(unsafe.Add(a, uint32(b1)+1)) = uint8(rw)
	kt = b1 + 2
	if c8 != 0 {
		goto fS
	}
	gw = 0
fT:
	*(*uint8)(unsafe.Add(a, uint32(b1)+3)) = uint8(gw)
	rx = int32(uint32(gw) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b1)+2)) = uint8(rx)
	ku = kt
	gx = b1 + 4
fU:
	if bV != 0 {
		goto fV
	}
fW:
	b1 = gx + bV
	c8 = ku
	eo = eo - 1
	goto fQ
do:
	bT = g
	b0 = d
	gl = bH
	bd = f
	ca = A
	c5 = t
	bU = p
	goto aA
F:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+2)))
	*(*uint8)(unsafe.Add(a, uint32(bI)+5)) = uint8(rj)
	rk = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	*(*uint16)(unsafe.Add(a, uint32(bI)+3)) = uint16(rk)
	gk = 6
	*(*uint8)(unsafe.Add(a, uint32(bI)+2)) = uint8(gk)
	kg = 135
	*(*uint16)(unsafe.Add(a, uint32(bI))) = uint16(kg)
	*(*uint8)(unsafe.Add(a, uint32(bI)+8)) = uint8(gk)
	rl = 121
	*(*uint16)(unsafe.Add(a, uint32(bI)+6)) = uint16(rl)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 9
	bT = gg
	b0 = gh + gk
	gl = kg
	bd = bI
	ca = gi
	c5 = gj
	bU = -1
	goto aA
fX:
	f8 = A - ra
	if k == 0 {
		goto fY
	}
	ow = base.I64_extend_i32_s(int32(3)) * base.I64_extend_i32_s(f8)
	if ow <= 4294967295 {
		goto fZ
	}
	kc = 1
f0:
	if kc != 0 {
		goto ai
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(2147483627-g) < uint32(kd) {
		goto ai
	}
	gd = g + kd
	ge = d
	gf = f
f1:
	if t == A {
		bK = gd
		bL = ge
		bM = gf
		bN = aa
		bO = ag
		bP = p
		goto e
	}
	ke = 65536
	if t == ke {
		goto f2
	}
	kf = t - A
f3:
	gg = gd
	gh = ge
	bI = gf
	gi = bj
	gj = kf
	goto F
dp:
	if f5 != 7 {
		goto aa
	}
	f6 = 1
	j6 = base.B2i32(A != f6)
	if j6|base.B2i32(t != f6)|cE != f6 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	if A == 0 {
		gg = g
		gh = d
		bI = f
		gi = bj
		gj = t
		goto F
	}
	if base.B2i32(t != 65536)|j6 != 0 {
		goto fX
	}
	gg = g
	gh = d
	bI = f
	gi = 1
	gj = 65536
	goto F
dq:
	rb = bD + 98
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rb)
	bK = g
	bL = d + 1
	bM = f
	bN = aa
	bO = ag
	bP = p
	goto e
dr:
	rc = bD + 100
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rc)
	bK = g
	bL = j9
	bM = f
	bN = aa
	bO = ag
	bP = p
	goto e
ds:
	rd = bD + 102
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rd)
	bK = g
	bL = j9
	bM = f
	bN = aa
	bO = ag
	bP = p
	goto e
dt:
	f7 = t
	goto du
fY:
	ka = 0
	if ka < f8 {
		goto f4
	}
	kb = ka
f5:
	f9 = d
	gb = kb
	gc = f
	cF = f9
	ga = gb
	eg = gc
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ga == 0 {
		gd = g
		ge = cF
		gf = eg
		goto f1
	}
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+2)))
	*(*uint8)(unsafe.Add(a, uint32(cF)+2)) = uint8(rh)
	ri = int32(*(*uint16)(unsafe.Add(a, uint32(eg))))
	*(*uint16)(unsafe.Add(a, uint32(cF))) = uint16(ri)
	f9 = cF + 3
	gb = ga - 1
	gc = cF
	cF = f9
	ga = gb
	eg = gc
	goto f6
f4:
	kb = f8
	goto f5
fZ:
	*(*uint32)(unsafe.Add(a, uint32(c+32))) = uint32(ow)
	kc = 0
	goto f0
f2:
	kf = ke
	goto f3
fE:
	kh = ca + 1
	goto fF
fG:
	cb = kh
	goto fH
fI:
	if base.B2i32(cb != 65536)&base.B2i32(2 <= uint32(cb)) == 0 {
		goto f7
	}
	kj = bd + 4
	if bV != 0 {
		goto f8
	}
f9:
	kk = 0
	*(*uint8)(unsafe.Add(a, uint32(bd)+3)) = uint8(kk)
	rs = 135
	*(*uint16)(unsafe.Add(a, uint32(bd)+1)) = uint16(rs)
	rt = bD - 105
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(rt)
	gp = b0 + 4
	gq = kj
	gr = kk
	kl = bd + 2
ga:
	if cb == 65536 {
		lA = bT
		lB = gp
		lC = gq
		lD = gr
		lE = aa
		lF = ag
		goto ae
	}
	c6 = bT
	em = gp
	gt = kl
	en = gq
	kr = gr
	gu = aa
	gv = ag
	c7 = cb - 1
	goto fN
f7:
	gn = bd + 1
	if bV != 0 {
		goto gb
	}
gc:
	ki = b0 + 1
	if cb == 0 {
		goto gd
	}
	rr = bD - 105
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(rr)
	gp = ki
	gq = gn
	gr = bd
	kl = 0
	goto ga
gb:
	base.MemoryCopy(m, gn, bd, bV)
	goto gc
gd:
	rq = 167
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(rq)
	bm = bT
	bn = ki
	bo = gn
	bp = aa
	bq = ag
	br = bU
	goto c
f8:
	base.MemoryCopy(m, kj, bd, bV)
	goto f9
ge:
	ko = aj & base.B2i32(4294967293 < uint32(aa))
	if ko != 0 {
		goto gf
	}
	kp = ag
gg:
	if ko != 0 {
		goto gh
	}
	kq = aa
gi:
	ei = bT
	ej = eh
	ek = kq
	el = kp
	goto aC
fJ:
	eh = b0
	gs = ca - 1
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gs == 0 {
		goto ge
	}
	if bV != 0 {
		goto gk
	}
gl:
	eh = eh + bV
	gs = gs - 1
	goto gj
gk:
	base.MemoryCopy(m, eh, bd, bV)
	goto gl
aD:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
fK:
	*(*uint32)(unsafe.Add(a, uint32(c+32))) = uint32(ox)
	km = 0
	goto fL
gf:
	kp = f3
	goto gg
gh:
	kq = f2
	goto gi
fM:
	dc = ei
	bJ = ej
	dd = bd
	gM = 0
	de = ek
	df = el
	goto ac
fO:
	ks = k
	goto fP
fR:
	ku = c8
	gx = b1 + 1
	goto fU
fS:
	gw = kt - c8
	goto fT
fV:
	base.MemoryCopy(m, gx, en, bV)
	goto fW
dj:
	kw = S + bi<<2
	goto dk
db:
	kA = 114
	goto dc
dd:
	kC = kB
	goto de
df:
	kE = kD
	goto dg
dh:
	kF = -2
	goto di
c9:
	kJ = kI
	goto da
c0:
	kN = kM
	goto c1
c2:
	ep = kN
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	kO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kP = 16
	kQ = int32(uint32(kO) >> (uint(kP) % 32))
	if kQ|base.B2i32(bi != kP) == 0 {
		goto gm
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(kO)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(kQ)
	kR = 16
	if bi == kR {
		goto gn
	}
	kS = 15
gp:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(kS)
	cR = g
	cS = d + 3
	cT = gz
	ct = ep
	goto g
gm:
	rG = 13
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rG)
	cR = g
	cS = d + 1
	cT = gz
	ct = ep
	goto g
gn:
	kS = kR
	goto gp
c5:
	*(*int32)(unsafe.Add(a, uint32(i))) = 199
	bg = c
	goto b
C:
	rJ = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if rJ != 0 {
		c9 = eq
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = 1
	c9 = eq
	goto p
c6:
	if base.B2i32(l&131072 == 0)|n&1024 != 0 {
		eq = bi
		goto C
	}
	if bi == 4 {
		goto gq
	}
	kW = 170
gr:
	eq = kW
	goto C
c7:
	kV = bi
	goto c8
gq:
	kW = 169
	goto gr
cU:
	rN = *(*int32)(unsafe.Add(a, uint32(gA<<2)+uint32(_consts[78])))
	if uint32(rN) < 128 {
		cO = co
		dm = er
		cP = l
		cg = N
		goto l
	}
	goto cV
cW:
	k0 = -2
	goto cX
cY:
	k2 = k1
	goto cZ
cN:
	gC = -1
	goto cO
aE:
	ck = ac
	hR = n
	hS = B
	hT = G
	hU = i
	hV = H
	hW = I
	hX = J
	hY = K
	hZ = L
	fl = lk
	h0 = C
	fm = e
	h1 = k
	cu = ll & 65535
	fn = j + 4
	dE = c
	bS = lr
	h2 = lm
	h3 = O
	h4 = ln
	h5 = lo
	dF = U
	h6 = lp
	h7 = gC
	h8 = lq
	h9 = F
	fo = W
	fp = X
	ia = R
	ib = S
	fq = Y
	goto aP
gs:
	rX = 120
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rX)
	lj = d - w
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(lj)
	rY = int32(uint32(lj) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rY)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	rZ = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	lk = g
	ll = rZ
	lm = d
	ln = ex
	lo = eu
	lp = ev
	lq = ew
	lr = d + 3
	goto aE
cQ:
	li = 3
	rW = *(*int32)(unsafe.Add(a, uint32(B)))
	lk = g + li
	ll = lb
	lm = w
	ln = x
	lo = u
	lp = z
	lq = v
	lr = rW + H + li
	goto aE
cP:
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if rP != 120 {
		goto gt
	}
	if base.B2i32(h != u)|base.B2i32(o != v) != 0 {
		goto gu
	}
	gD = x
	es = z
	et = u
gv:
	k6 = -2
	k7 = -3
	k8 = base.B2i32(uint32(k7) < uint32(et)) & base.B2i32(uint32(k7) < uint32(r)) & base.B2i32(uint32(h) < uint32(k6))
	if k8 != 0 {
		goto gw
	}
	gE = r
gx:
	if (gE^gD)&-3 != 0 {
		eu = et
		ev = es
		ew = v
		ex = k6
		goto aF
	}
	if k8 != 0 {
		goto gy
	}
	k9 = s
gz:
	if es != k9 {
		goto gA
	}
	la = gE | gD
gB:
	eu = et
	ev = es
	ew = v
	ex = la
aF:
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if rQ<<16 == -2147418112 {
		goto gs
	}
	gF = d - w
	da = w
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(da)+2)))
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(da)+1)))
	gG = 8
	rT = gF<<(uint(gG)%32) | int32(uint32(gF&65280)>>(uint(gG)%32))
	*(*uint16)(unsafe.Add(a, uint32(da)+1)) = uint16(rT)
	gH = rR | rS<<(uint(gG)%32)
	if gH != 0 {
		gF = gH
		da = da - gH
		goto gC
	}
	lc = eu
	ld = ex
	le = ev
	lf = ew
	goto cR
gt:
	eu = h
	ev = s
	ew = o
	ex = r
	goto aF
gu:
	k3 = base.B2i32(uint32(u) < 4294967294) & base.B2i32(4294967293 < uint32(x))
	if k3 != 0 {
		goto gD
	}
	k4 = x
gE:
	if k3 != 0 {
		goto gF
	}
	k5 = z
gG:
	gD = k4
	es = k5
	et = -2
	goto gv
gD:
	k4 = u
	goto gE
gF:
	k5 = v
	goto gG
gw:
	gE = h
	goto gx
gy:
	k9 = o
	goto gz
gA:
	la = -2
	goto gB
cT:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	fe = gB
	ff = c
	goto r
cL:
	*(*uint32)(unsafe.Add(a, uint32(c+32))) = uint32(oy)
	ls = 0
	goto cM
cJ:
	ez = cp + (db + gJ)
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+2)))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+1)))
	gK = gI - db
	*(*uint8)(unsafe.Add(a, uint32(cp+2))) = uint8(gK)
	lw = 8
	lx = int32(uint32(gK) >> (uint(lw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cp+1))) = uint8(lx)
	r3 = 121
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(r3)
	*(*uint8)(unsafe.Add(a, uint32(ez)+2)) = uint8(gK)
	*(*uint8)(unsafe.Add(a, uint32(ez)+1)) = uint8(lx)
	ly = r1 | r2<<(uint(lw)%32)
	if ly != 0 {
		goto gH
	}
	lz = 0
gI:
	gL = 3
	cp = cp + gL
	db = lz
	gI = gI + gL
	gJ = gJ - gL
	goto cI
gH:
	lz = db - ly
	goto gI
ad:
	if k != 0 {
		cG = dg
		goto G
	}
	if bU < 0 {
		goto gJ
	}
	if dg != 139 {
		cG = dg
		goto G
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+2)))
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+1)))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(r7+(bE+r8<<8)))))
	if r9 == 120 {
		cG = 139
		goto G
	}
	gO = 144
gK:
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(gO)
	cG = gO
G:
	if cE != 0 {
		goto gL
	}
	se = bD + 122
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(se)
	bm = dc
	bn = bJ
	bo = dd
	bp = de
	bq = df
	br = bU
	goto c
cH:
	lI = 135
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(lI)
	dg = lI
	goto ad
gJ:
	gO = dg + 5
	goto gK
gL:
	lJ = cG & 255
	if base.B2i32(lJ != 144)&base.B2i32(lJ != 139) == 0 {
		goto gM
	}
	sb = cG + 1
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(sb)
	sc = 124
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(sc)
	gQ = bJ
gN:
	if gM != 0 {
		goto gO
	}
gP:
	if 2 <= uint32(ca) {
		eB = dc
		ce = gQ
		eC = dd
		eD = de
		eE = df
		eF = bU
		goto X
	}
	bm = dc
	bn = gQ
	bo = dd
	bp = de
	bq = df
	br = bU
	goto c
gM:
	lK = 0 - lH
	lL = 3 - lK
	if lL != 0 {
		goto gQ
	}
gR:
	if cG&255 == 139 {
		goto gS
	}
	lM = -115
gT:
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(lM)
	lN = 6
	gP = lN - lK
	*(*uint8)(unsafe.Add(a, uint32(bJ)+5)) = uint8(gP)
	lO = int32(uint32(gP) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bJ)+4)) = uint8(lO)
	sa = 124
	*(*uint8)(unsafe.Add(a, uint32(bJ)+3)) = uint8(sa)
	*(*uint8)(unsafe.Add(a, uint32(bE)+2)) = uint8(gP)
	*(*uint8)(unsafe.Add(a, uint32(bE)+1)) = uint8(lO)
	gQ = bJ + lN
	goto gN
gQ:
	base.MemoryCopy(m, bE+3, bE, lL)
	goto gR
gS:
	lM = -120
	goto gT
gO:
	sd = 153
	*(*uint8)(unsafe.Add(a, uint32(gM))) = uint8(sd)
	goto gP
gU:
	lV = 1
	if base.B2i32(t == lV)&base.B2i32(A == lV) != 0 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	lW = 255
	lX = 52
	lY = 0
	if 1 < uint32((bH-15)&lW) {
		bF = lY
		cH = lW
		cI = lX
		cc = -1
		b2 = aa
		b3 = ag
		goto o
	}
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	si = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bF = lY
	cH = sh
	cI = lX
	cc = si
	b2 = aa
	b3 = ag
	goto o
cy:
	if bH == 163 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	if uint32(bH) < 23 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 110
	bg = c
	goto b
cz:
	lS = gT
	dh = 0
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(lS) <= -65 {
		goto gW
	}
	gU = 1 - dh
	if gU != 0 {
		goto gX
	}
gY:
	bF = gU
	cH = 255
	cI = gS
	cc = gR
	b2 = aa
	b3 = ag
	goto o
gW:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(d+dh-2))))
	lS = sf
	dh = dh - 1
	goto gV
gX:
	base.MemoryCopy(m, c+68, d+dh-1, gU)
	goto gY
cA:
	lZ = 1
	ma = f + lZ
	if t != lZ {
		goto gZ
	}
	sk = cd + 37
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sk)
	bt = ma
	goto f
g0:
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(t)
	sl = int32(uint32(t) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(sl)
	sm = cd + 39
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sm)
	bt = f + 3
	goto f
gZ:
	if t != 65536 {
		goto g0
	}
	sj = cd + 33
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sj)
	bt = ma
	goto f
cB:
	if t == 1 {
		bm = g
		bn = d
		bo = f
		bp = b2
		bq = b3
		br = p
		goto c
	}
	if t != 65536 {
		mb = t - 1
		*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(mb)
		so = cd + 39
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(so)
		sp = int32(uint32(mb) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(sp)
		bt = d + 3
		goto f
	}
	sn = cd + 35
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sn)
	bt = f + 1
	goto f
cC:
	if bF != 0 {
		goto g1
	}
g2:
	bW = bF + gV
	goto ab
g1:
	base.MemoryCopy(m, gV, c+68, bF)
	goto g2
cD:
	ss = cd + 33
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(ss)
	bt = bW + 1
	goto f
cE:
	st = cd + 37
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(st)
	bt = bW + 1
	goto f
cF:
	if bF != 0 {
		goto g3
	}
g4:
	bK = g
	bL = bF + bt
	bM = f
	bN = b2
	bO = b3
	bP = p
	goto e
g3:
	base.MemoryCopy(m, bt, c+68, bF)
	goto g4
cG:
	bK = g
	bL = bt + 1
	bM = f
	bN = b2
	bO = b3
	bP = p
	goto e
cv:
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+2)))
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+1)))
	dj = sA + (b4 + sB<<8)
	goto B
cu:
	dj = b4 + 33
	goto B
Y:
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[79]))))
	di = b4 + sy
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = di
	if q == 0 {
		b5 = di
		goto A
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(di-1))))
	if uint32(mg) < 192 {
		b5 = di
		goto A
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(mg&63)+uint32(_consts[80]))))
	dj = di + sz
	goto B
cs:
	md = base.B2i32(uint32(mc) <= 25)
	goto ct
cw:
	mf = me
	goto cx
Z:
	if eG != 0 {
		goto g5
	}
g6:
	sC = 133
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(sC)
	sD = 121
	*(*uint8)(unsafe.Add(a, uint32(ce)+3)) = uint8(sD)
	eH = eG + 3
	*(*uint8)(unsafe.Add(a, uint32(ce)+5)) = uint8(eH)
	gX = 8
	sE = int32(uint32(eH) >> (uint(gX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ce)+4)) = uint8(sE)
	sF = *(*int32)(unsafe.Add(a, uint32(c)+132))
	sG = eH<<(uint(gX)%32) | int32(uint32(eH&65280)>>(uint(gX)%32))
	*(*uint16)(unsafe.Add(a, uint32(sF)+1)) = uint16(sG)
	bm = eB
	bn = ce + 6
	bo = eC
	bp = eD
	bq = eE
	br = eF
	goto c
g5:
	base.MemoryCopy(m, b5+3, b5, eG)
	goto g6
cq:
	ml = gY
	goto cr
cn:
	mB = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if ha != 0 {
		goto g7
	}
	mO = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mP = -2
	s4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mQ = g9 & base.B2i32(uint32(mO) < uint32(mP)) & base.B2i32(uint32(s4) < uint32(mP))
	if mQ != 0 {
		goto g8
	}
	mR = r
g9:
	s5 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if mQ != 0 {
		goto ha
	}
	mS = s
hb:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = mB
	ab = c
	az = cM
	aA = h
	aB = f
	aC = h
	aD = o
	aE = l
	aF = o
	aG = mR
	aH = r
	aI = mS
	aJ = cf
	aK = D
	aL = T
	aM = s
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = 0
	aW = cq
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
hc:
	sW = 149
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(sW)
	if k != 0 {
		mT = dk
		goto co
	}
	sX = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = sX
	ab = c
	az = dk
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = cf
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = cq
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
ci:
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	sR = sQ - 1
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(sR)
	cM = dk
	goto y
ck:
	if eM == 0 {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cf
	*(*int32)(unsafe.Add(a, uint32(i))) = 154
	bg = c
	goto b
cl:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cf
	*(*int32)(unsafe.Add(a, uint32(i))) = 127
	bg = c
	goto b
cm:
	mA = -2
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = mA
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mA
	cM = dk
	goto y
g7:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mC = -1
	if base.B2i32(cN == mC)|base.B2i32(h != mC) == 0 {
		goto hd
	}
	mE = 0
	mF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if base.B2i32(uint32(mF) < 4294967294)|base.B2i32(4294967293 < uint32(cN)) == mE {
		goto he
	}
	mH = mF
hf:
	dl = mH
	mI = o
	mJ = h
	mK = mE
	mL = h
hg:
	s2 = base.B2i32(uint32(dl) < 4294967294)
	if uint32(dl) < 4294967294 {
		goto hh
	}
	mM = r
hi:
	s3 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(dl) < 4294967294 {
		goto hj
	}
	mN = s
hk:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = mB
	ab = c
	az = cM
	aA = mJ
	aB = f
	aC = mL
	aD = mI
	aE = l
	aF = o
	aG = mM
	aH = r
	aI = mN
	aJ = cf
	aK = D
	aL = T
	aM = s
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = mK
	aW = cq
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
hd:
	sY = *(*int32)(unsafe.Add(a, uint32(c)+84))
	sZ = base.B2i32(uint32(cN) < 4294967294)
	if uint32(cN) < 4294967294 {
		goto hl
	}
	mD = o
hm:
	s0 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dl = s0
	mI = mD
	mJ = cN
	mK = sZ
	mL = -2
	goto hg
hl:
	mD = sY
	goto hm
he:
	s1 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = s1
	mG = cN | sM
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mG
	mH = mG
	goto hf
hh:
	mM = dl
	goto hi
hj:
	mN = s3
	goto hk
g8:
	mR = mO
	goto g9
ha:
	mS = s5
	goto hb
cp:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
cg:
	mW = N
	goto ch
b9:
	he = mY
	goto ca
hn:
	eN = eN + 1
	hf = hf + 4
	goto cb
cc:
	ta = *(*int32)(unsafe.Add(a, uint32(hf)))
	if ta < cO {
		goto hn
	}
	eO = eN
	goto cd
cf:
	tb = eP&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(mX+eQ))) = uint8(tb)
	eP = int32(uint32(eP) >> 6)
	eQ = eQ - 1
	goto ce
ho:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bG
	eS = fd - bG + eS
	m0 = bw
	m1 = bx
	m2 = 1
	m3 = by
	m4 = bz
	m5 = bA
	goto bX
d:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+92))
	uu = base.B2i32(uint32(fd) <= uint32(bG))
	if uint32(fd) <= uint32(bG) {
		goto hp
	}
	ok = 1
hq:
	if base.B2i32(k == 0)|uu != 0 {
		cr = bw
		b6 = bx
		bX = fd
		hg = ok
		bu = by
		bs = bz
		bk = bA
		goto bY
	}
	goto ho
aG:
	bw = oj
	bx = b6 + 8
	by = hh
	bz = oh
	bA = oi
	goto d
aH:
	oh = bs
	oi = nf
	oj = 1
	goto aG
H:
	bw = b7
	bx = bQ
	by = 1
	bz = bs
	bA = bk
	goto d
bZ:
	if bY != -2147155968 {
		goto hr
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	ci = t1
	cs = b6 + 8
hs:
	switch ci - 10 {
	case 0, 3:
		goto ht
	default:
	}
hu:
	t3 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if t3|65536 == -2145452032 {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = ci
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = ci
	m.StepsLeft = b - 1
	t7 = Fn6245(m, c+96, c+92, l, n, e, ci, ci)
	a = m.M
	b = m.StepsLeft
	bw = t7 + cr
	bx = cs
	by = bu
	bz = bs
	bA = bk
	goto d
hr:
	hh = base.B2i32(bY == -2145583104)
	m6 = 0
	if base.B2i32(hh == m6)&base.B2i32(bY != -2145648640) == m6 {
		goto hw
	}
	if 0 <= bY {
		ci = bY
		cs = bQ
		goto hs
	}
	if bY&-65536 != -2145910784 {
		goto hx
	}
	b7 = cr + 1
	nn = bY & 65535
	switch nn - 6 {
	case 0:
		goto hy
	case 1:
		goto hz
	case 2:
		goto hA
	case 3:
		goto hB
	case 4:
		goto hC
	case 5:
		goto hD
	default:
		bw = b7
		bx = bQ
		by = bu
		bz = bs
		bA = bk
		goto d
	case 9, 10:
		goto hE
	case 12:
		goto hF
	case 13:
		goto hG
	case 14:
		goto hH
	case 15:
		goto hI
	}
hw:
	hi = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if 3 <= hi {
		goto hJ
	}
	m7 = 0
hK:
	if l&8 != 0 {
		goto hL
	}
	dn = hi
hM:
	if base.B2i32(n&2048 == eR)&int32(uint32(l)>>17) != 0 {
		goto hN
	}
	nf = bk
hO:
	hj = dn * 12
	tf = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[81])))
	eT = y + tf
	uB = *(*int64)(unsafe.Add(a, uint32(eT)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(eT)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(eT)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(eT)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = uE
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[82])))
	ng = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[83])))
	if ng < 0 {
		goto I
	}
	nh = ng + y
	if hk < 0 {
		goto hP
	}
	dp = 0
hQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dp == 32 {
		goto I
	}
	nj = c + 32 + dp
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(nj))))
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(dp+nh))))
	tl = tj | tk
	*(*uint8)(unsafe.Add(a, uint32(nj))) = uint8(tl)
	dp = dp + 1
	goto hQ
hJ:
	m7 = hi
	goto hK
hL:
	dn = m7
	goto hM
hN:
	if uint32(dn-8) <= 2 {
		goto hR
	}
	if q != 0 {
		goto hS
	}
	ne = 0
hT:
	nf = ne | bk
	goto hO
hR:
	m8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bX + m8
	if bY == -2145583104 {
		goto hU
	}
	m9 = 3
hV:
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(m9)
	na = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = na + 1
	if dn == 9 {
		goto hW
	}
	nb = 16
hX:
	if dn == 8 {
		goto hY
	}
	nc = nb
hZ:
	*(*uint8)(unsafe.Add(a, uint32(na))) = uint8(nc)
	nd = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = nd + 1
	te = 0
	*(*uint8)(unsafe.Add(a, uint32(nd))) = uint8(te)
	oh = m8
	oi = bk
	oj = cr
	goto aG
hU:
	m9 = 4
	goto hV
hW:
	nb = 15
	goto hX
hY:
	nc = 14
	goto hZ
hS:
	ne = hh
	goto hT
I:
	nk = hk >> 31
	switch nk ^ -1 + (hk ^ nk) {
	case 0:
		goto h0
	case 1:
		goto h1
	default:
	}
aI:
	if bY != -2145583104 {
		goto h2
	}
	dr = 0
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dr == 32 {
		goto aH
	}
	nm = c + 96 + dr
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(nm))))
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(c+32+dr))))
	tv = tt | (tu ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(nm))) = uint8(tv)
	dr = dr + 1
	goto h3
hP:
	do = 0
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if do == 32 {
		goto I
	}
	ni = c + 32 + do
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(ni))))
	th = int32(*(*uint8)(unsafe.Add(a, uint32(do+nh))))
	ti = tg & (th ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(ni))) = uint8(ti)
	do = do + 1
	goto h4
h1:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	tp = to & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(tp)
	goto aI
h0:
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	tn = tm & 195
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(tn)
	goto aI
h2:
	dq = 0
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dq == 32 {
		goto aH
	}
	nl = c + 96 + dq
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(nl))))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(c+32+dq))))
	ts = tq | tr
	*(*uint8)(unsafe.Add(a, uint32(nl))) = uint8(ts)
	dq = dq + 1
	goto h5
hx:
	*(*int32)(unsafe.Add(a, uint32(i))) = 189
	bg = c
	goto b
hE:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bX + 1
	nU = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if nn == 16 {
		goto h6
	}
	nV = 4
h7:
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(nV)
	nW = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hr = 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = nW + hr
	t0 = int32(uint32(nU) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(nW))) = uint8(t0)
	nX = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = nX + hr
	*(*uint8)(unsafe.Add(a, uint32(nX))) = uint8(nU)
	bw = cr
	bx = b6 + 8
	by = bu
	bz = hr
	bA = bk
	goto d
hH:
	nL = c + 96
	nM = c + 92
	tX = 10468992
	nN = *(*int32)(unsafe.Add(a, _consts[84]))
	if nN != 0 {
		goto h8
	}
h9:
	if ch&524288 != 0 {
		goto ia
	}
	nO = -1
ib:
	hp = tX
ic:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nP = *(*int32)(unsafe.Add(a, uint32(hp)))
	if nP != -1 {
		goto id
	}
	bw = b7
	bx = bQ
	by = bu
	bz = bs
	bA = bk
	goto d
hI:
	eX = 10468992
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = *(*int32)(unsafe.Add(a, uint32(eX)))
	if ho != -1 {
		goto ig
	}
	bw = b7
	bx = bQ
	by = bu
	bz = bs
	bA = bk
	goto d
hF:
	ny = c + 96
	nz = c + 92
	tR = 10468912
	nA = *(*int32)(unsafe.Add(a, _consts[85]))
	if nA != 0 {
		goto ih
	}
ii:
	if ch&524288 != 0 {
		goto ij
	}
	nB = -1
ik:
	hm = tR
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nC = *(*int32)(unsafe.Add(a, uint32(hm)))
	if nC != -1 {
		goto im
	}
	bw = b7
	bx = bQ
	by = bu
	bz = bs
	bA = bk
	goto d
hG:
	eU = 10468912
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = *(*int32)(unsafe.Add(a, uint32(eU)))
	if hl != -1 {
		goto io
	}
	bw = b7
	bx = bQ
	by = bu
	bz = bs
	bA = bk
	goto d
hA:
	dx = 0
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dx == 32 {
		goto H
	}
	nt = c + 96 + dx
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(nt))))
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(dx+y))))
	tN = tL | (tM ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(nt))) = uint8(tN)
	dx = dx + 1
	goto ip
hB:
	dw = 0
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dw == 32 {
		bw = b7
		bx = bQ
		by = bu
		bz = bs
		bA = bk
		goto d
	}
	ns = c + 96 + dw
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(ns))))
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(dw+y))))
	tK = tI | tJ
	*(*uint8)(unsafe.Add(a, uint32(ns))) = uint8(tK)
	dw = dw + 1
	goto iq
hC:
	dv = 0
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dv == 32 {
		goto H
	}
	nr = c + 96 + dv
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(nr))))
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(dv+Q))))
	tH = tF | (tG ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(nr))) = uint8(tH)
	dv = dv + 1
	goto ir
hD:
	du = 0
is:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if du == 32 {
		bw = b7
		bx = bQ
		by = bu
		bz = bs
		bA = bk
		goto d
	}
	nq = c + 96 + du
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(nq))))
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(du+Q))))
	tE = tC | tD
	*(*uint8)(unsafe.Add(a, uint32(nq))) = uint8(tE)
	du = du + 1
	goto is
hy:
	dt = 0
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dt == 32 {
		goto H
	}
	np = c + 96 + dt
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(np))))
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(dt+P))))
	tB = tz | (tA ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(np))) = uint8(tB)
	dt = dt + 1
	goto it
hz:
	ds = 0
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ds == 32 {
		bw = b7
		bx = bQ
		by = bu
		bz = bs
		bA = bk
		goto d
	}
	no = c + 96 + ds
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(no))))
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(ds+P))))
	ty = tw | tx
	*(*uint8)(unsafe.Add(a, uint32(no))) = uint8(ty)
	ds = ds + 1
	goto iu
io:
	nu = hl
	nv = eU
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nw = nu + 1
	eV = nv + 4
	tO = *(*int32)(unsafe.Add(a, uint32(eV)))
	if nw == tO {
		nu = nw
		nv = eV
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = hl
	nx = *(*int32)(unsafe.Add(a, uint32(eV-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = nx
	tP = *(*int32)(unsafe.Add(a, uint32(eU)))
	m.StepsLeft = b - 1
	tQ = Fn6245(m, c+96, c+92, ch, n, e, tP, nx)
	a = m.M
	b = m.StepsLeft
	eU = eV
	goto in
ih:
	m.StepsLeft = b - 1
	tS = Fn6240(m, ny, nz, ch, n, e, 0, nA-1)
	a = m.M
	b = m.StepsLeft
	goto ii
ij:
	nB = 1114111
	goto ik
im:
	nD = hm
	nE = nC
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = nE + 1
	hn = nD + 4
	eW = *(*int32)(unsafe.Add(a, uint32(hn)))
	if nF == eW {
		nD = hn
		nE = eW
		goto iw
	}
	if eW == -1 {
		goto ix
	}
	nG = eW - 1
iy:
	m.StepsLeft = b - 1
	tT = Fn6240(m, ny, nz, ch, n, e, nF, nG)
	a = m.M
	b = m.StepsLeft
	hm = hn
	goto il
ix:
	nG = nB
	goto iy
ig:
	nH = ho
	nI = eX
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nJ = nH + 1
	eY = nI + 4
	tU = *(*int32)(unsafe.Add(a, uint32(eY)))
	if nJ == tU {
		nH = nJ
		nI = eY
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = ho
	nK = *(*int32)(unsafe.Add(a, uint32(eY-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = nK
	tV = *(*int32)(unsafe.Add(a, uint32(eX)))
	m.StepsLeft = b - 1
	tW = Fn6245(m, c+96, c+92, ch, n, e, tV, nK)
	a = m.M
	b = m.StepsLeft
	eX = eY
	goto ie
h8:
	m.StepsLeft = b - 1
	tY = Fn6240(m, nL, nM, ch, n, e, 0, nN-1)
	a = m.M
	b = m.StepsLeft
	goto h9
ia:
	nO = 1114111
	goto ib
id:
	nQ = hp
	nR = nP
iA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nS = nR + 1
	hq = nQ + 4
	eZ = *(*int32)(unsafe.Add(a, uint32(hq)))
	if nS == eZ {
		nQ = hq
		nR = eZ
		goto iA
	}
	if eZ == -1 {
		goto iB
	}
	nT = eZ - 1
iC:
	m.StepsLeft = b - 1
	tZ = Fn6240(m, nL, nM, ch, n, e, nS, nT)
	a = m.M
	b = m.StepsLeft
	hp = hq
	goto ic
iB:
	nT = nO
	goto iC
h6:
	nV = 3
	goto h7
ht:
	t2 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = t2 | 2048
	goto hu
hv:
	nY = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if nY != -2147155968 {
		goto iD
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	e0 = t4
	nZ = cs + 12
iE:
	switch e0 - 10 {
	case 0, 3:
		goto iF
	default:
	}
iG:
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = e0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = ci
	m.StepsLeft = b - 1
	t6 = Fn6245(m, c+96, c+92, l, n, e, ci, e0)
	a = m.M
	b = m.StepsLeft
	bw = t6 + cr
	bx = nZ
	by = bu
	bz = bs
	bA = bk
	goto d
iD:
	e0 = nY
	nZ = cs + 8
	goto iE
iF:
	t5 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = t5 | 2048
	goto iG
b0:
	hs = n0
	goto b1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = fb + 1
	un = 0
	*(*uint8)(unsafe.Add(a, uint32(fb))) = uint8(un)
	ob = base.B2i32(bv == -2146566144)
	if bs != 0 {
		goto iH
	}
	hA = ob
iI:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(hA)
	uo = 112
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(uo)
	if 0 < cr {
		goto iJ
	}
	us = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hB = us
iK:
	of = hB - f
	og = 8
	ut = of<<(uint(og)%32) | int32(uint32(of&65280)>>(uint(og)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(ut)
	hF = eS
	hG = hB
	hH = hs
	goto w
aJ:
	n6 = 256
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ht = 0
	n8 = *(*int32)(unsafe.Add(a, _consts[68]))
	if ht < n8 {
		goto iL
	}
	hu = ht
iM:
	e3 = ht
	hv = 10469120
iN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e3 != hu {
		goto iO
	}
	e4 = hu
iP:
	e5 = n6
	e6 = e4
iQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < e6 {
		goto iR
	}
	uf = *(*int32)(unsafe.Add(a, uint32(e4<<2)+uint32(_consts[69])))
	ug = uf | e5
	*(*uint8)(unsafe.Add(a, uint32(n7))) = uint8(ug)
	uh = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hw = e4 + 1 + uh
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hw
	n9 = 1114111
	hx = 0
	oa = *(*int32)(unsafe.Add(a, _consts[68]))
	if hx < oa {
		goto iS
	}
	hy = hx
iT:
	e7 = hx
	hz = 10469120
iU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e7 != hy {
		goto iV
	}
	e8 = hy
iW:
	e9 = n9
	fa = e8
iX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < fa {
		goto iY
	}
	uk = *(*int32)(unsafe.Add(a, uint32(e8<<2)+uint32(_consts[69])))
	ul = uk | e9
	*(*uint8)(unsafe.Add(a, uint32(hw))) = uint8(ul)
	um = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fb = e8 + 1 + um
	goto J
b2:
	n1 = mZ | bs
	goto b3
b4:
	if bk == 0 {
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bX + 1
	t9 = 2
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(t9)
	if q != 0 {
		goto aJ
	}
	ua = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fb = ua
	goto J
iZ:
	n3 = 0
	if mZ|base.B2i32(q == n3)|(base.B2i32(bu == n3)|base.B2i32(bv == -2146566144)) != 0 {
		fb = bX
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bX + 1
	t8 = 2
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(t8)
	goto aJ
b5:
	n4 = 110
	goto b6
b7:
	e1 = d + 1
	if bv != -2146566144 {
		goto i0
	}
	e2 = 0
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e2 != 32 {
		n5 = c + 96 + e2
		ub = int32(*(*uint8)(unsafe.Add(a, uint32(n5))))
		uc = ub ^ -1
		*(*uint8)(unsafe.Add(a, uint32(n5))) = uint8(uc)
		e2 = e2 + 1
		goto i1
	}
i0:
	uF = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(e1)+24)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(e1)+16)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(e1)+8)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(e1))) = uI
	goto b8
iL:
	hu = n8
	goto iM
i2:
	e3 = e3 + 1
	hv = hv + 4
	goto iN
iO:
	ud = *(*int32)(unsafe.Add(a, uint32(hv)))
	if ud < n6 {
		goto i2
	}
	e4 = e3
	goto iP
iR:
	ue = e5&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(n7+e6))) = uint8(ue)
	e5 = int32(uint32(e5) >> 6)
	e6 = e6 - 1
	goto iQ
iS:
	hy = oa
	goto iT
i3:
	e7 = e7 + 1
	hz = hz + 4
	goto iU
iV:
	ui = *(*int32)(unsafe.Add(a, uint32(hz)))
	if ui < n9 {
		goto i3
	}
	e8 = e7
	goto iW
iY:
	uj = e9&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(hw+fa))) = uint8(uj)
	e9 = int32(uint32(e9) >> 6)
	fa = fa - 1
	goto iX
iH:
	hA = ob | 4
	goto iI
iJ:
	up = hA | 2
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(up)
	oc = *(*int32)(unsafe.Add(a, uint32(c)+92))
	od = oc - bG
	if od != 0 {
		goto i4
	}
i5:
	if base.B2i32(bv != -2146566144)|bs != 0 {
		goto aK
	}
	fc = 0
i6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fc == 32 {
		goto aK
	}
	oe = c + 96 + fc
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(oe))))
	ur = uq ^ -1
	*(*uint8)(unsafe.Add(a, uint32(oe))) = uint8(ur)
	fc = fc + 1
	goto i6
i4:
	base.MemoryCopy(m, d+36, bG, od)
	goto i5
aK:
	uJ = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(bG)+24)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(bG)+16)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(bG))) = uM
	hB = oc + 32
	goto iK
hp:
	ok = hg
	goto hq
bK:
	ol = 30
	goto bL
bM:
	base.MemoryCopy(m, om, c+68, cQ)
	goto bN
bO:
	uv = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = uv | 2048
	goto bP
bQ:
	hE = -2
	if on == 0 {
		goto i7
	}
	if cQ == 1 {
		goto i8
	}
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(hD-1))))
	ux = *(*int32)(unsafe.Add(a, uint32(e)+160))
	dy = uw
	dz = cg
	dA = hE
	dB = hC
	dC = ah
	dD = ux
	goto k
i7:
	oo = -2
	dy = s
	dz = oo
	dA = hE
	dB = o
	dC = ah
	dD = oo
	goto k
i8:
	dy = s
	dz = cg
	dA = hE
	dB = hC
	dC = ah
	dD = r
	goto k
bR:
	dy = s
	dz = h
	dA = h
	dB = o
	dC = o
	dD = r
	goto k
bS:
	op = cg
	goto bT
bU:
	oq = cP
	goto bV
}
func Fn7925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, hU, c, c8, c9, ab, ac, ad, da, db, dc, dd, de, df, dg, dh int32
	var ae, Q, R, hV, bj, bk, t, hW, hX, bl, hY, hZ, di, h0, h1, h2 int32
	var dj, dk, dl, dm, f, g, j, h, i, k, h3, h4, h5, h6, bm, dn int32
	var h7, do, dp, ao, p, dq, h8, S, h9, ia, bn, ib, ap, ic, id, F int32
	var dr, ie, ig, bo, ds, dt, ih, ii, ij, aJ, ik, il, im, aK, du, dv int32
	var aL, in, io, af, ip, iq, ir, bp, is, it, aM, iu, iv, iw, ix, aN int32
	var bq, dw, br, C, bs, bt, iy, dx, dy, iz, iA, iB, dz, bu, iC, bv int32
	var iD, iE, dA, dB, dC, iF, dD, iG, dE, iH, ag, iI, iJ, iK, bw, dF int32
	var iL, iM, iN, iO, iP, dG, iQ, iR, bx, dH, by, bz, bA, bB, aq, iS int32
	var iT, dI, dJ, iU, bC, bD, bE, ah, ar, bF, iV, bG, dK, iW, dL, dM int32
	var dN, dO, dP, bH, iX, iY, iZ, i0, i1, dQ, dR, dS, as, bI, bJ, dT int32
	var bK, i2, i3, i4, dU, dV, dW, at, au, bL, i5, i6, dX, i7, i8, i9 int32
	var ja, d, bM, e, dY, jb, jc, aO, dZ, d0, jd, je, jf, d1, jg, jh int32
	var ji, H, av, w, T, jj, aw, d2, jk, r, d3, d4, jl, jm, d5, d6 int32
	var jn, jo, jp, jq, ax, jr, js, jt, ju, aP, jv, bN, jw, d7, d8, bO int32
	var d9, jx, ea, jy, eb, jz, ec, jA, jB, jC, jD, jE, jF, jG, ed, jH int32
	var ee, ef, eg, jI, eh, ay, jJ, I, jK, aQ, bP, bQ, bR, jL, bS, jM int32
	var jN, aR, bT, jO, jP, ei, jQ, jR, bU, aS, aT, jS, bV, x, aU, jT int32
	var jU, ej, jV, jW, jX, jY, jZ, j0, bW, ek, el, em, en, eo, ep, eq int32
	var er, aV, aW, j1, l, D, j2, es, j3, bX, j4, j5, j6, j7, j8, j9 int32
	var ka, kb, kc, kd, ke, kf, kg, kh, bY, ki, kj, kk, kl, km, y, et int32
	var eu, kn, bZ, ko, ev, ew, kp, ex, kq, kr, ey, ez, ks, eA, eB, kt int32
	var eC, ku, kv, eD, eE, kw, kx, b0, ky, aX, aY, kz, o, eF, eG, kA int32
	var b1, b2, kB, eH, ai, kC, kD, kE, aZ, eI, kF, kG, kH, kI, b3, kJ int32
	var eJ, eK, kK, eL, kL, kM, kN, eM, eN, kO, eO, kP, kQ, kR, a0, b4 int32
	var b5, eP, b6, aj, eQ, kS, eR, eS, kT, eT, kU, kV, b7, b8, kW, eU int32
	var eV, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, b9, eW, k7, a1, k8 int32
	var k9, la, ca, eX, lb, a2, eY, lc, ld, eZ, le, z, J, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, lf int32
	var lg, fi, lh, K, li, s, fj, lj, lk, ll, lm, ln, lo, a3, fk, lp int32
	var lq, lr, ls, cb, lt, fl, fm, lu, fn, lv, lw, fo, a4, lx, fp, ly int32
	var fq, lz, fr, fs, lA, ft, lB, lC, fu, fv, fw, lD, lE, lF, lG, cc int32
	var lH, lI, a5, fx, cd, fy, fz, ak, lJ, fA, lK, a6, lL, lM, fB, lN int32
	var lO, lP, fC, lQ, lR, lS, fD, lT, lU, ce, fE, cf, fF, lV, fG, lW int32
	var lX, fH, fI, lY, a7, cg, lZ, l3, L, l4, l5, l6, ch, l7, l8, fJ int32
	var l9, ma, fK, U, fL, mb, fM, fN, mc, fO, fP, md, fQ, me, mf, mg int32
	var mh, mi, ci, al, fR, mj, E, fS, mk, ml, fT, mm, fU, V, fV, mn int32
	var fW, fX, mo, fY, fZ, mp, f0, mq, mr, ms, cj, mt, mu, f1, mv, mw int32
	var f2, mx, my, ck, mz, mA, mB, mC, mD, cl, mE, W, mF, u, mG, mH int32
	var mI, mJ, mK, mL, mM, cm, mN, f3, f4, mO, f5, mP, mQ, f6, cn, f7 int32
	var f8, mR, f9, mS, ga, gb, mT, gc, mU, mV, gd, ge, gf, mW, mX, co int32
	var gg, gh, gi, mY, az, mZ, gj, gk, gl, m0, m1, cp, m2, gm, gn, gp int32
	var X, cq, gq, m3, q, cr, m4, m5, aA, gr, cs, m6, ct, cu, cv, gs int32
	var m7, m8, gt, gu, gv, gw, gx, aB, gy, m9, na, nb, nc, cw, nd, gz int32
	var gA, ne, gB, nf, ng, a8, nh, gC, gD, ni, gE, nj, nk, cx, gF, gG int32
	var nl, gH, gI, nm, gJ, nn, no, np, gK, gL, nq, gM, nr, ns, cy, gN int32
	var cz, cA, a9, nt, gO, gP, nu, gQ, nv, nw, gR, gS, nx, gT, gU, ny int32
	var nz, nA, nB, cB, nC, gV, gW, nD, am, cC, cD, gX, nE, gY, nF, nG int32
	var cE, ba, bb, gZ, nH, v, nI, g0, nJ, g1, nK, g2, nL, nM, nN, nO int32
	var nP, nQ, cF, nR, nS, nT, g3, nU, g4, cG, g5, nV, N, nW, n, nX int32
	var nY, nZ, cH, cI, n0, aC, cJ, bc, g6, n1, n2, n3, n4, cK, n5, g7 int32
	var g8, n6, g9, n7, n8, bd, n9, ha, hb, oa, hc, ob, oc, od, hd, he int32
	var oe, hf, of, og, hg, hh, A, hi, hj, cL, oh, oi, oj, ok, cM, hk int32
	var ol, B, om, hl, on, hm, oo, hn, op, ho, oq, hp, or, hq, hr, os int32
	var hs, ot, ou, ov, ow, cN, cO, ht, hu, hv, hw, ox, oy, hx, oz, oA int32
	var oB, hy, cP, an, hz, G, cQ, oC, oD, oE, oF, oG, cR, cS, oH, oI int32
	var oJ, oK, hA, oL, oM, oN, hB, aD, hC, oO, oP, oQ, aE, oR, oS, oT int32
	var oU, hD, oV, oW, oX, cT, Y, oY, cU, cV, hE, hF, cW, cX, be, cY int32
	var oZ, o0, cZ, o1, o2, bf, o3, o4, o5, o6, Z, c0, c1, aF, o7, o8 int32
	var o9, hG, hH, pa, pb, pc, pd, pe, bg, pf, pg, ph, pi, pj, pk, c2 int32
	var aa, pl, c3, c4, hI, hJ, aG, hK, pm, hL, hM, aH, pn, po, pp, pq int32
	var pr, ps, bh, pt, pu, pv, pw, px, bi, py, pz, pA, pB, pC, pD, pE int32
	var pF, pG, pH, pI, pJ, pK, pL, O, pM, aI, pN, hN, hO, c5, hP, c6 int32
	var hQ, pO, c7, pP, pQ, pR, pS, pT, pU, pV int32
	var hR, pW int64
	var hS, hT float64
	P = 0
	hU = m.G0
	c = hU - 2288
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
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	Fn7800(m, h5, l1, 4099, 4100)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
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
	h7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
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
	io = *(*int32)(unsafe.Add(a, uint32(c)+188))
	af = *(*int32)(unsafe.Add(a, uint32(c)+184))
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[86])))
	hS = float64(0.0254)
	hT = float64(0.5)
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	ir = 1
	bp = 0
	if base.B2i32(io == bp)|base.B2i32(af == bp) == bp {
		goto aa
	}
ab:
	it = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if it == 0 {
		goto ac
	}
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	dA = base.B2i32(iE != 0)
	dB = *(*int32)(unsafe.Add(a, uint32(c)+184))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+188))
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	if iF != 0 {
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
	Fn7801(m, dC, dB, g, f, 8, 2, dA, dE, dE)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	ag = j
u:
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if iI != 0 {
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
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if i1 != 0 {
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
	i5 = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*uint8)(unsafe.Add(a, uint32(at+2))) = uint8(i5)
	i6 = *(*int32)(unsafe.Add(a, uint32(au-2048)))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(i6)
	dX = 1
	i7 = *(*int32)(unsafe.Add(a, uint32(au-1024)))
	*(*uint8)(unsafe.Add(a, uint32(at+dX))) = uint8(i7)
	at = at + 3
	au = au + 4
	bL = bL - dX
	goto ap
aq:
	m.G0 = c + 2288
	m.StepsLeft = b
	return aI
a:
	pN = int32(m.ExcTag)
	pW = int64(m.ExcVals[0])
	m.ExcPending = 0
	if pN == 0 {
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
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = hV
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
	t = Fn7887(m, c+12)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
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
	di = Fn7888(m, t)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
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
	hR = 64424509448
	*(*int64)(unsafe.Add(a, uint32(t)+300)) = hR
	*(*int64)(unsafe.Add(a, uint32(t)+328)) = 8
	*(*int32)(unsafe.Add(a, uint32(t)+316)) = -1
	*(*int64)(unsafe.Add(a, uint32(t)+320)) = hR
	hX = *(*int32)(unsafe.Add(a, uint32(t)+220))
	*(*int32)(unsafe.Add(a, uint32(t)+220)) = hX | 2097152
	bl = 0
	m.StepsLeft = b - 1
	Fn7800(m, t, bl, bl, bl)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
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
	Fn7708(m, 8730356, 0)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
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
	Fn7708(m, 8730306, 0)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = R
	m.StepsLeft = b - 1
	Fn7821(m, c+188, 0)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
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
	Fn7708(m, 8737435, 0)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn7821(m, c+188, c+184)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(do)+296)) = h7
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
	h9 = *(*int32)(unsafe.Add(a, uint32(p)+396))
	if h9 == 0 {
		aK = ao
		goto o
	}
	ia = *(*int32)(unsafe.Add(a, uint32(p)+364))
	if ia == 1 {
		goto aG
	}
	bn = ao
aH:
	ib = *(*int32)(unsafe.Add(a, uint32(p)+360))
	if ib == 1 {
		goto aI
	}
	ap = bn
aJ:
	if ap&224 == 0 {
		F = ap
		goto w
	}
	ic = *(*int32)(unsafe.Add(a, uint32(p)+392))
	if ic != 0 {
		F = ap
		goto w
	}
	m.StepsLeft = b - 1
	Fn7793(m, p, 8409763)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	F = ap & -225
w:
	dr = *(*int32)(unsafe.Add(a, uint32(p)+360))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(p)+441)))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(p)+444)))
	bo = ie * ig
	if 8 <= uint32(bo) {
		goto aK
	}
	ds = int32(uint32(bo*dr+7) >> 3)
aL:
	dt = ds + 1
	ih = *(*int32)(unsafe.Add(a, uint32(p)+400))
	if ih == 0 {
		goto aM
	}
aN:
	aJ = 1
	if uint32(int32(uint32(F)>>4)&aJ+int32(uint32(F)>>5)&aJ+int32(uint32(F)>>6)&aJ+int32(uint32(F)>>7)&aJ) < 2 {
		aK = F
		goto o
	}
	ik = *(*int32)(unsafe.Add(a, uint32(p)+404))
	if ik != 0 {
		aK = F
		goto o
	}
	m.StepsLeft = b - 1
	il = Fn7781(m, p, dt)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+404)) = il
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
	Fn7794(m, p, 8680725)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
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
	ii = Fn7781(m, p, dt)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+400)) = ii
	goto aN
X:
	dv = du
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(aL)+312)) = dv
	in = *(*int32)(unsafe.Add(a, uint32(aL)+220))
	*(*int32)(unsafe.Add(a, uint32(aL)+220)) = in | 1
	goto t
aa:
	*(*uint8)(unsafe.Add(a, uint32(af)+160)) = uint8(ir)
	*(*int32)(unsafe.Add(a, uint32(af)+156)) = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_div(base.F64_convert_i32_u(iq), hS), hT))
	*(*int32)(unsafe.Add(a, uint32(af)+152)) = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_div(base.F64_convert_i32_u(ip), hS), hT))
	is = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = is | 128
	goto ab
b:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn7821(m, c+188, c+184)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	aI = O
	goto e
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	iu = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if iu < aM {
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
	iv = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if iv < 0 {
		goto x
	}
	iw = *(*int32)(unsafe.Add(a, uint32(c)+180))
	ix = *(*int32)(unsafe.Add(a, uint32(h+iw<<2)))
	if ix == 0 {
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
	iA = *(*int32)(unsafe.Add(a, uint32(c)+188))
	iB = *(*int32)(unsafe.Add(a, uint32(c)+184))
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
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	bv = 0
	m.StepsLeft = b - 1
	Fn7801(m, iA, iB, g, f, bu, 3, base.B2i32(iC != bv), bv, bv)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	ag = C
	goto u
aS:
	dw = aM
	goto aT
aV:
	iy = *(*int32)(unsafe.Add(a, uint32(bs)))
	if iy == 0 {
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
	Fn7708(m, 8740914, 0)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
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
	Fn7801(m, dC, dB, g, f, 8, 6, dA, dD, dD)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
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
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+440)))
	if 7 < uint32(oR) {
		goto z
	}
	oS = 8
	*(*uint8)(unsafe.Add(a, uint32(aE)+441)) = uint8(oS)
	oT = *(*int32)(unsafe.Add(a, uint32(aE)+224))
	*(*int32)(unsafe.Add(a, uint32(aE)+224)) = oT | 4
z:
	oU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if oU != 0 {
		goto a5
	}
	pi = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if pi != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pE = *(*int32)(unsafe.Add(a, uint32(c)+188))
	pF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn7820(m, pE, pF)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pH = *(*int32)(unsafe.Add(a, uint32(c)+188))
	pI = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn7819(m, pH, pI)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
A:
	O = 0
	goto b
ae:
	iJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	if iJ != 0 {
		goto f
	}
	iK = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if iK < 0 {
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
	iL = bw & dF
	*(*uint16)(unsafe.Add(a, uint32(c)+972)) = uint16(iL)
	iM = int32(uint32(bw&65280) >> 8)
	*(*uint16)(unsafe.Add(a, uint32(c)+970)) = uint16(iM)
	iN = int32(uint32(bw)>>16) & dF
	*(*uint16)(unsafe.Add(a, uint32(c)+968)) = uint16(iN)
	iO = *(*int32)(unsafe.Add(a, uint32(c)+188))
	iP = *(*int32)(unsafe.Add(a, uint32(c)+184))
	dG = 0
	m.StepsLeft = b - 1
	Fn7805(m, iO, iP, dG, dG, c+966)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if iR != 0 {
		goto f
	}
	goto af
ag:
	by = dH
	goto ah
aj:
	iS = *(*int32)(unsafe.Add(a, uint32(bA)))
	if iS == 0 {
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
	iT = *(*int32)(unsafe.Add(a, uint32(bB)))
	dI = aq + base.B2i32(iT != 0)
	goto a8
ak:
	iU = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if iU == 0 {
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
	iX = *(*int32)(unsafe.Add(a, uint32(c)+188))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn7805(m, iX, iY, c+976, aq, 0)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if i0 != 0 {
		goto f
	}
	goto al
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 1
	goto ba
bc:
	iV = *(*int32)(unsafe.Add(a, uint32(bC)))
	if iV == 0 {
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
	iW = bG<<(uint(dK)%32) + int32(uint32(bG)>>6) ^ -1
	*(*uint8)(unsafe.Add(a, uint32(c+976+ah))) = uint8(iW)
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
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn7803(m, i8, i9, c+192, ag)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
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
	i2 = *(*int32)(unsafe.Add(a, uint32(as-2048)))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(i2)
	i3 = *(*int32)(unsafe.Add(a, uint32(as-1024)))
	*(*uint8)(unsafe.Add(a, uint32(bK)+1)) = uint8(i3)
	i4 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*uint8)(unsafe.Add(a, uint32(bK)+2)) = uint8(i4)
	goto bl
an:
	dW = ag
	goto ao
bm:
	m.StepsLeft = b - 1
	Fn7785(m, d, 8451658)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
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
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if jb&4 != 0 {
		goto p
	}
	jc = m.G0
	aO = jc - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 18
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 727905341920923785
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+445)))
	d0 = 8
	m.StepsLeft = b - 1
	Fn7797(m, d, dZ+(aO+d0), d0-dZ)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(d)+445)))
	if uint32(je) <= 2 {
		goto bn
	}
bo:
	d1 = 16
	m.G0 = aO + d1
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if jg&d1 == 0 {
		goto B
	}
	jh = *(*int32)(unsafe.Add(a, uint32(d)+744))
	if jh == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn7787(m, d, 8507258)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = 0
B:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	jk = m.G0
	r = jk - 16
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
	Fn7785(m, d, 8595166)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fi&8 != 0 {
		goto bu
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	if lG == 3 {
		goto bm
	}
	cc = fi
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
	g3 = cF
bN:
	if g3&8192 == 0 {
		goto q
	}
	nU = *(*int32)(unsafe.Add(a, uint32(e)+216))
	if nU <= 0 {
		goto q
	}
	g4 = 0
	cG = g4
	g5 = g4
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nV = *(*int32)(unsafe.Add(a, uint32(e)+212))
	N = nV + cG
	nW = m.G0
	n = nW - 112
	m.G0 = n
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	nY = *(*int32)(unsafe.Add(a, uint32(N)+12))
	nZ = *(*int32)(unsafe.Add(a, uint32(N)))
	cH = n + 16
	m.StepsLeft = b - 1
	cI = Fn7807(m, d, nZ, cH)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	if cI != 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	Fn7785(m, d, 8570729)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	jf = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = jf | 4096
	goto bo
g:
	*(*uint8)(unsafe.Add(a, uint32(d)+443)) = uint8(ax)
	if jj != 0 {
		goto bQ
	}
bR:
	js = int32(*(*uint8)(unsafe.Add(a, uint32(d)+744)))
	if js&4 == 0 {
		goto C
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if jt&16 != 0 {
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
	jw = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+776)) = uint8(jw)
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
	jx = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+13)) = uint8(jx)
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(r)+11)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(r)+6)) = uint8(H)
	ea = 8
	jy = int32(uint32(H) >> (uint(ea) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+5)) = uint8(jy)
	eb = 16
	jz = int32(uint32(H) >> (uint(eb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(jz)
	ec = 24
	jA = int32(uint32(H) >> (uint(ec) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(jA)
	*(*uint8)(unsafe.Add(a, uint32(r)+10)) = uint8(av)
	jB = int32(uint32(av) >> (uint(ea) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+9)) = uint8(jB)
	jC = int32(uint32(av) >> (uint(eb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(jC)
	jD = int32(uint32(av) >> (uint(ec) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+7)) = uint8(jD)
	m.StepsLeft = b - 1
	Fn7822(m, d, 1229472850, r+3, 13)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+438)))
	if jF == 0 {
		goto bW
	}
bX:
	eg = 1
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = eg
	m.G0 = r + 16
	m.StepsLeft = b - 1
	Fn7818(m, d, e, eg)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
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
	lg = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = lg | 1024
	goto p
bt:
	switch w - 8 {
	case 0, 8:
		ax = 4
		goto g
	default:
	}
	m.StepsLeft = b - 1
	Fn7785(m, d, 8561594)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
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
	Fn7785(m, d, 8561518)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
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
	Fn7785(m, d, 8561481)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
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
	Fn7785(m, d, 8561562)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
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
	Fn7785(m, d, 8561410)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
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
	Fn7787(m, d, 8595266)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	goto bR
F:
	aP = 0
	goto D
E:
	m.StepsLeft = b - 1
	Fn7787(m, d, 8595201)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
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
	Fn7787(m, d, 8595301)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	bN = 1
	goto bT
bU:
	d9 = int32(uint32(bO)>>3) * H
	goto bV
bW:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+439)))
	if jG != 3 {
		goto ci
	}
	ef = 8
cj:
	*(*uint8)(unsafe.Add(a, uint32(d)+438)) = uint8(ef)
	goto bX
ci:
	ed = 8
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if uint32(jH) < uint32(ed) {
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
	jJ = m.G0
	I = jJ - 16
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
	Fn7787(m, d, 8595069)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
r:
	m.G0 = I + 16
	jR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = jR
	goto bZ
G:
	if T&4 != 0 {
		goto cp
	}
	ei = aR
cq:
	m.StepsLeft = b - 1
	Fn7822(m, d, 1933723988, I+12, ei)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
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
	Fn7787(m, d, 8595069)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	goto r
cr:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+441)))
	aQ = jK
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
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+441)))
	if uint32(bS) <= uint32(jM) {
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
	Fn7787(m, d, 8595069)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	goto r
cx:
	*(*uint8)(unsafe.Add(a, uint32(I+12+aR))) = uint8(bT)
	ei = aR + 1
	goto cq
cv:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+441)))
	if uint32(bT) <= uint32(jO) {
		goto cx
	}
	goto cw
b0:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+60))
	jS = m.G0
	bV = 16
	x = jS - bV
	m.G0 = x
	*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(aT)
	aU = 8
	jT = int32(uint32(aT) >> (uint(aU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+14)) = uint8(jT)
	jU = int32(uint32(aT) >> (uint(bV) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+13)) = uint8(jU)
	ej = 24
	jV = int32(uint32(aT) >> (uint(ej) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(jV)
	*(*uint8)(unsafe.Add(a, uint32(x)+11)) = uint8(aS)
	jW = int32(uint32(aS) >> (uint(aU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+10)) = uint8(jW)
	jX = int32(uint32(aS) >> (uint(bV) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+9)) = uint8(jX)
	jY = int32(uint32(aS) >> (uint(ej) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(jY)
	m.StepsLeft = b - 1
	Fn7822(m, d, 1665944649, x+aU, aU)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	m.G0 = x + 16
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bW = j0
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
	j1 = m.G0
	l = j1 - 32
	m.G0 = l
	*(*uint8)(unsafe.Add(a, uint32(l)+23)) = uint8(aW)
	D = 8
	j2 = int32(uint32(aW) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+22)) = uint8(j2)
	es = 16
	j3 = int32(uint32(aW) >> (uint(es) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+21)) = uint8(j3)
	bX = 24
	j4 = int32(uint32(aW) >> (uint(bX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+20)) = uint8(j4)
	*(*uint8)(unsafe.Add(a, uint32(l)+19)) = uint8(aV)
	j5 = int32(uint32(aV) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(j5)
	j6 = int32(uint32(aV) >> (uint(es) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(j6)
	j7 = int32(uint32(aV) >> (uint(bX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(j7)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(er)
	j8 = int32(uint32(er) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+14)) = uint8(j8)
	*(*uint8)(unsafe.Add(a, uint32(l)+13)) = uint8(eq)
	j9 = int32(uint32(eq) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(j9)
	*(*uint8)(unsafe.Add(a, uint32(l)+11)) = uint8(ep)
	ka = int32(uint32(ep) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+10)) = uint8(ka)
	*(*uint8)(unsafe.Add(a, uint32(l)+9)) = uint8(eo)
	kb = int32(uint32(eo) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(kb)
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(en)
	kc = int32(uint32(en) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(kc)
	*(*uint8)(unsafe.Add(a, uint32(l)+5)) = uint8(em)
	kd = int32(uint32(em) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(kd)
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(el)
	ke = int32(uint32(el) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(ke)
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(ek)
	kf = int32(uint32(ek) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(kf)
	m.StepsLeft = b - 1
	Fn7822(m, d, 1833190230, l, bX)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	m.G0 = l + 32
	kh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bY = kh
	goto b3
b4:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	km = m.G0
	y = km - 16
	m.G0 = y
	if d != 0 {
		goto cy
	}
cz:
	m.G0 = y + 16
	kx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b0 = kx
	goto b5
cy:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 5783547036091547648
	et = 8
	eu = y + et
	m.StepsLeft = b - 1
	Fn7797(m, d, eu, et)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1665745744
	bZ = 0
	m.StepsLeft = b - 1
	ko = Fn2088(m, bZ, bZ, bZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = ko
	ev = *(*int32)(unsafe.Add(a, uint32(d)+220))
	ew = 768
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if kp&32 != 0 {
		goto cA
	}
	ex = base.B2i32(ev&2048 == 0)
cB:
	if ex == 0 {
		goto cC
	}
	kq = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	kr = Fn2088(m, kq, y+12, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = kr
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	*(*uint8)(unsafe.Add(a, uint32(y)+7)) = uint8(kl)
	*(*uint8)(unsafe.Add(a, uint32(y)+6)) = uint8(kk)
	*(*uint8)(unsafe.Add(a, uint32(y)+5)) = uint8(kj)
	*(*uint8)(unsafe.Add(a, uint32(y)+4)) = uint8(ki)
	ey = 4
	ez = y + ey
	m.StepsLeft = b - 1
	Fn7797(m, d, ez, ey)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(d)+220))
	eB = 768
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if kt&32 != 0 {
		goto cD
	}
	eC = base.B2i32(eA&2048 == 0)
cE:
	if eC == 0 {
		goto cF
	}
	ku = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	kv = Fn2088(m, ku, ez, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = kv
cF:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	eD = *(*int32)(unsafe.Add(a, uint32(d)+416))
	eE = 16711935
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = base.I32_rotr(eD&eE, int32(8)) | base.I32_rotr(eD, int32(24))&eE
	m.StepsLeft = b - 1
	Fn7797(m, d, eu, 4)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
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
	ky = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+52))
	kz = m.G0
	o = kz - 1136
	m.G0 = o
	if aX != 0 {
		goto cG
	}
	m.StepsLeft = b - 1
	Fn7785(m, d, 8514245)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	k6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b9 = k6
	goto b7
cI:
	m.StepsLeft = b - 1
	Fn7785(m, d, 8610182)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+256))
	m.StepsLeft = b - 1
	Fn7785(m, d, k3)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	m.StepsLeft = b - 1
	Fn7785(m, d, 8570751)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	m.StepsLeft = b - 1
	Fn7785(m, d, 8695858)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	m.StepsLeft = b - 1
	Fn7785(m, d, 8632632)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.StepsLeft = b - 1
	Fn7785(m, d, 8409541)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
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
	b2 = Fn7807(m, d, ky, b1)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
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
	kC = Fn7826(m, d, 1766015824, o+4, ai)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if kC != 0 {
		goto cJ
	}
	if d == 0 {
		goto j
	}
	kE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(o)+1132)) = 1346585449
	aZ = ai + kE
	*(*uint8)(unsafe.Add(a, uint32(o)+1131)) = uint8(aZ)
	eI = 8
	kF = int32(uint32(aZ) >> (uint(eI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o)+1130)) = uint8(kF)
	kG = int32(uint32(aZ) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(o)+1129)) = uint8(kG)
	kH = int32(uint32(aZ) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(o)+1128)) = uint8(kH)
	m.StepsLeft = b - 1
	Fn7797(m, d, o+1128, eI)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1766015824
	b3 = 0
	m.StepsLeft = b - 1
	kJ = Fn2088(m, b3, b3, b3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = kJ
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+220))
	eK = 768
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if kK&32 != 0 {
		goto cQ
	}
	eL = base.B2i32(eJ&2048 == 0)
cR:
	if eL == 0 {
		goto cS
	}
	kL = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	kM = Fn2088(m, kL, o+1132, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = kM
cS:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	if ai == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn7797(m, d, b1, ai)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	if ai == 0 {
		goto j
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+220))
	eN = 768
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if kO&32 != 0 {
		goto cT
	}
	eO = base.B2i32(eM&2048 == 0)
cU:
	if eO == 0 {
		goto j
	}
	kP = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	kQ = Fn2088(m, kP, b1, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = kQ
j:
	kR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a0 = kR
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
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+8)))
	if 4 <= uint32(kA) {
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
	Fn7797(m, d, b5, aj)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if aj == 0 {
		goto H
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)+220))
	eS = 768
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if kT&32 != 0 {
		goto c3
	}
	eT = base.B2i32(eR&2048 == 0)
c4:
	if eT == 0 {
		goto H
	}
	kU = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	kV = Fn2088(m, kU, b5, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = kV
H:
	goto cZ
c3:
	eT = base.B2i32(eR&eS != eS)
	goto c4
c0:
	kW = *(*int32)(unsafe.Add(a, uint32(d)+292))
	a0 = b7
	b4 = kW
	b5 = b6 + 4
	eP = b6
	goto cV
c1:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	eU = *(*int32)(unsafe.Add(a, uint32(d)+416))
	eV = 16711935
	*(*int32)(unsafe.Add(a, uint32(o)+1128)) = base.I32_rotr(eU&eV, int32(8)) | base.I32_rotr(eU, int32(24))&eV
	m.StepsLeft = b - 1
	Fn7797(m, d, o+1128, 4)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	goto c2
b8:
	eW = *(*int32)(unsafe.Add(a, uint32(e)+272))
	k7 = m.G0
	a1 = k7 - 16
	m.G0 = a1
	if 4 <= eW {
		goto c5
	}
c6:
	*(*uint8)(unsafe.Add(a, uint32(a1)+15)) = uint8(eW)
	m.StepsLeft = b - 1
	Fn7822(m, d, 1934772034, a1+15, 1)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	m.G0 = a1 + 16
	la = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ca = la
	goto b9
c5:
	m.StepsLeft = b - 1
	Fn7787(m, d, 8594766)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	goto c6
ca:
	eX = *(*int32)(unsafe.Add(a, uint32(e)+268))
	lb = m.G0
	a2 = lb - 16
	m.G0 = a2
	eY = 16711935
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = base.I32_rotr(eX, int32(24))&eY | base.I32_rotr(eX&eY, int32(8))
	m.StepsLeft = b - 1
	Fn7822(m, d, 1732332865, a2+12, 4)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	m.G0 = a2 + 16
	ld = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eZ = ld
	goto cb
cc:
	le = m.G0
	z = le - 32
	m.G0 = z
	J = e + 236
	e0 = *(*int32)(unsafe.Add(a, uint32(J)+24))
	e1 = 16711935
	*(*int32)(unsafe.Add(a, uint32(z))) = base.I32_rotr(e0, int32(24))&e1 | base.I32_rotr(e0&e1, int32(8))
	e2 = *(*int32)(unsafe.Add(a, uint32(J)+28))
	e3 = 16711935
	*(*int32)(unsafe.Add(a, uint32(z|4))) = base.I32_rotr(e2, int32(24))&e3 | base.I32_rotr(e2&e3, int32(8))
	e4 = 8
	e5 = *(*int32)(unsafe.Add(a, uint32(J)))
	e6 = 16711935
	*(*int32)(unsafe.Add(a, uint32(z|e4))) = base.I32_rotr(e5, int32(24))&e6 | base.I32_rotr(e5&e6, e4)
	e7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e8 = 16711935
	*(*int32)(unsafe.Add(a, uint32(z|12))) = base.I32_rotr(e7, int32(24))&e8 | base.I32_rotr(e7&e8, int32(8))
	e9 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fa = 16711935
	*(*int32)(unsafe.Add(a, uint32(z+16))) = base.I32_rotr(e9, int32(24))&fa | base.I32_rotr(e9&fa, int32(8))
	fb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fc = 16711935
	*(*int32)(unsafe.Add(a, uint32(z+20))) = base.I32_rotr(fb, int32(24))&fc | base.I32_rotr(fb&fc, int32(8))
	fd = 24
	fe = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ff = 16711935
	*(*int32)(unsafe.Add(a, uint32(z+fd))) = base.I32_rotr(fe, fd)&ff | base.I32_rotr(fe&ff, int32(8))
	fg = *(*int32)(unsafe.Add(a, uint32(J)+20))
	fh = 16711935
	*(*int32)(unsafe.Add(a, uint32(z+28))) = base.I32_rotr(fg, int32(24))&fh | base.I32_rotr(fg&fh, int32(8))
	m.StepsLeft = b - 1
	Fn7822(m, d, 1665684045, z, 32)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	m.G0 = z + 32
	goto cd
bu:
	lh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	li = m.G0
	s = li - 16
	m.G0 = s
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+439)))
	if fj == 3 {
		goto c7
	}
	if uint32(K) <= 256 {
		goto c8
	}
c9:
	m.StepsLeft = b - 1
	Fn7787(m, d, 8539216)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
I:
	m.G0 = s + 16
	lF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cc = lF
	goto bv
J:
	*(*uint16)(unsafe.Add(a, uint32(d)+424)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1163152464
	a3 = K * 3
	*(*uint8)(unsafe.Add(a, uint32(s)+7)) = uint8(a3)
	fk = 8
	lp = int32(uint32(a3) >> (uint(fk) % 32))
	*(*uint8)(unsafe.Add(a, uint32(s)+6)) = uint8(lp)
	lq = int32(uint32(a3) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(s)+5)) = uint8(lq)
	lr = int32(uint32(a3) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(lr)
	m.StepsLeft = b - 1
	Fn7797(m, d, s+4, fk)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1347179589
	cb = 0
	m.StepsLeft = b - 1
	lt = Fn2088(m, cb, cb, cb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = lt
	fl = *(*int32)(unsafe.Add(a, uint32(d)+220))
	fm = 768
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if lu&32 != 0 {
		goto da
	}
	fn = base.B2i32(fl&2048 == 0)
db:
	if fn == 0 {
		goto dc
	}
	lv = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	lw = Fn2088(m, lv, s+8, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = lw
dc:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	if K != 0 {
		goto dd
	}
de:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	fv = *(*int32)(unsafe.Add(a, uint32(d)+416))
	fw = 16711935
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = base.I32_rotr(fv&fw, int32(8)) | base.I32_rotr(fv, int32(24))&fw
	m.StepsLeft = b - 1
	Fn7797(m, d, s+12, 4)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = lE | 2
	goto I
c7:
	lj = *(*int32)(unsafe.Add(a, uint32(d)+744))
	if lj&1|K != 0 {
		goto df
	}
dg:
	m.StepsLeft = b - 1
	Fn7785(m, d, 8539216)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
df:
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if uint32(K) <= uint32(int32(1)<<(uint(lk)%32)) {
		goto J
	}
	goto dg
dh:
	if fj&2 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn7787(m, d, 8639193)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	goto I
c8:
	lm = *(*int32)(unsafe.Add(a, uint32(d)+744))
	if lm&1|K != 0 {
		goto dh
	}
	goto c9
da:
	fn = base.B2i32(fl&fm != fm)
	goto db
dd:
	fo = K
	a4 = lh
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(lx)
	fp = 1
	ly = int32(*(*uint16)(unsafe.Add(a, uint32(a4+fp))))
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(ly)
	fq = s + fp
	m.StepsLeft = b - 1
	Fn7797(m, d, fq, 3)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(d)+220))
	fs = 768
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if lA&32 != 0 {
		goto dj
	}
	ft = base.B2i32(fr&2048 == 0)
dk:
	if ft == 0 {
		goto dl
	}
	lB = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	lC = Fn2088(m, lB, fq, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = lC
dl:
	fu = fo - 1
	if fu != 0 {
		fo = fu
		a4 = a4 + 3
		goto di
	}
	goto de
dj:
	ft = base.B2i32(fr&fs != fs)
	goto dk
bw:
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+226)))
	if lH&8 == 0 {
		goto k
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	if lI != 3 {
		goto k
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if a5 == 0 {
		goto k
	}
	fx = 256
	if uint32(fx) <= uint32(a5) {
		goto dm
	}
	cd = a5
dn:
	fy = cd & 3
	fz = 0
	if 4 <= uint32(a5) {
		goto do
	}
	fE = fz
dp:
	cf = fE
	fF = fy
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lV = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fG = lV + cf
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	lX = lW ^ -1
	*(*uint8)(unsafe.Add(a, uint32(fG))) = uint8(lX)
	fH = 1
	fI = fF - fH
	if fI != 0 {
		cf = cf + fH
		fF = fI
		goto dq
	}
k:
	lY = *(*int32)(unsafe.Add(a, uint32(e)+116))
	a7 = e + 120
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	l3 = m.G0
	L = l3 - 16
	m.G0 = L
	switch lZ {
	case 0:
		goto dr
	default:
	case 2:
		goto ds
	case 3:
		goto dt
	}
	m.StepsLeft = b - 1
	Fn7793(m, d, 8511537)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
d:
	m.G0 = L + 16
	mi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ci = mi
	goto bx
dm:
	cd = fx
	goto dn
do:
	ak = fz
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fA = lJ + ak
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	a6 = -1
	lL = lK ^ a6
	*(*uint8)(unsafe.Add(a, uint32(fA))) = uint8(lL)
	lM = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fB = lM + ak + 1
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	lO = lN ^ a6
	*(*uint8)(unsafe.Add(a, uint32(fB))) = uint8(lO)
	lP = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fC = lP + ak + 2
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	lR = lQ ^ a6
	*(*uint8)(unsafe.Add(a, uint32(fC))) = uint8(lR)
	lS = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fD = lS + ak + 3
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	lU = lT ^ a6
	*(*uint8)(unsafe.Add(a, uint32(fD))) = uint8(lU)
	ce = ak + 4
	if cd&508 != ce {
		ak = ce
		goto du
	}
	if fy == 0 {
		goto k
	}
	fE = ce
	goto dp
ds:
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+2)))
	U = 8
	fL = int32(uint32(fK) >> (uint(U) % 32))
	mb = fK<<(uint(U)%32) | fL
	*(*uint16)(unsafe.Add(a, uint32(L)+10)) = uint16(mb)
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+4)))
	fN = int32(uint32(fM) >> (uint(U) % 32))
	mc = fM<<(uint(U)%32) | fN
	*(*uint16)(unsafe.Add(a, uint32(L)+12)) = uint16(mc)
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+6)))
	fP = int32(uint32(fO) >> (uint(U) % 32))
	md = fO<<(uint(U)%32) | fP
	*(*uint16)(unsafe.Add(a, uint32(L)+14)) = uint16(md)
	fQ = 0
	me = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if base.B2i32(fL|fN|fP == fQ)|base.B2i32(me != U) == fQ {
		goto dv
	}
	m.StepsLeft = b - 1
	Fn7822(m, d, 1951551059, L+10, 6)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	goto d
dr:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+8)))
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if int32(1)<<(uint(l7)%32) <= ch {
		goto dw
	}
	fJ = 8
	l9 = ch<<(uint(fJ)%32) | int32(uint32(ch)>>(uint(fJ)%32))
	*(*uint16)(unsafe.Add(a, uint32(L)+10)) = uint16(l9)
	m.StepsLeft = b - 1
	Fn7822(m, d, 1951551059, L+10, 2)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	goto d
dt:
	if cg != 0 {
		goto dx
	}
dy:
	m.StepsLeft = b - 1
	Fn7793(m, d, 8594836)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	goto d
dz:
	m.StepsLeft = b - 1
	Fn7822(m, d, 1951551059, lY, cg)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	goto d
dx:
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+424)))
	if uint32(cg) <= uint32(l4) {
		goto dz
	}
	goto dy
dw:
	m.StepsLeft = b - 1
	Fn7793(m, d, 8517996)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	goto d
dv:
	m.StepsLeft = b - 1
	Fn7793(m, d, 8666748)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	goto d
by:
	al = e + 130
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	mj = m.G0
	E = mj - 16
	m.G0 = E
	if fR == 3 {
		goto dA
	}
	if fR&2 != 0 {
		goto dB
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(al)+8)))
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if int32(1)<<(uint(mt)%32) <= cj {
		goto dC
	}
	f1 = 8
	mv = cj<<(uint(f1)%32) | int32(uint32(cj)>>(uint(f1)%32))
	*(*uint16)(unsafe.Add(a, uint32(E)+10)) = uint16(mv)
	m.StepsLeft = b - 1
	Fn7822(m, d, 1649100612, E+10, 2)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
h:
	m.G0 = E + 16
	my = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ck = my
	goto bz
K:
	*(*uint8)(unsafe.Add(a, uint32(E)+10)) = uint8(f2)
	m.StepsLeft = b - 1
	Fn7822(m, d, 1649100612, E+10, 1)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	goto h
dA:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+424)))
	if fS != 0 {
		goto dD
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+744)))
	if mk&1 != 0 {
		ml = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
		f2 = ml
		goto K
	}
dD:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if uint32(fT) < uint32(fS) {
		f2 = fT
		goto K
	}
	m.StepsLeft = b - 1
	Fn7787(m, d, 8399219)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	goto h
dB:
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(al)+2)))
	V = 8
	fV = int32(uint32(fU) >> (uint(V) % 32))
	mn = fU<<(uint(V)%32) | fV
	*(*uint16)(unsafe.Add(a, uint32(E)+10)) = uint16(mn)
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(al)+4)))
	fX = int32(uint32(fW) >> (uint(V) % 32))
	mo = fW<<(uint(V)%32) | fX
	*(*uint16)(unsafe.Add(a, uint32(E)+12)) = uint16(mo)
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(al)+6)))
	fZ = int32(uint32(fY) >> (uint(V) % 32))
	mp = fY<<(uint(V)%32) | fZ
	*(*uint16)(unsafe.Add(a, uint32(E)+14)) = uint16(mp)
	f0 = 0
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if base.B2i32(fV|fX|fZ == f0)|base.B2i32(mq != V) == f0 {
		goto dE
	}
	m.StepsLeft = b - 1
	Fn7822(m, d, 1649100612, E+10, 6)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	goto h
dE:
	m.StepsLeft = b - 1
	Fn7787(m, d, 8666812)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	goto h
dC:
	m.StepsLeft = b - 1
	Fn7787(m, d, 8518060)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	goto h
bA:
	mz = *(*int32)(unsafe.Add(a, uint32(e)+168))
	mA = *(*int32)(unsafe.Add(a, uint32(e)+164))
	m.StepsLeft = b - 1
	Fn7827(m, d, mz, mA)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	mC = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = mC | 16384
	mD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cl = mD
	goto bB
bC:
	mE = *(*int32)(unsafe.Add(a, uint32(e)+172))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	mF = m.G0
	u = mF - 16
	m.G0 = u
	mG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+424)))
	if mG < W {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1414744424
	mI = W << 1
	*(*uint8)(unsafe.Add(a, uint32(u)+7)) = uint8(mI)
	mJ = int32(uint32(W) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(u)+6)) = uint8(mJ)
	mK = int32(uint32(W) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(u)+5)) = uint8(mK)
	mL = int32(uint32(W) >> 23)
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(mL)
	m.StepsLeft = b - 1
	Fn7797(m, d, u+4, 8)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1749635924
	cm = 0
	m.StepsLeft = b - 1
	mN = Fn2088(m, cm, cm, cm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = mN
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	f4 = 768
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if mO&32 != 0 {
		goto dG
	}
	f5 = base.B2i32(f3&2048 == 0)
dH:
	if f5 == 0 {
		goto dI
	}
	mP = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	mQ = Fn2088(m, mP, u+8, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = mQ
dI:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	if 0 < W {
		goto dJ
	}
dK:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	ge = *(*int32)(unsafe.Add(a, uint32(d)+416))
	gf = 16711935
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = base.I32_rotr(ge&gf, int32(8)) | base.I32_rotr(ge, int32(24))&gf
	m.StepsLeft = b - 1
	Fn7797(m, d, u+12, 4)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
dL:
	m.G0 = u + 16
	mX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	co = mX
	goto bD
dF:
	m.StepsLeft = b - 1
	Fn7787(m, d, 8594917)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	goto dL
dG:
	f5 = base.B2i32(f3&f4 != f4)
	goto dH
dJ:
	f6 = W
	cn = mE
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	f8 = 8
	mR = f7<<(uint(f8)%32) | int32(uint32(f7)>>(uint(f8)%32))
	*(*uint16)(unsafe.Add(a, uint32(u)+1)) = uint16(mR)
	f9 = u + 1
	m.StepsLeft = b - 1
	Fn7797(m, d, f9, 2)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gb = 768
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if mT&32 != 0 {
		goto dN
	}
	gc = base.B2i32(ga&2048 == 0)
dO:
	if gc == 0 {
		goto dP
	}
	mU = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	mV = Fn2088(m, mU, f9, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = mV
dP:
	gd = f6 - 1
	if gd != 0 {
		f6 = gd
		cn = cn + 2
		goto dM
	}
	goto dK
dN:
	gc = base.B2i32(ga&gb != gb)
	goto dO
bE:
	gg = *(*int32)(unsafe.Add(a, uint32(e)+140))
	gh = *(*int32)(unsafe.Add(a, uint32(e)+144))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	mY = m.G0
	az = mY - 16
	m.G0 = az
	if 2 <= uint32(gi) {
		goto dQ
	}
dR:
	gj = az + 7
	gk = 16711935
	*(*int32)(unsafe.Add(a, uint32(gj))) = base.I32_rotr(gg, int32(24))&gk | base.I32_rotr(gg&gk, int32(8))
	gl = 16711935
	*(*int32)(unsafe.Add(a, uint32(az+11))) = base.I32_rotr(gh, int32(24))&gl | base.I32_rotr(gh&gl, int32(8))
	*(*uint8)(unsafe.Add(a, uint32(az)+15)) = uint8(gi)
	m.StepsLeft = b - 1
	Fn7822(m, d, 1866876531, gj, 9)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	m.G0 = az + 16
	m1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cp = m1
	goto bF
dQ:
	m.StepsLeft = b - 1
	Fn7787(m, d, 8514027)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	goto dR
bG:
	m2 = *(*int32)(unsafe.Add(a, uint32(e)+176))
	gm = *(*int32)(unsafe.Add(a, uint32(e)+180))
	gn = *(*int32)(unsafe.Add(a, uint32(e)+184))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+196)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+197)))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+188))
	gq = *(*int32)(unsafe.Add(a, uint32(e)+192))
	m3 = m.G0
	q = m3 - 96
	m.G0 = q
	if uint32(gp) < 4 {
		goto dS
	}
	m.StepsLeft = b - 1
	Fn7785(m, d, 8514271)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	nB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cB = nB
	goto bH
dU:
	m.StepsLeft = b - 1
	Fn7785(m, d, 8570773)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	m.StepsLeft = b - 1
	cr = Fn7807(m, d, m2, q)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	if cr == 0 {
		goto dU
	}
	m.StepsLeft = b - 1
	m5 = Fn10596(m, cq)
	a = m.M
	b = m.StepsLeft
	aA = m5 + base.B2i32(X != 0)
	gr = cr + aA + 11
	m.StepsLeft = b - 1
	cs = Fn7781(m, d, X<<2)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	if 0 < X {
		goto dV
	}
	aB = gr
dW:
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(q)+86)) = 1279345520
	*(*uint8)(unsafe.Add(a, uint32(q)+85)) = uint8(aB)
	gy = 8
	m9 = int32(uint32(aB) >> (uint(gy) % 32))
	*(*uint8)(unsafe.Add(a, uint32(q)+84)) = uint8(m9)
	na = int32(uint32(aB) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(q)+83)) = uint8(na)
	nb = int32(uint32(aB) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(q)+82)) = uint8(nb)
	m.StepsLeft = b - 1
	Fn7797(m, d, q+82, gy)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1883455820
	cw = 0
	m.StepsLeft = b - 1
	nd = Fn2088(m, cw, cw, cw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = nd
	gz = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gA = 768
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if ne&32 != 0 {
		goto dX
	}
	gB = base.B2i32(gz&2048 == 0)
dY:
	if gB == 0 {
		goto dZ
	}
	nf = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	ng = Fn2088(m, nf, q+86, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = ng
dZ:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	a8 = cr + 1
	if a8 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn7797(m, d, q, a8)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	if a8 == 0 {
		goto l
	}
	gC = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gD = 768
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if ni&32 != 0 {
		goto d0
	}
	gE = base.B2i32(gC&2048 == 0)
d1:
	if gE == 0 {
		goto l
	}
	nj = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	nk = Fn2088(m, nj, q, a8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = nk
l:
	cx = q + 82
	gF = 16711935
	*(*int32)(unsafe.Add(a, uint32(cx))) = base.I32_rotr(gm, int32(24))&gF | base.I32_rotr(gm&gF, int32(8))
	gG = 16711935
	*(*int32)(unsafe.Add(a, uint32(q+86))) = base.I32_rotr(gn, int32(24))&gG | base.I32_rotr(gn&gG, int32(8))
	*(*uint8)(unsafe.Add(a, uint32(q)+91)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(q)+90)) = uint8(gp)
	if d == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn7797(m, d, cx, 10)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gI = 768
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if nm&32 != 0 {
		goto d2
	}
	gJ = base.B2i32(gH&2048 == 0)
d3:
	if gJ == 0 {
		goto d4
	}
	nn = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	no = Fn2088(m, nn, cx, 10)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = no
d4:
	if aA == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn7797(m, d, cq, aA)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	if aA == 0 {
		goto m
	}
	gK = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gL = 768
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if nq&32 != 0 {
		goto d5
	}
	gM = base.B2i32(gK&2048 == 0)
d6:
	if gM == 0 {
		goto m
	}
	nr = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	ns = Fn2088(m, nr, cq, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = ns
m:
	if 0 < X {
		goto d7
	}
d8:
	m.StepsLeft = b - 1
	Fn7779(m, d, cs)
	a = m.M
	b = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	if d != 0 {
		goto d9
	}
ea:
	m.G0 = q + 96
	goto dT
dV:
	ct = gq
	cu = cs
	cv = X
	gs = gr
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(ct)))
	m.StepsLeft = b - 1
	m8 = Fn10596(m, m7)
	a = m.M
	b = m.StepsLeft
	gt = 1
	gu = m8 + base.B2i32(cv != gt)
	*(*int32)(unsafe.Add(a, uint32(cu))) = gu
	gv = 4
	gw = gs + gu
	gx = cv - gt
	if gx != 0 {
		ct = ct + gv
		cu = cu + gv
		cv = gx
		gs = gw
		goto eb
	}
	aB = gw
	goto dW
dX:
	gB = base.B2i32(gz&gA != gA)
	goto dY
d0:
	gE = base.B2i32(gC&gD != gD)
	goto d1
d2:
	gJ = base.B2i32(gH&gI != gI)
	goto d3
d5:
	gM = base.B2i32(gK&gL != gL)
	goto d6
d7:
	cy = cs
	gN = X
	cz = gq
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
	Fn7797(m, d, cA, a9)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	if a9 == 0 {
		goto i
	}
	gO = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gP = 768
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if nu&32 != 0 {
		goto ed
	}
	gQ = base.B2i32(gO&2048 == 0)
ee:
	if gQ == 0 {
		goto i
	}
	nv = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	nw = Fn2088(m, nv, cA, a9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = nw
i:
	gR = 4
	gS = gN - 1
	if gS != 0 {
		cy = cy + gR
		gN = gS
		cz = cz + gR
		goto ec
	}
	goto d8
ed:
	gQ = base.B2i32(gO&gP != gP)
	goto ee
d9:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	gT = *(*int32)(unsafe.Add(a, uint32(d)+416))
	gU = 16711935
	*(*int32)(unsafe.Add(a, uint32(q)+92)) = base.I32_rotr(gT&gU, int32(8)) | base.I32_rotr(gT, int32(24))&gU
	m.StepsLeft = b - 1
	Fn7797(m, d, q+92, 4)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	goto ea
bI:
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+220)))
	gV = *(*int32)(unsafe.Add(a, uint32(e)+224))
	gW = *(*int32)(unsafe.Add(a, uint32(e)+228))
	nD = m.G0
	am = nD + -64
	m.G0 = am
	m.StepsLeft = b - 1
	cC = Fn10596(m, gV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cD = Fn10596(m, gW)
	a = m.M
	b = m.StepsLeft
	gX = cC + cD + 2
	if 65 <= uint32(gX) {
		goto ef
	}
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(nC)
	gY = cC + 1
	if gY != 0 {
		goto eg
	}
eh:
	if cD != 0 {
		goto ei
	}
ej:
	m.StepsLeft = b - 1
	Fn7822(m, d, 1933787468, am, gX)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
ek:
	m.G0 = am - -64
	nG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cE = nG
	goto bJ
ef:
	m.StepsLeft = b - 1
	Fn7787(m, d, 8691208)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	goto ek
eg:
	base.MemoryCopy(m, am|1, gV, gY)
	goto eh
ei:
	base.MemoryCopy(m, am+cC+2, gW, cD)
	goto ej
bK:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+152))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+156))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	nH = m.G0
	v = nH - 16
	m.G0 = v
	if 2 <= uint32(gZ) {
		goto el
	}
em:
	*(*uint8)(unsafe.Add(a, uint32(v)+15)) = uint8(gZ)
	*(*uint8)(unsafe.Add(a, uint32(v)+14)) = uint8(bb)
	g0 = 8
	nJ = int32(uint32(bb) >> (uint(g0) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+13)) = uint8(nJ)
	g1 = 16
	nK = int32(uint32(bb) >> (uint(g1) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(nK)
	g2 = 24
	nL = int32(uint32(bb) >> (uint(g2) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+11)) = uint8(nL)
	*(*uint8)(unsafe.Add(a, uint32(v)+10)) = uint8(ba)
	nM = int32(uint32(ba) >> (uint(g0) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+9)) = uint8(nM)
	nN = int32(uint32(ba) >> (uint(g1) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(nN)
	nO = int32(uint32(ba) >> (uint(g2) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+7)) = uint8(nO)
	m.StepsLeft = b - 1
	Fn7822(m, d, 1883789683, v+7, 9)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	m.G0 = v + 16
	nQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cF = nQ
	goto bL
el:
	m.StepsLeft = b - 1
	Fn7787(m, d, 8513989)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	goto em
q:
	oA = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if 0 < oA {
		goto en
	}
eo:
	m.StepsLeft = b - 1
	Fn7818(m, d, e, 2)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	goto a4
bM:
	m.StepsLeft = b - 1
	Fn7831(m, d, e+100)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	nS = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = nS | 512
	nT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g3 = nT
	goto bN
ep:
	hx = g5 + 1
	oz = *(*int32)(unsafe.Add(a, uint32(e)+216))
	if hx < oz {
		cG = cG + 16
		g5 = hx
		goto bO
	}
	goto q
bP:
	if nX == 8 {
		goto eq
	}
	aC = 10
er:
	cJ = N + 4
	if d != 0 {
		goto es
	}
et:
	hg = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if 0 < hg {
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
	bc = cI + aC*nY + 2
	*(*uint8)(unsafe.Add(a, uint32(n)+9)) = uint8(bc)
	g6 = 8
	n1 = int32(uint32(bc) >> (uint(g6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(n1)
	n2 = int32(uint32(bc) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(n2)
	n3 = int32(uint32(bc) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(n3)
	m.StepsLeft = b - 1
	Fn7797(m, d, n+6, g6)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1934642260
	cK = 0
	m.StepsLeft = b - 1
	n5 = Fn2088(m, cK, cK, cK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = n5
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	g8 = 768
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if n6&32 != 0 {
		goto ey
	}
	g9 = base.B2i32(g7&2048 == 0)
ez:
	if g9 == 0 {
		goto eA
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	n8 = Fn2088(m, n7, n+10, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = n8
eA:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	bd = cI + 1
	if bd != 0 {
		goto eB
	}
eC:
	m.StepsLeft = b - 1
	Fn7797(m, d, cJ, 1)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(d)+220))
	he = 768
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if oe&32 != 0 {
		goto eD
	}
	hf = base.B2i32(hd&2048 == 0)
eE:
	if hf == 0 {
		goto eF
	}
	of = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	og = Fn2088(m, of, cJ, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = og
eF:
	goto et
ey:
	g9 = base.B2i32(g7&g8 != g8)
	goto ez
eB:
	m.StepsLeft = b - 1
	Fn7797(m, d, cH, bd)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	if bd == 0 {
		goto L
	}
	ha = *(*int32)(unsafe.Add(a, uint32(d)+220))
	hb = 768
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if oa&32 != 0 {
		goto eG
	}
	hc = base.B2i32(ha&2048 == 0)
eH:
	if hc == 0 {
		goto L
	}
	ob = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	oc = Fn2088(m, ob, cH, bd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = oc
L:
	goto eC
eG:
	hc = base.B2i32(ha&hb != hb)
	goto eH
eD:
	hf = base.B2i32(hd&he != he)
	goto eE
eu:
	hh = *(*int32)(unsafe.Add(a, uint32(N)+8))
	A = hh
	hi = hg
	hj = hh
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if oh == 8 {
		goto eJ
	}
	B = 8
	om = cL<<(uint(B)%32) | int32(uint32(cL&65280)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(om)
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	on = hl<<(uint(B)%32) | int32(uint32(hl)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(on)
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(A+4))))
	oo = hm<<(uint(B)%32) | int32(uint32(hm)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+10)) = uint16(oo)
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(A+6))))
	op = hn<<(uint(B)%32) | int32(uint32(hn)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(op)
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(A+B))))
	oq = ho<<(uint(B)%32) | int32(uint32(ho)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+14)) = uint16(oq)
eK:
	if d != 0 {
		goto eL
	}
	cN = hi
	cO = hj
eM:
	ht = 10
	hu = A + ht
	if uint32(hu) < uint32(cO+cN*ht) {
		A = hu
		hi = cN
		hj = cO
		goto eI
	}
	goto ev
eJ:
	*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(cL)
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(oi)
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(A+4))))
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(oj)
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(A+6))))
	*(*uint8)(unsafe.Add(a, uint32(n)+9)) = uint8(ok)
	cM = 8
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(A+cM))))
	ol = hk<<(uint(cM)%32) | int32(uint32(hk)>>(uint(cM)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+10)) = uint16(ol)
	goto eK
eL:
	hp = n + 6
	m.StepsLeft = b - 1
	Fn7797(m, d, hp, aC)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	if aC == 0 {
		goto M
	}
	hq = *(*int32)(unsafe.Add(a, uint32(d)+220))
	hr = 768
	os = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if os&32 != 0 {
		goto eN
	}
	hs = base.B2i32(hq&2048 == 0)
eO:
	if hs == 0 {
		goto M
	}
	ot = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	ou = Fn2088(m, ot, hp, aC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = ou
M:
	ov = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ow = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cN = ow
	cO = ov
	goto eM
eN:
	hs = base.B2i32(hq&hr != hr)
	goto eO
ew:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	hv = *(*int32)(unsafe.Add(a, uint32(d)+416))
	hw = 16711935
	*(*int32)(unsafe.Add(a, uint32(n)+108)) = base.I32_rotr(hv&hw, int32(8)) | base.I32_rotr(hv, int32(24))&hw
	m.StepsLeft = b - 1
	Fn7797(m, d, n+108, 4)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	goto ex
en:
	oB = *(*int32)(unsafe.Add(a, uint32(e)+96))
	hy = 0
	cP = oB
	an = hy
	hz = hy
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
	hC = hz + 1
	oO = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if hC < oO {
		cP = aD
		an = an + 28
		hz = hC
		goto eP
	}
	goto eo
eQ:
	oC = *(*int32)(unsafe.Add(a, uint32(G+4)))
	oD = *(*int32)(unsafe.Add(a, uint32(G+20)))
	oE = *(*int32)(unsafe.Add(a, uint32(G+24)))
	oF = *(*int32)(unsafe.Add(a, uint32(G+8)))
	m.StepsLeft = b - 1
	Fn7830(m, d, cQ, oC, oD, oE, oF)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+96))
	cS = cR + an
	oH = *(*int32)(unsafe.Add(a, uint32(cS)))
	if oH != -1 {
		*(*int32)(unsafe.Add(a, uint32(cS))) = -2
		aD = cR
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = -3
	aD = cR
	goto n
eR:
	oL = *(*int32)(unsafe.Add(a, uint32(G+4)))
	oM = *(*int32)(unsafe.Add(a, uint32(G+8)))
	m.StepsLeft = b - 1
	Fn7828(m, d, oL, oM)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(e)+96))
	*(*int32)(unsafe.Add(a, uint32(hB+an))) = -3
	aD = hB
	goto n
eS:
	oI = *(*int32)(unsafe.Add(a, uint32(G+4)))
	oJ = *(*int32)(unsafe.Add(a, uint32(G+8)))
	m.StepsLeft = b - 1
	Fn7829(m, d, oI, oJ)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(e)+96))
	*(*int32)(unsafe.Add(a, uint32(hA+an))) = -2
	aD = hA
	goto n
eT:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn7708(m, 8730781, 0)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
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
	Fn7708(m, 8730781, 0)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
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
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	m.StepsLeft = b - 1
	oW = Fn7704(m, 4, f)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	cT = 1
	if oW != 0 {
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
	Y = Fn4991(m, f, 4)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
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
	hE = 0
	if hE < g {
		goto eX
	}
	hF = hE
eY:
	if hD != 0 {
		goto eZ
	}
	cW = 3
e0:
	cX = Y
	be = cU
	cY = oV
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
	pa = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	Fn7820(m, pa, Y)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pc = *(*int32)(unsafe.Add(a, uint32(c)+188))
	pd = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn7819(m, pc, pd)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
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
	Fn4930(m, Y)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	goto A
eV:
	cV = f
	goto eW
eX:
	hF = g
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
	oZ = Fn7704(m, g, cW)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	if oZ == 0 {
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
	Fn7708(m, 8730507, 0)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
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
	Fn4930(m, Y)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	O = cT
	goto b
e9:
	o6 = *(*int32)(unsafe.Add(a, uint32(cY)))
	Z = cZ
	c0 = hF
	c1 = o6
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c0 != 0 {
		goto fb
	}
	hH = 4
	cX = cX + hH
	be = be + 1
	cY = cY + hH
	goto e1
e5:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	cZ = Fn4990(m, cW*g)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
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
	o3 = *(*int32)(unsafe.Add(a, uint32(Y+bf<<2)))
	m.StepsLeft = b - 1
	Fn4930(m, o3)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	bf = bf + 1
	goto e7
fb:
	aF = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*uint8)(unsafe.Add(a, uint32(Z)+2)) = uint8(aF)
	o7 = int32(uint32(aF) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(Z)+1)) = uint8(o7)
	o8 = int32(uint32(aF) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(o8)
	if hD != 0 {
		goto fc
	}
	hG = Z + 3
fd:
	Z = hG
	c0 = c0 - 1
	c1 = c1 + 4
	goto fa
fc:
	o9 = int32(uint32(aF)>>23)&254 | int32(uint32(aF)>>30)&1 ^ -1
	*(*uint8)(unsafe.Add(a, uint32(Z)+3)) = uint8(o9)
	hG = Z + 4
	goto fd
e4:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pf = *(*int32)(unsafe.Add(a, uint32(Y+bg<<2)))
	m.StepsLeft = b - 1
	Fn4930(m, pf)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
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
	pj = Fn7704(m, 4, f)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	c2 = 1
	if pj != 0 {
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
	aa = Fn4990(m, f<<2)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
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
	hI = 0
	if hI < g {
		goto fg
	}
	hJ = hI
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
	pw = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	Fn7820(m, pw, aa)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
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
	Fn4930(m, aa)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pB = *(*int32)(unsafe.Add(a, uint32(c)+188))
	pC = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn7819(m, pB, pC)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	goto A
fe:
	c4 = f
	goto ff
fg:
	hJ = g
	goto fh
fj:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	hK = Fn4990(m, g)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	hL = aG << 2
	hM = aa + hL
	*(*int32)(unsafe.Add(a, uint32(hM))) = hK
	if hK != 0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn7708(m, 8730507, 0)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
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
	Fn4930(m, aa)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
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
	if aH == hJ {
		goto fp
	}
	pn = *(*int32)(unsafe.Add(a, uint32(hM)))
	po = *(*int32)(unsafe.Add(a, uint32(l0)))
	pp = *(*int32)(unsafe.Add(a, uint32(po+hL)))
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(pp+aH))))
	pr = *(*int32)(unsafe.Add(a, uint32(c+1232+pq<<2)))
	*(*uint8)(unsafe.Add(a, uint32(pn+aH))) = uint8(pr)
	aH = aH + 1
	goto fq
fo:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pt = *(*int32)(unsafe.Add(a, uint32(aa+bh<<2)))
	m.StepsLeft = b - 1
	Fn4930(m, pt)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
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
	py = *(*int32)(unsafe.Add(a, uint32(aa+bi<<2)))
	m.StepsLeft = b - 1
	Fn4930(m, py)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	bi = bi + 1
	goto fk
ar:
	hN = int32(pW)
	m.G0 = c
	hO = *(*int32)(unsafe.Add(a, uint32(hN+4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = c + 8
	c6 = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if base.B2i32(hQ == c6)|base.B2i32(hP == c6) == c6 {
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
	Fn10404(m, c5, hO)
	a = m.M
	b = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	pO = *(*int32)(unsafe.Add(a, uint32(c5)))
	if pO == hP {
		goto fu
	}
	c7 = 0
fv:
	goto fs
fu:
	c7 = hQ
	goto fv
ft:
	pP = *(*int32)(unsafe.Add(a, uint32(c)+2284))
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+2280))
	pR = *(*int32)(unsafe.Add(a, uint32(c)+2276))
	pS = *(*int32)(unsafe.Add(a, uint32(c)+2272))
	pT = *(*int32)(unsafe.Add(a, uint32(c)+2268))
	pU = *(*int32)(unsafe.Add(a, uint32(c)+2264))
	da = c7
	db = hO
	dc = pQ
	dd = pP
	de = pS
	df = pT
	dg = pR
	dh = pU
	goto N
}
