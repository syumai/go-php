//go:build !arm64 && !amd64

package p37

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p31"
	"unsafe"
)

func Fn1583(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d5, g5, i, d6, g6, cx, g7, g8, d7, d8, g9, g, cy, ha, hb, d9 int32
	var ea, hc, d, cz, hd, he, eb, hf, hg, ec, ed, ee, hh, hi, cA, hj int32
	var aJ, hk, hl, hm, hn, ho, cB, aK, u, v, n, w, j, ef, eg, eh int32
	var ei, hp, o, ac, z, a8, hq, ej, a9, cC, ba, hr, ek, bb, cD, bc int32
	var hs, cE, bd, cF, be, ht, el, em, H, I, aL, en, hu, bf, cG, hv int32
	var eo, ep, eq, er, cH, es, cI, ad, ae, bg, et, hw, eu, ev, af, hx int32
	var cJ, cK, cL, ew, ex, ey, cM, ez, cN, hy, aM, bh, bi, cO, hz, eA int32
	var eB, J, aN, hA, hB, hC, hD, eC, ag, bj, hE, bk, cP, bl, hF, bm int32
	var cQ, bn, hG, eD, bo, cR, bp, hH, eE, K, L, aO, eF, hI, bq, cS int32
	var hJ, eG, eH, eI, eJ, cT, eK, cU, ah, ai, br, eL, hK, eM, eN, eO int32
	var cV, hL, hM, eP, hN, hO, hP, cW, hQ, hR, c, hS, eQ, aP, p, bs int32
	var eR, cX, hT, hU, hV, hW, hX, hY, hZ, h0, bt, aj, aQ, h1, eS, h2 int32
	var h3, h4, h5, bu, h6, eT, h, e, ak, A, bv, h7, eU, bw, cY, bx int32
	var h8, eV, by, cZ, bz, h9, c0, bA, c1, bB, ia, eW, eX, N, O, aR int32
	var eY, ib, bC, c2, ic, eZ, e0, e1, e2, c3, e3, c4, al, am, bD, e4 int32
	var id, e5, e6, e7, c5, e8, e9, fa, fb, fc, ie, q, an, B, bE, ig int32
	var fd, bF, c6, bG, ih, fe, bH, c7, bI, ii, c8, bJ, c9, bK, ij, ff int32
	var fg, P, Q, aS, fh, ik, bL, da, il, fi, fj, fk, fl, db, fm, dc int32
	var ao, ap, bM, fn, im, fo, fp, aq, in, dd, de, df, fq, fr, fs, dg int32
	var ft, dh, io, aT, bN, bO, di, ip, fu, fv, R, aU, iq, ir, is, it int32
	var fw, C, ar, fx, iu, iv, iw, ix, iy, dj, as, aV, iz, fy, iA, iB int32
	var iC, iD, bP, iE, fz, dk, iF, iG, iH, dl, aW, x, y, r, D, k int32
	var fA, fB, fC, fD, iI, s, at, E, bQ, iJ, fE, bR, dm, bS, iK, fF int32
	var bT, dn, bU, iL, do, bV, dp, bW, iM, fG, fH, S, T, aX, fI, iN int32
	var bX, dq, iO, fJ, fK, fL, fM, dr, fN, ds, au, av, bY, fO, iP, fP int32
	var fQ, aw, iQ, dt, du, dv, fR, fS, fT, dw, fU, dx, iR, aY, bZ, b0 int32
	var dy, iS, fV, fW, U, aZ, iT, iU, iV, iW, fX, ax, b1, iX, b2, dz int32
	var b3, iY, b4, dA, b5, iZ, fY, b6, dB, b7, i0, fZ, V, W, a0, f0 int32
	var i1, b8, dC, i2, f1, f2, f3, f4, dD, f5, dE, ay, az, b9, f6, i3 int32
	var f7, f8, f9, dF, dG, ga, i4, a1, gb, ca, dH, i5, gc, i6, i7, aA int32
	var gd, i8, f, ge, l, aB, F, cb, i9, gf, cc, dI, cd, ja, gg, ce int32
	var dJ, cf, jb, dK, cg, dL, ch, jc, gh, gi, X, Y, a2, gj, jd, ci int32
	var dM, je, gk, gl, gm, gn, dN, gp, dO, aC, aD, cj, gq, jf, gr, gs int32
	var gt, gu, gv, gw, gx, gy, jg, t, aE, G, ck, jh, gz, cl, dP, cm int32
	var ji, gA, cn, dQ, co, jj, dR, cp, dS, cq, jk, gB, gC, Z, aa, a3 int32
	var gD, jl, cr, dT, jm, gE, gF, gG, gH, dU, gI, dV, aF, aG, cs, gJ int32
	var jn, gK, gL, aH, jo, dW, dX, dY, gM, gN, gO, dZ, gP, d0, jp, a4 int32
	var ct, cu, d1, jq, gQ, gR, ab, a5, jr, js, jt, ju, gS, a6, d2, d3 int32
	var jv, gT, jw, jx, gU, cv, aI, a7, jy, gV, jz, jA, jB, jC, cw, jD int32
	var gW, jE, jF, jG, d4, jH, jI, jJ, jK, gX, gY, jL, jM, gZ, g0, g1 int32
	var g2, g3, g4, jN int32
	_, _, _, _ = hm, hO, jF, jL
	d5 = 0
	g5 = m.G0
	i = g5 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 2147483647
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d6&-2 != 2 {
		goto ad
	}
	cx = l0 + 48
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g7 == 6 {
		goto ae
	}
	d7 = 1
	m.StepsLeft = b - 1
	d8 = Fn690(m, cx, d7)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if d8 == 0 {
		gZ = d7
		g0 = cx
		goto G
	}
	g = d8
af:
	cy = l0 - -64
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ha == 6 {
		goto ag
	}
	d9 = 2
	m.StepsLeft = b - 1
	ea = Fn690(m, cy, d9)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if ea == 0 {
		gZ = d9
		g0 = cy
		goto G
	}
	d = ea
ah:
	if d6 == 2 {
		goto x
	}
	cz = l0 + 80
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if hd == 4 {
		goto ai
	}
	eb = 3
	m.StepsLeft = b - 1
	hf = Fn697(m, cz, i+28, eb)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if hf != 0 {
		goto x
	}
	ec = eb
	ed = cz
	ee = 9
aj:
	g1 = ee
	g2 = ec
	g3 = ed
	g4 = 0
ak:
	m.StepsLeft = b - 1
	Fn673(m, g1, g2, 0, g4, g3)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
c:
	m.G0 = i + 32
	m.StepsLeft = b
	return
G:
	g1 = 9
	g2 = gZ
	g3 = g0
	g4 = 4
	goto ak
x:
	hh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if hh == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	cA = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cA
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if hk == 0 {
		goto am
	}
	if 2 <= aJ {
		goto an
	}
	if aJ < 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if jI&64 != 0 {
		goto ap
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = jJ + 1
	jK = *(*int32)(unsafe.Add(a, uint32(l1)))
	gX = jK
	gY = 262
aq:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = gY
	m.StepsLeft = b - 1
	jL = Fn4585(m, gX, 0, i+8)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto c
ad:
	m.StepsLeft = b - 1
	Fn672(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 == 0 {
		ec = d5
		ed = d5
		ee = 1
		goto aj
	}
a:
	m.StepsLeft = b
	return
ae:
	g8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	g = g8
	goto af
ag:
	hb = *(*int32)(unsafe.Add(a, uint32(cy)))
	d = hb
	goto ah
ai:
	he = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = he
	goto x
al:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8475480, 0)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	goto c
am:
	if aJ < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 6
	hl = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = hl
	m.StepsLeft = b - 1
	hm = Fn4585(m, cA, 0, i+8)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	goto c
an:
	ho = m.G0
	cB = 16
	aK = ho - cB
	m.G0 = aK
	u = g + cB
	v = d + cB
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = v + n
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch j {
	case 0:
		cW = v
		goto y
	case 1:
		goto ar
	default:
	}
	if uint32(n) < uint32(j) {
		goto m
	}
	if base.B2i32(8 < uint32(j))&base.B2i32(1024 <= uint32(n)) == 0 {
		goto as
	}
	hy = m.G0
	aM = hy - 1024
	m.G0 = aM
	if uint32(w-v) <= uint32(j-1) {
		goto z
	}
	bh = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh == 1024 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bh+aM))) = j + 1
	bh = bh + 4
	goto at
A:
	m.G0 = aK + 16
	goto c
y:
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4549(m, hQ)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	hS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aP = v
	p = eQ
	bs = cW
	eR = hS + eQ<<4
	cX = aJ
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = *(*int32)(unsafe.Add(a, _consts[1]))
	if hT != 0 {
		goto aw
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(hW) <= uint32(p) {
		goto ax
	}
	bt = eR
ay:
	aj = bs - aP
	if 2 <= uint32(aj) {
		goto az
	}
	if aP == bs {
		goto aA
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4<<2)+uint32(_consts[2])))
	bu = h5
H:
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	h6 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if h6&64 != 0 {
		goto aB
	}
	eT = 262
aC:
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = eT
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = bs + h
	switch h {
	case 0:
		C = e
		goto b
	case 1:
		goto aD
	default:
	}
	c5 = 0
	e8 = w - e
	if uint32(e8) < uint32(h) {
		C = c5
		goto b
	}
	if base.B2i32(1023 < uint32(e8))&base.B2i32(9 <= uint32(h)) == 0 {
		goto aE
	}
	io = m.G0
	aT = io - 1024
	m.G0 = aT
	if uint32(w-e) <= uint32(h-1) {
		goto B
	}
	bN = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bN == 1024 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bN+aT))) = h + 1
	bN = bN + 4
	goto aF
m:
	*(*int32)(unsafe.Add(a, uint32(aK))) = d
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if hL&64 != 0 {
		goto aH
	}
	hM = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = hM + 1
	eP = 262
aI:
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = eP
	hN = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	hO = Fn4587(m, hN, aK)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	goto A
I:
	if cV != 0 {
		cW = cV
		goto y
	}
	goto m
ar:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	bj = 0
	if base.B2i32(v&3 == bj)|base.B2i32(n == bj) == bj {
		goto aJ
	}
	K = v
	L = n
	aO = base.B2i32(n != bj)
n:
	if aO == 0 {
		goto J
	}
	eF = ag & 255
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if base.B2i32(eF == hI)|base.B2i32(uint32(L) < 4) == 0 {
		goto aK
	}
	eK = K
	cU = L
aL:
	if cU == 0 {
		goto J
	}
	ah = eK
	ai = cU
d:
	br = ah
	eL = ai
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if ag&255 == hK {
		goto aN
	}
	eM = 1
	eN = eL - eM
	if eN != 0 {
		br = br + eM
		eL = eN
		goto aM
	}
J:
	eO = 0
aO:
	cV = eO
	goto I
as:
	ef = j - 2
	eg = w - j
	eh = 1
	ei = j - eh
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(u+ei))))
	o = v
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eg) < uint32(o) {
		goto m
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	z = eg + eh - o
	a8 = 0
	if base.B2i32(o&3 == a8)|base.B2i32(z == a8) == a8 {
		goto aQ
	}
	H = o
	I = z
	aL = base.B2i32(z != a8)
o:
	if aL == 0 {
		goto K
	}
	en = ac & 255
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if base.B2i32(en == hu)|base.B2i32(uint32(I) < 4) == 0 {
		goto aR
	}
	es = H
	cI = I
aS:
	if cI == 0 {
		goto K
	}
	ad = es
	ae = cI
e:
	bg = ad
	et = ae
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if ac&255 == hw {
		goto aU
	}
	eu = 1
	ev = et - eu
	if ev != 0 {
		bg = bg + eu
		et = ev
		goto aT
	}
K:
	af = 0
aV:
	if af == 0 {
		goto m
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(af+ei))))
	if hx == hp {
		goto aW
	}
aX:
	o = af + 1
	goto aP
aQ:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if hq == ac&255 {
		goto aY
	}
	ej = 1
	a9 = z - ej
	cC = 0
	ba = o + ej
	if base.B2i32(ba&3 == cC)|base.B2i32(a9 == cC) != 0 {
		H = ba
		I = a9
		aL = base.B2i32(a9 != cC)
		goto o
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if hr == ac&255 {
		ad = ba
		ae = a9
		goto e
	}
	ek = 2
	bb = z - ek
	cD = 0
	bc = o + ek
	if base.B2i32(bc&3 == cD)|base.B2i32(bb == cD) != 0 {
		H = bc
		I = bb
		aL = base.B2i32(bb != cD)
		goto o
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if hs == ac&255 {
		ad = bc
		ae = bb
		goto e
	}
	cE = 3
	bd = z - cE
	cF = 0
	be = o + cE
	if base.B2i32(be&cE == cF)|base.B2i32(bd == cF) != 0 {
		H = be
		I = bd
		aL = base.B2i32(bd != cF)
		goto o
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if ht == ac&255 {
		ad = be
		ae = bd
		goto e
	}
	el = 4
	em = z - el
	H = o + el
	I = em
	aL = base.B2i32(em != 0)
	goto o
aY:
	ad = o
	ae = z
	goto e
aR:
	bf = H
	cG = I
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bf)))
	eo = hv ^ en*16843009
	ep = -2139062144
	if (16843008-eo|eo)&ep != ep {
		ad = bf
		ae = cG
		goto e
	}
	eq = 4
	er = bf + eq
	cH = cG - eq
	if 3 < uint32(cH) {
		bf = er
		cG = cH
		goto aZ
	}
	es = er
	cI = cH
	goto aS
aU:
	af = bg
	goto aV
aW:
	cJ = 0
	if ef == cJ {
		cN = cJ
		goto L
	}
	cK = g + 17
	cL = af + 1
	ew = ef
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if ex == ey {
		goto a1
	}
	cN = ex - ey
L:
	if cN == 0 {
		cW = af
		goto y
	}
	goto aX
a1:
	cM = 1
	ez = ew - cM
	if ez != 0 {
		cK = cK + cM
		cL = cL + cM
		ew = ez
		goto a0
	}
	cN = cJ
	goto L
a2:
	cV = eC
	goto I
M:
	m.G0 = aM + 1024
	goto a2
z:
	eC = 0
	goto M
au:
	bi = j
	cO = u
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi != 0 {
		goto a4
	}
	eB = w - j
	J = v
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eB) < uint32(J) {
		goto z
	}
	aN = 0
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == aN {
		eC = J
		goto M
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(u+aN))))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(J+aN))))
	if hA == hB {
		aN = aN + 1
		goto a6
	}
	if J == eB {
		goto z
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(J+j))))
	hD = *(*int32)(unsafe.Add(a, uint32(aM+hC<<2)))
	J = J + hD
	goto a5
a4:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	*(*int32)(unsafe.Add(a, uint32(aM+hz<<2))) = bi
	eA = 1
	bi = bi - eA
	cO = cO + eA
	goto a3
aJ:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if hE == ag&255 {
		goto a7
	}
	bk = n - 1
	cP = 0
	bl = d + 17
	if base.B2i32(bl&3 == cP)|base.B2i32(bk == cP) != 0 {
		K = bl
		L = bk
		aO = base.B2i32(bk != cP)
		goto n
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if hF == ag&255 {
		ah = bl
		ai = bk
		goto d
	}
	bm = n - 2
	cQ = 0
	bn = d + 18
	if base.B2i32(bn&3 == cQ)|base.B2i32(bm == cQ) != 0 {
		K = bn
		L = bm
		aO = base.B2i32(bm != cQ)
		goto n
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if hG == ag&255 {
		ah = bn
		ai = bm
		goto d
	}
	eD = 3
	bo = n - eD
	cR = 0
	bp = d + 19
	if base.B2i32(bp&eD == cR)|base.B2i32(bo == cR) != 0 {
		K = bp
		L = bo
		aO = base.B2i32(bo != cR)
		goto n
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if hH == ag&255 {
		ah = bp
		ai = bo
		goto d
	}
	eE = n - 4
	K = d + 20
	L = eE
	aO = base.B2i32(eE != 0)
	goto n
a7:
	ah = v
	ai = n
	goto d
aK:
	bq = K
	cS = L
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	eG = hJ ^ eF*16843009
	eH = -2139062144
	if (16843008-eG|eG)&eH != eH {
		ah = bq
		ai = cS
		goto d
	}
	eI = 4
	eJ = bq + eI
	cT = cS - eI
	if 3 < uint32(cT) {
		bq = eJ
		cS = cT
		goto a8
	}
	eK = eJ
	cU = cT
	goto aL
aN:
	eO = br
	goto aO
aH:
	eP = 6
	goto aI
a9:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(iu) <= uint32(ar) {
		goto ba
	}
	dj = fx
bb:
	as = w - e
	if 2 <= uint32(as) {
		goto bc
	}
	if e == w {
		goto bd
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	iD = *(*int32)(unsafe.Add(a, uint32(iC<<2)+uint32(_consts[2])))
	bP = iD
N:
	*(*int32)(unsafe.Add(a, uint32(dj))) = bP
	iE = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if iE&64 != 0 {
		goto be
	}
	fz = 262
bf:
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = fz
	dk = p + 2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dk
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	iF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dk
	iG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iG + (dk - iF)
	goto A
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	hV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hV + (p - hU)
	goto A
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	hX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	hY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hY + (p - hX)
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = h0 + p<<4
	goto ay
az:
	m.StepsLeft = b - 1
	aQ = Fn5017(m, aj, 1, 24)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 94489280513
	eS = aQ + 16
	if aj != 0 {
		goto bg
	}
bh:
	h2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+eS))) = uint8(h2)
	bu = aQ
	goto H
bg:
	base.MemoryCopy(m, eS, aP, aj)
	goto bh
aA:
	h3 = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = h3
	goto H
aB:
	eT = 6
	goto aC
b:
	ar = p + 1
	fx = bt + 16
	if C != 0 {
		goto bi
	}
bj:
	goto a9
aD:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	A = w - e
	bv = 0
	if base.B2i32(e&3 == bv)|base.B2i32(A == bv) == bv {
		goto bk
	}
	N = e
	O = A
	aR = base.B2i32(A != bv)
p:
	if aR == 0 {
		goto O
	}
	eY = ak & 255
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(eY == ib)|base.B2i32(uint32(O) < 4) == 0 {
		goto bl
	}
	e3 = N
	c4 = O
bm:
	if c4 == 0 {
		goto O
	}
	al = e3
	am = c4
f:
	bD = al
	e4 = am
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if ak&255 == id {
		goto bo
	}
	e5 = 1
	e6 = e4 - e5
	if e6 != 0 {
		bD = bD + e5
		e4 = e6
		goto bn
	}
O:
	e7 = 0
bp:
	C = e7
	goto b
bk:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h7 == ak&255 {
		goto bq
	}
	eU = 1
	bw = A - eU
	cY = 0
	bx = e + eU
	if base.B2i32(bx&3 == cY)|base.B2i32(bw == cY) != 0 {
		N = bx
		O = bw
		aR = base.B2i32(bw != cY)
		goto p
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if h8 == ak&255 {
		al = bx
		am = bw
		goto f
	}
	eV = 2
	by = A - eV
	cZ = 0
	bz = e + eV
	if base.B2i32(bz&3 == cZ)|base.B2i32(by == cZ) != 0 {
		N = bz
		O = by
		aR = base.B2i32(by != cZ)
		goto p
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if h9 == ak&255 {
		al = bz
		am = by
		goto f
	}
	c0 = 3
	bA = A - c0
	c1 = 0
	bB = e + c0
	if base.B2i32(bB&c0 == c1)|base.B2i32(bA == c1) != 0 {
		N = bB
		O = bA
		aR = base.B2i32(bA != c1)
		goto p
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if ia == ak&255 {
		al = bB
		am = bA
		goto f
	}
	eW = 4
	eX = A - eW
	N = e + eW
	O = eX
	aR = base.B2i32(eX != 0)
	goto p
bq:
	al = e
	am = A
	goto f
bl:
	bC = N
	c2 = O
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bC)))
	eZ = ic ^ eY*16843009
	e0 = -2139062144
	if (16843008-eZ|eZ)&e0 != e0 {
		al = bC
		am = c2
		goto f
	}
	e1 = 4
	e2 = bC + e1
	c3 = c2 - e1
	if 3 < uint32(c3) {
		bC = e2
		c2 = c3
		goto br
	}
	e3 = e2
	c4 = c3
	goto bm
bo:
	e7 = bD
	goto bp
aE:
	e9 = h - 2
	fa = w - h
	fb = 1
	fc = h - fb
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(u+fc))))
	q = e
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fa) < uint32(q) {
		C = c5
		goto b
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	B = fa + fb - q
	bE = 0
	if base.B2i32(q&3 == bE)|base.B2i32(B == bE) == bE {
		goto bt
	}
	P = q
	Q = B
	aS = base.B2i32(B != bE)
q:
	if aS == 0 {
		goto P
	}
	fh = an & 255
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if base.B2i32(fh == ik)|base.B2i32(uint32(Q) < 4) == 0 {
		goto bu
	}
	fm = P
	dc = Q
bv:
	if dc == 0 {
		goto P
	}
	ao = fm
	ap = dc
g:
	bM = ao
	fn = ap
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if an&255 == im {
		goto bx
	}
	fo = 1
	fp = fn - fo
	if fp != 0 {
		bM = bM + fo
		fn = fp
		goto bw
	}
P:
	aq = 0
by:
	if aq == 0 {
		C = c5
		goto b
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(aq+fc))))
	if ie != in {
		goto Q
	}
	dd = 0
	if e9 == dd {
		dh = dd
		goto R
	}
	de = g + 17
	df = aq + 1
	fq = e9
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if fr == fs {
		goto bA
	}
	dh = fr - fs
R:
	if dh != 0 {
		goto Q
	}
	C = aq
	goto b
bt:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ig == an&255 {
		goto bB
	}
	fd = 1
	bF = B - fd
	c6 = 0
	bG = q + fd
	if base.B2i32(bG&3 == c6)|base.B2i32(bF == c6) != 0 {
		P = bG
		Q = bF
		aS = base.B2i32(bF != c6)
		goto q
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if ih == an&255 {
		ao = bG
		ap = bF
		goto g
	}
	fe = 2
	bH = B - fe
	c7 = 0
	bI = q + fe
	if base.B2i32(bI&3 == c7)|base.B2i32(bH == c7) != 0 {
		P = bI
		Q = bH
		aS = base.B2i32(bH != c7)
		goto q
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if ii == an&255 {
		ao = bI
		ap = bH
		goto g
	}
	c8 = 3
	bJ = B - c8
	c9 = 0
	bK = q + c8
	if base.B2i32(bK&c8 == c9)|base.B2i32(bJ == c9) != 0 {
		P = bK
		Q = bJ
		aS = base.B2i32(bJ != c9)
		goto q
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if ij == an&255 {
		ao = bK
		ap = bJ
		goto g
	}
	ff = 4
	fg = B - ff
	P = q + ff
	Q = fg
	aS = base.B2i32(fg != 0)
	goto q
bB:
	ao = q
	ap = B
	goto g
bu:
	bL = P
	da = Q
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = *(*int32)(unsafe.Add(a, uint32(bL)))
	fi = il ^ fh*16843009
	fj = -2139062144
	if (16843008-fi|fi)&fj != fj {
		ao = bL
		ap = da
		goto g
	}
	fk = 4
	fl = bL + fk
	db = da - fk
	if 3 < uint32(db) {
		bL = fl
		da = db
		goto bC
	}
	fm = fl
	dc = db
	goto bv
bx:
	aq = bM
	goto by
Q:
	q = aq + 1
	goto bs
bA:
	dg = 1
	ft = fq - dg
	if ft != 0 {
		de = de + dg
		df = df + dg
		fq = ft
		goto bz
	}
	dh = dd
	goto R
bD:
	C = fw
	goto b
S:
	m.G0 = aT + 1024
	goto bD
B:
	fw = 0
	goto S
aG:
	bO = h
	di = u
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bO != 0 {
		goto bF
	}
	fv = w - h
	R = e
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fv) < uint32(R) {
		goto B
	}
	aU = 0
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == aU {
		fw = R
		goto S
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(u+aU))))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(R+aU))))
	if iq == ir {
		aU = aU + 1
		goto bH
	}
	if R == fv {
		goto B
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(R+h))))
	it = *(*int32)(unsafe.Add(a, uint32(aT+is<<2)))
	R = R + it
	goto bG
bF:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	*(*int32)(unsafe.Add(a, uint32(aT+ip<<2))) = bO
	fu = 1
	bO = bO - fu
	di = di + fu
	goto bE
bi:
	if 2 < cX {
		aP = e
		p = ar
		bs = C
		eR = fx
		cX = cX - 1
		goto av
	}
	goto bj
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ar
	iv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ar
	iw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iw + (ar - iv)
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dj = iy + ar<<4
	goto bb
bc:
	m.StepsLeft = b - 1
	aV = Fn5017(m, as, 1, 24)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aV))) = 94489280513
	fy = aV + 16
	if as != 0 {
		goto bI
	}
bJ:
	iA = 0
	*(*uint8)(unsafe.Add(a, uint32(as+fy))) = uint8(iA)
	bP = aV
	goto N
bI:
	base.MemoryCopy(m, fy, e, as)
	goto bJ
bd:
	iB = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = iB
	goto N
be:
	fz = 6
	goto bf
ao:
	iH = m.G0
	dl = 16
	aW = iH - dl
	m.G0 = aW
	x = g + dl
	y = d + dl
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = y + r
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch k {
	case 0:
		dG = y
		goto C
	case 1:
		goto bK
	default:
	}
	if uint32(r) < uint32(k) {
		goto h
	}
	if base.B2i32(8 < uint32(k))&base.B2i32(1024 <= uint32(r)) == 0 {
		goto bL
	}
	iR = m.G0
	aY = iR - 1024
	m.G0 = aY
	if uint32(D-y) <= uint32(k-1) {
		goto D
	}
	bZ = 0
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bZ == 1024 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bZ+aY))) = k + 1
	bZ = bZ + 4
	goto bM
h:
	m.G0 = aW + 16
	goto c
C:
	m.StepsLeft = b - 1
	ga = Fn5002(m)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = y
	a1 = 1
	gb = dG
	ca = ga
	dH = 64
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = *(*int32)(unsafe.Add(a, _consts[1]))
	if i5 != 0 {
		d4 = ca
		goto E
	}
	if uint32(dH) <= uint32(a1) {
		goto bP
	}
	aA = ca
	gd = dH
bQ:
	i8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f = gb + i8
	*(*int32)(unsafe.Add(a, uint32(aA+a1<<2))) = f
	ge = a1 + 1
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch l {
	case 0:
		a6 = f
		goto r
	case 1:
		goto bR
	default:
	}
	gu = D - f
	if uint32(gu) < uint32(l) {
		goto s
	}
	if base.B2i32(1023 < uint32(gu))&base.B2i32(9 <= uint32(l)) == 0 {
		goto bS
	}
	jp = m.G0
	a4 = jp - 1024
	m.G0 = a4
	if uint32(D-f) <= uint32(l-1) {
		goto F
	}
	ct = 0
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ct == 1024 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ct+a4))) = l + 1
	ct = ct + 4
	goto bT
T:
	if dF == 0 {
		goto h
	}
	dG = dF
	goto C
bK:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	b1 = 0
	if base.B2i32(y&3 == b1)|base.B2i32(r == b1) == b1 {
		goto bV
	}
	V = y
	W = r
	a0 = base.B2i32(r != b1)
t:
	if a0 == 0 {
		goto U
	}
	f0 = ax & 255
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if base.B2i32(f0 == i1)|base.B2i32(uint32(W) < 4) == 0 {
		goto bW
	}
	f5 = V
	dE = W
bX:
	if dE == 0 {
		goto U
	}
	ay = f5
	az = dE
i:
	b9 = ay
	f6 = az
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if ax&255 == i3 {
		goto bZ
	}
	f7 = 1
	f8 = f6 - f7
	if f8 != 0 {
		b9 = b9 + f7
		f6 = f8
		goto bY
	}
U:
	f9 = 0
b0:
	dF = f9
	goto T
bL:
	fA = k - 2
	fB = D - k
	fC = 1
	fD = k - fC
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(x+fD))))
	s = y
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fB) < uint32(s) {
		goto h
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	E = fB + fC - s
	bQ = 0
	if base.B2i32(s&3 == bQ)|base.B2i32(E == bQ) == bQ {
		goto b2
	}
	S = s
	T = E
	aX = base.B2i32(E != bQ)
u:
	if aX == 0 {
		goto V
	}
	fI = at & 255
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if base.B2i32(fI == iN)|base.B2i32(uint32(T) < 4) == 0 {
		goto b3
	}
	fN = S
	ds = T
b4:
	if ds == 0 {
		goto V
	}
	au = fN
	av = ds
j:
	bY = au
	fO = av
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if at&255 == iP {
		goto b6
	}
	fP = 1
	fQ = fO - fP
	if fQ != 0 {
		bY = bY + fP
		fO = fQ
		goto b5
	}
V:
	aw = 0
b7:
	if aw == 0 {
		goto h
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(aw+fD))))
	if iQ == iI {
		goto b8
	}
b9:
	s = aw + 1
	goto b1
b2:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if iJ == at&255 {
		goto ca
	}
	fE = 1
	bR = E - fE
	dm = 0
	bS = s + fE
	if base.B2i32(bS&3 == dm)|base.B2i32(bR == dm) != 0 {
		S = bS
		T = bR
		aX = base.B2i32(bR != dm)
		goto u
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if iK == at&255 {
		au = bS
		av = bR
		goto j
	}
	fF = 2
	bT = E - fF
	dn = 0
	bU = s + fF
	if base.B2i32(bU&3 == dn)|base.B2i32(bT == dn) != 0 {
		S = bU
		T = bT
		aX = base.B2i32(bT != dn)
		goto u
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if iL == at&255 {
		au = bU
		av = bT
		goto j
	}
	do = 3
	bV = E - do
	dp = 0
	bW = s + do
	if base.B2i32(bW&do == dp)|base.B2i32(bV == dp) != 0 {
		S = bW
		T = bV
		aX = base.B2i32(bV != dp)
		goto u
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if iM == at&255 {
		au = bW
		av = bV
		goto j
	}
	fG = 4
	fH = E - fG
	S = s + fG
	T = fH
	aX = base.B2i32(fH != 0)
	goto u
ca:
	au = s
	av = E
	goto j
b3:
	bX = S
	dq = T
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bX)))
	fJ = iO ^ fI*16843009
	fK = -2139062144
	if (16843008-fJ|fJ)&fK != fK {
		au = bX
		av = dq
		goto j
	}
	fL = 4
	fM = bX + fL
	dr = dq - fL
	if 3 < uint32(dr) {
		bX = fM
		dq = dr
		goto cb
	}
	fN = fM
	ds = dr
	goto b4
b6:
	aw = bY
	goto b7
b8:
	dt = 0
	if fA == dt {
		dx = dt
		goto W
	}
	du = g + 17
	dv = aw + 1
	fR = fA
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if fS == fT {
		goto cd
	}
	dx = fS - fT
W:
	if dx == 0 {
		dG = aw
		goto C
	}
	goto b9
cd:
	dw = 1
	fU = fR - dw
	if fU != 0 {
		du = du + dw
		dv = dv + dw
		fR = fU
		goto cc
	}
	dx = dt
	goto W
ce:
	dF = fX
	goto T
X:
	m.G0 = aY + 1024
	goto ce
D:
	fX = 0
	goto X
bN:
	b0 = k
	dy = x
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b0 != 0 {
		goto cg
	}
	fW = D - k
	U = y
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fW) < uint32(U) {
		goto D
	}
	aZ = 0
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == aZ {
		fX = U
		goto X
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(x+aZ))))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(U+aZ))))
	if iT == iU {
		aZ = aZ + 1
		goto ci
	}
	if U == fW {
		goto D
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(U+k))))
	iW = *(*int32)(unsafe.Add(a, uint32(aY+iV<<2)))
	U = U + iW
	goto ch
cg:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	*(*int32)(unsafe.Add(a, uint32(aY+iS<<2))) = b0
	fV = 1
	b0 = b0 - fV
	dy = dy + fV
	goto cf
bV:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if iX == ax&255 {
		goto cj
	}
	b2 = r - 1
	dz = 0
	b3 = d + 17
	if base.B2i32(b3&3 == dz)|base.B2i32(b2 == dz) != 0 {
		V = b3
		W = b2
		a0 = base.B2i32(b2 != dz)
		goto t
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if iY == ax&255 {
		ay = b3
		az = b2
		goto i
	}
	b4 = r - 2
	dA = 0
	b5 = d + 18
	if base.B2i32(b5&3 == dA)|base.B2i32(b4 == dA) != 0 {
		V = b5
		W = b4
		a0 = base.B2i32(b4 != dA)
		goto t
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if iZ == ax&255 {
		ay = b5
		az = b4
		goto i
	}
	fY = 3
	b6 = r - fY
	dB = 0
	b7 = d + 19
	if base.B2i32(b7&fY == dB)|base.B2i32(b6 == dB) != 0 {
		V = b7
		W = b6
		a0 = base.B2i32(b6 != dB)
		goto t
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if i0 == ax&255 {
		ay = b7
		az = b6
		goto i
	}
	fZ = r - 4
	V = d + 20
	W = fZ
	a0 = base.B2i32(fZ != 0)
	goto t
cj:
	ay = y
	az = r
	goto i
bW:
	b8 = V
	dC = W
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b8)))
	f1 = i2 ^ f0*16843009
	f2 = -2139062144
	if (16843008-f1|f1)&f2 != f2 {
		ay = b8
		az = dC
		goto i
	}
	f3 = 4
	f4 = b8 + f3
	dD = dC - f3
	if 3 < uint32(dD) {
		b8 = f4
		dC = dD
		goto ck
	}
	f5 = f4
	dE = dD
	goto bX
bZ:
	f9 = b9
	goto b0
E:
	m.StepsLeft = b - 1
	Fn4966(m, d4)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	goto h
cl:
	d2 = aA
	d3 = 0
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ+ge <= d3 {
		d4 = aA
		goto E
	}
	jv = *(*int32)(unsafe.Add(a, _consts[1]))
	if jv != 0 {
		d4 = aA
		goto E
	}
	gT = d2 + 4
	jw = *(*int32)(unsafe.Add(a, uint32(gT)))
	jx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gU = jw - jx
	cv = *(*int32)(unsafe.Add(a, uint32(d2)))
	aI = gU - cv
	if 2 <= uint32(aI) {
		goto cn
	}
	if gU == cv {
		goto co
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	jC = *(*int32)(unsafe.Add(a, uint32(jB<<2)+uint32(_consts[2])))
	cw = jC
Y:
	*(*int32)(unsafe.Add(a, uint32(aW))) = cw
	jD = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if jD&64 != 0 {
		goto cp
	}
	gW = 262
cq:
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = gW
	jE = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	jF = Fn4587(m, jE, aW)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	d2 = gT
	d3 = d3 + 1
	goto cm
bP:
	gc = a1 - -64
	m.StepsLeft = b - 1
	i6 = Fn5015(m, ca, gc<<2)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	aA = i6
	gd = gc
	goto bQ
s:
	goto cl
r:
	if a6 != 0 {
		a1 = ge
		gb = a6
		ca = aA
		dH = gd
		goto bO
	}
	goto s
bR:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	F = D - f
	cb = 0
	if base.B2i32(f&3 == cb)|base.B2i32(F == cb) == cb {
		goto cr
	}
	X = f
	Y = F
	a2 = base.B2i32(F != cb)
v:
	if a2 == 0 {
		goto Z
	}
	gj = aB & 255
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if base.B2i32(gj == jd)|base.B2i32(uint32(Y) < 4) == 0 {
		goto cs
	}
	gp = X
	dO = Y
ct:
	if dO == 0 {
		goto Z
	}
	aC = gp
	aD = dO
k:
	cj = aC
	gq = aD
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if aB&255 == jf {
		goto cv
	}
	gr = 1
	gs = gq - gr
	if gs != 0 {
		cj = cj + gr
		gq = gs
		goto cu
	}
Z:
	gt = 0
cw:
	a6 = gt
	goto r
cr:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i9 == aB&255 {
		goto cx
	}
	gf = 1
	cc = F - gf
	dI = 0
	cd = f + gf
	if base.B2i32(cd&3 == dI)|base.B2i32(cc == dI) != 0 {
		X = cd
		Y = cc
		a2 = base.B2i32(cc != dI)
		goto v
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if ja == aB&255 {
		aC = cd
		aD = cc
		goto k
	}
	gg = 2
	ce = F - gg
	dJ = 0
	cf = f + gg
	if base.B2i32(cf&3 == dJ)|base.B2i32(ce == dJ) != 0 {
		X = cf
		Y = ce
		a2 = base.B2i32(ce != dJ)
		goto v
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if jb == aB&255 {
		aC = cf
		aD = ce
		goto k
	}
	dK = 3
	cg = F - dK
	dL = 0
	ch = f + dK
	if base.B2i32(ch&dK == dL)|base.B2i32(cg == dL) != 0 {
		X = ch
		Y = cg
		a2 = base.B2i32(cg != dL)
		goto v
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if jc == aB&255 {
		aC = ch
		aD = cg
		goto k
	}
	gh = 4
	gi = F - gh
	X = f + gh
	Y = gi
	a2 = base.B2i32(gi != 0)
	goto v
cx:
	aC = f
	aD = F
	goto k
cs:
	ci = X
	dM = Y
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = *(*int32)(unsafe.Add(a, uint32(ci)))
	gk = je ^ gj*16843009
	gl = -2139062144
	if (16843008-gk|gk)&gl != gl {
		aC = ci
		aD = dM
		goto k
	}
	gm = 4
	gn = ci + gm
	dN = dM - gm
	if 3 < uint32(dN) {
		ci = gn
		dM = dN
		goto cy
	}
	gp = gn
	dO = dN
	goto ct
cv:
	gt = cj
	goto cw
bS:
	gv = l - 2
	gw = D - l
	gx = 1
	gy = l - gx
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(x+gy))))
	t = f
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(gw) < uint32(t) {
		goto s
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	G = gw + gx - t
	ck = 0
	if base.B2i32(t&3 == ck)|base.B2i32(G == ck) == ck {
		goto cA
	}
	Z = t
	aa = G
	a3 = base.B2i32(G != ck)
w:
	if a3 == 0 {
		goto aa
	}
	gD = aE & 255
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if base.B2i32(gD == jl)|base.B2i32(uint32(aa) < 4) == 0 {
		goto cB
	}
	gI = Z
	dV = aa
cC:
	if dV == 0 {
		goto aa
	}
	aF = gI
	aG = dV
l:
	cs = aF
	gJ = aG
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if aE&255 == jn {
		goto cE
	}
	gK = 1
	gL = gJ - gK
	if gL != 0 {
		cs = cs + gK
		gJ = gL
		goto cD
	}
aa:
	aH = 0
cF:
	if aH == 0 {
		goto s
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(aH+gy))))
	if jo == jg {
		goto cG
	}
cH:
	t = aH + 1
	goto cz
cA:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if jh == aE&255 {
		goto cI
	}
	gz = 1
	cl = G - gz
	dP = 0
	cm = t + gz
	if base.B2i32(cm&3 == dP)|base.B2i32(cl == dP) != 0 {
		Z = cm
		aa = cl
		a3 = base.B2i32(cl != dP)
		goto w
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if ji == aE&255 {
		aF = cm
		aG = cl
		goto l
	}
	gA = 2
	cn = G - gA
	dQ = 0
	co = t + gA
	if base.B2i32(co&3 == dQ)|base.B2i32(cn == dQ) != 0 {
		Z = co
		aa = cn
		a3 = base.B2i32(cn != dQ)
		goto w
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if jj == aE&255 {
		aF = co
		aG = cn
		goto l
	}
	dR = 3
	cp = G - dR
	dS = 0
	cq = t + dR
	if base.B2i32(cq&dR == dS)|base.B2i32(cp == dS) != 0 {
		Z = cq
		aa = cp
		a3 = base.B2i32(cp != dS)
		goto w
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if jk == aE&255 {
		aF = cq
		aG = cp
		goto l
	}
	gB = 4
	gC = G - gB
	Z = t + gB
	aa = gC
	a3 = base.B2i32(gC != 0)
	goto w
cI:
	aF = t
	aG = G
	goto l
cB:
	cr = Z
	dT = aa
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cr)))
	gE = jm ^ gD*16843009
	gF = -2139062144
	if (16843008-gE|gE)&gF != gF {
		aF = cr
		aG = dT
		goto l
	}
	gG = 4
	gH = cr + gG
	dU = dT - gG
	if 3 < uint32(dU) {
		cr = gH
		dT = dU
		goto cJ
	}
	gI = gH
	dV = dU
	goto cC
cE:
	aH = cs
	goto cF
cG:
	dW = 0
	if gv == dW {
		d0 = dW
		goto ab
	}
	dX = g + 17
	dY = aH + 1
	gM = gv
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if gN == gO {
		goto cL
	}
	d0 = gN - gO
ab:
	if d0 == 0 {
		a6 = aH
		goto r
	}
	goto cH
cL:
	dZ = 1
	gP = gM - dZ
	if gP != 0 {
		dX = dX + dZ
		dY = dY + dZ
		gM = gP
		goto cK
	}
	d0 = dW
	goto ab
cM:
	a6 = gS
	goto r
ac:
	m.G0 = a4 + 1024
	goto cM
F:
	gS = 0
	goto ac
bU:
	cu = l
	d1 = x
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cu != 0 {
		goto cO
	}
	gR = D - l
	ab = f
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(gR) < uint32(ab) {
		goto F
	}
	a5 = 0
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == a5 {
		gS = ab
		goto ac
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(x+a5))))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(ab+a5))))
	if jr == js {
		a5 = a5 + 1
		goto cQ
	}
	if ab == gR {
		goto F
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(ab+l))))
	ju = *(*int32)(unsafe.Add(a, uint32(a4+jt<<2)))
	ab = ab + ju
	goto cP
cO:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	*(*int32)(unsafe.Add(a, uint32(a4+jq<<2))) = cu
	gQ = 1
	cu = cu - gQ
	d1 = d1 + gQ
	goto cN
cn:
	m.StepsLeft = b - 1
	a7 = Fn5017(m, aI, 1, 24)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a7))) = 94489280513
	gV = a7 + 16
	if aI != 0 {
		goto cR
	}
cS:
	jz = 0
	*(*uint8)(unsafe.Add(a, uint32(gV+aI))) = uint8(jz)
	cw = a7
	goto Y
cR:
	base.MemoryCopy(m, gV, cv, aI)
	goto cS
co:
	jA = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = jA
	goto Y
cp:
	gW = 6
	goto cq
ap:
	gX = cA
	gY = 6
	goto aq
}
func Fn1635(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bL, c, av, bM, bN, bO, bP, bQ, bR, i, aw, T, ax, ay, bS int32
	var bT, bU, az, aA, U, aB, aC, aD, bV, bW, d, V, aE, bX, aF, bY int32
	var e, F, aG, aH, bZ, b0, b1, b2, ae, b3, b4, aI, aJ, b5, af, b6 int32
	var b7, aK, b8, b9, ca, aL, cb, cc, cd, aM, ce, cf, cg, aN, ch, ci int32
	var cj, aO, ck, s, aP, G, cl, cm, cn, aQ, y, ag, H, j, k, co int32
	var cp, I, aR, cq, l, aS, cr, aT, cs, aU, aV, aW, aX, ct, aY, aZ int32
	var J, K, L, ah, cu, cv, cw, cx, a0, W, ai, t, f, g, cy, cz int32
	var cA, a1, z, a2, a3, cB, u, cC, v, cD, cE, a4, a5, cF, a6, a7 int32
	var a8, a9, cG, ba, bb, cH, A, N, O, cI, cJ, cK, cL, bc, bd, be int32
	var bf, cM, n, o, P, X, Y, aj, p, w, cN, Q, cO, cP, bg, cQ int32
	var bh, cR, bi, bj, cS, bk, bl, x, cT, Z, cU, cV, bm, cW, B, ak int32
	var aa, al, bn, am, cX, an, cY, cZ, bo, c0, ab, bp, bq, br, ao, ap int32
	var c1, c2, c3, bs, c4, bt, bu, bv, c5, R, ac, c6, c7, bw, c8, aq int32
	var bx, ar, ad, c9, da, db, by, dc, bz, bA, bB, dd, h, q, de, df int32
	var dg, S, dh, di, C, dj, bC, bD, bE, bF, dk, dl, as, at, dm, bG int32
	var dn, do, au, bH, dp, dq, D, E, bI, dr, ds, dt, du, bJ, dv, bK int32
	var dw, dx int32
	_, _, _, _ = cI, cY, c2, da
	r = 0
	bL = m.G0
	c = bL - 320
	m.G0 = c
	av = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if av == r {
		goto r
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bO&64 == 0 {
		goto s
	}
t:
	if av == 1 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 0
	aP = 4
	m.StepsLeft = b - 1
	G = Fn5022(m, int32(uint32(s+aP)>>2), aP)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(256))
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aQ = r
	y = r
	ag = cm
	H = cn
	j = 131072
	k = r
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != 0 {
		goto w
	}
	if y == 0 {
		goto x
	}
	ah = 0
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	Fn4539(m, c+276, cu, ah, ah)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	a0 = ah
	W = 0
	ai = cw
	t = cx
	f = j
	g = k
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 0 {
		goto z
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if cy&4 != 0 {
		goto A
	}
	cz = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a1 = cA
	z = cz
	a2 = W
	a3 = t + 24
B:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if cB == 0 {
		n = f
		o = g
		goto d
	}
	if z == 0 {
		goto C
	}
	cH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if uint32(s) < uint32(cH) {
		n = f
		o = g
		goto d
	}
	A = z
	N = f
	O = g
D:
	m.StepsLeft = b - 1
	cI = Fn4571(m, c+276, A, t)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if z != 0 {
		n = N
		o = O
		goto d
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cK&64 != 0 {
		n = N
		o = O
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(A)))
	bc = cL - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		n = N
		o = O
		goto d
	}
	bd = A
	be = N
	bf = O
E:
	m.StepsLeft = b - 1
	Fn4966(m, bd)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	n = be
	o = bf
d:
	a0 = z
	W = a2
	ai = ai - 1
	t = a3
	f = n
	g = o
	goto y
b:
	m.G0 = c + 320
	m.StepsLeft = b
	return
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bM&64 == 0 {
		bN = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = bN + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto b
s:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bP + 1
	goto t
c:
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bJ&64 != 0 {
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l2)))
	bK = dv - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bK
	if bK == 0 {
		goto F
	}
	if bJ&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4665(m, l2)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto b
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	i = bR
	aw = bQ + 1
	T = r
	ax = r
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = aw - 1
	if ay == 0 {
		goto c
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if bS&4 != 0 {
		goto H
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	az = bU
	aA = T
	U = bT
	aB = i + 24
I:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aC == 0 {
		i = aB
		aw = ay
		T = aA
		ax = U
		goto G
	}
	if U != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	aD = Fn4701(m, az)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	d = aD
	V = aD
	aE = bW
K:
	if aE&255 == 6 {
		goto L
	}
	m.StepsLeft = b - 1
	aF = Fn4707(m, i)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	e = aF
	F = aF
M:
	aG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	switch aG {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aJ = 16
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	af = Fn1637(m, l1, V+aJ, aG, F+aJ, b5, c)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if af == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	b7 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if b7&64 != 0 {
		goto P
	}
	aK = 262
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK
g:
	if d == 0 {
		goto h
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b9&64 != 0 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = ca - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
h:
	if e == 0 {
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cc&64 != 0 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = cd - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
H:
	az = T
	aA = T + 1
	U = ax
	aB = i + 16
	goto I
J:
	d = 0
	V = U
	aE = aC
	goto K
a:
	m.StepsLeft = b
	return
L:
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	e = 0
	F = bX
	goto M
k:
	if d == 0 {
		goto i
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cf&64 != 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = cg - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
i:
	if e == 0 {
		goto b
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ci&64 != 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = cj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
R:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto g
O:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(V)+16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	ae = Fn1636(m, l1, b1, F+16, b2, 1, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if ae == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if b4&64 != 0 {
		goto S
	}
	aI = 262
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	goto g
N:
	aH = 0
	m.StepsLeft = b - 1
	Fn18325(m, aH, 2, 8625511, aH)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if b0&64 == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto g
S:
	aI = 6
	goto T
P:
	aK = 6
	goto Q
w:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if co&4 != 0 {
		goto U
	}
	cp = *(*int32)(unsafe.Add(a, uint32(H)+20))
	I = cp
	aR = H + 24
V:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if cq == 0 {
		J = y
		K = j
		L = k
		goto f
	}
	if I == 0 {
		goto W
	}
	l = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if l == 0 {
		goto X
	}
	if uint32(s) < uint32(l) {
		J = y
		K = j
		L = k
		goto f
	}
	aT = G + l&-4
	cs = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = 1
	aV = 3
	*(*int32)(unsafe.Add(a, uint32(aT))) = int32(int64(cs) | int64(aU<<(uint(l&aV)%32)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	aX = c + aW&252
	ct = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = int32(int64(ct) | int64(aU<<(uint(aW&aV)%32)))
	if uint32(l) < uint32(j) {
		goto Y
	}
	aY = j
Z:
	if uint32(k) < uint32(l) {
		goto aa
	}
	aZ = k
ab:
	J = y
	K = aY
	L = aZ
f:
	aQ = I
	y = J
	ag = ag - 1
	H = aR
	j = K
	k = L
	goto v
U:
	I = aQ
	aR = H + 16
	goto V
W:
	J = 1
	K = j
	L = k
	goto f
X:
	aS = 0
	m.StepsLeft = b - 1
	Fn18325(m, aS, 2, 8625511, aS)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	J = y
	K = j
	L = k
	goto f
Y:
	aY = l
	goto Z
aa:
	aZ = l
	goto ab
l:
	if uint32(X) <= uint32(Y) {
		goto ac
	}
	bI = c + 276
	if P == bI {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	Fn4966(m, G)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if dt&64 != 0 {
		goto af
	}
	du = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = du + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto c
x:
	P = l2
	X = j
	Y = k
	goto l
z:
	P = c + 276
	X = f
	Y = g
	goto l
A:
	a1 = W
	z = a0
	a2 = W + 1
	a3 = t + 16
	goto B
C:
	m.StepsLeft = b - 1
	u = Fn4701(m, a1)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uint32(s) < uint32(v) {
		goto ag
	}
	a5 = G + v&-4
	cF = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = 1
	a7 = 3
	*(*int32)(unsafe.Add(a, uint32(a5))) = int32(int64(cF) | int64(a6<<(uint(v&a7)%32)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	a9 = c + a8&252
	cG = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = int32(int64(cG) | int64(a6<<(uint(a8&a7)%32)))
	if uint32(v) < uint32(f) {
		goto ah
	}
	ba = f
ai:
	if uint32(g) < uint32(v) {
		goto aj
	}
	bb = g
ak:
	A = u
	N = ba
	O = bb
	goto D
ag:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if cD&64 != 0 {
		n = f
		o = g
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	a4 = cE - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 == 0 {
		bd = u
		be = f
		bf = g
		goto E
	}
	n = f
	o = g
	goto d
ah:
	ba = v
	goto ai
aj:
	bb = v
	goto ak
ac:
	aj = l1 + 16
	p = 0
	w = r
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(s-X) {
		goto am
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if aq != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 0
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if dn&64 != 0 {
		au = 6
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = do + 1
	au = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = au
	bH = c + 276
	if P != bH {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4598(m, bH)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn4966(m, G)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto c
e:
	p = D + 1
	w = E
	goto al
am:
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	if cN != 0 {
		goto ao
	}
	bi = p + aj
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	cS = *(*int32)(unsafe.Add(a, uint32(c+bj&252)))
	if int32(uint32(cS)>>(uint(bj&3)%32))&1 == 0 {
		D = p
		E = w
		goto e
	}
	bk = s - p
	if uint32(Y) < uint32(bk) {
		goto ap
	}
	bl = bk
aq:
	x = bl
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) < uint32(X) {
		D = p
		E = w
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(G+x&-4)))
	if int32(uint32(cT)>>(uint(x&3)%32))&1 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Z = Fn4536(m, P, bi, x)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto n
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if cU == 6 {
		goto as
	}
	m.StepsLeft = b - 1
	bm = Fn4707(m, Z)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	B = bm
	ak = bm
at:
	aa = p - w
	al = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if al != 0 {
		goto au
	}
	an = aa
av:
	m.StepsLeft = b - 1
	cY = Fn5047(m, c+264, an, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+264))
	c0 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ab = an
	bp = c0
	bq = bo
aw:
	if aa != 0 {
		goto ax
	}
ay:
	br = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = ab
	ao = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	ap = ao + ab
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(c1) <= uint32(ap) {
		goto az
	}
	bt = ab
	bu = br
aA:
	if ao != 0 {
		goto aB
	}
aC:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = ap
	R = p + x
	ac = R - 1
	if B == 0 {
		D = ac
		E = R
		goto e
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if c6&64 != 0 {
		D = ac
		E = R
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(B)))
	bw = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = bw
	if bw != 0 {
		D = ac
		E = R
		goto e
	}
	m.StepsLeft = b - 1
	Fn4966(m, B)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	D = ac
	E = R
	goto e
ao:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if Q != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 0
	bh = c + 276
	if P != bh {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4598(m, bh)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto j
aD:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if cO&64 != 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(Q)))
	bg = cP - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	if bg != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4966(m, Q)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 0
	goto aE
ap:
	bl = Y
	goto aq
n:
	x = x - 1
	goto ar
as:
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	B = 0
	ak = cV
	goto at
au:
	bn = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = bn + aa
	cX = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(am) < uint32(cX) {
		ab = am
		bp = bn
		bq = al
		goto aw
	}
	an = am
	goto av
ax:
	base.MemoryCopy(m, bp+bq+16, aj+w, aa)
	goto ay
az:
	m.StepsLeft = b - 1
	c2 = Fn5047(m, c+264, ap, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+264))
	c4 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = c4
	bu = bs
	goto aA
aB:
	bv = 16
	base.MemoryCopy(m, bt+bu+bv, ak+bv, ao)
	goto aC
an:
	bx = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = s - w
	ad = bx + ar
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(c9) <= uint32(ad) {
		goto aF
	}
	bz = aq
	bA = bx
aG:
	if ar != 0 {
		goto aH
	}
aI:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+264))
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(bB+ad)+16)) = uint8(dd)
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = ad
	h = *(*int32)(unsafe.Add(a, uint32(c)+264))
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	de = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(de) <= uint32(q) {
		goto aJ
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if df&64 != 0 {
		goto p
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if dg != 1 {
		goto p
	}
	m.StepsLeft = b - 1
	S = Fn5019(m, h, 1, q, 24)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = q
	di = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = di & -513
	as = S
q:
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = q
	at = as
aK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 0
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if dm&64 != 0 {
		goto aL
	}
	bG = 262
aM:
	au = bG
	goto m
aF:
	m.StepsLeft = b - 1
	da = Fn5047(m, c+264, ad, 0)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+264))
	dc = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bz = by
	bA = dc
	goto aG
aH:
	base.MemoryCopy(m, bz+bA+16, aj+w, ar)
	goto aI
aJ:
	at = h
	goto aK
p:
	m.StepsLeft = b - 1
	C = Fn5014(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(q) < uint32(bC) {
		goto aN
	}
	bD = bC
aO:
	bE = bD + 1
	if bE != 0 {
		goto aP
	}
aQ:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if dk&64 != 0 {
		as = C
		goto q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dl - 1
	as = C
	goto q
aN:
	bD = q
	goto aO
aP:
	bF = 16
	base.MemoryCopy(m, C+bF, h+bF, bE)
	goto aQ
aL:
	bG = 6
	goto aM
ad:
	m.StepsLeft = b - 1
	Fn4598(m, bI)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto c
F:
	m.StepsLeft = b - 1
	Fn4681(m, l2)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, e, c, bS, B, aB, bT, bU, aC, o, aD, p, aE, q, bV, bW int32
	var C, aF, D, f, r, bX, bY, bZ, k, d, aG, aH, aI, aJ, b0, s int32
	var aK, E, aL, b1, b2, b3, b4, b5, aM, aN, b6, b7, aO, aP, b8, g int32
	var aQ, b9, ca, cb, aR, cc, aS, aT, cd, ce, cf, cg, i, ch, ci, cj int32
	var ck, cl, cm, cn, aU, co, h, cp, cq, F, l, cr, G, H, aV, aW int32
	var cs, aX, ct, cu, cv, cw, cx, cy, cz, aY, cA, cB, cC, cD, t, cE int32
	var cF, I, aZ, J, cG, cH, a0, cI, cJ, cK, cL, cM, a1, K, L, a2 int32
	var cN, a3, cO, cP, a4, N, a5, O, P, cQ, cR, cS, a6, cT, a7, a8 int32
	var cU, u, Q, a9, R, cV, S, cW, cX, ba, cY, bb, bc, bd, cZ, c0 int32
	var T, be, U, c1, V, c2, c3, bf, c4, bg, bh, bi, c5, bj, v, W int32
	var bk, bl, c6, X, c7, c8, w, bm, Y, bn, bo, c9, Z, x, aa, bp int32
	var ab, da, ac, db, dc, bq, dd, br, bs, bt, de, ad, bu, ae, df, af int32
	var dg, dh, bv, di, bw, bx, by, bz, dj, dk, dl, ag, dm, ah, dn, ai int32
	var do, dp, dq, aj, bA, dr, ds, j, dt, ak, bB, al, y, bC, bD, du int32
	var am, dv, dw, bE, z, an, bF, bG, dx, ao, A, ap, bH, aq, dy, ar int32
	var dz, dA, bI, dB, bJ, bK, bL, dC, n, dD, dE, dF, bM, dG, as, dH int32
	var at, dI, au, dJ, dK, dL, bN, av, dM, dN, aw, dO, ax, dP, ay, dQ int32
	var dR, dS, bO, az, dT, dU, bP, bQ, dV, dW, dX, bR, dY, dZ int32
	var d0 float64
	_, _, _, _, _, _, _, _, _, _ = b6, cR, cW, c2, db, dg, do, dz, dJ, dQ
	aA = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bS&32 != 0 {
		goto d
	}
	B = 0
	if l6 == B {
		goto h
	}
	o = l6
i:
	aD = 16
	p = l4 + aD
	aE = e + -2
	q = e + -1
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = base.B2i32(l7 == 2)
	aF = aA
	D = bV
	f = bW
	r = aA
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bX&4 != 0 {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = bZ
	d = bY
	aG = r
	aH = f + 24
l:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aI != 12 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	if b0 == 0 {
		goto b
	}
	s = aJ
	aK = 0
n:
	if d != 0 {
		goto o
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aN
e:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aO == 10 {
		goto p
	}
	g = s
	aQ = aO
q:
	switch aQ&255 - 1 {
	case 0, 8:
		goto b
	default:
	case 6:
		goto f
	case 7:
		goto r
	}
s:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N != 0 {
		goto t
	}
u:
	if l4 != 0 {
		goto v
	}
w:
	if a4 != 0 {
		goto x
	}
	if l2 != 0 {
		goto y
	}
z:
	if k < 0 {
		goto A
	}
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(c8)
	w = k
	bm = q
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = bm - 1
	bn = 10
	bo = base.I32_div_u_s(w, bn)
	c9 = w - bo*bn | 48
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(c9)
	if 9 < uint32(w) {
		w = bo
		bm = Y
		goto B
	}
	Z = Y
C:
	x = q - Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa != 0 {
		goto D
	}
	ac = x
E:
	m.StepsLeft = b - 1
	db = Fn5047(m, l1, ac, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = ac
	bs = bq
	bt = dd
F:
	if x != 0 {
		goto G
	}
H:
	de = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(de)+12)) = br
I:
	if l4 != 0 {
		goto J
	}
K:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag == 0 {
		goto L
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = dm + 1
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ah) < uint32(dn) {
		aj = ah
		bA = ag
		goto M
	}
	ai = ah
N:
	m.StepsLeft = b - 1
	do = Fn5047(m, l1, ai, 0)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = ai
	bA = dq
M:
	dr = 61
	*(*uint8)(unsafe.Add(a, uint32(aj+bA+15))) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = aj
	j = g
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch dt - 3 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	default:
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if as == 0 {
		goto V
	}
	dH = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = dH + 1
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(at) < uint32(dI) {
		bN = as
		av = at
		goto W
	}
	au = at
X:
	m.StepsLeft = b - 1
	dJ = Fn5047(m, l1, au, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = dL
	av = au
W:
	dM = 48
	*(*uint8)(unsafe.Add(a, uint32(bN+av+15))) = uint8(dM)
	dN = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = av
b:
	aF = d
	D = D - 1
	f = aH
	r = aG
	goto j
d:
	m.G0 = c - -64
	m.StepsLeft = b
	return
h:
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	bT = *(*int32)(unsafe.Add(a, _consts[4]))
	bU = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if bU != 0 {
		goto Y
	}
	aC = bT
Z:
	o = aC
	goto i
Y:
	aC = aB
	goto Z
k:
	k = r
	d = aF
	aG = r + 1
	aH = f + 16
	goto l
m:
	if aI == 0 {
		goto b
	}
	s = f
	aK = 1
	goto n
aa:
	m.StepsLeft = b - 1
	b6 = Fn4803(m, d, e+-32, e+-36, e+-40)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto e
o:
	E = d + 16
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aL
	if l5 != 0 {
		goto ab
	}
	aM = aL
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	goto e
ab:
	b1 = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.StepsLeft = b - 1
	b2 = Fn4429(m, b1, d, aK)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		goto b
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if b4 == 0 {
		goto aa
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = b5
	goto ac
a:
	m.StepsLeft = b
	return
f:
	if d != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	m.StepsLeft = b - 1
	h = Fn4480(m, e+-32, 0, 8760288, e+-48)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if base.B2i32(l2 != B)&base.B2i32(l4 != B) != 0 {
		goto ae
	}
	if l4 != 0 {
		goto af
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if l2 != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	cC = Fn4533(m, aY, h, 8831643, 3)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	t = cC
c:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4966(m, cE)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	I = t
ah:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aZ&64 == 0 {
		goto ai
	}
aj:
	J = 0
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch cG - 7 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
		K = J
		L = J
	}
g:
	a2 = 0
	m.StepsLeft = b - 1
	Fn2888(m, K, l1, a2, a2, I, L, o, l7)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a3&64 == 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn4966(m, I)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+19)))
	if cb&16 != 0 {
		goto s
	}
	aR = 0
	m.StepsLeft = b - 1
	Fn18325(m, aR, 8192, 8919079, aR)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto f
p:
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+16)))
	g = aP + 8
	aQ = b8
	goto q
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l7 == 2 {
		goto ao
	}
	m.StepsLeft = b - 1
	cf = Fn847(m, aT, aS)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	i = cf
ap:
	if l4 != 0 {
		goto aq
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	cm = Fn4533(m, i+16, cl, 8831643, 3)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aU = cm
ar:
	m.StepsLeft = b - 1
	Fn4966(m, i)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	I = aU
	goto ah
ao:
	m.StepsLeft = b - 1
	cd = Fn854(m, aT, aS)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	i = cd
	goto ap
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	cj = Fn4534(m, p, ch, i+16, ci, 8831640, 6)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aU = cj
	goto ar
ae:
	cq = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	F = cq + (h + (l3 + 6))
	m.StepsLeft = b - 1
	l = Fn5014(m, F&-8+24)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	G = l + 16
	H = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if H != 0 {
		goto as
	}
at:
	aV = G + H
	if l3 != 0 {
		goto au
	}
av:
	aW = l3 + aV
	if h != 0 {
		goto aw
	}
ax:
	aX = h + aW
	ct = int32(*(*uint16)(unsafe.Add(a, _consts[5])))
	*(*uint16)(unsafe.Add(a, uint32(aX)+4)) = uint16(ct)
	cu = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cu
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(G+F))) = uint8(cv)
	t = l
	goto c
as:
	base.MemoryCopy(m, G, p, H)
	goto at
au:
	base.MemoryCopy(m, aV, l2, l3)
	goto av
aw:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, aW, cs, h)
	goto ax
af:
	cw = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	cy = Fn4534(m, p, cw, cx, h, 8831640, 6)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	t = cy
	goto c
ag:
	m.StepsLeft = b - 1
	cA = Fn4534(m, l2, l3, aY, h, 8831643, 3)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	t = cA
	goto c
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ | 32
	goto aj
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	cI = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+56))
	m.StepsLeft = b - 1
	cK = m.T0[cJ].(func(*base.Module, int32) int32)(m, a0)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if cM == 8 {
		goto ay
	}
	a1 = 0
az:
	K = cK
	L = a1
	goto g
ak:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	K = cH
	L = J
	goto g
ay:
	a1 = g
	goto az
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a3 & -97
	goto an
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = *(*int32)(unsafe.Add(a, uint32(o)+12))
	P = a5 + O
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cQ) <= uint32(P) {
		goto aA
	}
	a7 = a5
	a8 = N
aB:
	if O != 0 {
		goto aC
	}
aD:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = P
	goto u
aA:
	m.StepsLeft = b - 1
	cR = Fn5047(m, l1, P, 0)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = cT
	a8 = a6
	goto aB
aC:
	base.MemoryCopy(m, a7+a8+16, o+aD, O)
	goto aD
v:
	u = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q != 0 {
		goto aE
	}
	S = u
aF:
	m.StepsLeft = b - 1
	cW = Fn5047(m, l1, S, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = cY
	bc = S
	bd = ba
aG:
	if u != 0 {
		goto aH
	}
aI:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = bc
	goto w
aE:
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = a9 + u
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(R) < uint32(cV) {
		bb = a9
		bc = R
		bd = Q
		goto aG
	}
	S = R
	goto aF
aH:
	base.MemoryCopy(m, bb+bd+16, p, u)
	goto aI
x:
	m.StepsLeft = b - 1
	Fn855(m, l1, a4, cP, C)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto I
y:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if T != 0 {
		goto aJ
	}
	V = l3
aK:
	m.StepsLeft = b - 1
	c2 = Fn5047(m, l1, V, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = V
	bh = bf
	bi = c4
aL:
	if l3 != 0 {
		goto aM
	}
aN:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = bg
	goto z
aJ:
	be = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = be + l3
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(U) < uint32(c1) {
		bg = U
		bh = T
		bi = be
		goto aL
	}
	V = U
	goto aK
aM:
	base.MemoryCopy(m, bh+bi+16, l2, l3)
	goto aN
A:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(bj)
	v = bj - k
	W = aE
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 10
	bl = base.I32_div_u_s(v, bk)
	c6 = v - bl*bk | 48
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(c6)
	X = W - 1
	if 9 < uint32(v) {
		v = bl
		W = X
		goto aO
	}
	c7 = 45
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(c7)
	Z = X
	goto C
D:
	bp = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = bp + x
	da = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ab) < uint32(da) {
		br = ab
		bs = aa
		bt = bp
		goto F
	}
	ac = ab
	goto E
G:
	base.MemoryCopy(m, bs+bt+16, Z, x)
	goto H
J:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad == 0 {
		goto aP
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = bu + 3
	df = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ae) < uint32(df) {
		bw = ad
		bx = ae
		by = bu
		goto aQ
	}
	af = ae
aR:
	m.StepsLeft = b - 1
	dg = Fn5047(m, l1, af, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = bv
	bx = af
	by = di
aQ:
	bz = bw + by
	dj = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(bz)+18)) = uint8(dj)
	dk = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(bz)+16)) = uint16(dk)
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = bx
	goto K
aP:
	af = 3
	goto aR
L:
	ai = 1
	goto N
S:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	dY = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	m.StepsLeft = b - 1
	Fn855(m, l1, bR+16, dY, C)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto b
T:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	dW = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = dW
	m.StepsLeft = b - 1
	Fn4509(m, 8626539, c)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto b
U:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(bQ)+308))
	if dV != 0 {
		j = bP + 48
		goto O
	}
	goto aS
P:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aw == 0 {
		goto aT
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = dO + 1
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ax) < uint32(dP) {
		bO = aw
		az = ax
		goto aU
	}
	ay = ax
aV:
	m.StepsLeft = b - 1
	dQ = Fn5047(m, l1, ay, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = dS
	az = ay
aU:
	dT = 49
	*(*uint8)(unsafe.Add(a, uint32(bO+az+15))) = uint8(dT)
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = az
	goto b
R:
	d0 = *(*float64)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	n = Fn4702(m, d0)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	Fn855(m, l1, n+16, dE, C)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bM&64 != 0 {
		goto b
	}
	if bM&128 != 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn4966(m, n)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if ak < 0 {
		goto aX
	}
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(dw)
	bE = q
	z = ak
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = bE - 1
	bF = 10
	bG = base.I32_div_u_s(z, bF)
	dx = z - bG*bF | 48
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(dx)
	if 9 < uint32(z) {
		bE = an
		z = bG
		goto aY
	}
	ao = an
aZ:
	A = q - ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap != 0 {
		goto a0
	}
	ar = A
a1:
	m.StepsLeft = b - 1
	dz = Fn5047(m, l1, ar, 0)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	dB = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bJ = ar
	bK = bI
	bL = dB
a2:
	if A != 0 {
		goto a3
	}
a4:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = bJ
	goto b
aX:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(bB)
	al = aE
	y = bB - ak
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = 10
	bD = base.I32_div_u_s(y, bC)
	du = y - bD*bC | 48
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(du)
	am = al - 1
	if 9 < uint32(y) {
		al = am
		y = bD
		goto a5
	}
	dv = 45
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(dv)
	ao = am
	goto aZ
a0:
	bH = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = bH + A
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aq) < uint32(dy) {
		bJ = aq
		bK = ap
		bL = bH
		goto a2
	}
	ar = aq
	goto a1
a3:
	base.MemoryCopy(m, bK+bL+16, ao, A)
	goto a4
aW:
	m.StepsLeft = b - 1
	Fn18598(m, n)
	a = m.M
	b = m.StepsLeft
	goto b
V:
	au = 1
	goto X
aT:
	ay = 1
	goto aV
}
func Fn4821(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bp, d, c, h, bq, br, ah, bs, ai, bt, aj, bu, bv, ak, bw int32
	var bx, by, al, bz, am, bA, an, bB, ao, ap, aq, ar, bC, bD, bE, bF int32
	var bG, bH, as, bI, at, bJ, I, bK, au, bL, av, aw, bM, ax, bN, bO int32
	var ay, az, bP, aA, bQ, bR, bS, bT, bU, aB, bV, bW, bX, bY, J, bZ int32
	var b0, b1, aC, b2, K, b3, b4, b5, b6, b7, b8, b9, aD, ca, aE, cb int32
	var cc, cd, ce, aF, cf, cg, aG, aH, ch, aI, aJ, ci, cj, ck, cl, aK int32
	var L, cm, N, cn, co, cp, cq, cr, o, cs, i, ct, cu, cv, p, x int32
	var cw, cx, cy, aL, cz, aM, cA, aN, aO, y, cB, cC, k, O, cD, aP int32
	var cE, j, f, P, Q, cF, aQ, z, aR, q, cG, R, S, aS, aT, l int32
	var A, cH, cI, aU, n, B, cJ, cK, cL, aV, cM, aW, cN, aX, aY, C int32
	var cO, cP, T, aZ, cQ, cR, U, V, cS, a0, W, a1, D, E, cT, a2 int32
	var cU, cV, a3, X, a4, Y, a5, r, Z, cW, a6, cX, cY, a7, aa, cZ int32
	var c0, ab, c1, c2, c3, F, a8, c4, c5, c6, c7, c8, c9, da, a9, db int32
	var dc, s, dd, de, df, dg, dh, di, ba, dj, bb, dk, dl, ac, dm, dn int32
	var bc, do, t, dp, dq, dr, ds, dt, du, bd, dv, dw, dx, dy, ad, ae int32
	var dz, dA, dB, dC, dD, be, af, dE, dF, dG, dH, dI, dJ, dK, bf, dL int32
	var g, bg, e, u, dM, dN, bh, dO, dP, v, dQ, dR, dS, dT, G, dU int32
	var bi, ag, dV, bj, dW, dX, dY, dZ, bk, H, bl, d0, d1, d2, d3, d4 int32
	var bm, bn, d5, d6, bo float64
	_, _, _ = bD, bF, cQ
	w = 0
	bp = m.G0
	d = bp - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == w {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch h - 512 {
	case 0:
		goto y
	case 1, 2:
		goto z
	case 3, 6, 7, 8, 14, 16, 17:
		goto b
	case 4:
		goto l
	case 5:
		goto A
	case 9:
		goto B
	case 10, 11:
		goto C
	case 12, 13:
		goto D
	case 15:
		goto E
	case 18:
		goto F
	default:
	}
	switch h - 257 {
	case 0:
		goto G
	case 1:
		goto b
	case 2, 3:
		goto H
	case 4:
		goto I
	default:
	}
	switch h - 128 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	switch h - 770 {
	case 0:
		goto l
	case 1:
		goto L
	default:
	}
	if h == 0 {
		goto M
	}
	if h == 269 {
		goto N
	}
	if h == 275 {
		goto O
	}
	if h == 549 {
		goto P
	}
	if h != 1028 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4821(m, c+20)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
Q:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8725434, 0)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8631275, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn603(m, c)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d1 = Fn579(m, d+16)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d1
	goto b
I:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if dJ == 1 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4821(m, c+8)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if dL != 64 {
		goto b
	}
	g = d + 16
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	e = bf + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u != 5 {
		goto m
	}
	bm = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(bm, bm) != 0 {
		goto m
	}
	bl = 0
S:
	if bl == 0 {
		goto b
	}
	goto c
z:
	m.StepsLeft = b - 1
	Fn4821(m, c+8)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4821(m, c+12)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto b
P:
	m.StepsLeft = b - 1
	Fn4821(m, c+12)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
l:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if dD != 516 {
		goto T
	}
	be = 12
U:
	af = *(*int32)(unsafe.Add(a, uint32(be+c)))
	if af == 0 {
		goto b
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if dE != 3 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4821(m, af+16)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto b
E:
	m.StepsLeft = b - 1
	Fn4821(m, c+8)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4821(m, c+12)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
J:
	ad = 0
	ae = c + 12
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(dz) <= uint32(ad) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4821(m, ae)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	ad = ad + 1
	ae = ae + 4
	goto V
O:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	dx = Fn4832(m, d+16, dw)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx != 0 {
		goto c
	}
	goto b
A:
	bb = c + 8
	m.StepsLeft = b - 1
	Fn4821(m, bb)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4821(m, c+12)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if dm != 64 {
		goto b
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	if dn != 6 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	do = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if do != 64 {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn4830(m, bc)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	m.StepsLeft = b - 1
	dr = Fn4831(m, d+16, t, dq)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dt&64 != 0 {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(t)))
	bd = du - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4966(m, t)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
n:
	if dr != 0 {
		goto c
	}
	goto b
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	db = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+2)))
	m.StepsLeft = b - 1
	s = Fn4828(m, db, dc, d+12)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	m.StepsLeft = b - 1
	df = Fn4829(m, d+16, s, de)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if dh&64 != 0 {
		goto o
	}
	di = *(*int32)(unsafe.Add(a, uint32(s)))
	ba = di - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	if ba != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4966(m, s)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
o:
	if df != 0 {
		goto c
	}
	goto b
M:
	m.StepsLeft = b - 1
	c9 = Fn4827(m, d+16, c)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 != 0 {
		goto c
	}
	goto b
K:
	m.StepsLeft = b - 1
	c7 = Fn4826(m, d+16, c)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 != 0 {
		goto c
	}
	goto b
y:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cl == 0 {
		goto R
	}
	aK = c + 12
	L = c + 8
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cm&1 == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if cn != 512 {
		goto p
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	cp = co | 1
	*(*uint16)(unsafe.Add(a, uint32(N)+2)) = uint16(cp)
p:
	m.StepsLeft = b - 1
	Fn4821(m, L)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4821(m, aK)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if cs != 64 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if ct != 64 {
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	switch cu - 6 {
	case 0:
		goto W
	case 1:
		goto X
	default:
		goto b
	}
L:
	aD = c + 8
	m.StepsLeft = b - 1
	Fn4821(m, aD)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if cb != 64 {
		goto Y
	}
	aF = 8
	m.StepsLeft = b - 1
	cf = Fn4721(m, aE+aF)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		goto Z
	}
	aG = aF
aa:
	aH = aD + aG
	ch = *(*int32)(unsafe.Add(a, uint32(aH)))
	if ch != 0 {
		goto ab
	}
	aI = -4
ac:
	aJ = aH + aI
	ci = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	m.StepsLeft = b - 1
	Fn603(m, c)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ci
	m.StepsLeft = b - 1
	Fn4821(m, l0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
F:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if bZ == 512 {
		goto ad
	}
ae:
	aC = c + 8
	m.StepsLeft = b - 1
	Fn4821(m, aC)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(aC)))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if b3 != 64 {
		goto af
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if b5 == 1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	Fn603(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
H:
	m.StepsLeft = b - 1
	Fn4821(m, c+8)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if bV != 64 {
		goto b
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	m.StepsLeft = b - 1
	bX = Fn4825(m, d+16, bW, aB+8)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto c
	}
	goto b
N:
	m.StepsLeft = b - 1
	Fn4821(m, c+8)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if bQ != 64 {
		goto b
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	bS = Fn4824(m, d+16, bR, aA+8)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		goto c
	}
	goto b
D:
	m.StepsLeft = b - 1
	Fn4821(m, c+8)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	as = c + 12
	m.StepsLeft = b - 1
	Fn4821(m, as)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if bJ != 64 {
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn4721(m, at+8)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bL = base.B2i32(au == 525)
	if I^bL == 0 {
		goto ah
	}
	aw = *(*int32)(unsafe.Add(a, uint32(as)))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if bM != 64 {
		goto b
	}
	m.StepsLeft = b - 1
	ax = Fn4721(m, aw+8)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bO == 525 {
		goto ai
	}
	if I&ax != 0 {
		goto aj
	}
	az = 2
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = az
	goto c
C:
	m.StepsLeft = b - 1
	Fn4821(m, c+8)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	al = c + 12
	m.StepsLeft = b - 1
	Fn4821(m, al)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if bA != 64 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(al)))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if bB != 64 {
		goto b
	}
	ao = d + 16
	ap = 8
	aq = an + ap
	ar = am + ap
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bC == 522 {
		goto al
	}
	m.StepsLeft = b - 1
	bF = Fn4751(m, ao, aq, ar)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
am:
	goto c
B:
	m.StepsLeft = b - 1
	Fn4821(m, c+8)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ah = c + 12
	m.StepsLeft = b - 1
	Fn4821(m, ah)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if bt != 64 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ah)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if bu != 64 {
		goto b
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	ak = 8
	m.StepsLeft = b - 1
	bw = Fn4823(m, d+16, bv, ai+ak, aj+ak)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		goto c
	}
	goto b
a:
	m.StepsLeft = b
	return
al:
	m.StepsLeft = b - 1
	bD = Fn4750(m, ao, aq, ar)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto am
ah:
	if au == 525 {
		goto an
	}
	av = 2
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = av
	goto c
an:
	av = 3
	goto ao
ai:
	if (I|ax)&1 != 0 {
		goto ap
	}
	ay = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ay
	goto c
ap:
	ay = 3
	goto aq
aj:
	az = 3
	goto ak
ad:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(J)+2)))
	b1 = b0 | 1
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(b1)
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4821(m, c+12)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
ag:
	m.StepsLeft = b - 1
	Fn4821(m, c+12)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn603(m, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cc != 0 {
		goto ar
	}
as:
	m.StepsLeft = b - 1
	Fn4821(m, c+16)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
ar:
	m.StepsLeft = b - 1
	Fn4821(m, c+12)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto as
Z:
	aG = 4
	goto aa
ab:
	aI = 0
	goto ac
W:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	switch cY - 4 {
	case 0:
		goto at
	default:
		goto b
	case 2:
		goto au
	}
X:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	switch cv - 4 {
	case 0:
		goto av
	default:
		goto b
	case 2:
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < P {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if P <= 47 {
		goto aw
	}
ax:
	aQ = 16
	z = f + aQ
	aR = d + aQ
	q = 0
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	R = base.B2i32(cG == 45)
	S = int32(*(*int8)(unsafe.Add(a, uint32(z+R))))
	if base.B2i32(S == 48)&base.B2i32(2 <= uint32(Q)) != 0 {
		n = q
		goto d
	}
	aS = Q - R
	aT = 10
	if base.B2i32(aT < aS)|base.B2i32(aS == aT)&base.B2i32(51 <= S) != 0 {
		n = q
		goto d
	}
	l = S - 48
	A = R + 1
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = l
	if Q == A {
		goto az
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(z+A))))
	aU = (cI - 48) & 255
	if 9 < uint32(aU) {
		n = q
		goto d
	}
	l = l*10 + aU
	A = A + 1
	goto ay
av:
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if cw&4 != 0 {
		goto aA
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aN = aM + (cA|x)<<2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == -1 {
		goto g
	}
	y = aO + aM
	cB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if x == cB {
		goto aC
	}
aD:
	aN = y + 12
	goto aB
aE:
	if k == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cD
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	if aP&65280 == 0 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cE + 1
	goto c
h:
	goto aE
g:
	k = 0
	goto h
aA:
	cx = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(cx) <= uint32(x) {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aL = cy + x<<4
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if cz != 0 {
		k = aL
		goto h
	}
	goto g
aC:
	cC = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if cC == 0 {
		k = y
		goto h
	}
	goto aD
q:
	if r == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	cW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cW
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	if a6&65280 == 0 {
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = cX + 1
	goto c
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aZ == 0 {
		goto aF
	}
	U = aZ
aG:
	V = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(V+(cS|U)<<2)))
	if a0 == -1 {
		goto r
	}
	W = a0 + V
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if a1 == f {
		Y = W
		goto s
	}
	D = W
	E = a1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if base.B2i32(E == 0)|base.B2i32(cT != U) != 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a2 != cU {
		goto t
	}
	m.StepsLeft = b - 1
	cV = Fn18572(m, E+16, f+16, a2)
	a = m.M
	b = m.StepsLeft
	if cV == 0 {
		Y = D
		goto s
	}
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if a3 == -1 {
		goto r
	}
	X = a3 + V
	a4 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if a4 != f {
		D = X
		E = a4
		goto aH
	}
	Y = X
s:
	a5 = Y
aI:
	r = a5
	goto q
aw:
	if P != 45 {
		goto e
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((cF-58)&255) < 246 {
		goto e
	}
	goto ax
aJ:
	if n == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if cJ&4 != 0 {
		goto aK
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = aW + (cN|B)<<2
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == -1 {
		goto i
	}
	C = aY + aW
	cO = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if B == cO {
		goto aM
	}
aN:
	aX = C + 12
	goto aL
d:
	goto aJ
az:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cH == 45 {
		goto aO
	}
	if l < 0 {
		n = q
		goto d
	}
aP:
	n = 1
	goto d
aO:
	if l-1 < 0 {
		n = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0 - l
	goto aP
aQ:
	r = T
	goto q
j:
	goto aQ
i:
	T = 0
	goto j
aK:
	cK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(cK) <= uint32(B) {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aV = cL + B<<4
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
	if cM != 0 {
		T = aV
		goto j
	}
	goto i
aM:
	cP = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if cP == 0 {
		T = C
		goto j
	}
	goto aN
aF:
	m.StepsLeft = b - 1
	cQ = Fn4520(m, f)
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = cR
	goto aG
r:
	a5 = 0
	goto aI
u:
	if F < 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if uint32(c4) <= uint32(F) {
		goto b
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(F+a8)+16)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 6
	c6 = *(*int32)(unsafe.Add(a, uint32(c5<<2)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c6
	goto c
au:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(aa)+16)))
	if 57 < cZ {
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = 0
	m.StepsLeft = b - 1
	c1 = Fn4688(m, aa+16, c0, d+12, ab, 1, ab, ab)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 != 4 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = c3
	goto u
at:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a7
	F = a7
	goto u
T:
	be = 16
	goto U
m:
	switch bg - 4 {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	default:
	}
	if bg != 18 {
		H = w
		goto k
	}
	m.StepsLeft = b - 1
	dM = Fn4721(m, e)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM != 0 {
		goto aV
	}
	bh = 2
aW:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bh
f:
	H = 1
k:
	bl = H
	goto S
v:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	goto f
w:
	m.StepsLeft = b - 1
	dY = Fn4695(m, e, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bk = dY
	goto v
aU:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	dV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if bj&65280 != 0 {
		goto aX
	}
aY:
	m.StepsLeft = b - 1
	Fn4705(m, g)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto f
aT:
	switch u - 5 {
	case 0, 2:
		H = w
		goto k
	case 1:
		goto aZ
	default:
	}
	m.StepsLeft = b - 1
	dS = Fn4707(m, e)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	G = dS
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	dU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if dU&64 != 0 {
		goto a0
	}
	bi = 262
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bi
	goto f
aS:
	if u == 5 {
		goto a2
	}
	m.StepsLeft = b - 1
	d6 = Fn4706(m, e)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bo = d6
a3:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(g))) = bo
	goto f
aR:
	if u == 5 {
		goto a4
	}
	if u != 4 {
		goto w
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = dO
	goto v
aV:
	bh = 3
	goto aW
a4:
	bn = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_gt(bn, float64(2.147483647e+09))|base.F64_lt(bn, float64(-2.147483648e+09)) != 0 {
		H = w
		goto k
	}
	goto w
a2:
	d5 = *(*float64)(unsafe.Add(a, uint32(e)))
	bo = d5
	goto a3
aZ:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if dQ&64 != 0 {
		G = v
		goto x
	}
	dR = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = dR + 1
	G = v
	goto x
a0:
	bi = 6
	goto a1
aX:
	dW = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = dW + 1
	goto aY
}
func Fn5103(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, dp, n, dq, dr, b1, ds, aR, dt, du, b2, e, H, I, X, Y int32
	var c, aS, Z, aa, dv, dw, dx, dy, b3, dz, b4, dA, dB, dC, d, f int32
	var Q, h, o, p, dD, q, dE, bj, b5, dF, b6, b7, b8, g, u, dG int32
	var J, bk, am, aT, aU, dH, dI, dJ, b9, dK, bl, dL, ca, dM, dN, cb int32
	var dO, cc, dP, bm, r, cd, bn, bo, dQ, bp, ce, bq, dR, an, dS, dT int32
	var dU, dV, dW, br, cf, aV, cg, dX, bs, dY, ch, dZ, bt, ao, d0, ab int32
	var aW, d1, d2, d3, d4, bu, aX, ci, d5, d6, cj, d7, ck, ap, d8, aY int32
	var d9, cl, aZ, aq, ar, bv, cm, ea, bw, eb, ec, cn, co, cp, cq, ed int32
	var cr, cs, bx, ct, cu, cv, ee, C, ac, as, K, by, at, ef, eg, a0 int32
	var v, eh, ei, cw, au, ej, a1, ek, cx, a2, av, aw, cy, bz, cz, el int32
	var bA, em, en, cA, cB, cC, cD, a3, a4, bB, bC, L, bD, ax, a5, a6 int32
	var eo, ep, eq, cE, er, bE, es, cF, et, eu, cG, ev, cH, ew, bF, s int32
	var cI, cJ, bG, bH, ex, bI, cK, bJ, ey, ay, ez, eA, eB, eC, eD, bK int32
	var cL, a7, cM, eE, bL, eF, cN, eG, bM, az, eH, ad, eI, eJ, eK, eL int32
	var cO, cP, cQ, cR, aA, aB, cS, a8, bN, a9, cT, eM, bO, cU, cV, eN int32
	var t, D, E, N, R, aC, eO, cW, eP, eQ, cX, aD, eR, ba, eS, cY int32
	var bb, aE, aF, bP, cZ, eT, bQ, eU, eV, c0, c1, c2, c3, aG, aH, bR int32
	var bS, bT, c4, c5, c6, eW, w, x, y, z, A, c7, bU, eX, c8, c9 int32
	var da, eY, eZ, e0, db, e1, e2, bV, aI, aJ, bW, bc, bd, bX, be, e3 int32
	var F, B, ae, O, aK, bf, bg, bh, aL, aM, dc, dd, de, df, S, T int32
	var af, U, ag, V, ah, ai, l, i, j, k, P, W, aN, aj, aO, aP int32
	var dg, dh, di, bi, dj, e4, e5, dk, e6, e7, bY, dl, dm, e8, e9, fa int32
	var fb, bZ, b0, dn, aQ, fc, fd, do, ak, al int32
	G = 0
	dp = m.G0
	n = dp - 16
	m.G0 = n
	if base.B2i32(l0 == G)|base.B2i32(l1 == G) != 0 {
		ak = -1
		al = n
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b1 <= 0 {
		e = G
		goto x
	}
	ds = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aR = m.T0[ds].(func(*base.Module, int32) int32)(m, b1<<2)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	if aR == 0 {
		goto V
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b2 = du << 2
	if b2 == 0 {
		e = aR
		goto x
	}
	base.MemoryFill(m, aR, int32(0), b2)
	e = aR
x:
	H = G
	I = G
	X = 0
	Y = G
	c = dr
	aS = G
	Z = G
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 0
	if c == aa {
		goto X
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aS))))
	if dv != 0 {
		goto Y
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if dw == 2 {
		l = H
		i = I
		j = aa
		k = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1
	if e != 0 {
		goto o
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dx <= X {
		F = H
		B = I
		ae = Y
		O = Z
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b3 = dy + X*20
	dz = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if dz < 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	dA = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	if dA != 0 {
		F = H
		B = I
		ae = Y
		O = Z
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	if dB <= 0 {
		F = H
		B = I
		ae = Y
		O = Z
		goto k
	}
o:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dC <= X {
		goto Z
	}
	d = H
	f = I
	Q = X
	h = Y
	o = aS
	p = Z
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = dD + Q*20
	dE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dE < 0 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if 0 <= bj {
		goto ab
	}
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	if g == 0 {
		goto ac
	}
	u = l1 + o
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dG != 0 {
		goto ad
	}
	eK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eK != 0 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	eL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if 0 < eL {
		goto y
	}
	w = d
	x = f
	y = h
	z = o
	A = p
e:
	c7 = 1
	bU = Q + c7
	eX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bU < eX {
		d = w
		f = x
		Q = bU
		h = y
		o = z
		p = A
		goto aa
	}
	bV = c7
	aI = w
	aJ = x
	bW = bU
	bc = aa
	bd = y
	bX = z
	be = A
z:
	if bW == 0 {
		goto ae
	}
af:
	if bV == 0 {
		l = aI
		i = aJ
		j = bc
		k = c
		goto a
	}
	F = aI
	B = aJ
	ae = bd
	O = be
k:
	if ae <= 0 {
		goto ag
	}
	aK = ae - 1
	bf = B + aK<<4
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bf)))
	aM = 0
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dc <= aM {
		S = F
		T = B
		af = bg
		U = aM
		ag = aK
		V = aL
		ah = bh
		ai = O
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if dd == 0 {
		goto ah
	}
	if e == 0 {
		S = F
		T = B
		af = bg
		U = aM
		ag = aK
		V = aL
		ah = bh
		ai = O
		goto g
	}
	de = dc << 2
	if de == 0 {
		S = F
		T = B
		af = bg
		U = aM
		ag = aK
		V = aL
		ah = bh
		ai = O
		goto g
	}
	base.MemoryCopy(m, e, dd, de)
	S = F
	T = B
	af = bg
	U = aM
	ag = aK
	V = aL
	ah = bh
	ai = O
g:
	if U == 0 {
		H = S
		I = T
		X = af
		Y = ag
		c = V
		aS = ah
		Z = ai
		goto W
	}
	l = S
	i = T
	j = U
	k = V
a:
	if i == 0 {
		bZ = j
		b0 = e
		dn = k
		aQ = n
		goto ai
	}
	P = l
	W = i
	aN = j
	aj = e
	aO = k
	aP = n
l:
	dg = 0
	if base.B2i32(aj == dg)|base.B2i32(P <= dg) != 0 {
		goto p
	}
	dh = 0
	if P != 1 {
		goto aj
	}
	dl = dh
ak:
	dm = *(*int32)(unsafe.Add(a, uint32(W+dl<<4)+12))
	if dm == 0 {
		goto p
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[e8].(func(*base.Module, int32))(m, dm)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto b
	}
p:
	fa = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[fa].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto b
	}
	bZ = aN
	b0 = aj
	dn = aO
	aQ = aP
ai:
	if dn == 0 {
		goto al
	}
	if b0 != 0 {
		goto am
	}
an:
	do = 1
	switch bZ + do {
	case 0:
		goto ao
	case 1:
		ak = do
		al = aQ
		goto f
	default:
	}
	ak = bZ
	al = aQ
f:
	m.G0 = al + 16
	m.StepsLeft = b
	return ak
b:
	m.StepsLeft = b
	return 0
V:
	ak = -5
	al = n
	goto f
ap:
	l = aG
	i = aH
	j = -4
	k = c
	goto a
X:
	l = H
	i = I
	j = aa
	k = 0
	goto a
A:
	goto ap
B:
	S = aG
	T = aH
	af = db
	U = aa
	ag = bR
	V = e0
	ah = df
	ai = bS
	goto g
Y:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1
	goto o
Z:
	bV = 1
	aI = H
	aJ = I
	bW = X
	bc = aa
	bd = Y
	bX = aS
	be = Z
	goto z
q:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(eY+eZ<<2)))
	db = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if e1 == db {
		df = N
		goto B
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	df = e2 + N
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(e+da<<2))) = 0
	goto q
aq:
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6 + 1
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if 1193046 <= uint32(c9) {
		goto q
	}
	da = c9
	goto C
ar:
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if 1193046 <= uint32(c8) {
		goto q
	}
	if e != 0 {
		da = c8
		goto C
	}
	l = aG
	i = aH
	j = -4
	k = c
	goto a
h:
	eO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if eO != 1 {
		goto as
	}
at:
	if 10000000 < R {
		goto au
	}
	if E < t {
		goto av
	}
	if t <= 0 {
		goto aw
	}
	if 134217727 < uint32(t) {
		goto ax
	}
	cX = 1
	aD = int32(uint32(t+cX)>>(uint(cX)%32)) + t
ay:
	eR = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	ba = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, D, aD<<4)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto b
	}
	if ba == 0 {
		goto az
	}
	cY = (aD - E) << 4
	if cY == 0 {
		bb = aD
		aE = ba
		goto D
	}
	base.MemoryFill(m, ba+E<<4, int32(0), cY)
	bb = aD
	aE = ba
D:
	aF = aE + E<<4
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aF))) = c
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bP <= 0 {
		goto E
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if cZ != 0 {
		goto aA
	}
	eT = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	bQ = m.T0[eT].(func(*base.Module, int32) int32)(m, bP<<2)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bQ
	if bQ == 0 {
		goto aB
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c0 = bQ
	c1 = eV
aC:
	c2 = c1 << 2
	if c2 == 0 {
		goto E
	}
	base.MemoryCopy(m, c0, e, c2)
E:
	c3 = 1
	aG = bb
	aH = aE
	bR = E + c3
	bS = R + c3
aD:
	bT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bT < 0 {
		goto ar
	}
	if e == 0 {
		goto A
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c4 == 0 {
		goto A
	}
	c5 = e + bT<<2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	eW = *(*int32)(unsafe.Add(a, uint32(c4+bT<<3)+4))
	if c6 < eW {
		goto aq
	}
	w = aG
	x = aH
	y = bR
	z = N
	A = bS
	goto e
ab:
	if e == 0 {
		goto aE
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e+bj<<2)))
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b6 = dF + bj<<3
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b5 < b7 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if b8 < b5 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	t = d
	D = f
	E = h
	N = o
	R = p
	aC = base.B2i32(b8 != b7)
	goto h
aE:
	l = d
	i = f
	j = -4
	k = c
	goto a
F:
	eM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eM <= cS {
		goto aF
	}
	bO = 0
aG:
	if bO <= 0 {
		F = aA
		B = aB
		ae = a8
		O = a9
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 <= cU {
		goto aH
	}
aI:
	if bO != 1 {
		w = aA
		x = aB
		y = a8
		z = bN
		A = a9
		goto e
	}
	t = aA
	D = aB
	E = a8
	N = bN
	R = a9
	aC = aW
	goto h
G:
	aA = C
	aB = ac
	cS = as
	a8 = K
	bN = by
	a9 = at
	cT = 1
	goto F
H:
	l = C
	i = ac
	j = cR
	k = bu
	goto a
I:
	cR = -5
	goto H
y:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cQ
	t = d
	D = f
	E = h
	N = o
	R = p
	aC = cQ
	goto h
J:
	bV = cP
	aI = d
	aJ = f
	bW = Q
	bc = -4
	bd = h
	bX = o
	be = p
	goto z
ac:
	cP = 0
	goto J
aJ:
	cO = 0
	if cO <= ab {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	cP = cO
	goto J
ad:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 4
	J = n + 12
	bk = 0
	if base.B2i32(u == bk)|base.B2i32(J == bk) == bk {
		goto aK
	}
	if J == 0 {
		goto aL
	}
c:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
aL:
	bm = -1
K:
	r = bm
r:
	if r < 0 {
		goto aM
	}
	cd = 0
	if r <= 255 {
		goto aN
	}
	if base.B2i32(uint32(r) < 55296)|base.B2i32(uint32(r-57344) < 8190)|base.B2i32(uint32(r-65536) <= 1048575) != 0 {
		goto s
	}
	ab = -1
m:
	switch ab {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
		goto aJ
	}
aK:
	am = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	aT = am & 255
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 0 <= am {
		goto aQ
	}
	if aU < 2 {
		goto c
	}
	dH = int32(*(*int8)(unsafe.Add(a, uint32(u)+1)))
	if -65 < dH {
		goto c
	}
	if uint32(am) <= 4294967263 {
		goto aR
	}
	if aU == 2 {
		goto c
	}
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(u)+2)))
	if -65 < dJ {
		goto c
	}
	if uint32(am) <= 4294967279 {
		goto aS
	}
	if uint32(aU) < 4 {
		goto c
	}
	dM = int32(*(*int8)(unsafe.Add(a, uint32(u)+3)))
	if -65 < dM {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 4
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	cb = aT<<18&1835008 | dN&63<<12
	if uint32(cb-1114112) < 4293918720 {
		goto c
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	cc = 63
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	r = dO&cc | dP&cc<<6 | cb
	goto r
aQ:
	if aU <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	r = aT
	goto r
aR:
	if uint32(am) < 4294967234 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 2
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	r = aT<<6&1984 | dI&63
	goto r
aS:
	*(*int32)(unsafe.Add(a, uint32(J))) = 3
	b9 = aT << 12 & 61440
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	bl = b9 | dK&63<<6
	if uint32(bl) < 2048 {
		goto c
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	ca = bl | dL&63
	if uint32(bl) < 55296 {
		bm = ca
		goto K
	}
	if uint32(b9) < 57344 {
		goto c
	}
	bm = ca
	goto K
aM:
	l = d
	i = f
	j = -7
	k = c
	goto a
aO:
	eI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eI != 0 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if eJ <= 0 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	goto y
aP:
	aW = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d1 < aW {
		t = d
		D = f
		E = h
		N = o
		R = p
		aC = aW
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if d2 <= 0 {
		t = d
		D = f
		E = h
		N = o
		R = p
		aC = aW
		goto h
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(d3+d4<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 <= aX {
		goto aT
	}
aU:
	cj = Q + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d7 <= cj {
		goto aV
	}
	if 10000000 < p {
		goto aW
	}
	if h < d {
		goto aX
	}
	if d <= 0 {
		goto aY
	}
	if 134217727 < uint32(d) {
		goto aZ
	}
	ck = 1
	ap = int32(uint32(d+ck)>>(uint(ck)%32)) + d
a0:
	d8 = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	aY = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, f, ap<<4)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
	if aY == 0 {
		goto a1
	}
	cl = (ap - h) << 4
	if cl == 0 {
		aZ = ap
		aq = aY
		goto L
	}
	base.MemoryFill(m, aY+h<<4, int32(0), cl)
	aZ = ap
	aq = aY
L:
	ar = aq + h<<4
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ar))) = c
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bv <= 0 {
		goto M
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if cm != 0 {
		goto a2
	}
	ea = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	bw = m.T0[ea].(func(*base.Module, int32) int32)(m, bv<<2)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bw
	if bw == 0 {
		goto a3
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cn = bw
	co = ec
a4:
	cp = co << 2
	if cp == 0 {
		goto M
	}
	base.MemoryCopy(m, cn, e, cp)
M:
	cq = 1
	ed = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cr = aZ
	cs = aq
	bx = ed
	ct = h + cq
	cu = p + cq
a5:
	if 0 <= bx {
		goto a6
	}
a7:
	C = cr
	ac = cs
	as = 1
	K = ct
	by = o
	at = cu
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if as == ef {
		goto G
	}
	eg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a0 = eg + by
	v = l1 + a0
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if eh == 0 {
		goto G
	}
	ei = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if as < ei {
		goto a9
	}
	if 10000000 < at {
		cR = -6
		goto H
	}
	if K < C {
		goto ba
	}
	if C <= 0 {
		goto bb
	}
	if 134217727 < uint32(C) {
		goto I
	}
	cw = 1
	au = int32(uint32(C+cw)>>(uint(cw)%32)) + C
bc:
	ej = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	a1 = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, ac, au<<4)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto b
	}
	if a1 == 0 {
		goto I
	}
	cx = (au - K) << 4
	if cx == 0 {
		a2 = au
		av = a1
		goto N
	}
	base.MemoryFill(m, a1+K<<4, int32(0), cx)
	a2 = au
	av = a1
N:
	aw = av + K<<4
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(aw))) = bu
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bz <= cy {
		goto O
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if cz != 0 {
		goto bd
	}
	el = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	bA = m.T0[el].(func(*base.Module, int32) int32)(m, bz<<2)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bA
	if bA == 0 {
		goto be
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cA = bA
	cB = en
bf:
	cC = cB << 2
	if cC == 0 {
		goto O
	}
	base.MemoryCopy(m, cA, e, cC)
O:
	cD = 1
	a3 = a2
	a4 = av
	bB = K + cD
	bC = at + cD
bg:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 4
	L = n + 12
	bD = 0
	if base.B2i32(v == bD)|base.B2i32(L == bD) == bD {
		goto bh
	}
	if L == 0 {
		goto bi
	}
d:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
bi:
	bF = -1
P:
	s = bF
t:
	if s < 0 {
		goto bj
	}
	cI = as + 1
	cJ = 0
	if s <= 255 {
		goto bk
	}
	if base.B2i32(uint32(s) < 55296)|base.B2i32(uint32(s-57344) < 8190)|base.B2i32(uint32(s-65536) <= 1048575) != 0 {
		goto u
	}
	ad = -1
n:
	if ad == 1 {
		C = a3
		ac = a4
		as = cI
		K = bB
		by = a0
		at = bC
		goto a8
	}
	aA = a3
	aB = a4
	cS = cI
	a8 = bB
	bN = a0
	a9 = bC
	cT = ad
	goto F
bl:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ab = base.B2i32(r == d0)
	goto m
i:
	ab = ao
	goto m
s:
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(bn-100) < 37 {
		goto Q
	}
	switch bn - 1 {
	case 0, 3, 4:
		ao = -1
		goto i
	case 1:
		goto bl
	case 2:
		goto bm
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto Q
	default:
		bt = cd
	}
R:
	ao = bt
	goto i
aN:
	if 31 < r {
		goto s
	}
	if base.B2i32(int32(1)<<(uint(r)%32)&9728 == 0)|base.B2i32(13 < uint32(r)) != 0 {
		ao = -1
		goto i
	}
	goto s
Q:
	bs = 0
	dY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	ch = Fn5135(m, bn, r, bs, bs, dY)
	a = m.M
	b = m.StepsLeft
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if dZ == bs {
		bt = ch
		goto R
	}
	bt = base.B2i32(ch == 0)
	goto R
bm:
	bo = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if dQ <= bo {
		ao = bo
		goto i
	}
	bp = bo
	ce = 0
	bq = cd
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)+56))
	an = *(*int32)(unsafe.Add(a, uint32(dR+bq)))
	dS = *(*int32)(unsafe.Add(a, uint32(an)))
	dT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(an)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(an)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(an)+16))
	m.StepsLeft = b - 1
	br = Fn5135(m, dT, r, dU, dV, dW)
	a = m.M
	b = m.StepsLeft
	switch dS {
	case 0:
		goto bo
	default:
	case 2:
		goto bp
	}
	if br == 0 {
		aV = 1
		goto v
	}
	ab = 0
	goto m
bq:
	ao = aV
	goto i
v:
	cg = ce + 1
	dX = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if cg < dX {
		bp = aV
		ce = cg
		bq = bq + 4
		goto bn
	}
	goto bq
bo:
	if br != 0 {
		goto br
	}
	cf = bp
bs:
	aV = cf
	goto v
bp:
	if br == 0 {
		aV = bp
		goto v
	}
	ab = 0
	goto m
br:
	cf = 1
	goto bs
aT:
	if e == 0 {
		goto bt
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ci == 0 {
		goto bu
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e+aX<<2)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ci+aX<<3)+4))
	if d6 <= d5 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	goto aU
bt:
	l = d
	i = f
	j = -4
	k = c
	goto a
bu:
	l = d
	i = f
	j = -4
	k = c
	goto a
aV:
	cr = d
	cs = f
	bx = aX
	ct = h
	cu = p
	goto a5
aW:
	l = d
	i = f
	j = -6
	k = c
	goto a
aX:
	aZ = d
	aq = f
	goto L
aY:
	ap = 4
	goto a0
aZ:
	l = d
	i = f
	j = -5
	k = c
	goto a
a1:
	l = d
	i = f
	j = -5
	k = c
	goto a
a2:
	cn = cm
	co = bv
	goto a4
a3:
	P = aZ
	W = aq
	aN = -5
	aj = e
	aO = c
	aP = n
	goto l
a6:
	cv = e + bx<<2
	ee = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ee + 1
	goto a7
a9:
	a3 = C
	a4 = ac
	bB = K
	bC = at
	goto bg
ba:
	a2 = C
	av = ac
	goto N
bb:
	au = 4
	goto bc
bd:
	cA = cz
	cB = bz
	goto bf
be:
	P = a2
	W = av
	aN = -5
	aj = e
	aO = bu
	aP = n
	goto l
bh:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	a5 = ax & 255
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 0 <= ax {
		goto bv
	}
	if a6 < 2 {
		goto d
	}
	eo = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	if -65 < eo {
		goto d
	}
	if uint32(ax) <= 4294967263 {
		goto bw
	}
	if a6 == 2 {
		goto d
	}
	eq = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	if -65 < eq {
		goto d
	}
	if uint32(ax) <= 4294967279 {
		goto bx
	}
	if uint32(a6) < 4 {
		goto d
	}
	et = int32(*(*int8)(unsafe.Add(a, uint32(v)+3)))
	if -65 < et {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 4
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	cG = a5<<18&1835008 | eu&63<<12
	if uint32(cG-1114112) < 4293918720 {
		goto d
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	cH = 63
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	s = ev&cH | ew&cH<<6 | cG
	goto t
bv:
	if a6 <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	s = a5
	goto t
bw:
	if uint32(ax) < 4294967234 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 2
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	s = a5<<6&1984 | ep&63
	goto t
bx:
	*(*int32)(unsafe.Add(a, uint32(L))) = 3
	cE = a5 << 12 & 61440
	er = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bE = cE | er&63<<6
	if uint32(bE) < 2048 {
		goto d
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	cF = bE | es&63
	if uint32(bE) < 55296 {
		bF = cF
		goto P
	}
	if uint32(cE) < 57344 {
		goto d
	}
	bF = cF
	goto P
bj:
	l = a3
	i = a4
	j = -7
	k = c
	goto a
by:
	eH = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ad = base.B2i32(s == eH)
	goto n
j:
	ad = az
	goto n
u:
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(bG-100) < 37 {
		goto S
	}
	switch bG - 1 {
	case 0, 3, 4:
		az = -1
		goto j
	case 1:
		goto by
	case 2:
		goto bz
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto S
	default:
		bM = cJ
	}
T:
	az = bM
	goto j
bk:
	if 31 < s {
		goto u
	}
	if base.B2i32(int32(1)<<(uint(s)%32)&9728 == 0)|base.B2i32(13 < uint32(s)) != 0 {
		az = -1
		goto j
	}
	goto u
S:
	bL = 0
	eF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	cN = Fn5135(m, bG, s, bL, bL, eF)
	a = m.M
	b = m.StepsLeft
	eG = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if eG == bL {
		bM = cN
		goto T
	}
	bM = base.B2i32(cN == 0)
	goto T
bz:
	bH = 0
	ex = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if ex <= bH {
		az = bH
		goto j
	}
	bI = bH
	cK = 0
	bJ = cJ
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ay = *(*int32)(unsafe.Add(a, uint32(ey+bJ)))
	ez = *(*int32)(unsafe.Add(a, uint32(ay)))
	eA = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	m.StepsLeft = b - 1
	bK = Fn5135(m, eA, s, eB, eC, eD)
	a = m.M
	b = m.StepsLeft
	switch ez {
	case 0:
		goto bB
	default:
	case 2:
		goto bC
	}
	if bK == 0 {
		a7 = 1
		goto w
	}
	ad = 0
	goto n
bD:
	az = a7
	goto j
w:
	cM = cK + 1
	eE = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if cM < eE {
		bI = a7
		cK = cM
		bJ = bJ + 4
		goto bA
	}
	goto bD
bB:
	if bK != 0 {
		goto bE
	}
	cL = bI
bF:
	a7 = cL
	goto w
bC:
	if bK == 0 {
		a7 = bI
		goto w
	}
	ad = 0
	goto n
bE:
	cL = 1
	goto bF
aF:
	bO = cT
	goto aG
aH:
	if e != 0 {
		cV = e + cU<<2
		eN = *(*int32)(unsafe.Add(a, uint32(cV)))
		*(*int32)(unsafe.Add(a, uint32(cV))) = eN - 1
		goto aI
	}
	l = aA
	i = aB
	j = -4
	k = c
	goto a
U:
	aG = t
	aH = D
	bR = E
	bS = R
	goto aD
as:
	cW = 0
	eP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if base.B2i32(aC == cW)|base.B2i32(eP < cW) != 0 {
		goto U
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if eQ <= Q+1 {
		goto U
	}
	goto at
au:
	l = t
	i = D
	j = -6
	k = c
	goto a
av:
	bb = t
	aE = D
	goto D
aw:
	aD = 4
	goto ay
ax:
	l = t
	i = D
	j = -5
	k = c
	goto a
az:
	l = t
	i = D
	j = -5
	k = c
	goto a
aA:
	c0 = cZ
	c1 = bP
	goto aC
aB:
	P = bb
	W = aE
	aN = -5
	aj = e
	aO = c
	aP = n
	goto l
ae:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e3 != 0 {
		S = aI
		T = aJ
		af = 0
		U = bc
		ag = bd
		V = c
		ah = bX
		ai = be
		goto g
	}
	goto af
ag:
	l = F
	i = B
	j = -1
	k = c
	goto a
ah:
	P = F
	W = B
	aN = -4
	aj = e
	aO = aL
	aP = n
	goto l
aj:
	di = dh
	bi = W + 28
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bi-16)))
	if dj != 0 {
		goto bH
	}
bI:
	dk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if dk != 0 {
		goto bJ
	}
bK:
	bY = di + 2
	if P&-2 != bY {
		di = bY
		bi = bi + 32
		goto bG
	}
	if P&1 == 0 {
		goto p
	}
	dl = bY
	goto ak
bH:
	e4 = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[e4].(func(*base.Module, int32))(m, dj)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto b
	}
	goto bI
bJ:
	e6 = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[e6].(func(*base.Module, int32))(m, dk)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto b
	}
	goto bK
al:
	ak = -4
	al = aQ
	goto f
am:
	fc = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[fc].(func(*base.Module, int32))(m, b0)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto b
	}
	goto an
ao:
	ak = 0
	al = aQ
	goto f
}
func Fn5205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aw, a5, a6, cY, ax, cZ, l, c0, a7, c1, c2, a8, a9, c3, ba int32
	var e, bb, ay, bc, bd, be, c4, q, bf, H, bg, c5, bh, I, c6, az int32
	var c7, c8, bi, c9, bj, aA, bk, bl, bm, J, aB, da, bn, K, ae, r int32
	var db, L, dc, dd, bo, bp, bq, aC, s, de, br, bs, bt, bu, aD, df int32
	var N, dg, bv, n, bw, aE, dh, di, af, aF, x, o, ag, z, dj, bx int32
	var ah, by, O, bz, dk, dl, bA, aG, A, P, ai, bB, dm, dn, Q, R int32
	var aj, bC, t, do, bD, dp, S, aH, aI, bE, dq, bF, bG, dr, d, ds int32
	var ak, dt, du, dv, aJ, aK, bH, bI, dw, bJ, bK, dx, dy, bL, dz, bM int32
	var dA, c, dB, bN, dC, dD, dE, dF, dG, bO, dH, bP, dI, bQ, dJ, bR int32
	var dK, bS, dL, bT, dM, bU, dN, bV, dO, dP, bW, dQ, bX, dR, bY, dS int32
	var bZ, dT, b0, dU, b1, dV, b2, dW, b3, dX, b4, dY, b5, dZ, b6, d0 int32
	var b7, d1, b8, d2, b9, ca, d3, cb, d4, cc, d5, cd, d6, ce, d7, cf int32
	var d8, cg, d9, ch, ea, ci, cj, eb, ec, ck, ed, ee, cl, ef, cm, eg int32
	var cn, eh, co, ei, ej, cp, ek, cq, el, cr, em, en, al, eo, ep, cs int32
	var eq, er, aL, ct, es, cu, et, aM, eu, cv, aN, ev, T, aO, cw, B int32
	var cx, aP, am, ew, ex, ey, cy, ez, aQ, aR, eA, u, eB, cz, cA, aS int32
	var eC, eD, eE, eF, cB, eG, cC, an, aT, ao, cD, eH, eI, cE, cF, cG int32
	var ap, eJ, aU, v, aV, eK, eL, aq, aW, y, p, ar, C, eM, cH, as int32
	var cI, U, cJ, eN, eO, cK, aX, D, V, at, cL, eP, eQ, W, X, au int32
	var cM, w, eR, cN, eS, cO, eT, cP, eU, eV, cQ, eW, cR, eX, cS, eY int32
	var cT, E, F, G, aY, g, h, i, j, k, eZ, aZ, a0, a1, a2, e0 int32
	var cU, cV, cW, e1, a3, a4, av, cX, Y, Z, aa, e2, e3, e4, e5 int32
	var ab, ac, ad int64
	_ = dv
	f = 0
	aw = 1
	if l2 == f {
		av = aw
		goto k
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = a5
	if l0 == a5 {
		av = aw
		goto k
	}
	if l1 == 0 {
		goto T
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ax == 0 {
		e = f
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	l = m.T0[cZ].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if l == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = 0
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l))) = ab
	m.StepsLeft = b - 1
	a7 = Fn5187(m, l, l0)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if a7 != 0 {
		goto V
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c2 == 0 {
		e = l
		goto s
	}
	a8 = 0
	m.StepsLeft = b - 1
	a9 = Fn5058(m, l0)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if a9 != 0 {
		goto W
	}
	ba = -1
X:
	g = 0
	h = a8
	i = ba
	j = l
	k = a9
b:
	m.StepsLeft = b - 1
	Fn5188(m, j)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	aZ = g
	a0 = h
	a1 = i
	a2 = k
Y:
	if aZ != 0 {
		goto Z
	}
t:
	if a0 == 0 {
		a3 = a1
		a4 = a2
		goto u
	}
	cU = a0
	cV = a1
	cW = a2
aa:
	m.StepsLeft = b - 1
	Fn5188(m, cU)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	a3 = cV
	a4 = cW
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a4
	av = a3
k:
	m.StepsLeft = b
	return av
d:
	e2 = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[e2].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[e4].(func(*base.Module, int32))(m, Y)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	m.StepsLeft = b
	return aa
v:
	cX = 0
	Y = cX
	Z = cX
	aa = -1
	goto d
T:
	m.StepsLeft = b - 1
	a6 = Fn5058(m, l0)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if a6 == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a6
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
ab:
	m.StepsLeft = b
	return -1
s:
	bb = 8898659
	if base.B2i32(l1 == 0)|0 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	ay = Fn18585(m, bb)
	a = m.M
	b = m.StepsLeft
	if ay <= 0 {
		goto ac
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bc == 0 {
		goto l
	}
	bd = 0
	if bd < ay {
		goto ad
	}
	be = bd
ae:
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	q = l1
	bf = bc
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf&255 != c4 {
		goto w
	}
	if q == bb {
		goto ag
	}
	H = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(q+H))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[12]))))
	if bg != c5 {
		goto w
	}
	if H == be-1 {
		goto ai
	}
	if bg != 0 {
		H = H + 1
		goto ah
	}
	I = q
f:
	if I == 0 {
		goto aj
	}
	bG = -1
	dr = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	d = m.T0[dr].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if d == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(d))) = ac
	m.StepsLeft = b - 1
	ak = Fn5187(m, d, l1)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ak != 0 {
		goto al
	}
	if ax == 0 {
		goto am
	}
	dA = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	c = m.T0[dA].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if c == 0 {
		E = d
		F = bG
		G = f
		goto e
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bN
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if dC == bN {
		goto an
	}
	m.StepsLeft = b - 1
	b8 = Fn5201(m, e)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if b8 != 0 {
		goto ao
	}
	b9 = -1
ap:
	g = d
	h = c
	i = b9
	j = e
	k = b8
	goto b
U:
	a3 = -1
	a4 = f
	goto u
V:
	cU = l
	cV = a7
	cW = f
	goto aa
W:
	ba = a8
	goto X
l:
	I = 0
	goto f
ac:
	I = l1
	goto f
ad:
	be = ay
	goto ae
w:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if bh != 0 {
		q = q + 1
		bf = bh
		goto af
	}
	goto l
ag:
	I = q
	goto f
ai:
	I = q
	goto f
aj:
	m.StepsLeft = b - 1
	Fn5188(m, e)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = az
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c7 == az {
		goto aq
	}
	if l0 == 0 {
		goto x
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bj == 0 {
		goto x
	}
	aA = l0
	bk = bj
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 35 == bk {
		goto as
	}
	bl = aA + 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if bm != 0 {
		aA = bl
		bk = bm
		goto ar
	}
x:
	J = 0
at:
	if J != 0 {
		goto au
	}
	bn = l0
	K = az
av:
	ae = -1
	m.StepsLeft = b - 1
	r = Fn5196(m, bn, ae)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if r == 0 {
		Y = 0
		Z = K
		aa = ae
		goto d
	}
	L = 0
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dc == L {
		S = L
		goto y
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if dd == 47 {
		S = L
		goto y
	}
	if l1 == 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	bo = Fn18585(m, l1)
	a = m.M
	b = m.StepsLeft
	bp = 0
	if bp < bo {
		goto ax
	}
	bq = bp
ay:
	aC = bq
az:
	if aC <= 0 {
		n = L
		goto m
	}
	s = aC
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(s+l1-1))))
	if de != 47 {
		goto aB
	}
	if r == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	bs = Fn18585(m, r)
	a = m.M
	b = m.StepsLeft
	bt = 0
	if bt < bs {
		goto aD
	}
	bu = bt
aE:
	aD = bu
aF:
	df = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	N = m.T0[df].(func(*base.Module, int32) int32)(m, aD+s+1)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if N == 0 {
		goto aG
	}
	if s != 0 {
		goto aH
	}
aI:
	bv = aD + 1
	if bv == 0 {
		n = N
		goto m
	}
	base.MemoryCopy(m, s+N, r, bv)
	n = N
m:
	bw = 0
	if n == bw {
		goto z
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aE != 0 {
		goto aJ
	}
z:
	S = n
y:
	if S != 0 {
		goto aK
	}
	aH = 0
aL:
	if S != 0 {
		goto aM
	}
	aI = r
aN:
	if J != 0 {
		goto aO
	}
	bF = aI
aP:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bF
	Y = aH
	Z = K
	aa = 0
	goto d
aq:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c8 == 0 {
		av = aw
		goto k
	}
	m.StepsLeft = b - 1
	bi = Fn5058(m, l1)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if bi == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi
	m.StepsLeft = b
	return 0
as:
	J = aA
	goto at
au:
	m.StepsLeft = b - 1
	aB = Fn5057(m, l0, J-l0)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if aB == 0 {
		goto v
	}
	bn = aB
	K = aB
	goto av
aw:
	aC = 0
	goto az
ax:
	bq = bo
	goto ay
aB:
	br = 1
	if br < s {
		s = s - br
		goto aA
	}
	n = L
	goto m
aC:
	aD = 0
	goto aF
aD:
	bu = bs
	goto aE
aG:
	Y = r
	Z = K
	aa = ae
	goto d
aH:
	base.MemoryCopy(m, N, l1, s)
	goto aI
aJ:
	if aE == 47 {
		goto aQ
	}
	af = n
	aF = aE
aR:
	if aF == 0 {
		t = af
		goto g
	}
	x = af
	o = af
	ag = aF
	z = bw
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ag - 46 {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
	}
B:
	aG = z + 1
aU:
	A = x
	P = o + 1
	ai = ag
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai != 0 {
		goto aW
	}
	Q = A
	R = P - 1
	aj = aG
n:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bC != 0 {
		x = Q
		o = R
		ag = bC
		z = aj
		goto A
	}
	t = Q
g:
	if 0|base.B2i32(uint32(n) < uint32(t)) != 0 {
		goto aX
	}
	do = 46
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(do)
	bD = t + 1
aY:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(dp)
	goto z
aQ:
	dh = 47
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dh)
	di = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	af = n + 1
	aF = di
	goto aR
aS:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch bx - 46 {
	case 0:
		goto aZ
	case 1:
		bA = 2
		goto C
	default:
	}
	if bx == 0 {
		t = x
		goto g
	}
	goto B
aT:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	o = o + 1
	ag = dj
	goto A
C:
	Q = x
	R = o + bA
	aj = z
	goto n
aZ:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if ah != 0 {
		goto a0
	}
	by = 0
a1:
	if by != 0 {
		goto B
	}
	if 0 < z {
		goto a2
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if dl != 47 {
		aG = z
		goto aU
	}
	if ah == 0 {
		t = x
		goto g
	}
	bA = 3
	goto C
a0:
	by = base.B2i32(ah != 47)
	goto a1
a2:
	O = x - 2
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = O + 1
	if uint32(n) < uint32(bz) {
		goto a4
	}
a5:
	if ah == 0 {
		goto a6
	}
	Q = bz
	R = o + 3
	aj = z - 1
	goto n
a4:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dk != 47 {
		O = O - 1
		goto a3
	}
	goto a5
a6:
	t = O + 1
	goto g
a7:
	dn = 47
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(dn)
	Q = A + 1
	R = P
	aj = aG
	goto n
aW:
	if ai == 47 {
		goto a7
	}
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ai)
	bB = 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	A = A + bB
	P = P + bB
	ai = dm
	goto aV
aX:
	bD = t
	goto aY
aK:
	aH = r
	goto aL
aM:
	aI = S
	goto aN
aO:
	m.StepsLeft = b - 1
	bE = Fn5072(m, aI, J)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if bE == 0 {
		Y = aH
		Z = K
		aa = ae
		goto d
	}
	bF = bE
	goto aP
e:
	aY = 0
	if e == aY {
		aZ = E
		a0 = aY
		a1 = F
		a2 = G
		goto Y
	}
	g = E
	h = aY
	i = F
	j = e
	k = G
	goto b
ak:
	E = 0
	F = bG
	G = f
	goto e
al:
	m.StepsLeft = b - 1
	Fn5188(m, d)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = base.B2i32(ak < 0)
	if ak < 0 {
		goto a8
	}
	aJ = 1
a9:
	if ak < 0 {
		goto ba
	}
	aK = 0
	if ax == aK {
		E = aK
		F = aJ
		G = f
		goto e
	}
	bH = 0
	m.StepsLeft = b - 1
	bI = Fn5201(m, e)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if bI != 0 {
		goto bb
	}
	bJ = -1
bc:
	g = aK
	h = bH
	i = bJ
	j = e
	k = bI
	goto b
a8:
	aJ = -1
	goto a9
ba:
	E = 0
	F = aJ
	G = f
	goto e
bb:
	bJ = bH
	goto bc
am:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bK != 0 {
		goto bd
	}
be:
	m.StepsLeft = b - 1
	bL = Fn5201(m, d)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if bL != 0 {
		goto bf
	}
	bM = -1
bg:
	E = d
	F = bM
	G = bL
	goto e
bd:
	dx = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[dx].(func(*base.Module, int32))(m, bK)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto be
bf:
	bM = 0
	goto bg
c:
	m.StepsLeft = b - 1
	cS = Fn5201(m, c)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if cS != 0 {
		goto bh
	}
	cT = -1
bi:
	g = d
	h = c
	i = cT
	j = e
	k = cS
	goto b
h:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if ca == 0 {
		goto D
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cb = m.T0[d3].(func(*base.Module, int32) int32)(m, ca)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto D
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
an:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if dD != 0 {
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dE != 0 {
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dF != 0 {
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if dG != 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO == 0 {
		goto bj
	}
	dH = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	bP = m.T0[dH].(func(*base.Module, int32) int32)(m, bO)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP == 0 {
		g = d
		h = c
		i = -1
		j = e
		k = f
		goto b
	}
bj:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bQ != 0 {
		goto bk
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bS == 0 {
		goto E
	}
	dL = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	bT = m.T0[dL].(func(*base.Module, int32) int32)(m, bS)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bT
	if bT != 0 {
		goto E
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
F:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bW == 0 {
		goto G
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	bX = m.T0[dQ].(func(*base.Module, int32) int32)(m, bW)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bX
	if bX != 0 {
		goto G
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bk:
	dJ = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	bR = m.T0[dJ].(func(*base.Module, int32) int32)(m, bQ)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bR
	if bR != 0 {
		goto F
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
E:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bU == 0 {
		goto bl
	}
	dN = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	bV = m.T0[dN].(func(*base.Module, int32) int32)(m, bU)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bV
	if bV == 0 {
		g = d
		h = c
		i = -1
		j = e
		k = f
		goto b
	}
bl:
	dP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dP
	goto F
G:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bY != 0 {
		goto bm
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if b0 != 0 {
		goto bn
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if b2 != 0 {
		goto bo
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b4 == 0 {
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	b5 = m.T0[dY].(func(*base.Module, int32) int32)(m, b4)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b5
	if b5 == 0 {
		g = d
		h = c
		i = -1
		j = e
		k = f
		goto b
	}
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if b6 == 0 {
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	b7 = m.T0[d0].(func(*base.Module, int32) int32)(m, b6)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b7
	if b7 != 0 {
		goto c
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bm:
	dS = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	bZ = m.T0[dS].(func(*base.Module, int32) int32)(m, bY)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bZ
	if bZ != 0 {
		goto i
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bn:
	dU = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	b1 = m.T0[dU].(func(*base.Module, int32) int32)(m, b0)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b1
	if b1 != 0 {
		goto i
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bo:
	dW = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	b3 = m.T0[dW].(func(*base.Module, int32) int32)(m, b2)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b3
	if b3 != 0 {
		goto i
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
ao:
	b9 = 0
	goto ap
D:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if cc != 0 {
		goto bp
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ce == 0 {
		goto H
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cf = m.T0[d7].(func(*base.Module, int32) int32)(m, ce)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cf
	if cf == 0 {
		g = d
		h = c
		i = -1
		j = e
		k = f
		goto b
	}
H:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if cg == 0 {
		goto I
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	ch = m.T0[d9].(func(*base.Module, int32) int32)(m, cg)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ch
	if ch != 0 {
		goto I
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bp:
	d5 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cd = m.T0[d5].(func(*base.Module, int32) int32)(m, cc)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cd
	if cd != 0 {
		goto H
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
I:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ci == 0 {
		goto bq
	}
	ec = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	ck = m.T0[ec].(func(*base.Module, int32) int32)(m, ci)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ck
	if ck == 0 {
		g = d
		h = c
		i = -1
		j = e
		k = f
		goto b
	}
br:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cQ == 0 {
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cR = m.T0[eW].(func(*base.Module, int32) int32)(m, cQ)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cR
	if cR != 0 {
		goto c
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
J:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cO == 0 {
		goto K
	}
	eT = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cP = m.T0[eT].(func(*base.Module, int32) int32)(m, cO)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cP
	if cP != 0 {
		goto K
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bs:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cm != 0 {
		goto bt
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if co == 0 {
		goto bu
	}
	ej = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cp = m.T0[ej].(func(*base.Module, int32) int32)(m, co)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cp
	if cp != 0 {
		goto L
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bv:
	ee = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cl = m.T0[ee].(func(*base.Module, int32) int32)(m, cj)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cl
	if cl != 0 {
		goto J
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bq:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cj != 0 {
		goto bv
	}
	eb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if eb == 0 {
		goto bs
	}
	goto J
o:
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if al != 0 {
		goto bw
	}
	aL = 2
bx:
	ct = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ct != 0 {
		goto by
	}
	cu = aL
bz:
	et = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aM = m.T0[et].(func(*base.Module, int32) int32)(m, cu)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	if aM == 0 {
		goto bA
	}
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cv)
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aN == cv {
		u = f
		goto p
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if ev == 0 {
		u = f
		goto p
	}
	T = f
	aO = aN
	cw = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = cw
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(B+aO))))
	if cx == 0 {
		u = T
		goto p
	}
	if cx != 47 {
		goto bD
	}
	aP = B + 1
	if T <= B {
		goto bE
	}
	aQ = T
	aR = aO
bF:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(B+aR+1))))
	if eA != 0 {
		T = aQ
		aO = aR
		cw = aP
		goto bB
	}
	u = aQ
p:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(eB+u))) = uint8(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cA == cz {
		ap = u
		goto q
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if aS == 0 {
		ap = u
		goto q
	}
	if u != 0 {
		an = u
		aT = aS
		goto M
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if eC != 0 {
		goto N
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if eD != 0 {
		goto N
	}
	an = 0
	aT = aS
M:
	ao = 0
	cD = aT
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*uint8)(unsafe.Add(a, uint32(eH+an+ao))) = uint8(cD)
	eI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cE = 1
	cF = ao + cE
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(eI+ao+cE))))
	if cG != 0 {
		ao = cF
		cD = cG
		goto bG
	}
	ap = cF + an
q:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(eJ+ap))) = uint8(aU)
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if v == aU {
		goto O
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aV != 0 {
		goto bH
	}
O:
	goto c
bt:
	eg = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cn = m.T0[eg].(func(*base.Module, int32) int32)(m, cm)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cn
	if cn != 0 {
		goto o
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
L:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cq == 0 {
		goto P
	}
	el = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cr = m.T0[el].(func(*base.Module, int32) int32)(m, cq)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cr
	if cr != 0 {
		goto P
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bu:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ei == 0 {
		goto o
	}
	goto L
P:
	en = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = en
	goto o
bw:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if eo != 47 {
		m.StepsLeft = b - 1
		er = Fn18585(m, al)
		a = m.M
		b = m.StepsLeft
		aL = er + 2
		goto bx
	}
	ep = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cs = m.T0[ep].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cs
	if cs != 0 {
		goto c
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
by:
	m.StepsLeft = b - 1
	es = Fn18585(m, ct)
	a = m.M
	b = m.StepsLeft
	cu = es + aL
	goto bz
bA:
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bD:
	B = B + 1
	goto bC
bE:
	am = T
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex+am))))
	*(*uint8)(unsafe.Add(a, uint32(ew+am))) = uint8(ey)
	cy = am + 1
	if aP != cy {
		am = cy
		goto bI
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = aP
	aR = ez
	goto bF
N:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eF = 47
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(eF)
	cB = 1
	eG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if cC == 0 {
		ap = cB
		goto q
	}
	an = cB
	aT = cC
	goto M
bH:
	if aV == 47 {
		goto bJ
	}
	aq = v
	aW = aV
bK:
	if aW == 0 {
		w = aq
		goto j
	}
	y = aq
	p = aq
	ar = aW
	C = aU
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ar - 46 {
	case 0:
		goto bL
	case 1:
		goto bM
	default:
	}
R:
	aX = C + 1
bN:
	D = y
	V = p + 1
	at = ar
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at != 0 {
		goto bP
	}
	W = D
	X = V - 1
	au = aX
r:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cM != 0 {
		y = W
		p = X
		ar = cM
		C = au
		goto Q
	}
	w = W
j:
	if 1|base.B2i32(uint32(v) < uint32(w)) != 0 {
		goto bQ
	}
	eR = 46
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(eR)
	cN = w + 1
bR:
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(eS)
	goto O
bJ:
	eK = 47
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(eK)
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	aq = v + 1
	aW = eL
	goto bK
bL:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	switch cH - 46 {
	case 0:
		goto bS
	case 1:
		cK = 2
		goto S
	default:
	}
	if cH == 0 {
		w = y
		goto j
	}
	goto R
bM:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	p = p + 1
	ar = eM
	goto Q
S:
	W = y
	X = p + cK
	au = C
	goto r
bS:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if as != 0 {
		goto bT
	}
	cI = 0
bU:
	if cI != 0 {
		goto R
	}
	if 0 < C {
		goto bV
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if eO != 47 {
		aX = C
		goto bN
	}
	if as == 0 {
		w = y
		goto j
	}
	cK = 3
	goto S
bT:
	cI = base.B2i32(as != 47)
	goto bU
bV:
	U = y - 2
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = U + 1
	if uint32(v) < uint32(cJ) {
		goto bX
	}
bY:
	if as == 0 {
		goto bZ
	}
	W = cJ
	X = p + 3
	au = C - 1
	goto r
bX:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if eN != 47 {
		U = U - 1
		goto bW
	}
	goto bY
bZ:
	w = U + 1
	goto j
b0:
	eQ = 47
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(eQ)
	W = D + 1
	X = V
	au = aX
	goto r
bP:
	if at == 47 {
		goto b0
	}
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(at)
	cL = 1
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	D = D + cL
	V = V + cL
	at = eP
	goto bO
bQ:
	cN = w
	goto bR
K:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eV
	goto br
bh:
	cT = 0
	goto bi
Z:
	m.StepsLeft = b - 1
	Fn5188(m, aZ)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn5236(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, bU, c, B, bV, bW, bX, w, bY, bZ, b0, b1, C, b2, x, b3 int32
	var b4, b5, aE, e, b6, b7, b8, b9, ca, D, cb, X, cc, cd, ce, cf int32
	var cg, ch, s, Y, ci, aF, aG, aH, aI, cj, ck, cl, cm, aJ, cn, co int32
	var aK, Z, cp, E, aa, aL, cq, y, cr, aM, ab, aN, cs, F, aO, aP int32
	var ac, aQ, ad, aR, ct, cu, cv, aS, g, cw, cx, aT, cy, cz, cA, ae int32
	var aU, cB, af, cC, aV, cD, cE, cF, ag, aW, cG, ah, aX, aY, cH, aZ int32
	var cI, cJ, cK, cL, cM, cN, cO, n, a0, ai, G, aj, ak, a1, cP, a2 int32
	var z, a3, cQ, a4, a5, cR, cS, cT, a6, cU, al, h, cV, H, a7, am int32
	var an, a8, cW, a9, I, cX, ao, ba, ap, aq, bb, cY, bc, J, cZ, c0 int32
	var bd, c1, c2, c3, ar, be, c4, K, bf, c5, c6, o, c7, bg, as, L int32
	var at, au, bh, c8, bi, A, bj, c9, da, db, dc, dd, de, bk, N, df int32
	var bl, bm, dg, O, d, bn, bo, P, bp, t, dh, di, dj, dk, dl, dm int32
	var dn, bq, br, do, dp, dq, dr, ds, dt, du, dv, dw, bs, av, bt, Q int32
	var dx, dy, aw, dz, dA, dB, ax, R, bu, dC, dD, dE, bv, bw, bx, S int32
	var by, u, dF, dG, dH, dI, dJ, dK, bz, bA, dL, dM, bB, dN, bC, dO int32
	var bD, dP, dQ, dR, dS, dT, bE, dU, dV, bF, j, dW, dX, dY, dZ, d0 int32
	var d1, d2, bG, d3, v, ay, d4, bH, bI, bJ, bK, d5, d6, d7, d8, bL int32
	var T, f, bM, d9, bN, p, ea, eb, bO, q, ec, bP, ed, ee, bQ, ef int32
	var eg, U, eh, az, k, l, ei, r, aA, ej, ek, aB, bR, el, V, em int32
	var en, W, eo, aC, ep, eq, er, es, bS, et, eu, ev, ew, ex, ey, ez int32
	var eA, eB, bT, i int32
	_ = ey
	aD = 0
	bU = m.G0
	c = bU - 112
	m.G0 = c
	if base.B2i32(l0 == aD)|base.B2i32(l1 == aD) != 0 {
		i = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B == 0 {
		i = c
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bV == 0 {
		goto P
	}
	bF = 0
	m.StepsLeft = b - 1
	j = Fn5450(m, B, bF, l1, bF)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if j == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = -1
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch dY - 1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bG != 0 {
		v = bG
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = d3
p:
	ay = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if ay == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = j
U:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if d4 == 3 {
		goto A
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bH == 0 {
		goto A
	}
	bI = 65535
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)+28))
	if uint32(bI) <= uint32(bJ) {
		goto V
	}
	bK = bJ
W:
	*(*uint16)(unsafe.Add(a, uint32(j)+56)) = uint16(bK)
A:
	m.StepsLeft = b - 1
	d5 = Fn6093(m, l0, j)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 < 0 {
		goto X
	}
	if l2 == 0 {
		i = c
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bL == 0 {
		i = c
		goto b
	}
	T = l2 + 4
	f = bL
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bN = 0
	m.StepsLeft = b - 1
	p = Fn5446(m, d9, bN, f, bN)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if p == 0 {
		goto Z
	}
	bO = 0
	if bM != 0 {
		aB = bO
		bR = bM
		goto B
	}
	q = 0
	if f == q {
		r = q
		goto d
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch ec | 32 - 99 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		r = q
	case 6:
		k = 8547903
		l = f
		goto c
	case 10:
		goto ac
	case 11:
		goto ad
	case 15:
		goto ae
	case 16:
		goto af
	}
d:
	if r == 0 {
		W = bO
		goto q
	}
	m.StepsLeft = b - 1
	aA = Fn5058(m, f)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if aA != 0 {
		aB = aA
		bR = aA
		goto B
	}
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
r:
	bT = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if bT != 0 {
		T = T + 8
		f = bT
		goto Y
	}
	i = c
b:
	m.G0 = i + 112
	m.StepsLeft = b
	return
P:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bW == 0 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if bX != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if w != 0 {
		goto ag
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	C = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 4, 94, 2, C, C, C, C, 8945258, c+32)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = 0
f:
	m.StepsLeft = b - 1
	x = Fn5421(m, l1, c+44)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if x == 0 {
		goto ai
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aE = 0
	m.StepsLeft = b - 1
	e = Fn5450(m, b5, aE, x, aE)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if e == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = -1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if D == 0 {
		goto ak
	}
	X = D
al:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch cc - 1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
	if D != 0 {
		s = D
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = ch
s:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if Y == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = e
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = e
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ci == 3 {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aF == 0 {
		goto C
	}
	aG = 65535
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	if uint32(aG) <= uint32(aH) {
		goto aq
	}
	aI = aH
ar:
	*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(aI)
C:
	m.StepsLeft = b - 1
	cj = Fn6093(m, l0, e)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj < 0 {
		goto as
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	if Z == 0 {
		goto at
	}
au:
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aa = 0
	if Z == aa {
		y = aa
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if aL == 0 {
		y = aa
		goto D
	}
	m.StepsLeft = b - 1
	cq = Fn5150(m, aL, x, E)
	a = m.M
	b = m.StepsLeft
	y = cq
D:
	if y == 0 {
		goto av
	}
	aO = y
aw:
	aP = l2 + 8
	ac = aO
	aQ = base.B2i32(y != 0)
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(aR)+40))
	if ct == 1 {
		goto ay
	}
	al = ad
az:
	if al != 0 {
		goto aA
	}
aB:
	if aQ == 0 {
		d = c
		goto j
	}
	N = 0
	df = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(df)+48))
	if bl == N {
		O = N
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+40))
	if bm == 0 {
		O = N
		goto E
	}
	m.StepsLeft = b - 1
	dg = Fn5150(m, bm, x, E)
	a = m.M
	b = m.StepsLeft
	O = dg
E:
	if O != 0 {
		ac = O
		aQ = N
		goto ax
	}
	d = c
j:
	if l2 == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bn == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bo == 0 {
		goto k
	}
	P = l2 + 8
	bp = bo
	t = bn
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if dh != 120 {
		goto h
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if di != 109 {
		goto h
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if dj != 108 {
		goto h
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if dk != 110 {
		goto h
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dl != 115 {
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	Fn5237(m, l0, t, bp, dm)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
h:
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if bq == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if br != 0 {
		P = P + 8
		bp = br
		t = bq
		goto aC
	}
k:
	do = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	dp = Fn5474(m, e, do, d+48)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp < 0 {
		goto aD
	}
aE:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if ds|base.B2i32(X == 0) != 0 {
		goto F
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	du = Fn5474(m, X, dt, d+48)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if 0 <= du {
		goto F
	}
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
F:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+48))
	av = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bt = 0
	if bs|base.B2i32(av == bt) == bt {
		goto aF
	}
	ax = bs
aG:
	if ax == 0 {
		goto i
	}
	R = ax
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bu == 0 {
		goto i
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if dC == 0 {
		goto aI
	}
aJ:
	if e == 0 {
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = 1
	if uint32(bv) < uint32(dE-bv) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = R
i:
	if l2 == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bw == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bx == 0 {
		goto l
	}
	S = l2 + 8
	by = bx
	u = bw
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dF != 120 {
		goto m
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if dG != 109 {
		goto m
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if dH != 108 {
		goto m
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	if dI != 110 {
		goto m
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if dJ == 115 {
		goto aL
	}
m:
	m.StepsLeft = b - 1
	Fn5237(m, l0, u, by, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
aL:
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if bz == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if bA != 0 {
		S = S + 8
		by = bA
		u = bz
		goto aK
	}
l:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if dL == 0 {
		goto G
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if dM&1 != 0 {
		goto G
	}
	bB = l0 + 108
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	bC = Fn5415(m, bB, dN)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if 0 < bC {
		goto H
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bD
	if bD <= bC {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
H:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	dQ = Fn5411(m, bB, dP)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = dQ & dS
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = dT | 1
G:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bE == 0 {
		i = d
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[dU].(func(*base.Module, int32))(m, bE)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	i = d
	goto b
ag:
	bY = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if bY != 0 {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if bZ != 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if b0 != 0 {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if b1 != 0 {
		goto f
	}
	goto ah
a:
	m.StepsLeft = b
	return
ai:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	i = c
	goto b
aj:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b8 = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[b8].(func(*base.Module, int32))(m, b7)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	i = c
	goto b
ak:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = cb
	goto al
an:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+48))
	s = cg
	goto s
am:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
	s = ce
	goto s
ao:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = e
	goto ap
aq:
	aI = aG
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5470(m, e)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5431(m, e)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aJ == 0 {
		i = c
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[cn].(func(*base.Module, int32))(m, aJ)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	i = c
	goto b
at:
	cp = *(*int32)(unsafe.Add(a, uint32(aK)+48))
	if cp == 0 {
		d = c
		goto j
	}
	goto au
av:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(cr)+48))
	ab = 0
	if aM == ab {
		F = ab
		goto I
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	if aN == 0 {
		F = ab
		goto I
	}
	m.StepsLeft = b - 1
	cs = Fn5150(m, aN, x, E)
	a = m.M
	b = m.StepsLeft
	F = cs
I:
	if F == 0 {
		d = c
		goto j
	}
	aO = F
	goto aw
ay:
	cu = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	if cu == 0 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aS = 0
	if base.B2i32(cv == aS)|base.B2i32(ad == aS) != 0 {
		goto t
	}
	g = ad
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if cw == 0 {
		goto u
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(cx)+48))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+60))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ae = 0
	if aT == ae {
		af = ae
		goto J
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+44))
	if aU == 0 {
		af = ae
		goto J
	}
	m.StepsLeft = b - 1
	cB = Fn5149(m, aU, cz, cA, cy)
	a = m.M
	b = m.StepsLeft
	af = cB
J:
	if af != g {
		goto u
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(cC)+44))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+60))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ag = 0
	if aV == ag {
		ah = ag
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	if aW == 0 {
		ah = ag
		goto K
	}
	m.StepsLeft = b - 1
	cG = Fn5149(m, aW, cE, cF, cD)
	a = m.M
	b = m.StepsLeft
	ah = cG
K:
	if ah != 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if aX != 0 {
		goto aN
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	cN = Fn5058(m, cM)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	n = cN
aO:
	if n == 0 {
		goto v
	}
	if l2 == 0 {
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a0 == 0 {
		goto L
	}
	ai = aP
	G = a0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == n {
		goto aQ
	}
	if G == 0 {
		goto aR
	}
	if n == 0 {
		goto aS
	}
	aj = G
	ak = n
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a1 != cP {
		goto aU
	}
	a2 = 1
	if a1 != 0 {
		aj = aj + a2
		ak = ak + a2
		goto aT
	}
	z = 1
n:
	if z != 0 {
		goto aV
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a3 != 0 {
		ai = ai + 8
		G = a3
		goto aP
	}
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	a5 = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 4, 538, 2, n, a4, a5, a5, 8957938, c+16)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
aV:
	cS = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[cS].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if a6 != 0 {
		g = a6
		goto aM
	}
t:
	cU = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	al = cU
	goto az
v:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto t
aN:
	m.StepsLeft = b - 1
	aY = Fn5058(m, aX)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if aY == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aZ = Fn5072(m, aY, 8853619)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if aZ == 0 {
		goto v
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	cK = Fn5072(m, aZ, cJ)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	n = cK
	goto aO
aQ:
	z = 1
	goto n
aR:
	z = 0
	goto n
aS:
	z = 0
	goto n
aU:
	z = 0
	goto n
aA:
	h = al
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if cV == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if H != 0 {
		goto aX
	}
aY:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ba = 8482406
	if ao == ba {
		goto aZ
	}
	if ao == 0 {
		goto a0
	}
	ap = ao
	aq = ba
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bb != cY {
		goto a2
	}
	bc = 1
	if bb != 0 {
		ap = ap + bc
		aq = aq + bc
		goto a1
	}
	J = 1
w:
	if J != 0 {
		goto M
	}
a3:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if cZ&4 == 0 {
		goto g
	}
M:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(c0)+44))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+60))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	ar = 0
	if bd == ar {
		K = ar
		goto N
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+44))
	if be == 0 {
		K = ar
		goto N
	}
	m.StepsLeft = b - 1
	c4 = Fn5149(m, be, c2, c3, c1)
	a = m.M
	b = m.StepsLeft
	K = c4
N:
	if K != 0 {
		goto a4
	}
	bf = 0
a5:
	if bf != 0 {
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	m.StepsLeft = b - 1
	o = Fn5418(m, c5, c6, c+48, 50)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if o != 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	d = c
	goto j
g:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if bk != 0 {
		h = bk
		goto aW
	}
	goto aB
aX:
	a7 = 8482406
	if H == a7 {
		goto a7
	}
	if H == 0 {
		goto a8
	}
	am = H
	an = a7
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if a8 != cW {
		goto ba
	}
	a9 = 1
	if a8 != 0 {
		am = am + a9
		an = an + a9
		goto a9
	}
	I = 1
x:
	if I != 0 {
		goto M
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if cX != 0 {
		goto a3
	}
	goto aY
a7:
	I = 1
	goto x
a8:
	I = 0
	goto x
ba:
	I = 0
	goto x
aZ:
	J = 1
	goto w
a0:
	J = 0
	goto w
a2:
	J = 0
	goto w
a4:
	bf = base.B2i32(h != K)
	goto a5
O:
	if o == c+48 {
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o == dc {
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[dd].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto g
y:
	da = *(*int32)(unsafe.Add(a, uint32(h)+48))
	m.StepsLeft = b - 1
	Fn5237(m, l0, o, da, E)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto O
a6:
	if l2 == 0 {
		goto y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bg == 0 {
		goto y
	}
	as = aP
	L = bg
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == o {
		goto bc
	}
	if L == 0 {
		goto bd
	}
	if o == 0 {
		goto be
	}
	at = L
	au = o
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bh != c8 {
		goto bg
	}
	bi = 1
	if bh != 0 {
		at = at + bi
		au = au + bi
		goto bf
	}
	A = 1
o:
	if A != 0 {
		goto O
	}
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if bj != 0 {
		as = as + 8
		L = bj
		goto bb
	}
	goto y
bc:
	A = 1
	goto o
bd:
	A = 0
	goto o
be:
	A = 0
	goto o
bg:
	A = 0
	goto o
aD:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aE
aF:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	m.StepsLeft = b - 1
	Fn6051(m, l0, 3, 201, 1, av, Q, Q, Q, 8973676, d)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	aw = Fn5425(m, e, 0, dy)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aw
	if aw != 0 {
		R = aw
		goto aH
	}
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ax = dB
	goto aG
aI:
	dD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if dD == 0 {
		goto i
	}
	goto aJ
Q:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	i = c
	goto b
S:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+48))
	v = d2
	goto p
R:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+44))
	v = d0
	goto p
T:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	goto U
V:
	bK = bI
	goto W
X:
	m.StepsLeft = b - 1
	Fn5470(m, j)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5431(m, j)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	i = c
	goto b
Z:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto r
q:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if eo&8 != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aC == 0 {
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if ep != 3 {
		goto e
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if eq != 0 {
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bS = Fn5387(m, er, es, p)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if bS < 0 {
		goto bh
	}
	if bS == 0 {
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+40))
	m.StepsLeft = b - 1
	ey = Fn5385(m, l0+108, ev, ex, p)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
e:
	if W == 0 {
		goto r
	}
	eA = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[eA].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto r
B:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	V = Fn5440(m, el, bR)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = V
	if V == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = V
	W = aB
	goto q
c:
	m.StepsLeft = b - 1
	ei = Fn5064(m, l+1, k)
	a = m.M
	b = m.StepsLeft
	r = base.B2i32(ei == 0)
	goto d
z:
	k = az
	l = f
	goto c
af:
	az = 8728655
	goto z
ae:
	az = 8398659
	goto z
ad:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if eg&223 != 79 {
		r = q
		goto d
	}
	U = f + 2
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	switch eh | 32 - 104 {
	case 0:
		k = 8635511
		l = U
		goto c
	default:
		r = q
		goto d
	case 10:
		goto bj
	case 11:
		goto bk
	case 15:
		goto bl
	}
ac:
	az = 8675860
	goto z
ab:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch ee | 32 - 101 {
	case 0:
		goto bm
	default:
		r = q
		goto d
	case 4:
		k = 8743739
		l = f + 1
		goto c
	}
aa:
	bP = f + 1
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch ed | 32 - 104 {
	case 0:
		k = 8744562
		l = bP
		goto c
	default:
		r = q
		goto d
	case 7:
	}
	k = 8457572
	l = bP
	goto c
bm:
	bQ = f + 2
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	switch ef | 32 - 99 {
	case 0:
		k = 8659563
		l = bQ
		goto c
	default:
		r = q
		goto d
	case 3:
	}
	k = 8540551
	l = bQ
	goto c
bl:
	k = 8547848
	l = U
	goto c
bk:
	k = 8701530
	l = U
	goto c
bj:
	k = 8636316
	l = U
	goto c
bi:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	W = aB
	goto q
bh:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a9, ba, c, bb, E, bc, bd, ac, be, F, bf, bg, ad, bh, bi, n int32
	var bj, bk, bl, bm, ae, bn, bo, bp, af, G, H, f, o, bq, ag, br int32
	var ah, ai, aj, bs, bt, bu, bv, ak, bw, al, bx, by, am, bz, an, bA int32
	var ao, bB, bC, ap, bD, bE, bF, bG, I, bH, bI, bJ, aq, bK, ar, bL int32
	var bM, as, bN, at, au, bO, bP, av, bQ, v, aw, ax, ay, p, q, r int32
	var bR, bS, J, az, aA, i, bT, bU, bV, bW, bX, bY, aB, K, aC, L int32
	var N, O, w, bZ, aD, b0, aE, b1, P, aF, aG, Q, R, j, e, aH int32
	var aI, aJ, b2, aK, S, b3, b4, s, b5, b6, x, T, d, b7, b8, aL int32
	var b9, ca, cb, aM, cc, cd, t, ce, y, z, cf, aN, cg, aO, U, ch int32
	var h, ci, cj, ck, cl, aP, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var aQ, A, aR, cw, cx, cy, aS, cz, cA, cB, aT, cC, cD, cE, aU, cF int32
	var cG, cH, aV, cI, V, W, cJ, cK, cL, aW, cM, B, cN, cO, cP, cQ int32
	var cR, cS, aX, cT, cU, aY, X, aZ, a0, cV, g, Y, u, a1, cW, a2 int32
	var C, D, cX, a3, cY, cZ, a4, a5, c0, Z, aa, c1, c2, a6, c3, ab int32
	var c4, c5, a7, c6, c7, c8, c9, da, db, k, dc, dd, de, l int32
	var a8 int64
	_, _ = br, cr
	a9 = 0
	ba = m.G0
	c = ba - 48
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(a9)
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(c))) = a8
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bb != 5 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l4
	if l4 != -4 {
		f = l4
		o = -1
		goto v
	}
	F = -1
w:
	if l6 != 0 {
		goto x
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bi
	n = 0
	m.StepsLeft = b - 1
	bj = Fn6663(m, n, c+32, c+44, n, n, c+20, l2, -1, n, n, l7)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto y
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if bo == 0 {
		goto z
	}
	af = -3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	G = F
	H = af
o:
	f = H
	o = G
v:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bq
	ag = 0
	br = base.B2i32(o == -1)
	if o == -1 {
		goto A
	}
	ah = o
B:
	if o == -1 {
		goto C
	}
	ai = l5
D:
	m.StepsLeft = b - 1
	aj = Fn6663(m, c+28, ag, ag, c+26, c+27, c+20, l2, ah, ai, l6, l7)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	switch aj + 1 {
	case 0:
		l = aj
		goto d
	case 1:
		goto E
	default:
	}
	switch f + 3 {
	case 0:
		goto F
	default:
	case 19, 20:
		goto G
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if by != 0 {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = at + au
	Q = at
	R = au
p:
	j = Q
	e = R
	aH = 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if aI != 0 {
		goto J
	}
K:
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b2 != -4 {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aK == 0 {
		goto M
	}
	s = aK
N:
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if b5 != f {
		goto O
	}
P:
	x = s
	T = l0
	d = s + 4
Q:
	switch f - 1 {
	case 0:
		goto R
	case 1, 9:
		goto S
	case 2:
		goto T
	default:
	case 4:
		goto U
	case 5:
		goto V
	case 27:
		goto W
	case 29:
		goto X
	}
	if base.B2i32(f != 24)|base.B2i32(14 < e) == 0 {
		goto Y
	}
	if base.B2i32(f != 23)|base.B2i32(12 < e) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8611698)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aV = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 233, aV, aV)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn6612(m, x)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if T == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
h:
	k = 0
e:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if dc == 0 {
		l = k
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn11740(m, dd, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	l = k
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return l
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aw != 0 {
		goto Z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF + aG
	Q = v
	R = aG + (aF - v)
	goto p
f:
	l = 0
	goto d
u:
	E = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	if E != -4 {
		G = l4
		H = E
		goto o
	}
	if l4 < 0 {
		F = l4
		goto w
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8638121)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 127, ac, ac)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
x:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8638121)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ad = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 126, ad, ad)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto f
y:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8638121)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ae = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 524554, ae, ae)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto f
z:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	G = F
	H = bp
	goto o
E:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8638121)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	av = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 524554, av, av)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto f
A:
	ah = f
	goto B
C:
	ai = 0
	goto D
G:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if bu != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, ak, 8638121)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 156, al, al)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	l = ak
	goto d
F:
	if l7 == 0 {
		goto i
	}
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l7))) = uint8(bt)
	goto i
H:
	am = 0
	if base.B2i32(int32(1)<<(uint(f)%32)&1126 == am)|base.B2i32(10 < uint32(f)) == am {
		goto aa
	}
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(bC)
	ap = 0
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bE = int32(*(*int8)(unsafe.Add(a, uint32(c)+26)))
	m.StepsLeft = b - 1
	bF = Fn6665(m, c, c+20, bD, bE, ap)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		k = ap
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bH = Fn6647(m, c, I+1)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto ab
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(bM+I))) = uint8(as)
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = bN
	e = I
	aH = as
	goto I
aa:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, an, 8638121)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 195, ao, ao)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	l = an
	goto d
ab:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aq = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, aq, 8638121)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ar = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 524295, ar, ar)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	k = aq
	goto e
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(aw)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ay
	if ax <= 0 {
		w = 137
		goto j
	}
	p = ax
	q = 1
	r = ay
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 1 {
		goto k
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bR != 0 {
		goto k
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if bS != 0 {
		goto k
	}
	J = r + 2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	az = q - 1
	if az == 0 {
		P = J
		goto q
	}
	L = p - 2
	N = az
	O = J
ad:
	if 0 < L {
		p = L
		q = N
		r = O
		goto ac
	}
	if N == 0 {
		P = O
		goto q
	}
	w = 137
j:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aD = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, aD, 8713418)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aE = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, w, aE, aE)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	k = aD
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	Q = v
	R = P - v
	goto p
k:
	aA = 524554
	i = 0
	m.StepsLeft = b - 1
	bT = Fn6663(m, c+44, i, i, c+43, i, c+36, p, -1, i, i, i)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		w = aA
		goto j
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if bV != 0 {
		goto ae
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aB = bX + bY
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aB
	K = aB
	aC = q
af:
	L = p + r - K
	N = aC
	O = K
	goto ad
ae:
	if q == -1 {
		w = aA
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	K = bW
	aC = q + 1
	goto af
c:
	db = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l1))) = db
	k = 1
	goto e
ag:
	m.StepsLeft = b - 1
	c8 = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, j, e, f, c+25, l3)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 != 0 {
		goto c
	}
	goto h
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if aJ != 0 {
		goto ag
	}
	goto K
L:
	x = 0
	T = 0
	d = l0
	goto Q
M:
	m.StepsLeft = b - 1
	S = Fn6587(m, 13224372)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if S != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = S
		s = S
		goto N
	}
	m.StepsLeft = b - 1
	Fn6612(m, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto h
O:
	m.StepsLeft = b - 1
	Fn6653(m, s, f, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto P
V:
	m.StepsLeft = b - 1
	c6 = Fn6547(m, d, c+44, e)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 != 0 {
		goto c
	}
	goto b
T:
	aY = c + 44
	X = 0
	if e <= X {
		goto ah
	}
	if d != 0 {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	a0 = Fn6420(m, 3)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if a0 == 0 {
		goto l
	}
	g = a0
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(aY)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if 7 < uint32(u) {
		goto al
	}
	a1 = Y + 1
	cW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u&7 | cW&-16 | 8
	a2 = 1
	C = e - a2
	if e != a2 {
		goto am
	}
	a4 = X
	a5 = a1
an:
	m.StepsLeft = b - 1
	Fn6419(m, g, a4, C)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 3
	if d != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(aY))) = a5
	a7 = g
aq:
	if a7 != 0 {
		goto c
	}
	goto b
r:
	if base.B2i32(x == 0)|base.B2i32(f != 5) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
	goto c
ar:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto r
g:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = f
	B = V
at:
	if aH == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	cP = Fn6415(m, B, j, e)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8611698)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aX = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 524301, aX, aX)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6418(m, B)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto b
W:
	if e&3 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8611698)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aT = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 215, aT, aT)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
X:
	if e&1 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8611698)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aS = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 214, aS, aS)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
S:
	t = 0
	ce = m.G0
	y = ce - 16
	m.G0 = y
	z = c + 44
	cf = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	aN = Fn6620(m, t, t, cf, e)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if aN == 0 {
		A = t
		goto m
	}
	if d != 0 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	U = Fn6420(m, 2)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if U == 0 {
		A = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 2
	h = U
ax:
	m.StepsLeft = b - 1
	ci = Fn6415(m, h, 0, aN)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 0 {
		goto ay
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	cr = Fn6620(m, cp, y+12, cq, e)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ct + e
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if cv != 0 {
		goto az
	}
	aQ = 0
aA:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cu&-257 | aQ
	if d != 0 {
		goto aB
	}
aC:
	A = h
m:
	m.G0 = y + 16
	if A == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	cw = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = cw&256 | f
	goto r
R:
	if e != 1 {
		goto aD
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	goto c
U:
	if e == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8611698)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aL = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 144, aL, aL)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
aD:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8611698)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 106, aM, aM)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
av:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO != 0 {
		h = aO
		goto ax
	}
	goto aw
ay:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8803008)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aP = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 524301, aP, aP)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if d != 0 {
		goto aE
	}
aF:
	m.StepsLeft = b - 1
	Fn6418(m, h)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
aG:
	A = t
	goto m
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if cn == h {
		goto aG
	}
	goto aF
az:
	aQ = 256
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	goto aC
Y:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8611698)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aU = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 232, aU, aU)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
as:
	m.StepsLeft = b - 1
	W = Fn6420(m, f)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if W != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = W
		B = W
		goto at
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8611698)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aW = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 524301, aW, aW)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
au:
	m.StepsLeft = b - 1
	Fn6419(m, B, j, e)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(cO)
	goto c
l:
	a7 = 0
	goto aq
s:
	if d != 0 {
		goto aH
	}
t:
	m.StepsLeft = b - 1
	Fn6418(m, ab)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto l
n:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8816976)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	a6 = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, aa, a6, a6)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ab = Z
	goto s
ah:
	Z = X
	aa = 152
	goto n
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aZ != 0 {
		g = aZ
		goto ak
	}
	goto aj
al:
	Z = g
	aa = 220
	goto n
aI:
	if u == 0 {
		ab = g
		goto s
	}
	Z = g
	aa = u
	goto n
am:
	m.StepsLeft = b - 1
	D = Fn11736(m, C, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if D == 0 {
		goto aI
	}
	if C != 0 {
		goto aJ
	}
aK:
	a3 = e + D - 2
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	cZ = cY & (int32(255) << (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(cZ)
	a4 = D
	a5 = e + Y
	goto an
aJ:
	base.MemoryCopy(m, D, a1, C)
	goto aK
ao:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	goto ap
aH:
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c4 == ab {
		goto l
	}
	goto t
	goto t
}
func Fn6904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, dv, u, dw, dx, dy, dz, bw, bx, dA, dB, by, bz, dC, dD, dE int32
	var R, dF, dG, bA, dH, v, dI, dJ, dK, dL, dM, bB, ag, ah, ai, dN int32
	var bC, dO, aj, S, bD, bE, bF, ak, bG, bH, al, am, bI, bJ, an, ao int32
	var bK, ap, aq, bL, ar, as, bM, bN, bO, bP, bQ, bR, bS, bT, dP, at int32
	var bU, bV, au, bW, av, aw, bX, ax, ay, bY, az, aA, bZ, b0, aB, dQ int32
	var dR, aC, dS, b1, aD, b2, b3, dT, dU, b4, dV, b5, aE, b6, x, aF int32
	var aG, r, aH, aI, aJ, G, T, U, e, dW, f, dX, c, dY, d, dZ int32
	var V, D, b7, y, H, aK, b8, d0, d1, E, aL, aM, aN, d2, b9, d3 int32
	var aO, W, ca, cb, cc, aP, cd, ce, aQ, aR, cf, cg, aS, aT, ch, aU int32
	var aV, ci, aW, aX, cj, ck, cl, cm, cn, co, cp, cq, d4, aY, cr, cs int32
	var aZ, ct, a0, a1, cu, a2, a3, cv, a4, a5, cw, cx, z, cy, A, cz int32
	var d5, cA, cB, cC, d6, cD, cE, cF, a6, cG, B, a7, d7, cH, d8, cI int32
	var d9, cJ, ea, eb, cK, ec, X, cL, w, ed, Y, ee, cM, cN, ef, eg int32
	var eh, cO, ei, ej, I, cP, a8, ek, a9, J, Z, ba, bb, bc, bd, cQ int32
	var el, em, cR, en, eo, cS, cT, cU, cV, be, ep, eq, aa, er, es, et int32
	var cW, eu, ev, bf, cX, cY, cZ, ew, K, ab, ac, c0, h, ex, c1, c2 int32
	var bg, bh, c3, bi, bj, c4, ey, bk, ez, c5, c6, c7, eA, eB, c8, eC int32
	var C, q, eD, ad, bl, bm, c9, eE, eF, eG, eH, eI, da, eJ, eK, eL int32
	var bn, bo, db, eM, eN, eO, eP, dc, eQ, dd, eR, eS, de, bp, L, ae int32
	var eT, eU, F, N, df, O, eV, eW, af, eX, eY, bq, eZ, dg, dh, e0 int32
	var e1, di, e2, dj, e3, e4, dk, e5, e6, dl, e7, dm, e8, e9, P, Q int32
	var dn, br, bs, fa, fb, fc, fd, s, t, do, i, k, l, j, n, o int32
	var p, fe, ff, fg, dp, dq, bt, fh, dr, fi, ds, dt, bu, fj, du, fk int32
	var fl, bv int32
	_ = d0
	g = 0
	dv = m.G0
	u = dv - 16
	m.G0 = u
	dw = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	dx = *(*int32)(unsafe.Add(b, uint32(dw)+4))
	if dx == g {
		goto d
	}
	dy = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	dz = *(*int32)(unsafe.Add(b, uint32(dy)+4))
	if dz == 0 {
		goto d
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l3|base.B2i32(l2 == bw)|base.B2i32(bx == l2) == bw {
		goto s
	}
	if l2 != 0 {
		goto d
	}
	by = 1
	if l3 != by {
		goto d
	}
	bz = *(*int32)(unsafe.Add(b, uint32(l5)))
	if bx == bz {
		b6 = by
		goto k
	}
	dC = *(*int32)(unsafe.Add(b, uint32(l4)))
	m.StepsLeft = a - 1
	dD = Fn6903(m, l0, l1, bz, dC, l6)
	b = m.M
	a = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bv = dD
l:
	m.G0 = u + 16
	m.StepsLeft = a
	return bv
b:
	m.StepsLeft = a - 1
	Fn8047(m, l)
	b = m.M
	a = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, o, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, p, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if j != 0 {
		goto t
	}
u:
	if i != 0 {
		goto v
	}
w:
	m.StepsLeft = a - 1
	Fn11740(m, n, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	bv = k
	goto l
f:
	T = G + l3
	U = T << 2
	m.StepsLeft = a - 1
	e = Fn11736(m, U, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn11736(m, U, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn11736(m, U+4, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn11736(m, U, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if c == 0 {
		goto x
	}
	V = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = V
	if base.B2i32(d == V)|(base.B2i32(e == V)|base.B2i32(f == V)) != 0 {
		s = g
		t = c
		goto c
	}
	D = l3 + aH
	if D == 0 {
		goto y
	}
	b7 = 0
	y = b7
	H = g
	aK = b7
	b8 = g
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d0 = base.B2i32(uint32(l3) <= uint32(H))
	if uint32(l3) <= uint32(H) {
		goto A
	}
	d1 = *(*int32)(unsafe.Add(b, uint32(l5+y)))
	E = d1
B:
	aL = 0
	aM = *(*int32)(unsafe.Add(b, uint32(E)+4))
	aN = aM - 1
	d2 = int32(*(*uint8)(unsafe.Add(b, uint32(E)+16)))
	if d2&4 != 0 {
		goto C
	}
	if aM == 0 {
		goto D
	}
	d4 = *(*int32)(unsafe.Add(b, uint32(E)))
	aY = *(*int32)(unsafe.Add(b, uint32(d4+aN<<2)))
	cr = 0
	cs = 16
	aZ = int32(uint32(aY) >> (uint(cs) % 32))
	if aZ != 0 {
		goto E
	}
	ct = cr
F:
	if aZ != 0 {
		goto G
	}
	a0 = aY
H:
	a1 = int32(uint32(a0) >> 8)
	if a1 != 0 {
		goto I
	}
	cu = 0
J:
	if a1 != 0 {
		goto K
	}
	a2 = a0
L:
	a3 = int32(uint32(a2) >> 4)
	if a3 != 0 {
		goto M
	}
	cv = 0
N:
	if a3 != 0 {
		goto O
	}
	a4 = a2
P:
	a5 = int32(uint32(a4) >> 2)
	if a5 != 0 {
		goto Q
	}
	cw = 0
R:
	if a5 != 0 {
		goto S
	}
	cx = a4
T:
	z = aN<<5 | base.B2i32(aY != cr) | ct | cu | cv | cw + base.B2i32(1 < uint32(cx))
m:
	if 1999 < uint32(z) {
		A = 6
		goto e
	}
	if 799 < uint32(z) {
		A = 5
		goto e
	}
	if 299 < uint32(z) {
		A = 4
		goto e
	}
	if 69 < uint32(z) {
		A = 3
		goto e
	}
	if 19 < uint32(z) {
		goto U
	}
	cy = 1
V:
	A = cy
e:
	*(*int32)(unsafe.Add(b, uint32(y+e))) = A
	cz = y + c
	*(*int32)(unsafe.Add(b, uint32(cz+4))) = 0
	if uint32(l3) <= uint32(H) {
		goto W
	}
	d5 = *(*int32)(unsafe.Add(b, uint32(l5+y)))
	cA = d5
X:
	cB = y + f
	m.StepsLeft = a - 1
	cC = Fn6899(m, cA, A, cB)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(cz))) = cC
	if cC == 0 {
		goto n
	}
	cD = 1
	cE = int32(int64(cD<<(uint(A-cD)%32)) + int64(b8))
	cF = *(*int32)(unsafe.Add(b, uint32(cB)))
	if uint32(aK) < uint32(cF) {
		goto Y
	}
	a6 = aK
Z:
	cG = H + 1
	if D != cG {
		y = y + 4
		H = cG
		aK = a6
		b8 = cE
		goto z
	}
	B = a6
	a7 = cE
aa:
	if G == 0 {
		K = T
		ab = B
		goto g
	}
	if x == 0 {
		goto ab
	}
	cJ = 0
	*(*int32)(unsafe.Add(b, uint32(u)+12)) = cJ
	if aG == cJ {
		goto ac
	}
	X = l3 << 2
	cL = *(*int32)(unsafe.Add(b, uint32(x)+12))
	*(*int32)(unsafe.Add(b, uint32(e+X))) = cL
	m.StepsLeft = a - 1
	w = Fn6899(m, l2, cL, u+12)
	b = m.M
	a = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if w == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(b, uint32(u)+12))
	if uint32(Y) <= uint32(B) {
		goto ad
	}
	if uint32(Y) < uint32(G*r) {
		goto ae
	}
	I = T
af:
	if uint32(l3) < uint32(I) {
		goto ag
	}
	cZ = B
ah:
	m.StepsLeft = a - 1
	Fn11740(m, w, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	K = I
	ab = cZ
g:
	ac = 0
	c0 = a7 << 2
	m.StepsLeft = a - 1
	h = Fn11736(m, c0+4, 8993003, ac)
	b = m.M
	a = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if h == 0 {
		s = ac
		t = c
		goto c
	}
	c1 = 0
	c2 = h + c0
	*(*int32)(unsafe.Add(b, uint32(c2))) = c1
	if D != 0 {
		goto ai
	}
	c7 = h
aj:
	if c2 != c7 {
		goto ak
	}
	C = 0
	m.StepsLeft = a - 1
	q = Fn8050(m, l0)
	b = m.M
	a = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if q == 0 {
		goto al
	}
	if D != 0 {
		goto am
	}
an:
	eQ = *(*int32)(unsafe.Add(b, uint32(l0)))
	dd = *(*int32)(unsafe.Add(b, uint32(eQ)+112))
	if dd == 0 {
		i = h
		k = C
		l = q
		j = c
		n = d
		o = e
		p = f
		goto b
	}
	m.StepsLeft = a - 1
	eR = m.T0[dd].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, a7, h, l6)
	b = m.M
	a = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR == 0 {
		i = h
		k = C
		l = q
		j = c
		n = d
		o = e
		p = f
		goto b
	}
	de = ab - 1
	if 0 <= de {
		goto ao
	}
ap:
	m.StepsLeft = a - 1
	fa = Fn8063(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa != 0 {
		goto h
	}
	i = h
	k = 0
	l = q
	j = c
	n = d
	o = e
	p = f
	goto b
k:
	x = g
	aF = g
	aG = b6
	r = g
	aH = g
	aI = g
	aJ = g
	G = 0
	goto f
d:
	if l2 == 0 {
		goto aq
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if R == 0 {
		goto ar
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if v == 0 {
		goto i
	}
	dI = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if dI == 0 {
		goto i
	}
	dJ = *(*int32)(unsafe.Add(b, uint32(v)+16))
	dK = *(*int32)(unsafe.Add(b, uint32(dJ)))
	m.StepsLeft = a - 1
	dL = Fn8062(m, l0, R, dK, l6)
	b = m.M
	a = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL != 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(b, uint32(v)+4))
	ag = 0
	ah = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	ai = ah - 1
	dN = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if dN&4 != 0 {
		goto as
	}
	if ah == 0 {
		goto at
	}
	dP = *(*int32)(unsafe.Add(b, uint32(l2)))
	at = *(*int32)(unsafe.Add(b, uint32(dP+ai<<2)))
	bU = 0
	bV = 16
	au = int32(uint32(at) >> (uint(bV) % 32))
	if au != 0 {
		goto au
	}
	bW = bU
av:
	if au != 0 {
		goto aw
	}
	av = at
ax:
	aw = int32(uint32(av) >> 8)
	if aw != 0 {
		goto ay
	}
	bX = 0
az:
	if aw != 0 {
		goto aA
	}
	ax = av
aB:
	ay = int32(uint32(ax) >> 4)
	if ay != 0 {
		goto aC
	}
	bY = 0
aD:
	if ay != 0 {
		goto aE
	}
	az = ax
aF:
	aA = int32(uint32(az) >> 2)
	if aA != 0 {
		goto aG
	}
	bZ = 0
aH:
	if aA != 0 {
		goto aI
	}
	b0 = az
aJ:
	aB = ai<<5 | base.B2i32(at != bU) | bW | bX | bY | bZ + base.B2i32(1 < uint32(b0))
o:
	dQ = base.I32_div_u_s(aB, bB)
	dR = *(*int32)(unsafe.Add(b, uint32(v)+20))
	aC = *(*int32)(unsafe.Add(b, uint32(v)+8))
	dS = *(*int32)(unsafe.Add(b, uint32(v)+12))
	b1 = dS - 1
	if dR == aC<<(uint(b1)%32) {
		goto aK
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8596409)
	b = m.M
	a = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	b4 = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786691, b4, b4)
	b = m.M
	a = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
aL:
	i = 0
	k = g
	l = g
	j = g
	n = g
	o = g
	p = g
	goto b
s:
	m.StepsLeft = a - 1
	dA = Fn6903(m, l0, l1, l2, 0, l6)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB == 0 {
		bv = dA
		goto l
	}
a:
	m.StepsLeft = a
	return 0
aq:
	b6 = 1
	goto k
ar:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8596409)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bA = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 113, bA, bA)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto aL
i:
	b5 = 0
	aE = 1
	x = b5
	aF = aE
	aG = b5
	r = g
	aH = aE
	aI = g
	aJ = R
	G = aE
	goto f
as:
	bC = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if 0 < bC {
		goto aM
	}
	bS = ag
aN:
	if ah != 0 {
		goto aO
	}
	bT = 0
aP:
	aB = bT
	goto o
aM:
	dO = *(*int32)(unsafe.Add(b, uint32(l2)))
	aj = dO
	S = ai
	bD = ag
	bE = bC
	bF = ag
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if S != 0 {
		goto aR
	}
	ak = -1
aS:
	bG = 0
	bH = 16
	al = *(*int32)(unsafe.Add(b, uint32(aj)))
	am = int32(uint32(al) >> (uint(bH) % 32))
	if am != 0 {
		goto aT
	}
	bI = bG
aU:
	bJ = 0
	if am != 0 {
		goto aV
	}
	an = al
aW:
	ao = int32(uint32(an) >> 8)
	if ao != 0 {
		goto aX
	}
	bK = bJ
aY:
	if ao != 0 {
		goto aZ
	}
	ap = an
a0:
	aq = int32(uint32(ap) >> 4)
	if aq != 0 {
		goto a1
	}
	bL = 0
a2:
	if aq != 0 {
		goto a3
	}
	ar = ap
a4:
	as = int32(uint32(ar) >> 2)
	if as != 0 {
		goto a5
	}
	bM = 0
a6:
	if as != 0 {
		goto a7
	}
	bN = ar
a8:
	if S != 0 {
		goto a9
	}
	bO = bI | base.B2i32(al != bJ) | bK | bL | bM + base.B2i32(1 < uint32(bN))
ba:
	bP = (ak^-1)&32 + bD + bO
	bQ = 1
	bR = bE - bQ
	if bR != 0 {
		aj = aj + 4
		S = S - bQ
		bD = bP
		bE = bR
		bF = ak
		goto aQ
	}
	bS = bP
	goto aN
aR:
	ak = bF
	goto aS
aT:
	bI = bH
	goto aU
aV:
	an = am
	goto aW
aX:
	bK = 8
	goto aY
aZ:
	ap = ao
	goto a0
a1:
	bL = 4
	goto a2
a3:
	ar = aq
	goto a4
a5:
	bM = 2
	goto a6
a7:
	bN = as
	goto a8
a9:
	bO = bG
	goto ba
aO:
	bT = bS
	goto aP
at:
	aB = 0
	goto o
au:
	bW = bV
	goto av
aw:
	av = au
	goto ax
ay:
	bX = 8
	goto az
aA:
	ax = aw
	goto aB
aC:
	bY = 4
	goto aD
aE:
	az = ay
	goto aF
aG:
	bZ = 2
	goto aH
aI:
	b0 = aA
	goto aJ
aK:
	aD = 1
	b2 = dQ + aD
	if uint32(b2) < uint32(aC) {
		goto bb
	}
	b3 = aC
bc:
	x = v
	aF = g
	aG = aD
	r = bB
	aH = g
	aI = aD << (uint(b1) % 32)
	aJ = R
	G = b3
	goto f
bb:
	b3 = b2
	goto bc
c:
	do = 0
	i = do
	k = do
	l = s
	j = t
	n = d
	o = e
	p = f
	goto b
x:
	s = g
	t = 0
	goto c
n:
	s = 0
	t = c
	goto c
y:
	B = 0
	a7 = g
	goto aa
A:
	E = l2
	goto B
C:
	b9 = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if 0 < b9 {
		goto bd
	}
	cp = aL
be:
	if aM != 0 {
		goto bf
	}
	cq = 0
bg:
	z = cq
	goto m
bd:
	d3 = *(*int32)(unsafe.Add(b, uint32(E)))
	aO = d3
	W = aN
	ca = aL
	cb = b9
	cc = aL
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W != 0 {
		goto bi
	}
	aP = -1
bj:
	cd = 0
	ce = 16
	aQ = *(*int32)(unsafe.Add(b, uint32(aO)))
	aR = int32(uint32(aQ) >> (uint(ce) % 32))
	if aR != 0 {
		goto bk
	}
	cf = cd
bl:
	cg = 0
	if aR != 0 {
		goto bm
	}
	aS = aQ
bn:
	aT = int32(uint32(aS) >> 8)
	if aT != 0 {
		goto bo
	}
	ch = cg
bp:
	if aT != 0 {
		goto bq
	}
	aU = aS
br:
	aV = int32(uint32(aU) >> 4)
	if aV != 0 {
		goto bs
	}
	ci = 0
bt:
	if aV != 0 {
		goto bu
	}
	aW = aU
bv:
	aX = int32(uint32(aW) >> 2)
	if aX != 0 {
		goto bw
	}
	cj = 0
bx:
	if aX != 0 {
		goto by
	}
	ck = aW
bz:
	if W != 0 {
		goto bA
	}
	cl = cf | base.B2i32(aQ != cg) | ch | ci | cj + base.B2i32(1 < uint32(ck))
bB:
	cm = (aP^-1)&32 + ca + cl
	cn = 1
	co = cb - cn
	if co != 0 {
		aO = aO + 4
		W = W - cn
		ca = cm
		cb = co
		cc = aP
		goto bh
	}
	cp = cm
	goto be
bi:
	aP = cc
	goto bj
bk:
	cf = ce
	goto bl
bm:
	aS = aR
	goto bn
bo:
	ch = 8
	goto bp
bq:
	aU = aT
	goto br
bs:
	ci = 4
	goto bt
bu:
	aW = aV
	goto bv
bw:
	cj = 2
	goto bx
by:
	ck = aX
	goto bz
bA:
	cl = cd
	goto bB
bf:
	cq = cp
	goto bg
D:
	z = 0
	goto m
E:
	ct = cs
	goto F
G:
	a0 = aZ
	goto H
I:
	cu = 8
	goto J
K:
	a2 = a1
	goto L
M:
	cv = 4
	goto N
O:
	a4 = a3
	goto P
Q:
	cw = 2
	goto R
S:
	cx = a5
	goto T
U:
	cy = 2
	goto V
W:
	cA = l2
	goto X
Y:
	a6 = cF
	goto Z
ab:
	if aF != 0 {
		K = T
		ab = B
		goto g
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	cH = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, cH, 8596409)
	b = m.M
	a = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cI = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786691, cI, cI)
	b = m.M
	a = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	s = cH
	t = c
	goto c
ac:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8596409)
	b = m.M
	a = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	cK = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786691, cK, cK)
	b = m.M
	a = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	s = 0
	t = c
	goto c
ad:
	*(*int32)(unsafe.Add(b, uint32(X+c))) = w
	*(*int32)(unsafe.Add(b, uint32(X+f))) = Y
	ee = *(*int32)(unsafe.Add(b, uint32(x)+16))
	*(*int32)(unsafe.Add(b, uint32(X+d))) = ee
	cM = l3 + 1
	*(*int32)(unsafe.Add(b, uint32(c+cM<<2))) = 0
	K = cM
	ab = B
	goto g
ae:
	cN = base.I32_div_u_s(Y+r-1, r)
	ef = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if !(uint32(ef) < uint32(cN)) {
		I = cN + l3
		goto af
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8596409)
	b = m.M
	a = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cO = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786691, cO, cO)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, w, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	s = 0
	t = c
	goto c
ag:
	cP = 2
	a8 = l3 << (uint(cP) % 32)
	ek = *(*int32)(unsafe.Add(b, uint32(x)+16))
	a9 = c + a8
	J = a8 + f
	Z = ek
	ba = a8 + d
	bb = l3
	bc = w
	bd = B
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bb) < uint32(I-1) {
		goto bD
	}
	cS = *(*int32)(unsafe.Add(b, uint32(u)+12))
	*(*int32)(unsafe.Add(b, uint32(J))) = cS
	cT = cS
bE:
	cU = a9 + 4
	cV = 0
	*(*int32)(unsafe.Add(b, uint32(cU))) = cV
	m.StepsLeft = a - 1
	be = Fn11736(m, cT, 8993003, cV)
	b = m.M
	a = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a9))) = be
	if be == 0 {
		goto bF
	}
	aa = *(*int32)(unsafe.Add(b, uint32(J)))
	if aa != 0 {
		goto bG
	}
bH:
	er = *(*int32)(unsafe.Add(b, uint32(Z)))
	if er == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(b, uint32(ba))) = Z
	if uint32(bd) < uint32(aa) {
		goto bJ
	}
	bf = bd
bK:
	cX = 4
	cY = bb + 1
	if I != cY {
		a9 = cU
		J = J + cX
		Z = Z + aI<<(uint(cP)%32)
		ba = ba + cX
		bb = cY
		bc = bc + r
		bd = bf
		goto bC
	}
	cZ = bf
	goto ah
bD:
	*(*int32)(unsafe.Add(b, uint32(J))) = r
	cQ = *(*int32)(unsafe.Add(b, uint32(u)+12))
	if !(uint32(cQ) < uint32(r)) {
		*(*int32)(unsafe.Add(b, uint32(u)+12)) = cQ - r
		cT = r
		goto bE
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8596409)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cR = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786691, cR, cR)
	b = m.M
	a = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, w, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	s = 0
	t = c
	goto c
bF:
	m.StepsLeft = a - 1
	Fn11740(m, w, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	s = 0
	t = c
	goto c
bG:
	base.MemoryCopy(m, be, bc, aa)
	goto bH
bI:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8596409)
	b = m.M
	a = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cW = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786691, cW, cW)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, w, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	s = 0
	t = c
	goto c
bJ:
	bf = aa
	goto bK
ai:
	bg = h
	bh = c1
bL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c3 = bh << 2
	*(*int32)(unsafe.Add(b, uint32(d+c3))) = bg
	bi = bg
	bj = 1
bM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	c4 = Fn8050(m, l0)
	b = m.M
	a = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(bi))) = c4
	if c4 == 0 {
		goto bN
	}
	bk = bi + 4
	ez = *(*int32)(unsafe.Add(b, uint32(c3+e)))
	c5 = 1
	if int32(uint32(bj)>>(uint(ez-c5)%32)) == 0 {
		bi = bk
		bj = bj + c5
		goto bM
	}
	c6 = bh + 1
	if c6 != D {
		bg = bk
		bh = c6
		goto bL
	}
	c7 = bk
	goto aj
bN:
	i = h
	k = 0
	l = ac
	j = c
	n = d
	o = e
	p = f
	goto b
ak:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8596409)
	b = m.M
	a = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	c8 = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786691, c8, c8)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	i = h
	k = 0
	l = ac
	j = c
	n = d
	o = e
	p = f
	goto b
al:
	i = h
	k = C
	l = 0
	j = c
	n = d
	o = e
	p = f
	goto b
am:
	ad = 0
bO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = ad << 2
	bm = *(*int32)(unsafe.Add(b, uint32(d+bl)))
	c9 = *(*int32)(unsafe.Add(b, uint32(bm)))
	if uint32(ad) < uint32(l3) {
		goto bP
	}
	m.StepsLeft = a - 1
	eH = Fn8051(m, c9, aJ)
	b = m.M
	a = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH == 0 {
		i = h
		k = C
		l = q
		j = c
		n = d
		o = e
		p = f
		goto b
	}
bQ:
	da = *(*int32)(unsafe.Add(b, uint32(bl+e)))
	if uint32(da) < 2 {
		goto p
	}
	eJ = *(*int32)(unsafe.Add(b, uint32(bm)))
	m.StepsLeft = a - 1
	eK = Fn8069(m, l0, q, eJ, l6)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if eK == 0 {
		i = h
		k = C
		l = q
		j = c
		n = d
		o = e
		p = f
		goto b
	}
	bn = bm
	bo = 2
bR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	db = bn + 4
	eM = *(*int32)(unsafe.Add(b, uint32(db)))
	eN = *(*int32)(unsafe.Add(b, uint32(bn)))
	m.StepsLeft = a - 1
	eO = Fn8068(m, l0, eM, eN, q, l6)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if eO != 0 {
		goto bS
	}
	i = h
	k = C
	l = q
	j = c
	n = d
	o = e
	p = f
	goto b
bP:
	eE = *(*int32)(unsafe.Add(b, uint32(l4+bl)))
	m.StepsLeft = a - 1
	eF = Fn8051(m, c9, eE)
	b = m.M
	a = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF != 0 {
		goto bQ
	}
	i = h
	k = C
	l = q
	j = c
	n = d
	o = e
	p = f
	goto b
p:
	dc = ad + 1
	if dc != D {
		ad = dc
		goto bO
	}
	goto an
bS:
	if int32(uint32(bo)>>(uint(da-1)%32)) == 0 {
		bn = db
		bo = bo + 1
		goto bR
	}
	goto p
h:
	i = h
	k = 1
	l = q
	j = c
	n = d
	o = e
	p = f
	goto b
bT:
	if br == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	fc = Fn8070(m, l0, l1, l6)
	b = m.M
	a = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if fc != 0 {
		goto h
	}
	i = h
	k = 0
	l = q
	j = c
	n = d
	o = e
	p = f
	goto b
ao:
	bp = 0
	L = de
	ae = 1
bU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ae != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	eT = Fn8069(m, l0, l1, l1, l6)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT != 0 {
		goto q
	}
	i = h
	k = 0
	l = q
	j = c
	n = d
	o = e
	p = f
	goto b
bV:
	if bs == 0 {
		goto bT
	}
	goto ap
q:
	if K != 0 {
		goto bW
	}
	br = bp
	bs = ae
bX:
	if 0 < L {
		bp = br
		L = L - 1
		ae = bs
		goto bU
	}
	goto bV
bW:
	F = bp
	N = 0
	df = K
	O = ae
bY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eV = *(*int32)(unsafe.Add(b, uint32(N+f)))
	if uint32(eV) <= uint32(L) {
		P = F
		Q = O
		goto j
	}
	eW = *(*int32)(unsafe.Add(b, uint32(N+c)))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(eW+L))))
	if af == 0 {
		P = F
		Q = O
		goto j
	}
	if int32(uint32(af&128)>>7) != F {
		goto bZ
	}
	bq = F
b0:
	eZ = *(*int32)(unsafe.Add(b, uint32(N+d)))
	dg = base.I32_extend8_s(af) >> 7
	dh = *(*int32)(unsafe.Add(b, uint32(eZ+(af^dg-dg)&254<<1)))
	if O != 0 {
		goto b1
	}
	dm = 0
	m.StepsLeft = a - 1
	e8 = Fn8068(m, l0, l1, l1, dh, l6)
	b = m.M
	a = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if e8 == 0 {
		i = h
		k = dm
		l = q
		j = c
		n = d
		o = e
		p = f
		goto b
	}
	P = bq
	Q = dm
j:
	dn = df - 1
	if dn != 0 {
		F = P
		N = N + 4
		df = dn
		O = Q
		goto bY
	}
	br = P
	bs = Q
	goto bX
bZ:
	if O != 0 {
		goto b2
	}
	m.StepsLeft = a - 1
	eX = Fn8070(m, l0, l1, l6)
	b = m.M
	a = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if eX == 0 {
		i = h
		k = 0
		l = q
		j = c
		n = d
		o = e
		p = f
		goto b
	}
b2:
	bq = base.B2i32(F == 0)
	goto b0
b1:
	m.StepsLeft = a - 1
	e0 = Fn8051(m, l1, dh)
	b = m.M
	a = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 == 0 {
		goto b3
	}
	di = 0
	e2 = *(*int32)(unsafe.Add(b, uint32(l0)))
	dj = *(*int32)(unsafe.Add(b, uint32(e2)+208))
	if dj != 0 {
		goto b4
	}
	dk = 1
b5:
	if dk != 0 {
		P = bq
		Q = di
		goto j
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8596409)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	dl = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 163, dl, dl)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	i = h
	k = di
	l = q
	j = c
	n = d
	o = e
	p = f
	goto b
b3:
	i = h
	k = 0
	l = q
	j = c
	n = d
	o = e
	p = f
	goto b
b4:
	m.StepsLeft = a - 1
	e3 = m.T0[dj].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l6)
	b = m.M
	a = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	dk = e3
	goto b5
t:
	dp = *(*int32)(unsafe.Add(b, uint32(j)))
	if dp != 0 {
		goto b6
	}
b7:
	m.StepsLeft = a - 1
	Fn11740(m, j, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto u
b6:
	dq = dp
	bt = j + 4
b8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn11740(m, dq, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(b, uint32(bt)))
	if dr != 0 {
		dq = dr
		bt = bt + 4
		goto b8
	}
	goto b7
v:
	ds = *(*int32)(unsafe.Add(b, uint32(i)))
	if ds != 0 {
		goto b9
	}
r:
	m.StepsLeft = a - 1
	Fn11740(m, i, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto w
b9:
	dt = ds
	bu = i + 4
ca:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn8048(m, dt)
	b = m.M
	a = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(b, uint32(bu)))
	if du != 0 {
		dt = du
		bu = bu + 4
		goto ca
	}
	goto r
	goto r
}
func Fn7308(m *base.Module, l0 int32) {
	a := m.M
	var ab, V, o, bp, ac, p, ad, W, ae, af, ag, ah, ai, aj int32
	var q, f, bq, br, l, X, ak, c, al, b, r, bs, s, d, t, g int64
	var bt, n, bu, u, v, h, bv, bw, w, i, bx, O, x, j, by, bz int64
	var G, y, k, am, an, e, bA, bB, ao, ap, aq, ar, as, at, bC, bD int64
	var H, au, av, aw, ax, z, bE, bF, ay, az, aA, aB, A, aC, aD, aE int64
	var aF, bG, bH, aG, aH, aI, aJ, B, C, aK, aL, aM, aN, bI, bJ, bK int64
	var aO, aP, D, aQ, aR, aS, aT, aU, aV, E, bL, bM, bN, aW, aX, aY int64
	var aZ, bO, bP, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, Y, F, P, bQ, I, bf, bR, bS, bg, Z, bT, Q, bU, bh int64
	var bi, bV, J, bj, bW, bX, bk, bl, bY, K, bZ, bm, b0, bn, b1, R int64
	var b2, b3, L, b4, b5, b6, S, b7, b8, T, b9, ca, N, cb, cc, cd int64
	var U, ce, cf, bo, aa, cg, ch, ci, cj int64
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	V = 5
	o = 2097151
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	q = base.I64_extend_i32_u(int32(uint32(bp) >> 3))
	f = -683901
	bq = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+42)))
	br = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	l = 16
	X = 2031616
	ak = q*f + (bq | br<<(uint(l)%64)&X)
	c = -1048576
	al = ak - c
	b = 21
	r = base.I64_extend_i32_u(int32(uint32(ab)>>(uint(V)%32))&o) + al>>(uint(b)%64)
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+49)))
	s = 7
	d = 2097151
	t = int64(uint64(bs)>>(uint(s)%64)) & d
	g = -997805
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+23))
	p = 24
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	n = 8
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	u = 2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	W = 4
	v = base.I64_extend_i32_u(int32(uint32(ad)>>(uint(W)%32)) & o)
	h = 654183
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	w = int64(uint64(base.I64_extend_i32_u(int32(uint32(ab)>>(uint(p)%32)))|bv<<(uint(n)%64)|bw<<(uint(l)%64))>>(uint(u)%64)) & d
	i = 136657
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+57)))
	O = 6
	x = int64(uint64(bx)>>(uint(O)%64)) & d
	j = 666643
	by = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	G = 1
	y = int64(uint64(base.I64_extend_i32_u(int32(uint32(ad)>>(uint(p)%32)))|by<<(uint(n)%64)|bz<<(uint(l)%64))>>(uint(G)%64)) & d
	k = 470296
	am = t*g + int64(uint64(base.I64_extend_i32_u(int32(uint32(ac)>>(uint(p)%32)))|bt<<(uint(n)%64)|bu<<(uint(l)%64))>>(uint(u)%64))&d + v*h + w*i + x*j + y*k
	an = am - c
	e = -2097152
	bA = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+21)))
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	ao = t*k + (bA | bB<<(uint(l)%64)&X) + v*j + w*h
	ap = ao - c
	aq = base.I64_extend_i32_u(int32(uint32(ac)>>(uint(V)%32))&o) + t*h + v*k + w*g + y*j + int64(uint64(ap)>>(uint(b)%64))
	ar = aq - c
	as = r*f + am - an&e + ar>>(uint(b)%64)
	at = as - c
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	H = 3
	af = 6
	au = base.I64_extend_i32_u(int32(uint32(ae)>>(uint(af)%32))&o) + q*g + x*i + y*f
	av = au - c
	aw = q*i + int64(uint64(base.I64_extend_i32_u(int32(uint32(ae)>>(uint(p)%32)))|bC<<(uint(n)%64)|bD<<(uint(l)%64))>>(uint(H)%64)) + x*f + av>>(uint(b)%64)
	ax = aw - c
	z = ak - al&e + ax>>(uint(b)%64)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+15))
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	ay = base.I64_extend_i32_u(int32(uint32(ag)>>(uint(af)%32))&o) + w*j
	az = ay - c
	aA = t*j + int64(uint64(base.I64_extend_i32_u(int32(uint32(ag)>>(uint(p)%32)))|bE<<(uint(n)%64)|bF<<(uint(l)%64))>>(uint(H)%64)) + w*k + int64(uint64(az)>>(uint(b)%64))
	aB = aA - c
	A = aw - ax&e
	aC = ao - ap&17592183947264 + int64(uint64(aB)>>(uint(b)%64)) + r*g + z*i + A*f
	aD = aC - c
	aE = aq + r*i - ar&e + z*f + aD>>(uint(b)%64)
	aF = aE - c
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+31))
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	aG = base.I64_extend_i32_u(int32(uint32(ah)>>(uint(W)%32))&o) + t*f + v*i + q*k + x*h + y*g
	aH = aG - c
	aI = v*f + int64(uint64(base.I64_extend_i32_u(int32(uint32(ah)>>(uint(p)%32)))|bG<<(uint(n)%64)|bH<<(uint(l)%64))>>(uint(G)%64))&d + q*h + x*g + y*i + aH>>(uint(b)%64)
	aJ = aI - c
	B = au - av&e + aJ>>(uint(b)%64)
	C = aI - aJ&e
	aK = ay - az&8796090925056 + r*k + z*h + A*g + B*i + C*f
	aL = aK - c
	aM = aA - aB&9223372036852678656 + r*h + z*g + A*i + B*f + aL>>(uint(b)%64)
	aN = aM - c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+10))
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+28)))
	aO = t*i + int64(uint64(bK)>>(uint(s)%64))&d + v*g + w*f + q*j + x*k + y*h + an>>(uint(b)%64)
	aP = aO - c
	D = aG - aH&e + aP>>(uint(b)%64)
	aQ = base.I64_extend_i32_u(int32(uint32(ai)>>(uint(W)%32))&o) + z*j + A*k + B*h + C*g + D*i
	aR = aQ - c
	aS = r*j + int64(uint64(base.I64_extend_i32_u(int32(uint32(ai)>>(uint(p)%32)))|bI<<(uint(n)%64)|bJ<<(uint(l)%64))>>(uint(G)%64))&d + z*k + A*h + B*g + C*i + D*f + aR>>(uint(b)%64)
	aT = aS - c
	aU = aO - aP&e + at>>(uint(b)%64)
	aV = aU - c
	E = aV >> (uint(b) % 64)
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+7)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2))
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	aW = B*j + int64(uint64(base.I64_extend_i32_u(int32(uint32(aj)>>(uint(p)%32)))|bM<<(uint(n)%64)|bN<<(uint(l)%64))>>(uint(u)%64))&d + C*k + D*h
	aX = aW - c
	aY = A*j + int64(uint64(bL)>>(uint(s)%64))&d + B*k + C*h + D*g + aX>>(uint(b)%64)
	aZ = aY - c
	bO = int64(*(*uint16)(unsafe.Add(a, uint32(l0))))
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	a0 = D*j + (bO | bP<<(uint(l)%64)&X)
	a1 = a0 - c
	a2 = base.I64_extend_i32_u(int32(uint32(aj)>>(uint(V)%32))&o) + C*j + D*k + a1>>(uint(b)%64)
	a3 = a2 - c
	a4 = a0 - a1&e + E*j
	a5 = E*k + a2 - a3&e + a4>>(uint(b)%64)
	a6 = E*h + aW - aX&e + a3>>(uint(b)%64) + a5>>(uint(b)%64)
	a7 = aY + E*g - aZ&e + a6>>(uint(b)%64)
	a8 = E*i + aQ - aR&e + aZ>>(uint(b)%64) + a7>>(uint(b)%64)
	a9 = aS + E*f - aT&e + a8>>(uint(b)%64)
	ba = aK - aL&e + aT>>(uint(b)%64) + a9>>(uint(b)%64)
	bb = aM - aN&e + ba>>(uint(b)%64)
	bc = aC - aD&e + aN>>(uint(b)%64) + bb>>(uint(b)%64)
	bd = aE - aF&e + bc>>(uint(b)%64)
	be = as - at&e + aF>>(uint(b)%64) + bd>>(uint(b)%64)
	Y = be>>(uint(b)%64) + (aU - aV&e)
	F = Y >> (uint(b) % 64)
	P = F*j + a4&d
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	bQ = int64(uint64(P) >> (uint(n) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bQ)
	I = F*k + a5&d + P>>(uint(b)%64)
	bf = 11
	bR = int64(uint64(I) >> (uint(bf) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bR)
	bS = int64(uint64(I) >> (uint(H) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(bS)
	bg = 31
	Z = 5
	bT = int64(uint64(P)>>(uint(l)%64))&bg | I<<(uint(Z)%64)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(bT)
	Q = F*h + a6&d + I>>(uint(b)%64)
	bU = int64(uint64(Q) >> (uint(O) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(bU)
	bh = 1572864
	bi = 19
	bV = Q<<(uint(u)%64) | int64(uint64(I&bh)>>(uint(bi)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(bV)
	J = F*g + a7&d + Q>>(uint(b)%64)
	bj = 9
	bW = int64(uint64(J) >> (uint(bj) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bW)
	bX = int64(uint64(J) >> (uint(G) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bX)
	bk = 2080768
	bl = 14
	bY = J<<(uint(s)%64) | int64(uint64(Q&bk)>>(uint(bl)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(bY)
	K = F*i + a8&d + J>>(uint(b)%64)
	bZ = int64(uint64(K) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bZ)
	bm = 4
	b0 = int64(uint64(K) >> (uint(bm) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(b0)
	bn = 17
	b1 = K<<(uint(bm)%64) | int64(uint64(J&1966080)>>(uint(bn)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(b1)
	R = F*f + a9&d + K>>(uint(b)%64)
	b2 = int64(uint64(R) >> (uint(s) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(b2)
	b3 = R<<(uint(G)%64) | int64(uint64(K&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(b3)
	L = ba&d + R>>(uint(b)%64)
	b4 = int64(uint64(L) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(b4)
	b5 = int64(uint64(L) >> (uint(u) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(b5)
	b6 = L<<(uint(O)%64) | int64(uint64(R&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(b6)
	S = bb&d + L>>(uint(b)%64)
	b7 = int64(uint64(S) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(b7)
	b8 = int64(uint64(S) >> (uint(Z) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(b8)
	T = bc&d + S>>(uint(b)%64)
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(T)
	b9 = S<<(uint(H)%64) | int64(uint64(L&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(b9)
	ca = int64(uint64(T) >> (uint(n) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(ca)
	N = bd&d + T>>(uint(b)%64)
	cb = int64(uint64(N) >> (uint(bf) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(cb)
	cc = int64(uint64(N) >> (uint(H) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(cc)
	cd = int64(uint64(T)>>(uint(l)%64))&bg | N<<(uint(Z)%64)
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(cd)
	U = be&d + N>>(uint(b)%64)
	ce = int64(uint64(U) >> (uint(O) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ce)
	cf = U<<(uint(u)%64) | int64(uint64(N&bh)>>(uint(bi)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(cf)
	bo = U >> (uint(b) % 64)
	aa = bo + Y&d
	cg = int64(uint64(aa) >> (uint(bn) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(cg)
	ch = int64(uint64(aa) >> (uint(bj) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(ch)
	ci = aa<<(uint(s)%64) | int64(uint64(U&bk)>>(uint(bl)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ci)
	cj = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(bo)+base.I32_wrap_i64(Y)) >> 1))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(cj)
	return
}
func Fn7344(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var aC, b, j, v, k, l, n, i int32
	var aD, aE, w, d, aF, aG, x, c, aH, aI, y, z, aJ, aK, A, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, o, aV, aW, p, aX, aY, q int64
	var aZ, a0, r, a1, a2, B, a3, a4, s, a5, a6, t, a7, a8, C, D int64
	var E, F, G, H, I, a9, ba, e, J, bb, bc, K, bd, be, L, N int64
	var bf, bg, u, O, bh, bi, P, bj, bk, bl, bm, bn, bo, Q, R, S int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, T, bD int64
	var bE, U, V, W, X, Y, Z, aa, ab, bF, g, ac, h, bG, ad, ae int64
	var bH, af, ag, bI, ah, bJ, ai, aj, bK, ak, al, bL, am, an, ao, ap int64
	var bM, aq, ar, as, bN, bO, bP, bQ, bR, bS, bT, at, bU, au, av, aw int64
	var ax, ay, az, aA, aB int64
	aC = m.G0
	b = aC - 256
	m.G0 = b
	j = -64
	m.StepsLeft = f - 1
	Fn7329(m, b-j, l1)
	a = m.M
	f = m.StepsLeft
	v = 192
	k = b + v
	m.StepsLeft = f - 1
	Fn7329(m, k, l1-j)
	a = m.M
	f = m.StepsLeft
	aD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	w = aD + aE
	d = 72057594037927935
	aF = *(*int64)(unsafe.Add(a, uint32(b)+240))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	x = aF + aG
	c = 56
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w&d + int64(uint64(x)>>(uint(c)%64))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	y = aH + aI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x&d + int64(uint64(y)>>(uint(c)%64))
	z = int64(uint64(w) >> (uint(c) % 64))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	A = z + (aJ + aK)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y&d + int64(uint64(A)>>(uint(c)%64))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+192))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+200))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+208))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+216))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	o = aT + aU
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = o
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	p = aV + aW
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = p
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	q = aX + aY
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = q
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	r = aZ + a0
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = r
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	B = a1 + a2
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = B
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+104))
	s = a3 + a4
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = s
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	t = a5 + a6
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = t
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = t&d + int64(uint64(s)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = r&d + int64(uint64(q)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = q&d + int64(uint64(p)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = p&d + int64(uint64(o)>>(uint(c)%64))
	C = a7 + a8
	D = int64(uint64(C) >> (uint(c) % 64))
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = D + o&d
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = C&d + int64(uint64(t)>>(uint(c)%64))
	E = D + B
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = s&d + int64(uint64(E)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = E&d + int64(uint64(r)>>(uint(c)%64))
	F = aR + aS
	G = aP + aQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F&d + int64(uint64(G)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A&d + int64(uint64(F)>>(uint(c)%64))
	H = aN + aO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G&d + int64(uint64(H)>>(uint(c)%64))
	I = aL + aM
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H&d + int64(uint64(I)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = I&d + z
	l = 128
	n = b + l
	i = l0 + v
	m.StepsLeft = f - 1
	Fn7329(m, n, i)
	a = m.M
	f = m.StepsLeft
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+56))
	e = 144115188075855870
	J = a9 - ba + e
	bb = *(*int64)(unsafe.Add(a, uint32(b)+176))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	K = bb - bc + e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J&d + int64(uint64(K)>>(uint(c)%64))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+168))
	be = *(*int64)(unsafe.Add(a, uint32(b)+40))
	L = bd - be + e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K&d + int64(uint64(L)>>(uint(c)%64))
	N = int64(uint64(J) >> (uint(c) % 64))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+160))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	u = 144115188075855868
	O = N + (bf - bg) + u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L&d + int64(uint64(O)>>(uint(c)%64))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	P = bh - bi + e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O&d + int64(uint64(P)>>(uint(c)%64))
	bj = *(*int64)(unsafe.Add(a, uint32(b)))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+128))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+136))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+144))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Q = bn - bo + e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P&d + int64(uint64(Q)>>(uint(c)%64))
	R = bm - bl + e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q&d + int64(uint64(R)>>(uint(c)%64))
	S = bk - bj + e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R&d + int64(uint64(S)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N + S&d
	bp = *(*int64)(unsafe.Add(a, uint32(b)+64))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	br = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+200))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+80))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+208))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+216))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+96))
	by = *(*int64)(unsafe.Add(a, uint32(b)+224))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+232))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	T = bB - bC + e
	bD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	U = bD - bE + e
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = T&d + int64(uint64(U)>>(uint(c)%64))
	V = bA - bz + e
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = U&d + int64(uint64(V)>>(uint(c)%64))
	W = int64(uint64(T) >> (uint(c) % 64))
	X = W + (by - bx) + u
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = V&d + int64(uint64(X)>>(uint(c)%64))
	Y = bw - bv + e
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = X&d + int64(uint64(Y)>>(uint(c)%64))
	Z = bu - bt + e
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = Y&d + int64(uint64(Z)>>(uint(c)%64))
	aa = bs - br + e
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = Z&d + int64(uint64(aa)>>(uint(c)%64))
	ab = bq - bp + e
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = aa&d + int64(uint64(ab)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = W + ab&d
	m.StepsLeft = f - 1
	Fn7329(m, l0, l1+l)
	a = m.M
	f = m.StepsLeft
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	g = 1
	ac = bF << (uint(g) % 64)
	h = 72057594037927934
	bG = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	ad = bG << (uint(g) % 64)
	ae = ac&h + int64(uint64(ad)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = ae
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	af = bH << (uint(g) % 64)
	ag = ad&h + int64(uint64(af)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = ag
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	ah = bI << (uint(g) % 64)
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ai = bJ << (uint(g) % 64)
	aj = ah&h + int64(uint64(ai)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = aj
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ak = bK << (uint(g) % 64)
	al = ai&h + int64(uint64(ak)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = al
	bL = *(*int64)(unsafe.Add(a, uint32(l0)))
	am = bL << (uint(g) % 64)
	an = ak&h + int64(uint64(am)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = an
	ao = int64(uint64(ac) >> (uint(c) % 64))
	ap = ao + am&h
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = ap
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aq = bM<<(uint(g)%64) + ao
	ar = af&h + int64(uint64(aq)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = ar
	as = aq&d + int64(uint64(ah)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = as
	bN = *(*int64)(unsafe.Add(a, uint32(l0)+224))
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+232))
	bP = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)+200))
	bR = *(*int64)(unsafe.Add(a, uint32(l0)+216))
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+208))
	bT = *(*int64)(unsafe.Add(a, uint32(l0)+248))
	at = ae - bT + e
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+240))
	au = ag - bU + e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at&d + int64(uint64(au)>>(uint(c)%64))
	av = aj - bR + e
	aw = al - bS + e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av&d + int64(uint64(aw)>>(uint(c)%64))
	ax = an - bQ + e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw&d + int64(uint64(ax)>>(uint(c)%64))
	ay = ap - bP + e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax&d + int64(uint64(ay)>>(uint(c)%64))
	az = int64(uint64(at) >> (uint(c) % 64))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az + ay&d
	aA = ar - bO + e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au&d + int64(uint64(aA)>>(uint(c)%64))
	aB = as - bN + az + u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA&d + int64(uint64(aB)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB&d + int64(uint64(av)>>(uint(c)%64))
	m.StepsLeft = f - 1
	Fn7327(m, l0, k, n)
	a = m.M
	f = m.StepsLeft
	m.StepsLeft = f - 1
	Fn7327(m, l0+l, i, k)
	a = m.M
	f = m.StepsLeft
	m.StepsLeft = f - 1
	Fn7327(m, l0-j, i, b)
	a = m.M
	f = m.StepsLeft
	if l2 == 0 {
		m.StepsLeft = f - 1
		Fn7327(m, i, n, b)
		a = m.M
		f = m.StepsLeft
	} else {
	}
	m.G0 = b + 256
	m.StepsLeft = f
	return
}
func Fn7697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bn, c, f, s, ai, t, u, v, i, aj, w, x, bo, bp, ak, bq int32
	var al, br, bs, bt, bu, bv, am, bw, an, bx, by, bz, ao, bA, bB, bC int32
	var bD, bE, y, ap, z, A, B, j, aq, C, D, bF, bG, ar, bH, as int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, at, bQ, au, bR, bS, bT, bU, bV int32
	var k, E, av, F, G, H, l, aw, I, J, e, K, L, bW, N, ax int32
	var ay, O, n, P, Q, az, aA, R, aB, aC, aD, aE, aF, aG, bX, o int32
	var bY, bZ, b0, b1, b2, aH, b3, b4, b5, S, b6, b7, b8, b9, ca, aI int32
	var aJ, cb, cc, cd, ce, aK, aL, cf, T, cg, ch, aM, ci, aN, cj, aO int32
	var aP, U, p, V, W, aQ, aR, X, aS, aT, aU, aV, aW, aX, ck, g int32
	var cl, aY, h, cm, cn, co, cp, cq, cr, cs, aZ, ct, cu, Y, cv, Z int32
	var cw, cx, a0, a1, cy, cz, cA, cB, cC, cD, aa, cE, a2, a3, cF, cG int32
	var cH, cI, a4, cJ, cK, cL, cM, cN, a5, a6, ab, q, ac, ad, a7, a8 int32
	var ae, a9, ba, bb, bc, bd, be, cO, cP, r, cQ, af, cR, ag, cS, cT int32
	var ah, cU, bf, cV, cW, cX, cY, bg, bh, cZ, c0, c1, c2, c3, c4, bi int32
	var c5, c6, c7, c8, c9, da, bj, db, bk, dc, dd, de, df, dg, dh, di int32
	var bl, dj, dk, dl, dm, dn, do, dp, bm, d int32
	bn = m.G0
	c = bn - 2480
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if base.B2i32(s == 0)|base.B2i32(s != ai) != 0 {
		w = s
		x = ai
		goto d
	}
	t = f + 1
	u = 8685425
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if i == 0 {
		w = i
		x = v
		goto d
	}
	aj = 1
	if i == v {
		t = t + aj
		u = u + aj
		goto h
	}
	w = i
	x = v
d:
	if w-x == 0 {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if base.B2i32(y == 0)|base.B2i32(y != ap) != 0 {
		C = y
		D = ap
		goto e
	}
	z = f + 1
	A = 8585963
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if j == 0 {
		C = j
		D = B
		goto e
	}
	aq = 1
	if j == B {
		z = z + aq
		A = A + aq
		goto j
	}
	C = j
	D = B
e:
	if C-D == 0 {
		goto k
	}
	k = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if base.B2i32(E == 0)|base.B2i32(E != av) != 0 {
		I = E
		J = av
		goto f
	}
	F = f + 1
	G = 8406330
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if l == 0 {
		I = l
		J = H
		goto f
	}
	aw = 1
	if l == H {
		F = F + aw
		G = G + aw
		goto l
	}
	I = l
	J = H
f:
	if I-J != 0 {
		d = k
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K == 0 {
		goto m
	}
	N = K
n:
	ax = 8852573
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ay == 0 {
		goto o
	}
	O = e + 1
	n = ax
	P = 3
	Q = ay
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(P == az)|(base.B2i32(Q != aA)|base.B2i32(aA == az)) != 0 {
		aD = n
		aE = Q
		goto q
	}
	R = 1
	aB = n + R
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aC != 0 {
		O = O + R
		n = aB
		P = P - R
		Q = aC
		goto p
	}
	aD = aB
	aE = 0
q:
	aF = aD
	aG = aE
r:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if aG-bX == 0 {
		goto s
	}
	aO = 8853293
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aP == 0 {
		goto t
	}
	U = e + 1
	p = aO
	V = 4
	W = aP
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(V == aQ)|(base.B2i32(W != aR)|base.B2i32(aR == aQ)) != 0 {
		aU = p
		aV = W
		goto v
	}
	X = 1
	aS = p + X
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aT != 0 {
		U = U + X
		p = aS
		V = V - X
		W = aT
		goto u
	}
	aU = aS
	aV = 0
v:
	aW = aU
	aX = aV
w:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if aX-ck == 0 {
		goto x
	}
	a5 = 8852588
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a6 == 0 {
		goto y
	}
	ab = e + 1
	q = a5
	ac = 4
	ad = a6
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 0
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(ac == a7)|(base.B2i32(ad != a8)|base.B2i32(a8 == a7)) != 0 {
		bb = q
		bc = ad
		goto A
	}
	ae = 1
	a9 = q + ae
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ba != 0 {
		ab = ab + ae
		q = a9
		ac = ac - ae
		ad = ba
		goto z
	}
	bb = a9
	bc = 0
A:
	bd = bb
	be = bc
B:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if be-cO == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8641752)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bi = 0
	m.StepsLeft = b - 1
	Fn11734(m, 34, 152, bi, bi)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+404))) = c8
	*(*int32)(unsafe.Add(a, uint32(c+400))) = 8853117
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 8853277
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 8852921
	m.StepsLeft = b - 1
	Fn11730(m, 6, c+384)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
c:
	if K != 0 {
		goto D
	}
	do = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn6418(m, do)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = bm
	d = bm
b:
	m.G0 = c + 2480
	m.StepsLeft = b
	return d
i:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bo != 0 {
		goto E
	}
	am = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	an = Fn6562(m, bw, am)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	if an != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8641752)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = b - 1
	Fn11734(m, 34, 110, ao, ao)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bD
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 8853117
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8853277
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(c))) = 8852921
	m.StepsLeft = b - 1
	Fn11730(m, 6, c)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	d = am
	goto b
E:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, ak, 8641752)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = b - 1
	Fn11734(m, 34, 155, al, al)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+52))) = bu
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 8853117
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8853277
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8852921
	m.StepsLeft = b - 1
	Fn11730(m, 6, c+32)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv == 0 {
		d = ak
		goto b
	}
a:
	m.StepsLeft = b
	return 0
F:
	d = 1
	goto b
k:
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bF != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	bN = Fn8484(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	at = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, at, 8641752)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	au = 0
	m.StepsLeft = b - 1
	Fn11734(m, 34, 156, au, au)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+84))) = bU
	*(*int32)(unsafe.Add(a, uint32(c+80))) = 8853117
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8853277
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8852921
	m.StepsLeft = b - 1
	Fn11730(m, 6, c - -64)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d = at
	goto b
G:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ar = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, ar, 8641752)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	as = 0
	m.StepsLeft = b - 1
	Fn11734(m, 34, 157, as, as)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+116))) = bL
	*(*int32)(unsafe.Add(a, uint32(c+112))) = 8853117
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 8853277
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bJ
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8852921
	m.StepsLeft = b - 1
	Fn11730(m, 6, c+96)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	d = ar
	goto b
H:
	d = 1
	goto b
I:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8641752)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bl = 0
	m.StepsLeft = b - 1
	Fn11734(m, 34, 524320, bl, bl)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+244))) = dm
	*(*int32)(unsafe.Add(a, uint32(c+240))) = 8853117
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = dl
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 8853277
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = dk
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 8852921
	m.StepsLeft = b - 1
	Fn11730(m, 6, c+224)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto c
J:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bj = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, bj, 8641752)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bk = 0
	m.StepsLeft = b - 1
	Fn11734(m, 34, 524301, bk, bk)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	de = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	df = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+148))) = df
	*(*int32)(unsafe.Add(a, uint32(c+144))) = 8853117
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = de
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 8853277
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dd
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 8852921
	m.StepsLeft = b - 1
	Fn11730(m, 6, c+128)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	d = bj
	goto b
m:
	m.StepsLeft = b - 1
	L = Fn6420(m, 4)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	if L == 0 {
		goto J
	}
	N = L
	goto n
o:
	aF = ax
	aG = 0
	goto r
s:
	m.StepsLeft = b - 1
	o = Fn6303(m, e+4, c+2476)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if o == 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+2476))
	m.StepsLeft = b - 1
	S = Fn11739(m, b3, b4+b5+1, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if S == 0 {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = S
	aL = *(*int32)(unsafe.Add(a, uint32(c)+2476))
	if aL != 0 {
		goto M
	}
N:
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+2476))
	aM = cg + ch
	*(*int32)(unsafe.Add(a, uint32(T))) = aM
	ci = *(*int32)(unsafe.Add(a, uint32(T)+8))
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(ci+aM))) = uint8(aN)
	m.StepsLeft = b - 1
	Fn11740(m, o, 8993003, aN)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	d = k
	goto b
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+180))) = b1
	*(*int32)(unsafe.Add(a, uint32(c+176))) = 8853117
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 8853277
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 8852921
	m.StepsLeft = b - 1
	Fn11730(m, 6, c+160)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto c
L:
	m.StepsLeft = b - 1
	Fn11740(m, o, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	m.StepsLeft = b - 1
	Fn11740(m, b9, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+212))) = cd
	*(*int32)(unsafe.Add(a, uint32(c+208))) = 8853117
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 8853277
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 8852921
	m.StepsLeft = b - 1
	Fn11730(m, 6, c+192)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
M:
	cf = *(*int32)(unsafe.Add(a, uint32(aK)))
	base.MemoryCopy(m, S+cf, o, aL)
	goto N
t:
	aW = aO
	aX = 0
	goto w
x:
	m.StepsLeft = b - 1
	g = Fn6779(m, e+5, 8542940)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if g == 0 {
		goto I
	}
	aY = 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	h = Fn6323(m, g, c+416, 2048)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if h <= 0 {
		goto O
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	ct = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	m.StepsLeft = b - 1
	Y = Fn11739(m, ct, h+cu+1, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Y == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	if h != 0 {
		goto Q
	}
R:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	cE = *(*int32)(unsafe.Add(a, uint32(aa)))
	a2 = cE + h
	*(*int32)(unsafe.Add(a, uint32(aa))) = a2
	a3 = 0
	cF = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*uint8)(unsafe.Add(a, uint32(cF+a2))) = uint8(a3)
	aY = a3
	goto g
S:
	m.StepsLeft = b - 1
	Fn6340(m, g)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8641752)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	a4 = 0
	m.StepsLeft = b - 1
	Fn11734(m, 34, 524320, a4, a4)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+340))) = cM
	*(*int32)(unsafe.Add(a, uint32(c+336))) = 8853117
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = cL
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 8853277
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 8852921
	m.StepsLeft = b - 1
	Fn11730(m, 6, c+320)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto c
O:
	if h != 0 {
		goto S
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if cn&8 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6340(m, g)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aY == 0 {
		d = k
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+308))) = cr
	*(*int32)(unsafe.Add(a, uint32(c+304))) = 8853117
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 8853277
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 8852921
	m.StepsLeft = b - 1
	Fn11730(m, 6, c+288)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto c
P:
	cw = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	m.StepsLeft = b - 1
	Fn11740(m, cw, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+276))) = cA
	*(*int32)(unsafe.Add(a, uint32(c+272))) = 8853117
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 8853277
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 8852921
	m.StepsLeft = b - 1
	Fn11730(m, 6, c+256)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6340(m, g)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto c
Q:
	cD = *(*int32)(unsafe.Add(a, uint32(Z)))
	base.MemoryCopy(m, Y+cD, c+416, h)
	goto R
y:
	bd = a5
	be = 0
	goto B
C:
	cP = *(*int32)(unsafe.Add(a, uint32(N)+8))
	m.StepsLeft = b - 1
	r = Fn18585(m, e+5)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	af = Fn11739(m, cP, r+cQ+1, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if af != 0 {
		goto T
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	m.StepsLeft = b - 1
	Fn11740(m, cX, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)))
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+372))) = c1
	*(*int32)(unsafe.Add(a, uint32(c+368))) = 8853117
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 8853277
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 8852921
	m.StepsLeft = b - 1
	Fn11730(m, 6, c+352)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	if r != 0 {
		goto U
	}
V:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	bf = cU + r
	*(*int32)(unsafe.Add(a, uint32(ah))) = bf
	cV = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(cV+bf))) = uint8(cW)
	d = k
	goto b
U:
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, af+cS, cT+5, r)
	goto V
D:
	d = 0
	goto b
}
func Fn10042(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bk, t, bl, E, bm, bn, bo, bp, bq, br, F, as, bs, d, bt int32
	var G, g, bu, bv, bw, at, au, bx, by, H, av, aw, ax, u, I, bz int32
	var ay, v, bA, bB, i, bC, bD, bE, bF, bG, bH, bI, w, az, bJ, aA int32
	var bK, e, aB, aC, aD, j, J, aE, K, bL, bM, bN, bO, aF, bP, aG int32
	var L, aH, bQ, bR, bS, N, bT, bU, aI, x, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, aJ, b8, b9, y, ca, c, z, O, aK int32
	var cb, r, A, cc, cd, B, ce, cf, cg, ch, ci, cj, ck, cl, P, Q int32
	var aL, cm, cn, co, aM, R, aN, cp, cq, cr, aO, aP, S, T, cs, ct int32
	var k, l, aQ, U, aR, n, o, V, p, aS, W, aT, X, aU, Y, aV int32
	var Z, aW, aa, aX, ab, aY, ac, aZ, ad, a0, ae, a1, af, a2, ag, a3 int32
	var ah, a4, ai, a5, aj, a6, ak, q, a7, a8, a9, ba, cu, bb, cv, cw int32
	var cx, cy, cz, cA, cB, cC, al, f, bc, cD, cE, s, C, cF, cG, cH int32
	var cI, cJ, bd, am, an, ao, be, bf, bg, ap, bh, aq, cK, cL, cM, cN int32
	var cO, cP, ar, cQ, cR, cS, D int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, bi, bj, dd int64
	_, _ = cy, cA
	h = 0
	bk = m.G0
	t = bk - 16
	m.G0 = t
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if bl != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	E = Fn11736(m, 32, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = E
	if E == 0 {
		D = h
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bo = Fn8517(m, bn, E, 32, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if 0 < bo {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	m.StepsLeft = b - 1
	Fn11740(m, bq, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	D = h
d:
	m.G0 = t + 16
	m.StepsLeft = b
	return D
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = as
	bs = m.G0
	d = bs - 176
	m.G0 = d
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if bt == as {
		s = h
		C = h
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	g = Fn8429(m)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if g == 0 {
		f = h
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if bv != 0 {
		f = h
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bw)+24))
	m.StepsLeft = b - 1
	au = Fn11736(m, at<<10, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = au
	if au == 0 {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = at
	by = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if by != 0 {
		f = h
		goto b
	}
	H = l0 + 184
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+28))
	ax = aw << 10
	u = *(*int32)(unsafe.Add(a, uint32(av)+24))
	m.StepsLeft = b - 1
	I = Fn11736(m, ax+u<<11, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I == 0 {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = u
	ay = I + ax
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = ay + u<<10
	v = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	cT = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(v)+16))
	cV = *(*int64)(unsafe.Add(a, uint32(v)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(G)+24))
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(bA)
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = cW
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = cV
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = cU
	bB = *(*int32)(unsafe.Add(a, uint32(G)+28))
	*(*uint8)(unsafe.Add(a, uint32(d)+161)) = uint8(bB)
	i = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bD = Fn8431(m, g, bC, i)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 1 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	bF = Fn8437(m, g, d+128, 34)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 1 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	bH = Fn8442(m, g, d, 128)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 1 {
		f = i
		goto b
	}
	cX = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c0
	w = d + 96
	c1 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = c4
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+32))
	aA = 0
	bK = m.G0
	e = bK - 80
	m.G0 = e
	aB = l0 + 176
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*uint16)(unsafe.Add(a, uint32(e)+64)) = uint16(aA)
	j = d + 32
	c5 = *(*int64)(unsafe.Add(a, uint32(j)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(j)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = da
	db = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dc
	if bJ == 4 {
		goto k
	}
	J = 5317
l:
	if aD != 0 {
		goto m
	}
n:
	if aC == 0 {
		goto o
	}
	L = 0
	aH = aC
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.StepsLeft = b - 1
	bR = Fn10030(m, g, az, J, e, bQ+L)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		goto q
	}
	N = 1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	bU = bT + N
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(bU)
	aI = aH - N
	if aI != 0 {
		L = L + 1024
		aH = aI
		goto p
	}
	x = N
f:
	m.StepsLeft = b - 1
	Fn6408(m, e, 66)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.G0 = e + 80
	if x == 0 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	bW = Fn10041(m, l0, g, l0+160, l0+168)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	bY = Fn10013(m, l0)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		f = i
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	b4 = Fn8431(m, g, b3, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 1 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	b6 = Fn8437(m, g, b0, b2)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 1 {
		f = i
		goto b
	}
	aJ = l0 + 48
	m.StepsLeft = b - 1
	b8 = Fn8442(m, g, aJ, 64)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 1 {
		f = i
		goto b
	}
	y = 0
	ca = m.G0
	c = ca - 48
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	O = *(*int32)(unsafe.Add(a, uint32(z)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(z)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	r = *(*int32)(unsafe.Add(a, uint32(z)+48))
	m.StepsLeft = b - 1
	A = Fn11736(m, r, 8993003, y)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if A == 0 {
		al = y
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(z)+32))
	B = c + 8
	m.StepsLeft = b - 1
	ce = Fn6692(m, B, A, r)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	cg = Fn6699(m, B, l0+16, 32)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ci = Fn6699(m, B, l0+112, 32)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ck = Fn6699(m, B, aJ, 64)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		goto c
	}
	if cd == 4 {
		goto r
	}
	P = 5307
s:
	if aK != 0 {
		goto t
	}
u:
	if O != 0 {
		goto v
	}
w:
	a9 = c + 8
	ba = c + 36
	if ba == 0 {
		goto x
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cu
	bb = 1
y:
	if bb == 0 {
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cv != r {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = b - 1
	Fn11742(m, cw, r, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = A
	m.StepsLeft = b - 1
	cy = Fn6696(m, a9)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	al = 1
h:
	m.G0 = c + 48
	f = al
b:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if bc == 0 {
		s = f
		C = g
		goto e
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+156)))
	if cD&2 != 0 {
		s = f
		C = g
		goto e
	}
	m.StepsLeft = b - 1
	Fn11742(m, bc, 32, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	s = f
	C = g
e:
	m.StepsLeft = b - 1
	Fn8430(m, C)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6408(m, d+128, 34)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6408(m, d, 128)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	m.G0 = d + 176
	if F == 0 {
		goto z
	}
	if s == 0 {
		ar = h
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cJ)+48))
	am = 0
	if bd == am {
		aq = am
		goto j
	}
	an = cI
	ao = F
	be = bd
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bf == bg {
		goto B
	}
	aq = bf - bg
j:
	if aq == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn10038(m, l0)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8402540)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cO
	m.StepsLeft = b - 1
	Fn11734(m, 57, 158, 8747136, t)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ar = h
i:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+48))
	m.StepsLeft = b - 1
	Fn11742(m, F, cR, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS == 0 {
		D = ar
		goto d
	}
a:
	m.StepsLeft = b
	return 0
k:
	J = 5316
	goto l
m:
	aE = aD
	K = aA
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	bM = Fn10030(m, g, az, J, e, bL+K)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto E
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	aF = 1
	bP = bO + aF
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(bP)
	aG = aE - aF
	if aG != 0 {
		aE = aG
		K = K + 1024
		goto D
	}
	goto n
E:
	x = 0
	goto f
o:
	x = 1
	goto f
q:
	x = 0
	goto f
c:
	m.StepsLeft = b - 1
	cA = Fn6696(m, c+8)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11742(m, A, r, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	al = y
	goto h
r:
	P = 5306
	goto s
t:
	Q = 0
	aL = aK
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.StepsLeft = b - 1
	cn = m.T0[P].(func(*base.Module, int32, int32) int32)(m, cm+Q, c+8)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		goto c
	}
	aM = aL - 1
	if aM != 0 {
		Q = Q + 1024
		aL = aM
		goto F
	}
	goto u
v:
	R = 0
	aN = O
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	m.StepsLeft = b - 1
	cq = m.T0[P].(func(*base.Module, int32, int32) int32)(m, cp+R, c+8)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		goto c
	}
	aO = aN - 1
	if aO != 0 {
		R = R + 1024
		aN = aO
		goto G
	}
	aP = 0
	S = cb
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = -32
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cs = Fn6687(m, c+8, 13, c+40)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto c
	}
	k = 4096
	l = T + S
	aQ = 32
	U = *(*int32)(unsafe.Add(a, uint32(l+aQ)))
	aR = k - U
	n = 8384514
	o = 31
	V = aR & (U - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V
	p = -1
	aS = V ^ p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aS
	W = *(*int32)(unsafe.Add(a, uint32(l+36)))
	aT = k - W
	X = aT & (W - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	aU = X ^ p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aU
	Y = *(*int32)(unsafe.Add(a, uint32(l+40)))
	aV = k - Y
	Z = aV & (Y - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Z
	aW = Z ^ p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aW
	aa = *(*int32)(unsafe.Add(a, uint32(l+44)))
	aX = k - aa
	ab = aX & (aa - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ab
	aY = ab ^ p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aY
	ac = *(*int32)(unsafe.Add(a, uint32(l+48)))
	aZ = k - ac
	ad = aZ & (ac - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ad
	a0 = ad ^ p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a0
	ae = *(*int32)(unsafe.Add(a, uint32(l+52)))
	a1 = k - ae
	af = a1 & (ae - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = af
	a2 = af ^ p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a2
	ag = *(*int32)(unsafe.Add(a, uint32(l+56)))
	a3 = k - ag
	ah = a3 & (ag - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ah
	a4 = ah ^ p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a4
	ai = *(*int32)(unsafe.Add(a, uint32(l+60)))
	a5 = k - ai
	aj = a5 & (ai - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj
	a6 = aj ^ p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a6
	ak = *(*int32)(unsafe.Add(a, uint32(c)+40))
	q = 8384513
	bi = base.I64_extend_i32_u(aZ&a0 | ad&(q-ac))
	*(*int64)(unsafe.Add(a, uint32(ak))) = base.I64_extend_i32_u(aR&aS|V&(q-U)) | base.I64_extend_i32_u(aT&aU|X&(q-W))<<13 | base.I64_extend_i32_u(aV&aW|Z&(q-Y))<<26 | base.I64_extend_i32_u(aX&aY|ab&(q-aa))<<39 | bi<<52
	bj = base.I64_extend_i32_u(a1&a2|af&(q-ae))<<1 | int64(uint64(bi)>>12) | base.I64_extend_i32_u(a3&a4|ah&(q-ag))<<14 | base.I64_extend_i32_u(a5&a6|aj&(q-ai))<<27
	*(*uint32)(unsafe.Add(a, uint32(ak)+8)) = uint32(bj)
	dd = int64(uint64(bj) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(ak)+12)) = uint8(dd)
	a7 = T + aQ
	if uint32(a7) < 992 {
		T = a7
		goto I
	}
	a8 = aP + 1
	if a8 != O {
		aP = a8
		S = S + 1024
		goto H
	}
	goto w
x:
	bb = 0
	goto y
z:
	D = s
	goto d
B:
	ap = 1
	bh = be - ap
	if bh != 0 {
		an = an + ap
		ao = ao + ap
		be = bh
		goto A
	}
	aq = am
	goto j
C:
	ar = 1
	goto i
}
func Fn10113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, eA, c, n, eB, d, I, t, bk, eC, eD, bl, J, h, bm, i int32
	var K, bn, L, bo, bp, bq, br, bs, bt, bu, bv, N, bw, bx, eE, eF int32
	var by, bz, O, bA, bB, bC, bD, P, bE, bF, eG, Q, R, S, T, j int32
	var U, bG, bH, eH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, V, bR, bS int32
	var eI, bT, eJ, eK, bU, bV, W, bW, bX, bY, bZ, X, b0, b1, eL, b2 int32
	var b3, o, Y, Z, b4, eM, u, b5, b6, b7, b8, b9, ca, cb, aa, cc int32
	var cd, eN, ce, ab, cf, cg, eO, ac, ch, v, ci, eP, cj, ck, ad, cl int32
	var cm, eQ, eR, ae, af, e, ag, k, ah, cn, ai, co, cp, cq, cr, cs int32
	var ct, cu, cv, aj, cw, cx, eS, eT, cy, cz, ak, cA, cB, cC, cD, al int32
	var cE, cF, eU, cG, am, an, ao, l, ap, aq, cH, cI, eV, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, ar, cR, cS, eW, eX, eY, cT, cU, as, cV, cW int32
	var cX, cY, at, cZ, c0, eZ, c1, c2, c3, c4, p, au, av, c5, e0, w int32
	var c6, c7, c8, c9, da, db, dc, aw, dd, de, e1, df, ax, dg, dh, e2 int32
	var ay, di, x, dj, e3, dk, dl, az, dm, dn, e4, e5, aA, do, aB, dp int32
	var e6, e7, e8, aC, dq, dr, e9, y, aD, z, aE, ds, fa, fb, dt, aF int32
	var du, dv, fc, dw, dx, fd, fe, dy, aG, dz, dA, ff, dB, dC, dD, aH int32
	var aI, aJ, dE, fg, dF, dG, A, dH, fh, dI, dJ, aK, aL, aM, dK, q int32
	var B, aN, C, dL, aO, aP, dM, dN, dO, fi, fj, D, aQ, dP, fk, fl int32
	var dQ, aR, dR, dS, fm, dT, dU, fn, fo, dV, aS, dW, dX, fp, dY, aT int32
	var aU, f, dZ, fq, g, d0, aV, d1, d2, fr, d3, fs, aW, d4, aX, d5 int32
	var ft, d6, fu, aY, d7, d8, aZ, d9, fv, ea, fw, a0, eb, a1, ec, fx int32
	var ed, fy, a2, ee, a3, ef, fz, eg, fA, a4, eh, a5, ei, fB, ej, fC int32
	var a6, ek, a7, el, fD, em, fE, a8, en, a9, eo, fF, ep, eq, ba, er int32
	var fG, es, et, E, eu, fH, ev, fI, ew, r, F, bb, G, ex, bc, bd int32
	var ey, ez, H, fJ, fK int32
	var fL, fM, fN, fO, be, bf, bg, fP, fQ, fR, fS, bh, bi, bj int64
	s = 0
	eA = m.G0
	c = eA - 576
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l5)))
	eB = *(*int32)(unsafe.Add(b, uint32(n)+32))
	d = *(*int32)(unsafe.Add(b, uint32(n)+40))
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(s)
	I = *(*int32)(unsafe.Add(b, uint32(n)+48))
	t = *(*int32)(unsafe.Add(b, uint32(n)+44))
	if eB == 1454 {
		goto e
	}
	bk = 5365
f:
	m.StepsLeft = a - 1
	eC = Fn10110(m, l3, bk, c+15, l2, d, l4, l5)
	b = m.M
	a = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC == 0 {
		H = s
		goto b
	}
	bl = d << 9
	J = l3 + bl
	h = c + 16
	bm = *(*int32)(unsafe.Add(b, uint32(l5)+32))
	i = 0
	K = 10849632
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = h + i
	L = 2
	bo = l3 + i
	bp = int32(*(*uint16)(unsafe.Add(b, uint32(bo+L))))
	bq = bm + i
	br = int32(*(*uint16)(unsafe.Add(b, uint32(bq))))
	bs = int32(*(*uint16)(unsafe.Add(b, uint32(bq+L))))
	bt = int32(*(*uint16)(unsafe.Add(b, uint32(bo))))
	bu = bp*br + bs*bt
	bv = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bu)*5039)>>24))*62207 + bu
	N = base.I32_extend16_s(bv - 3329)
	bw = 0
	if bw < N {
		goto h
	}
	bx = bw
i:
	eE = int32(uint32(N)>>15)&bv | bx
	*(*uint16)(unsafe.Add(b, uint32(bn+L))) = uint16(eE)
	eF = int32(*(*uint16)(unsafe.Add(b, uint32(K))))
	by = bp * bs
	bz = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(by)*5039)>>24))*62207 + by
	O = base.I32_extend16_s(bz - 3329)
	bA = 0
	if bA < O {
		goto j
	}
	bB = bA
k:
	bC = eF*((int32(uint32(O)>>15)&bz|bB)&65535) + bt*br
	bD = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bC)*5039)>>24))*62207 + bC
	P = base.I32_extend16_s(bD - 3329)
	bE = 0
	if bE < P {
		goto l
	}
	bF = bE
m:
	eG = int32(uint32(P)>>15)&bD | bF
	*(*uint16)(unsafe.Add(b, uint32(bn))) = uint16(eG)
	if uint32(i) < 508 {
		i = i + 4
		K = K + 2
		goto g
	}
	if 2 <= d {
		goto n
	}
o:
	b2 = 10849888
	b3 = 2
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = b3 << 1
	Y = b2
	Z = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b4 = Y + 2
	eM = int32(*(*uint16)(unsafe.Add(b, uint32(Y)+2)))
	u = Z
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b5 = u + (h + o)
	b6 = h + u
	b7 = int32(*(*uint16)(unsafe.Add(b, uint32(b6))))
	b8 = int32(*(*uint16)(unsafe.Add(b, uint32(b5))))
	b9 = 3329
	ca = (b7 - b8 + b9) * eM
	cb = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ca)*5039)>>24))*62207 + ca
	aa = base.I32_extend16_s(cb - b9)
	cc = 0
	if cc < aa {
		goto s
	}
	cd = cc
t:
	eN = int32(uint32(aa)>>15)&cb | cd
	*(*uint16)(unsafe.Add(b, uint32(b5))) = uint16(eN)
	ce = b7 + b8
	ab = base.I32_extend16_s(ce - 3329)
	cf = 0
	if cf < ab {
		goto u
	}
	cg = cf
v:
	eO = int32(uint32(ab)>>15)&ce | cg
	*(*uint16)(unsafe.Add(b, uint32(b6))) = uint16(eO)
	ac = u + 2
	if uint32(h+ac) < uint32(h+(Z+o)) {
		u = ac
		goto r
	}
	ch = ac + o
	if ch-2 < 510 {
		Y = b4
		Z = ch
		goto q
	}
	if o < 256 {
		b2 = b4
		b3 = o
		goto p
	}
	v = 0
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ci = h + v
	eP = int32(*(*uint16)(unsafe.Add(b, uint32(ci))))
	cj = eP * 3303
	ck = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cj)*5039)>>24))*62207 + cj
	ad = base.I32_extend16_s(ck - 3329)
	cl = 0
	if cl < ad {
		goto x
	}
	cm = cl
y:
	eQ = int32(uint32(ad)>>15)&ck | cm
	*(*uint16)(unsafe.Add(b, uint32(ci))) = uint16(eQ)
	if uint32(v) < 510 {
		v = v + 2
		goto w
	}
	if 0 < d {
		goto z
	}
A:
	fL = *(*int64)(unsafe.Add(b, uint32(l2)+24))
	*(*int64)(unsafe.Add(b, uint32(c)+552)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(l2)+16))
	*(*int64)(unsafe.Add(b, uint32(c)+544)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+536)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(c)+528)) = fO
	e5 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	aA = l3
	do = d + 1
	aB = e5
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(c)+560)) = uint8(aB)
	dp = c + 528
	m.StepsLeft = a - 1
	e6 = Fn10109(m, aA, dp, l4, l5)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		goto C
	}
	aC = 1
	dq = aB + aC
	dr = do - aC
	if aC < dr {
		aA = aA + 512
		do = dr
		aB = dq
		goto B
	}
	m.StepsLeft = a - 1
	Fn6408(m, c+528, 33)
	b = m.M
	a = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	y = 0
	aD = d
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = z + (y + (l3 + d<<9))
	ds = z + (l3 + y)
	fa = int32(*(*uint16)(unsafe.Add(b, uint32(ds))))
	fb = int32(*(*uint16)(unsafe.Add(b, uint32(aE))))
	dt = fa + fb
	aF = base.I32_extend16_s(dt - 3329)
	du = 0
	if du < aF {
		goto F
	}
	dv = du
G:
	fc = int32(uint32(aF)>>15)&dt | dv
	*(*uint16)(unsafe.Add(b, uint32(aE))) = uint16(fc)
	dw = 2
	dx = aE + dw
	fd = int32(*(*uint16)(unsafe.Add(b, uint32(ds+dw))))
	fe = int32(*(*uint16)(unsafe.Add(b, uint32(dx))))
	dy = fd + fe
	aG = base.I32_extend16_s(dy - 3329)
	dz = 0
	if dz < aG {
		goto H
	}
	dA = dz
I:
	ff = int32(uint32(aG)>>15)&dy | dA
	*(*uint16)(unsafe.Add(b, uint32(dx))) = uint16(ff)
	dB = z + 4
	if dB != 512 {
		z = dB
		goto E
	}
	dC = 1
	if dC < aD {
		y = y + 512
		aD = aD - dC
		goto D
	}
	dD = -1
	aH = d
	aI = J
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = 0
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dE = aI + aJ
	fg = int32(*(*uint16)(unsafe.Add(b, uint32(dE))))
	dF = fg << (uint(t) % 32)
	dG = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(dF)*5039) >> 24))
	A = int32(int64(dG*-3329) + int64(dF))
	dH = 31
	fh = (int32(uint32(1664-A|A)>>(uint(dH)%32)) + dG + int32(uint32(4993-A|A)>>(uint(dH)%32))) & int32(int64(dD<<(uint(t)%32))^int64(dD))
	*(*uint16)(unsafe.Add(b, uint32(dE))) = uint16(fh)
	dI = aJ + 2
	if dI != 512 {
		aJ = dI
		goto K
	}
	dJ = 1
	if dJ < aH {
		aH = aH - dJ
		aI = aI + 512
		goto J
	}
	if 0 < d {
		goto L
	}
M:
	*(*uint8)(unsafe.Add(b, uint32(c)+560)) = uint8(dq)
	fP = *(*int64)(unsafe.Add(b, uint32(l2)+24))
	*(*int64)(unsafe.Add(b, uint32(c)+552)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(l2)+16))
	*(*int64)(unsafe.Add(b, uint32(c)+544)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+536)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(c)+528)) = fS
	m.StepsLeft = a - 1
	fi = Fn10109(m, l3, c+528, l4, l5)
	b = m.M
	a = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if fi == 0 {
		H = s
		goto b
	}
	D = 0
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = c + 16 + D
	dP = l3 + D
	fk = int32(*(*uint16)(unsafe.Add(b, uint32(dP))))
	fl = int32(*(*uint16)(unsafe.Add(b, uint32(aQ))))
	dQ = fk + fl
	aR = base.I32_extend16_s(dQ - 3329)
	dR = 0
	if dR < aR {
		goto O
	}
	dS = dR
P:
	fm = int32(uint32(aR)>>15)&dQ | dS
	*(*uint16)(unsafe.Add(b, uint32(aQ))) = uint16(fm)
	dT = 2
	dU = aQ + dT
	fn = int32(*(*uint16)(unsafe.Add(b, uint32(dP+dT))))
	fo = int32(*(*uint16)(unsafe.Add(b, uint32(dU))))
	dV = fn + fo
	aS = base.I32_extend16_s(dV - 3329)
	dW = 0
	if dW < aS {
		goto Q
	}
	dX = dW
R:
	fp = int32(uint32(aS)>>15)&dV | dX
	*(*uint16)(unsafe.Add(b, uint32(dU))) = uint16(fp)
	dY = D + 4
	if dY != 512 {
		D = dY
		goto N
	}
	aT = l1
	aU = -16
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = c + 16 + aU
	dZ = f + 30
	fq = int32(*(*uint16)(unsafe.Add(b, uint32(dZ))))
	g = int32(*(*int8)(unsafe.Add(b, uint32(aT))))
	d0 = fq + g>>31&1665
	aV = base.I32_extend16_s(d0 - 3329)
	d1 = 0
	if d1 < aV {
		goto T
	}
	d2 = d1
U:
	fr = int32(uint32(aV)>>15)&d0 | d2
	*(*uint16)(unsafe.Add(b, uint32(dZ))) = uint16(fr)
	d3 = f + 16
	fs = int32(*(*uint16)(unsafe.Add(b, uint32(d3))))
	aW = 0
	d4 = fs + (aW-g&1)&1665
	aX = base.I32_extend16_s(d4 - 3329)
	if aW < aX {
		goto V
	}
	d5 = aW
W:
	ft = int32(uint32(aX)>>15)&d4 | d5
	*(*uint16)(unsafe.Add(b, uint32(d3))) = uint16(ft)
	d6 = f + 18
	fu = int32(*(*uint16)(unsafe.Add(b, uint32(d6))))
	aY = 0
	d7 = 1
	d8 = fu + (aY-int32(uint32(g)>>(uint(d7)%32))&d7)&1665
	aZ = base.I32_extend16_s(d8 - 3329)
	if aY < aZ {
		goto X
	}
	d9 = aY
Y:
	fv = int32(uint32(aZ)>>15)&d8 | d9
	*(*uint16)(unsafe.Add(b, uint32(d6))) = uint16(fv)
	ea = f + 20
	fw = int32(*(*uint16)(unsafe.Add(b, uint32(ea))))
	a0 = 0
	eb = fw + (a0-int32(uint32(g)>>2)&1)&1665
	a1 = base.I32_extend16_s(eb - 3329)
	if a0 < a1 {
		goto Z
	}
	ec = a0
aa:
	fx = int32(uint32(a1)>>15)&eb | ec
	*(*uint16)(unsafe.Add(b, uint32(ea))) = uint16(fx)
	ed = f + 22
	fy = int32(*(*uint16)(unsafe.Add(b, uint32(ed))))
	a2 = 0
	ee = fy + (a2-int32(uint32(g)>>3)&1)&1665
	a3 = base.I32_extend16_s(ee - 3329)
	if a2 < a3 {
		goto ab
	}
	ef = a2
ac:
	fz = int32(uint32(a3)>>15)&ee | ef
	*(*uint16)(unsafe.Add(b, uint32(ed))) = uint16(fz)
	eg = f + 24
	fA = int32(*(*uint16)(unsafe.Add(b, uint32(eg))))
	a4 = 0
	eh = fA + (a4-int32(uint32(g)>>4)&1)&1665
	a5 = base.I32_extend16_s(eh - 3329)
	if a4 < a5 {
		goto ad
	}
	ei = a4
ae:
	fB = int32(uint32(a5)>>15)&eh | ei
	*(*uint16)(unsafe.Add(b, uint32(eg))) = uint16(fB)
	ej = f + 26
	fC = int32(*(*uint16)(unsafe.Add(b, uint32(ej))))
	a6 = 0
	ek = fC + (a6-int32(uint32(g)>>5)&1)&1665
	a7 = base.I32_extend16_s(ek - 3329)
	if a6 < a7 {
		goto af
	}
	el = a6
ag:
	fD = int32(uint32(a7)>>15)&ek | el
	*(*uint16)(unsafe.Add(b, uint32(ej))) = uint16(fD)
	em = f + 28
	fE = int32(*(*uint16)(unsafe.Add(b, uint32(em))))
	a8 = 0
	en = fE + (a8-int32(uint32(g)>>6)&1)&1665
	a9 = base.I32_extend16_s(en - 3329)
	if a8 < a9 {
		goto ah
	}
	eo = a8
ai:
	fF = int32(uint32(a9)>>15)&en | eo
	*(*uint16)(unsafe.Add(b, uint32(em))) = uint16(fF)
	ep = aU + 16
	if uint32(ep) < 496 {
		aT = aT + 1
		aU = ep
		goto S
	}
	eq = -1
	ba = 0
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	er = c + 16 + ba
	fG = int32(*(*uint16)(unsafe.Add(b, uint32(er))))
	es = fG << (uint(I) % 32)
	et = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(es)*5039) >> 24))
	E = int32(int64(et*-3329) + int64(es))
	eu = 31
	fH = (int32(uint32(1664-E|E)>>(uint(eu)%32)) + et + int32(uint32(4993-E|E)>>(uint(eu)%32))) & int32(int64(eq<<(uint(I)%32))^int64(eq))
	*(*uint16)(unsafe.Add(b, uint32(er))) = uint16(fH)
	ev = ba + 2
	if ev != 512 {
		ba = ev
		goto aj
	}
	fI = *(*int32)(unsafe.Add(b, uint32(n)+28))
	ew = 0
	r = ew
	F = l0 + fI
	bb = ew
	bh = 0
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bi = int64(*(*uint16)(unsafe.Add(b, uint32(c+16+bb))))
	G = r + I
	if G <= 63 {
		goto al
	}
	*(*int64)(unsafe.Add(b, uint32(F))) = bi<<(uint(base.I64_extend_i32_u(r))%64) | bh
	ex = F + 8
	if G == 64 {
		goto am
	}
	bc = ex
	bj = int64(uint64(bi) >> (uint(base.I64_extend_i32_u(64-r)) % 64))
	bd = G + -64
c:
	ey = 2
	ez = bb + ey
	if uint32(ez-ey) < 510 {
		r = bd
		F = bc
		bb = ez
		bh = bj
		goto ak
	}
	H = 1
b:
	m.StepsLeft = a - 1
	Fn6408(m, c+528, 33)
	b = m.M
	a = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c+16, 512)
	b = m.M
	a = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	m.G0 = c + 576
	m.StepsLeft = a
	return H
e:
	bk = 5364
	goto f
a:
	m.StepsLeft = a
	return 0
h:
	bx = N
	goto i
j:
	bB = O
	goto k
l:
	bF = P
	goto m
n:
	Q = bm
	R = l3
	S = d
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = 512
	j = T
	U = 10849632
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bG = h + j
	bH = bG - 510
	eH = int32(*(*uint16)(unsafe.Add(b, uint32(bH))))
	bI = R + j
	bJ = 2
	bK = int32(*(*uint16)(unsafe.Add(b, uint32(bI+bJ))))
	bL = Q + j
	bM = int32(*(*uint16)(unsafe.Add(b, uint32(bL))))
	bN = int32(*(*uint16)(unsafe.Add(b, uint32(bL+bJ))))
	bO = int32(*(*uint16)(unsafe.Add(b, uint32(bI))))
	bP = eH + (bK*bM + bN*bO)
	bQ = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bP)*5039)>>24))*62207 + bP
	V = base.I32_extend16_s(bQ - 3329)
	bR = 0
	if bR < V {
		goto ap
	}
	bS = bR
aq:
	eI = int32(uint32(V)>>15)&bQ | bS
	*(*uint16)(unsafe.Add(b, uint32(bH))) = uint16(eI)
	bT = bG - 512
	eJ = int32(*(*uint16)(unsafe.Add(b, uint32(bT))))
	eK = int32(*(*uint16)(unsafe.Add(b, uint32(U))))
	bU = bN * bK
	bV = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bU)*5039)>>24))*62207 + bU
	W = base.I32_extend16_s(bV - 3329)
	bW = 0
	if bW < W {
		goto ar
	}
	bX = bW
as:
	bY = eJ + bM*bO + eK*((int32(uint32(W)>>15)&bV|bX)&65535)
	bZ = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bY)*5039)>>24))*62207 + bY
	X = base.I32_extend16_s(bZ - 3329)
	b0 = 0
	if b0 < X {
		goto at
	}
	b1 = b0
au:
	eL = int32(uint32(X)>>15)&bZ | b1
	*(*uint16)(unsafe.Add(b, uint32(bT))) = uint16(eL)
	if uint32(j-512) < 508 {
		j = j + 4
		U = U + 2
		goto ao
	}
	if 2 < S {
		Q = Q + T
		R = R + T
		S = S - 1
		goto an
	}
	goto o
ap:
	bS = V
	goto aq
ar:
	bX = W
	goto as
at:
	b1 = X
	goto au
s:
	cd = aa
	goto t
u:
	cg = ab
	goto v
x:
	cm = ad
	goto y
z:
	eR = *(*int32)(unsafe.Add(b, uint32(l5)+36))
	ae = d
	af = eR
	e = J
	ag = bl
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = 0
	ah = 10849632
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cn = k + (l3 + ag)
	ai = 2
	co = l3 + k
	cp = int32(*(*uint16)(unsafe.Add(b, uint32(co+ai))))
	cq = k + af
	cr = int32(*(*uint16)(unsafe.Add(b, uint32(cq))))
	cs = int32(*(*uint16)(unsafe.Add(b, uint32(cq+ai))))
	ct = int32(*(*uint16)(unsafe.Add(b, uint32(co))))
	cu = cp*cr + cs*ct
	cv = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cu)*5039)>>24))*62207 + cu
	aj = base.I32_extend16_s(cv - 3329)
	cw = 0
	if cw < aj {
		goto ax
	}
	cx = cw
ay:
	eS = int32(uint32(aj)>>15)&cv | cx
	*(*uint16)(unsafe.Add(b, uint32(cn+ai))) = uint16(eS)
	eT = int32(*(*uint16)(unsafe.Add(b, uint32(ah))))
	cy = cp * cs
	cz = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cy)*5039)>>24))*62207 + cy
	ak = base.I32_extend16_s(cz - 3329)
	cA = 0
	if cA < ak {
		goto az
	}
	cB = cA
aA:
	cC = eT*((int32(uint32(ak)>>15)&cz|cB)&65535) + ct*cr
	cD = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cC)*5039)>>24))*62207 + cC
	al = base.I32_extend16_s(cD - 3329)
	cE = 0
	if cE < al {
		goto aB
	}
	cF = cE
aC:
	eU = int32(uint32(al)>>15)&cD | cF
	*(*uint16)(unsafe.Add(b, uint32(cn))) = uint16(eU)
	if uint32(k) < 508 {
		k = k + 4
		ah = ah + 2
		goto aw
	}
	cG = af + 512
	if base.B2i32(d == 1) == 0 {
		goto aD
	}
	c2 = cG
aE:
	c3 = 10849888
	c4 = 2
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = c4 << 1
	au = c3
	av = 0
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c5 = au + 2
	e0 = int32(*(*uint16)(unsafe.Add(b, uint32(au)+2)))
	w = av
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c6 = w + (e + p)
	c7 = e + w
	c8 = int32(*(*uint16)(unsafe.Add(b, uint32(c7))))
	c9 = int32(*(*uint16)(unsafe.Add(b, uint32(c6))))
	da = 3329
	db = (c8 - c9 + da) * e0
	dc = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(db)*5039)>>24))*62207 + db
	aw = base.I32_extend16_s(dc - da)
	dd = 0
	if dd < aw {
		goto aI
	}
	de = dd
aJ:
	e1 = int32(uint32(aw)>>15)&dc | de
	*(*uint16)(unsafe.Add(b, uint32(c6))) = uint16(e1)
	df = c8 + c9
	ax = base.I32_extend16_s(df - 3329)
	dg = 0
	if dg < ax {
		goto aK
	}
	dh = dg
aL:
	e2 = int32(uint32(ax)>>15)&df | dh
	*(*uint16)(unsafe.Add(b, uint32(c7))) = uint16(e2)
	ay = w + 2
	if uint32(e+ay) < uint32(e+(av+p)) {
		w = ay
		goto aH
	}
	di = ay + p
	if di-2 < 510 {
		au = c5
		av = di
		goto aG
	}
	if p < 256 {
		c3 = c5
		c4 = p
		goto aF
	}
	x = 0
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dj = e + x
	e3 = int32(*(*uint16)(unsafe.Add(b, uint32(dj))))
	dk = e3 * 3303
	dl = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(dk)*5039)>>24))*62207 + dk
	az = base.I32_extend16_s(dl - 3329)
	dm = 0
	if dm < az {
		goto aN
	}
	dn = dm
aO:
	e4 = int32(uint32(az)>>15)&dl | dn
	*(*uint16)(unsafe.Add(b, uint32(dj))) = uint16(e4)
	if uint32(x) < 510 {
		x = x + 2
		goto aM
	}
	if 1 < ae {
		ae = ae - 1
		af = c2
		e = e + 512
		ag = ag + 512
		goto av
	}
	goto A
ax:
	cx = aj
	goto ay
az:
	cB = ak
	goto aA
aB:
	cF = al
	goto aC
aD:
	am = l3
	an = cG
	ao = d
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	ap = 10849632
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = l + e
	cH = 2
	cI = aq + cH
	eV = int32(*(*uint16)(unsafe.Add(b, uint32(cI))))
	cJ = l + am
	cK = int32(*(*uint16)(unsafe.Add(b, uint32(cJ+514))))
	cL = l + an
	cM = int32(*(*uint16)(unsafe.Add(b, uint32(cL))))
	cN = int32(*(*uint16)(unsafe.Add(b, uint32(cL+cH))))
	cO = int32(*(*uint16)(unsafe.Add(b, uint32(cJ+512))))
	cP = eV + (cK*cM + cN*cO)
	cQ = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cP)*5039)>>24))*62207 + cP
	ar = base.I32_extend16_s(cQ - 3329)
	cR = 0
	if cR < ar {
		goto aR
	}
	cS = cR
aS:
	eW = int32(uint32(ar)>>15)&cQ | cS
	*(*uint16)(unsafe.Add(b, uint32(cI))) = uint16(eW)
	eX = int32(*(*uint16)(unsafe.Add(b, uint32(aq))))
	eY = int32(*(*uint16)(unsafe.Add(b, uint32(ap))))
	cT = cN * cK
	cU = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cT)*5039)>>24))*62207 + cT
	as = base.I32_extend16_s(cU - 3329)
	cV = 0
	if cV < as {
		goto aT
	}
	cW = cV
aU:
	cX = eX + cO*cM + eY*((int32(uint32(as)>>15)&cU|cW)&65535)
	cY = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cX)*5039)>>24))*62207 + cX
	at = base.I32_extend16_s(cY - 3329)
	cZ = 0
	if cZ < at {
		goto aV
	}
	c0 = cZ
aW:
	eZ = int32(uint32(at)>>15)&cY | c0
	*(*uint16)(unsafe.Add(b, uint32(aq))) = uint16(eZ)
	if uint32(l) < 508 {
		l = l + 4
		ap = ap + 2
		goto aQ
	}
	c1 = an + 512
	if 2 < ao {
		am = am + 512
		an = c1
		ao = ao - 1
		goto aP
	}
	c2 = c1
	goto aE
aR:
	cS = ar
	goto aS
aT:
	cW = as
	goto aU
aV:
	c0 = at
	goto aW
aI:
	de = aw
	goto aJ
aK:
	dh = ax
	goto aL
aN:
	dn = az
	goto aO
C:
	m.StepsLeft = a - 1
	Fn6408(m, dp, 33)
	b = m.M
	a = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	H = s
	goto b
F:
	dv = aF
	goto G
H:
	dA = aG
	goto I
L:
	aK = d
	aL = l0
	aM = J
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dK = 0
	q = dK
	B = aL
	aN = dK
	be = 0
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = int64(*(*uint16)(unsafe.Add(b, uint32(aN+aM))))
	C = q + t
	if C <= 63 {
		goto aZ
	}
	*(*int64)(unsafe.Add(b, uint32(B))) = bf<<(uint(base.I64_extend_i32_u(q))%64) | be
	dL = B + 8
	if C == 64 {
		goto a0
	}
	aO = dL
	bg = int64(uint64(bf) >> (uint(base.I64_extend_i32_u(64-q)) % 64))
	aP = C + -64
d:
	dM = 2
	dN = aN + dM
	if uint32(dN-dM) < 510 {
		q = aP
		B = aO
		aN = dN
		be = bg
		goto aY
	}
	dO = 1
	if dO < aK {
		aK = aK - dO
		aL = t<<5 + aL
		aM = aM + 512
		goto aX
	}
	goto M
aZ:
	aO = B
	bg = bf<<(uint(base.I64_extend_i32_u(q))%64) | be
	aP = C
	goto d
a0:
	aO = dL
	bg = 0
	aP = 0
	goto d
O:
	dS = aR
	goto P
Q:
	dX = aS
	goto R
T:
	d2 = aV
	goto U
V:
	d5 = aX
	goto W
X:
	d9 = aZ
	goto Y
Z:
	ec = a1
	goto aa
ab:
	ef = a3
	goto ac
ad:
	ei = a5
	goto ae
af:
	el = a7
	goto ag
ah:
	eo = a9
	goto ai
al:
	bc = F
	bj = bi<<(uint(base.I64_extend_i32_u(r))%64) | bh
	bd = G
	goto c
am:
	bc = ex
	bj = 0
	bd = 0
	goto c
}
func Fn10599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, bS, F, ez, eA, c, eB, ar, as, W, bT, eC, r, eD, G int32
	var bU, bV, bW, H, X, bX, n, eE, s, g, bY, bZ, t, at, Y, u int32
	var eF, f, eG, I, Z, b0, b1, au, av, b2, b3, o, b4, eH, i, eI int32
	var J, eJ, b5, eK, b6, b7, aw, b8, eL, eM, eN, b9, eO, eP, ax, v int32
	var ca, aa, ab, ay, cb, az, aA, k, aB, aC, p, aD, aE, cc, aF, aG int32
	var cd, aH, ce, aI, aJ, cf, eQ, cg, ch, eR, j, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, ci, e2, e3, cj, e4, e5, e6, e7, e8, w, aK int32
	var K, L, ck, cl, ac, aL, aM, N, cm, cn, co, aN, aO, cp, x, aP int32
	var aQ, cq, cr, aR, cs, aS, ct, aT, cu, aU, cv, cw, cx, cy, cz, cA int32
	var e9, aV, aW, cB, ad, ae, cC, af, fa, ag, fb, fc, fd, cD, cE, cF int32
	var aX, aY, cG, fe, y, aZ, O, P, cH, cI, ah, a0, a1, Q, cJ, cK int32
	var cL, a2, a3, cM, z, a4, a5, cN, cO, a6, cP, a7, cQ, a8, cR, a9 int32
	var cS, cT, cU, cV, cW, ba, cX, ff, cY, ai, cZ, bb, c0, c1, bc, c2 int32
	var c3, c4, c5, c6, fg, c7, bd, c8, R, be, aj, c9, bf, da, db, ak int32
	var bg, dc, bh, dd, de, df, bi, dg, fh, fi, A, bj, S, T, dh, di int32
	var al, bk, bl, U, dj, dk, dl, bm, bn, dm, B, bo, bp, dn, do, bq int32
	var dp, br, dq, bs, dr, bt, ds, dt, du, dv, dw, fj, dx, fk, dy, fl int32
	var bu, dz, bv, am, dA, fm, fn, bw, dB, dC, bx, dD, dE, dF, dG, dH int32
	var by, dI, fo, dJ, fp, C, bz, D, bA, dK, dL, dM, an, bB, bC, fq int32
	var V, dN, dO, dP, dQ, bD, bE, dR, ao, dS, bF, dT, bG, dU, bH, dV int32
	var dW, dX, bI, bJ, dY, bK, dZ, d0, bL, d1, d2, d3, d4, d5, ap, d6 int32
	var fr, fs, aq, d7, d8, d9, ea, eb, ft, l, fu, ec, ed, ee, ef, eg int32
	var eh, ei, ej, bM, ek, el, fv, fw, q, fx, fy, fz, fA, fB, fC, fD int32
	var em, fE, fF, en, fG, fH, fI, fJ, fK, bN, bO, bP, eo, ep, eq, bQ int32
	var er, bR, e, fL, fM, es, fN, fO, E int32
	var fP, fQ, et, fR, fS, eu, fT, fU, ev, fV, fW, ew, ex, ey int64
	_ = ft
	d = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	bS = *(*int32)(unsafe.Add(b, uint32(l0)+576))
	F = *(*int32)(unsafe.Add(b, uint32(l0)+264))
	ez = *(*int32)(unsafe.Add(b, uint32(l0)+304))
	eA = m.G0
	c = eA - 1264
	m.G0 = c
	eB = *(*int32)(unsafe.Add(b, uint32(h)+144))
	if eB == d {
		goto l
	}
	if bS != 0 {
		goto m
	}
	if ez != 0 {
		goto n
	}
	if l3 != 0 {
		G = l3
		bU = l4
		goto f
	}
	E = 0
d:
	m.G0 = c + 1264
	m.StepsLeft = a
	return E
l:
	E = 0
	goto d
g:
	n = *(*int32)(unsafe.Add(b, uint32(h)+4))
	eE = *(*int32)(unsafe.Add(b, uint32(n)+12))
	s = *(*int32)(unsafe.Add(b, uint32(n)+28))
	g = *(*int32)(unsafe.Add(b, uint32(n)+24))
	bY = g * s
	bZ = g + s
	t = *(*int32)(unsafe.Add(b, uint32(n)+20))
	if t == 95232 {
		goto o
	}
	at = 128
p:
	Y = at * g
	m.StepsLeft = a - 1
	u = Fn11736(m, (s+g<<1+bY+bZ)<<10+Y+1024, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if u != 0 {
		goto q
	}
	es = d
r:
	if H == l3 {
		goto e
	}
	if H != c {
		goto s
	}
	m.StepsLeft = a - 1
	Fn6408(m, c, 1024)
	b = m.M
	a = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
e:
	E = es
	goto d
m:
	H = l3
	X = l4
	bX = 0
	goto g
f:
	if G != c {
		goto t
	}
	bV = 0
u:
	if G != l3 {
		goto v
	}
	bW = 0
w:
	H = G
	X = bU
	bX = bW
	goto g
n:
	ar = 0
	if 255 < uint32(F) {
		E = ar
		goto d
	}
	as = F + 2
	W = as + l4
	if uint32(W) < uint32(as) {
		E = ar
		goto d
	}
	if 1025 <= uint32(W) {
		goto x
	}
	r = c
y:
	*(*uint8)(unsafe.Add(b, uint32(r)+1)) = uint8(F)
	eD = 0
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(eD)
	if F != 0 {
		goto z
	}
A:
	if l4 != 0 {
		goto B
	}
C:
	G = r
	bU = W
	goto f
x:
	m.StepsLeft = a - 1
	bT = Fn11736(m, W, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if bT == 0 {
		E = ar
		goto d
	}
	r = bT
	goto y
a:
	m.StepsLeft = a
	return 0
z:
	base.MemoryCopy(m, r+2, l0+8, F)
	goto A
B:
	base.MemoryCopy(m, r+as, l3, l4)
	goto C
t:
	bV = G
	goto u
v:
	bW = bV
	goto w
o:
	at = 192
	goto p
q:
	m.StepsLeft = a - 1
	f = Fn8429(m)
	b = m.M
	a = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if f == 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+1260)) = s
	*(*int32)(unsafe.Add(b, uint32(c)+1256)) = g
	I = eE >> 2
	*(*int32)(unsafe.Add(b, uint32(c)+1240)) = I
	*(*int32)(unsafe.Add(b, uint32(c)+1232)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+1224)) = s
	*(*int32)(unsafe.Add(b, uint32(c)+1248)) = g
	Z = u + Y
	b0 = 1024
	b1 = Z + b0
	*(*int32)(unsafe.Add(b, uint32(c)+1252)) = b1
	au = 10
	av = b1 + bY<<(uint(au)%32)
	*(*int32)(unsafe.Add(b, uint32(c)+1228)) = av
	b2 = g << (uint(au) % 32)
	*(*int32)(unsafe.Add(b, uint32(c)+1220)) = av + b2
	b3 = av + bZ<<(uint(au)%32)
	*(*int32)(unsafe.Add(b, uint32(c)+1244)) = b3
	*(*int32)(unsafe.Add(b, uint32(c)+1236)) = c + b0
	o = c + 1220
	b4 = *(*int32)(unsafe.Add(b, uint32(h)+4))
	eH = m.G0
	i = eH - 16
	m.G0 = i
	eI = *(*int32)(unsafe.Add(b, uint32(b4)+16))
	if l2 < 0 {
		j = d
		goto c
	}
	J = *(*int32)(unsafe.Add(b, uint32(o)+20))
	if uint32(l2) < uint32(J) {
		j = d
		goto c
	}
	if J != 0 {
		goto D
	}
E:
	b5 = l2 - J
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = b5
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = l1 + J
	eK = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if eK != 0 {
		goto F
	}
	ax = b5
G:
	v = *(*int32)(unsafe.Add(b, uint32(b4)+40))
	if uint32(ax) < uint32(v) {
		j = d
		goto c
	}
	ca = ax - v
	aa = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if uint32(ca) < uint32(aa) {
		j = d
		goto c
	}
	ab = *(*int32)(unsafe.Add(b, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(b, uint32(i)+8))
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = ca - aa
	cb = v + ay
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = cb + aa
	az = 0
	aA = aa << 10
	if base.B2i32(ab == az)|base.B2i32(aA == az) == az {
		goto H
	}
I:
	k = 0
	aB = ab
	aC = cb
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if base.B2i32(uint32(p) < uint32(k))|base.B2i32(uint32(v) < uint32(p)) != 0 {
		j = d
		goto c
	}
	if uint32(k) < uint32(p) {
		goto K
	}
	aH = k
L:
	ce = aB + 1024
	if uint32(ce) < uint32(aA+ab) {
		k = aH
		aB = ce
		aC = aC + 1
		goto J
	}
	if uint32(v) <= uint32(aH) {
		goto h
	}
	if uint32(p) < uint32(k) {
		goto M
	}
	aI = p
N:
	aJ = ay + aI
	cf = v - aI
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eQ = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if eQ == 0 {
		goto P
	}
	j = d
c:
	m.G0 = i + 16
	if j == 0 {
		e = d
		goto b
	}
	eS = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	eT = Fn10027(m, f, eS, h+16, c+1252)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT == 0 {
		e = d
		goto b
	}
	if bS != 0 {
		goto Q
	}
	eV = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	eW = Fn8431(m, f, eV, 0)
	b = m.M
	a = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if eW == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	eY = Fn8437(m, f, h+48, 64)
	b = m.M
	a = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	e0 = Fn8437(m, f, H, X)
	b = m.M
	a = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 == 0 {
		e = d
		goto b
	}
	ci = c + 1152
	m.StepsLeft = a - 1
	e2 = Fn8442(m, f, ci, 64)
	b = m.M
	a = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 == 0 {
		e = d
		goto b
	}
	cj = ci
R:
	e4 = *(*int32)(unsafe.Add(b, uint32(h)+12))
	e5 = *(*int32)(unsafe.Add(b, uint32(n)+8))
	m.StepsLeft = a - 1
	e6 = Fn10031(m, Z, c+1024, I, f, e4, e5)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		e = d
		goto b
	}
	e8 = m.G0
	w = e8 - 16
	aK = 256
	K = 1
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(uint32(aK) >> 1)
	if 0 < K {
		goto T
	}
U:
	cy = K << 1
	if cy < 256 {
		aK = L
		K = cy
		goto S
	}
	cz = *(*int32)(unsafe.Add(b, uint32(h)+164))
	if cz != 0 {
		goto V
	}
W:
	aX = b2 + b3
	if g != 0 {
		goto X
	}
Y:
	c5 = *(*int32)(unsafe.Add(b, uint32(c)+1224))
	if c5 == 0 {
		goto Z
	}
	c6 = 0
	fg = *(*int32)(unsafe.Add(b, uint32(c)+1220))
	c7 = c6
	bd = fg
	c8 = c6
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = c7
	be = 0
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = *(*int32)(unsafe.Add(b, uint32(be+bd)))
	c9 = 31
	bf = (4190208 - aj | aj) >> (uint(c9) % 32)
	*(*int32)(unsafe.Add(b, uint32(c)+1088)) = bf
	da = -1
	db = bf ^ da
	*(*int32)(unsafe.Add(b, uint32(c)+1088)) = db
	ak = aj&db | bf&(8380417-aj)
	bg = (R - ak ^ ak | (R ^ ak) ^ R) >> (uint(c9) % 32)
	*(*int32)(unsafe.Add(b, uint32(c)+1088)) = bg
	dc = bg ^ da
	*(*int32)(unsafe.Add(b, uint32(c)+1088)) = dc
	bh = dc&R | ak&bg
	dd = be + 4
	if dd != 1024 {
		R = bh
		be = dd
		goto ab
	}
	de = c8 + 1
	if de != c5 {
		c7 = bh
		bd = bd + 1024
		c8 = de
		goto aa
	}
	df = 0
	bi = df
	dg = df
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fh = *(*int32)(unsafe.Add(b, uint32(c)+1220))
	fi = m.G0
	A = fi - 16
	bj = 256
	S = 1
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(uint32(bj) >> 1)
	if 0 < S {
		goto ae
	}
af:
	dv = S << 1
	if dv < 256 {
		bj = T
		S = dv
		goto ad
	}
	dw = dg + 1
	fj = *(*int32)(unsafe.Add(b, uint32(c)+1224))
	if uint32(dw) < uint32(fj) {
		bi = bi + 1024
		dg = dw
		goto ac
	}
	dx = bh
ag:
	m.StepsLeft = a - 1
	Fn10035(m, c+1252, c+1220, c+1244)
	b = m.M
	a = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(b, uint32(c)+1248))
	if dy == 0 {
		goto i
	}
	fl = *(*int32)(unsafe.Add(b, uint32(c)+1244))
	bu = aX
	dz = 0
	bv = fl
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = 0
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dA = am + bv
	fm = *(*int32)(unsafe.Add(b, uint32(dA)))
	fn = *(*int32)(unsafe.Add(b, uint32(bu+am)))
	bw = fm - fn
	dB = bw + 8380417
	dC = -1
	bx = bw & (dB ^ dC) >> 31
	*(*int32)(unsafe.Add(b, uint32(c)+1088)) = bx
	dD = bx ^ dC
	*(*int32)(unsafe.Add(b, uint32(c)+1088)) = dD
	*(*int32)(unsafe.Add(b, uint32(dA))) = dD&bw | dB&bx
	dE = am + 4
	if dE != 1024 {
		am = dE
		goto ai
	}
	dF = 1024
	dG = dz + 1
	if dG != dy {
		bu = bu + dF
		dz = dG
		bv = bv + dF
		goto ah
	}
	dH = 0
	by = dH
	dI = dH
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fo = *(*int32)(unsafe.Add(b, uint32(c)+1244))
	dJ = fo + by
	fp = m.G0
	C = fp - 16
	bz = 256
	D = 1
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(uint32(bz) >> 1)
	if bA != 0 {
		goto al
	}
	bI = D << 1
am:
	if bI < 256 {
		bz = bA
		D = bI
		goto ak
	}
	bJ = 0
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dY = dJ + bJ
	ey = int64(*(*uint32)(unsafe.Add(b, uint32(dY))))
	bK = base.I32_wrap_i64(int64(uint64(ey*8395782&4294967294*8380417+ey*41978) >> 32))
	dZ = bK - 8380417
	d0 = -1
	bL = dZ & (bK ^ d0) >> 31
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = bL
	d1 = bL ^ d0
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = d1
	*(*int32)(unsafe.Add(b, uint32(dY))) = dZ&d1 | bK&bL
	d2 = bJ + 4
	if d2 != 1024 {
		bJ = d2
		goto an
	}
	d3 = dI + 1
	d4 = *(*int32)(unsafe.Add(b, uint32(c)+1248))
	if uint32(d3) < uint32(d4) {
		by = by + 1024
		dI = d3
		goto aj
	}
	if d4 == 0 {
		goto i
	}
	d5 = 0
	ap = d5
	d6 = d5
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fr = *(*int32)(unsafe.Add(b, uint32(c)+1228))
	fs = *(*int32)(unsafe.Add(b, uint32(c)+1244))
	aq = 0
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d7 = aq + (fs + ap)
	d8 = *(*int32)(unsafe.Add(b, uint32(d7)))
	d9 = d8 + 127
	ea = int32(uint32(d9) >> 7)
	if uint32(d9) <= 8285311 {
		goto aq
	}
	eb = 0
ar:
	ft = base.B2i32(t == 261888)
	if t == 261888 {
		goto as
	}
	l = eb
at:
	fu = *(*int32)(unsafe.Add(b, uint32(aq+(fr+ap))))
	if fu != 0 {
		goto au
	}
	ej = l
av:
	bM = ej
j:
	*(*int32)(unsafe.Add(b, uint32(d7))) = bM
	ek = aq + 4
	if ek != 1024 {
		aq = ek
		goto ap
	}
	el = d6 + 1
	fv = *(*int32)(unsafe.Add(b, uint32(c)+1248))
	if uint32(el) < uint32(fv) {
		ap = ap + 1024
		d6 = el
		goto ao
	}
i:
	m.StepsLeft = a - 1
	Fn10024(m, c+1244, t, u, Y)
	b = m.M
	a = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	q = 0
	fx = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	fy = Fn8431(m, f, fx, q)
	b = m.M
	a = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if fy == 0 {
		e = q
		goto b
	}
	m.StepsLeft = a - 1
	fA = Fn8437(m, f, cj, 64)
	b = m.M
	a = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if fA == 0 {
		e = q
		goto b
	}
	m.StepsLeft = a - 1
	fC = Fn8437(m, f, u, Y)
	b = m.M
	a = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if fC == 0 {
		e = q
		goto b
	}
	em = 0
	m.StepsLeft = a - 1
	fE = Fn8437(m, f, em, em)
	b = m.M
	a = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	if fE == 0 {
		e = q
		goto b
	}
	en = c + 1088
	m.StepsLeft = a - 1
	fG = Fn8442(m, f, en, I)
	b = m.M
	a = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if fG == 0 {
		e = q
		goto b
	}
	fI = *(*int32)(unsafe.Add(b, uint32(n)+16))
	fJ = *(*int32)(unsafe.Add(b, uint32(n)+36))
	if uint32(fI-fJ) <= uint32(dx) {
		e = q
		goto b
	}
	fK = *(*int32)(unsafe.Add(b, uint32(c)+1236))
	bN = 0
	if I == bN {
		bR = bN
		goto k
	}
	bO = en
	bP = fK
	eo = I
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ep = int32(*(*uint8)(unsafe.Add(b, uint32(bO))))
	eq = int32(*(*uint8)(unsafe.Add(b, uint32(bP))))
	if ep == eq {
		goto ax
	}
	bR = ep - eq
k:
	e = base.B2i32(bR == 0)
b:
	m.StepsLeft = a - 1
	Fn11740(m, u, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8430(m, f)
	b = m.M
	a = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	es = e
	goto r
D:
	eJ = *(*int32)(unsafe.Add(b, uint32(o)+16))
	base.MemoryCopy(m, eJ, l1, J)
	goto E
F:
	if eI == 524288 {
		goto ay
	}
	b6 = 5313
az:
	b7 = 0
	aw = b7
	b8 = b7
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eL = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	eM = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, eL+aw, i+8)
	b = m.M
	a = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if eM != 0 {
		goto aB
	}
	j = d
	goto c
ay:
	b6 = 5312
	goto az
aC:
	eP = *(*int32)(unsafe.Add(b, uint32(i)+12))
	ax = eP
	goto G
aB:
	b9 = b8 + 1
	eO = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if uint32(b9) < uint32(eO) {
		aw = aw + 1024
		b8 = b9
		goto aA
	}
	goto aC
H:
	base.MemoryFill(m, ab, int32(0), aA)
	goto I
K:
	aD = -1
	aE = k + ay
	cc = p - k
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if base.B2i32(aF <= aD)&base.B2i32(0 <= aD) != 0 {
		j = d
		goto c
	}
	aG = 1
	*(*int32)(unsafe.Add(b, uint32(aB+aF<<2))) = aG
	cd = cc - aG
	if cd != 0 {
		aD = aF
		aE = aE + aG
		cc = cd
		goto aD
	}
	aH = p
	goto L
h:
	eR = *(*int32)(unsafe.Add(b, uint32(i)+12))
	j = base.B2i32(eR == 0)
	goto c
M:
	aI = k
	goto N
P:
	cg = 1
	ch = cf - cg
	if ch != 0 {
		aJ = aJ + cg
		cf = ch
		goto O
	}
	goto h
Q:
	if X == 64 {
		cj = H
		goto R
	}
	e = d
	goto b
T:
	ck = 2
	cl = 0
	ac = cl
	aL = Z
	aM = cl
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if L != 0 {
		goto aF
	}
aG:
	cx = aM + 1
	if cx != K {
		ac = ac + aK&510
		aL = aL + L<<3
		aM = cx
		goto aE
	}
	goto U
aF:
	fP = int64(*(*uint32)(unsafe.Add(b, uint32(K<<(uint(ck)%32)+10848352+aM<<2))))
	N = aL
	cm = ac
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cn = *(*int32)(unsafe.Add(b, uint32(N)))
	co = N + L<<(uint(ck)%32)
	fQ = int64(*(*uint32)(unsafe.Add(b, uint32(co))))
	et = fQ * fP
	aN = base.I32_wrap_i64(int64(uint64(et*4236238847&4294967295*8380417+et) >> 32))
	aO = 8380417
	cp = aN - aO
	x = -1
	aP = 31
	aQ = cp & (aN ^ x) >> (uint(aP) % 32)
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = aQ
	cq = aQ ^ x
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = cq
	cr = cp&cq | aN&aQ
	aR = cn + cr
	cs = aR - aO
	aS = cs & (aR ^ x) >> (uint(aP) % 32)
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = aS
	ct = aS ^ x
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = ct
	*(*int32)(unsafe.Add(b, uint32(N))) = ct&cs | aR&aS
	aT = cn - cr
	cu = aT + aO
	aU = aT & (cu ^ x) >> (uint(aP) % 32)
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = aU
	cv = aU ^ x
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = cv
	*(*int32)(unsafe.Add(b, uint32(co))) = cv&aT | cu&aU
	cw = cm + 1
	if uint32(cw) < uint32(L+ac) {
		N = N + 4
		cm = cw
		goto aH
	}
	goto aG
V:
	cA = s << 10
	e9 = *(*int32)(unsafe.Add(b, uint32(h)+160))
	aV = u + (g*(at|cA+2048) + cA)
	aW = e9
	cB = 0
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = 0
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = aV + ad
	cC = 1024
	af = ad + aW
	fa = *(*int32)(unsafe.Add(b, uint32(af)))
	ag = 13
	*(*int32)(unsafe.Add(b, uint32(ae+cC))) = fa << (uint(ag) % 32)
	fb = *(*int32)(unsafe.Add(b, uint32(af+4)))
	*(*int32)(unsafe.Add(b, uint32(ae+1028))) = fb << (uint(ag) % 32)
	fc = *(*int32)(unsafe.Add(b, uint32(af+8)))
	*(*int32)(unsafe.Add(b, uint32(ae+1032))) = fc << (uint(ag) % 32)
	fd = *(*int32)(unsafe.Add(b, uint32(af+12)))
	*(*int32)(unsafe.Add(b, uint32(ae+1036))) = fd << (uint(ag) % 32)
	cD = ad + 16
	if cD != cC {
		ad = cD
		goto aJ
	}
	cE = 1024
	cF = cB + 1
	if cF != cz {
		aV = aV + cE
		aW = aW + cE
		cB = cF
		goto aI
	}
	goto W
X:
	aY = aX
	cG = g
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fe = m.G0
	y = fe - 16
	aZ = 256
	O = 1
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(uint32(aZ) >> 1)
	if 0 < O {
		goto aM
	}
aN:
	cV = O << 1
	if cV < 256 {
		aZ = P
		O = cV
		goto aL
	}
	cW = cG - 1
	if cW != 0 {
		aY = aY + 1024
		cG = cW
		goto aK
	}
	ba = aX
	cX = g
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ff = m.G0
	cY = ff - 16
	ai = 0
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fT = int64(*(*uint32)(unsafe.Add(b, uint32(Z+ai))))
	cZ = ba + ai
	fU = int64(*(*uint32)(unsafe.Add(b, uint32(cZ))))
	ev = fT * fU
	bb = base.I32_wrap_i64(int64(uint64(ev*4236238847&4294967295*8380417+ev) >> 32))
	c0 = bb - 8380417
	c1 = -1
	bc = c0 & (bb ^ c1) >> 31
	*(*int32)(unsafe.Add(b, uint32(cY)+8)) = bc
	c2 = bc ^ c1
	*(*int32)(unsafe.Add(b, uint32(cY)+12)) = c2
	*(*int32)(unsafe.Add(b, uint32(cZ))) = c0&c2 | bb&bc
	c3 = ai + 4
	if c3 != 1024 {
		ai = c3
		goto aP
	}
	c4 = cX - 1
	if c4 != 0 {
		ba = ba + 1024
		cX = c4
		goto aO
	}
	goto Y
aM:
	cH = 2
	cI = 0
	ah = cI
	a0 = aY
	a1 = cI
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if P != 0 {
		goto aR
	}
aS:
	cU = a1 + 1
	if cU != O {
		ah = ah + aZ&510
		a0 = a0 + P<<3
		a1 = cU
		goto aQ
	}
	goto aN
aR:
	fR = int64(*(*uint32)(unsafe.Add(b, uint32(O<<(uint(cH)%32)+10848352+a1<<2))))
	Q = a0
	cJ = ah
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cK = *(*int32)(unsafe.Add(b, uint32(Q)))
	cL = Q + P<<(uint(cH)%32)
	fS = int64(*(*uint32)(unsafe.Add(b, uint32(cL))))
	eu = fS * fR
	a2 = base.I32_wrap_i64(int64(uint64(eu*4236238847&4294967295*8380417+eu) >> 32))
	a3 = 8380417
	cM = a2 - a3
	z = -1
	a4 = 31
	a5 = cM & (a2 ^ z) >> (uint(a4) % 32)
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = a5
	cN = a5 ^ z
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = cN
	cO = cM&cN | a2&a5
	a6 = cK + cO
	cP = a6 - a3
	a7 = cP & (a6 ^ z) >> (uint(a4) % 32)
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = a7
	cQ = a7 ^ z
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = cQ
	*(*int32)(unsafe.Add(b, uint32(Q))) = cQ&cP | a6&a7
	a8 = cK - cO
	cR = a8 + a3
	a9 = a8 & (cR ^ z) >> (uint(a4) % 32)
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = a9
	cS = a9 ^ z
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = cS
	*(*int32)(unsafe.Add(b, uint32(cL))) = cS&a8 | cR&a9
	cT = cJ + 1
	if uint32(cT) < uint32(P+ah) {
		Q = Q + 4
		cJ = cT
		goto aT
	}
	goto aS
Z:
	dx = 0
	goto ag
ae:
	dh = 2
	di = 0
	al = di
	bk = fh + bi
	bl = di
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if T != 0 {
		goto aV
	}
aW:
	du = bl + 1
	if du != S {
		al = al + bj&510
		bk = bk + T<<3
		bl = du
		goto aU
	}
	goto af
aV:
	fV = int64(*(*uint32)(unsafe.Add(b, uint32(S<<(uint(dh)%32)+10848352+bl<<2))))
	U = bk
	dj = al
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dk = *(*int32)(unsafe.Add(b, uint32(U)))
	dl = U + T<<(uint(dh)%32)
	fW = int64(*(*uint32)(unsafe.Add(b, uint32(dl))))
	ew = fW * fV
	bm = base.I32_wrap_i64(int64(uint64(ew*4236238847&4294967295*8380417+ew) >> 32))
	bn = 8380417
	dm = bm - bn
	B = -1
	bo = 31
	bp = dm & (bm ^ B) >> (uint(bo) % 32)
	*(*int32)(unsafe.Add(b, uint32(A)+12)) = bp
	dn = bp ^ B
	*(*int32)(unsafe.Add(b, uint32(A)+12)) = dn
	do = dm&dn | bm&bp
	bq = dk + do
	dp = bq - bn
	br = dp & (bq ^ B) >> (uint(bo) % 32)
	*(*int32)(unsafe.Add(b, uint32(A)+12)) = br
	dq = br ^ B
	*(*int32)(unsafe.Add(b, uint32(A)+12)) = dq
	*(*int32)(unsafe.Add(b, uint32(U))) = dq&dp | bq&br
	bs = dk - do
	dr = bs + bn
	bt = bs & (dr ^ B) >> (uint(bo) % 32)
	*(*int32)(unsafe.Add(b, uint32(A)+12)) = bt
	ds = bt ^ B
	*(*int32)(unsafe.Add(b, uint32(A)+12)) = ds
	*(*int32)(unsafe.Add(b, uint32(dl))) = ds&bs | dr&bt
	dt = dj + 1
	if uint32(dt) < uint32(T+al) {
		U = U + 4
		dj = dt
		goto aX
	}
	goto aW
al:
	dK = 2
	dL = D << 1
	dM = 0
	an = dM
	bB = dJ
	bC = dM
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fq = *(*int32)(unsafe.Add(b, uint32(bz&510<<(uint(dK)%32)+10848352+(bC^-1)<<2)))
	V = bB
	dN = an
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dO = V + D<<(uint(dK)%32)
	dP = *(*int32)(unsafe.Add(b, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(b, uint32(V)))
	bD = dP + dQ
	bE = 8380417
	dR = bD - bE
	ao = -1
	dS = 31
	bF = dR & (bD ^ ao) >> (uint(dS) % 32)
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = bF
	dT = bF ^ ao
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = dT
	*(*int32)(unsafe.Add(b, uint32(V))) = dT&dR | bF&bD
	ex = base.I64_extend_i32_u(dQ-dP+bE) * base.I64_extend_i32_u(8380417-fq)
	bG = base.I32_wrap_i64(int64(uint64(ex*4236238847&4294967295*8380417+ex) >> 32))
	dU = bG - bE
	bH = dU & (bG ^ ao) >> (uint(dS) % 32)
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = bH
	dV = bH ^ ao
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = dV
	*(*int32)(unsafe.Add(b, uint32(dO))) = dV&dU | bH&bG
	dW = dN + 1
	if dW < D+an {
		V = V + 4
		dN = dW
		goto aZ
	}
	dX = bC + 1
	if dX != bA {
		an = an + dL
		bB = bB + D<<3
		bC = dX
		goto aY
	}
	bI = dL
	goto am
aq:
	eb = int32(uint32(ea*11275+8388608) >> 24)
	goto ar
as:
	l = int32(uint32(ea*1025+2097152)>>22) & 15
	goto at
au:
	ec = 1
	ed = d8 - l*t<<(uint(ec)%32)
	if 4190208 < ed {
		goto a0
	}
	ee = 0
a1:
	ef = ee + ed
	if ef <= 0 {
		goto a2
	}
	eg = ec
a3:
	if t == 261888 {
		bM = (eg + l) & 15
		goto j
	}
	if l != 43 {
		goto a4
	}
	eh = 0
a5:
	if 0 < ef {
		bM = eh
		goto j
	}
	if l != 0 {
		goto a6
	}
	ei = 43
a7:
	ej = ei
	goto av
a0:
	ee = -8380417
	goto a1
a2:
	eg = 15
	goto a3
a4:
	eh = l + 1
	goto a5
a6:
	ei = l - 1
	goto a7
ax:
	bQ = 1
	er = eo - bQ
	if er != 0 {
		bO = bO + bQ
		bP = bP + bQ
		eo = er
		goto aw
	}
	bR = bN
	goto k
s:
	m.StepsLeft = a - 1
	Fn11742(m, bX, X, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var A, fZ, rI, f0, rJ, a6, a7, rK, rL, f1, rM, rN, rO, cK, a8, rP int32
	var rQ, rR, rS, f2, a9, af, cL, rT, h, e, f3, f4, f5, cM, aS, ba int32
	var f6, rU, rV, f7, rW, rX, bb, f8, cN, f9, ga, gb, ag, gc, gd, bc int32
	var ge, rY, bd, gf, gg, rZ, r0, r1, r2, cO, cP, gh, be, bf, ah, E int32
	var cQ, gi, gj, F, bg, gk, gl, gm, bh, gn, gp, gq, gr, r3, r4, G int32
	var gs, cR, gt, r5, r6, gu, gv, bi, gw, r, k, r7, bj, B, gx, gy int32
	var cS, bk, gz, H, bl, gA, gB, gC, bm, gD, gE, gF, gG, r8, r9, I int32
	var gH, cT, gI, sa, sb, gJ, gK, bn, ai, sc, gL, gM, cU, sd, gN, gO int32
	var gP, se, gQ, sf, sg, gR, gS, gT, gU, gV, sh, gW, J, bo, gX, gY int32
	var gZ, bp, g0, g1, g2, g3, si, sj, K, g4, cV, g5, sk, sl, g6, g7 int32
	var bq, g8, g9, sm, ha, cW, sn, br, hb, so, aj, hc, hd, bs, sp, sq int32
	var sr, cX, cY, cZ, he, hf, bt, hg, hh, c0, ss, c1, st, bu, hi, hj int32
	var su, sv, sw, c2, sx, hk, sy, sz, c3, hl, hm, hn, c4, c5, bv, ho int32
	var bw, hp, sA, sB, sC, sD, sE, c6, ak, hq, c7, hr, c8, hs, c9, ht int32
	var da, hu, sF, sG, hv, hw, hx, sH, sI, l, hy, hz, sJ, hA, sK, hB int32
	var sL, hC, sM, hD, sN, hE, sO, hF, sP, hG, sQ, hH, sR, hI, sS, hJ int32
	var sT, hK, sU, hL, sV, sW, bx, hM, aT, hN, hO, db, sX, hP, hQ, hR int32
	var al, hS, aU, dc, hT, hU, hV, hW, hX, hY, hZ, dd, h0, h1, by, h2 int32
	var h3, h4, am, de, sY, i, f, h5, h6, h7, df, aV, bz, h8, sZ, s0 int32
	var h9, s1, s2, bA, ia, dg, ib, ic, id, an, ie, ig, bB, ih, s3, bC int32
	var ii, ij, s4, s5, s6, s7, dh, di, ik, bD, bE, ao, L, dj, il, im int32
	var N, bF, in, io, ip, bG, iq, ir, is, it, s8, s9, O, iu, dk, iv int32
	var ta, tb, iw, ix, bH, iy, s, n, tc, bI, C, iz, iA, dl, bJ, iB int32
	var P, bK, iC, iD, iE, bL, iF, iG, iH, iI, td, te, Q, iJ, dm, iK int32
	var tf, tg, iL, iM, bM, ap, th, iN, iO, dn, ti, iP, iQ, iR, tj, iS int32
	var tk, tl, iT, iU, iV, iW, iX, tm, iY, R, bN, iZ, i0, i1, bO, i2 int32
	var i3, i4, i5, tn, to, S, i6, do, i7, tp, tq, i8, i9, bP, ja, jb int32
	var tr, jc, dp, ts, bQ, jd, tt, aq, je, jf, bR, tu, tv, tw, dq, dr int32
	var ds, jg, jh, bS, ji, jj, dt, tx, du, ty, bT, jk, jl, tz, tA, tB int32
	var dv, tC, jm, tD, tE, dw, jn, jo, jp, dx, dy, bU, jq, bV, jr, tF int32
	var tG, tH, tI, tJ, dz, ar, js, dA, jt, dB, ju, dC, jv, dD, jw, tK int32
	var tL, jx, jy, jz, tM, tN, o, jA, jB, tO, jC, tP, jD, tQ, jE, tR int32
	var jF, tS, jG, tT, jH, tU, jI, tV, jJ, tW, jK, tX, jL, tY, jM, tZ int32
	var jN, t0, t1, bW, jO, aW, jP, jQ, dE, t2, jR, jS, jT, as, jU, aX int32
	var dF, jV, jW, jX, jY, jZ, j0, j1, dG, j2, j3, bX, j4, j5, j6, dH int32
	var T, dI, t3, j7, j8, j9, ka, t, dJ, dK, dL, dM, dN, kb, at, bY int32
	var kc, t4, t5, kd, t6, t7, t8, t9, ua, ub, uc, ud, ke, ue, kf, kg int32
	var kh, ki, kj, kk, kl, km, kn, dO, bZ, dP, uf, ko, kp, kq, kr, u int32
	var dQ, dR, dS, dT, dU, ks, au, b0, kt, ug, uh, ku, ui, uj, uk, ul int32
	var um, un, uo, up, kv, uq, kw, kx, ky, kz, kA, kB, kC, kD, kE, av int32
	var dV, ur, j, g, kF, kG, kH, dW, aY, b1, kI, us, ut, kJ, uu, uv int32
	var b2, kK, dX, kL, kM, kN, aw, kO, kP, b3, kQ, uw, b4, kR, kS, ux int32
	var uy, uz, uA, dY, dZ, kT, b5, b6, ax, U, d0, kU, kV, V, b7, kW int32
	var kX, kY, b8, kZ, k0, k1, k2, uB, uC, W, k3, d1, k4, uD, uE, k5 int32
	var k6, b9, k7, v, p, uF, ca, D, k8, k9, d2, cb, la, X, cc, lb int32
	var lc, ld, cd, le, lf, lg, lh, uG, uH, Y, li, d3, lj, uI, uJ, lk int32
	var ll, ce, ay, uK, lm, ln, d4, uL, lo, lp, lq, uM, lr, uN, uO, ls int32
	var lt, lu, lv, lw, uP, lx, Z, cf, ly, lz, lA, cg, lB, lC, lD, lE int32
	var uQ, uR, aa, lF, d5, lG, uS, uT, lH, lI, ch, lJ, lK, uU, lL, d6 int32
	var uV, ci, lM, uW, az, lN, lO, cj, uX, uY, uZ, d7, d8, d9, lP, lQ int32
	var ck, lR, lS, ea, u0, eb, u1, cl, lT, lU, u2, u3, u4, ec, u5, lV int32
	var u6, u7, ed, lW, lX, lY, ee, ef, cm, lZ, cn, l4, u8, u9, va, vb int32
	var vc, eg, aA, l5, eh, l6, ei, l7, ej, l8, ek, l9, vd, ve, ma, mb int32
	var mc, vf, vg, q, md, me, vh, mf, vi, mg, vj, mh, vk, mi, vl, mj int32
	var vm, mk, vn, ml, vo, mm, vp, mn, vq, mo, vr, mp, vs, mq, vt, vu int32
	var co, mr, aZ, ms, mt, el, vv, mu, mv, mw, aB, mx, a0, em, my, mz int32
	var mA, mB, mC, mD, mE, en, mF, mG, cp, mH, mI, mJ, vw, vx, vy, vz int32
	var vA, vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, mK, d, eo int32
	var mL, vN, ep, mM, vO, mN, eq, cq, vP, mO, mP, mQ, vQ, mR, vR, vS int32
	var mS, er, cr, vT, mT, mU, mV, vU, mW, vV, vW, mX, mY, vX, mZ, es int32
	var cs, m0, m1, vY, m2, vZ, v0, m3, v1, m4, v2, m5, aC, v3, m6, v4 int32
	var m7, v5, m8, v6, m9, na, v7, v8, v9, wa, wb, et, ct, wc, nb, nc int32
	var nd, wd, ne, we, wf, nf, wg, wh, wi, ng, wj, nh, wk, wl, eu, wm int32
	var ni, ev, ew, nj, ex, wn, nk, ey, nl, nm, nn, wo, no, wp, wq, np int32
	var nq, wr, nr, cu, ez, ws, ns, eA, eB, nt, nu, wt, nv, wu, wv, nw int32
	var nx, ny, cv, ab, ww, eC, eD, nz, nA, nB, wx, nC, wy, wz, nD, nE int32
	var nF, nG, nH, eE, cw, nI, eF, nJ, nK, cx, eG, nL, eH, nM, nN, wA int32
	var nO, wB, wC, nP, nQ, nR, eI, ac, wD, eJ, eK, nS, nT, nU, wE, nV int32
	var wF, wG, nW, nX, wH, wI, a1, nY, nZ, wJ, cy, eL, wK, n0, n1, n2 int32
	var n3, wL, n4, wM, wN, n5, n6, wO, wP, eM, aD, eN, eO, a2, n7, n8 int32
	var n9, wQ, oa, wR, wS, ob, eP, aE, oc, od, oe, wT, of, wU, wV, og int32
	var eQ, aF, eR, oh, oi, oj, wW, ok, wX, wY, ol, om, eS, cz, on, eT int32
	var wZ, oo, eU, op, oq, w0, or, w1, w2, os, ot, ou, eV, ov, eW, eX int32
	var ow, ox, oy, eY, aG, eZ, e0, w, e1, oz, oA, aH, a3, oB, w3, oC int32
	var cA, w4, oD, oE, e2, oF, oG, w5, oH, w6, w7, oI, oJ, w8, e3, oK int32
	var x, w9, oL, oM, oN, e4, oO, oP, xa, oQ, xb, xc, oR, oS, xd, e5 int32
	var oT, cB, xe, oU, e6, e7, oV, oW, xf, oX, xg, xh, oY, oZ, aI, e8 int32
	var e9, o0, o1, o2, xi, o3, xj, xk, o4, xl, xm, o5, o6, fa, fb, o7 int32
	var o8, xn, o9, xo, xp, pa, pb, aJ, fc, fd, pc, pd, pe, xq, pf, xr int32
	var xs, pg, xt, xu, ph, fe, ff, pi, pj, xv, pk, xw, xx, pl, pm, aK int32
	var fg, fh, pn, po, pp, xy, pq, xz, xA, pr, xB, xC, aL, ps, xD, pt int32
	var pu, pv, pw, px, py, pz, pA, fi, fj, pB, pC, pD, fk, aM, fl, fm int32
	var y, fn, pE, pF, aN, a4, pG, xE, pH, cC, xF, pI, pJ, fo, pK, pL int32
	var xG, pM, xH, xI, pN, pO, xJ, fp, pP, z, xK, pQ, pR, pS, fq, pT int32
	var pU, xL, pV, xM, xN, pW, pX, xO, fr, pY, cD, xP, pZ, fs, ft, p0 int32
	var p1, xQ, p2, xR, xS, p3, p4, aO, fu, fv, p5, p6, p7, xT, p8, xU int32
	var xV, p9, xW, xX, qa, qb, fw, fx, qc, qd, xY, qe, xZ, x0, qf, qg int32
	var aP, fy, fz, qh, qi, qj, x1, qk, x2, x3, ql, x4, x5, qm, fA, fB int32
	var qn, qo, x6, qp, x7, x8, qq, qr, aQ, fC, fD, qs, qt, qu, x9, qv int32
	var ya, yb, qw, yc, yd, aR, qx, ye, qy, qz, qA, qB, qC, qD, qE, qF int32
	var qG, yf, yg, fE, yh, qH, fF, fG, qI, fH, yi, qJ, fI, qK, qL, qM int32
	var yj, qN, yk, yl, qO, qP, ym, qQ, fJ, qR, fK, yn, qS, fL, fM, qT int32
	var qU, yo, qV, yp, yq, qW, qX, qY, cE, ad, yr, fN, fO, qZ, q0, q1 int32
	var ys, q2, yt, yu, q3, q4, q5, q6, q7, fP, cF, q8, fQ, q9, ra, fR int32
	var rb, fS, rc, fT, rd, re, yv, rf, yw, yx, rg, rh, ri, fU, ae, yy int32
	var fV, fW, rj, rk, rl, yz, rm, yA, yB, rn, ro, yC, yD, a5, rp, rq int32
	var yE, cG, fX, yF, rr, rs, rt, ru, yG, rv, yH, yI, rw, rx, yJ, fY int32
	var ry, rz, rA, c, yK, rB, rC, rD, yL, yM, rE, yN, yO, rF, yP, yQ int32
	var rG, yR, rH int32
	var cH, cI, cJ int64
	_, _, _, _, _, _, _, _ = rY, s3, ue, uq, uw, wj, xD, ye
	A = l2
	fZ = 0
	rI = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if fZ < rI {
		goto W
	}
	er = A + 5
E:
	if base.B2i32(l1 == 0)|base.B2i32(uint32(er) < uint32(A+4)) != 0 {
		goto X
	}
Y:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	if 14 <= cr {
		goto Z
	}
	vX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	mZ = int32(int64(vX) | int64(l3<<(uint(cr)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(mZ)
	es = mZ
	cs = cr + 3
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = cs
	if 9 <= cs {
		goto ab
	}
	if cs <= 0 {
		goto F
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m3 + 1
	v1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(m3+v1))) = uint8(es)
F:
	m4 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(m4)
	v2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m5 + aC
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = (v2-aC)&7 + aC
	v3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(m5+v3))) = uint8(A)
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m6 + aC
	v4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m7 = 8
	v5 = int32(uint32(A) >> (uint(m7) % 32))
	*(*uint8)(unsafe.Add(a, uint32(m6+v4))) = uint8(v5)
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m8 + aC
	v6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m9 = A ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(m8+v6))) = uint8(m9)
	na = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = na + aC
	v7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v8 = int32(uint32(m9) >> (uint(m7) % 32))
	*(*uint8)(unsafe.Add(a, uint32(na+v7))) = uint8(v8)
	if A != 0 {
		goto ac
	}
ad:
	wb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = wb + A
G:
	fY = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ry = l0 + fY
	rz = 0
	*(*uint16)(unsafe.Add(a, uint32(ry+152))) = uint16(rz)
	*(*uint16)(unsafe.Add(a, uint32(ry+148))) = uint16(rz)
	rA = fY + 8
	if rA != 1144 {
		fY = rA
		goto ae
	}
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2744)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2740)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2736)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2732)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2728)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2724)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2720)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2716)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2712)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2708)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2704)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2700)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2696)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2692)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2688)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2684)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2556)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2552)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2548)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2544)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2540)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2536)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2532)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2528)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2524)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2520)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2516)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2512)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2508)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2504)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2500)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2496)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2492)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2488)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2484)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2480)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2476)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2472)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2468)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2464)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2460)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2456)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2452)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2448)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2444)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2440)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = 0
	yK = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1172)) = uint16(yK)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = c
	if l3 != 0 {
		goto af
	}
ag:
	m.StepsLeft = b
	return
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = aD
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+2844))
	eO = eN + 65280
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+2856))
	if 12 <= aD {
		goto ah
	}
	eP = int32(int64(eM) | int64(eO<<(uint(aD)%32)))
	aE = aD + 5
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = aE
	if 12 <= aE {
		goto aj
	}
	eQ = int32(int64(eP) | int64(a2<<(uint(aE)%32)))
	aF = aE + 5
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = aF
	eR = d + 65533
	if 13 <= aF {
		goto al
	}
	om = int32(int64(eQ) | int64(eR<<(uint(aF)%32)))
	eS = aF + 4
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = eS
	cz = eS
	on = om
	eT = -1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+uint32(_consts[23]))))
	oo = int32(*(*uint16)(unsafe.Add(a, uint32(l0+wZ<<2)+2686)))
	eU = int32(int64(on) | int64(oo<<(uint(cz)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(eU)
	if 14 <= cz {
		goto ao
	}
	ou = eU
	eV = cz + 3
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = eV
	ov = eT + 1
	if d != ov {
		cz = eV
		on = ou
		eT = ov
		goto an
	}
	eW = 0
	if eW <= eN {
		goto aq
	}
ar:
	fi = 0
	if fi <= a2 {
		goto as
	}
at:
	qG = 0
	yf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if yf == qG {
		goto au
	}
	fE = qG
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	qH = yh + fE
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(qH+2))))
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(qH))))
	if fG == 0 {
		goto aw
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+uint32(_consts[25]))))
	fJ = qQ << 2
	qR = T + fJ
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(qR)+1030)))
	yn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	qS = int32(*(*uint16)(unsafe.Add(a, uint32(qR)+1028)))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	fM = int32(int64(yn) | int64(qS<<(uint(fL)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(fM)
	if 16-fK < fL {
		goto ax
	}
	cE = fM
	ad = fK + fL
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = ad
	if 236 <= uint32((qQ-28)&255) {
		goto az
	}
	cF = ad
	q8 = cE
aA:
	fQ = fG - 1
	if uint32(fG) < 257 {
		goto aB
	}
	q9 = int32(uint32(fQ)>>7) + 11027504
aC:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(q9))))
	fR = ra << 2
	rb = bZ + fR
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(rb)+2)))
	rc = int32(*(*uint16)(unsafe.Add(a, uint32(rb))))
	fT = int32(int64(q8) | int64(rc<<(uint(cF)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(fT)
	if 16-fS < cF {
		goto aD
	}
	fU = fT
	ae = cF + fS
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = ae
	if uint32(ra) < 4 {
		rp = ae
		goto aF
	}
	yy = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[26])))
	fV = fQ - yy
	fW = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[27])))
	if 16-fW < ae {
		goto aG
	}
	yD = int32(int64(fU) | int64(fV<<(uint(ae)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(yD)
	a5 = ae + fW
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = a5
	rp = a5
aF:
	rq = fE + 3
	yE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if uint32(rq) < uint32(yE) {
		fE = rq
		goto av
	}
	cG = rp
aH:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(T)+1026)))
	yF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	rr = int32(*(*uint16)(unsafe.Add(a, uint32(T)+1024)))
	rs = int32(int64(yF) | int64(rr<<(uint(cG)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(rs)
	if 16-fX < cG {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = fX + cG
aJ:
	goto G
aK:
	wP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	eM = int32(int64(wP) | int64(eq<<(uint(cq)%32)))
	aD = cq + 3
	goto H
X:
	et = l3 + 2
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	if 14 <= ct {
		goto aL
	}
	wh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	wi = int32(int64(wh) | int64(et<<(uint(ct)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(wi)
	ng = ct + 3
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = ng
	wj = 11028016
	nh = 0
	wk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if wk == nh {
		goto aN
	}
	eu = nh
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	ni = wm + eu
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(ni+2))))
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(ni))))
	if ew == 0 {
		goto aP
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+uint32(_consts[25]))))
	cu = nr << 2
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+uint32(_consts[28]))))
	ws = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+uint32(_consts[29]))))
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	eB = int32(int64(ws) | int64(ns<<(uint(eA)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(eB)
	if 16-ez < eA {
		goto aQ
	}
	cv = eB
	ab = ez + eA
aR:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = ab
	if 236 <= uint32((nr-28)&255) {
		goto aS
	}
	cw = ab
	nI = cv
aT:
	eF = ew - 1
	if uint32(ew) < 257 {
		goto aU
	}
	nJ = int32(uint32(eF)>>7) + 11027504
aV:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(nJ))))
	cx = nK << 2
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(cx)+uint32(_consts[30]))))
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(cx)+uint32(_consts[31]))))
	eH = int32(int64(nI) | int64(nL<<(uint(cw)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(eH)
	if 16-eG < cw {
		goto aW
	}
	eI = eH
	ac = cw + eG
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = ac
	if uint32(nK) < 4 {
		nY = ac
		goto aY
	}
	wD = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[26])))
	eJ = eF - wD
	eK = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[27])))
	if 16-eK < ac {
		goto aZ
	}
	wI = int32(int64(eI) | int64(eJ<<(uint(ac)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(wI)
	a1 = ac + eK
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = a1
	nY = a1
aY:
	nZ = eu + 3
	wJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if uint32(nZ) < uint32(wJ) {
		eu = nZ
		goto aO
	}
	cy = nY
a0:
	eL = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	wK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	n0 = int32(*(*uint16)(unsafe.Add(a, _consts[33])))
	n1 = int32(int64(wK) | int64(n0<<(uint(cy)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(n1)
	if 16-eL < cy {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = eL + cy
a2:
	goto G
W:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	rJ = *(*int32)(unsafe.Add(a, uint32(f0)+44))
	if rJ == 2 {
		goto a3
	}
a4:
	af = l0 + 2840
	cL = 0
	rT = m.G0
	h = rT - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = 2461016260608
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	f3 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = -1
	cM = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	if cL < cM {
		goto a5
	}
	f9 = cL
	ga = f5
a6:
	gb = f9
	ag = ga
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = 1
	gd = gb + gc
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = gd
	bc = 2
	ge = ag + gc
	rY = base.B2i32(ag < bc)
	if ag < bc {
		goto a8
	}
	bd = 0
a9:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+gd<<(uint(bc)%32)))) = bd
	gf = bd << 2
	gg = 1
	*(*uint16)(unsafe.Add(a, uint32(e+gf))) = uint16(gg)
	rZ = 0
	*(*uint8)(unsafe.Add(a, uint32(bd+(l0+5208)))) = uint8(rZ)
	r0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = r0 - gg
	if f4 != 0 {
		goto ba
	}
bb:
	if ag < bc {
		goto bc
	}
	cO = ag
bd:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if cP < 2 {
		gb = cP
		ag = cO
		goto a7
	}
	gh = cP
	be = cO
be:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = be
	bf = l0 + 5208
	ah = l0 + 2908
	E = int32(uint32(gh) >> 1)
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ah+E<<2)))
	gi = E << 1
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if gj < gi {
		bi = E
		goto g
	}
	F = gi
	bg = E
	gk = gj
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(e+cQ<<2))))
	if gk <= F {
		G = F
		goto h
	}
	gm = F | 1
	bh = 2
	gn = *(*int32)(unsafe.Add(a, uint32(ah+gm<<(uint(bh)%32))))
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(e+gn<<(uint(bh)%32)))))
	gq = *(*int32)(unsafe.Add(a, uint32(ah+F<<(uint(bh)%32))))
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(e+gq<<(uint(bh)%32)))))
	if uint32(gr) <= uint32(gp) {
		goto bh
	}
bi:
	G = gm
h:
	gs = 2
	cR = *(*int32)(unsafe.Add(a, uint32(ah+G<<(uint(gs)%32))))
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(e+cR<<(uint(gs)%32)))))
	if uint32(gl) < uint32(gt) {
		goto bj
	}
	if gt != gl {
		goto I
	}
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(bf+cQ))))
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(cR+bf))))
	if uint32(r6) < uint32(r5) {
		goto I
	}
	bi = bg
g:
	*(*int32)(unsafe.Add(a, uint32(ah+bi<<2))) = cQ
	gw = 1
	if gw < E {
		E = E - gw
		goto bf
	}
	r = l0 + 5208
	k = l0 + 2908
	r7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	bj = r7
	B = cM
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = 1
	gy = bj - gx
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = gy
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	bk = *(*int32)(unsafe.Add(a, uint32(k+bj<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = bk
	if bj < 3 {
		bn = gx
		goto i
	}
	gz = 2
	H = gz
	bl = 1
	gA = gy
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(e+bk<<(uint(gz)%32)))))
	if gA <= H {
		I = H
		goto j
	}
	gC = H | 1
	bm = 2
	gD = *(*int32)(unsafe.Add(a, uint32(k+gC<<(uint(bm)%32))))
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(e+gD<<(uint(bm)%32)))))
	gF = *(*int32)(unsafe.Add(a, uint32(k+H<<(uint(bm)%32))))
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(e+gF<<(uint(bm)%32)))))
	if uint32(gG) <= uint32(gE) {
		goto bm
	}
bn:
	I = gC
j:
	gH = 2
	cT = *(*int32)(unsafe.Add(a, uint32(k+I<<(uint(gH)%32))))
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(e+cT<<(uint(gH)%32)))))
	if uint32(gB) < uint32(gI) {
		goto bo
	}
	if gI != gB {
		goto J
	}
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(r+bk))))
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(cT+r))))
	if uint32(sb) < uint32(sa) {
		goto J
	}
	bn = bl
i:
	ai = 2
	*(*int32)(unsafe.Add(a, uint32(k+bn<<(uint(ai)%32)))) = bk
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	gL = 1
	gM = sc - gL
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))) = gM
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(k+gM<<(uint(ai)%32)))) = cS
	sd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	gN = sd - gL
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))) = gN
	*(*int32)(unsafe.Add(a, uint32(k+gN<<(uint(ai)%32)))) = cU
	gO = e + B<<(uint(ai)%32)
	gP = e + cU<<(uint(ai)%32)
	se = int32(*(*uint16)(unsafe.Add(a, uint32(gP))))
	gQ = e + cS<<(uint(ai)%32)
	sf = int32(*(*uint16)(unsafe.Add(a, uint32(gQ))))
	sg = se + sf
	*(*uint16)(unsafe.Add(a, uint32(gO))) = uint16(sg)
	gR = B + r
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(r+cS))))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cU+r))))
	if uint32(gT) < uint32(gS) {
		goto bp
	}
	gU = gT
bq:
	gV = 1
	sh = gU + gV
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(sh)
	*(*uint16)(unsafe.Add(a, uint32(gP)+2)) = uint16(B)
	*(*uint16)(unsafe.Add(a, uint32(gQ)+2)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = B
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if gW < 2 {
		bq = gV
		goto k
	}
	J = 2
	bo = 1
	gX = gW
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(gO))))
	if gX <= J {
		K = J
		goto l
	}
	gZ = J | 1
	bp = 2
	g0 = *(*int32)(unsafe.Add(a, uint32(k+gZ<<(uint(bp)%32))))
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(e+g0<<(uint(bp)%32)))))
	g2 = *(*int32)(unsafe.Add(a, uint32(k+J<<(uint(bp)%32))))
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(e+g2<<(uint(bp)%32)))))
	if uint32(g3) <= uint32(g1) {
		goto bs
	}
bt:
	K = gZ
l:
	g4 = 2
	cV = *(*int32)(unsafe.Add(a, uint32(k+K<<(uint(g4)%32))))
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(e+cV<<(uint(g4)%32)))))
	if uint32(gY) < uint32(g5) {
		goto bu
	}
	if g5 != gY {
		goto K
	}
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(r+cV))))
	if uint32(sl) < uint32(sk) {
		goto K
	}
	bq = bo
k:
	g8 = 1
	*(*int32)(unsafe.Add(a, uint32(k+bq<<2))) = B
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if g8 < g9 {
		bj = g9
		B = B + g8
		goto bk
	}
	sm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	ha = sm - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))) = ha
	cW = 2
	sn = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(k+ha<<(uint(cW)%32)))) = sn
	br = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(br)))
	so = *(*int32)(unsafe.Add(a, uint32(br)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(br)+16))
	hc = *(*int32)(unsafe.Add(a, uint32(br)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = cH
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = cH
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = cH
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = cH
	sp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	sq = *(*int32)(unsafe.Add(a, uint32(k+sp<<(uint(cW)%32))))
	sr = 0
	*(*uint16)(unsafe.Add(a, uint32(bs+sq<<(uint(cW)%32))+2)) = uint16(sr)
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	if 571 < cX {
		goto m
	}
	cY = l0 + 2876
	cZ = cX<<2 + l0 + 2912
	he = 0
	hf = cX - 572
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(cZ)))
	hg = 2
	hh = bt << (uint(hg) % 32)
	c0 = bs + hh
	ss = int32(*(*uint16)(unsafe.Add(a, uint32(c0)+2)))
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bs+ss<<(uint(hg)%32))+2)))
	st = base.B2i32(aj <= c1)
	if aj <= c1 {
		goto bw
	}
	bu = c1 + 1
bx:
	*(*uint16)(unsafe.Add(a, uint32(c0)+2)) = uint16(bu)
	if hd < bt {
		goto L
	}
	hi = 1
	hj = cY + bu<<(uint(hi)%32)
	su = int32(*(*uint16)(unsafe.Add(a, uint32(hj))))
	sv = su + hi
	*(*uint16)(unsafe.Add(a, uint32(hj))) = uint16(sv)
	if hc <= bt {
		goto by
	}
	c2 = 0
bz:
	sx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(c0))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = sx + hk*(c2+bu)
	if hb == 0 {
		goto L
	}
	sy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	sz = int32(*(*uint16)(unsafe.Add(a, uint32(hb+hh)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = sy + (c2+sz)*hk
L:
	c3 = he + st
	hl = hf + 1
	if hl != 0 {
		cZ = cZ + 4
		he = c3
		hf = hl
		goto bv
	}
	if c3 == 0 {
		goto m
	}
	hm = aj << 1
	hn = cY + hm
	c4 = c3
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = l0 + hm + 2878
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = c5 - 2
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(c5-4))))
	if ho == 0 {
		c5 = bv
		goto bB
	}
	bw = 2
	hp = 1
	sA = ho - hp
	*(*uint16)(unsafe.Add(a, uint32(bv-bw))) = uint16(sA)
	sB = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	sC = sB + bw
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(sC)
	sD = int32(*(*uint16)(unsafe.Add(a, uint32(hn))))
	sE = sD - hp
	*(*uint16)(unsafe.Add(a, uint32(hn))) = uint16(sE)
	if bw < c4 {
		c4 = c4 - bw
		goto bA
	}
	if aj == 0 {
		goto m
	}
	c6 = 573
	ak = aj
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(cY+ak<<1))))
	if hq != 0 {
		goto bD
	}
	hw = c6
bE:
	hx = ak - 1
	if hx != 0 {
		c6 = hw
		ak = hx
		goto bC
	}
m:
	sH = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	sI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	l = 1
	hy = sI << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(hy)
	hz = (sH + hy) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(hz)
	sJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	hA = (hz + sJ) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(hA)
	sK = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	hB = (hA + sK) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(hB)
	sL = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	hC = (hB + sL) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(hC)
	sM = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	hD = (hC + sM) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(hD)
	sN = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	hE = (hD + sN) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(hE)
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	hF = (hE + sO) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(hF)
	sP = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	hG = (hF + sP) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(hG)
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	hH = (hG + sQ) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+20)) = uint16(hH)
	sR = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	hI = (hH + sR) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+22)) = uint16(hI)
	sS = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	hJ = (hI + sS) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(hJ)
	sT = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	hK = (sT + hJ) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+26)) = uint16(hK)
	sU = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	hL = (sU + hK) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(hL)
	sV = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	sW = (hL + sV) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+30)) = uint16(sW)
	if 0 <= be {
		goto bF
	}
bG:
	am = l0 + 2852
	de = 0
	sY = m.G0
	i = sY - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = 2461016260608
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	h5 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = -1
	df = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	if de < df {
		goto bH
	}
	ib = de
	ic = h7
bI:
	id = ib
	an = ic
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = 1
	ig = id + ie
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = ig
	bB = 2
	ih = an + ie
	s3 = base.B2i32(an < bB)
	if an < bB {
		goto bK
	}
	bC = 0
bL:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+ig<<(uint(bB)%32)))) = bC
	ii = bC << 2
	ij = 1
	*(*uint16)(unsafe.Add(a, uint32(f+ii))) = uint16(ij)
	s4 = 0
	*(*uint8)(unsafe.Add(a, uint32(bC+(l0+5208)))) = uint8(s4)
	s5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = s5 - ij
	if h6 != 0 {
		goto bM
	}
bN:
	if an < bB {
		goto bO
	}
	dh = an
bP:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if di < 2 {
		id = di
		an = dh
		goto bJ
	}
	ik = di
	bD = dh
bQ:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bD
	bE = l0 + 5208
	ao = l0 + 2908
	L = int32(uint32(ik) >> 1)
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ao+L<<2)))
	il = L << 1
	im = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if im < il {
		bH = L
		goto n
	}
	N = il
	bF = L
	in = im
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = int32(*(*uint16)(unsafe.Add(a, uint32(f+dj<<2))))
	if in <= N {
		O = N
		goto o
	}
	ip = N | 1
	bG = 2
	iq = *(*int32)(unsafe.Add(a, uint32(ao+ip<<(uint(bG)%32))))
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(f+iq<<(uint(bG)%32)))))
	is = *(*int32)(unsafe.Add(a, uint32(ao+N<<(uint(bG)%32))))
	it = int32(*(*uint16)(unsafe.Add(a, uint32(f+is<<(uint(bG)%32)))))
	if uint32(it) <= uint32(ir) {
		goto bT
	}
bU:
	O = ip
o:
	iu = 2
	dk = *(*int32)(unsafe.Add(a, uint32(ao+O<<(uint(iu)%32))))
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(f+dk<<(uint(iu)%32)))))
	if uint32(io) < uint32(iv) {
		goto bV
	}
	if iv != io {
		goto M
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(bE+dj))))
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(dk+bE))))
	if uint32(tb) < uint32(ta) {
		goto M
	}
	bH = bF
n:
	*(*int32)(unsafe.Add(a, uint32(ao+bH<<2))) = dj
	iy = 1
	if iy < L {
		L = L - iy
		goto bR
	}
	s = l0 + 5208
	n = l0 + 2908
	tc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	bI = tc
	C = df
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = 1
	iA = bI - iz
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = iA
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	bJ = *(*int32)(unsafe.Add(a, uint32(n+bI<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = bJ
	if bI < 3 {
		bM = iz
		goto p
	}
	iB = 2
	P = iB
	bK = 1
	iC = iA
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(f+bJ<<(uint(iB)%32)))))
	if iC <= P {
		Q = P
		goto q
	}
	iE = P | 1
	bL = 2
	iF = *(*int32)(unsafe.Add(a, uint32(n+iE<<(uint(bL)%32))))
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(f+iF<<(uint(bL)%32)))))
	iH = *(*int32)(unsafe.Add(a, uint32(n+P<<(uint(bL)%32))))
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(f+iH<<(uint(bL)%32)))))
	if uint32(iI) <= uint32(iG) {
		goto bY
	}
bZ:
	Q = iE
q:
	iJ = 2
	dm = *(*int32)(unsafe.Add(a, uint32(n+Q<<(uint(iJ)%32))))
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(f+dm<<(uint(iJ)%32)))))
	if uint32(iD) < uint32(iK) {
		goto b0
	}
	if iK != iD {
		goto N
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(s+bJ))))
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(dm+s))))
	if uint32(tg) < uint32(tf) {
		goto N
	}
	bM = bK
p:
	ap = 2
	*(*int32)(unsafe.Add(a, uint32(n+bM<<(uint(ap)%32)))) = bJ
	th = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	iN = 1
	iO = th - iN
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))) = iO
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(n+iO<<(uint(ap)%32)))) = dl
	ti = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	iP = ti - iN
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))) = iP
	*(*int32)(unsafe.Add(a, uint32(n+iP<<(uint(ap)%32)))) = dn
	iQ = f + C<<(uint(ap)%32)
	iR = f + dn<<(uint(ap)%32)
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(iR))))
	iS = f + dl<<(uint(ap)%32)
	tk = int32(*(*uint16)(unsafe.Add(a, uint32(iS))))
	tl = tj + tk
	*(*uint16)(unsafe.Add(a, uint32(iQ))) = uint16(tl)
	iT = C + s
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(s+dl))))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(dn+s))))
	if uint32(iV) < uint32(iU) {
		goto b1
	}
	iW = iV
b2:
	iX = 1
	tm = iW + iX
	*(*uint8)(unsafe.Add(a, uint32(iT))) = uint8(tm)
	*(*uint16)(unsafe.Add(a, uint32(iR)+2)) = uint16(C)
	*(*uint16)(unsafe.Add(a, uint32(iS)+2)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = C
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if iY < 2 {
		bP = iX
		goto r
	}
	R = 2
	bN = 1
	iZ = iY
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(iQ))))
	if iZ <= R {
		S = R
		goto s
	}
	i1 = R | 1
	bO = 2
	i2 = *(*int32)(unsafe.Add(a, uint32(n+i1<<(uint(bO)%32))))
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(f+i2<<(uint(bO)%32)))))
	i4 = *(*int32)(unsafe.Add(a, uint32(n+R<<(uint(bO)%32))))
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(f+i4<<(uint(bO)%32)))))
	if uint32(i5) <= uint32(i3) {
		goto b4
	}
b5:
	S = i1
s:
	i6 = 2
	do = *(*int32)(unsafe.Add(a, uint32(n+S<<(uint(i6)%32))))
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(f+do<<(uint(i6)%32)))))
	if uint32(i0) < uint32(i7) {
		goto b6
	}
	if i7 != i0 {
		goto O
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(iT))))
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(s+do))))
	if uint32(tq) < uint32(tp) {
		goto O
	}
	bP = bN
r:
	ja = 1
	*(*int32)(unsafe.Add(a, uint32(n+bP<<2))) = C
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if ja < jb {
		bI = jb
		C = C + ja
		goto bW
	}
	tr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	jc = tr - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))) = jc
	dp = 2
	ts = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(n+jc<<(uint(dp)%32)))) = ts
	bQ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(bQ)))
	tt = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	je = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(am)))
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = cI
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = cI
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = cI
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = cI
	tu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	tv = *(*int32)(unsafe.Add(a, uint32(n+tu<<(uint(dp)%32))))
	tw = 0
	*(*uint16)(unsafe.Add(a, uint32(bR+tv<<(uint(dp)%32))+2)) = uint16(tw)
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	if 571 < dq {
		goto t
	}
	dr = l0 + 2876
	ds = dq<<2 + l0 + 2912
	jg = 0
	jh = dq - 572
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ds)))
	ji = 2
	jj = bS << (uint(ji) % 32)
	dt = bR + jj
	tx = int32(*(*uint16)(unsafe.Add(a, uint32(dt)+2)))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(bR+tx<<(uint(ji)%32))+2)))
	ty = base.B2i32(aq <= du)
	if aq <= du {
		goto b8
	}
	bT = du + 1
b9:
	*(*uint16)(unsafe.Add(a, uint32(dt)+2)) = uint16(bT)
	if jf < bS {
		goto P
	}
	jk = 1
	jl = dr + bT<<(uint(jk)%32)
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(jl))))
	tA = tz + jk
	*(*uint16)(unsafe.Add(a, uint32(jl))) = uint16(tA)
	if je <= bS {
		goto ca
	}
	dv = 0
cb:
	tC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(dt))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = tC + jm*(dv+bT)
	if jd == 0 {
		goto P
	}
	tD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	tE = int32(*(*uint16)(unsafe.Add(a, uint32(jd+jj)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = tD + (dv+tE)*jm
P:
	dw = jg + ty
	jn = jh + 1
	if jn != 0 {
		ds = ds + 4
		jg = dw
		jh = jn
		goto b7
	}
	if dw == 0 {
		goto t
	}
	jo = aq << 1
	jp = dr + jo
	dx = dw
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = l0 + jo + 2878
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = dy - 2
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(dy-4))))
	if jq == 0 {
		dy = bU
		goto cd
	}
	bV = 2
	jr = 1
	tF = jq - jr
	*(*uint16)(unsafe.Add(a, uint32(bU-bV))) = uint16(tF)
	tG = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	tH = tG + bV
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(tH)
	tI = int32(*(*uint16)(unsafe.Add(a, uint32(jp))))
	tJ = tI - jr
	*(*uint16)(unsafe.Add(a, uint32(jp))) = uint16(tJ)
	if bV < dx {
		dx = dx - bV
		goto cc
	}
	if aq == 0 {
		goto t
	}
	dz = 573
	ar = aq
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	js = int32(*(*uint16)(unsafe.Add(a, uint32(dr+ar<<1))))
	if js != 0 {
		goto cf
	}
	jy = dz
cg:
	jz = ar - 1
	if jz != 0 {
		dz = jy
		ar = jz
		goto ce
	}
t:
	tM = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	tN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	o = 1
	jA = tN << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(jA)
	jB = (tM + jA) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(jB)
	tO = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	jC = (jB + tO) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(jC)
	tP = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	jD = (jC + tP) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(jD)
	tQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	jE = (jD + tQ) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(jE)
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	jF = (jE + tR) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(jF)
	tS = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	jG = (jF + tS) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(jG)
	tT = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	jH = (jG + tT) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(jH)
	tU = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	jI = (jH + tU) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(jI)
	tV = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	jJ = (jI + tV) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(jJ)
	tW = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	jK = (jJ + tW) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+22)) = uint16(jK)
	tX = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	jL = (jK + tX) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+24)) = uint16(jL)
	tY = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	jM = (tY + jL) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+26)) = uint16(jM)
	tZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	jN = (tZ + jM) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(jN)
	t0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	t1 = (jN + t0) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+30)) = uint16(t1)
	if 0 <= bD {
		goto ch
	}
ci:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+150)))
	T = l0 + 148
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+2844))
	t3 = 65535
	*(*uint16)(unsafe.Add(a, uint32(T+dI<<2+6))) = uint16(t3)
	j7 = 0
	if j7 <= dI {
		goto cj
	}
ck:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2442)))
	bZ = l0 + 2440
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+2856))
	uf = 65535
	*(*uint16)(unsafe.Add(a, uint32(bZ+dP<<2+6))) = uint16(uf)
	ko = 0
	if ko <= dP {
		goto cl
	}
cm:
	av = l0 + 2864
	dV = 0
	ur = m.G0
	j = ur - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = 2461016260608
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	kF = *(*int32)(unsafe.Add(a, uint32(av)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = -1
	dW = *(*int32)(unsafe.Add(a, uint32(kF)+12))
	if dV < dW {
		goto cn
	}
	kL = dV
	kM = kH
co:
	kN = kL
	aw = kM
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = 1
	kP = kN + kO
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = kP
	b3 = 2
	kQ = aw + kO
	uw = base.B2i32(aw < b3)
	if aw < b3 {
		goto cq
	}
	b4 = 0
cr:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+kP<<(uint(b3)%32)))) = b4
	kR = b4 << 2
	kS = 1
	*(*uint16)(unsafe.Add(a, uint32(g+kR))) = uint16(kS)
	ux = 0
	*(*uint8)(unsafe.Add(a, uint32(b4+(l0+5208)))) = uint8(ux)
	uy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = uy - kS
	if kG != 0 {
		goto cs
	}
ct:
	if aw < b3 {
		goto cu
	}
	dY = aw
cv:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if dZ < 2 {
		kN = dZ
		aw = dY
		goto cp
	}
	kT = dZ
	b5 = dY
cw:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = b5
	b6 = l0 + 5208
	ax = l0 + 2908
	U = int32(uint32(kT) >> 1)
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ax+U<<2)))
	kU = U << 1
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if kV < kU {
		b9 = U
		goto u
	}
	V = kU
	b7 = U
	kW = kV
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = int32(*(*uint16)(unsafe.Add(a, uint32(g+d0<<2))))
	if kW <= V {
		W = V
		goto v
	}
	kY = V | 1
	b8 = 2
	kZ = *(*int32)(unsafe.Add(a, uint32(ax+kY<<(uint(b8)%32))))
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(g+kZ<<(uint(b8)%32)))))
	k1 = *(*int32)(unsafe.Add(a, uint32(ax+V<<(uint(b8)%32))))
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(g+k1<<(uint(b8)%32)))))
	if uint32(k2) <= uint32(k0) {
		goto cz
	}
cA:
	W = kY
v:
	k3 = 2
	d1 = *(*int32)(unsafe.Add(a, uint32(ax+W<<(uint(k3)%32))))
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(g+d1<<(uint(k3)%32)))))
	if uint32(kX) < uint32(k4) {
		goto cB
	}
	if k4 != kX {
		goto Q
	}
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(b6+d0))))
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(d1+b6))))
	if uint32(uE) < uint32(uD) {
		goto Q
	}
	b9 = b7
u:
	*(*int32)(unsafe.Add(a, uint32(ax+b9<<2))) = d0
	k7 = 1
	if k7 < U {
		U = U - k7
		goto cx
	}
	v = l0 + 5208
	p = l0 + 2908
	uF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	ca = uF
	D = dW
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = 1
	k9 = ca - k8
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = k9
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	cb = *(*int32)(unsafe.Add(a, uint32(p+ca<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = cb
	if ca < 3 {
		ce = k8
		goto w
	}
	la = 2
	X = la
	cc = 1
	lb = k9
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(g+cb<<(uint(la)%32)))))
	if lb <= X {
		Y = X
		goto x
	}
	ld = X | 1
	cd = 2
	le = *(*int32)(unsafe.Add(a, uint32(p+ld<<(uint(cd)%32))))
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(g+le<<(uint(cd)%32)))))
	lg = *(*int32)(unsafe.Add(a, uint32(p+X<<(uint(cd)%32))))
	lh = int32(*(*uint16)(unsafe.Add(a, uint32(g+lg<<(uint(cd)%32)))))
	if uint32(lh) <= uint32(lf) {
		goto cE
	}
cF:
	Y = ld
x:
	li = 2
	d3 = *(*int32)(unsafe.Add(a, uint32(p+Y<<(uint(li)%32))))
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(g+d3<<(uint(li)%32)))))
	if uint32(lc) < uint32(lj) {
		goto cG
	}
	if lj != lc {
		goto R
	}
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(v+cb))))
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(d3+v))))
	if uint32(uJ) < uint32(uI) {
		goto R
	}
	ce = cc
w:
	ay = 2
	*(*int32)(unsafe.Add(a, uint32(p+ce<<(uint(ay)%32)))) = cb
	uK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	lm = 1
	ln = uK - lm
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))) = ln
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(p+ln<<(uint(ay)%32)))) = d2
	uL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	lo = uL - lm
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))) = lo
	*(*int32)(unsafe.Add(a, uint32(p+lo<<(uint(ay)%32)))) = d4
	lp = g + D<<(uint(ay)%32)
	lq = g + d4<<(uint(ay)%32)
	uM = int32(*(*uint16)(unsafe.Add(a, uint32(lq))))
	lr = g + d2<<(uint(ay)%32)
	uN = int32(*(*uint16)(unsafe.Add(a, uint32(lr))))
	uO = uM + uN
	*(*uint16)(unsafe.Add(a, uint32(lp))) = uint16(uO)
	ls = D + v
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(v+d2))))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(d4+v))))
	if uint32(lu) < uint32(lt) {
		goto cH
	}
	lv = lu
cI:
	lw = 1
	uP = lv + lw
	*(*uint8)(unsafe.Add(a, uint32(ls))) = uint8(uP)
	*(*uint16)(unsafe.Add(a, uint32(lq)+2)) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(lr)+2)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = D
	lx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if lx < 2 {
		ch = lw
		goto y
	}
	Z = 2
	cf = 1
	ly = lx
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lz = int32(*(*uint16)(unsafe.Add(a, uint32(lp))))
	if ly <= Z {
		aa = Z
		goto z
	}
	lA = Z | 1
	cg = 2
	lB = *(*int32)(unsafe.Add(a, uint32(p+lA<<(uint(cg)%32))))
	lC = int32(*(*uint16)(unsafe.Add(a, uint32(g+lB<<(uint(cg)%32)))))
	lD = *(*int32)(unsafe.Add(a, uint32(p+Z<<(uint(cg)%32))))
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(g+lD<<(uint(cg)%32)))))
	if uint32(lE) <= uint32(lC) {
		goto cK
	}
cL:
	aa = lA
z:
	lF = 2
	d5 = *(*int32)(unsafe.Add(a, uint32(p+aa<<(uint(lF)%32))))
	lG = int32(*(*uint16)(unsafe.Add(a, uint32(g+d5<<(uint(lF)%32)))))
	if uint32(lz) < uint32(lG) {
		goto cM
	}
	if lG != lz {
		goto S
	}
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(ls))))
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(v+d5))))
	if uint32(uT) < uint32(uS) {
		goto S
	}
	ch = cf
y:
	lJ = 1
	*(*int32)(unsafe.Add(a, uint32(p+ch<<2))) = D
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if lJ < lK {
		ca = lK
		D = D + lJ
		goto cC
	}
	uU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	lL = uU - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))) = lL
	d6 = 2
	uV = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(p+lL<<(uint(d6)%32)))) = uV
	ci = *(*int32)(unsafe.Add(a, uint32(av)+8))
	lM = *(*int32)(unsafe.Add(a, uint32(ci)))
	uW = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	lN = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	lO = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(av)))
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = cJ
	uX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	uY = *(*int32)(unsafe.Add(a, uint32(p+uX<<(uint(d6)%32))))
	uZ = 0
	*(*uint16)(unsafe.Add(a, uint32(cj+uY<<(uint(d6)%32))+2)) = uint16(uZ)
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	if 571 < d7 {
		goto A
	}
	d8 = l0 + 2876
	d9 = d7<<2 + l0 + 2912
	lP = 0
	lQ = d7 - 572
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d9)))
	lR = 2
	lS = ck << (uint(lR) % 32)
	ea = cj + lS
	u0 = int32(*(*uint16)(unsafe.Add(a, uint32(ea)+2)))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(cj+u0<<(uint(lR)%32))+2)))
	u1 = base.B2i32(az <= eb)
	if az <= eb {
		goto cO
	}
	cl = eb + 1
cP:
	*(*uint16)(unsafe.Add(a, uint32(ea)+2)) = uint16(cl)
	if lO < ck {
		goto T
	}
	lT = 1
	lU = d8 + cl<<(uint(lT)%32)
	u2 = int32(*(*uint16)(unsafe.Add(a, uint32(lU))))
	u3 = u2 + lT
	*(*uint16)(unsafe.Add(a, uint32(lU))) = uint16(u3)
	if lN <= ck {
		goto cQ
	}
	ec = 0
cR:
	u5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(ea))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = u5 + lV*(ec+cl)
	if lM == 0 {
		goto T
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(lM+lS)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = u6 + (ec+u7)*lV
T:
	ed = lP + u1
	lW = lQ + 1
	if lW != 0 {
		d9 = d9 + 4
		lP = ed
		lQ = lW
		goto cN
	}
	if ed == 0 {
		goto A
	}
	lX = az << 1
	lY = d8 + lX
	ee = ed
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = l0 + lX + 2878
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = ef - 2
	lZ = int32(*(*uint16)(unsafe.Add(a, uint32(ef-4))))
	if lZ == 0 {
		ef = cm
		goto cT
	}
	cn = 2
	l4 = 1
	u8 = lZ - l4
	*(*uint16)(unsafe.Add(a, uint32(cm-cn))) = uint16(u8)
	u9 = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	va = u9 + cn
	*(*uint16)(unsafe.Add(a, uint32(cm))) = uint16(va)
	vb = int32(*(*uint16)(unsafe.Add(a, uint32(lY))))
	vc = vb - l4
	*(*uint16)(unsafe.Add(a, uint32(lY))) = uint16(vc)
	if cn < ee {
		ee = ee - cn
		goto cS
	}
	if az == 0 {
		goto A
	}
	eg = 573
	aA = az
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(d8+aA<<1))))
	if l5 != 0 {
		goto cV
	}
	mb = eg
cW:
	mc = aA - 1
	if mc != 0 {
		eg = mb
		aA = mc
		goto cU
	}
A:
	vf = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	vg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	q = 1
	md = vg << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(md)
	me = (vf + md) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(me)
	vh = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	mf = (me + vh) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(mf)
	vi = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	mg = (mf + vi) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(mg)
	vj = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	mh = (mg + vj) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+10)) = uint16(mh)
	vk = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	mi = (mh + vk) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+12)) = uint16(mi)
	vl = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	mj = (mi + vl) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+14)) = uint16(mj)
	vm = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	mk = (mj + vm) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(mk)
	vn = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	ml = (mk + vn) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+18)) = uint16(ml)
	vo = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	mm = (ml + vo) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+20)) = uint16(mm)
	vp = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	mn = (mm + vp) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+22)) = uint16(mn)
	vq = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	mo = (mn + vq) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+24)) = uint16(mo)
	vr = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	mp = (vr + mo) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+26)) = uint16(mp)
	vs = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	mq = (vs + mp) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(mq)
	vt = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	vu = (mq + vt) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+30)) = uint16(vu)
	if 0 <= b5 {
		goto cX
	}
cY:
	vw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	vx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2746)))
	if vx != 0 {
		d = 18
		goto a
	}
	vy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2690)))
	if vy != 0 {
		d = 17
		goto a
	}
	vz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2742)))
	if vz != 0 {
		d = 16
		goto a
	}
	vA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2694)))
	if vA != 0 {
		d = 15
		goto a
	}
	vB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2738)))
	if vB != 0 {
		d = 14
		goto a
	}
	vC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2698)))
	if vC != 0 {
		d = 13
		goto a
	}
	vD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2734)))
	if vD != 0 {
		d = 12
		goto a
	}
	vE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2702)))
	if vE != 0 {
		d = 11
		goto a
	}
	vF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2730)))
	if vF != 0 {
		d = 10
		goto a
	}
	vG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2706)))
	if vG != 0 {
		d = 9
		goto a
	}
	vH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2726)))
	if vH != 0 {
		d = 8
		goto a
	}
	vI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2710)))
	if vI != 0 {
		d = 7
		goto a
	}
	vJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2722)))
	if vJ != 0 {
		d = 6
		goto a
	}
	vK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2714)))
	if vK != 0 {
		d = 5
		goto a
	}
	vL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2718)))
	if vL != 0 {
		d = 4
		goto a
	}
	vM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2686)))
	if vM != 0 {
		goto cZ
	}
	mK = 2
c0:
	d = mK
a:
	eo = 3
	mL = vw + d*eo
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = mL + 17
	vN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	ep = int32(uint32(vN+10) >> (uint(eo) % 32))
	mM = int32(uint32(mL+27) >> (uint(eo) % 32))
	if uint32(ep) <= uint32(mM) {
		er = ep
		goto E
	}
	vO = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if vO == 4 {
		er = ep
		goto E
	}
	if uint32(A+4) <= uint32(mM) {
		goto c1
	}
	mN = 0
c2:
	if mN != 0 {
		goto Y
	}
	eq = l3 + 4
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	if cq < 14 {
		goto aK
	}
	vP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	mO = int32(int64(vP) | int64(eq<<(uint(cq)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(mO)
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mP + mQ
	vQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(mP+vQ))) = uint8(mO)
	mR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mR + mQ
	vR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(mR+vR))) = uint8(vS)
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	eM = int32(uint32(eq&65535) >> (uint(16-mS) % 32))
	aD = mS - 13
	goto H
a3:
	a6 = -201342849
	a7 = fZ
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6&1 == 0 {
		goto U
	}
	rK = int32(*(*uint16)(unsafe.Add(a, uint32(l0+a7+148))))
	if rK == 0 {
		goto U
	}
	a9 = 0
B:
	*(*int32)(unsafe.Add(a, uint32(f0)+44)) = a9
	goto a4
c4:
	rM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+184)))
	if rM != 0 {
		goto b
	}
	rN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+188)))
	if rN != 0 {
		goto b
	}
	rO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+200)))
	if rO != 0 {
		goto b
	}
	cK = 0
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = l0 + cK
	rP = int32(*(*uint16)(unsafe.Add(a, uint32(a8+276))))
	if rP != 0 {
		goto b
	}
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(a8+280))))
	if rQ != 0 {
		goto b
	}
	rR = int32(*(*uint16)(unsafe.Add(a, uint32(a8+284))))
	if rR != 0 {
		goto b
	}
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(a8+288))))
	if rS != 0 {
		goto b
	}
	f2 = cK + 16
	if f2 != 896 {
		cK = f2
		goto c5
	}
	a9 = 0
	goto B
U:
	if a6&2 == 0 {
		goto c6
	}
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(l0+a7+152))))
	if rL != 0 {
		a9 = 0
		goto B
	}
c6:
	f1 = a7 + 8
	if f1 != 128 {
		a6 = int32(uint32(a6) >> 2)
		a7 = f1
		goto c3
	}
	goto c4
b:
	a9 = 1
	goto B
a5:
	aS = cL
	ba = e
	f6 = f5
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rU = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if rU != 0 {
		goto c8
	}
	rX = 0
	*(*uint16)(unsafe.Add(a, uint32(ba+2))) = uint16(rX)
	bb = f6
c9:
	f8 = aS + 1
	if cM != f8 {
		aS = f8
		ba = ba + 4
		f6 = bb
		goto c7
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if 1 < cN {
		gh = cN
		be = bb
		goto be
	}
	f9 = cN
	ga = bb
	goto a6
c8:
	rV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	f7 = rV + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = f7
	*(*int32)(unsafe.Add(a, uint32(l0+2908+f7<<2))) = aS
	rW = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+(l0+5208)))) = uint8(rW)
	bb = aS
	goto c9
a8:
	bd = ge
	goto a9
ba:
	r1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	r2 = int32(*(*uint16)(unsafe.Add(a, uint32(f4+gf)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = r1 - r2
	goto bb
bc:
	cO = ge
	goto bd
da:
	bi = G
	goto g
bh:
	if gp != gr {
		G = F
		goto h
	}
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(gn+bf))))
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(bf+gq))))
	if uint32(r4) < uint32(r3) {
		G = F
		goto h
	}
	goto bi
bj:
	bi = bg
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(ah+bg<<2))) = cR
	gu = G << 1
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if gu <= gv {
		F = gu
		bg = G
		gk = gv
		goto bg
	}
	goto da
db:
	bn = I
	goto i
bm:
	if gE != gG {
		I = H
		goto j
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(gD+r))))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(r+gF))))
	if uint32(r9) < uint32(r8) {
		I = H
		goto j
	}
	goto bn
bo:
	bn = bl
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(k+bl<<2))) = cT
	gJ = I << 1
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if gJ <= gK {
		H = gJ
		bl = I
		gA = gK
		goto bl
	}
	goto db
bp:
	gU = gS
	goto bq
dc:
	bq = K
	goto k
bs:
	if g1 != g3 {
		K = J
		goto l
	}
	si = int32(*(*uint8)(unsafe.Add(a, uint32(r+g0))))
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(r+g2))))
	if uint32(sj) < uint32(si) {
		K = J
		goto l
	}
	goto bt
bu:
	bq = bo
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(k+bo<<2))) = cV
	g6 = K << 1
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if g6 <= g7 {
		J = g6
		bo = K
		gX = g7
		goto br
	}
	goto dc
bw:
	bu = aj
	goto bx
by:
	sw = *(*int32)(unsafe.Add(a, uint32(so+(bt-hc)<<2)))
	c2 = sw
	goto bz
bD:
	c7 = c6
	hr = hq
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = l0 + 2904 + c7<<2
	hs = c7
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = hs - 1
	ht = *(*int32)(unsafe.Add(a, uint32(c8)))
	if hd < ht {
		c8 = c8 - 4
		hs = c9
		goto de
	}
	da = bs + ht<<2
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(da)+2)))
	if hu != ak {
		goto df
	}
dg:
	hv = hr - 1
	if hv != 0 {
		c7 = c9
		hr = hv
		goto dd
	}
	hw = c9
	goto bE
df:
	sF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = sF + sG*(ak-hu)
	*(*uint16)(unsafe.Add(a, uint32(da)+2)) = uint16(ak)
	goto dg
bF:
	bx = 0
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = e + bx<<2
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(hM)+2)))
	if aT != 0 {
		goto di
	}
dj:
	if bx != be {
		bx = bx + 1
		goto dh
	}
	goto bG
di:
	hN = 1
	hO = h + aT<<(uint(hN)%32)
	db = int32(*(*uint16)(unsafe.Add(a, uint32(hO))))
	sX = db + hN
	*(*uint16)(unsafe.Add(a, uint32(hO))) = uint16(sX)
	hP = aT & 3
	hQ = 0
	if 4 <= uint32(aT) {
		goto dk
	}
	hY = db
	hZ = hQ
dl:
	dd = hY
	h0 = hZ
	h1 = hP
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 1
	h2 = h0 | dd&by
	h3 = h1 - by
	if h3 != 0 {
		dd = int32(uint32(dd) >> (uint(by) % 32))
		h0 = h2 << (uint(by) % 32)
		h1 = h3
		goto dm
	}
	h4 = h2
dn:
	*(*uint16)(unsafe.Add(a, uint32(hM))) = uint16(h4)
	goto dj
dk:
	hR = aT & 65532
	al = db
	hS = hQ
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = 1
	dc = 2
	hT = int32(uint32(al)>>3)&aU | (int32(uint32(al)>>(uint(dc)%32))&aU|(al&dc|(hS|al&aU)<<(uint(dc)%32)))<<(uint(aU)%32)
	hU = hT << (uint(aU) % 32)
	hV = 4
	hW = int32(uint32(al) >> (uint(hV) % 32))
	hX = hR - hV
	if hX != 0 {
		hR = hX
		al = hW
		hS = hU
		goto do
	}
	if hP == 0 {
		h4 = hT
		goto dn
	}
	hY = hW
	hZ = hU
	goto dl
bH:
	aV = de
	bz = f
	h8 = h7
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sZ = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	if sZ != 0 {
		goto dq
	}
	s2 = 0
	*(*uint16)(unsafe.Add(a, uint32(bz+2))) = uint16(s2)
	bA = h8
dr:
	ia = aV + 1
	if df != ia {
		aV = ia
		bz = bz + 4
		h8 = bA
		goto dp
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if 1 < dg {
		ik = dg
		bD = bA
		goto bQ
	}
	ib = dg
	ic = bA
	goto bI
dq:
	s0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	h9 = s0 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = h9
	*(*int32)(unsafe.Add(a, uint32(l0+2908+h9<<2))) = aV
	s1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aV+(l0+5208)))) = uint8(s1)
	bA = aV
	goto dr
bK:
	bC = ih
	goto bL
bM:
	s6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	s7 = int32(*(*uint16)(unsafe.Add(a, uint32(h6+ii)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = s6 - s7
	goto bN
bO:
	dh = ih
	goto bP
ds:
	bH = O
	goto n
bT:
	if ir != it {
		O = N
		goto o
	}
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(iq+bE))))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(bE+is))))
	if uint32(s9) < uint32(s8) {
		O = N
		goto o
	}
	goto bU
bV:
	bH = bF
	goto n
M:
	*(*int32)(unsafe.Add(a, uint32(ao+bF<<2))) = dk
	iw = O << 1
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if iw <= ix {
		N = iw
		bF = O
		in = ix
		goto bS
	}
	goto ds
dt:
	bM = Q
	goto p
bY:
	if iG != iI {
		Q = P
		goto q
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(iF+s))))
	te = int32(*(*uint8)(unsafe.Add(a, uint32(s+iH))))
	if uint32(te) < uint32(td) {
		Q = P
		goto q
	}
	goto bZ
b0:
	bM = bK
	goto p
N:
	*(*int32)(unsafe.Add(a, uint32(n+bK<<2))) = dm
	iL = Q << 1
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if iL <= iM {
		P = iL
		bK = Q
		iC = iM
		goto bX
	}
	goto dt
b1:
	iW = iU
	goto b2
du:
	bP = S
	goto r
b4:
	if i3 != i5 {
		S = R
		goto s
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(s+i2))))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(s+i4))))
	if uint32(to) < uint32(tn) {
		S = R
		goto s
	}
	goto b5
b6:
	bP = bN
	goto r
O:
	*(*int32)(unsafe.Add(a, uint32(n+bN<<2))) = do
	i8 = S << 1
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if i8 <= i9 {
		R = i8
		bN = S
		iZ = i9
		goto b3
	}
	goto du
b8:
	bT = aq
	goto b9
ca:
	tB = *(*int32)(unsafe.Add(a, uint32(tt+(bS-je)<<2)))
	dv = tB
	goto cb
cf:
	dA = dz
	jt = js
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = l0 + 2904 + dA<<2
	ju = dA
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = ju - 1
	jv = *(*int32)(unsafe.Add(a, uint32(dB)))
	if jf < jv {
		dB = dB - 4
		ju = dC
		goto dw
	}
	dD = bR + jv<<2
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(dD)+2)))
	if jw != ar {
		goto dx
	}
dy:
	jx = jt - 1
	if jx != 0 {
		dA = dC
		jt = jx
		goto dv
	}
	jy = dC
	goto cg
dx:
	tK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	tL = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = tK + tL*(ar-jw)
	*(*uint16)(unsafe.Add(a, uint32(dD)+2)) = uint16(ar)
	goto dy
ch:
	bW = 0
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jO = f + bW<<2
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(jO)+2)))
	if aW != 0 {
		goto dA
	}
dB:
	if bW != bD {
		bW = bW + 1
		goto dz
	}
	goto ci
dA:
	jP = 1
	jQ = i + aW<<(uint(jP)%32)
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(jQ))))
	t2 = dE + jP
	*(*uint16)(unsafe.Add(a, uint32(jQ))) = uint16(t2)
	jR = aW & 3
	jS = 0
	if 4 <= uint32(aW) {
		goto dC
	}
	j0 = dE
	j1 = jS
dD:
	dG = j0
	j2 = j1
	j3 = jR
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = 1
	j4 = j2 | dG&bX
	j5 = j3 - bX
	if j5 != 0 {
		dG = int32(uint32(dG) >> (uint(bX) % 32))
		j2 = j4 << (uint(bX) % 32)
		j3 = j5
		goto dE
	}
	j6 = j4
dF:
	*(*uint16)(unsafe.Add(a, uint32(jO))) = uint16(j6)
	goto dB
dC:
	jT = aW & 65532
	as = dE
	jU = jS
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 1
	dF = 2
	jV = int32(uint32(as)>>3)&aX | (int32(uint32(as)>>(uint(dF)%32))&aX|(as&dF|(jU|as&aX)<<(uint(dF)%32)))<<(uint(aX)%32)
	jW = jV << (uint(aX) % 32)
	jX = 4
	jY = int32(uint32(as) >> (uint(jX) % 32))
	jZ = jT - jX
	if jZ != 0 {
		jT = jZ
		as = jY
		jU = jW
		goto dG
	}
	if jR == 0 {
		j6 = jV
		goto dF
	}
	j0 = jY
	j1 = jW
	goto dD
cj:
	if dH != 0 {
		goto dH
	}
	j8 = 138
dI:
	if dH != 0 {
		goto dJ
	}
	j9 = 3
dK:
	ka = l0 + 2684
	t = dH
	dJ = j7
	dK = l0 + 154
	dL = -1
	dM = j9
	dN = j8
	kb = dI + 1
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(dK))))
	bY = dJ + 1
	if base.B2i32(t != at)|base.B2i32(dN <= bY) == 0 {
		goto dM
	}
	if bY < dM {
		goto dN
	}
	if t != 0 {
		goto dO
	}
	if dJ <= 9 {
		goto dP
	}
	uc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	ud = uc + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(ud)
C:
	ke = 0
	if at == ke {
		goto dQ
	}
	ue = base.B2i32(at == t)
	if at == t {
		goto dR
	}
	kf = 4
dS:
	if at == t {
		goto dT
	}
	kg = 7
dU:
	kh = kf
	ki = kg
dV:
	kj = ke
	kk = t
	kl = kh
	km = ki
dW:
	kn = kb - 1
	if kn != 0 {
		t = at
		dJ = kj
		dK = dK + 4
		dL = kk
		dM = kl
		dN = km
		kb = kn
		goto dL
	}
	goto ck
dH:
	j8 = 7
	goto dI
dJ:
	j9 = 4
	goto dK
dM:
	kj = bY
	kk = dL
	kl = dM
	km = dN
	goto dW
dN:
	kc = ka + t<<2
	t4 = int32(*(*uint16)(unsafe.Add(a, uint32(kc))))
	t5 = t4 + bY
	*(*uint16)(unsafe.Add(a, uint32(kc))) = uint16(t5)
	goto C
dO:
	if t != dL {
		goto dX
	}
dY:
	t8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	t9 = t8 + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(t9)
	goto C
dX:
	kd = ka + t<<2
	t6 = int32(*(*uint16)(unsafe.Add(a, uint32(kd))))
	t7 = t6 + 1
	*(*uint16)(unsafe.Add(a, uint32(kd))) = uint16(t7)
	goto dY
dP:
	ua = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	ub = ua + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(ub)
	goto C
dQ:
	kh = 3
	ki = 138
	goto dV
dR:
	kf = 3
	goto dS
dT:
	kg = 6
	goto dU
cl:
	if dO != 0 {
		goto dZ
	}
	kp = 138
d0:
	if dO != 0 {
		goto d1
	}
	kq = 3
d2:
	kr = l0 + 2684
	u = dO
	dQ = ko
	dR = l0 + 2446
	dS = -1
	dT = kq
	dU = kp
	ks = dP + 1
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	b0 = dQ + 1
	if base.B2i32(u != au)|base.B2i32(dU <= b0) == 0 {
		goto d4
	}
	if b0 < dT {
		goto d5
	}
	if u != 0 {
		goto d6
	}
	if dQ <= 9 {
		goto d7
	}
	uo = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	up = uo + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(up)
D:
	kv = 0
	if au == kv {
		goto d8
	}
	uq = base.B2i32(au == u)
	if au == u {
		goto d9
	}
	kw = 4
ea:
	if au == u {
		goto eb
	}
	kx = 7
ec:
	ky = kw
	kz = kx
ed:
	kA = kv
	kB = u
	kC = ky
	kD = kz
ee:
	kE = ks - 1
	if kE != 0 {
		u = au
		dQ = kA
		dR = dR + 4
		dS = kB
		dT = kC
		dU = kD
		ks = kE
		goto d3
	}
	goto cm
dZ:
	kp = 7
	goto d0
d1:
	kq = 4
	goto d2
d4:
	kA = b0
	kB = dS
	kC = dT
	kD = dU
	goto ee
d5:
	kt = kr + u<<2
	ug = int32(*(*uint16)(unsafe.Add(a, uint32(kt))))
	uh = ug + b0
	*(*uint16)(unsafe.Add(a, uint32(kt))) = uint16(uh)
	goto D
d6:
	if u != dS {
		goto ef
	}
eg:
	uk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	ul = uk + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(ul)
	goto D
ef:
	ku = kr + u<<2
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(ku))))
	uj = ui + 1
	*(*uint16)(unsafe.Add(a, uint32(ku))) = uint16(uj)
	goto eg
d7:
	um = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	un = um + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(un)
	goto D
d8:
	ky = 3
	kz = 138
	goto ed
d9:
	kw = 3
	goto ea
eb:
	kx = 6
	goto ec
cn:
	aY = dV
	b1 = g
	kI = kH
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	us = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	if us != 0 {
		goto ei
	}
	uv = 0
	*(*uint16)(unsafe.Add(a, uint32(b1+2))) = uint16(uv)
	b2 = kI
ej:
	kK = aY + 1
	if dW != kK {
		aY = kK
		b1 = b1 + 4
		kI = b2
		goto eh
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if 1 < dX {
		kT = dX
		b5 = b2
		goto cw
	}
	kL = dX
	kM = b2
	goto co
ei:
	ut = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	kJ = ut + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = kJ
	*(*int32)(unsafe.Add(a, uint32(l0+2908+kJ<<2))) = aY
	uu = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+(l0+5208)))) = uint8(uu)
	b2 = aY
	goto ej
cq:
	b4 = kQ
	goto cr
cs:
	uz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	uA = int32(*(*uint16)(unsafe.Add(a, uint32(kG+kR)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = uz - uA
	goto ct
cu:
	dY = kQ
	goto cv
ek:
	b9 = W
	goto u
cz:
	if k0 != k2 {
		W = V
		goto v
	}
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(kZ+b6))))
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(b6+k1))))
	if uint32(uC) < uint32(uB) {
		W = V
		goto v
	}
	goto cA
cB:
	b9 = b7
	goto u
Q:
	*(*int32)(unsafe.Add(a, uint32(ax+b7<<2))) = d1
	k5 = W << 1
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if k5 <= k6 {
		V = k5
		b7 = W
		kW = k6
		goto cy
	}
	goto ek
el:
	ce = Y
	goto w
cE:
	if lf != lh {
		Y = X
		goto x
	}
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(le+v))))
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(v+lg))))
	if uint32(uH) < uint32(uG) {
		Y = X
		goto x
	}
	goto cF
cG:
	ce = cc
	goto w
R:
	*(*int32)(unsafe.Add(a, uint32(p+cc<<2))) = d3
	lk = Y << 1
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if lk <= ll {
		X = lk
		cc = Y
		lb = ll
		goto cD
	}
	goto el
cH:
	lv = lt
	goto cI
em:
	ch = aa
	goto y
cK:
	if lC != lE {
		aa = Z
		goto z
	}
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(v+lB))))
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(v+lD))))
	if uint32(uR) < uint32(uQ) {
		aa = Z
		goto z
	}
	goto cL
cM:
	ch = cf
	goto y
S:
	*(*int32)(unsafe.Add(a, uint32(p+cf<<2))) = d5
	lH = aa << 1
	lI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if lH <= lI {
		Z = lH
		cf = aa
		ly = lI
		goto cJ
	}
	goto em
cO:
	cl = az
	goto cP
cQ:
	u4 = *(*int32)(unsafe.Add(a, uint32(uW+(ck-lN)<<2)))
	ec = u4
	goto cR
cV:
	eh = eg
	l6 = l5
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = l0 + 2904 + eh<<2
	l7 = eh
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = l7 - 1
	l8 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if lO < l8 {
		ei = ei - 4
		l7 = ej
		goto eo
	}
	ek = cj + l8<<2
	l9 = int32(*(*uint16)(unsafe.Add(a, uint32(ek)+2)))
	if l9 != aA {
		goto ep
	}
eq:
	ma = l6 - 1
	if ma != 0 {
		eh = ej
		l6 = ma
		goto en
	}
	mb = ej
	goto cW
ep:
	vd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	ve = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = vd + ve*(aA-l9)
	*(*uint16)(unsafe.Add(a, uint32(ek)+2)) = uint16(aA)
	goto eq
cX:
	co = 0
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mr = g + co<<2
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(mr)+2)))
	if aZ != 0 {
		goto es
	}
et:
	if co != b5 {
		co = co + 1
		goto er
	}
	goto cY
es:
	ms = 1
	mt = j + aZ<<(uint(ms)%32)
	el = int32(*(*uint16)(unsafe.Add(a, uint32(mt))))
	vv = el + ms
	*(*uint16)(unsafe.Add(a, uint32(mt))) = uint16(vv)
	mu = aZ & 3
	mv = 0
	if 4 <= uint32(aZ) {
		goto eu
	}
	mD = el
	mE = mv
ev:
	en = mD
	mF = mE
	mG = mu
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = 1
	mH = mF | en&cp
	mI = mG - cp
	if mI != 0 {
		en = int32(uint32(en) >> (uint(cp) % 32))
		mF = mH << (uint(cp) % 32)
		mG = mI
		goto ew
	}
	mJ = mH
ex:
	*(*uint16)(unsafe.Add(a, uint32(mr))) = uint16(mJ)
	goto et
eu:
	mw = aZ & 65532
	aB = el
	mx = mv
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 1
	em = 2
	my = int32(uint32(aB)>>3)&a0 | (int32(uint32(aB)>>(uint(em)%32))&a0|(aB&em|(mx|aB&a0)<<(uint(em)%32)))<<(uint(a0)%32)
	mz = my << (uint(a0) % 32)
	mA = 4
	mB = int32(uint32(aB) >> (uint(mA) % 32))
	mC = mw - mA
	if mC != 0 {
		mw = mC
		aB = mB
		mx = mz
		goto ey
	}
	if mu == 0 {
		mJ = my
		goto ex
	}
	mD = mB
	mE = mz
	goto ev
cZ:
	mK = 3
	goto c0
c1:
	mN = l1
	goto c2
Z:
	vT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	mT = int32(int64(vT) | int64(l3<<(uint(cr)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(mT)
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mU + mV
	vU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(mU+vU))) = uint8(mT)
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mW + mV
	vV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(mW+vV))) = uint8(vW)
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	mY = int32(uint32(l3&65535) >> (uint(16-mX) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(mY)
	es = mY
	cs = mX - 13
	goto aa
ab:
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m0 + m1
	vY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(m0+vY))) = uint8(es)
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m2 + m1
	vZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(m2+vZ))) = uint8(v0)
	goto F
ac:
	v9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, v9+wa, l1, A)
	goto ad
aL:
	wc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	nb = int32(int64(wc) | int64(et<<(uint(ct)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(nb)
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nc + nd
	wd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nc+wd))) = uint8(nb)
	ne = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ne + nd
	we = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(ne+we))) = uint8(wf)
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	wg = int32(uint32(et&65535) >> (uint(16-nf) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(wg)
	ng = nf - 13
	goto aM
aN:
	wl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	cy = wl
	goto a0
aP:
	nj = ev << 2
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(nj)+uint32(_consts[37]))))
	wn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	nk = int32(*(*uint16)(unsafe.Add(a, uint32(nj)+uint32(_consts[38]))))
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	nl = int32(int64(wn) | int64(nk<<(uint(ey)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(nl)
	if !(16-ex < ey) {
		a1 = ex + ey
		goto f
	}
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nn = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nm + nn
	wo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nm+wo))) = uint8(nl)
	no = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = no + nn
	wp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(no+wp))) = uint8(wq)
	np = 16
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	wr = int32(uint32(nk) >> (uint(np-nq) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(wr)
	a1 = ex + nq - np
	goto f
aQ:
	nt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nu = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nt + nu
	wt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nt+wt))) = uint8(eB)
	nv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nv + nu
	wu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(nv+wu))) = uint8(wv)
	nw = 16
	nx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	ny = int32(uint32(ns) >> (uint(nw-nx) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(ny)
	cv = ny
	ab = ez + nx - nw
	goto aR
aS:
	ww = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[39])))
	eC = ev - ww
	eD = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[40])))
	if 16-eD < ab {
		goto ez
	}
	nG = int32(int64(cv) | int64(eC<<(uint(ab)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(nG)
	nH = nG
	eE = ab + eD
eA:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = eE
	cw = eE
	nI = nH
	goto aT
ez:
	nz = int32(int64(cv) | int64(eC<<(uint(ab)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(nz)
	nA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nA + nB
	wx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nA+wx))) = uint8(nz)
	nC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nC + nB
	wy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(nC+wy))) = uint8(wz)
	nD = 16
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	nF = int32(uint32(eC&65535) >> (uint(nD-nE) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(nF)
	nH = nF
	eE = nE + eD - nD
	goto eA
aU:
	nJ = eF + 11027248
	goto aV
aW:
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nM + nN
	wA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nM+wA))) = uint8(eH)
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nO + nN
	wB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(nO+wB))) = uint8(wC)
	nP = 16
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	nR = int32(uint32(nL) >> (uint(nP-nQ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(nR)
	eI = nR
	ac = nQ + eG - nP
	goto aX
aZ:
	nS = int32(int64(eI) | int64(eJ<<(uint(ac)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(nS)
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nT + nU
	wE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nT+wE))) = uint8(nS)
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nV + nU
	wF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(nV+wF))) = uint8(wG)
	nW = 16
	nX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	wH = int32(uint32(eJ&65535) >> (uint(nW-nX) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(wH)
	a1 = nX + eK - nW
	goto f
a1:
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n2 + n3
	wL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(n2+wL))) = uint8(n1)
	n4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n4 + n3
	wM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(n4+wM))) = uint8(wN)
	n5 = 16
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	wO = int32(uint32(n0) >> (uint(n5-n6) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(wO)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = n6 + eL - n5
	goto a2
ah:
	n7 = int32(int64(eM) | int64(eO<<(uint(aD)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(n7)
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n8 + n9
	wQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(n8+wQ))) = uint8(n7)
	oa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oa + n9
	wR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(oa+wR))) = uint8(wS)
	ob = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	eP = int32(uint32(eO&65535) >> (uint(16-ob) % 32))
	aE = ob - 11
	goto ai
aj:
	oc = int32(int64(eP) | int64(a2<<(uint(aE)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(oc)
	od = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oe = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = od + oe
	wT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(od+wT))) = uint8(oc)
	of = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = of + oe
	wU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(of+wU))) = uint8(wV)
	og = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	eQ = int32(uint32(a2&65535) >> (uint(16-og) % 32))
	aF = og - 11
	goto ak
al:
	oh = int32(int64(eQ) | int64(eR<<(uint(aF)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(oh)
	oi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oi + oj
	wW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oi+wW))) = uint8(oh)
	ok = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ok + oj
	wX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(ok+wX))) = uint8(wY)
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	om = int32(uint32(eR&65535) >> (uint(16-ol) % 32))
	eS = ol - 12
	goto am
ao:
	op = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = op + oq
	w0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(op+w0))) = uint8(eU)
	or = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = or + oq
	w1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(or+w1))) = uint8(w2)
	os = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	ot = int32(uint32(oo) >> (uint(16-os) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(ot)
	ou = ot
	eV = os - 13
	goto ap
aq:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(T)+2)))
	if eX != 0 {
		goto eB
	}
	ow = 3
eC:
	if eX != 0 {
		goto eD
	}
	ox = 138
eE:
	oy = l0 + 2684
	eY = ow
	aG = eW
	eZ = ox
	e0 = -1
	w = eX
	e1 = eW
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oz = 1
	oA = e1 + oz
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(T+oA<<2)+2)))
	a3 = aG + oz
	if base.B2i32(w != aH)|base.B2i32(eZ <= a3) == 0 {
		goto eG
	}
	if a3 < eY {
		goto eH
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	if w != 0 {
		goto eI
	}
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	if aG <= 9 {
		goto eJ
	}
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	fe = int32(int64(o5) | int64(ph<<(uint(x)%32)))
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
	if 16-ff < x {
		goto eK
	}
	aK = ff + x
	fg = fe
eL:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = aK
	fh = aG + 65526
	if 10 <= aK {
		goto eM
	}
	xC = int32(int64(fg) | int64(fh<<(uint(aK)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(xC)
	aL = aK + 7
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = aL
eN:
	ps = 0
	if aH == ps {
		goto eO
	}
	xD = base.B2i32(w == aH)
	if w == aH {
		goto eP
	}
	pt = 7
eQ:
	if w == aH {
		goto eR
	}
	pu = 4
eS:
	pv = pt
	pw = pu
eT:
	px = pw
	py = ps
	pz = pv
	pA = w
eU:
	if eN != e1 {
		eY = px
		aG = py
		eZ = pz
		e0 = pA
		w = aH
		e1 = oA
		goto eF
	}
	goto ar
eB:
	ow = 4
	goto eC
eD:
	ox = 7
	goto eE
eG:
	px = eY
	py = a3
	pz = eZ
	pA = e0
	goto eU
eH:
	oB = oy + w<<2
	w3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	oC = a3
	cA = w3
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	oD = int32(*(*uint16)(unsafe.Add(a, uint32(oB))))
	oE = int32(int64(w4) | int64(oD<<(uint(cA)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(oE)
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(oB)+2)))
	if 16-e2 < cA {
		goto eW
	}
	e3 = e2 + cA
eX:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = e3
	oK = oC - 1
	if oK != 0 {
		oC = oK
		cA = e3
		goto eV
	}
	goto eN
eW:
	oF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oF + oG
	w5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oF+w5))) = uint8(oE)
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oH + oG
	w6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(oH+w6))) = uint8(w7)
	oI = 16
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	w8 = int32(uint32(oD) >> (uint(oI-oJ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(w8)
	e3 = e2 + oJ - oI
	goto eX
eI:
	if e0 == w {
		goto eY
	}
	w9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	oL = oy + w<<2
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(oL))))
	oN = int32(int64(w9) | int64(oM<<(uint(x)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(oN)
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(oL)+2)))
	if 16-e4 < x {
		goto eZ
	}
	e5 = e4 + x
e0:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = e5
	oT = aG
	cB = e5
e1:
	xe = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	e6 = int32(int64(xe) | int64(oU<<(uint(cB)%32)))
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-e7 < cB {
		goto e2
	}
	aI = e7 + cB
	e8 = e6
e3:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = aI
	e9 = oT + 65533
	if 15 <= aI {
		goto e4
	}
	xm = int32(int64(e8) | int64(e9<<(uint(aI)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(xm)
	aL = aI + 2
	goto c
eY:
	oT = a3
	cB = x
	goto e1
eZ:
	oO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oO + oP
	xa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oO+xa))) = uint8(oN)
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oQ + oP
	xb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(oQ+xb))) = uint8(xc)
	oR = 16
	oS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	xd = int32(uint32(oM) >> (uint(oR-oS) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(xd)
	e5 = e4 + oS - oR
	goto e0
e2:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(e6)
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oV + oW
	xf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oV+xf))) = uint8(e6)
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oX + oW
	xg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(oX+xg))) = uint8(xh)
	oY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	oZ = 16
	aI = e7 + oY - oZ
	e8 = int32(uint32(oU) >> (uint(oZ-oY) % 32))
	goto e3
e4:
	o0 = int32(int64(e8) | int64(e9<<(uint(aI)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(o0)
	o1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o1 + o2
	xi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(o1+xi))) = uint8(o0)
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o3 + o2
	xj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(o3+xj))) = uint8(xk)
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	xl = int32(uint32(e9&65535) >> (uint(16-o4) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(xl)
	aL = o4 - 14
	goto c
eJ:
	o6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	fa = int32(int64(o5) | int64(o6<<(uint(x)%32)))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
	if 16-fb < x {
		goto e5
	}
	aJ = fb + x
	fc = fa
e6:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = aJ
	fd = aG + 65534
	if 14 <= aJ {
		goto e7
	}
	xu = int32(int64(fc) | int64(fd<<(uint(aJ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(xu)
	aL = aJ + 3
	goto c
e5:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(fa)
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o7 + o8
	xn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(o7+xn))) = uint8(fa)
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o9 + o8
	xo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(o9+xo))) = uint8(xp)
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	pb = 16
	aJ = fb + pa - pb
	fc = int32(uint32(o6) >> (uint(pb-pa) % 32))
	goto e6
e7:
	pc = int32(int64(fc) | int64(fd<<(uint(aJ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(pc)
	pd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pe = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pd + pe
	xq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pd+xq))) = uint8(pc)
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pf + pe
	xr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(pf+xr))) = uint8(xs)
	pg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	xt = int32(uint32(fd&65535) >> (uint(16-pg) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(xt)
	aL = pg - 13
	goto c
eK:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(fe)
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pi + pj
	xv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pi+xv))) = uint8(fe)
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pk + pj
	xw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(pk+xw))) = uint8(xx)
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	pm = 16
	aK = ff + pl - pm
	fg = int32(uint32(ph) >> (uint(pm-pl) % 32))
	goto eL
eM:
	pn = int32(int64(fg) | int64(fh<<(uint(aK)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(pn)
	po = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pp = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = po + pp
	xy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(po+xy))) = uint8(pn)
	pq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pq + pp
	xz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(pq+xz))) = uint8(xA)
	pr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	xB = int32(uint32(fh&65535) >> (uint(16-pr) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(xB)
	aL = pr - 9
	goto c
eO:
	pv = 138
	pw = 3
	goto eT
eP:
	pt = 6
	goto eQ
eR:
	pu = 3
	goto eS
as:
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(bZ)+2)))
	if fj != 0 {
		goto e8
	}
	pB = 3
e9:
	if fj != 0 {
		goto fa
	}
	pC = 138
fb:
	pD = l0 + 2684
	fk = pB
	aM = fi
	fl = pC
	fm = -1
	y = fj
	fn = fi
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pE = 1
	pF = fn + pE
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+pF<<2)+2)))
	a4 = aM + pE
	if base.B2i32(y != aN)|base.B2i32(fl <= a4) == 0 {
		goto fd
	}
	if a4 < fk {
		goto fe
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	if y != 0 {
		goto ff
	}
	qa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	if aM <= 9 {
		goto fg
	}
	qm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	fA = int32(int64(qa) | int64(qm<<(uint(z)%32)))
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
	if 16-fB < z {
		goto fh
	}
	aQ = fB + z
	fC = fA
fi:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = aQ
	fD = aM + 65526
	if 10 <= aQ {
		goto fj
	}
	yd = int32(int64(fC) | int64(fD<<(uint(aQ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(yd)
	aR = aQ + 7
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = aR
fk:
	qx = 0
	if aN == qx {
		goto fl
	}
	ye = base.B2i32(y == aN)
	if y == aN {
		goto fm
	}
	qy = 7
fn:
	if y == aN {
		goto fo
	}
	qz = 4
fp:
	qA = qy
	qB = qz
fq:
	qC = qB
	qD = qx
	qE = qA
	qF = y
fr:
	if a2 != fn {
		fk = qC
		aM = qD
		fl = qE
		fm = qF
		y = aN
		fn = pF
		goto fc
	}
	goto at
e8:
	pB = 4
	goto e9
fa:
	pC = 7
	goto fb
fd:
	qC = fk
	qD = a4
	qE = fl
	qF = fm
	goto fr
fe:
	pG = pD + y<<2
	xE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	pH = a4
	cC = xE
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	pI = int32(*(*uint16)(unsafe.Add(a, uint32(pG))))
	pJ = int32(int64(xF) | int64(pI<<(uint(cC)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(pJ)
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(pG)+2)))
	if 16-fo < cC {
		goto ft
	}
	fp = fo + cC
fu:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = fp
	pP = pH - 1
	if pP != 0 {
		pH = pP
		cC = fp
		goto fs
	}
	goto fk
ft:
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pK + pL
	xG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pK+xG))) = uint8(pJ)
	pM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pM + pL
	xH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(pM+xH))) = uint8(xI)
	pN = 16
	pO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	xJ = int32(uint32(pI) >> (uint(pN-pO) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(xJ)
	fp = fo + pO - pN
	goto fu
ff:
	if fm == y {
		goto fv
	}
	xK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	pQ = pD + y<<2
	pR = int32(*(*uint16)(unsafe.Add(a, uint32(pQ))))
	pS = int32(int64(xK) | int64(pR<<(uint(z)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(pS)
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(pQ)+2)))
	if 16-fq < z {
		goto fw
	}
	fr = fq + z
fx:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = fr
	pY = aM
	cD = fr
fy:
	xP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	fs = int32(int64(xP) | int64(pZ<<(uint(cD)%32)))
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-ft < cD {
		goto fz
	}
	aO = ft + cD
	fu = fs
fA:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = aO
	fv = pY + 65533
	if 15 <= aO {
		goto fB
	}
	xX = int32(int64(fu) | int64(fv<<(uint(aO)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(xX)
	aR = aO + 2
	goto d
fv:
	pY = a4
	cD = z
	goto fy
fw:
	pT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pT + pU
	xL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pT+xL))) = uint8(pS)
	pV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pV + pU
	xM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(pV+xM))) = uint8(xN)
	pW = 16
	pX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	xO = int32(uint32(pR) >> (uint(pW-pX) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(xO)
	fr = fq + pX - pW
	goto fx
fz:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(fs)
	p0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p0 + p1
	xQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(p0+xQ))) = uint8(fs)
	p2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p2 + p1
	xR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(p2+xR))) = uint8(xS)
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	p4 = 16
	aO = ft + p3 - p4
	fu = int32(uint32(pZ) >> (uint(p4-p3) % 32))
	goto fA
fB:
	p5 = int32(int64(fu) | int64(fv<<(uint(aO)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(p5)
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p6 + p7
	xT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(p6+xT))) = uint8(p5)
	p8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p8 + p7
	xU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(p8+xU))) = uint8(xV)
	p9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	xW = int32(uint32(fv&65535) >> (uint(16-p9) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(xW)
	aR = p9 - 14
	goto d
fg:
	qb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	fw = int32(int64(qa) | int64(qb<<(uint(z)%32)))
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
	if 16-fx < z {
		goto fC
	}
	aP = fx + z
	fy = fw
fD:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = aP
	fz = aM + 65534
	if 14 <= aP {
		goto fE
	}
	x5 = int32(int64(fy) | int64(fz<<(uint(aP)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(x5)
	aR = aP + 3
	goto d
fC:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(fw)
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qc + qd
	xY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qc+xY))) = uint8(fw)
	qe = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qe + qd
	xZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(qe+xZ))) = uint8(x0)
	qf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	qg = 16
	aP = fx + qf - qg
	fy = int32(uint32(qb) >> (uint(qg-qf) % 32))
	goto fD
fE:
	qh = int32(int64(fy) | int64(fz<<(uint(aP)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(qh)
	qi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qi + qj
	x1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qi+x1))) = uint8(qh)
	qk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qk + qj
	x2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(qk+x2))) = uint8(x3)
	ql = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	x4 = int32(uint32(fz&65535) >> (uint(16-ql) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(x4)
	aR = ql - 13
	goto d
fh:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(fA)
	qn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qn + qo
	x6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qn+x6))) = uint8(fA)
	qp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qp + qo
	x7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(qp+x7))) = uint8(x8)
	qq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	qr = 16
	aQ = fB + qq - qr
	fC = int32(uint32(qm) >> (uint(qr-qq) % 32))
	goto fi
fj:
	qs = int32(int64(fC) | int64(fD<<(uint(aQ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(qs)
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qu = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qt + qu
	x9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qt+x9))) = uint8(qs)
	qv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qv + qu
	ya = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(qv+ya))) = uint8(yb)
	qw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	yc = int32(uint32(fD&65535) >> (uint(16-qw) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(yc)
	aR = qw - 9
	goto d
fl:
	qA = 138
	qB = 3
	goto fq
fm:
	qy = 6
	goto fn
fo:
	qz = 3
	goto fp
au:
	yg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	cG = yg
	goto aH
aw:
	qI = T + fF<<2
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(qI)+2)))
	yi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	qJ = int32(*(*uint16)(unsafe.Add(a, uint32(qI))))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	qK = int32(int64(yi) | int64(qJ<<(uint(fI)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(qK)
	if !(16-fH < fI) {
		a5 = fH + fI
		goto e
	}
	qL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qL + qM
	yj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qL+yj))) = uint8(qK)
	qN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qN + qM
	yk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(qN+yk))) = uint8(yl)
	qO = 16
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	ym = int32(uint32(qJ) >> (uint(qO-qP) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(ym)
	a5 = fH + qP - qO
	goto e
ax:
	qT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qT + qU
	yo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qT+yo))) = uint8(fM)
	qV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qV + qU
	yp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(qV+yp))) = uint8(yq)
	qW = 16
	qX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	qY = int32(uint32(qS) >> (uint(qW-qX) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(qY)
	cE = qY
	ad = fK + qX - qW
	goto ay
az:
	yr = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[39])))
	fN = fF - yr
	fO = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[40])))
	if 16-fO < ad {
		goto fF
	}
	q6 = int32(int64(cE) | int64(fN<<(uint(ad)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(q6)
	q7 = q6
	fP = ad + fO
fG:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = fP
	cF = fP
	q8 = q7
	goto aA
fF:
	qZ = int32(int64(cE) | int64(fN<<(uint(ad)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(qZ)
	q0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q0 + q1
	ys = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(q0+ys))) = uint8(qZ)
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q2 + q1
	yt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(q2+yt))) = uint8(yu)
	q3 = 16
	q4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	q5 = int32(uint32(fN&65535) >> (uint(q3-q4) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(q5)
	q7 = q5
	fP = q4 + fO - q3
	goto fG
aB:
	q9 = fQ + 11027248
	goto aC
aD:
	rd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	re = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rd + re
	yv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(rd+yv))) = uint8(fT)
	rf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rf + re
	yw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(rf+yw))) = uint8(yx)
	rg = 16
	rh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	ri = int32(uint32(rc) >> (uint(rg-rh) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(ri)
	fU = ri
	ae = rh + fS - rg
	goto aE
aG:
	rj = int32(int64(fU) | int64(fV<<(uint(ae)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(rj)
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rk + rl
	yz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(rk+yz))) = uint8(rj)
	rm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rm + rl
	yA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(rm+yA))) = uint8(yB)
	rn = 16
	ro = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	yC = int32(uint32(fV&65535) >> (uint(rn-ro) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(yC)
	a5 = ro + fW - rn
	goto e
aI:
	rt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ru = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rt + ru
	yG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(rt+yG))) = uint8(rs)
	rv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rv + ru
	yH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(rv+yH))) = uint8(yI)
	rw = 16
	rx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	yJ = int32(uint32(rr) >> (uint(rw-rx) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(yJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = rx + fX - rw
	goto aJ
af:
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	if 9 <= rB {
		goto fH
	}
	if rB <= 0 {
		goto V
	}
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rF + 1
	yP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(rF+yP))) = uint8(yQ)
V:
	rG = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uint16(rG)
	yR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = rG
	rH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = (yR-rH)&7 + rH
	goto ag
fH:
	rC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rC + rD
	yL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(rC+yL))) = uint8(yM)
	rE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rE + rD
	yN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(rE+yN))) = uint8(yO)
	goto V
}
func Fn12216(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, b7, b8, b9, S, al, T, am, ca, cb, cc, C, an, ao, cd, U int32
	var ap, ce, aq, cf, ar, cg, ch, as, J, at, V, ci, au, cj, k, c int32
	var av, aw, ax, ck, cl, ay, cm, cn, az, aA, co, cp, cq, cr, aB, aC int32
	var aD, g, cs, ct, cu, cv, cw, cx, aE, cy, cz, cA, aF, cB, cC, cD int32
	var W, cE, aG, cF, l, d, aH, aI, aJ, cG, cH, aK, cI, cJ, aL, aM int32
	var cK, cL, cM, cN, aN, aO, aP, h, cO, cP, cQ, cR, cS, cT, aQ, cU int32
	var cV, cW, X, K, aR, D, cX, L, cY, aS, cZ, c0, c1, c2, c3, c4 int32
	var aT, aU, N, c5, c6, aV, Y, c7, aW, Z, c8, aX, aY, aZ, O, a0 int32
	var a1, p, a2, c9, da, db, dc, P, q, a3, v, w, Q, a4, dd, de int32
	var df, dg, dh, di, E, r, a5, a6, dj, s, dk, a7, a8, dl, dm, a9 int32
	var ba, dn, do, bb, bc, dp, dq, bd, be, dr, ds, bf, bg, dt, du, bh int32
	var bi, dv, dw, bj, bk, dx, dy, t, bl, F, dz, dA, u, y, z, bm int32
	var bn, R, A, dB, dC, dD, bo, B, dE, G, aa, bp, H, dF, dG, bq int32
	var dH, ab, br, dI, dJ, bs, dK, bt, dL, bu, dM, dN, ac, bv, dO, bw int32
	var bx, dP, ad, dQ, ae, dR, by, dS, dT, dU, x, af, dV, dW, bz, dX int32
	var dY, dZ, d0, d1, d2, bA, bB, d3, bC, ag, bD, ah, d4, bE, d5, n int32
	var e, bF, bG, bH, d6, d7, bI, d8, d9, bJ, bK, ea, eb, ec, ed, bL int32
	var bM, bN, i, ee, ef, eg, eh, ei, ej, bO, ek, el, em, en, eo, ep int32
	var I, bP, bQ, eq, bR, bS, er, bT, es, bU, et, eu, ev, ew, ai, ex int32
	var bV, ey, ez, o, f, bW, bX, bY, eA, eB, bZ, eC, eD, b0, b1, eE int32
	var eF, eG, eH, b2, b3, b4, j, eI, eJ, eK, eL, eM, eN, b5, eO, eP int32
	var b6, eQ, eR, eS, aj, eT, eU int32
	ak = l0 + 148
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 262 <= uint32(b7) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn12210(m, l0)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1|base.B2i32(262 <= uint32(S)) == 0 {
		goto o
	}
	if S != 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ca != 0 {
		goto q
	}
r:
	as = 2
	J = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(as) <= uint32(J) {
		goto s
	}
	at = J
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))) = at
	if l1 == 4 {
		goto u
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if cD == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= W {
		goto v
	}
	aG = 0
w:
	m.StepsLeft = b - 1
	Fn12203(m, l0, aG, J-W, 0)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cF
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	if aH == 16 {
		goto x
	}
	if aH < 8 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aM + 1
	cK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(aM+cK))) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[18]))) = uint16(cM)
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	aN = cN - 8
z:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17]))) = aN
y:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(aO) < uint32(aP) {
		goto A
	}
	h = aP
B:
	if h == 0 {
		goto i
	}
	if h != 0 {
		goto C
	}
D:
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cQ + h
	cR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cR + h
	cS = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cS + h
	cT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cT - h
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aQ - h
	if aQ != h {
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cU
i:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	if cW != 0 {
		goto h
	}
	m.StepsLeft = b
	return 0
E:
	m.StepsLeft = b
	return 0
e:
	if base.B2i32(uint32(G) < 3)|base.B2i32(uint32(G) < uint32(aa)) == 0 {
		goto F
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if en != 0 {
		goto G
	}
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aj
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eT + aj
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = eU - aj
	goto d
j:
	D = 2
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aS = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1+L+D))))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aT = c0 & int32(int64(c2)^int64(c3<<(uint(c4)%32)))
	aU = cZ + aT<<(uint(aS)%32)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	*(*uint16)(unsafe.Add(a, uint32(cX+L&cY<<(uint(aS)%32)))) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aT
	*(*uint16)(unsafe.Add(a, uint32(aU))) = uint16(L)
	if N == 0 {
		G = K
		aa = D
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(c5) <= uint32(K) {
		B = D
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(c6-262) < uint32(L-N) {
		B = D
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(Y) < uint32(c7) {
		goto H
	}
	aW = int32(uint32(aV) >> 2)
I:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aX = Z - c8 + 262
	if uint32(aX) <= uint32(Z) {
		goto J
	}
	aY = 0
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(aZ) < uint32(O) {
		goto L
	}
	a0 = O
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = a1 + Z
	a2 = Y + p
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(a2-1))))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	P = N
	q = Y
	a3 = aW
	v = c9
	w = da
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P + a1
	a4 = Q + q
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if dd != v {
		u = q
		y = v
		z = w
		goto c
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a4-1))))
	if de != w {
		u = q
		y = v
		z = w
		goto c
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if df != dg {
		u = q
		y = v
		z = w
		goto c
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if dh != di {
		u = q
		y = v
		z = w
		goto c
	}
	E = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = E + p
	a5 = 3
	a6 = r + a5
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	s = E + Q
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(s+a5))))
	if dj != dk {
		t = a6
		goto a
	}
	a7 = 4
	a8 = r + a7
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(s+a7))))
	if dl != dm {
		t = a8
		goto a
	}
	a9 = 5
	ba = r + a9
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(s+a9))))
	if dn != do {
		t = ba
		goto a
	}
	bb = 6
	bc = r + bb
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(s+bb))))
	if dp != dq {
		t = bc
		goto a
	}
	bd = 7
	be = r + bd
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(s+bd))))
	if dr != ds {
		t = be
		goto a
	}
	bf = 8
	bg = r + bf
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(s+bf))))
	if dt != du {
		t = bg
		goto a
	}
	bh = 9
	bi = r + bh
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(s+bh))))
	if dv != dw {
		t = bi
		goto a
	}
	bj = E + 8
	bk = 10
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(r+bk))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(s+bk))))
	if dx == dy {
		goto P
	}
Q:
	t = bj + p + 2
a:
	bl = t - (p + 258)
	F = bl + 258
	if F <= q {
		u = q
		y = v
		z = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = P
	if a0 <= F {
		goto R
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(F+p))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bl+p+257))))
	u = F
	y = dz
	z = dA
c:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(dc+P&db<<1))))
	if uint32(bm) <= uint32(aY) {
		R = u
		goto k
	}
	bn = a3 - 1
	if bn != 0 {
		P = bm
		q = u
		a3 = bn
		v = y
		w = z
		goto N
	}
	R = u
k:
	if uint32(R) < uint32(O) {
		goto S
	}
	A = O
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = A
	if 5 < uint32(A) {
		B = A
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if dB != 1 {
		goto U
	}
V:
	bo = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bo
	B = bo
b:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	G = dE
	aa = B
	goto e
n:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	K = b9
	aR = b8
	goto j
o:
	m.StepsLeft = b
	return 0
p:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if 2 < uint32(S) {
		K = T
		aR = al
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = T
	am = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = am
	G = T
	aa = am
	goto e
q:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	C = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(cb+cc-C))))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = ao + C
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+cd))) = uint8(U)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = ap + C
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(ap+ce))) = uint8(U)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = aq + C
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(aq+cf))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = U
	ar = ak + an<<2
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	ch = cg + C
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(ch)
	goto r
s:
	at = as
	goto t
f:
	m.StepsLeft = b
	return X
u:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= V {
		goto W
	}
	au = 0
X:
	m.StepsLeft = b - 1
	Fn12203(m, l0, au, J-V, 1)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cj
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(k)+28))
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if av == 16 {
		goto Y
	}
	if av < 8 {
		goto Z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA + 1
	co = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(aA+co))) = uint8(cp)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint16(cq)
	cr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	aB = cr - 8
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = aB
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(aC) < uint32(aD) {
		goto ab
	}
	g = aD
ac:
	if g == 0 {
		goto l
	}
	if g != 0 {
		goto ad
	}
ae:
	cu = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cu + g
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cv + g
	cw = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cw + g
	cx = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cx - g
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aE - g
	if aE != g {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cy
l:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	if cA == 0 {
		goto af
	}
ag:
	m.StepsLeft = b
	return 3
W:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = ci + V
	goto X
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw + ax
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(aw+ck))) = uint8(cl)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay + ax
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(ay+cm))) = uint8(cn)
	az = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint16(az)
	aB = az
	goto aa
ab:
	g = aC
	goto ac
ad:
	cs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, cs, ct, g)
	goto ae
af:
	aF = 2
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cB != 0 {
		X = aF
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cC != 0 {
		X = aF
		goto f
	}
	goto ag
h:
	X = 1
	goto f
v:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aG = cE + W
	goto w
x:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aI + aJ
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(aI+cG))) = uint8(cH)
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aK + aJ
	cI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(aK+cI))) = uint8(cJ)
	aL = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[18]))) = uint16(aL)
	aN = aL
	goto z
A:
	h = aO
	goto B
C:
	cO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, cO, cP, h)
	goto D
H:
	aW = aV
	goto I
J:
	aY = aX
	goto K
L:
	a0 = aZ
	goto M
P:
	if uint32(E+2) < 250 {
		E = bj
		goto O
	}
	goto Q
R:
	R = F
	goto k
S:
	A = R
	goto T
U:
	if A != 3 {
		B = A
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if uint32(dC-dD) < 4097 {
		B = 3
		goto b
	}
	goto V
F:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = bp + H
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ab = bq + (dH ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bp+dG))) = uint8(ab)
	br = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = br + H
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	dJ = int32(uint32(ab) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(br+dI))) = uint8(dJ)
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = bs + H
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	bt = G - 3
	*(*uint8)(unsafe.Add(a, uint32(bs+dK))) = uint8(bt)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bt&255)+uint32(_consts[25]))))
	bu = l0 + 1176 + dL<<2
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	dN = dM + H
	*(*uint16)(unsafe.Add(a, uint32(bu))) = uint16(dN)
	ac = (ab - H) & 65535
	if uint32(ac) < 256 {
		goto ah
	}
	bv = int32(uint32(ac)>>7) + 11027504
ai:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	bw = 2
	bx = l0 + 2440 + dO<<(uint(bw)%32)
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	ad = 1
	dQ = dP + ad
	*(*uint16)(unsafe.Add(a, uint32(bx))) = uint16(dQ)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ae - bw
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = dR - ae + ad
	by = 3
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	x = dS + ad
	af = ae - by
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = x
	if uint32(x) <= uint32(dF+bq-by) {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = af
	bC = 1
	ag = x + bC
	bD = af - bC
	if bD != -1 {
		x = ag
		af = bD
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	if dT != dU {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= ah {
		goto am
	}
	bE = 0
an:
	m.StepsLeft = b - 1
	Fn12203(m, l0, bE, ag-ah, 0)
	a = m.M
	b = m.StepsLeft
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d5
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	if bF == 16 {
		goto ao
	}
	if bF < 8 {
		goto ap
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bK + 1
	ea = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(bK+ea))) = uint8(eb)
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = uint16(ec)
	ed = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	bL = ed - 8
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))) = bL
ap:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if uint32(bM) < uint32(bN) {
		goto ar
	}
	i = bN
as:
	if i == 0 {
		goto m
	}
	if i != 0 {
		goto at
	}
au:
	eg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = eg + i
	eh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eh + i
	ei = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ei + i
	ej = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ej - i
	bO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bO - i
	if bO != i {
		goto m
	}
	ek = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ek
m:
	el = *(*int32)(unsafe.Add(a, uint32(l0)))
	em = *(*int32)(unsafe.Add(a, uint32(el)+16))
	if em != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
ah:
	bv = ac + 11027248
	goto ai
ak:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bz = 1
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+x+2))))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bA = dY & int32(int64(d0)^int64(d1<<(uint(d2)%32)))
	bB = dX + bA<<(uint(bz)%32)
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	*(*uint16)(unsafe.Add(a, uint32(dV+dW&x<<(uint(bz)%32)))) = uint16(d3)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bA
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(x)
	goto al
am:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bE = d4 + ah
	goto an
ao:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bG + bH
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(bG+d6))) = uint8(d7)
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bI + bH
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(bI+d8))) = uint8(d9)
	bJ = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = uint16(bJ)
	bL = bJ
	goto aq
ar:
	i = bM
	goto as
at:
	ee = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, ee, ef, i)
	goto au
G:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	I = 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(eo+ep-I))))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = bQ + I
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(bQ+eq))) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = bS + I
	er = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(bS+er))) = uint8(bR)
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = bT + I
	es = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(bT+es))) = uint8(bP)
	bU = ak + bP<<2
	et = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	eu = et + I
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(eu)
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	if ev != ew {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= ai {
		goto av
	}
	bV = 0
aw:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = b - 1
	Fn12203(m, l0, bV, ey-ai, 0)
	a = m.M
	b = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ez
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	if bW == 16 {
		goto ax
	}
	if bW < 8 {
		goto ay
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b1 + 1
	eE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(b1+eE))) = uint8(eF)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))) = uint16(eG)
	eH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	b2 = eH - 8
az:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))) = b2
ay:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if uint32(b3) < uint32(b4) {
		goto aA
	}
	j = b4
aB:
	if j == 0 {
		goto g
	}
	if j != 0 {
		goto aC
	}
aD:
	eK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = eK + j
	eL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eL + j
	eM = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = eM + j
	eN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = eN - j
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b5 - j
	if b5 != j {
		goto g
	}
	eO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eO
g:
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	b6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eP + b6
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = eQ - b6
	eR = *(*int32)(unsafe.Add(a, uint32(l0)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+16))
	if eS != 0 {
		goto d
	}
	goto E
av:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bV = ex + ai
	goto aw
ax:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bX + bY
	eA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(bX+eA))) = uint8(eB)
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bZ + bY
	eC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(bZ+eC))) = uint8(eD)
	b0 = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))) = uint16(b0)
	b2 = b0
	goto az
aA:
	j = b3
	goto aB
aC:
	eI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	base.MemoryCopy(m, eI, eJ, j)
	goto aD
}
func Fn12233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, O, h, x, y, P, z, Q, A, i, c, j, d, k, B, R int32
	var S, l, C, D, E, n, o, T, U, V, F, p, e, q, f, r int32
	var G, W, X, s, H, I, J, t, u, Y, Z, aa, K, L, g, ab int32
	var ac, ad, v, ae, af, N, ag, ah, ai, aj int32
	_ = ai
	w = 0
	O = m.G0
	h = O - 16
	m.G0 = h
	x = 43
	m.StepsLeft = a - 1
	y = Fn18577(m, l2, x)
	b = m.M
	a = m.StepsLeft
	P = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if P == x {
		goto f
	}
	z = w
g:
	if z != 0 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(b, _consts[43])))
	if A != 0 {
		goto i
	}
	E = l1
j:
	n = E
	o = 0
b:
	m.StepsLeft = a - 1
	T = Fn18479(m, o)
	b = m.M
	a = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	V = Fn18479(m, U)
	b = m.M
	a = m.StepsLeft
	if T-V != 0 {
		goto k
	}
	L = 16
l:
	m.StepsLeft = a - 1
	g = Fn3195(m, L+l1, l2, l3|48, l4, l5)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	ac = Fn908(m, g, 1, h+12, 8)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto m
	}
d:
	m.StepsLeft = a - 1
	ai = Fn3155(m, g, 3)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	m.G0 = h + 16
	m.StepsLeft = a
	return w
f:
	z = y
	goto g
h:
	m.StepsLeft = a - 1
	Fn3094(m, l0, l5, 8, 36, 8943918, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
i:
	i = 8898640
	c = l1
	j = 15
	d = A
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	B = 0
	if base.B2i32(k == B)|base.B2i32(j == B) != 0 {
		n = c
		o = d
		goto b
	}
	if d != k {
		goto o
	}
p:
	l = 1
	C = c + l
	D = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if D != 0 {
		i = i + l
		c = C
		j = j - l
		d = D
		goto n
	}
	E = C
	goto j
o:
	m.StepsLeft = a - 1
	R = Fn18479(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	S = Fn18479(m, k)
	b = m.M
	a = m.StepsLeft
	if R != S {
		n = c
		o = d
		goto b
	}
	goto p
k:
	F = int32(*(*uint8)(unsafe.Add(b, _consts[44])))
	if F != 0 {
		goto q
	}
	J = l1
r:
	t = J
	u = 0
e:
	m.StepsLeft = a - 1
	Y = Fn18479(m, u)
	b = m.M
	a = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	m.StepsLeft = a - 1
	aa = Fn18479(m, Z)
	b = m.M
	a = m.StepsLeft
	if Y-aa != 0 {
		goto s
	}
	K = 5
t:
	L = K
	goto l
q:
	p = 8853367
	e = l1
	q = 4
	f = F
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	G = 0
	if base.B2i32(r == G)|base.B2i32(q == G) != 0 {
		t = e
		u = f
		goto e
	}
	if f != r {
		goto v
	}
w:
	s = 1
	H = e + s
	I = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if I != 0 {
		p = p + s
		e = H
		q = q - s
		f = I
		goto u
	}
	J = H
	goto r
v:
	m.StepsLeft = a - 1
	W = Fn18479(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	X = Fn18479(m, r)
	b = m.M
	a = m.StepsLeft
	if W != X {
		t = e
		u = f
		goto e
	}
	goto w
s:
	K = 0
	goto t
m:
	*(*int32)(unsafe.Add(b, _consts[45])) = 52
	m.StepsLeft = a - 1
	v = Fn4987(m)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(v)+4)) = g
	af = m.G0
	N = af - 16
	m.G0 = N
	m.G0 = N + 16
	*(*int32)(unsafe.Add(b, uint32(v))) = 0
	m.StepsLeft = a - 1
	Fn4966(m, v)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3094(m, l0, l5, l3, 21, 8741543, 0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13723(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dk, p, dl, aF, dm, dn, do, dp, dq, bn, bo, bp, aG, aH, am, i int32
	var aI, dr, ds, dt, du, dv, bq, an, br, bs, u, bt, bu, bv, bw, bx int32
	var q, n, v, by, y, bz, w, dw, dx, bA, dy, dz, ao, dA, bB, dB int32
	var r, bC, bD, bE, c, d, f, aJ, bF, e, g, z, dC, bG, dD, bH int32
	var bI, bJ, aK, aL, aM, A, B, C, ap, aN, D, dE, bK, dF, E, F int32
	var bL, G, dG, bM, dH, aO, bN, aP, H, dI, bO, dJ, bP, bQ, bR, aQ int32
	var aR, aS, I, J, K, aq, aT, L, dK, bS, dL, N, O, bT, P, dM int32
	var bU, dN, aU, bV, aV, Q, dO, bW, dP, bX, bY, bZ, aW, aX, aY, R int32
	var S, T, ar, aZ, U, dQ, b0, dR, V, W, b1, X, dS, b2, dT, a0 int32
	var b3, a1, Y, dU, b4, dV, b5, b6, b7, a2, a3, a4, Z, aa, ab, as int32
	var a5, ac, dW, b8, dX, ad, ae, b9, af, dY, ca, dZ, a6, cb, a7, l int32
	var o, cc, a8, cd, ce, cf, s, h, j, x, cg, ch, ci, cj, ck, a9 int32
	var ba, bb, cl, bc, cm, ag, cn, co, cp, cq, cr, at, cs, ct, bd, cu int32
	var cv, cw, au, cx, cy, be, ah, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var bf, bg, bh, cI, bi, cJ, ai, cK, cL, cM, cN, cO, av, cP, cQ, bj int32
	var cR, cS, cT, aw, cU, cV, bk, aj, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var ak, c4, ax, c5, t, d0, bl, c6, ay, az, c7, aA, c8, aB, c9, k int32
	var da, bm, d1, db, aC, al, dc, d2, d3, d4, d5, dd, d6, de, df, aD int32
	var aE, d7, dg, dh, di, dj int32
	var d8, d9 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR
	_, _, _, _, _, _, _, _ = dS, dT, dU, dV, dW, dX, dY, dZ
	dk = m.G0
	p = dk - 432
	m.G0 = p
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+68)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dl
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	m.StepsLeft = b - 1
	dm = Fn13659(m, l1)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto b
	}
	if dm == 0 {
		goto j
	}
	dh = l1
	di = p
	dj = aF
k:
	*(*int32)(unsafe.Add(a, uint32(dh)+92)) = dj
	m.G0 = di + 432
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn13724(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bn = dq << 3
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[46])))
	if bo != 5531 {
		goto l
	}
	aB = l0
	c9 = l1
	k = p
	da = aF
m:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	d1 = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(k)+224)) = d1
	d8 = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(k)+216)) = d8
	d9 = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(k)+208)) = d9
	db = k + 208
	aC = bm
	al = bm
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dc = Fn13725(m, db, aB, k+428, k+424)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+424))
	if 1 < uint32(d3) {
		aD = aC
		aE = al
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aB)+36))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	dd = *(*int32)(unsafe.Add(a, uint32(k)+428))
	m.StepsLeft = b - 1
	Fn13600(m, d5, dd, k)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto b
	}
	if dd == 0 {
		aD = aC
		aE = al
		goto d
	}
	de = 1
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	if aC&255 == 0 {
		goto o
	}
	if df == al {
		aD = de
		aE = al
		goto d
	}
	dg = 0
p:
	*(*uint8)(unsafe.Add(a, uint32(aB)+32)) = uint8(dg)
	dh = c9
	di = k
	dj = da
	goto k
l:
	bp = 8
	aG = l0
	aH = l1
	am = bn + 11239136
	i = p
	aI = bo
	dr = aF
	ds = p - 4
	dt = p | bp
	du = p + 204
	dv = p + 208 | bp
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[50]))))
	if bq == 0 {
		goto f
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am)+4)))
	br = an & 2
	if br != 0 {
		goto r
	}
	bs = 500
s:
	u = aG + bs
	bt = 1
	bu = an & bt
	bv = 0
	bw = bq
	bx = aI + 11233600
	q = bv
	n = bv
	v = bt
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = bw
	y = bx + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = by & 255
	if bz != 32 {
		goto v
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	by = d0
	y = y + 1
	goto u
w:
	aB = aG
	c9 = aH
	k = i
	da = dr
	goto m
f:
	c8 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if c8 != 5531 {
		am = am + 8
		aI = c8
		goto q
	}
	goto w
r:
	bs = 48
	goto s
e:
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = an << 1 & 2
	goto f
x:
	bl = 1
	c6 = -4
	ay = *(*int32)(unsafe.Add(a, uint32(i+208+h<<(uint(bl)%32)&c6)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(i+j<<(uint(bl)%32)&c6)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = az
	if (base.B2i32(ay <= az)^an)&bl|base.B2i32(az == ay) != 0 {
		aA = t
		goto e
	}
	c7 = base.I32_div_s(az+ay, int32(2))
	*(*int32)(unsafe.Add(a, uint32(t))) = c7
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c7
	aA = t
	goto e
v:
	if bz != 124 {
		goto y
	}
	ce = y
	cf = n
z:
	s = ce
	h = q
	j = cf
	x = 0
c:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cg != 0 {
		bw = cg
		bx = s
		q = h
		n = j
		v = x
		goto t
	}
	if h|j == 0 {
		goto f
	}
	if uint32(h) < 2 {
		goto g
	}
	ch = 1
	if h != 2 {
		goto A
	}
	be = ch
B:
	ah = du + be<<2
	cz = be
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = ah + 4
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cC <= cB {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC
	cD = cz - 1
	if cD != 0 {
		ah = ah - 4
		cz = cD
		goto C
	}
g:
	if 2 <= uint32(j) {
		goto D
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+216))
	*(*int32)(unsafe.Add(a, uint32(u)+216)) = c3 + 1
	ak = u + c3*28 + 220
	if j == 0 {
		goto E
	}
	if h != 0 {
		t = ak
		goto h
	}
	ax = ak
F:
	c5 = *(*int32)(unsafe.Add(a, uint32(i+j<<1&-4)))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = c5
	*(*int32)(unsafe.Add(a, uint32(ax))) = c5
	aA = ax
	goto e
h:
	goto x
y:
	m.StepsLeft = b - 1
	w = Fn13725(m, y-1, aG, i+428, i+424)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(i)+424))
	if 1 < uint32(dx) {
		s = w
		h = q
		j = n
		x = v
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)+428))
	if bA == 0 {
		s = w
		h = q
		j = n
		x = v
		goto c
	}
	m.StepsLeft = b - 1
	dy = Fn13601(m, aH, bA, 1)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	if dy != 0 {
		s = w
		h = q
		j = n
		x = v
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+110)))
	if uint32(dA) < 3 {
		s = w
		h = q
		j = n
		x = v
		goto c
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+108)))
	if bB == 0 {
		goto G
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ao)+120))
	r = *(*int32)(unsafe.Add(a, uint32(ao)+112))
	bC = r + 12
	bD = 0
	bE = -1
	c = bD
	d = bE
	f = bE
	aJ = bD
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = 1
	e = f + bF
	g = int32(*(*uint16)(unsafe.Add(a, uint32(dB+aJ<<(uint(bF)%32)))))
	if g <= e {
		l = c
		o = d
		goto a
	}
	if br != 0 {
		goto I
	}
	if bu != 0 {
		goto J
	}
	if (g-f)&1 != 0 {
		goto K
	}
	a2 = e
	a3 = c
	a4 = d
L:
	if f == g-1 {
		l = a3
		o = a4
		goto a
	}
	Z = a2
	aa = a3
	ab = a4
	as = bC + a2<<3
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = Z + 1
	ac = *(*int32)(unsafe.Add(a, uint32(as-8)))
	dW = base.B2i32(ac < aa)
	if ac < aa {
		goto N
	}
	b8 = ab
O:
	dX = base.B2i32(ab < 0)
	if ab < 0 {
		goto P
	}
	ad = b8
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(as)))
	if ac < aa {
		goto R
	}
	b9 = aa
S:
	if ab < 0 {
		goto T
	}
	af = b9
U:
	dY = base.B2i32(ae < af)
	if ae < af {
		goto V
	}
	ca = ad
W:
	dZ = base.B2i32(ad < 0)
	if ad < 0 {
		goto X
	}
	a6 = ca
Y:
	if ae < af {
		goto Z
	}
	cb = af
aa:
	if ad < 0 {
		goto ab
	}
	a7 = cb
ac:
	if a5 != g {
		Z = Z + 2
		aa = a7
		ab = a6
		as = as + 16
		goto M
	}
	l = a7
	o = a6
a:
	cc = aJ + 1
	if cc != bB {
		c = l
		d = o
		f = g
		aJ = cc
		goto H
	}
	a8 = l
ad:
	if v != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(i+n<<2))) = a8
	ce = w
	cf = n + 1
	goto z
G:
	a8 = 0
	goto ad
I:
	if bu != 0 {
		goto af
	}
	if (g-f)&1 != 0 {
		goto ag
	}
	aQ = e
	aR = c
	aS = d
ah:
	if f == g-1 {
		l = aR
		o = aS
		goto a
	}
	I = aQ
	J = aR
	K = aS
	aq = r + aQ<<3
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = I + 1
	L = *(*int32)(unsafe.Add(a, uint32(aq)))
	dK = base.B2i32(L < J)
	if L < J {
		goto aj
	}
	bS = K
ak:
	dL = base.B2i32(K < 0)
	if K < 0 {
		goto al
	}
	N = bS
am:
	O = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if L < J {
		goto an
	}
	bT = J
ao:
	if K < 0 {
		goto ap
	}
	P = bT
aq:
	dM = base.B2i32(O < P)
	if O < P {
		goto ar
	}
	bU = N
as:
	dN = base.B2i32(N < 0)
	if N < 0 {
		goto at
	}
	aU = bU
au:
	if O < P {
		goto av
	}
	bV = P
aw:
	if N < 0 {
		goto ax
	}
	aV = bV
ay:
	if aT != g {
		I = I + 2
		J = aV
		K = aU
		aq = aq + 16
		goto ai
	}
	l = aV
	o = aU
	goto a
af:
	if (g-f)&1 != 0 {
		goto az
	}
	aK = e
	aL = c
	aM = d
aA:
	if f == g-1 {
		l = aL
		o = aM
		goto a
	}
	A = aK
	B = aL
	C = aM
	ap = r + aK<<3
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = A + 1
	D = *(*int32)(unsafe.Add(a, uint32(ap)))
	dE = base.B2i32(B < D)
	if B < D {
		goto aC
	}
	bK = C
aD:
	dF = base.B2i32(C < 0)
	if C < 0 {
		goto aE
	}
	E = bK
aF:
	F = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	if B < D {
		goto aG
	}
	bL = B
aH:
	if C < 0 {
		goto aI
	}
	G = bL
aJ:
	dG = base.B2i32(G < F)
	if G < F {
		goto aK
	}
	bM = E
aL:
	dH = base.B2i32(E < 0)
	if E < 0 {
		goto aM
	}
	aO = bM
aN:
	if G < F {
		goto aO
	}
	bN = G
aP:
	if E < 0 {
		goto aQ
	}
	aP = bN
aR:
	if aN != g {
		A = A + 2
		B = aP
		C = aO
		ap = ap + 16
		goto aB
	}
	l = aP
	o = aO
	goto a
az:
	z = *(*int32)(unsafe.Add(a, uint32(r+e<<3)))
	dC = base.B2i32(c < z)
	if c < z {
		goto aS
	}
	bG = d
aT:
	dD = base.B2i32(d < 0)
	if d < 0 {
		goto aU
	}
	bH = bG
aV:
	if c < z {
		goto aW
	}
	bI = c
aX:
	if d < 0 {
		goto aY
	}
	bJ = bI
aZ:
	aK = f + 2
	aL = bJ
	aM = bH
	goto aA
aS:
	bG = e
	goto aT
aU:
	bH = e
	goto aV
aW:
	bI = z
	goto aX
aY:
	bJ = z
	goto aZ
aC:
	bK = A
	goto aD
aE:
	E = A
	goto aF
aG:
	bL = D
	goto aH
aI:
	G = D
	goto aJ
aK:
	bM = aN
	goto aL
aM:
	aO = aN
	goto aN
aO:
	bN = F
	goto aP
aQ:
	aP = F
	goto aR
ag:
	H = *(*int32)(unsafe.Add(a, uint32(r+e<<3)))
	dI = base.B2i32(H < c)
	if H < c {
		goto a0
	}
	bO = d
a1:
	dJ = base.B2i32(d < 0)
	if d < 0 {
		goto a2
	}
	bP = bO
a3:
	if H < c {
		goto a4
	}
	bQ = c
a5:
	if d < 0 {
		goto a6
	}
	bR = bQ
a7:
	aQ = f + 2
	aR = bR
	aS = bP
	goto ah
a0:
	bO = e
	goto a1
a2:
	bP = e
	goto a3
a4:
	bQ = H
	goto a5
a6:
	bR = H
	goto a7
aj:
	bS = I
	goto ak
al:
	N = I
	goto am
an:
	bT = L
	goto ao
ap:
	P = L
	goto aq
ar:
	bU = aT
	goto as
at:
	aU = aT
	goto au
av:
	bV = O
	goto aw
ax:
	aV = O
	goto ay
J:
	if (g-f)&1 != 0 {
		goto a8
	}
	aW = e
	aX = c
	aY = d
a9:
	if f == g-1 {
		l = aX
		o = aY
		goto a
	}
	R = aW
	S = aX
	T = aY
	ar = bC + aW<<3
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = R + 1
	U = *(*int32)(unsafe.Add(a, uint32(ar-8)))
	dQ = base.B2i32(S < U)
	if S < U {
		goto bb
	}
	b0 = T
bc:
	dR = base.B2i32(T < 0)
	if T < 0 {
		goto bd
	}
	V = b0
be:
	W = *(*int32)(unsafe.Add(a, uint32(ar)))
	if S < U {
		goto bf
	}
	b1 = S
bg:
	if T < 0 {
		goto bh
	}
	X = b1
bi:
	dS = base.B2i32(X < W)
	if X < W {
		goto bj
	}
	b2 = V
bk:
	dT = base.B2i32(V < 0)
	if V < 0 {
		goto bl
	}
	a0 = b2
bm:
	if X < W {
		goto bn
	}
	b3 = X
bo:
	if V < 0 {
		goto bp
	}
	a1 = b3
bq:
	if aZ != g {
		R = R + 2
		S = a1
		T = a0
		ar = ar + 16
		goto ba
	}
	l = a1
	o = a0
	goto a
a8:
	Q = *(*int32)(unsafe.Add(a, uint32(r+e<<3)+4))
	dO = base.B2i32(c < Q)
	if c < Q {
		goto br
	}
	bW = d
bs:
	dP = base.B2i32(d < 0)
	if d < 0 {
		goto bt
	}
	bX = bW
bu:
	if c < Q {
		goto bv
	}
	bY = c
bw:
	if d < 0 {
		goto bx
	}
	bZ = bY
by:
	aW = f + 2
	aX = bZ
	aY = bX
	goto a9
br:
	bW = e
	goto bs
bt:
	bX = e
	goto bu
bv:
	bY = Q
	goto bw
bx:
	bZ = Q
	goto by
bb:
	b0 = R
	goto bc
bd:
	V = R
	goto be
bf:
	b1 = U
	goto bg
bh:
	X = U
	goto bi
bj:
	b2 = aZ
	goto bk
bl:
	a0 = aZ
	goto bm
bn:
	b3 = W
	goto bo
bp:
	a1 = W
	goto bq
K:
	Y = *(*int32)(unsafe.Add(a, uint32(r+e<<3)+4))
	dU = base.B2i32(Y < c)
	if Y < c {
		goto bz
	}
	b4 = d
bA:
	dV = base.B2i32(d < 0)
	if d < 0 {
		goto bB
	}
	b5 = b4
bC:
	if Y < c {
		goto bD
	}
	b6 = c
bE:
	if d < 0 {
		goto bF
	}
	b7 = b6
bG:
	a2 = f + 2
	a3 = b7
	a4 = b5
	goto L
bz:
	b4 = e
	goto bA
bB:
	b5 = e
	goto bC
bD:
	b6 = Y
	goto bE
bF:
	b7 = Y
	goto bG
N:
	b8 = Z
	goto O
P:
	ad = Z
	goto Q
R:
	b9 = ac
	goto S
T:
	af = ac
	goto U
V:
	ca = a5
	goto W
X:
	a6 = a5
	goto Y
Z:
	cb = ae
	goto aa
ab:
	a7 = ae
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(i+208+q<<2))) = a8
	cd = 1
	s = w
	h = q + cd
	j = n
	x = cd
	goto c
A:
	ci = 1
	cj = h - ci
	ck = -2
	a9 = i + 208
	ba = ck
	bb = dv
	cl = ch
	bc = -1
	cm = 0
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = a9
	cn = bc
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = ag + 4
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cp < cq {
		goto bJ
	}
bK:
	at = bb
	cs = ba
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(at)))
	bd = at - 4
	cu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if ct < cu {
		goto bM
	}
bN:
	cw = 8
	au = 2
	cx = cl + au
	cy = cm + au
	if cy != cj&ck {
		a9 = a9 + cw
		ba = ba - au
		bb = bb + cw
		cl = cx
		bc = bc - au
		cm = cy
		goto bH
	}
	if cj&ci == 0 {
		goto g
	}
	be = cx
	goto B
bJ:
	*(*int32)(unsafe.Add(a, uint32(ag))) = cp
	*(*int32)(unsafe.Add(a, uint32(co))) = cq
	cr = cn + 1
	if cr != 0 {
		ag = ag - 4
		cn = cr
		goto bI
	}
	goto bK
bM:
	*(*int32)(unsafe.Add(a, uint32(bd))) = ct
	*(*int32)(unsafe.Add(a, uint32(at))) = cu
	cv = cs + 1
	if cv != 0 {
		at = bd
		cs = cv
		goto bL
	}
	goto bN
D:
	cE = 1
	if j != 2 {
		goto bO
	}
	bk = cE
bP:
	aj = ds + bk<<2
	cW = bk
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = aj + 4
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cZ <= cY {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ
	c0 = cW - 1
	if c0 != 0 {
		aj = aj - 4
		cW = c0
		goto bQ
	}
i:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)+216))
	*(*int32)(unsafe.Add(a, uint32(u)+216)) = c1 + 1
	c2 = u + c1*28 + 220
	if h == 0 {
		ax = c2
		goto F
	}
	t = c2
	goto h
bO:
	cF = 1
	cG = j - cF
	cH = -2
	bf = i
	bg = cH
	bh = dt
	cI = cE
	bi = -1
	cJ = 0
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = bf
	cK = bi
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = ai + 4
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cM < cN {
		goto bT
	}
bU:
	av = bh
	cP = bg
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(av)))
	bj = av - 4
	cR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cQ < cR {
		goto bW
	}
bX:
	cT = 8
	aw = 2
	cU = cI + aw
	cV = cJ + aw
	if cV != cG&cH {
		bf = bf + cT
		bg = bg - aw
		bh = bh + cT
		cI = cU
		bi = bi - aw
		cJ = cV
		goto bR
	}
	if cG&cF == 0 {
		goto i
	}
	bk = cU
	goto bP
bT:
	*(*int32)(unsafe.Add(a, uint32(ai))) = cM
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN
	cO = cK + 1
	if cO != 0 {
		ai = ai - 4
		cK = cO
		goto bS
	}
	goto bU
bW:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cQ
	*(*int32)(unsafe.Add(a, uint32(av))) = cR
	cS = cP + 1
	if cS != 0 {
		av = bj
		cP = cS
		goto bV
	}
	goto bX
E:
	c4 = *(*int32)(unsafe.Add(a, uint32(i+208+h<<1&-4)))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(ak))) = c4
	aA = ak
	goto e
bY:
	dg = 1
	goto p
d:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if d7 != 0 {
		db = dc
		aC = aD
		al = aE
		goto n
	}
	goto bY
o:
	aD = de
	aE = df
	goto d
}
func Fn14370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, aE, b, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, D, aF, aG, ah, g, h, i, j, k, l, n, o int32
	var p, q, r, z, ai, E, d, aj, aH, aI, v, F, A, aJ, aK, G int32
	var aL, aM, H, aN, aO, aP, aQ, ak, w, aR, aS, aT, aU, al, I, aV int32
	var aW, aX, aY, aZ, am, a0, a1, J, a2, t, a3, a4, an, ao, a5, ap int32
	var a6, a7, a8, a9, ba, bb, bc, bd, B, aq, s, be, K, bf, bg, bh int32
	var bi, f, bj, ar, bk, as, at, bl, bm, bn, bo, au, bp, bq, br, bs int32
	var av, aw, bt, bu, bv, bw, bx, ax, by, bz, bA, C, bB, bC, ay, az int32
	var L, aA, N, aB, bD, O, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, u, x, bS, bT, y, aC, bU, aD, P int32
	var bV, bW int64
	e = 0
	aE = m.G0
	b = aE - 304
	m.G0 = b
	Q = -1
	R = e
	S = e
	T = e
	U = e
	V = e
	W = e
	X = e
	Y = e
	Z = e
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if Q != 1 {
		goto j
	}
	g = R
	h = S
	i = T
	j = V
	k = W
	l = X
	n = Y
	o = Z
	p = aa
	q = ab
	r = ac
	z = ad
	ai = 1
k:
	E = ai
	d = U
	aj = ae
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if E == 0 {
		goto l
	}
	if aj == 0 {
		goto m
	}
n:
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if bd != 0 {
		y = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+220))
	s = z & 1
	if s == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(s)
	m.StepsLeft = c - 1
	C = Fn13661(m, B, aq, b+224, b+16)
	a = m.M
	c = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if C == 0 {
		goto p
	}
	u = C
	x = C
c:
	if u&255 != 64 {
		y = x
		goto b
	}
	P = u
f:
	m.G0 = b + 304
	m.StepsLeft = c
	return P
q:
	P = 0
	goto f
d:
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l1
	if base.B2i32(l1 == 0)|base.B2i32(uint32(l2) < 4) != 0 {
		P = 8
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ag = 2
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = af + ag
	D = af + 4
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = D
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(D-1))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(D-ag))))
	ah = aF | aG<<8
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ah
	if ah == 0 {
		goto d
	}
	g = l0 + 540
	h = l1 + l2
	i = l0 + 544
	j = l2 - 2
	k = b + 228
	l = b + 232
	n = l0 + 100
	o = b + 200
	p = b + 204
	q = l0 + 300
	r = b + 234
	z = base.B2i32(l3 == e)
	ai = 0
	goto k
g:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aD = bU - 1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aD
	if aD == 0 {
		goto d
	}
	E = 0
	d = aC
	goto e
b:
	aC = y
	goto g
p:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bS)+20)) = bT
	y = C
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	*(*int32)(unsafe.Add(a, uint32(aw+K<<2))) = f
	u = 0
	x = d
	goto c
a:
	bC = int32(m.ExcTag)
	bW = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bC == 0 {
		goto s
	}
	m.ExcPending = 1
t:
	m.StepsLeft = c
	return 0
l:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if uint32(h) < uint32(aH+8) {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+236))
	v = 2
	F = aI + v
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = F
	A = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(F-A))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(F-v))))
	G = 8
	aL = aJ | aK<<(uint(G)%32)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(b)+236))
	H = aM + v
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = H
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(H-v))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(H-A))))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	aP = aO | aN<<(uint(G)%32)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ak = 4
	w = aQ + ak
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w-A))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(w-3))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(w-ak))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(w-v))))
	al = aR | (aS<<16 | aT<<24 | aU<<(uint(G)%32))
	if uint32(j) <= uint32(al-A) {
		aC = d
		goto g
	}
	I = l1 + al
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = I
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aV | aW<<8
	aX = 11336832
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aX
	aY = *(*int32)(unsafe.Add(a, _consts[51]))
	if aY == 0 {
		y = d
		goto b
	}
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	am = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = am
	a0 = *(*int32)(unsafe.Add(a, uint32(am)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if a0 == a1 {
		goto v
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ap = a5 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ap
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if a6 != 0 {
		goto u
	}
	y = d
	goto b
v:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	a2 = z & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(a2)
	t = b + 24
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(t)+164)) = a3
	*(*int32)(unsafe.Add(a, uint32(t)+168)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+172)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+176)) = J
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	an = b + 12
	ao = 0
	if 0|base.B2i32(an == ao) == ao {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	E = 1
	aj = 0
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	goto x
m:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	a7 = z & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+44))
	m.StepsLeft = c - 1
	bb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, a8, b+24)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	goto n
o:
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(s)
	be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b)+224))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+100))
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = c - 1
	f = Fn13602(m, bh, bi, b+248)
	a = m.M
	c = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ar != 0 {
		u = ar
		x = d
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bk
	bV = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(f))) = bV
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	as = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if as == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(s)
	m.StepsLeft = c - 1
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, f, aq)
	a = m.M
	c = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = at
	if at == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+100))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if au != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(s)
	m.StepsLeft = c - 1
	Fn13604(m, bn, f)
	a = m.M
	c = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+248))
	u = br
	x = d
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(s)
	av = K + 1
	m.StepsLeft = c - 1
	aw = Fn13660(m, bf, 4, K, av, bs, b+244)
	a = m.M
	c = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	bu = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bu == 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+100))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if ax != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(s)
	m.StepsLeft = c - 1
	Fn13604(m, bw, f)
	a = m.M
	c = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	u = bA
	x = d
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(s)
	m.StepsLeft = c - 1
	m.T0[au].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(s)
	m.StepsLeft = c - 1
	m.T0[ax].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto B
s:
	ay = int32(bW)
	m.G0 = b
	az = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = b + 12
	N = 0
	aB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if base.B2i32(aB == N)|base.B2i32(aA == N) == N {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if O != 0 {
		goto E
	}
	m.StepsLeft = c - 1
	Fn18384(m, L, az)
	a = m.M
	c = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if bD == aA {
		goto F
	}
	O = 0
G:
	goto D
F:
	O = aB
	goto G
E:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+284))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+272))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+271)))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+264))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+256))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Q = O
	R = bP
	S = bE
	T = bO
	U = bQ
	V = bI
	W = bH
	X = bF
	Y = bN
	Z = bL
	aa = bK
	ab = bJ
	ac = bG
	ad = bM
	ae = az
	goto i
}
func Fn14611(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, e, C, g, aJ, aK, aL, h, D, aM, aN, aO, V, aP, aQ, aR int32
	var W, aS, cs, v, X, Y, w, ct, aT, aU, aV, aW, Z, aa, aX, aY int32
	var x, aZ, E, cu, F, G, ab, H, a0, a1, cv, cw, a2, a3, t, f int32
	var u, a4, a5, d, r, s, a6, c, cx, cy, cz, I, a7, ac, ad, a8 int32
	var cA, a9, cB, cC, ba, cD, J, bb, cE, bc, ae, K, bd, be, bf, cF int32
	var cG, af, bg, cH, bh, L, ag, ah, bi, bj, ai, aj, ak, al, am, an int32
	var bk, ao, cI, bl, bm, bn, bo, ap, bp, aq, i, j, bq, cJ, br, cK int32
	var bs, cL, bt, cM, bu, cN, bv, cO, bw, cP, bx, cQ, ar, by, bz, bA int32
	var bB, bC, N, O, y, P, cR, z, bD, bE, bF, bG, k, l, cS, bH int32
	var cT, bI, cU, bJ, cV, bK, cW, bL, cX, bM, cY, bN, cZ, as, bO, Q int32
	var at, au, bP, R, bQ, bR, bS, av, bT, c0, c1, c2, c3, c4, aw, bU int32
	var bV, bW, ax, ay, az, aA, aB, aC, bX, aD, c5, bY, bZ, b0, b1, aE int32
	var b2, aF, n, o, b3, c6, b4, c7, b5, c8, b6, c9, b7, da, b8, db int32
	var b9, dc, ca, dd, aG, cb, cc, cd, ce, cf, S, T, A, U, de, B int32
	var cg, ch, ci, cj, p, q, df, ck, dg, cl, dh, cm, di, cn, dj, co int32
	var dk, cp, dl, cq, dm, aH, cr int32
	aI = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+447)))
	if e != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn14552(m, l0, 8525236)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
i:
	aw = d - 4
	bU = 2
	bV = (int32(uint32(aw)>>(uint(bU)%32)) + 1) & 7
	bW = 28
	ax = f
	ay = r
	az = s
	aA = (h-Z)*t - c
	aB = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw&bW == bW {
		goto k
	}
	aC = ay
	bX = bV
	aD = az
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = c5
	bY = 4
	bZ = aD + bY
	b0 = aC + bY
	b1 = bX - 1
	if b1 != 0 {
		aC = b0
		bX = b1
		aD = bZ
		goto l
	}
	aE = bZ
	b2 = d - bV<<(uint(bU)%32)
	aF = b0
m:
	if 28 <= uint32(aw) {
		goto n
	}
	ce = aF
	cf = aE
o:
	if uint32(ax) <= uint32(c) {
		goto a
	}
	S = cf + L
	T = ce + L
	A = ax - c
	if uint32(d) <= uint32(A) {
		ax = A
		ay = T
		az = S
		aA = aA - c
		aB = aB + 1
		goto j
	}
	if A&7 != 0 {
		goto p
	}
	cg = A
	ch = T
	ci = S
q:
	if 4294967288 < uint32(c-f+c*aB) {
		goto a
	}
	cj = cg
	p = ch
	q = ci
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(df)
	ck = 1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(p+ck))))
	*(*uint8)(unsafe.Add(a, uint32(q+ck))) = uint8(dg)
	cl = 2
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(p+cl))))
	*(*uint8)(unsafe.Add(a, uint32(q+cl))) = uint8(dh)
	cm = 3
	di = int32(*(*uint8)(unsafe.Add(a, uint32(p+cm))))
	*(*uint8)(unsafe.Add(a, uint32(q+cm))) = uint8(di)
	cn = 4
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(p+cn))))
	*(*uint8)(unsafe.Add(a, uint32(q+cn))) = uint8(dj)
	co = 5
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(p+co))))
	*(*uint8)(unsafe.Add(a, uint32(q+co))) = uint8(dk)
	cp = 6
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(p+cp))))
	*(*uint8)(unsafe.Add(a, uint32(q+cp))) = uint8(dl)
	cq = 7
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(p+cq))))
	*(*uint8)(unsafe.Add(a, uint32(q+cq))) = uint8(dm)
	aH = 8
	cr = cj - aH
	if cr != 0 {
		cj = cr
		p = p + aH
		q = q + aH
		goto r
	}
	goto a
s:
	m.StepsLeft = b - 1
	Fn14552(m, l0, 8612237)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn14552(m, l0, 8524079)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn14552(m, l0, 8523334)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+437)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	aK = 3
	aL = int32(uint32(e) >> (uint(aK) % 32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	D = h * e
	if 8 <= uint32(e) {
		goto v
	}
	aM = int32(uint32(D+7) >> (uint(aK) % 32))
w:
	if aJ != aM {
		goto x
	}
	aN = 0
y:
	if aN != 0 {
		goto u
	}
	if h == 0 {
		goto t
	}
	aO = 0
	V = D & 7
	if V == aO {
		v = aI
		X = aI
		Y = aO
		goto e
	}
	aP = 7
	if uint32(aP) < uint32(e) {
		goto z
	}
	aQ = int32(uint32(D+aP) >> 3)
A:
	aR = 1
	W = l1 + aQ - aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+226)))
	if cs&aR != 0 {
		v = W
		X = aS
		Y = int32(255) << (uint(V) % 32)
		goto e
	}
	v = W
	X = aS
	Y = int32(base.Ui32(int32(255)) >> (uint(V) % 32))
e:
	w = C + 1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if ct == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if base.B2i32(aT&2 == 0)|base.B2i32(5 < uint32(g)) != 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
c:
	bR = 3
	bS = 7
	if uint32(bS) < uint32(e) {
		goto D
	}
	av = int32(uint32(D+bS) >> (uint(bR) % 32))
E:
	if av == 0 {
		goto f
	}
	base.MemoryCopy(m, l1, w, av)
f:
	if v == 0 {
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	c0 = (X^bT)&Y ^ bT
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(c0)
	goto a
v:
	aM = aL * h
	goto w
x:
	aN = aJ
	goto y
z:
	aQ = h * aL
	goto A
g:
	aW = 1
	Z = aV << (uint(3-int32(uint32(g+aW)>>(uint(aW)%32))) % 32)
	aa = Z & 7
	if uint32(h) <= uint32(aa) {
		goto a
	}
	if uint32(e) <= 7 {
		goto F
	}
	if e&7 != 0 {
		goto s
	}
	t = int32(uint32(e) >> 3)
	f = t * (h - aa)
	u = t * aa
	if l2 != 0 {
		goto G
	}
	d = t
H:
	r = w + u
	s = l1 + u
	a6 = 1
	c = t << (uint(int32(uint32(7-g)>>(uint(a6)%32))) % 32)
	switch d - a6 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	bh = 1
	if int32(int64(r|d)|int64(c))&bh|(s&bh|base.B2i32(15 < uint32(d))) == 0 {
		goto L
	}
	if d != 0 {
		goto M
	}
N:
	if uint32(f) <= uint32(c) {
		goto a
	}
	Q = int32(int64(c) + int64(u))
	at = d
	au = f
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = 0 - c + au
	if uint32(at) < uint32(bP) {
		goto P
	}
	R = bP
Q:
	if R != 0 {
		goto R
	}
S:
	bQ = au - c
	if uint32(c) < uint32(bQ) {
		Q = int32(int64(Q) + int64(c))
		at = R
		au = bQ
		goto O
	}
	goto a
C:
	aU = 1
	if g&aU == 0 {
		goto c
	}
	aV = aU
	goto g
B:
	aV = g & 1
	goto g
F:
	aX = 2
	if e == aX {
		goto T
	}
	aY = aX
U:
	if e != 1 {
		goto V
	}
	x = 0
W:
	aZ = base.I32_div_u_s(int32(8), e)
	if aT&65536 != 0 {
		goto X
	}
	if l2 != 0 {
		E = x*12 + g<<1&508 + 11343028
		goto d
	}
	E = x*24 + g<<2 + 11342920
d:
	cu = *(*int32)(unsafe.Add(a, uint32(E)))
	F = cu
	G = l1
	ab = h
	H = w
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = F & 255
	if a0 != 0 {
		goto Z
	}
aa:
	if uint32(ab) <= uint32(aZ) {
		goto f
	}
	a3 = 1
	F = base.I32_rotl(F, int32(24))
	G = G + a3
	ab = ab - aZ
	H = H + a3
	goto Y
T:
	aY = 1
	goto U
V:
	x = aY
	goto W
X:
	if l2 != 0 {
		E = x*12 + g<<1&508 + 11342992
		goto d
	}
	E = x*24 + g<<2 + 11342848
	goto d
Z:
	if a0 != 255 {
		goto ab
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a2 = cw
ac:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(a2)
	goto aa
ab:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a2 = F&(a1^cv) ^ a1
	goto ac
G:
	a4 = t << (uint(int32(uint32(6-g)>>1)) % 32)
	if uint32(a4) < uint32(f) {
		goto ad
	}
	a5 = f
ae:
	d = a5
	goto H
ad:
	a5 = a4
	goto ae
J:
	ae = f
	K = u
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = l1 + K
	be = K + C
	bf = 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(be+bf))))
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(cF)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(be+2))))
	*(*uint8)(unsafe.Add(a, uint32(bd+bf))) = uint8(cG)
	if uint32(ae) <= uint32(c) {
		goto a
	}
	af = int32(int64(c) + int64(K))
	bg = ae - c
	if 1 < uint32(bg) {
		ae = bg
		K = af
		goto af
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(af+C+1))))
	*(*uint8)(unsafe.Add(a, uint32(l1+af))) = uint8(cH)
	m.StepsLeft = b
	return
I:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(cD)
	if uint32(f) <= uint32(c) {
		goto a
	}
	J = int32(int64(c) + int64(u))
	bb = f
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(J+w))))
	*(*uint8)(unsafe.Add(a, uint32(l1+J))) = uint8(cE)
	bc = bb - c
	if uint32(c) < uint32(bc) {
		J = int32(int64(J) + int64(c))
		bb = bc
		goto ag
	}
	goto a
K:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(cx)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(cy)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(cz)
	if uint32(f) <= uint32(c) {
		goto a
	}
	I = int32(int64(c) + int64(u))
	a7 = f
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = l1 + I
	ad = I + C
	a8 = 1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ad+a8))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(cA)
	a9 = 2
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ad+a9))))
	*(*uint8)(unsafe.Add(a, uint32(ac+a8))) = uint8(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ad+3))))
	*(*uint8)(unsafe.Add(a, uint32(ac+a9))) = uint8(cC)
	ba = a7 - c
	if uint32(c) < uint32(ba) {
		I = int32(int64(I) + int64(c))
		a7 = ba
		goto ah
	}
	goto a
L:
	L = c - d
	if int32(int64(r|s|d)|int64(c))&2 == 0 {
		goto i
	}
	ag = d - 2
	ah = 1
	bi = (int32(uint32(ag)>>(uint(ah)%32)) + ah) & 7
	bj = 14
	ai = f
	aj = r
	ak = s
	al = (h-Z)*t - c
	am = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag&bj == bj {
		goto aj
	}
	an = aj
	bk = bi
	ao = ak
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(cI)
	bl = 2
	bm = ao + bl
	bn = an + bl
	bo = bk - 1
	if bo != 0 {
		an = bn
		bk = bo
		ao = bm
		goto ak
	}
	ap = bm
	bp = d - bi<<(uint(ah)%32)
	aq = bn
al:
	if 14 <= uint32(ag) {
		goto am
	}
	bB = aq
	bC = ap
an:
	if uint32(ai) <= uint32(c) {
		goto a
	}
	N = bC + L
	O = bB + L
	y = ai - c
	if uint32(d) <= uint32(y) {
		ai = y
		aj = O
		ak = N
		al = al - c
		am = am + 1
		goto ai
	}
	if y&7 != 0 {
		goto ao
	}
	bD = y
	bE = O
	bF = N
ap:
	if 4294967288 < uint32(c-f+c*am) {
		goto a
	}
	bG = bD
	k = bE
	l = bF
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(cS)
	bH = 1
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(k+bH))))
	*(*uint8)(unsafe.Add(a, uint32(l+bH))) = uint8(cT)
	bI = 2
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(k+bI))))
	*(*uint8)(unsafe.Add(a, uint32(l+bI))) = uint8(cU)
	bJ = 3
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(k+bJ))))
	*(*uint8)(unsafe.Add(a, uint32(l+bJ))) = uint8(cV)
	bK = 4
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(k+bK))))
	*(*uint8)(unsafe.Add(a, uint32(l+bK))) = uint8(cW)
	bL = 5
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(k+bL))))
	*(*uint8)(unsafe.Add(a, uint32(l+bL))) = uint8(cX)
	bM = 6
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(k+bM))))
	*(*uint8)(unsafe.Add(a, uint32(l+bM))) = uint8(cY)
	bN = 7
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(k+bN))))
	*(*uint8)(unsafe.Add(a, uint32(l+bN))) = uint8(cZ)
	as = 8
	bO = bG - as
	if bO != 0 {
		bG = bO
		k = k + as
		l = l + as
		goto aq
	}
	goto a
aj:
	ap = ak
	bp = d
	aq = aj
	goto al
am:
	i = aq
	j = ap
	bq = bp
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cJ)
	br = 2
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(i+br))))
	*(*uint16)(unsafe.Add(a, uint32(j+br))) = uint16(cK)
	bs = 4
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(i+bs))))
	*(*uint16)(unsafe.Add(a, uint32(j+bs))) = uint16(cL)
	bt = 6
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(i+bt))))
	*(*uint16)(unsafe.Add(a, uint32(j+bt))) = uint16(cM)
	bu = 8
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(i+bu))))
	*(*uint16)(unsafe.Add(a, uint32(j+bu))) = uint16(cN)
	bv = 10
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(i+bv))))
	*(*uint16)(unsafe.Add(a, uint32(j+bv))) = uint16(cO)
	bw = 12
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(i+bw))))
	*(*uint16)(unsafe.Add(a, uint32(j+bw))) = uint16(cP)
	bx = 14
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(i+bx))))
	*(*uint16)(unsafe.Add(a, uint32(j+bx))) = uint16(cQ)
	ar = 16
	by = j + ar
	bz = i + ar
	bA = bq - ar
	if bA != 0 {
		i = bz
		j = by
		bq = bA
		goto ar
	}
	bB = bz
	bC = by
	goto an
ao:
	P = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(P+O))))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(cR)
	z = P + 1
	if al&7 != z {
		P = z
		goto as
	}
	bD = y - z
	bE = z + O
	bF = N + z
	goto ap
M:
	base.MemoryCopy(m, s, r, d)
	goto N
P:
	R = at
	goto Q
R:
	base.MemoryCopy(m, l1+Q, Q+w, R)
	goto S
D:
	av = h * int32(uint32(e)>>(uint(bR)%32))
	goto E
b:
	m.StepsLeft = b
	return
k:
	aE = az
	b2 = d
	aF = ay
	goto m
n:
	n = aF
	o = aE
	b3 = b2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	b4 = 4
	c7 = *(*int32)(unsafe.Add(a, uint32(n+b4)))
	*(*int32)(unsafe.Add(a, uint32(o+b4))) = c7
	b5 = 8
	c8 = *(*int32)(unsafe.Add(a, uint32(n+b5)))
	*(*int32)(unsafe.Add(a, uint32(o+b5))) = c8
	b6 = 12
	c9 = *(*int32)(unsafe.Add(a, uint32(n+b6)))
	*(*int32)(unsafe.Add(a, uint32(o+b6))) = c9
	b7 = 16
	da = *(*int32)(unsafe.Add(a, uint32(n+b7)))
	*(*int32)(unsafe.Add(a, uint32(o+b7))) = da
	b8 = 20
	db = *(*int32)(unsafe.Add(a, uint32(n+b8)))
	*(*int32)(unsafe.Add(a, uint32(o+b8))) = db
	b9 = 24
	dc = *(*int32)(unsafe.Add(a, uint32(n+b9)))
	*(*int32)(unsafe.Add(a, uint32(o+b9))) = dc
	ca = 28
	dd = *(*int32)(unsafe.Add(a, uint32(n+ca)))
	*(*int32)(unsafe.Add(a, uint32(o+ca))) = dd
	aG = 32
	cb = o + aG
	cc = n + aG
	cd = b3 - aG
	if cd != 0 {
		n = cc
		o = cb
		b3 = cd
		goto at
	}
	ce = cc
	cf = cb
	goto o
p:
	U = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(U+T))))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(de)
	B = U + 1
	if aA&7 != B {
		U = B
		goto au
	}
	cg = A - B
	ch = B + T
	ci = S + B
	goto q
}
func Fn15554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b2, c, aP, aQ, b3, aR, R, aS, aT, u, b4, k, aU, aV, aW, S int32
	var b5, b6, b7, q, v, C, T, D, U, aX, b8, V, W, i, aY, E int32
	var X, Y, Z, aZ, a0, a1, a2, b9, ca, cb, cc, e, F, aa, cd, G int32
	var d, f, g, h, ab, H, w, ce, ac, ad, cf, a3, a4, cg, ch, ci int32
	var x, ae, af, cj, ag, ck, ah, cl, a5, cm, cn, a6, co, a7, ai, I int32
	var J, y, z, a8, r, cp, cq, a9, K, ba, l, cr, cs, ct, cu, cv int32
	var bb, aj, cw, bc, bd, be, bf, cx, cy, cz, L, ak, al, cA, am, bg int32
	var cB, cC, cD, an, cE, bh, bi, ao, N, O, bj, bk, cF, cG, bl, cH int32
	var cI, bm, cJ, cK, bn, cL, cM, bo, cN, cO, A, ap, aq, cP, ar, cQ int32
	var bp, cR, as, at, bq, br, cS, bs, au, bt, bu, av, aw, ax, bv, ay int32
	var bw, bx, by, cT, cU, cV, bz, bA, bB, bC, bD, cW, cX, cY, cZ, az int32
	var c0, c1, s, aA, aB, bE, bF, aC, bG, c2, bH, n, aD, P, aE, c3 int32
	var bI, c4, t, bJ, c5, c6, c7, c8, c9, bK, da, db, dc, bL, dd, bM int32
	var de, Q, aF, aG, bN, df, bO, bP, bQ, aH, bR, bS, bT, o, dg, dh int32
	var di, bU, dj, dk, dl, bV, p, dm, dn, do, dp, aI, bW, dq, dr, aJ int32
	var ds, dt, du, bX, dv, B, aK, aL, dw, aM, dx, bY, dy, bZ, aN, dz int32
	var aO, b0, b1, dA, dB, dC, j int32
	b2 = m.G0
	c = b2 - 448
	m.G0 = c
	aP = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = aQ
	if aQ == 0 {
		goto p
	}
	aR = 8
	if uint32(aR) <= uint32(l5) {
		goto q
	}
	R = l5
r:
	aS = 0
	if uint32(l6) <= 73 {
		goto s
	}
	aT = aS
t:
	u = aS
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != R {
		goto v
	}
	k = R
w:
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 0
	aU = 1
	aV = aU
	aW = aU
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV != 0 {
		goto y
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dA&64 != 0 {
		j = l0
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = dB + 1
	j = l0
b:
	m.G0 = c + 448
	m.StepsLeft = b
	return j
p:
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	j = b3
	goto b
q:
	R = aR
	goto r
s:
	aT = l6
	goto t
z:
	u = u + 1
	goto u
v:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l4+u))))
	if b4 != 0 {
		goto z
	}
	k = u
	goto w
A:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+440))
	aV = dC
	aW = v
	goto x
y:
	S = c - -64
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	b6 = m.T0[b5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+444, c+440, S, 90, c+436)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	q = S
	v = aW
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(S+b6<<2) <= uint32(q) {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	T = q + 4
	D = v & base.B2i32(C == 32)
	if D != 0 {
		q = T
		v = D
		goto e
	}
	if uint32(C-127) < 4294967202 {
		goto f
	}
	switch C - 61 {
	case 0, 2:
		goto f
	case 1:
		q = T
		v = D
		goto e
	default:
	}
	if C != 95 {
		q = T
		v = D
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = aP
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = U
	m.StepsLeft = b - 1
	aX = Fn5014(m, U+17)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 4294967359
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aX
	V = aX + 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U + V
	W = k + 1
	i = c + 40
	aY = 0
	E = aY
	X = V
	Y = aT
	Z = aY
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = c - -64 + E<<2
	a0 = X
	a1 = Y
	a2 = Z
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if b9 != 0 {
		goto C
	}
	K = c + 36
	ba = 0
	l = *(*int32)(unsafe.Add(a, uint32(K)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cr - l - 16
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(ba)
	ct = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ct == 4 {
		goto D
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = cu | 512
D:
	j = l
	goto b
a:
	m.StepsLeft = b
	return 0
c:
	j = 0
	goto b
E:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bl = cG + 16
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	cI = Fn18585(m, cH)
	a = m.M
	b = m.StepsLeft
	if 56 <= uint32(f+g-(h+bl)+cI) {
		goto F
	}
	if bl == f {
		as = g
		at = h
		goto h
	}
	bn = c + 36
	m.StepsLeft = b - 1
	cL = Fn15192(m, bn, bn, i, 1)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cN = 32
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(cN)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bo + 1
	as = g
	at = h
h:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(c)+440))
	m.StepsLeft = b - 1
	br = Fn5014(m, bq+17)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4294967359
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = br
	bs = br + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs + bq
	au = e - d
	bt = au >> 2
	if 5 <= uint32(bt-86) {
		goto G
	}
	bu = 1
H:
	av = bu
	aw = d
	ax = bt
	bv = as
	ay = e
	bw = at
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 0 {
		goto I
	}
	if l3 != 0 {
		goto J
	}
	bz = 81
K:
	bA = aw
	bB = bv
	bC = bw
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = c + 36
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	cX = Fn18585(m, cW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cY = Fn15192(m, bD, bD, i, cX+5)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c0 = 16189
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(c0)
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = az + 5
	aA = c1
	aB = az + bB - bC - 84
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = s - 3
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bF != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	bG = 63
	*(*uint8)(unsafe.Add(a, uint32(s-1))) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(s-2))) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(bG)
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bH = 12
	n = bA
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = ay - n
	P = aD >> 2
	aE = bH
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(aE) < uint32(P) {
		goto Q
	}
	t = P
R:
	bJ = c + 8
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.StepsLeft = b - 1
	m.T0[c5].(func(*base.Module, int32, int32, int32, int32))(m, n, t, bJ, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bK = 0
	da = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.StepsLeft = b - 1
	m.T0[da].(func(*base.Module, int32, int32, int32, int32))(m, bK, bK, bJ, 1)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if l3 != 0 {
		goto S
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	de = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = bM + 16
	aF = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(de) <= uint32(Q) {
		bQ = aF
		aH = bM
		goto j
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	bN = 0
	if base.B2i32(aG < bN)|base.B2i32(aG == 61) == bN {
		goto U
	}
	bP = 3
V:
	Q = Q + 1
	aF = bP + aF
	goto T
d:
	goto E
W:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if cv != 0 {
		goto X
	}
	if uint32(e) <= uint32(d) {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bc = cw + 16
	if f == bc {
		goto k
	}
	bd = 2
	be = (e - d) >> (uint(bd) % 32)
	if 75 <= uint32(g-h+ab>>(uint(bd)%32)+f-bc) {
		goto Y
	}
	bg = c + 36
	m.StepsLeft = b - 1
	cB = Fn15192(m, bg, bg, i, be+1)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	an = cD
Z:
	cE = 32
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(cE)
	bh = an
	bi = 0
aa:
	ao = bi
	N = d
	O = bh
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 0 {
		goto ab
	}
	if uint32(e) <= uint32(N) {
		a0 = O
		a1 = g
		a2 = h
		goto B
	}
	cF = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cF)
	ao = 0
	N = N + 4
	goto l
C:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+444, c+440, aZ, 90-E, c+436)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	e = aZ + cb<<2
	F = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = c - -64 + F
	if base.B2i32(299 < F)|base.B2i32(uint32(e) <= uint32(aa)) != 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cd != 32 {
		goto m
	}
	F = F + 4
	goto ac
ad:
	G = aa
	d = c - -64
	f = a0
	g = a1
	h = a2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = G - d
	H = G
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(H) {
		goto W
	}
	w = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(w-127) < 4294967201 {
		goto d
	}
	switch w - 61 {
	case 0, 2:
		goto d
	case 1:
		goto af
	default:
	}
	if w == 95 {
		goto d
	}
af:
	ce = base.B2i32(w != 32)
	ac = ab + 4
	if base.B2i32(ce == 0)&base.B2i32(297 <= ac) != 0 {
		goto d
	}
	ad = H + 4
	if w != 32 {
		ab = ac
		H = ad
		goto ae
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a3 = cf + 16
	if 76 <= uint32(g-h+ac>>2+f-a3) {
		goto ag
	}
	if a3 == f {
		ai = f
		I = g
		J = h
		goto o
	}
	a5 = c + 36
	m.StepsLeft = b - 1
	cm = Fn15192(m, a5, a5, i, (e-d)>>2+1)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	co = 32
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(co)
	a7 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a7
	ai = a7
	I = g
	J = h
o:
	y = d
	z = ai
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ad-4) <= uint32(y) {
		goto ai
	}
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cq)
	a9 = z + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a9
	y = y + 4
	z = a9
	goto ah
m:
	goto ad
ag:
	a4 = c + 36
	m.StepsLeft = b - 1
	cg = Fn15192(m, a4, a4, i, W+(e-d)>>2)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg != 0 {
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+36))
	x = ci
	ae = l4
	af = k
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		ck = 32
		*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ck)
		ah = x + 1
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = ah
		cl = *(*int32)(unsafe.Add(a, uint32(c)+60))
		ai = ah
		I = 0
		J = ah - cl - 16
		goto o
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(cj)
	ag = 1
	x = x + ag
	ae = ae + ag
	af = af - ag
	goto aj
ai:
	a8 = y + 4
	r = ad
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(r) {
		G = r
		d = a8
		f = z
		g = I
		h = J
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if cp != 32 {
		G = r
		d = a8
		f = z
		g = I
		h = J
		goto n
	}
	r = r + 4
	goto ak
X:
	bb = c - -64
	if d-bb < 17 {
		goto d
	}
	if d == e {
		E = 0
		X = f
		Y = g
		Z = h
		goto g
	}
	aj = e - d
	if aj != 0 {
		goto al
	}
am:
	E = aj >> 2
	X = f
	Y = g
	Z = h
	goto g
al:
	base.MemoryCopy(m, bb, d, aj)
	goto am
k:
	bh = f
	bi = 1
	goto aa
Y:
	bf = c + 36
	m.StepsLeft = b - 1
	cx = Fn15192(m, bf, bf, i, be+W)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx != 0 {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	L = cz
	ak = l4
	al = k
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 0 {
		an = L
		goto Z
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cA)
	am = 1
	L = L + am
	ak = ak + am
	al = al - am
	goto an
ab:
	bj = 1
	bk = O + bj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bk
	ao = bj
	O = bk
	goto l
ao:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	A = cO
	ap = l4
	aq = k
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq != 0 {
		goto aq
	}
	cQ = 32
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cQ)
	bp = A + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bp
	cR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	as = 0
	at = bp - cR - 16
	goto h
F:
	bm = c + 36
	m.StepsLeft = b - 1
	cJ = Fn15192(m, bm, bm, i, W+(e-d)>>2)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		goto ao
	}
	goto c
aq:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cP)
	ar = 1
	A = A + ar
	ap = ap + ar
	aq = aq - ar
	goto ap
G:
	if au != 0 {
		goto ar
	}
as:
	bu = 0
	goto H
ar:
	base.MemoryCopy(m, c - -64, d, au)
	goto as
I:
	bx = c - -64
	by = bx + ax<<2
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	cU = m.T0[cT].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+444, c+440, by, 90-ax, c+436)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	av = 1
	aw = bx
	ay = cU<<2 + by
	goto i
J:
	bz = 66
	goto K
at:
	av = 0
	aw = n
	ax = P
	bv = aN
	bw = bZ
	goto i
N:
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(bF)
	aC = 1
	s = s + aC
	aA = aA + aC
	aB = aB + aC
	goto M
Q:
	t = aE
	goto R
j:
	if uint32(c2-aB) < uint32(bQ) {
		goto au
	}
av:
	bT = n + t<<2
	if ay == bT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c9 - c8 + aH
	bH = t
	n = bT
	goto O
S:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dd = base.I32_div_u_s(dc-bL-14, int32(3))
	bQ = dd << 2
	aH = bL
	goto j
U:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[52]))))
	if df != 0 {
		goto ax
	}
	bO = 1
ay:
	bP = bO
	goto V
ax:
	bO = 3
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH + (bI - bS) + 16
	if bR == 0 {
		goto aA
	}
	aO = 1
	b0 = int32(uint32(t) >> (uint(aO) % 32))
	if uint32(b0) <= uint32(aO) {
		goto aB
	}
	b1 = b0
aC:
	aE = b1
	goto P
au:
	bR = base.B2i32(t != 1)
	bS = c4 + 16
	if bR|base.B2i32(bS != bI) != 0 {
		goto az
	}
	goto av
aw:
	o = c + 36
	m.StepsLeft = b - 1
	Fn15556(m, c+8, o, l3)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dh = Fn15192(m, o, o, i, 2)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh != 0 {
		j = 0
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dj = 15679
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(dj)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bU + 2
	dk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4966(m, dk)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bV = 0
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	dm = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = dm - p - 16
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(bV)
	do = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if do == 4 {
		goto aD
	}
	dp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = dp | 512
aD:
	j = p
	goto b
aA:
	aI = 0
	bW = c + 8
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.StepsLeft = b - 1
	m.T0[dq].(func(*base.Module, int32, int32, int32, int32))(m, aI, aI, bW, 1)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	aJ = c + 36
	m.StepsLeft = b - 1
	Fn15556(m, bW, aJ, l3)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	dt = Fn15192(m, aJ, aJ, i, k+3)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt != 0 {
		j = aI
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dv = 15679
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(dv)
	B = bX + 2
	aK = l4
	aL = k
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL != 0 {
		goto aF
	}
	dx = 32
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(dx)
	bY = B + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bY
	dy = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bZ = bY - dy - 16
	aN = 0
	dz = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if base.B2i32(dz == aN)|base.B2i32(4294967290 < uint32(P-91)) != 0 {
		bA = n
		bB = aN
		bC = bZ
		goto L
	}
	if aD != 0 {
		goto aG
	}
aH:
	goto at
aF:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(dw)
	aM = 1
	B = B + aM
	aK = aK + aM
	aL = aL - aM
	goto aE
aG:
	base.MemoryCopy(m, c - -64, n, aD)
	goto aH
aB:
	b1 = aO
	goto aC
}
func Fn16579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, b0, c, b1, b2, b3, y, b4, b5, aI, b6, aJ, b7, b8, b9, ca int32
	var cb, cc, cd, aK, ce, cf, aL, cg, aM, aN, ch, o, z, ci, cj, ck int32
	var aO, cl, A, cm, U, d, cn, co, aP, cp, cq, cr, cs, ct, cu, aQ int32
	var cv, cw, aR, cx, cy, p, V, g, aS, aT, W, B, C, cz, cA, X int32
	var cB, aU, aV, aW, cC, cD, cE, cF, aX, j, Y, aY, aZ, D, Z, aa int32
	var E, s, h, a0, q, cG, a1, ab, cH, cI, k, cJ, ac, cK, cL, cM int32
	var a2, cN, F, cO, cP, a3, cQ, cR, cS, cT, ad, ae, a4, a5, cU, a6 int32
	var a7, a8, cV, cW, cX, cY, cZ, a9, ba, bb, c0, c1, bc, bd, c2, c3 int32
	var c4, af, c5, G, be, H, ag, bf, ah, bg, bh, bi, bj, bk, bl, l int32
	var n, r, bm, ai, bn, t, c6, c7, i, bo, bp, I, c8, c9, aj, da int32
	var db, dc, ak, dd, J, bq, K, al, br, am, bs, bt, bu, bv, bw, bx int32
	var by, e, de, df, bz, L, N, dg, dh, di, an, O, bA, bB, ao, P int32
	var ap, bC, bD, bE, bF, bG, bH, dj, dk, bI, bJ, Q, aq, ar, as, bK int32
	var dl, at, au, dm, dn, av, bL, bM, bN, aw, ax, ay, bO, az, bP, aA int32
	var R, aB, bQ, bR, do, dp, aC, bS, bT, u, bU, aD, bV, dq, dr, aE int32
	var aF, bW, bX, ds, f, v, dt, S, du, dv, dw, aG, dx, bY, dy, T int32
	var dz, dA, bZ, w, dB, aH, dC, dD int64
	x = 0
	b0 = m.G0
	c = b0 - 192
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = l3
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+304))
	if b4 != 0 {
		goto p
	}
q:
	aI = *(*int32)(unsafe.Add(a, uint32(y)+380))
	if aI == 0 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aJ = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aJ
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+388))
	b8 = base.I32_rem_u_s(aJ, b7)
	if b8 != 0 {
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+384))
	m.StepsLeft = b - 1
	ca = m.T0[aI].(func(*base.Module, int32) int32)(m, b9)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 9
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cc + 1
d:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = 0
	if base.B2i32(cd == aK)|base.B2i32(l1 == aK) != 0 {
		T = x
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ce) <= uint32(l1-1) {
		goto r
	}
	aL = int32(1) << (uint(l1&7) % 32)
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = cg + int32(uint32(l1)>>3)
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if aL&aN != 0 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(o)+40))
	ci = int32(int64(aL) | int64(aN))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 8949964
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	ck = cj + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ck)
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	cl = *(*int32)(unsafe.Add(a, uint32(aO)+220))
	m.StepsLeft = b - 1
	A = m.T0[cl].(func(*base.Module, int32, int32, int32, int32) int32)(m, aO, l1, c+160, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if A == 0 {
		goto t
	}
	if base.B2i32(A != 3082)&base.B2i32(A != 7) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cr != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
g:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = A
	m.StepsLeft = b - 1
	Fn16578(m, l0, 8757135, c+112)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aG = -1
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b3
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b2
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	bY = 1
	dy = dx - bY
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(dy)
	T = aG + bY
e:
	m.G0 = c + 192
	m.StepsLeft = b
	return T
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 9
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b5 + 1
	goto q
a:
	m.StepsLeft = b
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l1
	m.StepsLeft = b - 1
	Fn16578(m, l0, 8417360, c+144)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	T = x
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l1
	m.StepsLeft = b - 1
	Fn16578(m, l0, 8417552, c+128)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	T = x
	goto e
b:
	v = *(*int32)(unsafe.Add(a, uint32(d)+72))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	if dt&32 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn16289(m, v)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	aG = f
	goto h
v:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cu)
	m.StepsLeft = b - 1
	aQ = Fn16540(m, d)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if aQ != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aR = Fn16618(m, d)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if aR != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 8949938
	p = *(*int32)(unsafe.Add(a, uint32(d)+56))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	g = p + V
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	aT = 8
	W = aS << (uint(aT) % 32)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	C = W | B
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if X == 0 {
		goto y
	}
z:
	dz = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = dz + base.I64_extend_i32_u(C)
A:
	if X == 0 {
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	j = aX
	Y = -1
	aY = 1
C:
	aZ = X << 2
	D = (cz | cA<<(uint(aT)%32) - 1) & 65535
	if C == 0 {
		goto D
	}
	Z = 1
	aa = z - 4
	E = V - aZ + p + C<<(uint(Z)%32) + 10
	s = Z
	h = Y
	a0 = B + W
	q = aY
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cG != 0 {
		goto F
	}
	bm = s
	ai = h
G:
	dD = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dD
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bn
	if bm == bn {
		goto H
	}
	t = ai
I:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c6 <= 0 {
		f = t
		goto b
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if c7 != 0 {
		e = j
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if C == bo {
		e = i
		goto i
	}
	bp = B + W
	I = aS<<9 | B<<1 + V - aZ + p + 10
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aj = c8 | c9<<8
	da = *(*int32)(unsafe.Add(a, uint32(d)+76))
	m.StepsLeft = b - 1
	db = m.T0[da].(func(*base.Module, int32, int32) int32)(m, d, aj+p)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ak = 1
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	J = dd + ak
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int32)(unsafe.Add(a, uint32(i+J<<2))) = db + aj - ak | aj<<16
	bq = int32(uint32(J) >> (uint(ak) % 32))
	if bq == 0 {
		goto j
	}
	al = bq
	am = J
	K = al
	br = am
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 2
	bt = i + K<<(uint(bs)%32)
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = i + br<<(uint(bs)%32)
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if uint32(bu) <= uint32(bw) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = bw
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu
	bx = int32(uint32(K) >> 1)
	if bx != 0 {
		al = bx
		am = K
		K = al
		br = am
		goto K
	}
j:
	by = bp - 1
	if 0 < by {
		bp = by
		I = I - 2
		goto J
	}
	e = i
i:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bz = de | df<<8
	if bz != 0 {
		goto L
	}
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bJ == 0 {
		goto N
	}
	Q = bJ
	aq = D
	ar = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = e + Q<<2
	dl = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dl
	at = Q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	*(*int32)(unsafe.Add(a, uint32(bK))) = -1
	if uint32(Q) < 3 {
		u = at
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(dn) < uint32(dm) {
		goto P
	}
	av = 2
Q:
	bL = e + av<<2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if uint32(au) < uint32(bM) {
		u = at
		goto f
	}
	aw = bL
	ay = av
	az = 1
	aA = bM
	bN = aw
	ax = ay
	bO = az
	bP = aA
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e+bO<<2))) = bP
	*(*int32)(unsafe.Add(a, uint32(bN))) = au
	R = ax << 1
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aB) < uint32(R) {
		u = aB
		goto f
	}
	bQ = R | 1
	bR = 2
	do = *(*int32)(unsafe.Add(a, uint32(e+R<<(uint(bR)%32))))
	dp = *(*int32)(unsafe.Add(a, uint32(e+bQ<<(uint(bR)%32))))
	if uint32(dp) < uint32(do) {
		goto S
	}
	aC = R
T:
	bS = e + aC<<2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if uint32(bT) <= uint32(au) {
		aw = bS
		ay = aC
		az = ax
		aA = bT
		bN = aw
		ax = ay
		bO = az
		bP = aA
		goto R
	}
	u = aB
f:
	bU = aq & 65535
	aD = int32(uint32(as) >> 16)
	if uint32(bU) < uint32(aD) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aD
	m.StepsLeft = b - 1
	Fn16578(m, l0, 8417668, c+32)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	if dr != 0 {
		f = t
		goto b
	}
	aE = aq
	aF = ar
k:
	bW = z + (aE ^ -1 | -65536) + aF
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	if bW == bX {
		f = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bW
	m.StepsLeft = b - 1
	Fn16578(m, l0, 8417577, c+16)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	f = t
	goto b
t:
	U = *(*int32)(unsafe.Add(a, uint32(c)+160))
	d = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cn != l1 {
		goto V
	}
W:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if uint32(cp) < 21 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 20
	m.StepsLeft = b - 1
	Fn16578(m, l0, 8758093, c)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	f = -1
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	co = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = co
	if l1 == 1 {
		goto X
	}
	aP = 0
Y:
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(aP)
	goto W
X:
	aP = 100
	goto Y
w:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aQ
	m.StepsLeft = b - 1
	Fn16578(m, l0, 8759272, c+96)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	f = -1
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aR
	m.StepsLeft = b - 1
	Fn16578(m, l0, 8557910, c+80)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	f = -1
	goto b
y:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cB != 0 {
		goto A
	}
	goto z
B:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = 16711935
	aW = base.I32_rotr(aU&aV, int32(8)) | base.I32_rotr(aU, int32(24))&aV
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if cC != 0 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	cE = Fn16579(m, l0, aW, c+184, l3)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	j = x
	Y = cE
	aY = 0
	goto C
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 8951254
	m.StepsLeft = b - 1
	Fn16672(m, l0, aW, 5, l1)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto aa
H:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ct)
	f = ai
	goto b
D:
	dA = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dA
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	t = Y
	goto I
F:
	a1 = 1
	ab = a0 - a1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ab
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(E+a1))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	k = cH | cI<<8
	if base.B2i32(uint32(D) < uint32(k))&base.B2i32(uint32(k) <= uint32(aa)) == 0 {
		goto ab
	}
	ac = k + p
	cK = *(*int32)(unsafe.Add(a, uint32(d)+80))
	m.StepsLeft = b - 1
	m.T0[cK].(func(*base.Module, int32, int32, int32))(m, d, ac, c+160)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+178)))
	if uint32(z) < uint32(k+cM) {
		goto ac
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if F == 0 {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+168))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if 1 < uint32(cP) {
		goto l
	}
	a3 = 0
	m.StepsLeft = b - 1
	Fn16578(m, l0, 8636963, a3)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	l = a3
	n = h
	r = q
c:
	if 0 < ab {
		E = E - 2
		s = l
		h = n
		a0 = ab
		q = r
		goto E
	}
	bm = l
	ai = n
	goto G
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D + Z
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	m.StepsLeft = b - 1
	Fn16578(m, l0, 8417326, c+48)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	l = 0
	n = h
	r = q
	goto c
ac:
	a2 = 0
	m.StepsLeft = b - 1
	Fn16578(m, l0, 8686211, a2)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	l = a2
	n = h
	r = q
	goto c
l:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cR != 0 {
		goto ad
	}
	ae = F
	a4 = q
ae:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+176)))
	if uint32(a5) < uint32(ae) {
		goto af
	}
ag:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cZ == 0 {
		goto ah
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+178)))
	af = 1
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	G = c5 + af
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	*(*int32)(unsafe.Add(a, uint32(j+G<<2))) = k + c4 - af | k<<16
	be = int32(uint32(G) >> (uint(af) % 32))
	if be == 0 {
		goto m
	}
	ag = be
	ah = G
	H = ag
	bf = ah
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = 2
	bh = j + H<<(uint(bg)%32)
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = j + bf<<(uint(bg)%32)
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(bi) <= uint32(bk) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bk
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi
	bl = int32(uint32(H) >> 1)
	if bl != 0 {
		ag = bl
		ah = H
		H = ag
		bf = ah
		goto ai
	}
m:
	l = s
	n = h
	r = a4
	goto c
ad:
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+184))
	w = *(*int64)(unsafe.Add(a, uint32(c)+160))
	if q != 0 {
		goto aj
	}
	if w < bZ {
		aH = w
		ad = F
		goto n
	}
ak:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = w
	m.StepsLeft = b - 1
	Fn16578(m, l0, 8537300, c - -64)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+172))
	dB = *(*int64)(unsafe.Add(a, uint32(c)+160))
	aH = dB
	ad = cT
n:
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = aH
	ae = ad
	a4 = 0
	goto ae
aj:
	if bZ < w {
		goto ak
	}
	aH = w
	ad = F
	goto n
af:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+178)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ac+cU-4)))
	a7 = 16711935
	a8 = base.I32_rotr(a6&a7, int32(8)) | base.I32_rotr(a6, int32(24))&a7
	cV = base.I32_div_u_s(ae+(z-5)-a5, aa)
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if cW != 0 {
		goto al
	}
am:
	m.StepsLeft = b - 1
	Fn16577(m, l0, 0, a8, cV)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto ag
al:
	m.StepsLeft = b - 1
	Fn16672(m, l0, a8, 3, l1)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto am
ah:
	a9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ba = 16711935
	bb = base.I32_rotr(a9&ba, int32(8)) | base.I32_rotr(a9, int32(24))&ba
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if c0 != 0 {
		goto an
	}
ao:
	bc = 0
	dC = *(*int64)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	bd = Fn16579(m, l0, bb, c+184, dC)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if bd == h {
		l = s
		n = h
		r = bc
		goto c
	}
	m.StepsLeft = b - 1
	Fn16578(m, l0, 8477510, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	l = s
	n = bd
	r = bc
	goto c
an:
	m.StepsLeft = b - 1
	Fn16672(m, l0, bb, 5, l1)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto ao
L:
	L = bz
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = L + p
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(N)+3)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	an = 1
	O = di + an
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	*(*int32)(unsafe.Add(a, uint32(e+O<<2))) = L + (dg | dh<<8) - an | L<<16
	bA = int32(uint32(O) >> (uint(an) % 32))
	if bA == 0 {
		goto o
	}
	ao = O
	ap = bA
	bB = ao
	P = ap
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = 2
	bD = e + P<<(uint(bC)%32)
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = e + bB<<(uint(bC)%32)
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32(bE) <= uint32(bG) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = bG
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE
	bH = int32(uint32(P) >> 1)
	if bH != 0 {
		ao = P
		ap = bH
		bB = ao
		P = ap
		goto aq
	}
o:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bI = dj | dk<<8
	if bI != 0 {
		L = bI
		goto ap
	}
	goto M
N:
	aE = D
	aF = 0
	goto k
P:
	av = 3
	goto Q
S:
	aC = bQ
	goto T
U:
	bV = ar + (bU ^ -1) + aD
	if u != 0 {
		Q = u
		aq = as
		ar = bV
		goto O
	}
	aE = as
	aF = bV
	goto k
u:
	S = *(*int32)(unsafe.Add(a, uint32(v)+20))
	du = *(*int32)(unsafe.Add(a, uint32(S)+144))
	*(*int32)(unsafe.Add(a, uint32(S)+144)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(S)+128))
	*(*int32)(unsafe.Add(a, uint32(S)+128)) = dv - 1
	aG = f
	goto h
}
func Fn16888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, bv, c, bw, bx, N, by, d, x, aa, ab, n, bz, bA, bB, bC int32
	var aG, bD, bE, bF, aH, D, ac, bG, bH, bI, bJ, E, aI, O, bK, ad int32
	var bL, j, y, bM, bN, bO, ae, bP, bQ, aJ, r, bR, aK, bS, aL, af int32
	var F, aM, bT, aN, aO, bU, aP, aQ, aR, h, bV, ag, bW, aS, aT, ah int32
	var bX, bY, bZ, b0, G, aU, P, b1, aV, b2, Q, aW, b3, aX, b4, aY int32
	var R, aZ, a0, ai, b5, b6, b7, b8, H, a1, a2, z, a3, b9, a4, a5 int32
	var ca, a6, a7, a8, A, a9, cb, e, aj, o, B, ak, ba, cc, bb, al int32
	var cd, ce, k, cf, I, S, am, cg, ch, ci, cj, J, bc, an, ck, cl int32
	var cm, cn, K, ao, co, cp, T, cq, cr, ap, aq, cs, ar, ct, bd, U int32
	var cu, cv, as, at, au, av, cw, cx, be, bf, bg, bh, bi, cy, cz, bj int32
	var V, bk, cA, cB, s, C, t, aw, u, cC, cD, bl, ax, cE, cF, cG int32
	var cH, W, f, l, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, bm, c3, bn, c4, ay, c5, c6 int32
	var g, i, bo, X, c7, c8, c9, da, db, dc, bp, dd, az, de, aA, aB int32
	var p, aC, Y, df, bq, dg, dh, di, Z, L, q, v, w, dj, dk, aD int32
	var aE, dl, dm, dn, do, br, dp, bs, bt, dq, dr, ds, bu int32
	_, _, _, _, _, _, _, _, _ = bH, bY, b6, ch, cl, cA, cF, cV, cX
	aF = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bv != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if 0 < bx {
		goto n
	}
o:
	az = 0
	if l1 == az {
		L = l0
		q = l2
		v = az
		w = c
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if de == 0 {
		L = l0
		q = l2
		v = az
		w = c
		goto e
	}
	aA = l0
	aB = l2
	p = c
	aC = l1
p:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+108))
	df = *(*int32)(unsafe.Add(a, uint32(p)+112))
	if df <= Y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p)+108)) = Y + 1
	di = *(*int32)(unsafe.Add(a, uint32(p)+104))
	Z = di + Y*20
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(Z))) = 16
	L = aA
	q = aB
	v = Y
	w = p
e:
	dj = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if 0 < dj {
		goto r
	}
s:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bs)
	if v == bs {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if bt-1 == v {
		goto t
	}
	dq = *(*int32)(unsafe.Add(a, uint32(w)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+83)))
	if dr != 0 {
		goto u
	}
	ds = *(*int32)(unsafe.Add(a, uint32(w)+104))
	bu = ds + v*20
v:
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = bt
d:
	m.StepsLeft = b
	return
n:
	N = l0 + 132
	by = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	d = by
	x = aF
	aa = aF
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+7)))
	if bz&1 == 0 {
		goto x
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aG = 0
	if base.B2i32(bC == aG)|base.B2i32(l1 == aG) != 0 {
		O = x
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if bE&32 == 0 {
		O = x
		goto f
	}
	if x == 0 {
		goto y
	}
	D = x
z:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bG <= ac {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ac + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	E = bJ + ac*20
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(E))) = 81
	O = D
f:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ad = bK - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ad
	m.StepsLeft = b - 1
	Fn16890(m, l0, bB, ad, 16)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	j = O
	y = ad
B:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 0 <= bM {
		goto C
	}
	if n == 0 {
		goto D
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z == 1 {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z <= a6 {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = a8 + z
	A = a8 + 1
g:
	a9 = 0
	m.StepsLeft = b - 1
	Fn16885(m, l0, n, A, a9, 1)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	e = A
	aj = A
	o = z
	B = a9
i:
	ak = 0
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(n == ak)|base.B2i32(ba < ak) == ak {
		goto G
	}
	k = y
H:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 0 <= cf {
		goto I
	}
	T = d + 4
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+4)))
	if cr&32 == 0 {
		s = e
		C = o
		t = j
		aw = T
		u = k
		goto j
	}
	if o <= 0 {
		as = e
		at = o
		au = T
		av = k
		goto k
	}
	ap = 1
	aq = n + 8
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	ar = Fn16431(m, l0, cs)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if ar == 0 {
		goto K
	}
L:
	if ar != 0 {
		be = e
		bf = o
		bg = ar
		bh = T
		bi = k
		goto M
	}
	as = e
	at = o
	au = T
	av = k
k:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	be = as
	bf = at
	bg = cx
	bh = au
	bi = av
M:
	if j != 0 {
		V = j
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if cy == 0 {
		goto N
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bj = cz + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bj
	V = bj
l:
	bk = 0
	m.StepsLeft = b - 1
	cA = Fn16806(m, c, 86, V, bk, bk, bg, -2)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	s = be
	C = bf
	t = V
	aw = bh
	u = bi
j:
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bl = cC + (cD + aa)
	ax = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if cE <= ax {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ax + 1
	cH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	W = cH + ax*20
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(W))) = 166
P:
	f = *(*int32)(unsafe.Add(a, uint32(aw)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+83)))
	if cI != 0 {
		goto Q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bm = c1 + c2*20
	*(*int32)(unsafe.Add(a, uint32(bm-4))) = f
	c3 = 248
	*(*uint8)(unsafe.Add(a, uint32(bm-19))) = uint8(c3)
c:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < bn {
		goto R
	}
S:
	if C == 1 {
		goto T
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if C <= c6 {
		g = t
		i = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	g = t
	i = u
b:
	if i == 0 {
		goto m
	}
	bo = i ^ -1
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(X)+64))
	c8 = *(*int32)(unsafe.Add(a, uint32(X)+68))
	if c7+c8 < 0 {
		goto U
	}
	da = *(*int32)(unsafe.Add(a, uint32(X)+72))
	db = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(da+bo<<2))) = db
m:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if dc != 0 {
		goto d
	}
	bp = aa + 1
	dd = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if bp < dd {
		d = d + 24
		x = g
		aa = bp
		goto w
	}
	if g != 0 {
		aA = l0
		aB = l2
		p = c
		aC = g
		goto p
	}
	goto o
x:
	j = x
	y = 0
	goto B
y:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aH = bF + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aH
	D = aH
	goto z
A:
	m.StepsLeft = b - 1
	bH = Fn16410(m, c, 81, l1, D, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI == 0 {
		O = D
		goto f
	}
a:
	m.StepsLeft = b
	return
D:
	bd = d + 4
	U = 0
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+4)))
	if cv&32 != 0 {
		as = U
		at = U
		au = bd
		av = y
		goto k
	}
	s = U
	C = U
	t = j
	aw = bd
	u = y
	goto j
C:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(ae)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	aJ = 0
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if bR != 0 {
		goto V
	}
	aK = aJ
W:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if bS != 0 {
		goto X
	}
	aL = 0
Y:
	af = bP + base.B2i32(bQ == aJ) + aK + aL
	F = af + 1
	if af == 0 {
		goto Z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if af < aP {
		goto aa
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aR + F
	h = aR + 1
h:
	m.StepsLeft = b - 1
	Fn16885(m, l0, ae, h, 0, 1)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(ae)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	if bW == 0 {
		goto ab
	}
	P = ag
ac:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if b1 == 0 {
		goto ad
	}
	aV = h + P
	m.StepsLeft = b - 1
	Fn16885(m, l0, n, aV, 0, 1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Q = aV
	aW = P + r
ae:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	aX = 0
	if base.B2i32(b3 == aX)|base.B2i32(r <= aX) != 0 {
		e = h
		aj = Q
		o = r
		B = F
		goto i
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if b4 != 0 {
		goto af
	}
	aY = h
ag:
	R = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = R + (h + aW)
	a0 = R + aY
	ai = *(*int32)(unsafe.Add(a, uint32(c)+108))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if b5 <= ai {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ai + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	H = b8 + ai*20
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(H))) = 185
aj:
	a2 = R + 1
	if r != a2 {
		R = a2
		goto ah
	}
	e = h
	aj = Q
	o = r
	B = F
	goto i
V:
	aK = r
	goto W
X:
	aL = r
	goto Y
Z:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aM != 0 {
		aO = aM - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aO)
		bU = *(*int32)(unsafe.Add(a, uint32(N+aO&255<<2)))
		h = bU
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aN = bT + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aN
	h = aN
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aP - F
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aQ + F
	h = aQ
	goto h
ab:
	aS = h + ag
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bX <= ah {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ah + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	G = b0 + ah*20
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(G))) = 127
al:
	P = ag + 1
	goto ac
ak:
	m.StepsLeft = b - 1
	bY = Fn16410(m, c, 127, aT, aS, 0)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto al
ad:
	Q = h
	aW = P
	goto ae
af:
	aY = Q
	goto ag
ai:
	m.StepsLeft = b - 1
	b6 = Fn16410(m, c, 185, a0, aZ, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto aj
E:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if a3 != 0 {
		a5 = a3 - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(a5)
		ca = *(*int32)(unsafe.Add(a, uint32(N+a5&255<<2)))
		A = ca
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a4 = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = a4
	A = a4
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a6 - z
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a7 + z
	A = a7
	goto g
G:
	if y == 0 {
		goto am
	}
	al = y
an:
	m.StepsLeft = b - 1
	cd = Fn17059(m, l0, l3, ba, al, n, aj)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cd
	k = al
	goto H
am:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bb = cc - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bb
	al = bb
	goto an
I:
	I = B - 1
	S = I + e
	am = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if cg <= am {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = am + 1
	cj = *(*int32)(unsafe.Add(a, uint32(c)+104))
	J = cj + am*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(J))) = 98
ap:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ck <= an {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = an + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	K = cn + an*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(K))) = 64908
ar:
	if B == 1 {
		goto as
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if B <= cp {
		g = j
		i = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	g = j
	i = k
	goto b
ao:
	m.StepsLeft = b - 1
	ch = Fn16410(m, c, 98, e, I, S)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	cl = Fn16398(m, c, 140, bc, S, e, I)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto ar
as:
	if e == 0 {
		g = j
		i = k
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(ao) {
		g = j
		i = k
		goto b
	}
	co = ao + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(co)
	*(*int32)(unsafe.Add(a, uint32(N+ao<<2))) = e
	g = j
	i = k
	goto b
K:
	if ap < o {
		ap = ap + 1
		aq = aq + 16
		goto J
	}
	goto L
N:
	V = 0
	goto l
O:
	m.StepsLeft = b - 1
	cF = Fn16410(m, c, 166, 0, s, bl)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto P
Q:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cJ&16 == 0 {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)+364))
	if uint32(cK) <= uint32(f) {
		goto at
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)+356))
	if uint32(cL) <= uint32(f) {
		goto au
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l)+360))
	if !(uint32(f) < uint32(cN)) {
		cO = *(*int32)(unsafe.Add(a, uint32(l)+344))
		*(*int32)(unsafe.Add(a, uint32(f))) = cO
		*(*int32)(unsafe.Add(a, uint32(l)+344)) = f
		goto c
	}
at:
	cP = *(*int32)(unsafe.Add(a, uint32(l)+536))
	if cP != 0 {
		goto av
	}
	cR = *(*int32)(unsafe.Add(a, _consts[53]))
	if cR != 0 {
		goto aw
	}
ax:
	cZ = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	m.T0[cZ].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto c
au:
	cM = *(*int32)(unsafe.Add(a, uint32(l)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	*(*int32)(unsafe.Add(a, uint32(l)+352)) = f
	goto c
av:
	m.StepsLeft = b - 1
	Fn16238(m, l, f)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto c
aw:
	cS = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = 13710252
	cW = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = cW - cT
	cX = 13710288
	cY = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = cY - 1
	goto ax
R:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*uint16)(unsafe.Add(a, uint32(c4+bn*20-18))) = uint16(C)
	goto S
T:
	if s == 0 {
		g = t
		i = u
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(ay) {
		g = t
		i = u
		goto b
	}
	c5 = ay + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(c5)
	*(*int32)(unsafe.Add(a, uint32(N+ay<<2))) = s
	g = t
	i = u
	goto b
U:
	m.StepsLeft = b - 1
	Fn16954(m, X, c, bo)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto m
q:
	bq = 0
	m.StepsLeft = b - 1
	dg = Fn16410(m, p, 16, aC, bq, bq)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	L = aA
	q = aB
	v = dg
	w = p
	goto e
r:
	dk = *(*int32)(unsafe.Add(a, uint32(q)+24))
	aD = 0
	aE = dk + 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aE)))
	dm = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn16808(m, L, dl, aD+dm)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(L)+40))
	if do != 0 {
		goto d
	}
	br = aD + 1
	dp = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if br < dp {
		aD = br
		aE = aE + 20
		goto ay
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(w)+108)) = v
	m.StepsLeft = b
	return
u:
	bu = 13710664
	goto v
}
func Fn17011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bp, d, c, ag, t, C, bq, br, bs, bt, h, D, ah, u, E int32
	var i, n, bu, j, o, bv, F, ai, p, aj, bw, bx, ak, G, al, q int32
	var am, an, H, ao, r, I, by, J, ap, aq, ar, bz, bA, bB, k, l int32
	var v, K, as, bC, bD, w, L, at, bE, bF, bG, N, bH, bI, bJ, bK int32
	var x, au, bL, av, aw, e, ax, ay, O, az, aA, aB, P, aC, bM, bN int32
	var aD, aE, aF, aG, aH, aI, y, bO, bP, Q, R, S, aJ, bQ, bR, aK int32
	var aL, aM, aN, aO, aP, bS, bT, bU, bV, T, U, bW, V, aQ, aR, aS int32
	var aT, aU, bX, aV, aW, bY, z, bZ, b0, aX, b1, b2, aY, b3, b4, b5 int32
	var b6, b7, b8, b9, aZ, a0, a1, a2, a3, W, ca, a4, a5, X, Y, Z int32
	var aa, cb, cc, cd, ce, cf, cg, ch, ci, cj, a6, ck, a7, cl, a8, a9 int32
	var s, cm, ba, bb, ab, bc, ac, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, bd, A, be, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, bf, cH int32
	var ad, bg, g, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, bh, bi, bj, cZ, ae, f, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, bk, af int32
	var bl, bm, bn, bo int64
	_, _, _, _, _, _, _, _ = cr, ct, cB, cD, cT, cV, db, dd
	B = 0
	bl = 0
	bp = m.G0
	d = bp - 48
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bl
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bl
	if l1 == B {
		goto A
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = t * 12
	bm = base.I64_extend_i32_u(C)
	if c != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	bs = Fn16244(m, bm)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	h = bs
C:
	D = 0
	if base.B2i32(h == D)|base.B2i32(C == D) == D {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	ah = 32767
	if ah <= t {
		goto F
	}
	u = t
G:
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(u)
	E = l0 + 40
	if t <= 0 {
		bi = h
		bj = E
		goto k
	}
	i = h
	n = B
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if bu != 0 {
		ab = n
		goto l
	}
	j = l1 + 8 + n<<4
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if o != 0 {
		goto I
	}
J:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ai&532480 == 0 {
		q = F
		goto m
	}
	p = F
	aj = ai
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj&524288 != 0 {
		goto L
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bx != 114 {
		q = p
		goto m
	}
	ak = p + 12
M:
	G = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if al&532480 != 0 {
		p = G
		aj = al
		goto K
	}
	q = G
m:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if am == 142 {
		goto N
	}
	r = q
	I = am
O:
	if I != 60 {
		goto P
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	k = bB
c:
	if k == 0 {
		goto f
	}
	l = k
n:
	v = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v+l))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[58]))))
	if K == as {
		goto R
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[59]))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[59]))))
	if bC == bD {
		goto o
	}
	w = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w+l))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[60]))))
	if L == at {
		goto T
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[59]))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[59]))))
	if bE != bF {
		goto U
	}
V:
	w = w + 1
	goto S
g:
	m.G0 = af + 48
	m.StepsLeft = b
	return
h:
	if f == 0 {
		goto d
	}
	if c == 0 {
		goto p
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(c0) <= uint32(f) {
		goto q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(c1) <= uint32(f) {
		goto W
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(f) < uint32(c3) {
		goto q
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = c4
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = f
d:
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(l3))) = bk
	af = ae
	goto g
k:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bo
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bo
	cZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cZ == 0 {
		af = d
		goto g
	}
	ae = d
	f = bi
	goto h
A:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(ag)
	bi = B
	bj = l0 + 40
	goto k
B:
	m.StepsLeft = b - 1
	bq = Fn16258(m, c, bm)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br == 0 {
		h = bq
		goto C
	}
a:
	m.StepsLeft = b
	return
D:
	base.MemoryFill(m, h, int32(0), C)
	goto E
F:
	u = ah
	goto G
l:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ac != 0 {
		goto X
	}
Y:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bd
	if bc != 0 {
		goto Z
	}
aa:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bf
	cH = *(*int32)(unsafe.Add(a, uint32(E)))
	if cH == bf {
		af = d
		goto g
	}
	if ab == 0 {
		ae = d
		f = h
		goto h
	}
	ad = h
	bg = ab
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	if g == 0 {
		goto e
	}
	if c == 0 {
		goto r
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(cI) <= uint32(g) {
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(cJ) <= uint32(g) {
		goto ac
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(g) < uint32(cL) {
		goto s
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = g
e:
	bh = bg - 1
	if bh != 0 {
		ad = ad + 12
		bg = bh
		goto ab
	}
	ae = d
	f = h
	goto h
ad:
	ab = u
	goto l
i:
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(Y)
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+10)))
	if cb&2 != 0 {
		goto ae
	}
af:
	if aa != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ce = Fn16443(m, d+24, Z, j)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != j {
		goto b
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if cg != 0 {
		goto b
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if ch != 0 {
		goto b
	}
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(ci)
	cj = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < cj {
		goto ag
	}
ah:
	a6 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+316)) = uint16(a6)
	ck = *(*int32)(unsafe.Add(a, uint32(c)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = ck + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if a7 == a6 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16295(m, a7, 8395119, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = 7
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+164))
	if a9 == 0 {
		goto b
	}
	s = a9
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 7
	cm = *(*int32)(unsafe.Add(a, uint32(s)+40))
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = cm + 1
	ba = *(*int32)(unsafe.Add(a, uint32(s)+164))
	if ba != 0 {
		s = ba
		goto ai
	}
b:
	bb = n + 1
	if bb != u {
		i = i + 12
		n = bb
		goto H
	}
	goto ad
j:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	Y = X
	Z = X
	aa = 1
	goto i
t:
	e = aw
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ax == 0 {
		goto ak
	}
	ay = ax
	O = e + 1
	az = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = (az + ay&223) * -1640531535
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aB != 0 {
		ay = aB
		O = O + 1
		az = aA
		goto al
	}
	P = aA
am:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aC != 0 {
		goto an
	}
	aE = d + 24 | 4
	aF = d + 32
ao:
	aG = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aG != 0 {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, _consts[61]))
	if aO == 0 {
		goto u
	}
	aP = aO
aq:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+9)))
	if bS&128 != 0 {
		goto ar
	}
as:
	m.StepsLeft = b - 1
	bV = Fn18585(m, e)
	a = m.M
	b = m.StepsLeft
	T = bV & 1073741823
	if T != 0 {
		goto at
	}
	aU = 0
au:
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	bX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aV = bX + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aV
	m.StepsLeft = b - 1
	aW = Fn16394(m, c, 8417309, d)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+304))
	if bZ != 0 {
		goto av
	}
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(z)+380))
	if aX == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b1 == 9 {
		goto w
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aY = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aY
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+388))
	if uint32(aY) < uint32(b3) {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+384))
	m.StepsLeft = b - 1
	b5 = m.T0[aX].(func(*base.Module, int32) int32)(m, b4)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 9
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b7 + 1
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
v:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if 4 <= uint32(b8) {
		goto ax
	}
ay:
	if aW == 0 {
		goto j
	}
	e = aW
	goto aj
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n + 1
	m.StepsLeft = b - 1
	au = Fn16394(m, c, 8756867, d+16)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = av
	if au == av {
		goto j
	}
	aw = au
	goto t
I:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if bv&3 == 0 {
		l = o
		goto n
	}
	goto J
L:
	bw = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ak = bw + 8
	goto M
N:
	an = q
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ao == 142 {
		an = H
		goto az
	}
	r = H
	I = ao
	goto O
P:
	if I != 168 {
		k = o
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r)+7)))
	if by&3 != 0 {
		k = o
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if J == 0 {
		k = o
		goto c
	}
	ap = int32(*(*int16)(unsafe.Add(a, uint32(r)+32)))
	if 0 <= ap {
		ar = ap
		goto x
	}
	aq = int32(*(*int16)(unsafe.Add(a, uint32(J)+32)))
	if 0 <= aq {
		ar = aq
		goto x
	}
	l = 8717463
	goto n
x:
	bz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+ar*12)))
	k = bA
	goto c
o:
	v = v + 1
	goto Q
R:
	if K == 0 {
		goto f
	}
	goto o
U:
	m.StepsLeft = b - 1
	bG = Fn18585(m, l)
	a = m.M
	b = m.StepsLeft
	N = bG + 1
	bn = base.I64_extend_i32_u(N)
	if c != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	bJ = Fn16244(m, bn)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	x = bJ
aB:
	if x == 0 {
		goto aC
	}
	if N != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	aw = x
	goto t
T:
	if L != 0 {
		goto V
	}
	goto f
aA:
	m.StepsLeft = b - 1
	bH = Fn16258(m, c, bn)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	x = bH
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	goto j
aD:
	base.MemoryCopy(m, x, l, N)
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aZ == 0 {
		goto aG
	}
	a1 = 0
	a2 = aZ
	a3 = a1
	W = e + 1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(a2&255)+uint32(_consts[59]))))
	a4 = ca + a3
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if a5 != 0 {
		a2 = a5
		a3 = a4
		W = W + 1
		goto aH
	}
	Y = a4
	Z = e
	aa = a1
	goto i
ak:
	P = 0
	goto am
an:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bN = base.I32_rem_u_s(P, bM)
	aD = aC + bN<<3
	aE = aD
	aF = aD + 4
	goto ao
u:
	goto aF
ap:
	aH = aF
	aI = aG
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aH)))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if P != bO {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Q = bP
	R = e
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if S == aJ {
		goto aK
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[59]))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[59]))))
	if bQ != bR {
		goto y
	}
aL:
	aK = 1
	Q = Q + aK
	R = R + aK
	goto aJ
z:
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if aN != 0 {
		aP = aN
		goto aq
	}
	goto u
aM:
	aM = 13710644
	goto z
y:
	aL = aI - 1
	if aL != 0 {
		aH = y
		aI = aL
		goto aI
	}
	goto aM
aK:
	if S != 0 {
		goto aL
	}
	aM = y
	goto z
ar:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	bU = bT | 1024
	*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(bU)
	goto as
at:
	U = T
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(U) <= 1 {
		goto aO
	}
	V = U - 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(V+e))))
	if 245 < uint32((aQ-58)&255) {
		U = V
		goto aN
	}
	aR = V
	aS = aQ
aP:
	if aS&255 == 58 {
		goto aQ
	}
	aT = T
aR:
	aU = aT
	goto au
aO:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aR = 0
	aS = bW
	goto aP
aQ:
	aT = aR
	goto aR
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 9
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b0 + 1
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn16265(m, 4, d+44)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto ay
aG:
	a0 = 0
	Y = a0
	Z = e
	aa = a0
	goto i
ae:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	cd = cc | 1024
	*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(cd)
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 1
	goto ah
X:
	cn = *(*int32)(unsafe.Add(a, _consts[53]))
	if cn != 0 {
		goto aS
	}
aT:
	cv = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	m.T0[cv].(func(*base.Module, int32))(m, ac)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto Y
aS:
	co = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	cp = m.T0[co].(func(*base.Module, int32) int32)(m, ac)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = 13710252
	cs = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = cs - cp
	ct = 13710288
	cu = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = cu - 1
	goto aT
Z:
	A = bc
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	cx = *(*int32)(unsafe.Add(a, _consts[53]))
	if cx != 0 {
		goto aV
	}
aW:
	cF = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	m.T0[cF].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if be != 0 {
		A = be
		goto aU
	}
	goto aa
aV:
	cy = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = 13710252
	cC = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = cC - cz
	cD = 13710288
	cE = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = cE - 1
	goto aW
r:
	cP = *(*int32)(unsafe.Add(a, _consts[53]))
	if cP != 0 {
		goto aX
	}
aY:
	cX = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	m.T0[cX].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto e
s:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if cN == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn16238(m, c, g)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto e
ac:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = g
	goto e
aX:
	cQ = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	cR = m.T0[cQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = 13710252
	cU = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = cU - cR
	cV = 13710288
	cW = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = cW - 1
	goto aY
p:
	c7 = *(*int32)(unsafe.Add(a, _consts[53]))
	if c7 != 0 {
		goto aZ
	}
a0:
	df = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	m.T0[df].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto d
q:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if c5 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn16238(m, c, f)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto d
W:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = f
	goto d
aZ:
	c8 = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = 13710252
	dc = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = dc - c9
	dd = 13710288
	de = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = de - 1
	goto a0
}
func Fn17045(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ci, d, C, cj, e, ck, aP, t, V, D, u, j, W, E, aQ int32
	var aR, cl, p, aS, k, X, Y, cm, cn, co, aT, aU, aV, cp, cq, l int32
	var aW, Z, aX, F, aY, aa, G, f, aZ, q, a0, cr, cs, ct, cu, cv int32
	var a1, cw, cx, ab, cy, cz, cA, ac, cB, a2, a3, ad, a4, a5, a6, cC int32
	var a7, ae, a8, a9, af, ag, ah, ba, cD, cE, bb, bc, n, H, bd, cF int32
	var ai, aj, v, ak, be, cG, cH, cI, cJ, c, cK, al, am, cL, bf, I int32
	var cM, J, bg, bh, K, bi, bj, bk, bl, bm, bn, bo, an, bp, bq, br int32
	var bs, L, bt, ao, ap, N, O, aq, bu, cN, r, o, ar, g, bv, cO int32
	var bw, i, bx, w, cP, by, cQ, cR, cS, cT, cU, P, bz, cV, as, cW int32
	var bA, cX, cY, bB, at, bC, cZ, c0, h, au, av, aw, ax, bD, ay, bE int32
	var bF, x, Q, bG, B, az, bH, c1, c2, c3, c4, bI, c5, c6, bJ, c7 int32
	var R, bK, bL, c8, c9, bM, da, aA, db, dc, dd, de, bN, bO, df, dg int32
	var dh, bP, di, dj, aB, bQ, bR, bS, dk, aC, y, S, bT, dl, aD, aE int32
	var bU, bV, bW, aF, aG, bX, bY, bZ, dm, b0, b1, b2, dn, b3, do, b4 int32
	var T, aH, aI, b5, b6, dp, dq, dr, b7, aJ, b8, ds, dt, z, du, dv int32
	var aK int32
	var dw, b9, aL, ca, aM, cb, cc, aN, dx, cd, dy, ce, cf, cg, U, dz int64
	var aO, ch, s, dA int64
	_, _ = cs, c2
	A = 0
	ci = m.G0
	d = ci - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aP = cj + ck*48
	t = aP + 8
	V = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	u = *(*int32)(unsafe.Add(a, uint32(C)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto q
	}
	F = A
r:
	aY = 0
	if D == aY {
		aj = A
		v = aY
		goto g
	}
	aa = 0
	G = *(*int32)(unsafe.Add(a, uint32(D)))
	if G <= aa {
		n = aa
		goto c
	}
	f = aa
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = D + 8 + f<<4
	q = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 10731
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 10732
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a0
	cr = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(cr)
	if q == a0 {
		goto e
	}
	m.StepsLeft = b - 1
	cs = Fn16396(m, d+4, q)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if cu != 0 {
		goto e
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	if cv&2 != 0 {
		n = f
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a1 != 114 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cy != 168 {
		n = f
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cz != cA {
		n = f
		goto c
	}
	ac = int32(*(*int16)(unsafe.Add(a, uint32(ab)+32)))
	*(*uint16)(unsafe.Add(a, uint32(q)+32)) = uint16(ac)
	if ac < 0 {
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a2 = cB + ac&65535*12
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+10)))
	if a3&512 != 0 {
		goto u
	}
	ae = 0
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if a8 == 0 {
		n = f
		goto c
	}
	if ae != 0 {
		goto w
	}
	a9 = 12232624
x:
	af = a8
	ag = a9
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ah == ba {
		goto z
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[59]))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[59]))))
	if cD != cE {
		n = f
		goto c
	}
A:
	bb = 1
	af = af + bb
	ag = ag + bb
	goto y
q:
	W = A
	E = j
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if 0 < aQ {
		goto C
	}
	Z = W
D:
	aX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aX != 0 {
		W = Z
		E = aX
		goto B
	}
	F = Z
	goto r
C:
	aR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(E)+24))
	p = cl
	aS = aQ
	k = W
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = p + 10
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	cm = Y & 65471
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(p+20)))
	if cn != aR {
		l = k
		goto d
	}
	dw = *(*int64)(unsafe.Add(a, uint32(p+32)))
	if dw&l2 != 0 {
		l = k
		goto d
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(p+12))))
	if base.B2i32(co&63487 == 0)|Y&128 != 0 {
		l = k
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	if aT&88 == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV&3 == 0 {
		l = k
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aU)+36))
	if cp != aR {
		l = k
		goto d
	}
	if aT&24 == 0 {
		goto h
	}
	if aV&2 != 0 {
		l = k
		goto d
	}
h:
	cq = Y | 64
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(cq)
	l = k + 1
d:
	aW = aS - 1
	if aW != 0 {
		p = p + 48
		aS = aW
		k = l
		goto E
	}
	Z = l
	goto D
g:
	ak = F*24 + v<<3 + 92
	b9 = base.I64_extend_i32_u(ak)
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if be != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	cI = Fn16244(m, b9)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	c = cI
G:
	if c == 0 {
		goto H
	}
	if ak != 0 {
		goto I
	}
J:
	aL = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aL
	al = c + F<<2 + 92
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al
	am = al + F*12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = am + v<<3
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(V)+28)))
	if cL&128 == 0 {
		goto i
	}
	bf = V + 8
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(bf)))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(I)+55)))
	if cM&3 != 2 {
		bf = I + 20
		goto K
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I)+50)))
	if J == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bh = 0
	if J != 1 {
		goto L
	}
	cb = aL
	bp = bh
M:
	bq = 63
	br = int32(*(*int16)(unsafe.Add(a, uint32(bg+bp<<1))))
	if bq <= br {
		goto N
	}
	bs = br
O:
	cc = int64(1)<<(uint(base.I64_extend_i32_u(bs))%64) | cb
P:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cc
i:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = j
	if j == L {
		goto Q
	}
	ao = 0
	ap = ao
	N = ao
	O = j
	aq = ao
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if 0 < bu {
		goto S
	}
	ax = ap
	bD = N
	ay = aq
T:
	bE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bE != 0 {
		ap = ax
		N = bD
		O = bE
		aq = ay
		goto R
	}
	bF = ax
	x = ay
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if 0 < v {
		goto V
	}
	bL = L
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bL
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	c9 = c8 & 254
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(c9)
	bM = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 1024
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(bM)
	da = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	db = Fn17076(m, da, e, aA)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		goto X
	}
	bN = x & 65535
	bO = d + 4
	m.StepsLeft = b - 1
	df = Fn17091(m, l0, l1, -1, 0, c, bN, bO, d)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if dh != 0 {
		goto Y
	}
	aB = df
Z:
	if aB != 0 {
		z = aB
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = l1 ^ -1
	dx = *(*int64)(unsafe.Add(a, uint32(e)))
	cd = aN & dx
	if cd == 0 {
		goto aa
	}
ab:
	if bQ != 0 {
		goto ac
	}
	aC = 0
	cf = 0
ad:
	cg = 0
	y = aC
	S = aC
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA <= 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = -1
	aD = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(dl+aD*12)+8))
	if bT <= aE {
		goto ag
	}
	bY = j
	bZ = aE
ah:
	dm = *(*int32)(unsafe.Add(a, uint32(bY)+24))
	dz = *(*int64)(unsafe.Add(a, uint32(dm+bZ*48)+32))
	aO = dz & aN
	if uint64(aO) < uint64(U) {
		goto ai
	}
	ch = U
aj:
	if uint64(cg) < uint64(aO) {
		goto ak
	}
	s = U
al:
	b0 = aD + 1
	if b0 != aA {
		U = s
		aD = b0
		goto af
	}
	if s == -1 {
		goto j
	}
	if base.B2i32(s == cd)|base.B2i32(s == cf) != 0 {
		T = 0
		aH = y
		aI = S
		goto k
	}
	b1 = 0
	m.StepsLeft = b - 1
	b2 = Fn17091(m, l0, l1, l1|s, b1, c, x&65535, d+4, b1)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(e)))
	if dA != l1 {
		T = b2
		aH = y
		aI = S
		goto k
	}
	b3 = 1
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if do != 0 {
		goto am
	}
	b4 = b3
an:
	T = b2
	aH = b4
	aI = b3
k:
	if T == 0 {
		cg = s
		y = aH
		S = aI
		goto ae
	}
	z = T
f:
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn17090(m, du, c)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aK = z
l:
	m.G0 = d + 32
	m.StepsLeft = b
	return aK
m:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(C)+40)))
	bd = int32(uint32(H)>>9) & 1
	if H&128 == 0 {
		goto n
	}
	cF = int32(*(*int16)(unsafe.Add(a, uint32(t)+13)))
	if cF < 0 {
		goto n
	}
	ai = bd | 2
o:
	aj = ai
	v = G
	goto g
c:
	if G != n {
		aj = A
		v = 0
		goto g
	}
	goto m
e:
	bc = f + 1
	if bc != G {
		f = bc
		goto s
	}
	goto m
a:
	m.StepsLeft = b
	return 0
t:
	if a1 != 168 {
		n = f
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(q)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cw == cx {
		goto e
	}
	n = f
	goto c
u:
	ad = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.StepsLeft = b - 1
	a4 = Fn18585(m, ad)
	a = m.M
	b = m.StepsLeft
	a5 = a4 + ad
	if a3&4 != 0 {
		goto ao
	}
	a7 = a5
ap:
	ae = a7 + 1
	goto v
ao:
	a6 = 1
	m.StepsLeft = b - 1
	cC = Fn18585(m, a5+a6)
	a = m.M
	b = m.StepsLeft
	a7 = cC + ad + a4 + a6
	goto ap
w:
	a9 = ae
	goto x
z:
	if ah != 0 {
		goto A
	}
	goto e
n:
	if H&64 != 0 {
		ai = base.B2i32(bd == 0)
		goto o
	}
	ai = H << 23 >> 31 & 3
	goto o
F:
	m.StepsLeft = b - 1
	cG = Fn16258(m, be, b9)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	c = cG
	goto G
H:
	m.StepsLeft = b - 1
	Fn16295(m, u, 8395119, 0)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aK = 7
	goto l
I:
	base.MemoryFill(m, c, int32(0), ak)
	goto J
L:
	ca = aL
	K = bg
	bi = bh
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 63
	bk = int32(*(*int16)(unsafe.Add(a, uint32(K))))
	if bj <= bk {
		goto ar
	}
	bl = bk
as:
	bm = 63
	bn = int32(*(*int16)(unsafe.Add(a, uint32(K+2))))
	if bm <= bn {
		goto at
	}
	bo = bn
au:
	aM = int64(1)<<(uint(base.I64_extend_i32_u(bl))%64) | ca | int64(1)<<(uint(base.I64_extend_i32_u(bo))%64)
	an = bi + 2
	if J&65534 != an {
		ca = aM
		K = K + 4
		bi = an
		goto aq
	}
	if J&1 == 0 {
		cc = aM
		goto P
	}
	cb = aM
	bp = an
	goto M
ar:
	bl = bj
	goto as
at:
	bo = bm
	goto au
N:
	bs = bq
	goto O
Q:
	bt = 0
	bF = bt
	x = bt
	goto U
S:
	cN = *(*int32)(unsafe.Add(a, uint32(O)+24))
	r = cN
	o = ap
	ar = N
	g = aq
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(r+10))))
	if bv&64 != 0 {
		goto aw
	}
	au = o
	av = g
ax:
	aw = ar + 1
	if aw < bu+N {
		r = r + 48
		o = au
		ar = aw
		g = av
		goto av
	}
	ax = au
	bD = aw
	ay = av
	goto T
aw:
	cO = *(*int32)(unsafe.Add(a, uint32(r+24)))
	bw = 12
	i = al + o*bw
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(r+bw))))
	w = bx & 16383
	if w == 1 {
		goto ay
	}
	if w == 64 {
		goto az
	}
	if w&384 != 0 {
		goto aA
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(bx)
	if w&60 == 0 {
		h = g
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(r)))
	P = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bz == 176 {
		goto aB
	}
	as = bz
aC:
	if as != 177 {
		goto aD
	}
	bA = P
aE:
	cX = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if cY < 2 {
		h = g
		goto b
	}
	if o < 16 {
		goto aF
	}
	bB = 0
aG:
	at = bB | g
	bC = w - 4
	if bC != 0 {
		goto aH
	}
	c0 = 32
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(c0)
	h = at
b:
	au = o + 1
	av = h
	goto ax
ay:
	if 0 <= base.I32_extend16_s(bv) {
		goto aI
	}
aJ:
	cQ = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(cQ)
	h = g
	goto b
aI:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if o < 32 {
		goto aK
	}
	by = 0
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cP | by
	goto aJ
aK:
	by = int32(1) << (uint(o) % 32)
	goto aL
az:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(r+15))))
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(cR)
	h = g
	goto b
aA:
	if w != 256 {
		cT = 72
		*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(cT)
		h = g
		goto b
	}
	cS = 71
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(cS)
	h = g
	goto b
aB:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	as = cV
	goto aC
aD:
	if as != 139 {
		h = g
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(P)+20))
	bA = cW
	goto aE
aF:
	bB = int32(1) << (uint(o) % 32)
	goto aG
aH:
	if bC != 12 {
		h = at
		goto b
	}
	cZ = 8
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(cZ)
	h = at
	goto b
V:
	Q = D + 16
	bG = v
	B = L
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(Q-8)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 10731
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 10732
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bH
	c1 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(c1)
	if az == bH {
		R = B
		goto p
	}
	m.StepsLeft = b - 1
	c2 = Fn16396(m, d+4, az)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if c4 != 0 {
		R = B
		goto p
	}
	bI = am + B<<3
	c5 = int32(*(*int16)(unsafe.Add(a, uint32(az)+32)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = c5
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bJ = 1
	c7 = c6 & bJ
	*(*uint8)(unsafe.Add(a, uint32(bI)+4)) = uint8(c7)
	R = B + bJ
p:
	bK = bG - 1
	if bK != 0 {
		Q = Q + 16
		bG = bK
		B = R
		goto aM
	}
	bL = R
	goto W
X:
	dd = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn17090(m, dd, c)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aK = 7
	goto l
Y:
	bP = 0
	m.StepsLeft = b - 1
	di = Fn17091(m, l0, l1, -1, bP, c, bN, bO, bP)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aB = di
	goto Z
aa:
	bR = 0
	if bQ == bR {
		z = bR
		goto f
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	bS = Fn17091(m, l0, l1, -1, 1, c, x&65535, d+4, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if bS != 0 {
		z = bS
		goto f
	}
	dy = *(*int64)(unsafe.Add(a, uint32(e)))
	ce = dy & aN
	aC = base.B2i32(ce == 0)
	cf = ce
	goto ad
aN:
	b5 = 0
	if S == b5 {
		goto aO
	}
	aJ = b5
	b8 = y
aP:
	if aJ|b8 != 0 {
		z = aJ
		goto f
	}
	m.StepsLeft = b - 1
	ds = Fn17091(m, l0, l1, l1, 1, c, x&65535, d+4, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	z = ds
	goto f
j:
	goto aN
ag:
	bU = j
	bV = bT
	bW = aE
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = bW - bV
	aG = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if bX <= aF {
		bU = aG
		bV = bX
		bW = aF
		goto aQ
	}
	bY = aG
	bZ = aF
	goto ah
ai:
	ch = aO
	goto aj
ak:
	s = ch
	goto al
am:
	b4 = y
	goto an
aO:
	b6 = 0
	m.StepsLeft = b - 1
	dp = Fn17091(m, l0, l1, l1, b6, c, x&65535, d+4, b6)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dr != 0 {
		goto aR
	}
	b7 = 1
aS:
	aJ = dp
	b8 = b7
	goto aP
aR:
	b7 = y
	goto aS
}
func Fn17057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ai, d, aj, g, e, D, b, a2, t, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, ak, al, bg, v, u, bh, bi, o, p, bj int32
	var bk, bl, R, bm, am, an, ao, ap, aq, bn, ar, as, at, au, av, bo int32
	var q, h, aw, bp, bq, br, bs, w, ax, ay, S, bt, bu, bv, bw, x int32
	var az, T, bx, by, bz, bA, y, bB, aA, bC, bD, bE, bF, z, aB, aC int32
	var U, bG, bH, bI, bJ, A, V, bK, W, bL, bM, bN, bO, X, E, Y int32
	var Z, bP, bQ, bR, bS, F, bT, bU, aa, G, bV, aD, ab, bW, bX, bY int32
	var bZ, H, b0, b1, f, r, I, b2, b3, aE, b4, b5, b6, J, K, b7 int32
	var b8, j, aF, b9, ca, cb, cc, B, aG, L, cd, ac, ce, cf, aH, aI int32
	var cg, ch, ci, cj, C, aJ, ad, ae, ck, aK, cl, cm, cn, N, aL, co int32
	var O, cp, af, s, aM, aN, k, aO, aP, cq, aQ, aR, aS, cr, aT, aU int32
	var aV, i, l, cs, ct, cu, ag, cv, cw, n, ah, cx, aW, cy, cz, cA int32
	var P, aX, aY, aZ, Q, cB, cC, cD, cE, cF, a0 int32
	var a1 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = be, bq, bu, by, bD, bH, bQ, bX, b4, ca, ch, cl, cy
	ai = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+64))
	g = aj - 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 2 {
		goto n
	}
o:
	if l2 <= 0 {
		u = ai
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 90 {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bd <= t {
		goto q
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t + ak
	al = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = t*20 + bg
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(v))) = 60
	u = al
h:
	if l1 != 1 {
		o = u
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if bh != 0 {
		o = u
		goto f
	}
	m.StepsLeft = c - 1
	Fn17054(m, l0, 0)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	o = u
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l2 == 0 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if bj != bk {
		goto d
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bl != 90 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if R == 0 {
		goto r
	}
	an = R - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(an)
	ao = d + 132
	ap = an & 255
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap<<2)))
	if ap != 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ar = bn
	as = aq
t:
	at = ar + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = at
	q = at
	h = as
u:
	if l1 == 2 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bB == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bC <= p {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p + 1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = bF + p*20
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(z))) = 136
x:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bG <= U {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = bJ + U*20
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(A))) = 58
g:
	if h == 0 {
		goto i
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(V) {
		goto i
	}
	bK = V + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(d+V<<2)+132)) = h
i:
	if q == 0 {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(W) {
		goto d
	}
	bL = W + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(d+W<<2)+132)) = q
d:
	switch l1 - 1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if bV != 0 {
		goto B
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = c - 1
	Fn17103(m, l0, e, G, 0, b0)
	a = m.M
	c = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	f = G
	r = aa
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 != b2 {
		j = I
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b3 <= I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = b6 + I*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J))) = 131
D:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K <= 0 {
		j = K
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b8 = 2
	*(*uint16)(unsafe.Add(a, uint32(b7+K*20-18))) = uint16(b8)
	j = K
j:
	if l3 != 0 {
		goto E
	}
	aH = j + 1
	aI = aH + base.B2i32(D != 77)
	cg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cg <= j {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	cj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = cj + j*20
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(C))) = 39
G:
	ad = 0
	if D == 77 {
		n = ad
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ck <= ae {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae + 1
	cn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = cn + ae*20
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(N))) = 9
	s = ad
k:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aM == 0 {
		goto I
	}
	k = *(*int32)(unsafe.Add(a, uint32(aM)))
	switch k {
	case 0:
		i = k
		l = k
		goto e
	case 1:
		goto J
	default:
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if k <= aT {
		goto K
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aV + k
	i = aV + 1
	l = k
e:
	m.StepsLeft = c - 1
	Fn17102(m, l0, f, i)
	a = m.M
	c = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = c - 1
	Fn17056(m, d, ct, i, r, p)
	a = m.M
	c = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if l == 1 {
		goto L
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if l <= cw {
		n = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	n = s
c:
	if o == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cx <= ah {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 1
	cA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = cA + ah*20
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(P))) = 9
l:
	aY = 0
	aZ = aY - aj
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(Q)+64))
	cC = *(*int32)(unsafe.Add(a, uint32(Q)+68))
	if cB+cC < aY {
		goto N
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(cE+aZ<<2))) = cF
	a0 = n
O:
	m.StepsLeft = c
	return a0
n:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if a2 == 91 {
		a0 = ai
		goto O
	}
	goto o
p:
	if l1 == 2 {
		goto P
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = c - 1
	Fn17058(m, l0, 55, ba, l2, bb, g)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	u = t
	goto h
P:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if a3 == 87 {
		goto Q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = c - 1
	Fn17058(m, l0, 58, a7, l2, a8, g)
	a = m.M
	c = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	o = t
	goto f
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = c - 1
	Fn17058(m, l0, 56, a4, l2, a5, g)
	a = m.M
	c = m.StepsLeft
	a6 = m.ExcPending
	if a6 == 0 {
		o = t
		goto f
	}
a:
	m.StepsLeft = c
	return 0
q:
	m.StepsLeft = c - 1
	be = Fn16410(m, b, 60, l2, g, 1)
	a = m.M
	c = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	u = 0
	goto h
s:
	au = 2
	av = R - au
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(av)
	bo = *(*int32)(unsafe.Add(a, uint32(ao+av&255<<(uint(au)%32))))
	q = bo
	h = aq
	goto u
r:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+48))
	am = bm + 1
	ar = am
	as = am
	goto t
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bp <= p {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p + 1
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = bs + p*20
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(w))) = 136
S:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bt <= S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S + 1
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = bw + S*20
	az = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(x))) = 136
U:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bx <= T {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T + 1
	bA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	y = bA + T*20
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(y))) = 58
	goto g
R:
	m.StepsLeft = c - 1
	bq = Fn16410(m, b, 136, aw, h, 0)
	a = m.M
	c = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto S
T:
	m.StepsLeft = c - 1
	bu = Fn16410(m, b, 136, ay, q, 0)
	a = m.M
	c = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto U
V:
	m.StepsLeft = c - 1
	by = Fn16410(m, b, 58, q, g, h)
	a = m.M
	c = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto g
w:
	m.StepsLeft = c - 1
	bD = Fn16410(m, b, 136, aA, h, 0)
	a = m.M
	c = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = c - 1
	bH = Fn16410(m, b, 58, aC, g, h)
	a = m.M
	c = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto g
A:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if Y != 0 {
		goto W
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = c - 1
	Fn17103(m, l0, e, E, 1, bT)
	a = m.M
	c = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	f = E
	r = X
	goto b
z:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = c - 1
	Fn17055(m, l0)
	a = m.M
	c = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	f = bN
	r = bM
	goto b
W:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(bP <= Z) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z + 1
		bS = *(*int32)(unsafe.Add(a, uint32(b)+104))
		F = bS + Z*20
		*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 1
		*(*int32)(unsafe.Add(a, uint32(F)+4)) = Y
		*(*int32)(unsafe.Add(a, uint32(F))) = 87
		f = E
		r = X
		goto b
	}
	m.StepsLeft = c - 1
	bQ = Fn16410(m, b, 87, Y, 1, 0)
	a = m.M
	c = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	f = E
	r = X
	goto b
B:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(bW <= ab) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 1
		bZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
		H = bZ + ab*20
		*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 1
		*(*int32)(unsafe.Add(a, uint32(H)+4)) = aD
		*(*int32)(unsafe.Add(a, uint32(H))) = 87
		f = G
		r = aa
		goto b
	}
	m.StepsLeft = c - 1
	bX = Fn16410(m, b, 87, aD, 1, 0)
	a = m.M
	c = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	f = G
	r = aa
	goto b
C:
	aE = 0
	m.StepsLeft = c - 1
	b4 = Fn16410(m, b, 131, f, aE, aE)
	a = m.M
	c = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto D
m:
	if D == 77 {
		n = af
		goto c
	}
	s = af
	goto k
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L + 1
	co = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = co + L*20
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(O)+1)) = a1
	cp = 9
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cp)
	*(*int64)(unsafe.Add(a, uint32(O)+9)) = a1
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 0
	af = L
	goto m
E:
	aF = j + 2
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b9 <= j {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j + 1
	cc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	B = cc + j*20
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(B))) = 39
Z:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L < cd {
		goto X
	}
	ac = 0
	m.StepsLeft = c - 1
	ce = Fn16410(m, b, 9, ac, ac, ac)
	a = m.M
	c = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	af = ce
	goto m
Y:
	m.StepsLeft = c - 1
	ca = Fn16410(m, b, 39, f, aF, 0)
	a = m.M
	c = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto Z
F:
	m.StepsLeft = c - 1
	ch = Fn16410(m, b, 39, f, aI, 0)
	a = m.M
	c = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto G
H:
	aK = 0
	m.StepsLeft = c - 1
	cl = Fn16410(m, b, 9, aK, g, aK)
	a = m.M
	c = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	s = ad
	goto k
I:
	aN = 0
	i = aN
	l = aN
	goto e
J:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if aO != 0 {
		aR = 1
		aS = aO - aR
		*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aS)
		cr = *(*int32)(unsafe.Add(a, uint32(d+aS&255<<2)+132))
		i = cr
		l = aR
		goto e
	}
	aP = 1
	cq = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aQ = cq + aP
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aQ
	i = aQ
	l = aP
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aT - k
	aU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aU + k
	i = aU
	l = k
	goto e
L:
	if i == 0 {
		n = s
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(ag) {
		n = s
		goto c
	}
	cv = ag + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(cv)
	*(*int32)(unsafe.Add(a, uint32(d+ag<<2)+132)) = i
	n = s
	goto c
M:
	aW = 0
	m.StepsLeft = c - 1
	cy = Fn16410(m, b, 9, aW, o, aW)
	a = m.M
	c = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto l
N:
	m.StepsLeft = c - 1
	Fn16954(m, Q, b, aZ)
	a = m.M
	c = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.StepsLeft = c
	return n
}
func Fn17105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aB, c, k, W, X, Y, Z, aC, aD, aa, g, aE, r, aF, i int32
	var aG, ab, u, ac, aH, E, aI, aJ, aK, aL, F, aM, aN, aO, ad, aP int32
	var ae, af, aQ, aR, G, d, h, aS, o, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, H, ag, bd int32
	var be, bf, ah, ai, v, bg, bh, bi, bj, bk, I, bl, w, bm, x, aj int32
	var j, e, J, f, bn, ak, al, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, am, an, bz, bA, ao, bB, bC, K, bD, L, bE, bF, bG, y int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, N int32
	var bW, O, bX, bY, bZ, z, b0, b1, b2, b3, ap, aq, b4, b5, ar, b6 int32
	var P, b7, Q, b8, b9, ca, A, cb, cc, R, cd, ce, cf, cg, ch, as int32
	var at, B, ci, cj, ck, cl, cm, S, cn, T, co, cp, cq, C, cr, cs int32
	var ct, au, cu, l, p, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, av, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, n, q, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, D int32
	var U, V, s, aw, ax, ay, az, aA, df int64
	_, _, _, _, _, _, _, _, _, _, _, _ = a5, a7, bq, bE, bX, b8, cf, co, cG, cI, c8, da
	t = 0
	aB = m.G0
	c = aB - 400
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = -1
	X = l0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = W + 1
	Z = *(*int32)(unsafe.Add(a, uint32(X)+164))
	if Z != 0 {
		W = Y
		X = Z
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+168))
	if aC <= Y {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	g = Fn16258(m, k, 24)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if g == 0 {
		goto p
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(g))) = U
	if aa != 0 {
		goto q
	}
	r = l0
r:
	aF = *(*int32)(unsafe.Add(a, uint32(r)+120))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(r)+120)) = g
	m.StepsLeft = b - 1
	i = Fn16258(m, k, 28)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if i == 0 {
		goto s
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = u
	V = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(i))) = V
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	ac = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ac)+228))
	*(*int32)(unsafe.Add(a, uint32(ac)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aH
	E = c + 32
	base.MemoryFill(m, E|4, u, int32(128))
	base.MemoryFill(m, c+236, u, int32(100))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	aI = *(*int32)(unsafe.Add(a, uint32(k)+280))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+280)) = E
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if aJ != 0 {
		goto t
	}
	F = u
u:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+364)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+348)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+340)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = s
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(aM)
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	*(*uint8)(unsafe.Add(a, uint32(c)+54)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aO
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = ad
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+57)) = uint8(aP)
	ae = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = ae
	if F == 0 {
		goto v
	}
	G = ad
	d = F
w:
	if G == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	m.StepsLeft = b - 1
	h = Fn16394(m, k, 8510923, c+16)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+83)))
	if aT != 0 {
		goto x
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+108))
	H = bb + bc*20
	ag = H - 19
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bd != 0 {
		goto y
	}
	if h == 0 {
		goto b
	}
	bf = 249
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(H-4))) = h
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ah == 0 {
		x = t
		goto g
	}
	ai = 0
	m.StepsLeft = b - 1
	v = Fn16828(m, k, ah, ai, ai)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if bh != 0 {
		w = t
		goto h
	}
	m.StepsLeft = b - 1
	bi = Fn16819(m, c+336, v)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		w = t
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+96))
	I = bk - 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = I
	m.StepsLeft = b - 1
	Fn16890(m, c+32, v, I, 16)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	w = I
h:
	if v == 0 {
		x = w
		goto g
	}
	m.StepsLeft = b - 1
	Fn16239(m, k, v)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	x = w
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aj != 0 {
		goto z
	}
A:
	if x == 0 {
		goto i
	}
	at = x ^ -1
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(B)+64))
	cj = *(*int32)(unsafe.Add(a, uint32(B)+68))
	if ci+cj < 0 {
		goto B
	}
	cl = *(*int32)(unsafe.Add(a, uint32(B)+72))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(cl+at<<2))) = cm
i:
	S = *(*int32)(unsafe.Add(a, uint32(d)+108))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if cn <= S {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = S + 1
	cq = *(*int32)(unsafe.Add(a, uint32(d)+104))
	C = cq + S*20
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(C)+1)) = aA
	cr = 71
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cr)
	*(*int64)(unsafe.Add(a, uint32(C)+9)) = aA
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
D:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cs == 0 {
		goto E
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if p == 0 {
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p)+364))
	if uint32(cv) <= uint32(l) {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(p)+356))
	if uint32(cw) <= uint32(l) {
		goto F
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)+360))
	if uint32(l) < uint32(cy) {
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)+344))
	*(*int32)(unsafe.Add(a, uint32(l))) = cz
	*(*int32)(unsafe.Add(a, uint32(p)+344)) = l
e:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	av = cM
G:
	if av == 0 {
		goto H
	}
I:
	df = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_rotl(df, int64(32))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = l1
	cR = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cR
	m.StepsLeft = b - 1
	Fn16236(m, d)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn16313(m, c+32)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	D = g
f:
	m.G0 = c + 400
	m.StepsLeft = b
	return D
o:
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8547298, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		D = t
		goto f
	}
a:
	m.StepsLeft = b
	return 0
p:
	D = 0
	goto f
q:
	r = aa
	goto r
s:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ab
	D = ab
	goto f
t:
	m.StepsLeft = b - 1
	Fn16295(m, E, 8395119, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	F = aL
	goto u
J:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cT == 0 {
		goto K
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if q == 0 {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(q)+364))
	if uint32(cX) <= uint32(n) {
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(q)+356))
	if uint32(cY) <= uint32(n) {
		goto L
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+360))
	if uint32(n) < uint32(c0) {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+344))
	*(*int32)(unsafe.Add(a, uint32(n))) = c1
	*(*int32)(unsafe.Add(a, uint32(q)+344)) = n
	goto d
v:
	m.StepsLeft = b - 1
	af = Fn16397(m, ae)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if af == 0 {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = aR
	d = af
	goto w
x:
	if h == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)+364))
	if uint32(aU) <= uint32(h) {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+356))
	if uint32(aV) <= uint32(h) {
		goto N
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)+360))
	if !(uint32(h) < uint32(aX)) {
		aY = *(*int32)(unsafe.Add(a, uint32(o)+344))
		*(*int32)(unsafe.Add(a, uint32(h))) = aY
		*(*int32)(unsafe.Add(a, uint32(o)+344)) = h
		goto b
	}
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+536))
	if aZ != 0 {
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[53]))
	if a1 != 0 {
		goto P
	}
Q:
	a9 = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
N:
	aW = *(*int32)(unsafe.Add(a, uint32(o)+352))
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	*(*int32)(unsafe.Add(a, uint32(o)+352)) = h
	goto b
O:
	m.StepsLeft = b - 1
	Fn16238(m, o, h)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
P:
	a2 = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = 13710252
	a6 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = a6 - a3
	a7 = 13710288
	a8 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = a8 - 1
	goto Q
y:
	m.StepsLeft = b - 1
	Fn16400(m, d, H-20, h, -7)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
z:
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	J = c + 376
	f = aj
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 != 11 {
		goto S
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	ak = bn
T:
	*(*uint8)(unsafe.Add(a, uint32(c)+58)) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if al != 0 {
		goto U
	}
V:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bs - 128 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	default:
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	R = Fn16846(m, j, cc, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = az
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	ce = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+372)) = uint8(ce)
	m.StepsLeft = b - 1
	cf = Fn16757(m, c+32, R, c+372)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if R == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn16640(m, j, R, 1)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
c:
	as = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if as != 0 {
		f = as
		goto R
	}
	goto A
S:
	ak = l3
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	m.StepsLeft = b - 1
	bo = Fn16394(m, j, 8514977, c)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bq = Fn16806(m, e, 188, 2147483647, 1, 0, bo, -7)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto V
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	b2 = Fn16959(m, j, b1, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ap != 0 {
		goto Z
	}
	ar = 0
aa:
	m.StepsLeft = b - 1
	Fn16771(m, c+32, b2, ar)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+108))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if b7 <= P {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = P + 1
	ca = *(*int32)(unsafe.Add(a, uint32(e)+104))
	A = ca + P*20
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(A)+1)) = ay
	cb = 132
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cb)
	*(*int64)(unsafe.Add(a, uint32(A)+9)) = ay
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	goto c
W:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	bJ = Fn16959(m, j, bI, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	bM = Fn16846(m, j, bL, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	bP = Fn17007(m, j, bO)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	bT = Fn17111(m, j, bS)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16776(m, c+32, bJ, bM, bP, bR, bT)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+108))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if bW <= N {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = N + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	z = bZ + N*20
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(z)+1)) = ax
	b0 = 132
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(b0)
	*(*int64)(unsafe.Add(a, uint32(z)+9)) = ax
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	goto c
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	bu = Fn16959(m, j, bt, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	bx = Fn16847(m, j, bw, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if am != 0 {
		goto ad
	}
	ao = 0
ae:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	m.StepsLeft = b - 1
	Fn16774(m, c+32, bu, bx, ao, bB, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+108))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if bD <= K {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = K + 1
	bG = *(*int32)(unsafe.Add(a, uint32(e)+104))
	y = bG + K*20
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(y)+1)) = aw
	bH = 132
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bH)
	*(*int64)(unsafe.Add(a, uint32(y)+9)) = aw
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	goto c
ad:
	an = 0
	m.StepsLeft = b - 1
	bz = Fn16828(m, j, am, an, an)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ao = bz
	goto ae
af:
	L = 0
	m.StepsLeft = b - 1
	bE = Fn16410(m, e, 132, L, L, L)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto c
ac:
	O = 0
	m.StepsLeft = b - 1
	bX = Fn16410(m, e, 132, O, O, O)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto c
Z:
	aq = 0
	m.StepsLeft = b - 1
	b4 = Fn16828(m, j, ap, aq, aq)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ar = b4
	goto aa
ab:
	Q = 0
	m.StepsLeft = b - 1
	b8 = Fn16410(m, e, 132, Q, Q, Q)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto c
B:
	m.StepsLeft = b - 1
	Fn16954(m, B, d, at)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto i
C:
	T = 0
	m.StepsLeft = b - 1
	co = Fn16410(m, d, 71, T, T, T)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto D
E:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ct
	au = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = au
	cu = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cu
	av = au
	goto G
j:
	cC = *(*int32)(unsafe.Add(a, _consts[53]))
	if cC != 0 {
		goto ag
	}
ah:
	cK = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	m.T0[cK].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto e
k:
	cA = *(*int32)(unsafe.Add(a, uint32(p)+536))
	if cA == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn16238(m, p, l)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto e
F:
	cx = *(*int32)(unsafe.Add(a, uint32(p)+352))
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	*(*int32)(unsafe.Add(a, uint32(p)+352)) = l
	goto e
ag:
	cD = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	cE = m.T0[cD].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = 13710252
	cH = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = cH - cE
	cI = 13710288
	cJ = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = cJ - 1
	goto ah
H:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+104))
	m.StepsLeft = b - 1
	Fn16415(m, d, r+96)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = cN
	cP = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cP
	goto I
K:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cW
	goto d
l:
	c4 = *(*int32)(unsafe.Add(a, _consts[53]))
	if c4 != 0 {
		goto ai
	}
aj:
	dc = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	m.T0[dc].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto d
m:
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+536))
	if c2 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn16238(m, q, n)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto d
L:
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+352))
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ
	*(*int32)(unsafe.Add(a, uint32(q)+352)) = n
	goto d
ai:
	c5 = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	c6 = m.T0[c5].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = 13710252
	c9 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = c9 - c6
	da = 13710288
	db = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = db - 1
	goto aj
}
