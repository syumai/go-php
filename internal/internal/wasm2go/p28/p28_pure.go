package p28

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p22"
	"unsafe"
)

func Fn1536(m *base.Module, l0 int32, l1 int32) {
	ao := m.StepsLeft
	d := m.M
	var du, e, dk, ap, j, by, aq, k, dl, dm, l, ar, bz, n, bA, dn int32
	var c, o, as, bB, bC, p, q, at, do, r, au, bD, s, t, u, av int32
	var v, w, bE, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, aw, am, an, ax, ay int32
	var az, aA, aB, bF, bG, bH, bI, bJ, dp, dq, dr, a, f, bK, b, aC int32
	var aD, bL, aE, bM, bN, aF, aG, bO, bP, aH, aI, bQ, aJ, bR, bS, aK int32
	var aL, bT, bU, aM, aN, bV, aO, bW, bX, aP, aQ, bY, bZ, aR, aS, aT int32
	var b0, b1, b2, b3, b4, b5, g, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, aU, aV, cG, aW, h int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, cH, bx, cI, cJ, i, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, ds, di, dj, dt int32
	du = m.G0
	e = du + -64
	m.G0 = e
	dk = *(*int32)(unsafe.Add(d, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	by = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(d, uint32(l0)))
	k = 0
	for {
		ao--
		if ao < 0 {
			ao = base.StepsOut(m, ao)
		}
		if k != 64 {
			dl = *(*int32)(unsafe.Add(d, uint32(l1+k)))
			dm = 16711935
			*(*int32)(unsafe.Add(d, uint32(k+e))) = base.I32_rotr(dl&dm, int32(8)) | base.I32_rotr(dl, int32(24))&dm
			k = k + 4
			continue
		}
		break
		break
	}
	l = *(*int32)(unsafe.Add(d, uint32(e)+56))
	ar = *(*int32)(unsafe.Add(d, uint32(e)+32))
	bz = *(*int32)(unsafe.Add(d, uint32(e)+24))
	n = *(*int32)(unsafe.Add(d, uint32(e)+52))
	bA = *(*int32)(unsafe.Add(d, uint32(e)+8))
	dn = *(*int32)(unsafe.Add(d, uint32(e)))
	c = 1
	o = base.I32_rotl(n^(bA^dn^ar), c)
	as = *(*int32)(unsafe.Add(d, uint32(e)+44))
	bB = *(*int32)(unsafe.Add(d, uint32(e)+20))
	bC = *(*int32)(unsafe.Add(d, uint32(e)+12))
	p = base.I32_rotl(o^(as^(bB^bC)), c)
	q = base.I32_rotl(l^(ar^bz)^p, c)
	at = *(*int32)(unsafe.Add(d, uint32(e)+36))
	do = *(*int32)(unsafe.Add(d, uint32(e)+4))
	r = base.I32_rotl(at^(bC^do)^l, c)
	au = *(*int32)(unsafe.Add(d, uint32(e)+48))
	bD = *(*int32)(unsafe.Add(d, uint32(e)+16))
	s = base.I32_rotl(r^(au^(bz^bD)), c)
	t = base.I32_rotl(at^as^r^q, c)
	u = base.I32_rotl(t^(l^au^s), c)
	av = *(*int32)(unsafe.Add(d, uint32(e)+40))
	v = *(*int32)(unsafe.Add(d, uint32(e)+60))
	w = base.I32_rotl(v^(bA^bD^av), c)
	bE = *(*int32)(unsafe.Add(d, uint32(e)+28))
	x = base.I32_rotl(w^(bE^bB^n), c)
	y = base.I32_rotl(av^ar^o^x, c)
	z = base.I32_rotl(y^(n^as^p), c)
	A = base.I32_rotl(z^(l^o^q), c)
	B = base.I32_rotl(A^(p^r^t), c)
	C = base.I32_rotl(q^s^u^B, c)
	D = base.I32_rotl(at^bE^v^s, c)
	E = base.I32_rotl(D^(av^au^w), c)
	F = base.I32_rotl(r^v^D^u, c)
	G = base.I32_rotl(E^(s^w)^F, c)
	H = base.I32_rotl(t^D^F^C, c)
	I = base.I32_rotl(H^(u^E^G), c)
	J = base.I32_rotl(n^v^x^E, c)
	K = base.I32_rotl(J^(o^w^y), c)
	L = base.I32_rotl(K^(p^x^z), c)
	N = base.I32_rotl(L^(q^y^A), c)
	O = base.I32_rotl(N^(t^z^B), c)
	P = base.I32_rotl(O^(u^A^C), c)
	Q = base.I32_rotl(P^(B^F^H), c)
	R = base.I32_rotl(C^G^I^Q, c)
	S = base.I32_rotl(x^D^J^G, c)
	T = base.I32_rotl(S^(y^E^K), c)
	U = base.I32_rotl(F^J^S^I, c)
	V = base.I32_rotl(T^(G^K)^U, c)
	W = base.I32_rotl(H^S^U^R, c)
	X = base.I32_rotl(W^(I^T^V), c)
	Y = base.I32_rotl(z^J^L^T, c)
	Z = base.I32_rotl(Y^(A^K^N), c)
	aa = base.I32_rotl(Z^(B^L^O), c)
	ab = base.I32_rotl(aa^(C^N^P), c)
	ac = base.I32_rotl(ab^(H^O^Q), c)
	ad = base.I32_rotl(ac^(I^P^R), c)
	ae = base.I32_rotl(ad^(Q^U^W), c)
	af = base.I32_rotl(R^V^X^ae, c)
	*(*int32)(unsafe.Add(d, uint32(e))) = af
	ag = base.I32_rotl(L^S^Y^V, c)
	ah = base.I32_rotl(N^T^Z^ag, c)
	ai = base.I32_rotl(ah^(O^Y^aa), c)
	aj = base.I32_rotl(U^Y^ag^X, c)
	ak = base.I32_rotl(aj^(V^Z^ah), c)
	al = base.I32_rotl(ag^aa^ai^ak, c)
	*(*int32)(unsafe.Add(d, uint32(e)+4)) = al
	aw = base.I32_rotl(W^ag^aj^af, c)
	*(*int32)(unsafe.Add(d, uint32(e)+12)) = aw
	am = base.I32_rotl(P^Z^ab^ai, c)
	an = base.I32_rotl(am^(Q^aa^ac), c)
	ax = base.I32_rotl(an^(R^ab^ad), c)
	*(*int32)(unsafe.Add(d, uint32(e)+8)) = ax
	ay = base.I32_rotl(ab^ah^am^al, c)
	*(*int32)(unsafe.Add(d, uint32(e)+16)) = ay
	az = base.I32_rotl(W^ac^ae^ax, c)
	*(*int32)(unsafe.Add(d, uint32(e)+20)) = az
	aA = base.I32_rotl(ac^ai^an^ay, c)
	*(*int32)(unsafe.Add(d, uint32(e)+28)) = aA
	aB = base.I32_rotl(X^ah^ak^aw, c)
	*(*int32)(unsafe.Add(d, uint32(e)+24)) = aB
	bF = base.I32_rotl(X^ad^af^az, c)
	*(*int32)(unsafe.Add(d, uint32(e)+32)) = bF
	bG = base.I32_rotl(ai^aj^al^aB, c)
	*(*int32)(unsafe.Add(d, uint32(e)+36)) = bG
	bH = base.I32_rotl(ae^aj^aw^bF, c)
	*(*int32)(unsafe.Add(d, uint32(e)+44)) = bH
	bI = base.I32_rotl(ad^am^ax^aA, c)
	*(*int32)(unsafe.Add(d, uint32(e)+40)) = bI
	bJ = base.I32_rotl(ak^am^ay^bG, c)
	*(*int32)(unsafe.Add(d, uint32(e)+48)) = bJ
	dp = base.I32_rotl(al^an^aA^bJ, c)
	*(*int32)(unsafe.Add(d, uint32(e)+60)) = dp
	dq = base.I32_rotl(af^ak^aB^bH, c)
	*(*int32)(unsafe.Add(d, uint32(e)+56)) = dq
	dr = base.I32_rotl(ae^an^az^bI, c)
	*(*int32)(unsafe.Add(d, uint32(e)+52)) = dr
	a = 5
	f = 1518500249
	bK = dn + (base.I32_rotl(aq, a) + dk + ((ap^j)&by ^ ap)) + f
	b = 30
	aC = base.I32_rotl(bK, b)
	aD = base.I32_rotl(by, b)
	bL = do + (ap + ((aD^j)&aq ^ j)) + base.I32_rotl(bK, a) + f
	aE = base.I32_rotl(aq, b)
	bM = bA + j + (bK&(aD^aE) ^ aD) + base.I32_rotl(bL, a) + f
	bN = bC + aD + (bL&(aC^aE) ^ aE) + base.I32_rotl(bM, a) + f
	aF = base.I32_rotl(bM, b)
	aG = base.I32_rotl(bL, b)
	bO = aE + bD + (bM&(aC^aG) ^ aC) + base.I32_rotl(bN, a) + f
	bP = bB + aC + (bN&(aF^aG) ^ aG) + base.I32_rotl(bO, a) + f
	aH = base.I32_rotl(bP, b)
	aI = base.I32_rotl(bN, b)
	bQ = aG + bz + (bO&(aF^aI) ^ aF) + base.I32_rotl(bP, a) + f
	aJ = base.I32_rotl(bO, b)
	bR = aF + bE + (bP&(aJ^aI) ^ aI) + base.I32_rotl(bQ, a) + f
	bS = ar + aI + (bQ&(aH^aJ) ^ aJ) + base.I32_rotl(bR, a) + f
	aK = base.I32_rotl(bR, b)
	aL = base.I32_rotl(bQ, b)
	bT = aJ + at + (bR&(aL^aH) ^ aH) + base.I32_rotl(bS, a) + f
	bU = av + aH + (bS&(aK^aL) ^ aL) + base.I32_rotl(bT, a) + f
	aM = base.I32_rotl(bU, b)
	aN = base.I32_rotl(bS, b)
	bV = aL + as + (bT&(aN^aK) ^ aK) + base.I32_rotl(bU, a) + f
	aO = base.I32_rotl(bT, b)
	bW = aK + au + (bU&(aO^aN) ^ aN) + base.I32_rotl(bV, a) + f
	bX = n + aN + (bV&(aM^aO) ^ aO) + base.I32_rotl(bW, a) + f
	aP = base.I32_rotl(bW, b)
	aQ = base.I32_rotl(bV, b)
	bY = l + aO + (bW&(aM^aQ) ^ aM) + base.I32_rotl(bX, a) + f
	bZ = v + aM + (bX&(aP^aQ) ^ aQ) + base.I32_rotl(bY, a) + f
	aR = base.I32_rotl(bZ, b)
	aS = base.I32_rotl(bY, b)
	aT = base.I32_rotl(bX, b)
	b0 = o + aQ + (bY&(aT^aP) ^ aP) + base.I32_rotl(bZ, a) + f
	b1 = r + aP + (bZ&(aS^aT) ^ aT) + base.I32_rotl(b0, a) + f
	b2 = base.I32_rotl(b1, b)
	b3 = base.I32_rotl(b0, b)
	b4 = aT + w + (b0&(aR^aS) ^ aS) + base.I32_rotl(b1, a) + f
	b5 = aS + p + (b1&(aR^b3) ^ aR) + base.I32_rotl(b4, a) + f
	g = 1859775393
	b6 = s + aR + (b2 ^ b3 ^ b4) + base.I32_rotl(b5, a) + g
	b7 = base.I32_rotl(b6, b)
	b8 = base.I32_rotl(b5, b)
	b9 = base.I32_rotl(b4, b)
	ca = b3 + x + (b9 ^ b2 ^ b5) + base.I32_rotl(b6, a) + g
	cb = q + b2 + (b8 ^ b9 ^ b6) + base.I32_rotl(ca, a) + g
	cc = base.I32_rotl(cb, b)
	cd = base.I32_rotl(ca, b)
	ce = b9 + D + (b8 ^ b7 ^ ca) + base.I32_rotl(cb, a) + g
	cf = b8 + y + (b7 ^ cd ^ cb) + base.I32_rotl(ce, a) + g
	cg = t + b7 + (cc ^ cd ^ ce) + base.I32_rotl(cf, a) + g
	ch = base.I32_rotl(cg, b)
	ci = base.I32_rotl(cf, b)
	cj = base.I32_rotl(ce, b)
	ck = cd + E + (cj ^ cc ^ cf) + base.I32_rotl(cg, a) + g
	cl = cc + z + (ci ^ cj ^ cg) + base.I32_rotl(ck, a) + g
	cm = base.I32_rotl(cl, b)
	cn = base.I32_rotl(ck, b)
	co = cj + u + (ci ^ ch ^ ck) + base.I32_rotl(cl, a) + g
	cp = ci + J + (ch ^ cn ^ cl) + base.I32_rotl(co, a) + g
	cq = A + ch + (cm ^ cn ^ co) + base.I32_rotl(cp, a) + g
	cr = base.I32_rotl(cq, b)
	cs = base.I32_rotl(cp, b)
	ct = base.I32_rotl(co, b)
	cu = cn + F + (ct ^ cm ^ cp) + base.I32_rotl(cq, a) + g
	cv = cm + K + (cs ^ ct ^ cq) + base.I32_rotl(cu, a) + g
	cw = base.I32_rotl(cv, b)
	cx = base.I32_rotl(cu, b)
	cy = ct + B + (cs ^ cr ^ cu) + base.I32_rotl(cv, a) + g
	cz = cs + G + (cr ^ cx ^ cv) + base.I32_rotl(cy, a) + g
	cA = L + cr + (cw ^ cx ^ cy) + base.I32_rotl(cz, a) + g
	cB = base.I32_rotl(cA, b)
	cC = base.I32_rotl(cy, b)
	cD = cx + C + (cC ^ cw ^ cz) + base.I32_rotl(cA, a) + g
	cE = base.I32_rotl(cz, b)
	cF = cw + S + (cC ^ cE ^ cA) + base.I32_rotl(cD, a) + g
	aU = N + cC + (cD ^ (cB ^ cE)) + base.I32_rotl(cF, a) + g
	aV = base.I32_rotl(cF, b)
	cG = base.I32_rotl(cD, b)
	aW = cE + H + (cB ^ cG ^ cF) + base.I32_rotl(aU, a) + g
	h = 1894007588
	aX = T + cB + ((aU|aV)&cG | aU&aV) + base.I32_rotl(aW, a) - h
	aY = base.I32_rotl(aX, b)
	aZ = base.I32_rotl(aU, b)
	a0 = base.I32_rotl(aW, b)
	a1 = cG + O + ((aZ|aW)&aV | aZ&aW) + base.I32_rotl(aX, a) - h
	a2 = aV + I + ((aX|a0)&aZ | aX&a0) + base.I32_rotl(a1, a) - h
	a3 = Y + aZ + (a0&(a1|aY) | a1&aY) + base.I32_rotl(a2, a) - h
	a4 = base.I32_rotl(a2, b)
	a5 = base.I32_rotl(a1, b)
	a6 = a0 + P + ((a2|a5)&aY | a2&a5) + base.I32_rotl(a3, a) - h
	a7 = U + aY + ((a3|a4)&a5 | a3&a4) + base.I32_rotl(a6, a) - h
	a8 = base.I32_rotl(a7, b)
	a9 = base.I32_rotl(a3, b)
	ba = base.I32_rotl(a6, b)
	bb = a5 + Z + ((a6|a9)&a4 | a6&a9) + base.I32_rotl(a7, a) - h
	bc = a4 + Q + ((a7|ba)&a9 | a7&ba) + base.I32_rotl(bb, a) - h
	bd = V + a9 + (ba&(bb|a8) | bb&a8) + base.I32_rotl(bc, a) - h
	be = base.I32_rotl(bc, b)
	bf = base.I32_rotl(bb, b)
	bg = ba + aa + ((bf|bc)&a8 | bf&bc) + base.I32_rotl(bd, a) - h
	bh = R + a8 + ((bd|be)&bf | bd&be) + base.I32_rotl(bg, a) - h
	bi = base.I32_rotl(bh, b)
	bj = base.I32_rotl(bd, b)
	bk = base.I32_rotl(bg, b)
	bl = bf + ag + ((bg|bj)&be | bg&bj) + base.I32_rotl(bh, a) - h
	bm = be + ab + ((bh|bk)&bj | bh&bk) + base.I32_rotl(bl, a) - h
	bn = W + bj + (bk&(bl|bi) | bl&bi) + base.I32_rotl(bm, a) - h
	bo = base.I32_rotl(bm, b)
	bp = base.I32_rotl(bl, b)
	bq = bk + ah + ((bp|bm)&bi | bp&bm) + base.I32_rotl(bn, a) - h
	br = ac + bi + ((bn|bo)&bp | bn&bo) + base.I32_rotl(bq, a) - h
	bs = base.I32_rotl(br, b)
	bt = base.I32_rotl(bn, b)
	bu = base.I32_rotl(bq, b)
	bv = bp + X + ((bq|bt)&bo | bq&bt) + base.I32_rotl(br, a) - h
	bw = bo + ai + (bt&(br|bu) | br&bu) + base.I32_rotl(bv, a) - h
	cH = base.I32_rotl(bw, b)
	bx = base.I32_rotl(bv, b)
	cI = bt + ad + ((bv|bs)&bu | bv&bs) + base.I32_rotl(bw, a) - h
	cJ = bu + aj + ((bw|bx)&bs | bw&bx) + base.I32_rotl(cI, a) - h
	i = 899497514
	cK = am + bs + (cH ^ bx ^ cI) + base.I32_rotl(cJ, a) - i
	cL = base.I32_rotl(cK, b)
	cM = base.I32_rotl(cJ, b)
	cN = base.I32_rotl(cI, b)
	cO = bx + ae + (cN ^ cH ^ cJ) + base.I32_rotl(cK, a) - i
	cP = cH + ak + (cM ^ cN ^ cK) + base.I32_rotl(cO, a) - i
	cQ = base.I32_rotl(cP, b)
	cR = base.I32_rotl(cO, b)
	cS = cN + an + (cL ^ cM ^ cO) + base.I32_rotl(cP, a) - i
	cT = cM + af + (cR ^ cL ^ cP) + base.I32_rotl(cS, a) - i
	cU = al + cL + (cQ ^ cR ^ cS) + base.I32_rotl(cT, a) - i
	cV = base.I32_rotl(cU, b)
	cW = base.I32_rotl(cT, b)
	cX = base.I32_rotl(cS, b)
	cY = cR + ax + (cX ^ cQ ^ cT) + base.I32_rotl(cU, a) - i
	cZ = cQ + aw + (cW ^ cX ^ cU) + base.I32_rotl(cY, a) - i
	c0 = base.I32_rotl(cZ, b)
	c1 = base.I32_rotl(cY, b)
	c2 = cX + ay + (cV ^ cW ^ cY) + base.I32_rotl(cZ, a) - i
	c3 = cW + az + (c1 ^ cV ^ cZ) + base.I32_rotl(c2, a) - i
	c4 = aB + cV + (c0 ^ c1 ^ c2) + base.I32_rotl(c3, a) - i
	c5 = base.I32_rotl(c4, b)
	c6 = base.I32_rotl(c3, b)
	c7 = base.I32_rotl(c2, b)
	c8 = c1 + aA + (c7 ^ c0 ^ c3) + base.I32_rotl(c4, a) - i
	c9 = c0 + bF + (c6 ^ c7 ^ c4) + base.I32_rotl(c8, a) - i
	da = base.I32_rotl(c9, b)
	db = base.I32_rotl(c8, b)
	dc = c7 + bG + (c5 ^ c6 ^ c8) + base.I32_rotl(c9, a) - i
	dd = c6 + bI + (db ^ c5 ^ c9) + base.I32_rotl(dc, a) - i
	de = bH + c5 + (da ^ db ^ dc) + base.I32_rotl(dd, a) - i
	df = base.I32_rotl(de, b)
	*(*int32)(unsafe.Add(d, uint32(l0)+16)) = dk + df
	dg = base.I32_rotl(dc, b)
	dh = db + bJ + (dg ^ da ^ dd) + base.I32_rotl(de, a) - i
	ds = base.I32_rotl(dh, b)
	*(*int32)(unsafe.Add(d, uint32(l0)+12)) = ap + ds
	di = base.I32_rotl(dd, b)
	dj = da + dr + (di ^ dg ^ de) + base.I32_rotl(dh, a) - i
	*(*int32)(unsafe.Add(d, uint32(l0)+8)) = j + base.I32_rotl(dj, b)
	dt = dg + dq + (df ^ di ^ dh) + base.I32_rotl(dj, a) - i
	*(*int32)(unsafe.Add(d, uint32(l0)+4)) = dt + by
	*(*int32)(unsafe.Add(d, uint32(l0))) = aq + dp + di + (df ^ ds ^ dj) + base.I32_rotl(dt, a) - i
	base.MemoryFill(m, e, int32(0), int32(64))
	m.G0 = e - -64
	m.StepsLeft = ao
	return
}
func Fn3238(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, cl, c, cm, aD, cn, co, cp, cq, cr, X, cs, aE, N, Y, aF int32
	var aG, ct, cu, cv, cw, aH, cx, x, cy, cz, cA, cB, cC, cD, cE, aI int32
	var aJ, cF, cG, q, d, aK, y, cH, cI, cJ, aL, e, Z, aM, cK, cL int32
	var cM, z, cN, aN, cO, O, cP, aO, cQ, cR, aP, aQ, aR, aa, cS, ab int32
	var cT, cU, t, aS, aT, cV, ac, aU, A, j, cW, l, aV, aW, k, aX int32
	var ad, aY, cX, ae, aZ, cY, a0, a1, cZ, c0, a2, c1, c2, c3, c4, c5 int32
	var c6, i, a3, c7, c8, a4, af, c9, da, a5, db, a6, dc, u, dd, de int32
	var df, dg, dh, a7, P, di, dj, dk, a8, h, ag, a9, ah, dl, dm, dn int32
	var B, ba, do, bb, dp, dq, bc, dr, ds, bd, dt, du, dv, be, bf, dw int32
	var bg, bh, v, ai, aj, ak, bi, dx, bj, bk, dy, dz, dA, bl, dB, dC int32
	var dD, dE, bm, dF, C, dG, dH, dI, dJ, dK, r, al, dL, bn, dM, bo int32
	var dN, bp, dO, am, Q, dP, dQ, dR, an, bq, D, br, dS, bs, dT, bt int32
	var dU, dV, bu, dW, ao, dX, dY, n, ap, dZ, d0, d1, bv, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, E, ef, bw, eg, aq, bx int32
	var eh, by, ei, ej, bz, ek, el, em, en, eo, g, ep, ar, eq, er, es int32
	var bA, bB, F, et, as, R, G, eu, ev, bC, ew, ex, bD, at, bE, ey int32
	var bF, H, bG, bH, bI, bJ, bK, bL, bM, bN, bO, ez, bP, au, bQ, bR int32
	var av, eA, eB, bS, eC, eD, eE, eF, eG, eH, eI, aw, eJ, eK, eL, eM int32
	var eN, eO, bT, eP, bU, eQ, S, eR, eS, eT, eU, eV, w, eW, bV, I int32
	var bW, eX, bX, eY, bY, eZ, e0, bZ, e1, ax, e2, T, e3, e4, b0, e5 int32
	var e6, e7, e8, e9, fa, fb, b1, fc, fd, fe, ff, fg, fh, b2, fi, fj int32
	var b3, fk, J, fl, b4, fm, fn, fo, fp, b5, fq, fr, fs, b6, ft, fu int32
	var o, ay, fv, fw, fx, b7, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var fI, fJ, s, fK, U, fL, b8, fM, b9, fN, fO, az, ca, K, cb, fP int32
	var cc, fQ, cd, fR, fS, ce, fT, V, cf, fU, fV, cg, fW, ch, ci, fX int32
	var p, aA, fY, fZ, f0, cj, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga int32
	var gb, gc, gd, L, ge, ck, gf, aB, gg, aC, gh, f int32
	var gi, gj, gk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dY, d3, d5, d9, eb, ek, eJ, fa, fu, fz, fB, fF, fH, fX, f2, f4
	_, _ = f8, ga
	W = 0
	cl = m.G0
	c = cl - 48
	m.G0 = c
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = W
	aD = -1
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if cn != 1 {
		f = aD
		goto b
	}
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	if co != 0 {
		goto J
	}
	cr = *(*int32)(unsafe.Add(a, _consts[2]))
	if cr == 0 {
		goto K
	}
L:
	X = 0
	if l1 == X {
		f = X
		goto b
	}
	m.StepsLeft = b - 1
	Fn709(m, l1)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	f = X
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
K:
	if l1 == 0 {
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE != 0 {
		q = l1
		d = aE
		goto N
	}
	N = l1
O:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	aF = 8
	aG = l0 + aF
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	cu = Fn772(m, aG, ct, Y, Y, N, c+aF)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	q = N
	d = cG
N:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aK&16 == 0 {
		goto Q
	}
R:
	cH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aL = aK
	e = 0
	Z = 33685504
	aM = cH
S:
	if aL&2048 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3282(m, d)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, _consts[2]))
	if cL == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn709(m, q)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	z = 0
	if e == z {
		f = z
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = cN - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN == 0 {
		aC = z
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cO&-1008 != 0 {
		f = z
		goto b
	}
	aB = z
r:
	m.StepsLeft = b - 1
	Fn4665(m, e)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	f = aB
	goto b
J:
	m.StepsLeft = b - 1
	Fn5043(m)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[2]))
	if cq != 0 {
		goto L
	}
	f = aD
	goto b
a:
	m.StepsLeft = b
	return 0
M:
	N = c + 24
	goto O
P:
	cw = *(*int32)(unsafe.Add(a, _consts[2]))
	if cw != 0 {
		goto T
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	x = Fn769(m, aG, cx)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cz
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8515412, c)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4966(m, cB)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if cD&64 != 0 {
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	aI = cE - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto h
	}
	aJ = x
U:
	m.StepsLeft = b - 1
	Fn4966(m, aJ)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
h:
	f = 0
	goto b
T:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH != 0 {
		aJ = aH
		goto U
	}
	goto h
V:
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = cI + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = cJ
	e = y
	Z = 33686280
	aM = y
	goto S
Q:
	y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if y != 0 {
		goto V
	}
	goto R
g:
	m.StepsLeft = b - 1
	Fn4404(m, e)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	f = aC
	goto b
q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aO = O + cP + 3
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cQ != 1 {
		goto W
	}
	aR = aO
X:
	aa = aR << 4
	cS = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(cS-ab) < uint32(aa) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = ab + aa
	t = ab
	aS = Z
Z:
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aT != 0 {
		goto aa
	}
	ac = W
ab:
	aU = aT
	A = 0
	j = W
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < uint32(aU) {
		goto ad
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if P == 0 {
		Q = a7
		goto s
	}
	di = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = di + 1
	dj = *(*int32)(unsafe.Add(a, uint32(P)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(P)+16))
	a8 = 0
	h = dk
	ag = a8
	a9 = a8
	ah = dj
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 0 {
		goto af
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if dm&4 != 0 {
		goto ag
	}
	dn = *(*int32)(unsafe.Add(a, uint32(h)+20))
	B = dn
	ba = h + 24
ah:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if do == 0 {
		am = ag
		goto t
	}
	if B != 0 {
		goto ai
	}
	if ag&1 != 0 {
		goto aj
	}
	ds = *(*int32)(unsafe.Add(a, _consts[3]))
	bd = *(*int32)(unsafe.Add(a, _consts[4]))
	if 17 <= uint32(ds-bd) {
		goto ak
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = 1
	m.StepsLeft = b - 1
	bf = Fn3319(m, du, dv-be, be)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bf
	bg = bf
al:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v = bg + bh<<4 + 32
	ai = bh
am:
	aj = ai - 1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = base.B2i32(uint32(aj) < uint32(ak))
	if bi == 0 {
		goto an
	}
	bj = aj
ao:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bk+bj*20)+11)))
	if dy&6 == 0 {
		goto u
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dz == 10 {
		r = h
		goto c
	}
	if bi == 0 {
		goto ap
	}
	bl = aj
aq:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bk+bl*20)+11)))
	if dB&4 != 0 {
		r = h
		goto c
	}
ar:
	m.StepsLeft = b - 1
	Fn3294(m, d, ai)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, _consts[2]))
	if dD != 0 {
		goto f
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if dE != 0 {
		goto as
	}
at:
	m.StepsLeft = b - 1
	C = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(C))) = 111669149697
	gj = *(*int64)(unsafe.Add(a, uint32(h)))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = dH
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = gj
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(v))) = C
v:
	if B != 0 {
		am = 1
		goto t
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dN = *(*int32)(unsafe.Add(a, uint32(bo)+28))
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(bo)+28)) = dN + bp
	dO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dO + bp
	am = 0
t:
	h = ba
	ag = am
	a9 = B
	ah = ah - 1
	goto ae
W:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aP) < uint32(O) {
		goto au
	}
	aQ = O
av:
	aR = cR + aO - aQ
	goto X
au:
	aQ = aP
	goto av
Y:
	m.StepsLeft = b - 1
	cT = Fn3260(m, aa)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	t = cT
	aS = Z | 262144
	goto Z
aa:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ac = cV
	goto ab
f:
	az = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ca = *(*int32)(unsafe.Add(a, uint32(az)+28))
	if ca != 0 {
		goto aw
	}
	V = az
ax:
	cf = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if cf&134217728 != 0 {
		goto ay
	}
	ch = V
	ci = cf
az:
	if ci&262144 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = ch
i:
	m.StepsLeft = b - 1
	Fn709(m, q)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	L = 0
	if e == L {
		f = L
		goto b
	}
	ge = *(*int32)(unsafe.Add(a, uint32(e)))
	ck = ge - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck == 0 {
		aC = L
		goto g
	}
	gf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if gf&-1008 != 0 {
		f = L
		goto b
	}
	aB = L
	goto r
ad:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	l = cW + A
	aV = j + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = aW + A
	aX = k + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if ad == 0 {
		goto aB
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aZ = base.B2i32(uint32(j) < uint32(ae))
	if aZ == 0 {
		goto aC
	}
	a0 = j
aD:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(a1+a0*20)+11)))
	if cZ&6 == 0 {
		goto w
	}
	if ad == 10 {
		i = k
		goto d
	}
	if aZ == 0 {
		goto aE
	}
	a2 = j
aF:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+a2*20)+11)))
	if c1&4 != 0 {
		i = k
		goto d
	}
aG:
	m.StepsLeft = b - 1
	Fn3294(m, d, aV)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[2]))
	if c3 == 0 {
		goto aH
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c4)+28)) = j
	goto f
e:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aU = dh
	A = A + 16
	j = aV
	goto ac
aB:
	*(*int32)(unsafe.Add(a, uint32(l+56))) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cX = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	*(*int32)(unsafe.Add(a, uint32(aY)+24)) = cX | 67108864
	goto e
aH:
	a5 = A + aW
	db = int32(*(*uint8)(unsafe.Add(a, uint32(a5+9))))
	if db != 0 {
		goto aI
	}
aJ:
	m.StepsLeft = b - 1
	u = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(u))) = 111669149697
	de = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	df = *(*int32)(unsafe.Add(a, uint32(aX)))
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = df
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(l+56))) = 778
	*(*int32)(unsafe.Add(a, uint32(l+48))) = u
	goto e
d:
	a3 = 0
	if base.B2i32(int32(1)<<(uint(j)%32)&ac == a3)|(base.B2i32(ac == a3)|base.B2i32(31 < uint32(j))) != 0 {
		goto x
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if c7 == 10 {
		goto x
	}
	if i == k {
		goto aK
	}
x:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l+48))) = af
	*(*int32)(unsafe.Add(a, uint32(l+56))) = a4
	*(*int32)(unsafe.Add(a, uint32(l+52))) = c8
	if a4&65280 == 0 {
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = c9 + 1
	goto e
w:
	if ad != 10 {
		i = k
		goto d
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if c5&4 != 0 {
		i = k
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	i = c6 + 8
	goto d
aC:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if cY&64 == 0 {
		goto w
	}
	a0 = ae
	goto aD
aE:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if c0&64 == 0 {
		goto aG
	}
	a2 = ae
	goto aF
aK:
	gi = *(*int64)(unsafe.Add(a, uint32(i)+4))
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l+48))) = da
	*(*int64)(unsafe.Add(a, uint32(l+52))) = gi
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	goto e
aI:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	dc = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = dc + 1
	goto aJ
s:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+27)))
	if dP&4 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = 0
	m.StepsLeft = b - 1
	dQ = Fn3325(m, Q)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ != -1 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(an)+28))
	if bq != 0 {
		goto aL
	}
	ao = an
aM:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+26)))
	if dX&4 != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = ao
j:
	m.StepsLeft = b - 1
	Fn709(m, q)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	E = 0
	if e == E {
		f = E
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = ef - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw == 0 {
		aC = E
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eg&-1008 == 0 {
		aB = E
		goto r
	}
	f = E
	goto b
af:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Q = dl
	goto s
ag:
	B = a9
	ba = h + 16
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	bb = Fn3324(m, c+44, B, c+20, c+8)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if bb == 0 {
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v = bb
	ai = dq
	goto am
aj:
	bc = 0
	m.StepsLeft = b - 1
	Fn4505(m, bc, 8438895, bc)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto f
ak:
	*(*int32)(unsafe.Add(a, _consts[4])) = bd + 16
	dt = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bg = dt
	goto al
c:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	dL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if bn&65280 == 0 {
		goto v
	}
	dM = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = dM + 1
	goto v
u:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dI != 10 {
		r = h
		goto c
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if dJ&4 != 0 {
		r = h
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(h)))
	r = dK + 8
	goto c
an:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if dx&64 == 0 {
		goto u
	}
	bj = ak
	goto ao
ap:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if dA&64 == 0 {
		goto ar
	}
	bl = ak
	goto aq
as:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	dF = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = dF + 1
	goto at
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aq&4194304 != 0 {
		goto aO
	}
	bz = aq
aP:
	if bz&262144 != 0 {
		goto aQ
	}
aR:
	ek = 13689604
	el = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	em = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if em == 2 {
		goto aS
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(eI)+8)) = 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eJ = 13689600
	eK = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aw)+32)) = eK
	*(*int32)(unsafe.Add(a, _consts[6])) = aw
	eL = *(*int32)(unsafe.Add(a, _consts[7]))
	if eL != -1 {
		goto aT
	}
aU:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bT = *(*int32)(unsafe.Add(a, _consts[8]))
	if bT != 0 {
		goto aV
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bU = eP
aW:
	m.StepsLeft = b - 1
	m.T0[bU].(func(*base.Module, int32, int32))(m, eN, eO)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eR = *(*int32)(unsafe.Add(a, _consts[7]))
	if eR == -1 {
		w = S
		goto z
	}
	eS = *(*int32)(unsafe.Add(a, _consts[9]))
	if S != eS {
		w = S
		goto z
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn147(m, S, eT)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	w = eV
z:
	eW = *(*int32)(unsafe.Add(a, uint32(w)+32))
	*(*int32)(unsafe.Add(a, _consts[6])) = eW
	bV = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if bV != 0 {
		goto aX
	}
	ax = w
aY:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+27)))
	if e2&8 == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(ax)+44))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if e3&64 != 0 {
		goto k
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(T)))
	b0 = e4 - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = b0
	if b0 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4600(m, T)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
k:
	e6 = *(*int32)(unsafe.Add(a, _consts[2]))
	if e6 == 0 {
		goto A
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn4682(m, e7)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = 0
A:
	fa = 13689638
	fb = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	b1 = 0
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(b1)
	if fb&1 == b1 {
		goto l
	}
	fc = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if fc == 1 {
		goto aZ
	}
	fd = *(*int32)(unsafe.Add(a, _consts[1]))
	if fd != 0 {
		goto a0
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[12]))
	if b2 == 0 {
		goto l
	}
	fi = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[b2].(func(*base.Module, int32))(m, fi)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
l:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+26)))
	if fk&32 == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(J)))
	b4 = fl - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 == 0 {
		goto a1
	}
	fn = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if fn&-1008 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4665(m, J)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, _consts[5])) = el
	if e == 0 {
		goto n
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)))
	b5 = fp - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 == 0 {
		goto a2
	}
	fr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if fr&-1008 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4665(m, e)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
n:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+26)))
	if ft&4 != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = b6
o:
	s = 0
	fK = *(*int32)(unsafe.Add(a, _consts[2]))
	if fK == s {
		f = s
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	if U == 0 {
		goto a4
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if b8 == 0 {
		f = s
		goto b
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if fM == 1 {
		f = s
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+24)))
	if fN == 149 {
		f = s
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = b9
	*(*int32)(unsafe.Add(a, uint32(U))) = 13689968
	f = s
	goto b
aL:
	D = an + 48
	br = bq
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(D+9))))
	if dS == 0 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	dT = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = dT - 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	if bt != 0 {
		goto B
	}
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn4681(m, dU)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
B:
	bu = br - 1
	if bu != 0 {
		D = D + 16
		br = bu
		goto a5
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ao = dW
	goto aM
aN:
	dY = 13689592
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, _consts[4])) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = d0
	*(*int32)(unsafe.Add(a, _consts[14])) = ap
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bv = d1 - n
	if bv == 16384 {
		goto a6
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[15]))
	if 31 < uint32(d7) {
		goto C
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[16]))
	if bv == d8 {
		d9 = 13690700
		ea = *(*int32)(unsafe.Add(a, _consts[17]))
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = ea
		*(*int32)(unsafe.Add(a, _consts[17])) = n
		eb = 13690704
		ec = *(*int32)(unsafe.Add(a, _consts[15]))
		*(*int32)(unsafe.Add(a, _consts[15])) = ec + 1
		goto j
	}
C:
	m.StepsLeft = b - 1
	Fn4966(m, n)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto j
a6:
	d2 = *(*int32)(unsafe.Add(a, _consts[18]))
	if 31 < uint32(d2) {
		goto C
	}
	d3 = 13690708
	d4 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d4
	*(*int32)(unsafe.Add(a, _consts[19])) = n
	d5 = 13690712
	d6 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = d6 + 1
	goto j
aO:
	bx = d - 48
	eh = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = eh + 1
	by = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ei = *(*int32)(unsafe.Add(a, uint32(by)+24))
	*(*int32)(unsafe.Add(a, uint32(by)+24)) = ei | aq&12582912
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = ej
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto aR
aS:
	en = *(*int32)(unsafe.Add(a, _consts[20]))
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ep = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ep
	ar = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ar&1 != 0 {
		goto a7
	}
	if ar != 0 {
		goto D
	}
a8:
	m.StepsLeft = b - 1
	Fn3317(m, d)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
D:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)+28))
	et = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(et) < uint32(F) {
		goto a9
	}
	if bB&256 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bA + F*28
p:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(F) < uint32(bP) {
		goto ba
	}
bb:
	av = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if av&1 != 0 {
		goto bc
	}
	bS = av
bd:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = bS
	*(*int32)(unsafe.Add(a, _consts[6])) = g
	eC = *(*int32)(unsafe.Add(a, _consts[7]))
	if eC != -1 {
		goto be
	}
bf:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eG = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	m.T0[eG].(func(*base.Module, int32))(m, eF)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = en
	goto A
a7:
	eq = *(*int32)(unsafe.Add(a, _consts[22]))
	er = *(*int32)(unsafe.Add(a, uint32(eq+ar)))
	if er == 0 {
		goto a8
	}
	goto D
a9:
	if bB&262144 != 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+28))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = *(*int32)(unsafe.Add(a, uint32(R)+20))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	if eu&1 == 0 {
		goto bg
	}
bh:
	bC = as << 4
	ew = *(*int32)(unsafe.Add(a, uint32(R)+44))
	ex = *(*int32)(unsafe.Add(a, uint32(R)+60))
	bD = ew + ex
	if G == bD {
		goto bi
	}
	H = g + bC
	bG = 0
	bH = G - as
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = H + (bD-G)<<4
	bJ = 40
	bK = H + bJ
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bI+bJ))) = bL
	bM = 32
	gk = *(*int64)(unsafe.Add(a, uint32(H+bM)))
	*(*int64)(unsafe.Add(a, uint32(bI+bM))) = gk
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bN = bG | bL
	bO = bH + 1
	if bO != 0 {
		H = H - 16
		bG = bN
		bH = bO
		goto bj
	}
	if bN&65280 == 0 {
		goto E
	}
bk:
	ez = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ez | 524288
E:
	goto p
bg:
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ev + G*28
	goto bh
bi:
	at = g + bC + 41
	bE = G - as
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if ey != 0 {
		goto bk
	}
	bF = bE + 1
	if bF != 0 {
		at = at - 16
		bE = bF
		goto bl
	}
	goto E
ba:
	au = F<<4 + g + 56
	bQ = F - bP
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	bR = bQ + 1
	if bR != 0 {
		au = au + 16
		bQ = bR
		goto bm
	}
	goto bb
bc:
	eA = *(*int32)(unsafe.Add(a, _consts[22]))
	eB = *(*int32)(unsafe.Add(a, uint32(eA+av)))
	bS = eB
	goto bd
be:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn146(m, eD)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto bf
aT:
	m.StepsLeft = b - 1
	Fn146(m, aw)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto aU
aV:
	bU = bT
	goto aW
aX:
	I = w + 48
	bW = bV
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(I+9))))
	if eX == 0 {
		goto F
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	eY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = eY - 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bY != 0 {
		goto F
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn4681(m, eZ)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
F:
	bZ = bW - 1
	if bZ != 0 {
		I = I + 16
		bW = bZ
		goto bn
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ax = e1
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn3239(m)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.StepsLeft = b - 1
	Fn5043(m)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn4682(m, ff)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(fh)+8)) = 0
	goto l
a1:
	m.StepsLeft = b - 1
	Fn4404(m, J)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto m
a2:
	m.StepsLeft = b - 1
	Fn4404(m, e)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto n
a3:
	fu = 13689592
	o = *(*int32)(unsafe.Add(a, _consts[14]))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, _consts[4])) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = fw
	*(*int32)(unsafe.Add(a, _consts[14])) = ay
	fx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b7 = fx - o
	if b7 == 16384 {
		goto bo
	}
	fD = *(*int32)(unsafe.Add(a, _consts[15]))
	if 31 < uint32(fD) {
		goto G
	}
	fE = *(*int32)(unsafe.Add(a, _consts[16]))
	if b7 == fE {
		fF = 13690700
		fG = *(*int32)(unsafe.Add(a, _consts[17]))
		*(*int32)(unsafe.Add(a, uint32(o)+8)) = fG
		*(*int32)(unsafe.Add(a, _consts[17])) = o
		fH = 13690704
		fI = *(*int32)(unsafe.Add(a, _consts[15]))
		*(*int32)(unsafe.Add(a, _consts[15])) = fI + 1
		goto o
	}
G:
	m.StepsLeft = b - 1
	Fn4966(m, o)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto o
bo:
	fy = *(*int32)(unsafe.Add(a, _consts[18]))
	if 31 < uint32(fy) {
		goto G
	}
	fz = 13690708
	fA = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fA
	*(*int32)(unsafe.Add(a, _consts[19])) = o
	fB = 13690712
	fC = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = fC + 1
	goto o
a4:
	m.StepsLeft = b - 1
	Fn501(m, 0)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	f = s
	goto b
aw:
	K = az + 48
	cb = ca
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(K+9))))
	if fP == 0 {
		goto H
	}
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = fQ - 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	if cd != 0 {
		goto H
	}
	fR = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn4681(m, fR)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
H:
	ce = cb - 1
	if ce != 0 {
		K = K + 16
		cb = ce
		goto bp
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	V = fT
	goto ax
ay:
	fU = *(*int32)(unsafe.Add(a, uint32(V)+44))
	m.StepsLeft = b - 1
	Fn3322(m, fU)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fW = *(*int32)(unsafe.Add(a, uint32(cg)+24))
	ch = cg
	ci = fW
	goto az
aA:
	fX = 13689592
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, _consts[4])) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = fZ
	*(*int32)(unsafe.Add(a, _consts[14])) = aA
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cj = f0 - p
	if cj == 16384 {
		goto bq
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[15]))
	if 31 < uint32(f6) {
		goto I
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[16]))
	if cj == f7 {
		f8 = 13690700
		f9 = *(*int32)(unsafe.Add(a, _consts[17]))
		*(*int32)(unsafe.Add(a, uint32(p)+8)) = f9
		*(*int32)(unsafe.Add(a, _consts[17])) = p
		ga = 13690704
		gb = *(*int32)(unsafe.Add(a, _consts[15]))
		*(*int32)(unsafe.Add(a, _consts[15])) = gb + 1
		goto i
	}
I:
	m.StepsLeft = b - 1
	Fn4966(m, p)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto i
bq:
	f1 = *(*int32)(unsafe.Add(a, _consts[18]))
	if 31 < uint32(f1) {
		goto I
	}
	f2 = 13690708
	f3 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = f3
	*(*int32)(unsafe.Add(a, _consts[19])) = p
	f4 = 13690712
	f5 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = f5 + 1
	goto i
}
func Fn3325(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, af, c, d, ag, H, k, v, w, f, l, ah, ai, n, aj, g int32
	var x, o, I, ak, al, J, am, K, y, L, an, ao, N, ap, h, aq int32
	var ar, as, at, z, au, O, av, aw, ax, ay, az, aA, aB, p, aC, aD int32
	var aE, P, aF, aG, Q, aH, R, aI, aJ, S, A, T, aK, B, aL, aM int32
	var U, i, C, D, E, q, aN, aO, aP, aQ, V, aR, aS, aT, r, aU int32
	var aV, aW, W, aX, aY, X, aZ, a0, a1, a2, Y, a3, a4, a5, s, a6 int32
	var a7, a8, Z, a9, ba, bb, bc, bd, be, bf, bg, t, bh, bi, bj, aa int32
	var bk, F, bl, bm, ab, bn, bo, j, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, u, by, bz, bA, ac, bB, ad, ae, G int32
	_, _, _, _, _ = aw, aP, a1, bb, bt
	e = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ag == 2 {
		goto o
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if aM&4 != 0 {
		G = 0
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = e
	C = 8
	D = e
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == i {
		ad = e
		goto k
	}
	E = l0 + D
	q = E + 56
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aN != 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(i) < uint32(aO) {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	X = aY + C
	m.StepsLeft = b - 1
	aZ = Fn804(m, c, X-8)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto r
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ba == 11 {
		goto s
	}
m:
	F = E + 48
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	ab = E + 52
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(X)+3)))
	if bo&2 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	j = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 778
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bq
l:
	i = i + 1
	C = C + 20
	D = D + 16
	goto p
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return G
n:
	G = 0 - ae
	goto d
c:
	ae = base.B2i32(uint32(k) < uint32(H))
	goto n
k:
	G = 0 - ad
	goto d
e:
	ad = base.B2i32(uint32(i) < uint32(U))
	goto k
t:
	bt = 13689600
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bu
	*(*int32)(unsafe.Add(a, _consts[6])) = l0
	bw = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	Fn683(m, bw, k+1, 8734064, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[6])) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bv
	by = *(*int32)(unsafe.Add(a, _consts[2]))
	if by == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if bA == 1 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+24)))
	if bB == 149 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = ac
	*(*int32)(unsafe.Add(a, uint32(u))) = 13689968
f:
	goto c
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = e
	v = e
	w = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == H {
		ae = e
		goto n
	}
	f = l0 + w
	l = f + 56
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+68))
	n = ai + v
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n+24))))
	if aj != 64 {
		goto t
	}
	g = *(*int32)(unsafe.Add(a, uint32(n+8)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if x&255 == 11 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = B
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(f+52))) = aK
	if x&65280 == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aL + 1
b:
	k = k + 1
	v = v + 28
	w = w + 16
	goto u
v:
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	I = o & 1
	if I != 0 {
		goto w
	}
	J = o
x:
	if J != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3317(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+36))
	y = K
	L = K & 1
z:
	if L != 0 {
		goto A
	}
	N = y
B:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = N + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aq != 0 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if O&65280 != 0 {
		goto D
	}
E:
	aw = 13689600
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ax
	*(*int32)(unsafe.Add(a, _consts[6])) = l0
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	aA = Fn3236(m, c, az)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[6])) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ay
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	if aC == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aE == 1 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+24)))
	if aF == 149 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = P
	*(*int32)(unsafe.Add(a, uint32(p))) = 13689968
g:
	if aA == -1 {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = S
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(f+52))) = T
	if A&65280 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	goto b
w:
	ak = *(*int32)(unsafe.Add(a, _consts[22]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+o)))
	J = al
	goto x
y:
	y = o
	L = I
	goto z
a:
	m.StepsLeft = b
	return 0
A:
	an = *(*int32)(unsafe.Add(a, _consts[22]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+y)))
	N = ao
	goto B
C:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = at
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	*(*int32)(unsafe.Add(a, uint32(f+52))) = ar
	goto b
D:
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = av + 1
	goto E
F:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aG == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aH - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4681(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
q:
	aP = 13689600
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aQ
	*(*int32)(unsafe.Add(a, _consts[6])) = l0
	aS = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	Fn683(m, aS, i+1, 8734064, V)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[6])) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aR
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	if aU == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if aW == 1 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(W)+24)))
	if aX == 149 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = W
	*(*int32)(unsafe.Add(a, uint32(r))) = 13689968
h:
	goto e
r:
	a1 = 13689600
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a2
	*(*int32)(unsafe.Add(a, _consts[6])) = l0
	a4 = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	Fn683(m, a4, i+1, 8555260, Y)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[6])) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a3
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a6 == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if a8 == 1 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+24)))
	if a9 == 149 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = Z
	*(*int32)(unsafe.Add(a, uint32(s))) = 13689968
i:
	goto e
s:
	bb = 13689600
	bc = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bc
	*(*int32)(unsafe.Add(a, _consts[6])) = l0
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	bf = Fn3236(m, c, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[6])) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bd
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	if bh == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if bj == 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+24)))
	if bk == 149 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = aa
	*(*int32)(unsafe.Add(a, uint32(t))) = 13689968
j:
	if bf == -1 {
		goto e
	}
	goto m
	goto m
}
func Fn5201(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, eb, c, ec, al, ed, aE, by, bz, L, N, bA, q, bB, bC, bD int32
	var bE, aF, ee, bF, ef, eg, bG, o, bH, am, bI, r, bJ, bK, bL, bM int32
	var aG, eh, bN, ei, an, ao, ej, e, f, aH, bO, O, P, bP, aI, bQ int32
	var s, bR, bS, bT, bU, aJ, ek, bV, el, em, Q, t, R, bW, aK, en int32
	var bX, bY, eo, bZ, ep, aL, b0, b1, eq, er, u, b2, b3, b4, b5, aM int32
	var es, b6, et, S, eu, aN, aO, b7, T, U, b8, aP, b9, v, ca, cb int32
	var cc, cd, aQ, ev, ce, ew, ex, V, w, cf, aR, aS, ey, cg, ch, ez int32
	var ci, eA, aT, cj, ck, ap, aq, eB, cl, eC, aU, eD, ar, as, aV, cm int32
	var aW, W, at, cn, x, co, cp, cq, cr, aX, eE, cs, eF, eG, au, ct int32
	var cu, cv, cw, cx, y, p, cy, cz, cA, eH, eI, eJ, aY, cB, cC, eK int32
	var eL, eM, eN, cD, eO, av, eP, cE, cF, cG, X, Y, cH, aZ, cI, z int32
	var cJ, cK, cL, cM, a0, eQ, cN, eR, eS, Z, A, cO, a1, a2, eT, cP int32
	var cQ, eU, cR, eV, a3, cS, cT, eW, eX, cU, eY, g, h, j, aw, cV int32
	var eZ, e0, cW, a4, a5, cX, e1, cY, ax, cZ, e2, c0, e3, a6, a7, e4 int32
	var e5, e6, c1, c2, a8, e7, a9, ba, bb, c3, aa, ab, c4, bc, c5, B int32
	var c6, c7, c8, c9, bd, e8, da, e9, fa, ac, C, db, be, bf, fb, dc int32
	var dd, fc, de, fd, bg, df, dg, n, l, fe, bh, ff, dh, fg, ay, fh int32
	var di, dj, dk, ad, bi, bj, bk, D, dl, dm, dn, do, bl, fi, dp, fj int32
	var fk, dq, az, dr, ds, fl, fm, dt, fn, aA, fo, du, dv, dw, ae, af int32
	var dx, bm, dy, E, dz, dA, dB, dC, bn, fp, dD, fq, fr, ag, F, dE int32
	var bo, bp, fs, dF, dG, ft, dH, fu, bq, dI, dJ, i, k, fv, G, dK int32
	var dL, dM, dN, br, fw, dO, fx, aB, fy, dP, dQ, dR, ah, ai, dS, bs int32
	var dT, H, dU, dV, dW, dX, bt, fz, dY, fA, fB, aj, I, dZ, bu, bv int32
	var fC, d0, d1, fD, d2, fE, bw, d3, d4, J, aC, ak, d5, d6, d7, d8 int32
	var d9, fF, ea, fG, bx, fH, d, fI, fJ, aD int32
	K = 0
	eb = m.G0
	c = eb - 16
	m.G0 = c
	if l0 == K {
		aD = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 80
	ec = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	al = m.T0[ec].(func(*base.Module, int32) int32)(m, 81)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto b
	}
	if al == 0 {
		aD = K
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE != 0 {
		goto s
	}
	e = al
	f = 0
t:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aH != 0 {
		goto u
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if eq == 0 {
		goto v
	}
w:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f+3 < u {
		goto x
	}
	if u <= 0 {
		goto y
	}
	if 1048575 < uint32(u) {
		d = e
		goto a
	}
	b2 = 1048576
	b3 = 1
	b4 = int32(uint32(u+b3) >> (uint(b3) % 32))
	if uint32(b2-b4) < uint32(u) {
		goto z
	}
	b5 = b4 + u
A:
	aM = b5
B:
	es = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	b6 = m.T0[es].(func(*base.Module, int32, int32) int32)(m, e, aM+1)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto b
	}
	if b6 == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	S = b6
C:
	eu = 12079
	*(*uint16)(unsafe.Add(a, uint32(S+f))) = uint16(eu)
	aN = f + 2
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aO != 0 {
		goto D
	}
	ar = S
	as = aN
E:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aV == 0 {
		goto F
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if cm == 0 {
		goto G
	}
	aW = aV
	W = ar
	at = as
	cn = cm
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x <= at {
		goto I
	}
	au = W
	ct = cn
J:
	*(*uint8)(unsafe.Add(a, uint32(au+at))) = uint8(ct)
	cu = 1
	cv = at + cu
	cw = aW + cu
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if cx != 0 {
		aW = cw
		W = au
		at = cv
		cn = cx
		goto H
	}
	y = au
	p = cv
i:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cy <= 0 {
		goto K
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p+10 < cz {
		goto L
	}
	m.StepsLeft = b - 1
	cA = Fn5202(m, y, c+12)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto b
	}
	if cA == 0 {
		d = y
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = cA
	cB = eJ
	cC = eI
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	m.StepsLeft = b - 1
	eK = Fn18554(m, aY+p, cB-p, 8757287, c)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto b
	}
	g = aY
	h = eK + p
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == 0 {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aw == 0 {
		goto e
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cV != 47 {
		goto O
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 25 < uint32((eZ&223-65)&255) {
		goto e
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if e0 != 58 {
		goto e
	}
	cW = 8677848
	if aw == cW {
		goto P
	}
	if aw == 0 {
		goto Q
	}
	a4 = aw
	a5 = cW
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cX != e1 {
		goto S
	}
	cY = 1
	if cX != 0 {
		a4 = a4 + cY
		a5 = a5 + cY
		goto R
	}
	ax = 1
g:
	if ax == 0 {
		goto e
	}
	cZ = h + 3
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e2 <= cZ {
		goto T
	}
	a6 = g
U:
	a7 = a6 + h
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(e4)
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	*(*uint8)(unsafe.Add(a, uint32(a7+1))) = uint8(e5)
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	*(*uint8)(unsafe.Add(a, uint32(a7+2))) = uint8(e6)
	c1 = a6
	c2 = cZ
	a8 = j + 3
V:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	a9 = c1
	ba = c2
	bb = e7
	c3 = a8
W:
	if bb&255 == 0 {
		goto X
	}
	aa = ba
	ab = a9
	c4 = bb
	bc = c3
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = aa + 3
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B <= c5 {
		goto Z
	}
	ac = ab
	C = c4
aa:
	db = 255
	if base.B2i32(uint32((C-48)&db) < 10)|base.B2i32(uint32((C&-33-65)&db) < 26) != 0 {
		goto j
	}
	be = C & 255
	switch be - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 26, 28, 31, 62, 93:
		goto j
	default:
	}
	bf = aa + ac
	fb = 37
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(fb)
	dc = C & 15
	if 9 < uint32(dc) {
		goto ab
	}
	dd = 48
ac:
	fc = dd + dc
	*(*uint8)(unsafe.Add(a, uint32(bf+2))) = uint8(fc)
	if 159 < uint32(be) {
		goto ad
	}
	de = 48
ae:
	fd = int32(uint32(be)>>4) + de
	*(*uint8)(unsafe.Add(a, uint32(bf+1))) = uint8(fd)
	bg = c5
af:
	df = bc + 1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if dg != 0 {
		aa = bg
		ab = ac
		c4 = dg
		bc = df
		goto Y
	}
	n = bg
	l = ac
k:
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if fe != 0 {
		goto ag
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if fl == 0 {
		goto ah
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n+3 < fm {
		goto ai
	}
	m.StepsLeft = b - 1
	dt = Fn5202(m, l, c+12)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto b
	}
	if dt == 0 {
		d = l
		goto a
	}
	aA = dt
aj:
	fo = 63
	*(*uint8)(unsafe.Add(a, uint32(aA+n))) = uint8(fo)
	du = n + 1
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if dw == 0 {
		goto ak
	}
	ae = aA
	af = du
	dx = dw
	bm = dv
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = af + 3
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E <= dy {
		goto am
	}
	ag = ae
	F = dx
an:
	dE = 255
	if base.B2i32(uint32((F-48)&dE) < 10)|base.B2i32(uint32((F&-33-65)&dE) < 26) != 0 {
		goto l
	}
	bo = F & 255
	switch bo - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 25, 26, 28, 30, 31, 58, 60, 62, 93:
		goto l
	default:
	}
	bp = ag + af
	fs = 37
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(fs)
	dF = F & 15
	if 9 < uint32(dF) {
		goto ao
	}
	dG = 48
ap:
	ft = dG + dF
	*(*uint8)(unsafe.Add(a, uint32(bp+2))) = uint8(ft)
	if 159 < uint32(bo) {
		goto aq
	}
	dH = 48
ar:
	fu = int32(uint32(bo)>>4) + dH
	*(*uint8)(unsafe.Add(a, uint32(bp+1))) = uint8(fu)
	bq = dy
as:
	dI = bm + 1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if dJ != 0 {
		ae = ag
		af = bq
		dx = dJ
		bm = dI
		goto al
	}
	i = ag
	k = bq
d:
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if fv == 0 {
		J = i
		aC = k
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k+3 < G {
		goto at
	}
	if G <= 0 {
		goto au
	}
	if 1048575 < uint32(G) {
		d = i
		goto a
	}
	dK = 1048576
	dL = 1
	dM = int32(uint32(G+dL) >> (uint(dL) % 32))
	if uint32(dK-dM) < uint32(G) {
		goto av
	}
	dN = dM + G
aw:
	br = dN
ax:
	fw = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	dO = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, i, br+1)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto b
	}
	if dO == 0 {
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	aB = dO
ay:
	fy = 35
	*(*uint8)(unsafe.Add(a, uint32(aB+k))) = uint8(fy)
	dP = k + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if dR == 0 {
		goto az
	}
	ah = aB
	ai = dP
	dS = dR
	bs = dQ
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = ai + 3
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H <= dT {
		goto aB
	}
	aj = ah
	I = dS
aC:
	dZ = 255
	if base.B2i32(uint32((I-48)&dZ) < 10)|base.B2i32(uint32((I&-33-65)&dZ) < 26) != 0 {
		goto n
	}
	bu = I & 255
	switch bu - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 25, 26, 28, 30, 31, 58, 60, 62, 93:
		goto n
	default:
	}
	bv = aj + ai
	fC = 37
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(fC)
	d0 = I & 15
	if 9 < uint32(d0) {
		goto aD
	}
	d1 = 48
aE:
	fD = d1 + d0
	*(*uint8)(unsafe.Add(a, uint32(bv+2))) = uint8(fD)
	if 159 < uint32(bu) {
		goto aF
	}
	d2 = 48
aG:
	fE = int32(uint32(bu)>>4) + d2
	*(*uint8)(unsafe.Add(a, uint32(bv+1))) = uint8(fE)
	bw = dT
aH:
	d3 = bs + 1
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if d4 != 0 {
		ah = aj
		ai = bw
		dS = d4
		bs = d3
		goto aA
	}
	J = aj
	aC = bw
m:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aC < ak {
		goto aI
	}
	if ak <= 0 {
		goto aJ
	}
	if 1048575 < uint32(ak) {
		d = J
		goto a
	}
	d5 = 1
	d6 = ak + d5
	d7 = int32(uint32(d6) >> (uint(d5) % 32))
	if uint32(1048576-d7) < uint32(ak) {
		goto aK
	}
	d8 = d6 + d7
aL:
	d9 = d8
aM:
	fF = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	ea = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, J, d9)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto b
	}
	if ea == 0 {
		d = J
		goto a
	}
	bx = ea
aN:
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+bx))) = uint8(fH)
	aD = bx
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return aD
b:
	m.StepsLeft = b
	return 0
a:
	fI = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[fI].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto b
	}
	aD = 0
	goto f
s:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if by == 0 {
		an = al
		ao = K
		goto o
	}
	bz = by
	L = al
	N = K
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = N + aE
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q <= N {
		goto aP
	}
	bG = bz
	o = L
aQ:
	*(*uint8)(unsafe.Add(a, uint32(o+N))) = uint8(bG)
	bH = 1
	am = N + bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bA+bH))))
	if bI != 0 {
		bz = bI
		L = o
		N = am
		goto aO
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am < r {
		an = o
		ao = am
		goto o
	}
	if r <= 0 {
		goto aR
	}
	if 1048575 < uint32(r) {
		d = o
		goto a
	}
	bJ = 1048576
	bK = 1
	bL = int32(uint32(r+bK) >> (uint(bK) % 32))
	if uint32(bJ-bL) < uint32(r) {
		goto aS
	}
	bM = bL + r
aT:
	aG = bM
aU:
	eh = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	bN = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, o, aG+1)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto b
	}
	if bN == 0 {
		d = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aG
	an = bN
	ao = am
o:
	ej = 58
	*(*uint8)(unsafe.Add(a, uint32(an+ao))) = uint8(ej)
	e = an
	f = ao + 1
	goto t
aP:
	if q <= 0 {
		goto aV
	}
	if 1048575 < uint32(q) {
		d = L
		goto a
	}
	bB = 1048576
	bC = 1
	bD = int32(uint32(q+bC) >> (uint(bC) % 32))
	if uint32(bB-bD) < uint32(q) {
		goto aW
	}
	bE = bD + q
aX:
	aF = bE
aY:
	ee = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	bF = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, L, aF+1)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto b
	}
	if bF == 0 {
		d = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	bG = eg
	o = bF
	goto aQ
aV:
	aF = 80
	goto aY
aW:
	bE = bB
	goto aX
aR:
	aG = 80
	goto aU
aS:
	bM = bJ
	goto aT
u:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bO == 0 {
		i = e
		k = f
		goto d
	}
	O = e
	P = f
	bP = bO
	aI = aH
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = P + 3
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s <= bQ {
		goto a0
	}
	Q = O
	t = bP
a1:
	R = t & 255
	switch R - 36 {
	case 0, 2, 7, 8, 11, 22, 23, 25, 27, 28, 55, 57:
		goto h
	default:
	}
	bW = 255
	if base.B2i32(uint32((t-48)&bW) < 10)|base.B2i32(uint32((t&-33-65)&bW) < 26) != 0 {
		goto h
	}
	switch R - 33 {
	case 0, 6, 7, 8, 9, 12, 13, 62:
		goto h
	case 1, 2, 3, 4, 5, 10, 11, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61:
		goto p
	default:
	}
	if R != 126 {
		goto p
	}
h:
	*(*uint8)(unsafe.Add(a, uint32(Q+P))) = uint8(t)
	aL = P + 1
a2:
	b0 = aI + 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if b1 != 0 {
		O = Q
		P = aL
		bP = b1
		aI = b0
		goto aZ
	}
	i = Q
	k = aL
	goto d
a0:
	if s <= 0 {
		goto a3
	}
	if 1048575 < uint32(s) {
		d = O
		goto a
	}
	bR = 1048576
	bS = 1
	bT = int32(uint32(s+bS) >> (uint(bS) % 32))
	if uint32(bR-bT) < uint32(s) {
		goto a4
	}
	bU = bT + s
a5:
	aJ = bU
a6:
	ek = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	bV = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, O, aJ+1)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto b
	}
	if bV == 0 {
		d = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	Q = bV
	t = em
	goto a1
a3:
	aJ = 80
	goto a6
a4:
	bU = bR
	goto a5
p:
	aK = Q + P
	en = 37
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(en)
	bX = t & 15
	if 9 < uint32(bX) {
		goto a7
	}
	bY = 48
a8:
	eo = bY + bX
	*(*uint8)(unsafe.Add(a, uint32(aK+2))) = uint8(eo)
	if 159 < uint32(R) {
		goto a9
	}
	bZ = 48
ba:
	ep = int32(uint32(R)>>4) + bZ
	*(*uint8)(unsafe.Add(a, uint32(aK+1))) = uint8(ep)
	aL = bQ
	goto a2
a7:
	bY = 55
	goto a8
a9:
	bZ = 55
	goto ba
bb:
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if eM != 0 {
		goto bc
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eW == 0 {
		goto bd
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f+3 < eX {
		goto be
	}
	m.StepsLeft = b - 1
	cU = Fn5202(m, e, c+12)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto b
	}
	if cU == 0 {
		d = e
		goto a
	}
	g = cU
	h = f
	goto c
v:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if er == 0 {
		goto bb
	}
	goto w
x:
	S = e
	goto C
y:
	aM = 80
	goto B
z:
	b5 = b2
	goto A
D:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if b7 == 0 {
		goto bf
	}
	T = S
	U = aN
	b8 = b7
	aP = aO
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = U + 3
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v <= b9 {
		goto bh
	}
	V = T
	w = b8
bi:
	cf = 255
	if base.B2i32(uint32((w-48)&cf) < 10)|base.B2i32(uint32((w&-33-65)&cf) < 26) != 0 {
		goto q
	}
	aR = w & 255
	switch aR - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 25, 26, 28, 62, 93:
		goto q
	default:
	}
	aS = V + U
	ey = 37
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(ey)
	cg = w & 15
	if 9 < uint32(cg) {
		goto bj
	}
	ch = 48
bk:
	ez = ch + cg
	*(*uint8)(unsafe.Add(a, uint32(aS+2))) = uint8(ez)
	if 159 < uint32(aR) {
		goto bl
	}
	ci = 48
bm:
	eA = int32(uint32(aR)>>4) + ci
	*(*uint8)(unsafe.Add(a, uint32(aS+1))) = uint8(eA)
	aT = b9
bn:
	cj = aP + 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if ck != 0 {
		T = V
		U = aT
		b8 = ck
		aP = cj
		goto bg
	}
	ap = V
	aq = aT
bo:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq+3 < eB {
		goto bp
	}
	m.StepsLeft = b - 1
	cl = Fn5202(m, ap, c+12)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto b
	}
	if cl == 0 {
		d = ap
		goto a
	}
	aU = cl
bq:
	eD = 64
	*(*uint8)(unsafe.Add(a, uint32(aU+aq))) = uint8(eD)
	ar = aU
	as = aq + 1
	goto E
bf:
	ap = S
	aq = aN
	goto bo
bh:
	if v <= 0 {
		goto br
	}
	if 1048575 < uint32(v) {
		d = T
		goto a
	}
	ca = 1048576
	cb = 1
	cc = int32(uint32(v+cb) >> (uint(cb) % 32))
	if uint32(ca-cc) < uint32(v) {
		goto bs
	}
	cd = cc + v
bt:
	aQ = cd
bu:
	ev = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	ce = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, T, aQ+1)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto b
	}
	if ce == 0 {
		d = T
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aQ
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	V = ce
	w = ex
	goto bi
br:
	aQ = 80
	goto bu
bs:
	cd = ca
	goto bt
q:
	*(*uint8)(unsafe.Add(a, uint32(V+U))) = uint8(w)
	aT = U + 1
	goto bn
bj:
	ch = 55
	goto bk
bl:
	ci = 55
	goto bm
bp:
	aU = ap
	goto bq
F:
	y = ar
	p = as
	goto i
G:
	y = ar
	p = as
	goto i
I:
	if x <= 0 {
		goto bv
	}
	if 1048575 < uint32(x) {
		d = W
		goto a
	}
	co = 1048576
	cp = 1
	cq = int32(uint32(x+cp) >> (uint(cp) % 32))
	if uint32(co-cq) < uint32(x) {
		goto bw
	}
	cr = cq + x
bx:
	aX = cr
by:
	eE = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	cs = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, W, aX+1)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto b
	}
	if cs == 0 {
		d = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	au = cs
	ct = eG
	goto J
bv:
	aX = 80
	goto by
bw:
	cr = co
	goto bx
K:
	g = y
	h = p
	goto c
L:
	aY = y
	cB = cz
	cC = cy
	goto M
bc:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f+3 < eN {
		goto bz
	}
	m.StepsLeft = b - 1
	cD = Fn5202(m, e, c+12)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto b
	}
	if cD == 0 {
		d = e
		goto a
	}
	av = cD
bA:
	eP = 12079
	*(*uint16)(unsafe.Add(a, uint32(av+f))) = uint16(eP)
	cE = f + 2
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if cG == 0 {
		g = av
		h = cE
		goto c
	}
	X = av
	Y = cE
	cH = cG
	aZ = cF
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = Y + 3
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z <= cI {
		goto bC
	}
	Z = X
	A = cH
bD:
	cO = 255
	if base.B2i32(uint32((A-48)&cO) < 10)|base.B2i32(uint32((A&-33-65)&cO) < 26) != 0 {
		goto r
	}
	a1 = A & 255
	switch a1 - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 25, 26, 28, 31, 62, 93:
		goto r
	default:
	}
	a2 = Z + Y
	eT = 37
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(eT)
	cP = A & 15
	if 9 < uint32(cP) {
		goto bE
	}
	cQ = 48
bF:
	eU = cQ + cP
	*(*uint8)(unsafe.Add(a, uint32(a2+2))) = uint8(eU)
	if 159 < uint32(a1) {
		goto bG
	}
	cR = 48
bH:
	eV = int32(uint32(a1)>>4) + cR
	*(*uint8)(unsafe.Add(a, uint32(a2+1))) = uint8(eV)
	a3 = cI
bI:
	cS = aZ + 1
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if cT != 0 {
		X = Z
		Y = a3
		cH = cT
		aZ = cS
		goto bB
	}
	g = Z
	h = a3
	goto c
bz:
	av = e
	goto bA
bC:
	if z <= 0 {
		goto bJ
	}
	if 1048575 < uint32(z) {
		d = X
		goto a
	}
	cJ = 1048576
	cK = 1
	cL = int32(uint32(z+cK) >> (uint(cK) % 32))
	if uint32(cJ-cL) < uint32(z) {
		goto bK
	}
	cM = cL + z
bL:
	a0 = cM
bM:
	eQ = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	cN = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, X, a0+1)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto b
	}
	if cN == 0 {
		d = X
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	Z = cN
	A = eS
	goto bD
bJ:
	a0 = 80
	goto bM
bK:
	cM = cJ
	goto bL
r:
	*(*uint8)(unsafe.Add(a, uint32(Z+Y))) = uint8(A)
	a3 = Y + 1
	goto bI
bE:
	cQ = 55
	goto bF
bG:
	cR = 55
	goto bH
bd:
	g = e
	h = f
	goto c
be:
	g = e
	h = f
	goto c
N:
	n = h
	l = g
	goto k
e:
	c1 = g
	c2 = h
	a8 = j
	goto V
O:
	a9 = g
	ba = h
	bb = cV
	c3 = j
	goto W
P:
	ax = 1
	goto g
Q:
	ax = 0
	goto g
S:
	ax = 0
	goto g
T:
	m.StepsLeft = b - 1
	c0 = Fn5202(m, g, c+12)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto b
	}
	if c0 == 0 {
		d = g
		goto a
	}
	a6 = c0
	goto U
X:
	n = ba
	l = a9
	goto k
Z:
	if B <= 0 {
		goto bN
	}
	if 1048575 < uint32(B) {
		d = ab
		goto a
	}
	c6 = 1048576
	c7 = 1
	c8 = int32(uint32(B+c7) >> (uint(c7) % 32))
	if uint32(c6-c8) < uint32(B) {
		goto bO
	}
	c9 = c8 + B
bP:
	bd = c9
bQ:
	e8 = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	da = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, ab, bd+1)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto b
	}
	if da == 0 {
		d = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	ac = da
	C = fa
	goto aa
bN:
	bd = 80
	goto bQ
bO:
	c9 = c6
	goto bP
j:
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(C)
	bg = aa + 1
	goto af
ab:
	dd = 55
	goto ac
ad:
	de = 55
	goto ae
ag:
	bh = n + 1
	ff = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bh < ff {
		goto bR
	}
	m.StepsLeft = b - 1
	dh = Fn5202(m, l, c+12)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto b
	}
	if dh == 0 {
		d = l
		goto a
	}
	ay = dh
bS:
	fh = 63
	*(*uint8)(unsafe.Add(a, uint32(n+ay))) = uint8(fh)
	di = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if dj == 0 {
		goto bT
	}
	dk = dj
	ad = ay
	bi = bh
	bj = di
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = bi + 1
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D <= bk {
		goto bV
	}
	dq = dk
	az = ad
bW:
	*(*uint8)(unsafe.Add(a, uint32(az+bi))) = uint8(dq)
	dr = bj + 1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if ds != 0 {
		dk = ds
		ad = az
		bi = bk
		bj = dr
		goto bU
	}
	i = az
	k = bk
	goto d
bR:
	ay = l
	goto bS
bT:
	i = ay
	k = bh
	goto d
bV:
	if D <= 0 {
		goto bX
	}
	if 1048575 < uint32(D) {
		d = ad
		goto a
	}
	dl = 1048576
	dm = 1
	dn = int32(uint32(D+dm) >> (uint(dm) % 32))
	if uint32(dl-dn) < uint32(D) {
		goto bY
	}
	do = dn + D
bZ:
	bl = do
b0:
	fi = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	dp = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, ad, bl+1)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto b
	}
	if dp == 0 {
		d = ad
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bl
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	dq = fk
	az = dp
	goto bW
bX:
	bl = 80
	goto b0
bY:
	do = dl
	goto bZ
ah:
	i = l
	k = n
	goto d
ai:
	aA = l
	goto aj
ak:
	i = aA
	k = du
	goto d
am:
	if E <= 0 {
		goto b1
	}
	if 1048575 < uint32(E) {
		d = ae
		goto a
	}
	dz = 1048576
	dA = 1
	dB = int32(uint32(E+dA) >> (uint(dA) % 32))
	if uint32(dz-dB) < uint32(E) {
		goto b2
	}
	dC = dB + E
b3:
	bn = dC
b4:
	fp = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	dD = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, ae, bn+1)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto b
	}
	if dD == 0 {
		d = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bn
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	ag = dD
	F = fr
	goto an
b1:
	bn = 80
	goto b4
b2:
	dC = dz
	goto b3
l:
	*(*uint8)(unsafe.Add(a, uint32(ag+af))) = uint8(F)
	bq = af + 1
	goto as
ao:
	dG = 55
	goto ap
aq:
	dH = 55
	goto ar
at:
	aB = i
	goto ay
au:
	br = 80
	goto ax
av:
	dN = dK
	goto aw
az:
	J = aB
	aC = dP
	goto m
aB:
	if H <= 0 {
		goto b5
	}
	if 1048575 < uint32(H) {
		d = ah
		goto a
	}
	dU = 1048576
	dV = 1
	dW = int32(uint32(H+dV) >> (uint(dV) % 32))
	if uint32(dU-dW) < uint32(H) {
		goto b6
	}
	dX = dW + H
b7:
	bt = dX
b8:
	fz = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	dY = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, ah, bt+1)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto b
	}
	if dY == 0 {
		d = ah
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	aj = dY
	I = fB
	goto aC
b5:
	bt = 80
	goto b8
b6:
	dX = dU
	goto b7
n:
	*(*uint8)(unsafe.Add(a, uint32(aj+ai))) = uint8(I)
	bw = ai + 1
	goto aH
aD:
	d1 = 55
	goto aE
aF:
	d2 = 55
	goto aG
aI:
	bx = J
	goto aN
aJ:
	d9 = 81
	goto aM
aK:
	d8 = 1048577
	goto aL
}
func Fn12529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aB, g2, c, i, g3, g4, g5, dd, aC, g6, de, df, dg, z, g7, g8 int32
	var g9, aD, ha, dh, di, hb, dj, dk, f, x, hc, dl, hd, dm, he, hf int32
	var dn, do, dp, r, dq, dr, ds, s, aE, dt, aF, aG, aH, V, du, aI int32
	var aJ, hg, dv, dw, dx, hh, hi, aK, W, hj, X, dy, hk, hl, hm, aL int32
	var aM, dz, dA, dB, dC, hn, ho, dD, hp, hq, A, Y, hr, d, dE, aN int32
	var dF, dG, aO, aP, aQ, Z, dH, aR, aS, hs, dI, ht, dJ, hu, hv, hw int32
	var hx, dK, dL, hy, hz, hA, aT, aU, n, dM, hB, dN, hC, aV, dO, dP int32
	var hD, dQ, aW, aa, aX, aY, dR, dS, ab, ac, hE, F, hF, dT, dU, hG int32
	var hH, hI, dV, dW, ad, dX, aZ, dY, a0, a1, a2, ae, dZ, a3, a4, d0 int32
	var d1, a5, hJ, a6, d2, d3, hK, hL, hM, hN, hO, hP, a7, hQ, hR, hS int32
	var hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8 int32
	var d4, h9, d5, d6, ia, ib, ic, a8, a9, id, ie, ig, ih, ii, ij, ik int32
	var d7, il, im, in, io, ip, iq, ir, is, it, iu, d8, ba, iv, iw, ix int32
	var iy, iz, d9, iA, iB, iC, iD, iE, iF, ea, bb, iG, iH, iI, eb, iJ int32
	var G, af, iK, t, iL, ec, iM, iN, iO, bc, H, iP, I, ag, iQ, u int32
	var iR, ed, iS, ee, iT, iU, iV, ef, iW, iX, iY, iZ, J, bd, eg, eh int32
	var i0, ei, ej, be, ek, bf, K, L, bg, i1, i2, el, em, en, ah, ai int32
	var i3, i4, i5, eo, i6, N, aj, i7, v, i8, ep, i9, ja, jb, jc, jd int32
	var je, jf, jg, jh, eq, ji, jj, jk, jl, bh, jm, jn, er, jo, jp, jq int32
	var jr, bi, es, et, js, jt, ju, jv, jw, jx, jy, jz, jA, j, eu, ak int32
	var jB, jC, ev, jD, jE, ew, ex, ey, jF, bj, ez, jG, jH, jI, jJ, jK int32
	var jL, y, jM, jN, eA, jO, jP, jQ, jR, eB, jS, jT, jU, jV, bk, eC int32
	var jW, jX, jY, jZ, j0, j1, j2, eD, j3, bl, eE, bm, bn, bo, al, eF int32
	var bp, bq, j4, eG, br, j5, j6, j7, B, C, q, eH, j8, eI, h, eJ int32
	var bs, eK, O, P, j9, eL, ka, eM, kb, kc, kd, ke, D, kf, kg, kh int32
	var ki, eN, kj, bt, bu, o, kk, kl, km, bv, eO, eP, kn, eQ, bw, am int32
	var bx, by, eR, eS, an, ao, ko, Q, kp, eT, eU, kq, kr, ks, eV, eW int32
	var R, kt, eX, ku, eY, eZ, e0, e1, k, bz, e2, bA, bB, bC, ap, e3 int32
	var bD, bE, kv, e4, e5, kw, S, e6, kx, ky, kz, bF, bG, e7, kA, e8 int32
	var e9, bH, fa, fb, bI, bJ, bK, aq, fc, bL, bM, T, kB, kC, fd, fe int32
	var kD, kE, ar, bN, kF, as, ff, kG, kH, kI, bO, bP, fg, kJ, bQ, kK int32
	var kL, kM, kN, kO, kP, at, kQ, kR, kS, kT, kU, bR, kV, kW, kX, kY int32
	var kZ, k0, k1, k2, k3, k4, k5, p, k6, k7, k8, fh, k9, fi, g, au int32
	var bS, bT, fj, fk, fl, bU, fm, fn, bV, bW, fo, fp, fq, bX, fr, fs int32
	var bY, bZ, ft, fu, fv, b0, fw, fx, b1, b2, fy, fz, fA, b3, fB, fC int32
	var b4, b5, fD, fE, fF, b6, fG, fH, b7, b8, fI, fJ, fK, b9, fL, fM int32
	var E, ca, cb, cc, fN, fO, fP, cd, fQ, ce, cf, cg, ch, fR, fS, fT int32
	var ci, fU, cj, ck, cl, cm, fV, fW, fX, cn, fY, co, cp, cq, fZ, f0 int32
	var f1, cr, f2, f3, cs, ct, f4, f5, f6, cu, f7, f8, la, lb, f9, cv int32
	var cw, cx, ga, gb, gc, cy, gd, cz, cA, cB, ge, gf, gg, cC, gh, gi int32
	var gj, cD, cE, cF, gk, gl, gm, cG, gn, cH, cI, cJ, gp, gq, gr, cK int32
	var gs, gt, cL, cM, gu, gv, gw, cN, gx, gy, lc, ld, le, lf, lg, lh int32
	var l, li, lj, lk, gz, ll, gA, lm, gB, cO, gC, cP, cQ, gD, ln, gE int32
	var av, gF, gG, cR, gH, gI, lo, cS, lp, cT, gJ, aw, lq, lr, ls, lt int32
	var lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, gK, lI int32
	var gL, lJ, cU, lK, cV, gM, cW, cX, cY, ax, gN, cZ, c0, gO, U, gP int32
	var gQ, gR, ay, c1, gS, c2, c3, c4, az, gT, c5, c6, lL, w, lM, lN int32
	var lO, lP, lQ, lR, lS, lT, gU, c7, gV, c8, c9, da, aA, gW, db, dc int32
	var gX, lU, lV, lW, lX, gY, lY, gZ, g0, g1, lZ, l7, e int32
	var l8 int64
	_, _, _, _ = hp, hO, jM, kT
	aB = 0
	g2 = m.G0
	c = g2 - 176
	m.G0 = c
	i = -1
	g3 = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	switch g3 - 1 {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	default:
	case 6:
		goto ax
	case 7:
		goto ay
	case 8, 12:
		goto az
	case 10:
		goto aA
	}
	jy = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	jz = Fn5304(m, jy)
	b = m.M
	a = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	if jz < 0 {
		e = i
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	eu = 0
	if base.B2i32(j == eu)|base.B2i32(l2 == eu) != 0 {
		bk = -1
		goto z
	}
	ak = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if ak&16 != 0 {
		goto aB
	}
	jC = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if jC == 18 {
		goto A
	}
	ev = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	if ev == 0 {
		goto A
	}
	if ak&64 != 0 {
		goto q
	}
	jD = *(*int32)(unsafe.Add(b, uint32(ev)+4))
	if int32(uint32(ak&32)>>5)|base.B2i32(jD != 13) == 0 {
		goto q
	}
aC:
	m.StepsLeft = a - 1
	Fn5338(m, j, l2)
	b = m.M
	a = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
B:
	bk = 0
z:
	eC = bk
aD:
	if eC < 0 {
		e = i
		goto b
	}
	jW = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	jX = Fn5347(m, jW)
	b = m.M
	a = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	if jX < 0 {
		e = i
		goto b
	}
	jZ = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if jZ != 14 {
		e = 0
		goto b
	}
	j0 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	j1 = Fn5296(m, j0, 1, 8992977)
	b = m.M
	a = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	e = j1
b:
	m.G0 = c + 176
	m.StepsLeft = a
	return e
C:
	if g0 == 0 {
		goto aE
	}
D:
	m.StepsLeft = a - 1
	Fn4598(m, c+8)
	b = m.M
	a = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	e = g1
	goto b
c:
	gY = *(*int32)(unsafe.Add(b, uint32(c)+52))
	lY = *(*int32)(unsafe.Add(b, uint32(gY)))
	gZ = lY - 1
	*(*int32)(unsafe.Add(b, uint32(gY))) = gZ
	g0 = gZ
	g1 = -1
	goto C
i:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	eH = 0
	m.StepsLeft = a - 1
	Fn4539(m, c - -64, 8, eH, eH)
	b = m.M
	a = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	eI = dj
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(eI)))
	if h != 0 {
		goto aG
	}
	m.StepsLeft = a - 1
	Fn4598(m, c - -64)
	b = m.M
	a = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	p = 0
	k6 = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if k6 != 0 {
		l = p
		goto g
	}
	k7 = *(*int32)(unsafe.Add(b, _consts[27]))
	if k7 != 0 {
		l = p
		goto g
	}
	k8 = *(*int32)(unsafe.Add(b, _consts[28]))
	fh = *(*int32)(unsafe.Add(b, uint32(l2)+36))
	if fh == 0 {
		goto aH
	}
	m.StepsLeft = a - 1
	k9 = Fn12416(m, fh, k8)
	b = m.M
	a = m.StepsLeft
	fi = k9
aI:
	if fi != 0 {
		goto aJ
	}
	lf = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	lg = Fn5296(m, lf, 1, 8899711)
	b = m.M
	a = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	if lg < 0 {
		goto c
	}
	l = 1
g:
	li = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	lj = Fn5296(m, li, 1, 8851839)
	b = m.M
	a = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if lj < 0 {
		goto c
	}
	if l == 0 {
		goto aK
	}
aL:
	gK = *(*int32)(unsafe.Add(b, uint32(c)+52))
	lI = *(*int32)(unsafe.Add(b, uint32(gK)))
	gL = lI - 1
	*(*int32)(unsafe.Add(b, uint32(gK))) = gL
	g0 = gL
	g1 = 0
	goto C
E:
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = eD
	j3 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = j3
	if f == 0 {
		br = l3
		goto F
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	eE = int32(*(*uint8)(unsafe.Add(b, _consts[29])))
	if base.B2i32(bl == 0)|base.B2i32(bl != eE) != 0 {
		bp = bl
		bq = eE
		goto G
	}
	bm = f + 1
	bn = 8705942
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(bn))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if al == 0 {
		bp = al
		bq = bo
		goto G
	}
	eF = 1
	if al == bo {
		bm = bm + eF
		bn = bn + eF
		goto aM
	}
	bp = al
	bq = bo
G:
	if bp-bq == 0 {
		br = l3
		goto F
	}
	j4 = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if j4 != 0 {
		goto aN
	}
	eG = 0
aO:
	br = eG
F:
	j5 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	j6 = Fn12532(m, j5, c+56)
	b = m.M
	a = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	if j6 < 0 {
		goto c
	}
	B = br
	C = 0
	goto i
f:
	e = -1
	goto b
au:
	bi = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	es = *(*int32)(unsafe.Add(b, uint32(l2)+36))
	if es == 0 {
		goto H
	}
	et = *(*int32)(unsafe.Add(b, uint32(es)+12))
	if et == 0 {
		goto H
	}
	m.StepsLeft = a - 1
	js = Fn5327(m, bi, et)
	b = m.M
	a = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	if js < 0 {
		goto f
	}
	m.StepsLeft = a - 1
	ju = Fn5296(m, bi, 1, 8853619)
	b = m.M
	a = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	if ju < 0 {
		e = i
		goto b
	}
H:
	m.StepsLeft = a - 1
	jw = Fn12537(m, bi, l2)
	b = m.M
	a = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	e = jw
	goto b
aw:
	bh = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	jm = Fn5296(m, bh, 9, 8778361)
	b = m.M
	a = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	if jm < 0 {
		goto f
	}
	er = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	if er != 0 {
		goto aP
	}
aQ:
	m.StepsLeft = a - 1
	jq = Fn5296(m, bh, 3, 8851449)
	b = m.M
	a = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	e = jq
	goto b
ax:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l6 == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	eg = 58
	m.StepsLeft = a - 1
	eh = Fn18577(m, bd, eg)
	b = m.M
	a = m.StepsLeft
	i0 = int32(*(*uint8)(unsafe.Add(b, uint32(eh))))
	if i0 == eg {
		goto aR
	}
	ei = 0
aS:
	if ei != 0 {
		goto f
	}
	ej = 8598245
	be = 0
	ek = int32(*(*uint8)(unsafe.Add(b, uint32(bd))))
	if ek == be {
		ah = ej
		ai = be
		goto s
	}
	bf = bd + 1
	K = ej
	L = ek
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bg == 0 {
		goto aU
	}
	if L == bg {
		goto I
	}
	m.StepsLeft = a - 1
	i1 = Fn18479(m, L)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i2 = Fn18479(m, bg)
	b = m.M
	a = m.StepsLeft
	if i1 == i2 {
		goto I
	}
	ah = K
	ai = L
s:
	m.StepsLeft = a - 1
	i3 = Fn18479(m, ai)
	b = m.M
	a = m.StepsLeft
	i4 = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	m.StepsLeft = a - 1
	i5 = Fn18479(m, i4)
	b = m.M
	a = m.StepsLeft
	if i3-i5 == 0 {
		goto f
	}
	eo = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	if eo == 0 {
		goto r
	}
	i6 = m.G0
	N = i6 - 16
	m.G0 = N
	aj = eo
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i7 = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if i7 == 0 {
		ep = 0
		goto J
	}
	*(*int32)(unsafe.Add(b, uint32(N)+12)) = 4
	m.StepsLeft = a - 1
	v = Fn5075(m, aj, N+12)
	b = m.M
	a = m.StepsLeft
	if v < 0 {
		goto l
	}
	if uint32(v) <= 255 {
		goto aW
	}
	if base.B2i32(uint32(v) < 55296)|base.B2i32(uint32(v-57344) < 8190) != 0 {
		goto t
	}
	if 1048575 < uint32(v-65536) {
		goto l
	}
t:
	i8 = *(*int32)(unsafe.Add(b, uint32(N)+12))
	aj = aj + i8
	goto aV
ay:
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l6 == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	if H == 0 {
		goto m
	}
	iP = m.G0
	I = iP - 16
	m.G0 = I
	ag = H
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iQ = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if iQ == 0 {
		ed = 0
		goto K
	}
	*(*int32)(unsafe.Add(b, uint32(I)+12)) = 4
	m.StepsLeft = a - 1
	u = Fn5075(m, ag, I+12)
	b = m.M
	a = m.StepsLeft
	if u < 0 {
		goto n
	}
	if uint32(u) <= 255 {
		goto aY
	}
	if base.B2i32(uint32(u) < 55296)|base.B2i32(uint32(u-57344) < 8190) != 0 {
		goto u
	}
	if 1048575 < uint32(u-65536) {
		goto n
	}
u:
	iR = *(*int32)(unsafe.Add(b, uint32(I)+12))
	ag = ag + iR
	goto aX
av:
	iI = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l6 == 0 {
		goto v
	}
	eb = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	if eb == 0 {
		goto v
	}
	iJ = m.G0
	G = iJ - 16
	m.G0 = G
	af = eb
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iK = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if iK == 0 {
		ec = 0
		goto L
	}
	*(*int32)(unsafe.Add(b, uint32(G)+12)) = 4
	m.StepsLeft = a - 1
	t = Fn5075(m, af, G+12)
	b = m.M
	a = m.StepsLeft
	if t < 0 {
		goto o
	}
	if uint32(t) <= 255 {
		goto a0
	}
	if base.B2i32(uint32(t) < 55296)|base.B2i32(uint32(t-57344) < 8190) != 0 {
		goto w
	}
	if 1048575 < uint32(t-65536) {
		goto o
	}
w:
	iL = *(*int32)(unsafe.Add(b, uint32(G)+12))
	af = af + iL
	goto aZ
az:
	ix = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	iy = Fn5304(m, ix)
	b = m.M
	a = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	if iy < 0 {
		e = i
		goto b
	}
	d9 = c - -64
	base.MemoryCopy(m, d9, l2, int32(96))
	*(*int64)(unsafe.Add(b, uint32(c)+76)) = 0
	iA = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	iB = Fn5334(m, iA, d9)
	b = m.M
	a = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	if iB < 0 {
		e = i
		goto b
	}
	iD = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	iE = Fn5347(m, iD)
	b = m.M
	a = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	if iE < 0 {
		e = i
		goto b
	}
	ea = l2 + 12
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = *(*int32)(unsafe.Add(b, uint32(ea)))
	if bb == 0 {
		goto a2
	}
	m.StepsLeft = a - 1
	iG = Fn12529(m, l0, l1, bb, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	if 0 <= iG {
		ea = bb + 24
		goto a1
	}
	e = i
	goto b
aA:
	d8 = l2 + 12
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = *(*int32)(unsafe.Add(b, uint32(d8)))
	if ba == 0 {
		e = 0
		goto b
	}
	m.StepsLeft = a - 1
	iv = Fn12529(m, l0, l1, ba, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	if 0 <= iv {
		d8 = ba + 24
		goto a3
	}
	goto f
at:
	if l6 != 0 {
		goto a4
	}
a5:
	if l5 < 0 {
		z = aB
		goto x
	}
	dd = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if dd == 0 {
		z = aB
		goto x
	}
	aC = dd
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g6 = *(*int32)(unsafe.Add(b, uint32(aC)+4))
	de = g6 - 6
	df = base.B2i32(uint32(de) < 4294967293)
	if 4294967292 < uint32(de) {
		z = df
		goto x
	}
	dg = *(*int32)(unsafe.Add(b, uint32(aC)+24))
	if dg != 0 {
		aC = dg
		goto a6
	}
	z = df
x:
	g7 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	g8 = Fn5296(m, g7, 1, 8852215)
	b = m.M
	a = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if g8 < 0 {
		e = i
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(c)+56)) = 0
	aD = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = aD
	ha = *(*int32)(unsafe.Add(b, uint32(aD)))
	*(*int32)(unsafe.Add(b, uint32(aD))) = ha + 1
	dh = 8
	di = 0
	m.StepsLeft = a - 1
	Fn4539(m, c+dh, dh, di, di)
	b = m.M
	a = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	dj = l2 + 44
	dk = dj
	f = aB
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(dk)))
	if x != 0 {
		goto a8
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l2)+36))
	if Y != 0 {
		goto a9
	}
	d = 0
ba:
	if d != l3 {
		goto bb
	}
bc:
	hs = *(*int32)(unsafe.Add(b, _consts[30]))
	dI = *(*int32)(unsafe.Add(b, uint32(l2)+36))
	if dI == 0 {
		goto bd
	}
	m.StepsLeft = a - 1
	ht = Fn12416(m, dI, hs)
	b = m.M
	a = m.StepsLeft
	dJ = ht
be:
	if dJ != 0 {
		goto bf
	}
bg:
	hu = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = hu
	hv = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	hw = Fn12532(m, hv, c+56)
	b = m.M
	a = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if hw < 0 {
		goto c
	}
	B = l3
	C = base.B2i32(f != 0)
	goto i
a4:
	g4 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	g5 = Fn18814(m, g4, 0, 1)
	b = m.M
	a = m.StepsLeft
	if g5 != 0 {
		e = i
		goto b
	}
	goto a5
a:
	m.StepsLeft = a
	return 0
a8:
	hc = *(*int32)(unsafe.Add(b, _consts[31]))
	dl = *(*int32)(unsafe.Add(b, uint32(x)+36))
	if dl == 0 {
		goto bh
	}
	m.StepsLeft = a - 1
	hd = Fn12416(m, dl, hc)
	b = m.M
	a = m.StepsLeft
	dm = hd
bi:
	if dm == 0 {
		A = f
		goto j
	}
	he = *(*int32)(unsafe.Add(b, uint32(x)+36))
	hf = *(*int32)(unsafe.Add(b, uint32(he)+12))
	if hf == 0 {
		goto bj
	}
	r = *(*int32)(unsafe.Add(b, uint32(x)+8))
	dq = *(*int32)(unsafe.Add(b, uint32(x)+12))
	if dq != 0 {
		goto bk
	}
	s = 8993003
bl:
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	dt = int32(*(*uint8)(unsafe.Add(b, _consts[29])))
	if base.B2i32(aE == 0)|base.B2i32(aE != dt) != 0 {
		aI = aE
		aJ = dt
		goto M
	}
	aF = s + 1
	aG = 8705942
bm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if V == 0 {
		aI = V
		aJ = aH
		goto M
	}
	du = 1
	if V == aH {
		aF = aF + du
		aG = aG + du
		goto bm
	}
	aI = V
	aJ = aH
M:
	if aI-aJ == 0 {
		A = f
		goto j
	}
	hg = *(*int32)(unsafe.Add(b, uint32(c)+52))
	m.StepsLeft = a - 1
	dv = Fn18585(m, s)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dw = Fn4536(m, hg, s, dv)
	b = m.M
	a = m.StepsLeft
	if dw == 0 {
		goto N
	}
	dx = *(*int32)(unsafe.Add(b, uint32(dw)))
	hh = *(*int32)(unsafe.Add(b, uint32(dx)+20))
	hi = *(*int32)(unsafe.Add(b, uint32(dx)+16))
	aK = hh << 4
	W = hi
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aK == 0 {
		goto N
	}
	hj = int32(*(*uint8)(unsafe.Add(b, uint32(W+8))))
	if hj != 0 {
		goto bo
	}
bp:
	dz = 16
	aK = aK - dz
	W = W + dz
	goto bn
j:
	dk = x + 24
	f = A
	goto a7
bh:
	dm = 0
	goto bi
bj:
	dn = *(*int32)(unsafe.Add(b, uint32(x)+12))
	if dn == 0 {
		goto bq
	}
	do = *(*int32)(unsafe.Add(b, uint32(dn)+40))
	if do != 0 {
		goto br
	}
	dp = 8993003
bs:
	A = dp
	goto j
bq:
	A = 8993003
	goto j
br:
	dp = do
	goto bs
bk:
	dr = *(*int32)(unsafe.Add(b, uint32(dq)+40))
	if dr != 0 {
		goto bt
	}
	ds = 8993003
bu:
	s = ds
	goto bl
bt:
	ds = dr
	goto bu
N:
	dA = 0
	dB = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if dB != 0 {
		goto bv
	}
	dC = dA
bw:
	m.StepsLeft = a - 1
	Fn12528(m, c+52, r, dA, dC, dv)
	b = m.M
	a = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ho = Fn18585(m, r)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = 13
	if dB != 0 {
		goto bx
	}
	dD = 8993003
by:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = dD
	m.StepsLeft = a - 1
	hp = Fn4578(m, c+8, r, ho, c - -64)
	b = m.M
	a = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	A = f
	goto j
bo:
	X = *(*int32)(unsafe.Add(b, uint32(W)))
	dy = 1
	if X == r {
		aL = dy
		goto O
	}
	if X == 0 {
		goto bz
	}
	if r == 0 {
		goto bA
	}
	m.StepsLeft = a - 1
	hm = Fn18578(m, X, r)
	b = m.M
	a = m.StepsLeft
	aL = base.B2i32(hm == 0)
O:
	aM = aL
P:
	if aM != 0 {
		A = f
		goto j
	}
	goto bp
bz:
	if r == 0 {
		aL = dy
		goto O
	}
	hk = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	aM = base.B2i32(hk == 0)
	goto P
bA:
	hl = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	aM = base.B2i32(hl == 0)
	goto P
bv:
	dC = s
	goto bw
bx:
	dD = s
	goto by
Q:
	if Y == 0 {
		goto R
	}
	dK = *(*int32)(unsafe.Add(b, uint32(Y)+12))
	if dK == 0 {
		goto R
	}
	n = dK
	dM = 0
bB:
	if d != 0 {
		goto bC
	}
	dN = 0
bD:
	hC = *(*int32)(unsafe.Add(b, uint32(c+52)))
	if d != 0 {
		goto bE
	}
	aV = 8993003
bF:
	m.StepsLeft = a - 1
	dO = Fn4536(m, hC, aV, dN)
	b = m.M
	a = m.StepsLeft
	if dO == 0 {
		goto bG
	}
	dP = *(*int32)(unsafe.Add(b, uint32(dO)))
	hD = *(*int32)(unsafe.Add(b, uint32(dP)+16))
	dQ = *(*int32)(unsafe.Add(b, uint32(dP)+20))
	aW = hD + dQ<<4
	aa = 0
	aX = dQ
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = aW
	dR = 0 - aX
bH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dS = 1
	ab = dR + dS
	if ab == dS {
		dV = aa
		goto bI
	}
	ac = aY - 16
	hE = int32(*(*uint8)(unsafe.Add(b, uint32(aY-8))))
	if hE == 0 {
		aY = ac
		dR = ab
		goto bH
	}
	F = *(*int32)(unsafe.Add(b, uint32(ac)))
	m.StepsLeft = a - 1
	hF = Fn18585(m, F)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dT = Fn4536(m, c+8, F, hF)
	b = m.M
	a = m.StepsLeft
	if dT != 0 {
		goto bJ
	}
bK:
	m.StepsLeft = a - 1
	hI = Fn12531(m, n, F)
	b = m.M
	a = m.StepsLeft
	if hI == 0 {
		goto bL
	}
	dV = F
bI:
	ad = dV
bM:
	if dM == 0 {
		goto bN
	}
	if ad != 0 {
		eD = ad
		goto E
	}
bO:
	if f != 0 {
		goto bP
	}
bQ:
	id = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = id
	ie = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	ig = Fn12532(m, ie, c+56)
	b = m.M
	a = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if ig < 0 {
		goto c
	}
	ii = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	ij = Fn5296(m, ii, 8, 8941141)
	b = m.M
	a = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	if ij < 0 {
		goto c
	}
	d7 = 1
	il = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	im = Fn12535(m, il, d, d7)
	b = m.M
	a = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	if im < 0 {
		goto c
	}
	io = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	ip = Fn5296(m, io, 1, 8943434)
	b = m.M
	a = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if ip < 0 {
		goto c
	}
	B = d
	C = d7
	goto i
a9:
	hr = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	d = hr
	goto ba
bb:
	dE = 0
	if base.B2i32(l3 == dE)|base.B2i32(d == dE) != 0 {
		goto Q
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(aN == 0)|base.B2i32(aN != dF) != 0 {
		aR = aN
		aS = dF
		goto T
	}
	dG = 1
	aO = l3 + dG
	aP = d + dG
bR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	if Z == 0 {
		aR = Z
		aS = aQ
		goto T
	}
	dH = 1
	if Z == aQ {
		aO = aO + dH
		aP = aP + dH
		goto bR
	}
	aR = Z
	aS = aQ
T:
	if aR-aS != 0 {
		goto Q
	}
	goto bc
bd:
	dJ = 0
	goto be
bf:
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 8598245
	goto bg
R:
	dL = 1
	if d == f {
		aT = dL
		goto U
	}
	if d == 0 {
		goto bS
	}
	if f == 0 {
		goto bT
	}
	m.StepsLeft = a - 1
	hA = Fn18578(m, d, f)
	b = m.M
	a = m.StepsLeft
	aT = base.B2i32(hA == 0)
U:
	aU = aT
V:
	if aU != 0 {
		goto bO
	}
	n = 0
	dM = 1
	goto bB
bS:
	if f == 0 {
		aT = dL
		goto U
	}
	hy = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	aU = base.B2i32(hy == 0)
	goto V
bT:
	hz = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	aU = base.B2i32(hz == 0)
	goto V
bC:
	m.StepsLeft = a - 1
	hB = Fn18585(m, d)
	b = m.M
	a = m.StepsLeft
	dN = hB
	goto bD
bE:
	aV = d
	goto bF
bG:
	ad = 0
	goto bM
bL:
	if aa != 0 {
		goto bU
	}
	dW = F
bV:
	aW = ac
	aa = dW
	aX = 0 - ab
	goto S
bJ:
	dU = 0
	hG = *(*int32)(unsafe.Add(b, uint32(dT)))
	m.StepsLeft = a - 1
	hH = Fn12531(m, hG, aV)
	b = m.M
	a = m.StepsLeft
	if hH == dU {
		aW = ac
		aX = dU - ab
		goto S
	}
	goto bK
bU:
	dW = aa
	goto bV
bN:
	dX = 0
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	dY = int32(*(*uint8)(unsafe.Add(b, _consts[32])))
	if base.B2i32(aZ == dX)|base.B2i32(aZ != dY) != 0 {
		a3 = aZ
		a4 = dY
		goto W
	}
	a0 = n + 1
	a1 = 8482407
bW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(a1))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	if ae == 0 {
		a3 = ae
		a4 = a2
		goto W
	}
	dZ = 1
	if ae == a2 {
		a0 = a0 + dZ
		a1 = a1 + dZ
		goto bW
	}
	a3 = ae
	a4 = a2
W:
	d0 = a3 - a4
	if d0 != 0 {
		goto bX
	}
	d1 = l6
bY:
	if d1 != 0 {
		goto c
	}
	if d0 != 0 {
		goto bZ
	}
	a5 = n
b0:
	if a5 != 0 {
		eD = a5
		goto E
	}
	if d != 0 {
		goto b1
	}
	a6 = 0
b2:
	d2 = c + 8
	m.StepsLeft = a - 1
	d3 = Fn18585(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	hK = Fn4536(m, d2, n, d3)
	b = m.M
	a = m.StepsLeft
	if hK != 0 {
		goto b3
	}
	m.StepsLeft = a - 1
	Fn12528(m, c+52, n, 0, d, a6)
	b = m.M
	a = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = d
	m.StepsLeft = a - 1
	hO = Fn4578(m, c+8, n, d3, c - -64)
	b = m.M
	a = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	a7 = n
b4:
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = a7
	hQ = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = hQ
	hR = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	hS = Fn12532(m, hR, c+56)
	b = m.M
	a = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	if hS < 0 {
		goto c
	}
	hU = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	hV = Fn5296(m, hU, 7, 8852769)
	b = m.M
	a = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if hV < 0 {
		goto c
	}
	hX = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	hY = Fn5327(m, hX, a7)
	b = m.M
	a = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	if hY < 0 {
		goto c
	}
	h0 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	h1 = Fn5296(m, h0, 2, 8941334)
	b = m.M
	a = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if h1 < 0 {
		goto c
	}
	h3 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	h4 = Fn12535(m, h3, d, 1)
	b = m.M
	a = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	if h4 < 0 {
		goto c
	}
	h6 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	h7 = Fn5296(m, h6, 1, 8943434)
	b = m.M
	a = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	if h7 < 0 {
		goto c
	}
	if f == 0 {
		goto b5
	}
	d4 = 0
	h9 = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if h9 != 0 {
		goto b6
	}
	d5 = d4
b7:
	B = d5
	C = d4
	goto i
bX:
	d1 = dX
	goto bY
bZ:
	a5 = ad
	goto b0
b1:
	m.StepsLeft = a - 1
	hJ = Fn18585(m, d)
	b = m.M
	a = m.StepsLeft
	a6 = hJ
	goto b2
b3:
	m.StepsLeft = a - 1
	hL = Fn12534(m, c+52, d2, d, a6, l4)
	b = m.M
	a = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	a7 = hL
	goto b4
b5:
	B = l3
	C = 0
	goto i
b6:
	d5 = f
	goto b7
b8:
	ir = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = ir
	is = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	it = Fn12532(m, is, c+56)
	b = m.M
	a = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	if it < 0 {
		goto c
	}
	B = d
	C = 0
	goto i
bP:
	d6 = 1
	if f == d {
		a8 = d6
		goto X
	}
	if f == 0 {
		goto b9
	}
	if d == 0 {
		goto ca
	}
	m.StepsLeft = a - 1
	ic = Fn18578(m, f, d)
	b = m.M
	a = m.StepsLeft
	a8 = base.B2i32(ic == 0)
X:
	a9 = a8
Y:
	if a9 != 0 {
		goto b8
	}
	goto bQ
b9:
	if d == 0 {
		a8 = d6
		goto X
	}
	ia = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	a9 = base.B2i32(ia == 0)
	goto Y
ca:
	ib = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	a9 = base.B2i32(ib == 0)
	goto Y
a2:
	e = 0
	goto b
v:
	iM = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	m.StepsLeft = a - 1
	iN = Fn12535(m, iI, iM, 0)
	b = m.M
	a = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	e = iN
	goto b
cb:
	if ec < 0 {
		e = i
		goto b
	}
	goto v
L:
	m.G0 = G + 16
	goto cb
cc:
	ec = -1
	goto L
o:
	goto cc
a0:
	if 31 < uint32(t) {
		goto w
	}
	if 13 < uint32(t) {
		goto o
	}
	if int32(1)<<(uint(t)%32)&9728 != 0 {
		goto w
	}
	goto o
m:
	m.StepsLeft = a - 1
	iU = Fn5296(m, bc, 4, 8903233)
	b = m.M
	a = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	if iU < 0 {
		goto f
	}
	ef = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	if ef != 0 {
		goto cd
	}
ce:
	m.StepsLeft = a - 1
	iY = Fn5296(m, bc, 3, 8851641)
	b = m.M
	a = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	e = iY
	goto b
cf:
	if ed < 0 {
		goto f
	}
	m.StepsLeft = a - 1
	iS = Fn18593(m, H, 8903235)
	b = m.M
	a = m.StepsLeft
	if iS != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	ee = Fn18585(m, H)
	b = m.M
	a = m.StepsLeft
	if ee == 0 {
		goto m
	}
	iT = int32(*(*uint8)(unsafe.Add(b, uint32(H+ee-1))))
	if iT == 45 {
		e = i
		goto b
	}
	goto m
K:
	m.G0 = I + 16
	goto cf
cg:
	ed = -1
	goto K
n:
	goto cg
aY:
	if 31 < uint32(u) {
		goto u
	}
	if 13 < uint32(u) {
		goto n
	}
	if int32(1)<<(uint(u)%32)&9728 != 0 {
		goto u
	}
	goto n
cd:
	m.StepsLeft = a - 1
	iW = Fn5327(m, bc, ef)
	b = m.M
	a = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	if iW < 0 {
		e = i
		goto b
	}
	goto ce
r:
	m.StepsLeft = a - 1
	jb = Fn5296(m, J, 2, 8835783)
	b = m.M
	a = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	if jb < 0 {
		goto f
	}
	jd = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	je = Fn5327(m, J, jd)
	b = m.M
	a = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	if je < 0 {
		goto f
	}
	m.StepsLeft = a - 1
	jg = Fn5296(m, J, 1, 8952340)
	b = m.M
	a = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if jg < 0 {
		goto f
	}
	eq = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	if eq != 0 {
		goto ch
	}
ci:
	m.StepsLeft = a - 1
	jk = Fn5296(m, J, 2, 8851477)
	b = m.M
	a = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	e = jk
	goto b
aR:
	ei = eh
	goto aS
cj:
	ah = em
	ai = be
	goto s
aU:
	ah = K
	ai = L
	goto s
I:
	el = 1
	em = K + el
	en = int32(*(*uint8)(unsafe.Add(b, uint32(bf))))
	if en != 0 {
		bf = bf + el
		K = em
		L = en
		goto aT
	}
	goto cj
ck:
	if ep < 0 {
		goto f
	}
	i9 = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	m.StepsLeft = a - 1
	ja = Fn18593(m, i9, 8851477)
	b = m.M
	a = m.StepsLeft
	if ja != 0 {
		goto f
	}
	goto r
J:
	m.G0 = N + 16
	goto ck
cl:
	ep = -1
	goto J
l:
	goto cl
aW:
	if 31 < uint32(v) {
		goto t
	}
	if 13 < uint32(v) {
		goto l
	}
	if int32(1)<<(uint(v)%32)&9728 != 0 {
		goto t
	}
	goto l
ch:
	m.StepsLeft = a - 1
	ji = Fn5327(m, J, eq)
	b = m.M
	a = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	if ji < 0 {
		e = i
		goto b
	}
	goto ci
aP:
	m.StepsLeft = a - 1
	jo = Fn5327(m, bh, er)
	b = m.M
	a = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	if jo < 0 {
		e = i
		goto b
	}
	goto aQ
aB:
	m.StepsLeft = a - 1
	Fn5337(m, j, l2)
	b = m.M
	a = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto B
q:
	m.StepsLeft = a - 1
	Fn6046(m)
	b = m.M
	a = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(b, uint32(j)))
	if ew == 0 {
		goto cm
	}
	jS = *(*int32)(unsafe.Add(b, uint32(j)+8))
	jT = *(*int32)(unsafe.Add(b, uint32(j)+12))
	m.StepsLeft = a - 1
	Fn5183(m, jS, l2, ew, jT&1)
	b = m.M
	a = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	goto B
A:
	if ak&64 == 0 {
		goto aC
	}
	goto q
cm:
	ex = 0
	ey = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	if ey != 0 {
		goto cn
	}
	bj = ex
co:
	if bj != 0 {
		goto cp
	}
	ez = 8811059
cq:
	m.StepsLeft = a - 1
	jG = Fn5336(m, j, ez)
	b = m.M
	a = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	if jG < 0 {
		bk = ex
		goto z
	}
	jI = *(*int32)(unsafe.Add(b, uint32(j)+8))
	jJ = *(*int32)(unsafe.Add(b, uint32(j)))
	jK = *(*int32)(unsafe.Add(b, uint32(j)+12))
	m.StepsLeft = a - 1
	Fn5183(m, jI, l2, jJ, jK&1)
	b = m.M
	a = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(j)+8))
	m.StepsLeft = a - 1
	jM = Fn5304(m, y)
	b = m.M
	a = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(b, uint32(y)+12))
	if eA != 0 {
		goto cr
	}
cs:
	eB = 0
	*(*int32)(unsafe.Add(b, uint32(j))) = eB
	eC = eB
	goto aD
cn:
	jF = *(*int32)(unsafe.Add(b, uint32(ey)+60))
	bj = jF
	goto co
cp:
	ez = bj
	goto cq
cr:
	m.StepsLeft = a - 1
	Fn5281(m, eA)
	b = m.M
	a = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = 0
	jP = *(*int32)(unsafe.Add(b, uint32(y)+16))
	m.StepsLeft = a - 1
	Fn5162(m, jP)
	b = m.M
	a = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(b, uint32(y)+20))
	*(*int32)(unsafe.Add(b, uint32(y)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(y)+16)) = jR
	goto cs
aN:
	eG = f
	goto aO
ct:
	m.StepsLeft = a - 1
	Fn4598(m, c - -64)
	b = m.M
	a = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	goto c
e:
	goto ct
p:
	eI = h + 24
	goto aF
h:
	m.StepsLeft = a - 1
	lM = Fn5296(m, q, 1, 8952340)
	b = m.M
	a = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	if lM < 0 {
		goto e
	}
	if w != 0 {
		goto cu
	}
cv:
	if l6 == 0 {
		goto Z
	}
	lS = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	lT = Fn18814(m, lS, 0, 1)
	b = m.M
	a = m.StepsLeft
	if lT != 0 {
		goto e
	}
	gU = *(*int32)(unsafe.Add(b, uint32(h)+8))
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(gU))))
	gV = int32(*(*uint8)(unsafe.Add(b, _consts[32])))
	if base.B2i32(c7 == 0)|base.B2i32(c7 != gV) != 0 {
		db = c7
		dc = gV
		goto aa
	}
	c8 = gU + 1
	c9 = 8482407
cw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	da = int32(*(*uint8)(unsafe.Add(b, uint32(c9))))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(c8))))
	if aA == 0 {
		db = aA
		dc = da
		goto aa
	}
	gW = 1
	if aA == da {
		c8 = c8 + gW
		c9 = c9 + gW
		goto cw
	}
	db = aA
	dc = da
aa:
	if db-dc != 0 {
		goto Z
	}
	gX = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if gX == 0 {
		goto e
	}
	lU = *(*int32)(unsafe.Add(b, uint32(gX)+8))
	if lU == 0 {
		goto e
	}
Z:
	m.StepsLeft = a - 1
	lV = Fn12537(m, q, h)
	b = m.M
	a = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if lV < 0 {
		goto e
	}
	goto p
k:
	lJ = *(*int32)(unsafe.Add(b, uint32(h)+36))
	cU = *(*int32)(unsafe.Add(b, uint32(lJ)+12))
	if cU != 0 {
		goto cx
	}
	U = R
cy:
	if l6 == 0 {
		w = U
		goto h
	}
	gP = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if gP != 0 {
		goto cz
	}
	ay = 8993003
cA:
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	gS = int32(*(*uint8)(unsafe.Add(b, _consts[33])))
	if base.B2i32(c1 == 0)|base.B2i32(c1 != gS) != 0 {
		c5 = c1
		c6 = gS
		goto ab
	}
	c2 = ay + 1
	c3 = 8896996
cB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(c3))))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(c2))))
	if az == 0 {
		c5 = az
		c6 = c4
		goto ab
	}
	gT = 1
	if az == c4 {
		c2 = c2 + gT
		c3 = c3 + gT
		goto cB
	}
	c5 = az
	c6 = c4
ab:
	if c5-c6 == 0 {
		goto e
	}
	if U == 0 {
		w = U
		goto h
	}
	lL = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if lL == 0 {
		goto e
	}
	w = U
	goto h
aG:
	if l6 != 0 {
		goto cC
	}
cD:
	bt = 0
	bu = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if bu == bt {
		w = bt
		goto h
	}
	o = *(*int32)(unsafe.Add(b, uint32(bu)+8))
	if o == 0 {
		w = bt
		goto h
	}
	kk = *(*int32)(unsafe.Add(b, uint32(bu)+12))
	m.StepsLeft = a - 1
	kl = Fn18585(m, o)
	b = m.M
	a = m.StepsLeft
	km = *(*int32)(unsafe.Add(b, uint32(c+52)))
	if o != 0 {
		goto cE
	}
	bv = 8993003
cF:
	m.StepsLeft = a - 1
	eO = Fn4536(m, km, bv, kl)
	b = m.M
	a = m.StepsLeft
	if eO == 0 {
		goto cG
	}
	eP = *(*int32)(unsafe.Add(b, uint32(eO)))
	kn = *(*int32)(unsafe.Add(b, uint32(eP)+16))
	eQ = *(*int32)(unsafe.Add(b, uint32(eP)+20))
	bw = kn + eQ<<4
	am = 0
	bx = eQ
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = bw
	eR = 0 - bx
cH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eS = 1
	an = eR + eS
	if an == eS {
		eV = am
		goto cI
	}
	ao = by - 16
	ko = int32(*(*uint8)(unsafe.Add(b, uint32(by-8))))
	if ko == 0 {
		by = ao
		eR = an
		goto cH
	}
	Q = *(*int32)(unsafe.Add(b, uint32(ao)))
	m.StepsLeft = a - 1
	kp = Fn18585(m, Q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eT = Fn4536(m, c+8, Q, kp)
	b = m.M
	a = m.StepsLeft
	if eT != 0 {
		goto cJ
	}
cK:
	m.StepsLeft = a - 1
	ks = Fn12531(m, kk, Q)
	b = m.M
	a = m.StepsLeft
	if ks == 0 {
		goto cL
	}
	eV = Q
cI:
	R = eV
cM:
	kt = *(*int32)(unsafe.Add(b, _consts[31]))
	eX = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if eX == 0 {
		goto cN
	}
	m.StepsLeft = a - 1
	ku = Fn12416(m, eX, kt)
	b = m.M
	a = m.StepsLeft
	eY = ku
cO:
	if eY != 0 {
		goto cP
	}
	if R != 0 {
		w = R
		goto h
	}
	kJ = *(*int32)(unsafe.Add(b, uint32(h)+36))
	bQ = *(*int32)(unsafe.Add(b, uint32(kJ)+12))
	if bQ != 0 {
		goto cQ
	}
cR:
	m.StepsLeft = a - 1
	kM = Fn18585(m, o)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	kN = Fn12534(m, c+52, c+8, o, kM, l4)
	b = m.M
	a = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	bR = kN
cS:
	m.StepsLeft = a - 1
	kV = Fn5296(m, q, 7, 8852769)
	b = m.M
	a = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if kV < 0 {
		goto e
	}
	m.StepsLeft = a - 1
	kX = Fn5327(m, q, bR)
	b = m.M
	a = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	if kX < 0 {
		goto e
	}
	m.StepsLeft = a - 1
	kZ = Fn5296(m, q, 2, 8941334)
	b = m.M
	a = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if kZ < 0 {
		goto e
	}
	m.StepsLeft = a - 1
	k1 = Fn12535(m, q, o, 1)
	b = m.M
	a = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if k1 < 0 {
		goto e
	}
	m.StepsLeft = a - 1
	k3 = Fn5296(m, q, 1, 8943434)
	b = m.M
	a = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if k3 < 0 {
		goto e
	}
	w = bR
	goto h
cC:
	eJ = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if eJ != 0 {
		goto cT
	}
cU:
	eK = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	O = Fn18585(m, eK)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	P = Fn5014(m, O&-8+24)
	b = m.M
	a = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(P)+12)) = O
	*(*int32)(unsafe.Add(b, uint32(P)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(P))) = 94489280513
	eL = P + 16
	if O != 0 {
		goto cV
	}
cW:
	ka = 0
	*(*uint8)(unsafe.Add(b, uint32(O+eL))) = uint8(ka)
	D = P
cX:
	m.StepsLeft = a - 1
	kf = Fn4584(m, c - -64, D)
	b = m.M
	a = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	kh = int32(*(*uint8)(unsafe.Add(b, uint32(D)+4)))
	if kh&64 != 0 {
		goto ad
	}
	ki = *(*int32)(unsafe.Add(b, uint32(D)))
	eN = ki - 1
	*(*int32)(unsafe.Add(b, uint32(D))) = eN
	if eN != 0 {
		goto ad
	}
	m.StepsLeft = a - 1
	Fn4966(m, D)
	b = m.M
	a = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
ad:
	if kf == 0 {
		goto e
	}
	goto cD
cY:
	eM = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	kb = Fn18585(m, bs)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	kc = Fn18585(m, eM)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	kd = Fn4534(m, bs, kb, 8993003, 1, eM, kc)
	b = m.M
	a = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	D = kd
	goto cX
cT:
	bs = *(*int32)(unsafe.Add(b, uint32(eJ)+8))
	if bs != 0 {
		goto cY
	}
	goto cU
cV:
	base.MemoryCopy(m, eL, eK, O)
	goto cW
cE:
	bv = o
	goto cF
cG:
	R = 0
	goto cM
cL:
	if am != 0 {
		goto cZ
	}
	eW = Q
c0:
	bw = ao
	am = eW
	bx = 0 - an
	goto ac
cJ:
	eU = 0
	kq = *(*int32)(unsafe.Add(b, uint32(eT)))
	m.StepsLeft = a - 1
	kr = Fn12531(m, kq, bv)
	b = m.M
	a = m.StepsLeft
	if kr == eU {
		bw = ao
		bx = eU - an
		goto ac
	}
	goto cK
cZ:
	eW = am
	goto c0
cN:
	eY = 0
	goto cO
cP:
	eZ = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if eZ != 0 {
		goto c1
	}
	k = 8993003
c2:
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	e2 = int32(*(*uint8)(unsafe.Add(b, _consts[29])))
	if base.B2i32(bz == 0)|base.B2i32(bz != e2) != 0 {
		bD = bz
		bE = e2
		goto ae
	}
	bA = k + 1
	bB = 8705942
c3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(bA))))
	if ap == 0 {
		bD = ap
		bE = bC
		goto ae
	}
	e3 = 1
	if ap == bC {
		bA = bA + e3
		bB = bB + e3
		goto c3
	}
	bD = ap
	bE = bC
ae:
	if bD-bE == 0 {
		goto p
	}
	kv = *(*int32)(unsafe.Add(b, uint32(h)+36))
	e4 = *(*int32)(unsafe.Add(b, uint32(kv)+12))
	if C != 0 {
		goto c4
	}
	if e4 == 0 {
		goto k
	}
c5:
	e7 = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	kA = Fn18585(m, e7)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e8 = Fn4536(m, c+8, e7, kA)
	b = m.M
	a = m.StepsLeft
	if e8 != 0 {
		goto c6
	}
c7:
	T = *(*int32)(unsafe.Add(b, uint32(h)+8))
	kB = *(*int32)(unsafe.Add(b, uint32(c)+52))
	m.StepsLeft = a - 1
	kC = Fn18585(m, k)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fd = Fn4536(m, kB, k, kC)
	b = m.M
	a = m.StepsLeft
	if fd == 0 {
		goto k
	}
	fe = *(*int32)(unsafe.Add(b, uint32(fd)))
	kD = *(*int32)(unsafe.Add(b, uint32(fe)+20))
	kE = *(*int32)(unsafe.Add(b, uint32(fe)+16))
	ar = kE
	bN = kD << 4
c8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bN == 0 {
		goto k
	}
	kF = int32(*(*uint8)(unsafe.Add(b, uint32(ar+8))))
	if kF != 0 {
		goto c9
	}
da:
	fg = 16
	ar = ar + fg
	bN = bN - fg
	goto c8
c1:
	e0 = *(*int32)(unsafe.Add(b, uint32(eZ)+40))
	if e0 != 0 {
		goto db
	}
	e1 = 8993003
dc:
	k = e1
	goto c2
db:
	e1 = e0
	goto dc
c4:
	if e4 != 0 {
		goto c5
	}
	e5 = *(*int32)(unsafe.Add(b, uint32(l2)+36))
	if e5 != 0 {
		goto dd
	}
	S = 0
de:
	e6 = 1
	if S == k {
		bF = e6
		goto af
	}
	if S == 0 {
		goto df
	}
	if k == 0 {
		goto dg
	}
	m.StepsLeft = a - 1
	kz = Fn18578(m, S, k)
	b = m.M
	a = m.StepsLeft
	bF = base.B2i32(kz == 0)
af:
	bG = bF
ag:
	if bG == 0 {
		goto p
	}
	goto k
dd:
	kw = *(*int32)(unsafe.Add(b, uint32(e5)+8))
	S = kw
	goto de
df:
	if k == 0 {
		bF = e6
		goto af
	}
	kx = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	bG = base.B2i32(kx == 0)
	goto ag
dg:
	ky = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	bG = base.B2i32(ky == 0)
	goto ag
c6:
	e9 = *(*int32)(unsafe.Add(b, uint32(e8)))
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(e9))))
	fa = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(bH == 0)|base.B2i32(bH != fa) != 0 {
		bL = bH
		bM = fa
		goto ah
	}
	fb = 1
	bI = e9 + fb
	bJ = k + fb
dh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(bJ))))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(bI))))
	if aq == 0 {
		bL = aq
		bM = bK
		goto ah
	}
	fc = 1
	if aq == bK {
		bI = bI + fc
		bJ = bJ + fc
		goto dh
	}
	bL = aq
	bM = bK
ah:
	if bL-bM == 0 {
		goto k
	}
	goto c7
c9:
	as = *(*int32)(unsafe.Add(b, uint32(ar)))
	ff = 1
	if as == T {
		bO = ff
		goto ai
	}
	if as == 0 {
		goto di
	}
	if T == 0 {
		goto dj
	}
	m.StepsLeft = a - 1
	kI = Fn18578(m, as, T)
	b = m.M
	a = m.StepsLeft
	bO = base.B2i32(kI == 0)
ai:
	bP = bO
aj:
	if bP != 0 {
		goto p
	}
	goto da
di:
	if T == 0 {
		bO = ff
		goto ai
	}
	kG = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	bP = base.B2i32(kG == 0)
	goto aj
dj:
	kH = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	bP = base.B2i32(kH == 0)
	goto aj
dk:
	kP = *(*int32)(unsafe.Add(b, uint32(h)+36))
	at = *(*int32)(unsafe.Add(b, uint32(kP)+12))
	m.StepsLeft = a - 1
	kQ = Fn18585(m, o)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn12528(m, c+52, at, 0, o, kQ)
	b = m.M
	a = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	kS = Fn18585(m, at)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+168)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+160)) = o
	m.StepsLeft = a - 1
	kT = Fn4578(m, c+8, at, kS, c+160)
	b = m.M
	a = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	bR = at
	goto cS
cQ:
	m.StepsLeft = a - 1
	kK = Fn18585(m, bQ)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	kL = Fn4536(m, c+8, bQ, kK)
	b = m.M
	a = m.StepsLeft
	if kL == 0 {
		goto dk
	}
	goto cR
aH:
	fi = 0
	goto aI
aJ:
	g = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	au = Fn18585(m, g)
	b = m.M
	a = m.StepsLeft
	switch au - 2 {
	case 0:
		goto dl
	case 1:
		goto dm
	case 2:
		goto dn
	case 3:
		goto do
	case 4:
		goto dp
	case 5:
		goto dq
	case 6:
		goto dr
	default:
		l = p
		goto g
	}
d:
	lc = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	ld = Fn5296(m, lc, 2, 8899710)
	b = m.M
	a = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if ld < 0 {
		goto c
	}
	l = 1
	goto g
dp:
	cI = g
	cJ = 8586647
	gp = 7
ds:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gq = int32(*(*uint8)(unsafe.Add(b, uint32(cI))))
	gr = int32(*(*uint8)(unsafe.Add(b, uint32(cJ))))
	if gq == gr {
		goto dt
	}
	gt = gq - gr
du:
	if gt == 0 {
		goto d
	}
	cL = g
	cM = 8702145
	gu = 7
dv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gv = int32(*(*uint8)(unsafe.Add(b, uint32(cL))))
	gw = int32(*(*uint8)(unsafe.Add(b, uint32(cM))))
	if gv == gw {
		goto dw
	}
	gy = gv - gw
dx:
	if gy != 0 {
		l = p
		goto g
	}
	goto d
dr:
	cA = g
	cB = 8433357
	ge = 9
dy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gf = int32(*(*uint8)(unsafe.Add(b, uint32(cA))))
	gg = int32(*(*uint8)(unsafe.Add(b, uint32(cB))))
	if gf == gg {
		goto dz
	}
	gi = gf - gg
dA:
	if gi == 0 {
		goto d
	}
	gj = au + 1
	cD = 0
	if gj == cD {
		cH = cD
		goto ak
	}
	cE = g
	cF = 8593819
	gk = gj
dB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gl = int32(*(*uint8)(unsafe.Add(b, uint32(cE))))
	gm = int32(*(*uint8)(unsafe.Add(b, uint32(cF))))
	if gl == gm {
		goto dC
	}
	cH = gl - gm
ak:
	if cH == 0 {
		goto d
	}
	l = p
	goto g
dm:
	la = *(*int32)(unsafe.Add(b, uint32(g)))
	if la == 7106403 {
		goto d
	}
	lb = *(*int32)(unsafe.Add(b, uint32(g)))
	if lb == 6778217 {
		goto d
	}
	f9 = au + 1
	cv = 0
	if f9 == cv {
		cz = cv
		goto al
	}
	cw = g
	cx = 8540980
	ga = f9
dD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gb = int32(*(*uint8)(unsafe.Add(b, uint32(cw))))
	gc = int32(*(*uint8)(unsafe.Add(b, uint32(cx))))
	if gb == gc {
		goto dE
	}
	cz = gb - gc
al:
	if cz == 0 {
		goto d
	}
	l = p
	goto g
dl:
	cp = g
	cq = 8541024
	fZ = 3
dF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f0 = int32(*(*uint8)(unsafe.Add(b, uint32(cp))))
	f1 = int32(*(*uint8)(unsafe.Add(b, uint32(cq))))
	if f0 == f1 {
		goto dG
	}
	f3 = f0 - f1
dH:
	if f3 == 0 {
		goto d
	}
	cs = g
	ct = 8527411
	f4 = 3
dI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f5 = int32(*(*uint8)(unsafe.Add(b, uint32(cs))))
	f6 = int32(*(*uint8)(unsafe.Add(b, uint32(ct))))
	if f5 == f6 {
		goto dJ
	}
	f8 = f5 - f6
dK:
	if f8 == 0 {
		goto d
	}
	l = p
	goto g
do:
	b4 = g
	b5 = 8749111
	fD = 6
dL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fE = int32(*(*uint8)(unsafe.Add(b, uint32(b4))))
	fF = int32(*(*uint8)(unsafe.Add(b, uint32(b5))))
	if fE == fF {
		goto dM
	}
	fH = fE - fF
dN:
	if fH == 0 {
		goto d
	}
	b7 = g
	b8 = 8671036
	fI = 6
dO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fJ = int32(*(*uint8)(unsafe.Add(b, uint32(b7))))
	fK = int32(*(*uint8)(unsafe.Add(b, uint32(b8))))
	if fJ == fK {
		goto dP
	}
	fM = fJ - fK
dQ:
	if fM == 0 {
		goto d
	}
	E = au + 1
	ca = 0
	if E == ca {
		ce = ca
		goto am
	}
	cb = g
	cc = 8420853
	fN = E
dR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fO = int32(*(*uint8)(unsafe.Add(b, uint32(cb))))
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(cc))))
	if fO == fP {
		goto dS
	}
	ce = fO - fP
am:
	if ce == 0 {
		goto d
	}
	cf = 0
	if E == cf {
		cj = cf
		goto an
	}
	cg = g
	ch = 8594861
	fR = E
dT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fS = int32(*(*uint8)(unsafe.Add(b, uint32(cg))))
	fT = int32(*(*uint8)(unsafe.Add(b, uint32(ch))))
	if fS == fT {
		goto dU
	}
	cj = fS - fT
an:
	if cj == 0 {
		goto d
	}
	ck = 0
	if E == ck {
		co = ck
		goto ao
	}
	cl = g
	cm = 8608422
	fV = E
dV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fW = int32(*(*uint8)(unsafe.Add(b, uint32(cl))))
	fX = int32(*(*uint8)(unsafe.Add(b, uint32(cm))))
	if fW == fX {
		goto dW
	}
	co = fW - fX
ao:
	if co == 0 {
		goto d
	}
	l = p
	goto g
dq:
	l8 = *(*int64)(unsafe.Add(b, uint32(g)))
	if l8 == 28268948331128674 {
		goto d
	}
	l = p
	goto g
dn:
	bS = g
	bT = 8776640
	fj = 5
dX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fk = int32(*(*uint8)(unsafe.Add(b, uint32(bS))))
	fl = int32(*(*uint8)(unsafe.Add(b, uint32(bT))))
	if fk == fl {
		goto dY
	}
	fn = fk - fl
dZ:
	if fn == 0 {
		goto d
	}
	bV = g
	bW = 8655530
	fo = 5
d0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fp = int32(*(*uint8)(unsafe.Add(b, uint32(bV))))
	fq = int32(*(*uint8)(unsafe.Add(b, uint32(bW))))
	if fp == fq {
		goto d1
	}
	fs = fp - fq
d2:
	if fs == 0 {
		goto d
	}
	bY = g
	bZ = 8606624
	ft = 5
d3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fu = int32(*(*uint8)(unsafe.Add(b, uint32(bY))))
	fv = int32(*(*uint8)(unsafe.Add(b, uint32(bZ))))
	if fu == fv {
		goto d4
	}
	fx = fu - fv
d5:
	if fx == 0 {
		goto d
	}
	b1 = g
	b2 = 8769285
	fy = 5
d6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fz = int32(*(*uint8)(unsafe.Add(b, uint32(b1))))
	fA = int32(*(*uint8)(unsafe.Add(b, uint32(b2))))
	if fz == fA {
		goto d7
	}
	fC = fz - fA
d8:
	if fC == 0 {
		goto d
	}
	l = p
	goto g
dY:
	bU = 1
	fm = fj - bU
	if fm != 0 {
		bS = bS + bU
		bT = bT + bU
		fj = fm
		goto dX
	}
	fn = 0
	goto dZ
d1:
	bX = 1
	fr = fo - bX
	if fr != 0 {
		bV = bV + bX
		bW = bW + bX
		fo = fr
		goto d0
	}
	fs = 0
	goto d2
d4:
	b0 = 1
	fw = ft - b0
	if fw != 0 {
		bY = bY + b0
		bZ = bZ + b0
		ft = fw
		goto d3
	}
	fx = 0
	goto d5
d7:
	b3 = 1
	fB = fy - b3
	if fB != 0 {
		b1 = b1 + b3
		b2 = b2 + b3
		fy = fB
		goto d6
	}
	fC = 0
	goto d8
dM:
	b6 = 1
	fG = fD - b6
	if fG != 0 {
		b4 = b4 + b6
		b5 = b5 + b6
		fD = fG
		goto dL
	}
	fH = 0
	goto dN
dP:
	b9 = 1
	fL = fI - b9
	if fL != 0 {
		b7 = b7 + b9
		b8 = b8 + b9
		fI = fL
		goto dO
	}
	fM = 0
	goto dQ
dS:
	cd = 1
	fQ = fN - cd
	if fQ != 0 {
		cb = cb + cd
		cc = cc + cd
		fN = fQ
		goto dR
	}
	ce = ca
	goto am
dU:
	ci = 1
	fU = fR - ci
	if fU != 0 {
		cg = cg + ci
		ch = ch + ci
		fR = fU
		goto dT
	}
	cj = cf
	goto an
dW:
	cn = 1
	fY = fV - cn
	if fY != 0 {
		cl = cl + cn
		cm = cm + cn
		fV = fY
		goto dV
	}
	co = ck
	goto ao
dG:
	cr = 1
	f2 = fZ - cr
	if f2 != 0 {
		cp = cp + cr
		cq = cq + cr
		fZ = f2
		goto dF
	}
	f3 = 0
	goto dH
dJ:
	cu = 1
	f7 = f4 - cu
	if f7 != 0 {
		cs = cs + cu
		ct = ct + cu
		f4 = f7
		goto dI
	}
	f8 = 0
	goto dK
dE:
	cy = 1
	gd = ga - cy
	if gd != 0 {
		cw = cw + cy
		cx = cx + cy
		ga = gd
		goto dD
	}
	cz = cv
	goto al
dz:
	cC = 1
	gh = ge - cC
	if gh != 0 {
		cA = cA + cC
		cB = cB + cC
		ge = gh
		goto dy
	}
	gi = 0
	goto dA
dC:
	cG = 1
	gn = gk - cG
	if gn != 0 {
		cE = cE + cG
		cF = cF + cG
		gk = gn
		goto dB
	}
	cH = cD
	goto ak
dt:
	cK = 1
	gs = gp - cK
	if gs != 0 {
		cI = cI + cK
		cJ = cJ + cK
		gp = gs
		goto ds
	}
	gt = 0
	goto du
dw:
	cN = 1
	gx = gu - cN
	if gx != 0 {
		cL = cL + cN
		cM = cM + cN
		gu = gx
		goto dv
	}
	gy = 0
	goto dx
aK:
	gz = l5 + 1
	ll = *(*int32)(unsafe.Add(b, _consts[28]))
	gA = *(*int32)(unsafe.Add(b, uint32(l2)+36))
	if gA == 0 {
		goto d9
	}
	m.StepsLeft = a - 1
	lm = Fn12416(m, gA, ll)
	b = m.M
	a = m.StepsLeft
	gB = lm
ea:
	if gB == 0 {
		goto ap
	}
	cO = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	gC = 8648804
	if cO == gC {
		goto eb
	}
	if cO == 0 {
		goto ec
	}
	cP = cO
	cQ = gC
ed:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gD = int32(*(*uint8)(unsafe.Add(b, uint32(cP))))
	ln = int32(*(*uint8)(unsafe.Add(b, uint32(cQ))))
	if gD != ln {
		goto ee
	}
	gE = 1
	if gD != 0 {
		cP = cP + gE
		cQ = cQ + gE
		goto ed
	}
	av = 1
y:
	if av == 0 {
		goto ap
	}
	gF = 0
	gG = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if gG == gF {
		cT = gF
		goto aq
	}
	cR = 0
	gH = *(*int32)(unsafe.Add(b, uint32(gG)+60))
	if gH == cR {
		cS = cR
		goto ar
	}
	m.StepsLeft = a - 1
	gI = Fn4610(m, gH, base.I32_rotl(l2, int32(29)))
	b = m.M
	a = m.StepsLeft
	if gI == 0 {
		cS = cR
		goto ar
	}
	lo = *(*int32)(unsafe.Add(b, uint32(gI)))
	cS = lo
ar:
	cT = cS
aq:
	if z != 0 {
		goto ef
	}
	gJ = -1
eg:
	aw = cT
eh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aw != 0 {
		goto ei
	}
	if z != 0 {
		goto ej
	}
ek:
	lz = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	lA = Fn5296(m, lz, 2, 8897234)
	b = m.M
	a = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if lA < 0 {
		goto c
	}
	lC = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	lD = Fn12532(m, lC, c+56)
	b = m.M
	a = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	if lD < 0 {
		goto c
	}
	lF = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	lG = Fn5296(m, lF, 1, 8851839)
	b = m.M
	a = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	if lG < 0 {
		goto c
	}
	goto aL
ap:
	lp = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	cT = lp
	goto aq
d9:
	gB = 0
	goto ea
eb:
	av = 1
	goto y
ec:
	av = 0
	goto y
ee:
	av = 0
	goto y
ef:
	gJ = gz
	goto eg
ei:
	if z != 0 {
		goto el
	}
em:
	m.StepsLeft = a - 1
	lt = Fn12529(m, l0, c+52, aw, B, l4, gJ, l6)
	b = m.M
	a = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	if lt < 0 {
		goto c
	}
	lv = *(*int32)(unsafe.Add(b, uint32(aw)+24))
	aw = lv
	goto eh
el:
	lq = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	lr = Fn12538(m, lq, gz)
	b = m.M
	a = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	if lr < 0 {
		goto c
	}
	goto em
ej:
	lw = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	lx = Fn12538(m, lw, l5)
	b = m.M
	a = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if lx < 0 {
		goto c
	}
	goto ek
cx:
	lK = 8482406
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(cU))))
	gM = int32(*(*uint8)(unsafe.Add(b, _consts[32])))
	if base.B2i32(cV == 0)|base.B2i32(cV != gM) != 0 {
		cZ = cV
		c0 = gM
		goto as
	}
	cW = cU + 1
	cX = 8482407
en:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(cX))))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(cW))))
	if ax == 0 {
		cZ = ax
		c0 = cY
		goto as
	}
	gN = 1
	if ax == cY {
		cW = cW + gN
		cX = cX + gN
		goto en
	}
	cZ = ax
	c0 = cY
as:
	if cZ-c0 != 0 {
		goto eo
	}
	gO = lK
ep:
	U = gO
	goto cy
eo:
	gO = R
	goto ep
cz:
	gQ = *(*int32)(unsafe.Add(b, uint32(gP)+40))
	if gQ != 0 {
		goto eq
	}
	gR = 8993003
er:
	ay = gR
	goto cA
eq:
	gR = gQ
	goto er
cu:
	m.StepsLeft = a - 1
	lO = Fn5327(m, q, w)
	b = m.M
	a = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	if lO < 0 {
		goto e
	}
	m.StepsLeft = a - 1
	lQ = Fn5296(m, q, 1, 8853619)
	b = m.M
	a = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	if lQ < 0 {
		goto e
	}
	goto cv
aE:
	m.StepsLeft = a - 1
	Fn12530(m, c+52)
	b = m.M
	a = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto D
	goto D
}
func Fn13756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, ia, d, ib, dc, g, aj, L, D, E, N, dd, de, df, bG, aN int32
	var ic, id, dg, dh, di, ie, bH, dj, ig, dk, v, ih, dl, dm, ii, ij int32
	var dn, do, dp, dq, dr, ik, ds, dt, du, il, bI, im, F, in, dv, dw int32
	var io, dx, ip, dy, iq, ir, bJ, dz, is, it, dA, dB, dC, f, iu, iv int32
	var w, dD, iw, ix, dE, dF, iy, dG, iz, iA, iB, dH, iC, iD, h, iE int32
	var i, iF, ak, bK, dI, dJ, dK, iG, iH, iI, iJ, dL, iK, aO, iL, iM int32
	var iN, iO, x, iP, bL, aP, bM, bN, dM, dN, j, O, al, dO, iQ, dP int32
	var bO, P, bP, am, dQ, iR, iS, iT, dR, iU, iV, iW, dS, iX, iY, iZ int32
	var i0, an, i1, dT, i2, i3, i4, bQ, i5, bR, i6, i7, i8, y, i9, bS int32
	var aQ, bT, bU, dU, dV, k, Q, ao, dW, ja, dX, bV, R, bW, ap, dY int32
	var jb, jc, jd, dZ, je, jf, jg, d0, jh, ji, jj, jk, aq, jl, bX, jm int32
	var jn, d1, aR, bY, bZ, jo, b0, d2, aS, aT, d3, jp, l, s, d4, d5 int32
	var d6, d7, aU, S, jq, jr, b1, T, U, d8, d9, ea, eb, ec, ed, ee int32
	var ef, eg, b2, V, eh, ei, ej, ek, el, em, en, eo, aV, js, jt, ju int32
	var ep, b3, eq, aW, ar, W, X, z, Y, as, Z, at, au, av, aw, er int32
	var es, jv, et, jw, jx, jy, aa, ab, eu, ac, ax, ev, ew, ad, ex, ey int32
	var aX, ez, eA, A, aY, aZ, eB, eC, b4, eD, a0, a1, ay, b5, az, aA int32
	var jz, eE, eF, eG, eH, eI, eJ, jA, eK, eL, ae, a2, jB, jC, eM, eN int32
	var eO, eP, eQ, b6, b7, eR, eS, G, eT, B, eU, eV, q, b8, jD, eW int32
	var eX, a3, jE, b9, ca, eY, cb, eZ, e0, cc, H, cd, jF, e1, e2, a4 int32
	var jG, ce, cf, e3, cg, e4, e5, ch, ci, a5, a6, jH, jI, cj, e6, e7 int32
	var e8, e9, fa, fb, a7, fc, fd, ck, fe, ff, fg, fh, cl, fi, jJ, aB int32
	var fj, cm, fk, aC, fl, fm, cn, co, cp, cq, cr, cs, ct, t, af, c int32
	var e, u, I, a8, fn, fo, fp, a9, ba, fq, bb, bc, fr, cu, cv, bd int32
	var jK, fs, ft, jL, fu, fv, cw, jM, fw, fx, cx, jN, fy, fz, cy, aD int32
	var cz, jO, jP, cA, aE, aF, be, fA, fB, n, fC, jQ, fD, fE, jR, fF int32
	var jS, fG, jT, fH, jU, fI, jV, fJ, jW, fK, jX, fL, fM, fN, aG, fO int32
	var jY, fP, jZ, fQ, fR, fS, cB, j0, fT, fU, j1, j2, fV, j3, fW, j4 int32
	var cC, fX, cD, fY, cE, bf, fZ, f0, j5, cF, f1, cG, bg, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, cH, ge, gf, gg, gh, gi, cI int32
	var cJ, j6, j7, j8, j9, ka, gj, cK, r, gk, cL, gl, aH, gm, gn, cM int32
	var gp, cN, J, aI, bh, gq, gr, o, gs, kb, gt, gu, kc, gv, kd, gw int32
	var ke, gx, kf, gy, kg, gz, kh, gA, ki, gB, gC, gD, aJ, gE, kj, gF int32
	var kk, gG, cO, ag, cP, bi, bj, bk, bl, cQ, cR, cS, cT, bm, cU, cV int32
	var bn, cW, cX, gH, cY, cZ, c0, c1, kl, ah, c2, km, gI, c3, kn, ko int32
	var kp, kq, kr, ks, kt, gJ, ku, kv, kw, kx, gK, ky, kz, kA, c4, gL int32
	var gM, p, C, kB int32
	var K, kC, kD, kE, kF, kG, kH, kI, gN, gO, kJ, gP, gQ, gR, kK, gS int64
	var gT, bo, gU, gV, kL, bp, c5, gW, gX, gY, gZ, aK, c6, g0, c7, g1 int64
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, aL, c8, hb, c9, da, db, hc int64
	var hd, bq, he, hf, hg, kM, br, hh, hi, hj, kN, hk, hl, hm, kO, bs int64
	var hn, ho, hp, kP, kQ, kR, kS, kT, hq, hr, bt, bu, bv, hs, ht, hu int64
	var hv, kU, kV, kW, kX, kY, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int64
	var ai, bw, hG, kZ, hH, k0, hI, k1, hJ, k2, hK, k3, hL, bx, by, bz int64
	var hM, k4, hN, k5, hO, k6, hP, k7, k8, hQ, k9, hR, hS, hT, hU, la int64
	var lb, hV, lc, ld, le, lf, lg, hW, hX, bA, bB, bC, hY, hZ, h0, h1 int64
	var h2, lh, h3, bD, bE, bF, h4, li, h5, lj, h6, lk, h7, ll, lm, h8 int64
	var ln, lo, h9 int64
	_, _ = jE, jG
	aM = 0
	K = 0
	ia = m.G0
	d = ia - 6816
	m.G0 = d
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dc = d - -64
	base.MemoryFill(m, dc|4, aM, int32(2756))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aM
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d))) = K
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ib
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+88))
	L = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dc
	D = *(*int32)(unsafe.Add(a, uint32(g)+84))
	E = *(*int32)(unsafe.Add(a, uint32(D)+156))
	N = *(*int32)(unsafe.Add(a, uint32(E)))
	dd = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if dd == aM {
		goto G
	}
	de = *(*int32)(unsafe.Add(a, uint32(L)+4))
	df = int32(uint32(l4)>>16) & 15
	if de == df {
		dg = de
		dh = dd
		goto H
	}
	bG = df
I:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bG
	aN = L + 8
	ic = *(*int32)(unsafe.Add(a, uint32(aj)+36))
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = ic
	kC = *(*int64)(unsafe.Add(a, uint32(aj)+28))
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(aj)+20))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(aj)+12))
	*(*int64)(unsafe.Add(a, uint32(aN))) = kE
	id = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dg = bG
	dh = id
H:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34]))) = dh
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))) = g
	di = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))) = di
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))) = dg
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	ie = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = ie
	bH = *(*int32)(unsafe.Add(a, uint32(g)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bH
	if bH == di {
		goto J
	}
	v = bH
K:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40]))) = 0
	ih = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(ih) <= uint32(l3) {
		p = d
		C = 6
		goto b
	}
	dl = v + 16
	dm = l3 << 1
	ii = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(dm+ii))))
	dn = ij & 8191
	do = dl + dn<<2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if dp != 0 {
		f = dp
		goto h
	}
	dq = do
	dr = dn
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = *(*int32)(unsafe.Add(a, uint32(v)))
	ds = *(*int32)(unsafe.Add(a, uint32(ik)+100))
	dt = 2
	du = *(*int32)(unsafe.Add(a, uint32(dr<<(uint(dt)%32))+uint32(_consts[41])))
	il = *(*int32)(unsafe.Add(a, uint32(du)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(il<<(uint(dt)%32))+uint32(_consts[42])))
	im = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	m.StepsLeft = b - 1
	F = Fn13602(m, ds, im, d+6768)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	if dv != 0 {
		p = d
		C = dv
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(F))) = du
	dw = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if dw == 0 {
		goto p
	}
	io = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	dx = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, F, io)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40]))) = dx
	if dx == 0 {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if dy != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn13604(m, ds, F)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	if bJ == -1 {
		goto O
	}
	if bJ != 0 {
		p = d
		C = bJ
		goto b
	}
	f = 0
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	iu = *(*int32)(unsafe.Add(a, uint32(f)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+4))
	w = *(*int32)(unsafe.Add(a, uint32(iv<<2)+uint32(_consts[42])))
	dD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if dD != 0 {
		goto P
	}
	ix = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ix
	kF = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = kH
Q:
	dE = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if dE != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	dG = Fn13601(m, g, l3, l4&-10246|10241)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	if dG != 0 {
		p = d
		C = dG
		goto b
	}
	iA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if iA != 1 {
		t = f
		af = l3
		c = d
		e = D
		u = E
		I = N
		a8 = w
		goto i
	}
	iB = *(*int32)(unsafe.Add(a, uint32(g)+128))
	dH = int32(*(*int8)(unsafe.Add(a, uint32(iB)+56)))
	if dH != 0 {
		goto T
	}
U:
	iD = m.G0
	h = iD - 32
	m.G0 = h
	iE = *(*int32)(unsafe.Add(a, uint32(g)+84))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(g)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(iF)+40))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bK
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bK
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+8)))
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+364)))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(g)+68)))
	iG = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = iG
	kI = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = kI
	if dK == bK {
		cn = f
		co = l3
		cp = d
		cq = D
		cr = E
		cs = N
		ct = w
		goto q
	}
	iH = *(*int32)(unsafe.Add(a, uint32(f)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI<<2)+uint32(_consts[42])))
	dL = *(*int32)(unsafe.Add(a, uint32(iJ)+20))
	if dL == 0 {
		cn = f
		co = l3
		cp = d
		cq = D
		cr = E
		cs = N
		ct = w
		goto q
	}
	m.StepsLeft = b - 1
	m.T0[dL].(func(*base.Module, int32, int32, int32))(m, f, h+24, h+28)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if dI == dJ {
		goto V
	}
W:
	iM = *(*int32)(unsafe.Add(a, uint32(g)+88))
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(iM)+12)))
	iO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(iO)+388))
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(g)+68)))
	m.StepsLeft = b - 1
	bL = Fn13654(m, 65536000, iP<<16)
	a = m.M
	b = m.StepsLeft
	if 655 <= bL {
		goto X
	}
	dT = 0
Y:
	i2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+368)) = i2
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+8)))
	*(*uint16)(unsafe.Add(a, uint32(i)+364)) = uint16(i3)
	kJ = int64(*(*int32)(unsafe.Add(a, uint32(ak)+12)))
	gP = kJ * base.I64_extend_i32_s(dT)
	*(*int32)(unsafe.Add(a, uint32(i)+376)) = (base.I32_wrap_i64(int64(uint64(gP+gP>>63+32768)>>16)) + 32768) >> 16
	if dI == dJ {
		goto j
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bR = i4
Z:
	i6 = *(*int32)(unsafe.Add(a, uint32(g)+88))
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(i6)+12)))
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(i8)+388))
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+68)))
	m.StepsLeft = b - 1
	bS = Fn13654(m, 65536000, i9<<16)
	a = m.M
	b = m.StepsLeft
	if 655 <= bS {
		goto aa
	}
	bX = 0
ab:
	jm = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+372)) = jm
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+8)))
	*(*uint16)(unsafe.Add(a, uint32(i)+364)) = uint16(jn)
	kK = int64(*(*int32)(unsafe.Add(a, uint32(ak)+16)))
	gS = kK * base.I64_extend_i32_s(bX)
	d1 = 16
	*(*int32)(unsafe.Add(a, uint32(i)+380)) = (base.I32_wrap_i64(int64(uint64(gS+gS>>63+32768)>>16)) + 32768) >> (uint(d1) % 32)
	aR = dK << (uint(d1) % 32)
	bY = aR - bX - 524288
	bZ = 0
	gT = base.I64_extend_i32_s(aR)
	jo = base.B2i32(aR < bZ)
	if aR < bZ {
		goto ac
	}
	bo = gT
ad:
	if bo == 0 {
		goto ae
	}
	gU = base.I64_extend_i32_s(bY)
	if bY < 0 {
		goto af
	}
	gV = gU
ag:
	kL = base.I64_div_u_s(gV<<16+int64(uint64(bo)>>1), bo)
	b0 = base.I32_wrap_i64(kL)
ah:
	if base.B2i32(bY < 0)^jo != 0 {
		goto ai
	}
	d2 = b0
aj:
	*(*int32)(unsafe.Add(a, uint32(i)+384)) = d2
r:
	aS = *(*int32)(unsafe.Add(a, uint32(i)+376))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+380))
	d3 = 0
	jp = m.G0
	l = jp - 16
	m.G0 = l
	s = iE + 108
	d4 = 1
	if base.B2i32(s == d3)|base.B2i32(uint32(aT+d4) < 3)&base.B2i32(uint32(aS+d4) <= 2) != 0 {
		goto c
	}
	d5 = 2
	d6 = base.I32_div_s(aT, d5)
	d7 = base.I32_div_s(aS, d5)
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	S = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if jq != 0 {
		goto ak
	}
	if aU == 0 {
		goto c
	}
al:
	aV = 1
am:
	c6 = base.I64_extend_i32_s(d6)
	js = base.B2i32(aT < -1)
	if aT < -1 {
		goto an
	}
	g0 = c6
ao:
	c7 = base.I64_extend_i32_s(d7)
	jt = base.B2i32(aS < -1)
	if aS < -1 {
		goto ap
	}
	g1 = c7
aq:
	ju = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ep = -1
	b3 = aM
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = 1
	aW = ep + eq
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(ju+b3<<(uint(eq)%32)))))
	if aW == ar {
		goto s
	}
	W = 0
	X = ar
	z = aW
	Y = W
	as = W
	Z = -1
	at = W
	au = W
	av = W
	aw = W
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != Z {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = av
	a2 = au
au:
	if Y == 0 {
		goto av
	}
	if Z < 0 {
		goto aw
	}
	eM = Z
	eN = au
	eO = av
	eP = aw
ax:
	eQ = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g2 = base.I64_extend_i32_s(b6)
	g3 = base.I64_extend_i32_s(at)
	g4 = g2 * g3
	g5 = 63
	g6 = 32768
	g7 = 16
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	g8 = base.I64_extend_i32_s(b7)
	g9 = base.I64_extend_i32_s(as)
	ha = g8 * g9
	eR = base.I32_wrap_i64(int64(uint64(g4+g4>>(uint(g5)%64)+g6)>>(uint(g7)%64))) + base.I32_wrap_i64(int64(uint64(ha+ha>>(uint(g5)%64)+g6)>>(uint(g7)%64)))
	if eR < -61439 {
		ch = eQ
		ci = eQ
		goto t
	}
	eS = at + b6
	if aV != 0 {
		goto ay
	}
	G = eS
az:
	eT = as + b7
	aL = base.I64_extend_i32_u(eR + 65536)
	if Y < a2 {
		goto aA
	}
	B = a2
aB:
	c8 = base.I64_extend_i32_s(B)
	hb = aL * c8
	c9 = 63
	da = 32768
	db = 16
	eU = base.I32_wrap_i64(int64(uint64(hb+hb>>(uint(c9)%64)+da) >> (uint(db) % 64)))
	hc = g3 * g8
	hd = g2 * g9
	eV = base.I32_wrap_i64(int64(uint64(hc+hc>>(uint(c9)%64)+da)>>(uint(db)%64))) - base.I32_wrap_i64(int64(uint64(hd+hd>>(uint(c9)%64)+da)>>(uint(db)%64)))
	if aV != 0 {
		goto aC
	}
	q = eV
aD:
	bq = base.I64_extend_i32_s(q)
	he = bq * c7
	if base.I32_wrap_i64(int64(uint64(he+he>>63+32768)>>16)) <= eU {
		goto aE
	}
	a3 = 0
	jE = base.B2i32(q < a3)
	if q < a3 {
		goto aF
	}
	br = base.I64_extend_i32_u(q)
aG:
	if br == 0 {
		goto aH
	}
	hh = base.I64_extend_i32_s(G)
	if G < 0 {
		goto aI
	}
	hi = hh
aJ:
	if B < 0 {
		goto aK
	}
	hj = base.I64_extend_i32_u(B)
aL:
	kN = base.I64_div_u_s(hi*hj+int64(uint64(br)>>1), br)
	b9 = base.I32_wrap_i64(kN)
aM:
	ca = 0
	eY = G>>31 | 1
	if B < ca {
		goto aN
	}
	cb = eY
aO:
	if q < a3 {
		goto aP
	}
	eZ = cb
aQ:
	if eZ < 0 {
		goto aR
	}
	e0 = b9
aS:
	cc = e0
aT:
	if aV != 0 {
		goto aU
	}
	H = 0 - eT
aV:
	hk = bq * c6
	if base.I32_wrap_i64(int64(uint64(hk+hk>>63+32768)>>16)) <= eU {
		goto aW
	}
	a4 = 0
	jG = base.B2i32(q < a4)
	if q < a4 {
		goto aX
	}
	bs = base.I64_extend_i32_u(q)
aY:
	if bs == 0 {
		goto aZ
	}
	hn = base.I64_extend_i32_s(H)
	if H < 0 {
		goto a0
	}
	ho = hn
a1:
	if B < 0 {
		goto a2
	}
	hp = base.I64_extend_i32_u(B)
a3:
	kP = base.I64_div_u_s(ho*hp+int64(uint64(bs)>>1), bs)
	ce = base.I32_wrap_i64(kP)
a4:
	cf = 0
	e3 = H>>31 | 1
	if B < cf {
		goto a5
	}
	cg = e3
a6:
	if q < a4 {
		goto a7
	}
	e4 = cg
a8:
	if e4 < 0 {
		goto a9
	}
	e5 = ce
ba:
	ch = cc
	ci = e5
t:
	if X != z {
		goto bb
	}
bc:
	e6 = b7
	e7 = eM
	e8 = eN
	e9 = eO
	fa = eP
	fb = b6
bd:
	a7 = z
	fc = a2
	fd = e6
	ck = e7
	fe = fb
	ff = e8
	fg = e9
	fh = fa
be:
	if z < ar {
		goto bf
	}
	cl = aW
bg:
	if cl == a7 {
		goto s
	}
	if a7 != ck {
		X = a7
		z = cl
		Y = fc
		as = fd
		Z = ck
		at = fe
		au = ff
		av = fg
		aw = fh
		goto as
	}
s:
	fi = b3 + 1
	if fi != aU {
		ep = ar
		b3 = fi
		goto ar
	}
c:
	m.G0 = l + 16
	jJ = *(*int32)(unsafe.Add(a, uint32(i)+384))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = jJ
	aB = h + 8
	fj = 0
	if base.B2i32(s == fj)|base.B2i32(aB == fj) != 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cm == 0 {
		goto k
	}
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if fk == 0 {
		goto k
	}
	kQ = int64(*(*int32)(unsafe.Add(a, uint32(aB)+12)))
	kR = int64(*(*int32)(unsafe.Add(a, uint32(aB)+8)))
	kS = int64(*(*int32)(unsafe.Add(a, uint32(aB)+4)))
	kT = int64(*(*int32)(unsafe.Add(a, uint32(aB))))
	aC = cm
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = aC + 4
	hq = int64(*(*int32)(unsafe.Add(a, uint32(fl))))
	hr = kQ * hq
	bt = 63
	bu = 32768
	bv = 16
	hs = int64(*(*int32)(unsafe.Add(a, uint32(aC))))
	ht = kR * hs
	*(*int32)(unsafe.Add(a, uint32(fl))) = base.I32_wrap_i64(int64(uint64(hr+hr>>(uint(bt)%64)+bu)>>(uint(bv)%64))) + base.I32_wrap_i64(int64(uint64(ht+ht>>(uint(bt)%64)+bu)>>(uint(bv)%64)))
	hu = hq * kS
	hv = hs * kT
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.I32_wrap_i64(int64(uint64(hu+hu>>(uint(bt)%64)+bu)>>(uint(bv)%64))) + base.I32_wrap_i64(int64(uint64(hv+hv>>(uint(bt)%64)+bu)>>(uint(bv)%64)))
	fm = aC + 8
	if uint32(fm) < uint32(cm+fk<<3) {
		aC = fm
		goto bh
	}
k:
	cn = f
	co = l3
	cp = d
	cq = D
	cr = E
	cs = N
	ct = w
q:
	m.G0 = h + 32
	t = cn
	af = co
	c = cp
	e = cq
	u = cr
	I = cs
	a8 = ct
i:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(fn)
	if fn == 0 {
		goto l
	}
	kU = *(*int64)(unsafe.Add(a, uint32(u)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(u)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(u)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(u)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(u)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = kY
	fo = 6
	fp = c + 6768
	if fp == 0 {
		cy = fo
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	hw = base.I64_extend_i32_s(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	hx = base.I64_extend_i32_s(ba)
	hy = hw * hx
	hz = 63
	hA = 32768
	hB = 16
	fq = base.I32_wrap_i64(int64(uint64(hy+hy>>(uint(hz)%64)+hA) >> (uint(hB) % 64)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	hC = base.I64_extend_i32_s(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	hD = base.I64_extend_i32_s(bc)
	hE = hC * hD
	fr = base.I32_wrap_i64(int64(uint64(hE+hE>>(uint(hz)%64)+hA) >> (uint(hB) % 64)))
	if fq == fr {
		cy = fo
		goto u
	}
	cu = 0
	cv = fq - fr
	hF = base.I64_extend_i32_s(cv)
	bd = base.B2i32(cv < cu)
	if cv < cu {
		goto bi
	}
	ai = hF
bj:
	bw = int64(uint64(ai) >> 1)
	jK = base.B2i32(bb < 0)
	if bb < 0 {
		goto bk
	}
	hG = base.I64_extend_i32_u(bb)
bl:
	kZ = base.I64_div_u_s(bw+hG<<16, ai)
	fs = base.I32_wrap_i64(kZ)
	if bd^jK != 0 {
		goto bm
	}
	ft = 0 - fs
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = ft
	jL = base.B2i32(bc < 0)
	if bc < 0 {
		goto bo
	}
	hH = base.I64_extend_i32_u(bc)
bp:
	k0 = base.I64_div_u_s(bw+hH<<16, ai)
	fu = base.I32_wrap_i64(k0)
	if bd^jL != 0 {
		goto bq
	}
	fv = 0 - fu
br:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = fv
	cw = 0
	jM = base.B2i32(ba < cw)
	if ba < cw {
		goto bs
	}
	hI = base.I64_extend_i32_u(ba)
bt:
	k1 = base.I64_div_u_s(bw+hI<<16, ai)
	fw = base.I32_wrap_i64(k1)
	if bd^jM != 0 {
		goto bu
	}
	fx = fw
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = fx
	cx = 0
	jN = base.B2i32(a9 < cx)
	if a9 < cx {
		goto bw
	}
	hJ = base.I64_extend_i32_u(a9)
bx:
	k2 = base.I64_div_u_s(bw+hJ<<16, ai)
	fy = base.I32_wrap_i64(k2)
	if bd^jN != 0 {
		goto by
	}
	fz = fy
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = fz
	cy = cu
u:
	if cy != 0 {
		goto l
	}
	aD = c + 36
	cz = 0
	if base.B2i32(aD == cz)|base.B2i32(fp == cz) == cz {
		goto bA
	}
l:
	jO = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if jO != 1869968492 {
		cJ = 7
		goto v
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if jP != 0 {
		goto bB
	}
bC:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fS
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fS
	k7 = int64(*(*int32)(unsafe.Add(a, uint32(c)+68)))
	k8 = int64(*(*int32)(unsafe.Add(a, uint32(e)+40)))
	hQ = k7 * k8
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fR + base.I32_wrap_i64(int64(uint64(hQ+hQ>>63+32768)>>16))
	cB = 0
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+110)))
	if j0 == cB {
		cJ = cB
		goto v
	}
	fT = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	if fT != 0 {
		goto bD
	}
bE:
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if j2 != 1 {
		goto bF
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f9 = 32
	ga = -64
	gb = (f8 + f9) & ga
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gb
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = gb - f8
	gc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gd = (gc + f9) & ga
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gd
	cI = gd - gc
w:
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = cI
	cJ = cB
v:
	k9 = int64(*(*int32)(unsafe.Add(a, uint32(t)+8)))
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	hR = k9 * base.I64_extend_i32_s(j6-j7)
	hS = 63
	hT = 32768
	hU = 16
	la = int64(uint64(hR+hR>>(uint(hS)%64)+hT) >> (uint(hU) % 64))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = uint32(la)
	lb = int64(*(*int32)(unsafe.Add(a, uint32(t)+12)))
	j8 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	j9 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	hV = lb * base.I64_extend_i32_s(j8-j9)
	lc = int64(uint64(hV+hV>>(uint(hS)%64)+hT) >> (uint(hU) % 64))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = uint32(lc)
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ka != 0 {
		goto bG
	}
bH:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if gp != 0 {
		goto bI
	}
bJ:
	cO = I + 20
	ag = 0
	if base.B2i32(cO == ag)|base.B2i32(c+6768 == ag) == ag {
		goto bK
	}
bL:
	kl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	ah = -64
	c2 = kl & ah
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c2
	km = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	gI = 63
	c3 = (km + gI) & ah
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = c3
	kn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c3 - kn&ah
	ko = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = (ko+gI)&ah - c2
	kp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = (kp + c2) & ah
	kq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = (kq + c3) & ah
	kr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if kr == 1 {
		goto d
	}
	ks = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(ks)+8)))
	if kt&4 == 0 {
		goto bM
	}
x:
	*(*int64)(unsafe.Add(a, uint32(e)+144)) = 0
	ll = int64(*(*int32)(unsafe.Add(a, uint32(t)+8)))
	lm = int64(*(*int32)(unsafe.Add(a, uint32(e)+40)))
	h8 = ll * lm
	c4 = base.I32_wrap_i64(int64(uint64(h8+h8>>63+32768) >> 16))
y:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = 1869968492
	gL = 32
	gM = -64
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = (c4 + gL) & gM
	ln = int64(*(*int32)(unsafe.Add(a, uint32(t)+12)))
	lo = int64(*(*int32)(unsafe.Add(a, uint32(e)+52)))
	h9 = ln * lo
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = (base.I32_wrap_i64(int64(uint64(h9+h9>>63+32768)>>16)) + gL) & gM
	p = c
	C = cJ
b:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	m.StepsLeft = b - 1
	Fn13746(m, p - -64)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	m.G0 = p + 6816
	m.StepsLeft = b
	return C
G:
	bG = int32(uint32(l4)>>16) & 15
	goto I
J:
	m.StepsLeft = b - 1
	dj = Fn13757(m, g, d|4, l0)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	if dj != 0 {
		p = d
		C = dj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+120)) = 8790
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+116)) = dk
	v = dk
	goto K
a:
	m.StepsLeft = b
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(dq))) = F
	f = F
	goto h
M:
	m.StepsLeft = b - 1
	m.T0[dy].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	goto N
O:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40]))) = dz
	is = *(*int32)(unsafe.Add(a, uint32(v)+8))
	it = int32(*(*uint16)(unsafe.Add(a, uint32(is+dm))))
	dA = it & 8191
	dB = dl + dA<<2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if dC == dz {
		dq = dB
		dr = dA
		goto L
	}
	f = dC
	goto h
P:
	m.StepsLeft = b - 1
	m.T0[dD].(func(*base.Module, int32, int32))(m, f, d+6788)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto Q
R:
	m.StepsLeft = b - 1
	dF = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, d - -64, f)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if dF != 0 {
		p = d
		C = dF
		goto b
	}
	goto S
T:
	if 0 <= dH {
		t = f
		af = l3
		c = d
		e = D
		u = E
		I = N
		a8 = w
		goto i
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if iC != 0 {
		t = f
		af = l3
		c = d
		e = D
		u = E
		I = N
		a8 = w
		goto i
	}
	goto U
j:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bQ <= 0 {
		goto r
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(i)+372))
	if bQ == i5 {
		goto r
	}
	bR = bQ
	goto Z
V:
	if aO <= 0 {
		goto j
	}
	iL = *(*int32)(unsafe.Add(a, uint32(i)+368))
	if aO == iL {
		goto j
	}
	goto W
X:
	aP = *(*int32)(unsafe.Add(a, uint32(x)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+28))
	dM = 262144
	dN = iN << 16
	if dN <= dM {
		goto bN
	}
	j = dN
bO:
	if aO <= 0 {
		goto bP
	}
	gN = base.I64_extend_i32_s(aO<<16) * base.I64_extend_i32_u(bL)
	O = base.I32_wrap_i64(int64(uint64(gN>>63+gN+32768) >> 16))
bQ:
	if 15 <= base.I32_clz(j)^31-base.I32_clz(O) {
		goto bR
	}
	gO = base.I64_extend_i32_s(O) * base.I64_extend_i32_u(j)
	al = base.I32_wrap_i64(int64(uint64(gO>>63+gO+32768) >> 16))
bS:
	dO = bM << 16
	if al < dO {
		goto bT
	}
	dP = *(*int32)(unsafe.Add(a, uint32(x)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+44))
	P = *(*int32)(unsafe.Add(a, uint32(x)+40))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+36))
	am = *(*int32)(unsafe.Add(a, uint32(x)+32))
	dQ = am << 16
	if al < dQ {
		goto bU
	}
	dR = P << 16
	if dR <= al {
		goto bV
	}
bW:
	m.StepsLeft = b - 1
	iU = Fn13654(m, dQ, j)
	a = m.M
	b = m.StepsLeft
	if P == am {
		goto bX
	}
	m.StepsLeft = b - 1
	iV = Fn13636(m, O-iU, bO-bP, P-am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iW = Fn13654(m, bP<<16, j)
	a = m.M
	b = m.StepsLeft
	an = iV + iW
e:
	m.StepsLeft = b - 1
	i1 = Fn13654(m, an, bL)
	a = m.M
	b = m.StepsLeft
	dT = i1
	goto Y
bN:
	j = dM
	goto bO
bP:
	O = 4915200
	goto bQ
bR:
	al = aP << 16
	goto bS
bT:
	m.StepsLeft = b - 1
	iQ = Fn13654(m, bN<<16, j)
	a = m.M
	b = m.StepsLeft
	an = iQ
	goto e
z:
	m.StepsLeft = b - 1
	i0 = Fn13654(m, dP<<16, j)
	a = m.M
	b = m.StepsLeft
	an = i0
	goto e
A:
	m.StepsLeft = b - 1
	iX = Fn13654(m, dS, j)
	a = m.M
	b = m.StepsLeft
	if P == aP {
		goto z
	}
	m.StepsLeft = b - 1
	iY = Fn13636(m, O-iX, dP-bO, aP-P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iZ = Fn13654(m, bO<<16, j)
	a = m.M
	b = m.StepsLeft
	an = iY + iZ
	goto e
bV:
	if aP<<16 <= al {
		goto z
	}
	dS = dR
	goto A
bU:
	m.StepsLeft = b - 1
	iR = Fn13654(m, dO, j)
	a = m.M
	b = m.StepsLeft
	if am == bM {
		goto bW
	}
	m.StepsLeft = b - 1
	iS = Fn13636(m, O-iR, bP-bN, am-bM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iT = Fn13654(m, bN<<16, j)
	a = m.M
	b = m.StepsLeft
	an = iS + iT
	goto e
bX:
	dS = P << 16
	goto A
aa:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+48))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dU = 262144
	dV = i7 << 16
	if dV <= dU {
		goto bY
	}
	k = dV
bZ:
	if bR <= 0 {
		goto b0
	}
	gQ = base.I64_extend_i32_s(bR<<16) * base.I64_extend_i32_u(bS)
	Q = base.I32_wrap_i64(int64(uint64(gQ>>63+gQ+32768) >> 16))
b1:
	if 15 <= base.I32_clz(k)^31-base.I32_clz(Q) {
		goto b2
	}
	gR = base.I64_extend_i32_s(Q) * base.I64_extend_i32_u(k)
	ao = base.I32_wrap_i64(int64(uint64(gR>>63+gR+32768) >> 16))
b3:
	dW = bT << 16
	if ao < dW {
		goto b4
	}
	dX = *(*int32)(unsafe.Add(a, uint32(y)+52))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+44))
	R = *(*int32)(unsafe.Add(a, uint32(y)+40))
	bW = *(*int32)(unsafe.Add(a, uint32(y)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dY = ap << 16
	if ao < dY {
		goto b5
	}
	dZ = R << 16
	if dZ <= ao {
		goto b6
	}
b7:
	m.StepsLeft = b - 1
	je = Fn13654(m, dY, k)
	a = m.M
	b = m.StepsLeft
	if R == ap {
		goto b8
	}
	m.StepsLeft = b - 1
	jf = Fn13636(m, Q-je, bV-bW, R-ap)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jg = Fn13654(m, bW<<16, k)
	a = m.M
	b = m.StepsLeft
	aq = jf + jg
f:
	m.StepsLeft = b - 1
	jl = Fn13654(m, aq, bS)
	a = m.M
	b = m.StepsLeft
	bX = jl
	goto ab
bY:
	k = dU
	goto bZ
b0:
	Q = 4915200
	goto b1
b2:
	ao = aQ << 16
	goto b3
b4:
	m.StepsLeft = b - 1
	ja = Fn13654(m, bU<<16, k)
	a = m.M
	b = m.StepsLeft
	aq = ja
	goto f
B:
	m.StepsLeft = b - 1
	jk = Fn13654(m, dX<<16, k)
	a = m.M
	b = m.StepsLeft
	aq = jk
	goto f
C:
	m.StepsLeft = b - 1
	jh = Fn13654(m, d0, k)
	a = m.M
	b = m.StepsLeft
	if R == aQ {
		goto B
	}
	m.StepsLeft = b - 1
	ji = Fn13636(m, Q-jh, dX-bV, aQ-R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jj = Fn13654(m, bV<<16, k)
	a = m.M
	b = m.StepsLeft
	aq = ji + jj
	goto f
b6:
	if aQ<<16 <= ao {
		goto B
	}
	d0 = dZ
	goto C
b5:
	m.StepsLeft = b - 1
	jb = Fn13654(m, dW, k)
	a = m.M
	b = m.StepsLeft
	if ap == bT {
		goto b7
	}
	m.StepsLeft = b - 1
	jc = Fn13636(m, Q-jb, bW-bU, ap-bT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jd = Fn13654(m, bU<<16, k)
	a = m.M
	b = m.StepsLeft
	aq = jc + jd
	goto f
b8:
	d0 = R << 16
	goto C
ac:
	bo = 0 - gT
	goto ad
ae:
	b0 = 2147483647
	goto ah
af:
	gV = 0 - gU
	goto ag
ai:
	d2 = bZ - b0
	goto aj
ak:
	if aU == 0 {
		goto c
	}
	jr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b1 = d3
	T = -1
	bp = 0
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(jr+b1<<1))))
	if U <= T {
		aK = bp
		goto D
	}
	d8 = S + U<<3
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	if (U-T)&1 == 0 {
		goto ca
	}
	eb = T + 1
	ec = S + eb<<3
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(ec)))
	ef = ee
	eg = ed
	b2 = eb
	c5 = (base.I64_extend_i32_s(ed)-base.I64_extend_i32_s(ea))*(base.I64_extend_i32_s(ee)+base.I64_extend_i32_s(d9)) + bp
cb:
	if T == U-1 {
		aK = c5
		goto D
	}
	V = S + 12 + b2<<3
	eh = ef
	ei = eg
	ej = U - b2
	gW = c5
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = 4
	gX = int64(*(*int32)(unsafe.Add(a, uint32(V-ek))))
	el = *(*int32)(unsafe.Add(a, uint32(V+ek)))
	em = *(*int32)(unsafe.Add(a, uint32(V+8)))
	gY = int64(*(*int32)(unsafe.Add(a, uint32(V))))
	gZ = (gX+base.I64_extend_i32_s(el))*(base.I64_extend_i32_s(em)-gY) + ((base.I64_extend_i32_s(eh)+gX)*(gY-base.I64_extend_i32_s(ei)) + gW)
	en = ej - 2
	if en != 0 {
		V = V + 16
		eh = el
		ei = em
		ej = en
		gW = gZ
		goto cc
	}
	aK = gZ
D:
	eo = b1 + 1
	if eo != aU {
		b1 = eo
		T = U
		bp = aK
		goto b9
	}
	if 0 < aK {
		aV = 0
		goto am
	}
	if base.B2i32(aK == 0) == 0 {
		goto al
	}
	goto c
ca:
	ef = d9
	eg = ea
	b2 = T
	c5 = bp
	goto cb
an:
	g0 = 0 - c6
	goto ao
ap:
	g1 = 0 - c7
	goto aq
at:
	er = 3
	es = S + z<<(uint(er)%32)
	jv = *(*int32)(unsafe.Add(a, uint32(es)))
	et = S + X<<(uint(er)%32)
	jw = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = jv - jw
	jx = *(*int32)(unsafe.Add(a, uint32(es)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(et)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = jx - jy
	aa = l + 8
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eu = ab >> 31
	ac = ab ^ eu - eu
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ax == 0 {
		goto cd
	}
	ew = ax >> 31
	ad = ax ^ ew - ew
	if ab == 0 {
		goto ce
	}
	ey = 1
	if uint32(ac) < uint32(ad) {
		goto cf
	}
	aX = ac + int32(uint32(ad)>>(uint(ey)%32))
cg:
	ez = base.I32_clz(aX)
	if uint32(aX) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(ez)%32))) {
		goto ch
	}
	eA = -16
ci:
	A = eA + ez
	if 0 < A {
		goto cj
	}
	b4 = 0 - A
	eD = int32(uint32(aX) >> (uint(b4) % 32))
	a0 = int32(uint32(ac) >> (uint(b4) % 32))
	a1 = int32(uint32(ad) >> (uint(b4) % 32))
ck:
	ay = 65536 - eD
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = 16
	az = ay*a1>>(uint(b5)%32) + a1
	aA = ay*a0>>(uint(b5)%32) + a0
	jz = base.I32_div_s(az*az+aA*aA, int32(-512))
	eE = jz * ((ay + 65536) >> 8)
	if 65535 < eE {
		ay = int32(uint32(eE)>>(uint(b5)%32)) + ay
		goto cl
	}
	eF = 0
	if ab < eF {
		goto cm
	}
	eG = aA
cn:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = eG
	eH = 0
	if ax < eH {
		goto co
	}
	eI = az
cp:
	*(*int32)(unsafe.Add(a, uint32(aa))) = eI
	eJ = 65536
	jA = base.I32_div_s(a1*az+a0*aA, eJ)
	eK = jA + eJ
	if 0 < A {
		goto cq
	}
	ae = eK << (uint(0-A) % 32)
g:
	if ae != 0 {
		a2 = ae
		goto au
	}
	a7 = X
	fc = Y
	fd = as
	ck = Z
	fe = at
	ff = au
	fg = av
	fh = aw
	goto be
cd:
	if ab == 0 {
		goto cr
	}
	if ab < 0 {
		goto cs
	}
	ev = 65536
ct:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ev
	ae = ac
	goto g
cr:
	ae = 0
	goto g
cs:
	ev = -65536
	goto ct
ce:
	if ax < 0 {
		goto cu
	}
	ex = 65536
cv:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ex
	ae = ad
	goto g
cu:
	ex = -65536
	goto cv
cf:
	aX = int32(uint32(ac)>>(uint(ey)%32)) + ad
	goto cg
ch:
	eA = -15
	goto ci
cj:
	aY = ad << (uint(A) % 32)
	aZ = ac << (uint(A) % 32)
	eB = 1
	if uint32(aZ) < uint32(aY) {
		goto cw
	}
	eC = int32(int64(int32(uint32(aY)>>(uint(eB)%32))) + int64(aZ))
cx:
	eD = eC
	a0 = aZ
	a1 = aY
	goto ck
cw:
	eC = int32(int64(aY) + int64(int32(uint32(aZ)>>(uint(eB)%32))))
	goto cx
cm:
	eG = eF - aA
	goto cn
co:
	eI = eH - az
	goto cp
cq:
	eL = 1
	ae = int32(uint32(int32(int64(eK)+int64(eL<<(uint(A-eL)%32)))) >> (uint(A) % 32))
	goto g
av:
	jB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e6 = jB
	e7 = Z
	e8 = au
	e9 = av
	fa = aw
	fb = jC
	goto bd
aw:
	eM = X
	eN = Y
	eO = as
	eP = at
	goto ax
ay:
	G = 0 - eS
	goto az
aA:
	B = Y
	goto aB
aC:
	q = 0 - eV
	goto aD
aE:
	b8 = 0
	hf = base.I64_extend_i32_s(G)
	jD = base.B2i32(G < b8)
	if G < b8 {
		goto cy
	}
	hg = hf
cz:
	kM = base.I64_div_u_s(hg*g1+int64(uint64(aL)>>1), aL)
	eW = base.I32_wrap_i64(kM)
	if jD^jt != 0 {
		goto cA
	}
	eX = eW
cB:
	cc = eX
	goto aT
cy:
	hg = 0 - hf
	goto cz
cA:
	eX = b8 - eW
	goto cB
aF:
	br = 0 - bq
	goto aG
aH:
	b9 = 2147483647
	goto aM
aI:
	hi = 0 - hh
	goto aJ
aK:
	hj = 0 - c8
	goto aL
aN:
	cb = ca - eY
	goto aO
aP:
	eZ = ca - cb
	goto aQ
aR:
	e0 = a3 - b9
	goto aS
aU:
	H = eT
	goto aV
aW:
	cd = 0
	hl = base.I64_extend_i32_s(H)
	jF = base.B2i32(H < cd)
	if H < cd {
		goto cC
	}
	hm = hl
cD:
	kO = base.I64_div_u_s(hm*g0+int64(uint64(aL)>>1), aL)
	e1 = base.I32_wrap_i64(kO)
	if jF^js != 0 {
		goto cE
	}
	e2 = e1
cF:
	ch = cc
	ci = e2
	goto t
cC:
	hm = 0 - hl
	goto cD
cE:
	e2 = cd - e1
	goto cF
aX:
	bs = 0 - bq
	goto aY
aZ:
	ce = 2147483647
	goto a4
a0:
	ho = 0 - hn
	goto a1
a2:
	hp = 0 - c8
	goto a3
a5:
	cg = cf - e3
	goto a6
a7:
	e4 = cf - cg
	goto a8
a9:
	e5 = a4 - ce
	goto ba
bb:
	a5 = X
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = S + a5<<3
	jH = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ch + d7 + jH
	jI = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ci + d6 + jI
	if a5 < ar {
		goto cH
	}
	cj = aW
cI:
	if cj != z {
		a5 = cj
		goto cG
	}
	goto bc
cH:
	cj = a5 + 1
	goto cI
bf:
	cl = z + 1
	goto bg
bi:
	ai = 0 - hF
	goto bj
bk:
	hG = 0 - hC
	goto bl
bm:
	ft = fs
	goto bn
bo:
	hH = 0 - hD
	goto bp
bq:
	fv = fu
	goto br
bs:
	hI = 0 - hx
	goto bt
bu:
	fx = cw - fw
	goto bv
bw:
	hJ = 0 - hw
	goto bx
by:
	fz = cx - fy
	goto bz
bA:
	hK = int64(*(*int32)(unsafe.Add(a, uint32(aD)+4)))
	k3 = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	hL = hK * k3
	bx = 63
	by = 32768
	bz = 16
	hM = int64(*(*int32)(unsafe.Add(a, uint32(aD))))
	k4 = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	hN = hM * k4
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = base.I32_wrap_i64(int64(uint64(hL+hL>>(uint(bx)%64)+by)>>(uint(bz)%64))) + base.I32_wrap_i64(int64(uint64(hN+hN>>(uint(bx)%64)+by)>>(uint(bz)%64)))
	k5 = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	hO = hK * k5
	k6 = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	hP = hM * k6
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.I32_wrap_i64(int64(uint64(hO+hO>>(uint(bx)%64)+by)>>(uint(bz)%64))) + base.I32_wrap_i64(int64(uint64(hP+hP>>(uint(bx)%64)+by)>>(uint(bz)%64)))
	goto l
bB:
	cA = e + 108
	aE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if cA == 0 {
		goto m
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(cA)+2)))
	if be == 0 {
		goto m
	}
	fA = be & 3
	fB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if 4 <= uint32(be) {
		goto cJ
	}
	fN = fB
cK:
	aG = fN
	fO = 0
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = jY + aE
	fP = aG + 4
	jZ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = jZ + aF
	fQ = fO + 1
	if fQ&65535 != fA {
		aG = aG + 8
		fO = fQ
		goto cL
	}
m:
	goto bC
cJ:
	n = fB
	fC = 0
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = jQ + aE
	fD = 4
	fE = n + fD
	jR = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = jR + aF
	fF = n + 8
	jS = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = jS + aE
	fG = n + 12
	jT = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = jT + aF
	fH = n + 16
	jU = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = jU + aE
	fI = n + 20
	jV = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = jV + aF
	fJ = n + 24
	jW = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = jW + aE
	fK = n + 28
	jX = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = jX + aF
	fL = n + 32
	fM = fC + fD
	if fM&65535 != be&65532 {
		n = fL
		fC = fM
		goto cM
	}
	if fA == 0 {
		goto m
	}
	fN = fL
	goto cK
bD:
	m.StepsLeft = b - 1
	fU = m.T0[fT].(func(*base.Module, int32, int32, int32, int32) int32)(m, af, c - -64, I+20, t)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	if fU != 0 {
		p = c
		C = fU
		goto b
	}
	goto bE
E:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gf = 32
	gg = -64
	gh = (ge + gf) & gg
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gh
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = gh - ge
	gi = (cH + gf) & gg
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gi
	cI = gi - cH
	goto w
bF:
	fV = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if uint32(fV) <= 1 {
		goto cN
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2812)))
	if j4&4 != 0 {
		cH = fW
		goto E
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+136))
	fX = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	fY = fX - cD
	if cD < 24 {
		goto cO
	}
	cE = fY
cP:
	bf = (cE + 32) & -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bf
	fZ = cC + fV*44
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ-36)))
	j5 = *(*int32)(unsafe.Add(a, uint32(fZ-40)))
	cF = fW - j5
	f1 = f0 + cF
	if cF < 24 {
		goto cQ
	}
	cG = f1
cR:
	bg = (cG + 32) & -64
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bg
	f2 = 0
	if base.B2i32(bf < fX)|base.B2i32(cD <= f2) == f2 {
		goto cS
	}
	f4 = bf
cT:
	f5 = 0
	if base.B2i32(cF <= f5)|base.B2i32(f0 < bg) == f5 {
		goto cU
	}
	f7 = bg
cV:
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = f4 - cE
	cI = f7 - cG
	goto w
cN:
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cH = j3
	goto E
cO:
	cE = fY - 8
	goto cP
cQ:
	cG = f1 + 8
	goto cR
cS:
	f3 = bf + -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f3
	f4 = f3
	goto cT
cU:
	f6 = bg - -64
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f6
	f7 = f6
	goto cV
bG:
	gj = 20
	cK = I + gj
	r = c + gj
	gk = 0
	if base.B2i32(cK == gk)|base.B2i32(r == gk) != 0 {
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if cL == 0 {
		goto n
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(cK)+2)))
	if gl == 0 {
		goto n
	}
	ld = int64(*(*int32)(unsafe.Add(a, uint32(r)+12)))
	le = int64(*(*int32)(unsafe.Add(a, uint32(r)+8)))
	lf = int64(*(*int32)(unsafe.Add(a, uint32(r)+4)))
	lg = int64(*(*int32)(unsafe.Add(a, uint32(r))))
	aH = cL
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = aH + 4
	hW = int64(*(*int32)(unsafe.Add(a, uint32(gm))))
	hX = ld * hW
	bA = 63
	bB = 32768
	bC = 16
	hY = int64(*(*int32)(unsafe.Add(a, uint32(aH))))
	hZ = le * hY
	*(*int32)(unsafe.Add(a, uint32(gm))) = base.I32_wrap_i64(int64(uint64(hX+hX>>(uint(bA)%64)+bB)>>(uint(bC)%64))) + base.I32_wrap_i64(int64(uint64(hZ+hZ>>(uint(bA)%64)+bB)>>(uint(bC)%64)))
	h0 = hW * lf
	h1 = hY * lg
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.I32_wrap_i64(int64(uint64(h0+h0>>(uint(bA)%64)+bB)>>(uint(bC)%64))) + base.I32_wrap_i64(int64(uint64(h1+h1>>(uint(bA)%64)+bB)>>(uint(bC)%64)))
	gn = aH + 8
	if uint32(gn) < uint32(cL+gl<<3) {
		aH = gn
		goto cW
	}
n:
	cM = 0
	if base.B2i32(c+6760 == cM)|base.B2i32(r == cM) == cM {
		goto cX
	}
cY:
	goto bH
cX:
	h2 = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	lh = int64(*(*int32)(unsafe.Add(a, uint32(r)+12)))
	h3 = h2 * lh
	bD = 63
	bE = 32768
	bF = 16
	h4 = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))))
	li = int64(*(*int32)(unsafe.Add(a, uint32(r)+8)))
	h5 = h4 * li
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = base.I32_wrap_i64(int64(uint64(h3+h3>>(uint(bD)%64)+bE)>>(uint(bF)%64))) + base.I32_wrap_i64(int64(uint64(h5+h5>>(uint(bD)%64)+bE)>>(uint(bF)%64)))
	lj = int64(*(*int32)(unsafe.Add(a, uint32(r)+4)))
	h6 = h2 * lj
	lk = int64(*(*int32)(unsafe.Add(a, uint32(r))))
	h7 = h4 * lk
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = base.I32_wrap_i64(int64(uint64(h6+h6>>(uint(bD)%64)+bE)>>(uint(bF)%64))) + base.I32_wrap_i64(int64(uint64(h7+h7>>(uint(bD)%64)+bE)>>(uint(bF)%64)))
	goto cY
bI:
	cN = I + 20
	J = 0
	aI = J - gp
	if cN == J {
		goto o
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(cN)+2)))
	if bh == 0 {
		goto o
	}
	gq = bh & 3
	gr = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if 4 <= uint32(bh) {
		goto cZ
	}
	gD = gr
c0:
	aJ = gD
	gE = 0
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kj + aI
	gF = aJ + 4
	kk = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = kk + J
	gG = gE + 1
	if gG&65535 != gq {
		aJ = aJ + 8
		gE = gG
		goto c1
	}
o:
	goto bJ
cZ:
	o = gr
	gs = 0
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = kb + aI
	gt = 4
	gu = o + gt
	kc = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = kc + J
	gv = o + 8
	kd = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = kd + aI
	gw = o + 12
	ke = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = ke + J
	gx = o + 16
	kf = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = kf + aI
	gy = o + 20
	kg = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = kg + J
	gz = o + 24
	kh = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = kh + aI
	gA = o + 28
	ki = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = ki + J
	gB = o + 32
	gC = gs + gt
	if gC&65535 != bh&65532 {
		o = gB
		gs = gC
		goto c2
	}
	if gq == 0 {
		goto o
	}
	gD = gB
	goto c0
bK:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cO)+2)))
	if cP == 0 {
		goto c3
	}
	bi = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cP == 1 {
		goto c4
	}
	bl = bi + 8
	cQ = bj
	cR = bj
	cS = bk
	cT = bk
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	if cQ < bm {
		goto c6
	}
	cU = cQ
c7:
	if bm < cR {
		goto c8
	}
	cV = cR
c9:
	bn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cT < bn {
		goto da
	}
	cW = cT
db:
	if bn < cS {
		goto dc
	}
	cX = cS
dd:
	gH = bl + 8
	if uint32(gH) < uint32(bi+cP<<3) {
		bl = gH
		cQ = cU
		cR = cV
		cS = cX
		cT = cW
		goto c5
	}
	cY = cU
	cZ = cV
	c0 = cX
	c1 = cW
F:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = c1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = cY
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = cZ
	goto bL
c3:
	cY = 0
	cZ = ag
	c0 = ag
	c1 = ag
	goto F
c4:
	cY = bj
	cZ = bj
	c0 = bk
	c1 = bk
	goto F
c6:
	cU = bm
	goto c7
c8:
	cV = bm
	goto c9
da:
	cW = bn
	goto db
dc:
	cX = bn
	goto dd
d:
	gK = 0
	ky = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if ky == gK {
		c4 = gK
		goto y
	}
	kz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	c4 = kz - kA
	goto y
bM:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	if uint32(ku) <= uint32(af) {
		goto d
	}
	kv = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	kw = int32(*(*int16)(unsafe.Add(a, uint32(kv+af<<1))))
	if 0 <= kw {
		goto d
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(t)+32)))
	if kx == 0 {
		goto d
	}
	goto x
	goto x
}
func Fn13867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var eq, b, bV, er, bW, es, et, aE, R, bX, bY, aF, eu, bZ, ev, ew int32
	var b0, ex, u, ey, aG, S, b1, b2, aH, ez, b3, eA, eB, b4, eC, T int32
	var aI, b5, U, f, aJ, eD, eE, eF, V, eG, aK, eH, aL, eI, b6, b7 int32
	var eJ, b8, eK, eL, b9, aM, aN, eM, eN, eO, j, eP, eQ, eR, eS, aO int32
	var eT, eU, ca, eV, cb, aP, eW, aQ, W, g, eX, eY, eZ, cc, cd, e0 int32
	var ce, cf, cg, e1, ch, E, e2, ci, k, v, cj, ck, e3, e4, aR, e5 int32
	var e6, e7, e8, cl, X, e9, fa, cm, fb, w, cn, co, aS, cp, aT, F int32
	var l, fc, fd, fe, ff, fg, cq, fh, fi, fj, fk, fl, cr, fm, fn, fo int32
	var fp, d, Y, e, Z, fq, cs, aa, aU, ab, fr, ct, ac, aV, ad, fs int32
	var aW, ae, aX, af, ft, cu, cv, n, o, G, fu, ag, aY, fv, cw, cx int32
	var cy, cz, aZ, cA, a0, x, y, ah, cB, fw, cC, cD, a1, ai, fx, cE int32
	var aj, a2, ak, fy, cF, al, a3, am, fz, a4, an, a5, ao, fA, cG, cH int32
	var p, q, H, fB, ap, a6, fC, cI, cJ, cK, cL, a7, cM, a8, z, A int32
	var aq, cN, fD, cO, cP, cQ, cR, ar, r, as, cS, a9, fE, B, fF, cT int32
	var fG, cU, fH, ba, cV, cW, cX, cY, cZ, fI, fJ, fK, fL, c0, fM, fN int32
	var fO, fP, fQ, fR, c1, fS, h, fT, at, fU, fV, fW, au, c2, c3, c4 int32
	var fX, fY, fZ, av, f0, f1, f2, c5, s, c6, f3, f4, f5, f6, c7, bb int32
	var f7, f8, c8, bc, f9, ga, c9, bd, da, be, db, gb, dc, gc, gd, dd int32
	var ge, de, df, gf, gg, gh, bf, gi, gj, gk, gl, dg, gm, gn, gp, gq int32
	var gr, dh, I, gs, bg, di, gt, gu, gv, t, C, D, dj, bh, dk, bi int32
	var dl, bj, bk, J, bl, dm, dn, bm, bn, bo, aw, do, bp, bq, br, dp int32
	var bs, bt, bu, ax, dq, bv, bw, dr, ds, dt, du, K, L, dv, dw, dx int32
	var gw, gx, gy, dy, dz, gz, dA, gA, dB, gB, dC, gC, dD, gD, gE, gF int32
	var gG, gH, dE, gI, gJ, dF, gK, gL, gM, gN, gO, dG, gP, dH, dI, gQ int32
	var dJ, dK, dL, bx, by, dM, N, dN, ay, dO, bz, dP, dQ, dR, bA, dS int32
	var dT, dU, dV, dW, az, gR, dX, dY, O, bB, dZ, bC, bD, bE, aA, d0 int32
	var bF, bG, bH, d1, bI, bJ, bK, aB, d2, bL, bM, gS, bN, gT, d3, d4 int32
	var d5, gU, bO, d6, d7, d8, d9, ea, eb, P, ec, gV, ed, gW, gX, gY int32
	var gZ, ee, g0, g1, ef, g2, g3, g4, g5, bP, g6, g7, g8, g9, eg, ha int32
	var bQ, bR, eh, hb, hc, hd, he, bS, hf, hg, hh, hi, ei, bT, ej, hj int32
	var aC, hk, hl, hm, hn, ho, hp, Q, hq, ek, bU, hr, el, hs, em, ht int32
	var hu, hv, hw, hx, aD, en, eo, hy, hz, i int32
	var ep, hA, hB, hC, hD, hE int64
	_ = fK
	eq = m.G0
	b = eq - 1536
	m.G0 = b
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bV
	er = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	m.StepsLeft = c - 1
	bW = Fn13667(m, er, 8479194, bV)
	a = m.M
	c = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+488)) = bW
	et = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	aE = *(*int32)(unsafe.Add(a, uint32(et)+4))
	R = 0
	if base.B2i32(aE == R)|0 != 0 {
		u = R
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if bX == 0 {
		u = R
		goto q
	}
	bY = aE + 20
	aF = bY
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aF)))
	bZ = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	m.StepsLeft = c - 1
	ew = Fn18578(m, ev, 8408681)
	a = m.M
	c = m.StepsLeft
	if ew != 0 {
		goto P
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	u = ex
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+492)) = u
	if u == 0 {
		goto Q
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	aG = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	S = 0
	if base.B2i32(aG == S)|0 != 0 {
		T = S
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if b1 == 0 {
		T = S
		goto r
	}
	b2 = aG + 20
	aH = b2
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aH)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	m.StepsLeft = c - 1
	eB = Fn18578(m, eA, 8529446)
	a = m.M
	c = m.StepsLeft
	if eB != 0 {
		goto S
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b3)+20))
	T = eC
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+552)) = T
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+492))
	b5 = b + 12
	U = 0
	base.MemoryFill(m, b5, U, int32(360))
	*(*int32)(unsafe.Add(a, uint32(l1)+544)) = U
	*(*int64)(unsafe.Add(a, uint32(l1)+536)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+284)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+348)) = 3932
	*(*int32)(unsafe.Add(a, uint32(l1)+172)) = 4
	*(*int64)(unsafe.Add(a, uint32(l1)+276)) = 30067367936
	f = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	eD = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.StepsLeft = c - 1
	m.T0[eE].(func(*base.Module, int32, int32, int32, int32))(m, b5, U, U, aJ)
	a = m.M
	c = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+103)) = 0
	m.StepsLeft = c - 1
	V = Fn13868(m, f, 8433501, 14)
	a = m.M
	c = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	if V != 0 {
		goto T
	}
U:
	m.StepsLeft = c - 1
	aL = Fn13677(m, f, 0)
	a = m.M
	c = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	if aL != 0 {
		g = aL
		goto c
	}
	b6 = b + 1528
	m.StepsLeft = c - 1
	b7 = Fn13676(m, f, b6)
	a = m.M
	c = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if b8 == 0 {
		goto V
	}
	aM = b8
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	g = aM
c:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if eX != 0 {
		goto X
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m.StepsLeft = c - 1
	Fn13604(m, aJ, eY)
	a = m.M
	c = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	if cd != 0 {
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ce = e0
	cf = cc
Y:
	m.StepsLeft = c - 1
	cg = Fn13869(m, l1, b+12, cf, ce)
	a = m.M
	c = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	if cg != 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if e2 != 0 {
		goto Z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	cp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aT = aS + cp
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	F = 3
	if cp == 0 {
		h = F
		goto d
	}
	l = aS
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(fc != 101)|base.B2i32(uint32(aT) <= uint32(l+9)) != 0 {
		goto j
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if fd != 101 {
		goto j
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if fe != 120 {
		goto j
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if ff != 101 {
		goto j
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if fg == 99 {
		goto ab
	}
j:
	cq = b + 12
	fh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	m.T0[fh].(func(*base.Module, int32))(m, cq)
	a = m.M
	c = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fj != 0 {
		h = F
		goto d
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	m.T0[fk].(func(*base.Module, int32))(m, cq)
	a = m.M
	c = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(cr) < uint32(aT) {
		l = cr
		goto aa
	}
	h = F
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
b:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dz != 0 {
		goto ac
	}
ad:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dA != 0 {
		goto ae
	}
af:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dB != 0 {
		goto ag
	}
ah:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dC != 0 {
		goto ai
	}
aj:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if dD != 0 {
		goto ak
	}
al:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+360))
	m.StepsLeft = c - 1
	Fn13617(m, gE, dy)
	a = m.M
	c = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+360))
	m.StepsLeft = c - 1
	Fn13604(m, dy, gG)
	a = m.M
	c = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m.StepsLeft = c - 1
	Fn13604(m, dE, gI)
	a = m.M
	c = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dF
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if gK == dF {
		goto am
	}
an:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	m.T0[gN].(func(*base.Module, int32))(m, b+12)
	a = m.M
	c = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dG|base.B2i32(l2 < 0) != 0 {
		i = dG
		goto e
	}
	if l2&65535 != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(l1)+420))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = gP
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dI = dH | 2577
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dI
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+156)))
	if gQ != 0 {
		goto ap
	}
	dK = dI
aq:
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+532))
	if dL != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bx
	if bx != 0 {
		goto at
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+364))
	if dU == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = dU
k:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if dV != 0 {
		goto au
	}
	dW = 8541383
av:
	az = dW
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = az
	gR = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	dX = 0
	dY = base.B2i32(gR != dX)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dY
	O = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if O == dX {
		goto v
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	dZ = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if base.B2i32(bB == 0)|base.B2i32(bB != dZ) != 0 {
		bF = bB
		bG = dZ
		goto w
	}
	bC = O + 1
	bD = 8714361
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if aA == 0 {
		bF = aA
		bG = bE
		goto w
	}
	d0 = 1
	if aA == bE {
		bC = bC + d0
		bD = bD + d0
		goto aw
	}
	bF = aA
	bG = bE
w:
	if bF-bG != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dY | 2
v:
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 0
	gS = int32(*(*int16)(unsafe.Add(a, uint32(l1)+466)))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = gS
	bN = int32(*(*int16)(unsafe.Add(a, uint32(l1)+470)))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = bN
	gT = *(*int32)(unsafe.Add(a, uint32(l1)+472))
	d3 = 65535
	d4 = 16
	d5 = (gT + d3) >> (uint(d4) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = d5
	gU = *(*int32)(unsafe.Add(a, uint32(l1)+476))
	bO = (gU + d3) >> (uint(d4) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = bO
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+68)))
	if d6 == 0 {
		goto az
	}
	d8 = d6
aA:
	*(*uint16)(unsafe.Add(a, uint32(l1)+76)) = uint16(d5)
	*(*uint16)(unsafe.Add(a, uint32(l1)+72)) = uint16(bN)
	*(*uint16)(unsafe.Add(a, uint32(l1)+70)) = uint16(bO)
	d9 = bO - bN
	ea = base.I32_div_u_s(d8*12, int32(10))
	if base.I32_extend16_s(ea) < d9 {
		goto aB
	}
	eb = ea
aC:
	*(*uint16)(unsafe.Add(a, uint32(l1)+74)) = uint16(eb)
	P = 0
	ec = b + 12
	gV = *(*int32)(unsafe.Add(a, uint32(l1)+424))
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+492))
	gW = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	m.StepsLeft = c - 1
	gY = m.T0[gX].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, ec, l1, P, P, gV, dL, P, P, 8890)
	a = m.M
	c = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if gY == 0 {
		goto aD
	}
aE:
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+74)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+78)) = uint16(ho)
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+158))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = hp
	if bW == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 281489831782755
	Q = *(*int32)(unsafe.Add(a, uint32(u)+32))
	hq = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ek = 0
	m.StepsLeft = c - 1
	bU = Fn13661(m, hq, ek, b+12, ek)
	a = m.M
	c = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if bU == 0 {
		goto x
	}
	el = bU & 255
	if el == 163 {
		goto x
	}
	if el != 7 {
		i = bU
		goto e
	}
x:
	hs = 7
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(hs)
	em = 0
	ht = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	switch ht - 1 {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	default:
		i = em
	}
e:
	m.G0 = b + 1536
	m.StepsLeft = c
	return i
a:
	m.StepsLeft = c
	return 0
P:
	b0 = aF + 4
	if uint32(b0) < uint32(bY+bX<<2) {
		aF = b0
		goto O
	}
	u = R
	goto q
Q:
	i = 11
	goto e
S:
	b4 = aH + 4
	if uint32(b4) < uint32(b2+b1<<2) {
		aH = b4
		goto R
	}
	T = S
	goto r
T:
	if V&255 != 2 {
		g = V
		goto c
	}
	m.StepsLeft = c - 1
	aK = Fn13868(m, f, 8665896, 10)
	a = m.M
	c = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	if aK != 0 {
		g = aK
		goto c
	}
	goto U
y:
	eP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if eP == 0 {
		goto aK
	}
	m.StepsLeft = c - 1
	ca = Fn13649(m, aJ, j, b+8)
	a = m.M
	c = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cb != 0 {
		g = cb
		goto c
	}
	m.StepsLeft = c - 1
	aP = Fn13675(m, f, ca, j)
	a = m.M
	c = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	if aP != 0 {
		g = aP
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	aQ = j
aL:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ + W
	ce = aQ
	cf = W
	goto Y
aM:
	eO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(eO)
	j = eK
	goto y
z:
	m.StepsLeft = c - 1
	aN = Fn13677(m, f, 0)
	a = m.M
	c = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	if aN != 0 {
		g = aN
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = eN
	goto y
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if b7 == 32769 {
		goto aM
	}
	goto z
V:
	if 2 <= uint32((b7+32767)&65535) {
		goto z
	}
	m.StepsLeft = c - 1
	eK = Fn13696(m, f, b6)
	a = m.M
	c = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if b9 == 0 {
		goto aN
	}
	aM = b9
	goto W
aK:
	eQ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(eQ)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	eR = *(*int32)(unsafe.Add(a, uint32(f)))
	eS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eR + eS
	m.StepsLeft = c - 1
	aO = Fn13678(m, f, j)
	a = m.M
	c = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	if aO != 0 {
		g = aO
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aQ = eU
	goto aL
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	goto b
aO:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	at = 32
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(at)
	fU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*uint8)(unsafe.Add(a, uint32(fU)+1)) = uint8(at)
	fV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*uint8)(unsafe.Add(a, uint32(fV)+2)) = uint8(at)
	fW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*uint8)(unsafe.Add(a, uint32(fW)+3)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au + c2
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c3
	if c3 != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	c4 = Fn13869(m, l1, b+12, au, c2)
	a = m.M
	c = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	if c4 != 0 {
		goto b
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+176)))
	fZ = fY & 254
	*(*uint8)(unsafe.Add(a, uint32(l1)+176)) = uint8(fZ)
	av = *(*int32)(unsafe.Add(a, uint32(l1)+532))
	if av == 0 {
		goto f
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(av)))
	f1 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if f0 != int32(1)<<(uint(f1)%32) {
		goto aP
	}
	s = av
aQ:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+416))
	if c6 == 0 {
		goto A
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if c6 == f3 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s)+416)) = 0
A:
	f4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if f4 != 0 {
		goto aR
	}
aS:
	m.StepsLeft = c - 1
	Fn13870(m, l1)
	a = m.M
	c = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+532))
	if c7 == 0 {
		goto f
	}
	bb = c7
aT:
	f7 = *(*int32)(unsafe.Add(a, uint32(bb)+136))
	if f7 == 0 {
		goto aU
	}
	bc = bb
aV:
	f9 = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	if f9 == 0 {
		goto aW
	}
	bd = bc
aX:
	da = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if da == 0 {
		goto B
	}
	be = bd + 88
	db = da
aY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if gb != 0 {
		goto aZ
	}
	m.StepsLeft = c - 1
	Fn13870(m, l1)
	a = m.M
	c = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+532))
	if gd == 0 {
		goto f
	}
B:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+544))
	if dd == 0 {
		goto t
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	de = 4
	df = 0
	m.StepsLeft = c - 1
	gf = Fn13607(m, ge, de, df, dd, df, b+de)
	a = m.M
	c = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+548)) = gf
	gh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if gh == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+544)) = 0
	goto b
l:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fQ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	m.StepsLeft = c - 1
	m.T0[fQ].(func(*base.Module, int32, int32, int32))(m, fO, fP, 55665)
	a = m.M
	c = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	c1 = 3
	fS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if uint32(c1) < uint32(fS) {
		goto aO
	}
	h = c1
	goto d
Z:
	ci = 0
	k = ci
	v = ci
a0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cj = b + 1528
	m.StepsLeft = c - 1
	ck = Fn13676(m, E, cj)
	a = m.M
	c = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if e4|base.B2i32(1 < uint32((ck+32767)&65535)) != 0 {
		w = v
		goto g
	}
	m.StepsLeft = c - 1
	aR = Fn13696(m, E, cj)
	a = m.M
	c = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if e6 != 0 {
		w = v
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if ck != 32770 {
		w = v
		goto g
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(e7-e8) < uint32(aR) {
		w = v
		goto g
	}
	cl = k + aR
	m.StepsLeft = c - 1
	X = Fn13660(m, ch, 1, k, cl, v, b+8)
	a = m.M
	c = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fa != 0 {
		w = X
		goto g
	}
	m.StepsLeft = c - 1
	cm = Fn13675(m, E, k+X, aR)
	a = m.M
	c = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	if cm == 0 {
		k = cl
		v = X
		goto a0
	}
	w = X
g:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	cn = 3
	if k != 0 {
		goto a1
	}
	co = cn
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = co
	if k != 0 {
		goto l
	}
	h = cn
	goto d
a1:
	co = 0
	goto a2
ab:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fm + fn
	fo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	m.T0[fo].(func(*base.Module, int32))(m, b+12)
	a = m.M
	c = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = Y - d
	Z = 0
	if base.B2i32(d&3 == Z)|base.B2i32(e == Z) == Z {
		goto a3
	}
	n = d
	o = e
	G = base.B2i32(e != Z)
m:
	if G == 0 {
		goto C
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(10 == fu)|base.B2i32(uint32(o) < 4) == 0 {
		goto a4
	}
	cA = n
	a0 = o
a5:
	if a0 == 0 {
		goto C
	}
	x = cA
	y = a0
h:
	ah = x
	cB = y
a6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if 10 == fw {
		goto a7
	}
	cC = 1
	cD = cB - cC
	if cD != 0 {
		ah = ah + cC
		cB = cD
		goto a6
	}
C:
	a1 = 0
a8:
	if a1 != 0 {
		goto a9
	}
	cR = 1
ba:
	if uint32(Y) <= uint32(d) {
		h = F
		goto d
	}
	ar = 0
bb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = ar + d
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(as == 9)|base.B2i32(as == 32)|base.B2i32(as == 10)|cR&base.B2i32(as == 13) != 0 {
		goto bc
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	B = a9 + fE - d - ar
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if fF != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	fH = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+106)) = uint8(fH)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ba = a9
be:
	cV = r + 3
	if uint32(Y) <= uint32(cV) {
		goto n
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32((cW-48)&255) < 10 {
		goto D
	}
	switch cW - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto D
	default:
	}
n:
	if B == 0 {
		goto l
	}
	base.MemoryCopy(m, ba, r, B)
	goto l
a3:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fq == 10 {
		goto bf
	}
	cs = 1
	aa = e - cs
	aU = 0
	ab = d + cs
	if base.B2i32(ab&3 == aU)|base.B2i32(aa == aU) != 0 {
		n = ab
		o = aa
		G = base.B2i32(aa != aU)
		goto m
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if fr == 10 {
		x = ab
		y = aa
		goto h
	}
	ct = 2
	ac = e - ct
	aV = 0
	ad = d + ct
	if base.B2i32(ad&3 == aV)|base.B2i32(ac == aV) != 0 {
		n = ad
		o = ac
		G = base.B2i32(ac != aV)
		goto m
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if fs == 10 {
		x = ad
		y = ac
		goto h
	}
	aW = 3
	ae = e - aW
	aX = 0
	af = d + aW
	if base.B2i32(af&aW == aX)|base.B2i32(ae == aX) != 0 {
		n = af
		o = ae
		G = base.B2i32(ae != aX)
		goto m
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ft == 10 {
		x = af
		y = ae
		goto h
	}
	cu = 4
	cv = e - cu
	n = d + cu
	o = cv
	G = base.B2i32(cv != 0)
	goto m
bf:
	x = d
	y = e
	goto h
a4:
	ag = n
	aY = o
bg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ag)))
	cw = fv ^ 168430090
	cx = -2139062144
	if (16843008-cw|cw)&cx != cx {
		x = ag
		y = aY
		goto h
	}
	cy = 4
	cz = ag + cy
	aZ = aY - cy
	if 3 < uint32(aZ) {
		ag = cz
		aY = aZ
		goto bg
	}
	cA = cz
	a0 = aZ
	goto a5
a7:
	a1 = ah
	goto a8
a9:
	ai = 0
	if base.B2i32(d&3 == ai)|base.B2i32(e == ai) == ai {
		goto bh
	}
	p = d
	q = e
	H = base.B2i32(e != ai)
o:
	if H == 0 {
		goto E
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(13 == fB)|base.B2i32(uint32(q) < 4) == 0 {
		goto bi
	}
	cM = p
	a8 = q
bj:
	if a8 == 0 {
		goto E
	}
	z = cM
	A = a8
i:
	aq = z
	cN = A
bk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if 13 == fD {
		goto bl
	}
	cO = 1
	cP = cN - cO
	if cP != 0 {
		aq = aq + cO
		cN = cP
		goto bk
	}
E:
	cQ = 0
bm:
	cR = base.B2i32(uint32(cQ) < uint32(a1))
	goto ba
bh:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fx == 13 {
		goto bn
	}
	cE = 1
	aj = e - cE
	a2 = 0
	ak = d + cE
	if base.B2i32(ak&3 == a2)|base.B2i32(aj == a2) != 0 {
		p = ak
		q = aj
		H = base.B2i32(aj != a2)
		goto o
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if fy == 13 {
		z = ak
		A = aj
		goto i
	}
	cF = 2
	al = e - cF
	a3 = 0
	am = d + cF
	if base.B2i32(am&3 == a3)|base.B2i32(al == a3) != 0 {
		p = am
		q = al
		H = base.B2i32(al != a3)
		goto o
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if fz == 13 {
		z = am
		A = al
		goto i
	}
	a4 = 3
	an = e - a4
	a5 = 0
	ao = d + a4
	if base.B2i32(ao&a4 == a5)|base.B2i32(an == a5) != 0 {
		p = ao
		q = an
		H = base.B2i32(an != a5)
		goto o
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if fA == 13 {
		z = ao
		A = an
		goto i
	}
	cG = 4
	cH = e - cG
	p = d + cG
	q = cH
	H = base.B2i32(cH != 0)
	goto o
bn:
	z = d
	A = e
	goto i
bi:
	ap = p
	a6 = q
bo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ap)))
	cI = fC ^ 218959117
	cJ = -2139062144
	if (16843008-cI|cI)&cJ != cJ {
		z = ap
		A = a6
		goto i
	}
	cK = 4
	cL = ap + cK
	a7 = a6 - cK
	if 3 < uint32(a7) {
		ap = cL
		a6 = a7
		goto bo
	}
	cM = cL
	a8 = a7
	goto bj
bl:
	cQ = aq
	goto bm
bc:
	cS = ar + 1
	if d+cS != Y {
		ar = cS
		goto bb
	}
	h = F
	goto d
bd:
	m.StepsLeft = c - 1
	cT = Fn13649(m, ch, B+1, b+8)
	a = m.M
	c = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cU != 0 {
		h = cU
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	ba = cT
	goto be
D:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if uint32((cX-48)&255) < 10 {
		goto bp
	}
	switch cX - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto n
	}
bp:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if uint32((cY-48)&255) < 10 {
		goto bq
	}
	switch cY - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto n
	}
bq:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if uint32((cZ-48)&255) < 10 {
		goto br
	}
	switch cZ - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto n
	}
br:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	fI = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+24))
	m.StepsLeft = c - 1
	fK = m.T0[fJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+12, ba, B, b+1528, 0)
	a = m.M
	c = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c0
	fM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(c0+fM))) = uint8(fN)
	goto l
t:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+420)) = bf
	gi = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if gi != 0 {
		goto bs
	}
bt:
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+52))
	if gn != 0 {
		goto F
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if gp != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
F:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(l1)+396)) = gq
	hB = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l1)+428)) = hB
	gr = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(l1)+400)) = gr
	dh = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l1)+424)) = dh
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = I
	gs = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if gs == 1 {
		goto bu
	}
bv:
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	if 1001 <= uint32(gx) {
		goto bw
	}
bx:
	gy = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(gy) < 1001 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+284)) = 1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+544)) = 0
	goto t
aP:
	m.StepsLeft = c - 1
	Fn13870(m, l1)
	a = m.M
	c = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+532))
	if c5 == 0 {
		goto f
	}
	s = c5
	goto aQ
aR:
	f5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if f5 != 0 {
		bb = s
		goto aT
	}
	goto aS
aU:
	m.StepsLeft = c - 1
	Fn13870(m, l1)
	a = m.M
	c = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+532))
	if c8 == 0 {
		goto f
	}
	bc = c8
	goto aV
aW:
	m.StepsLeft = c - 1
	Fn13870(m, l1)
	a = m.M
	c = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+532))
	if c9 == 0 {
		goto f
	}
	bd = c9
	goto aX
aZ:
	dc = db - 1
	if dc != 0 {
		be = be + 12
		db = dc
		goto aY
	}
	goto B
bs:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(l1)+404)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(l1)+392)) = gk
	hA = *(*int64)(unsafe.Add(a, uint32(b)+332))
	*(*int64)(unsafe.Add(a, uint32(l1)+408)) = hA
	gl = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(l1)+416)) = gl
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dg
	goto bt
bu:
	bg = 0
	di = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bg < di {
		goto by
	}
	dw = I
	dx = bg
bz:
	*(*int32)(unsafe.Add(a, uint32(l1)+380)) = dx
	*(*int32)(unsafe.Add(a, uint32(l1)+376)) = dw
	gw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l1)+372)) = gw
	goto bv
by:
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+388))
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+384))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	t = 0
	C = I
	D = bg
bA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dj = gu + t<<1
	bh = 0
	*(*uint16)(unsafe.Add(a, uint32(dj))) = uint16(bh)
	dk = t << 2
	bi = *(*int32)(unsafe.Add(a, uint32(gv+dk)))
	dl = dk + gt
	*(*int32)(unsafe.Add(a, uint32(dl))) = 8635515
	if base.B2i32(bi == bh)|base.B2i32(bf <= bh) != 0 {
		K = C
		L = D
		goto u
	}
	bj = dh
	bk = 0
bB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	J = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if base.B2i32(bl == 0)|base.B2i32(bl != dm) != 0 {
		bp = bl
		bq = dm
		goto G
	}
	dn = 1
	bm = bi + dn
	bn = J + dn
bC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if aw == 0 {
		bp = aw
		bq = bo
		goto G
	}
	do = 1
	if aw == bo {
		bm = bm + do
		bn = bn + do
		goto bC
	}
	bp = aw
	bq = bo
G:
	if bp-bq == 0 {
		goto bD
	}
	du = bk + 1
	if bf != du {
		bj = bj + 4
		bk = du
		goto bB
	}
	K = C
	L = D
u:
	dv = t + 1
	if dv != di {
		t = dv
		C = K
		D = L
		goto bA
	}
	dw = K
	dx = L
	goto bz
bD:
	*(*int32)(unsafe.Add(a, uint32(dl))) = J
	*(*uint16)(unsafe.Add(a, uint32(dj))) = uint16(bk)
	br = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if base.B2i32(br == 0)|base.B2i32(br != dp) != 0 {
		bv = br
		bw = dp
		goto H
	}
	bs = 8635516
	bt = J + 1
bE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if ax == 0 {
		bv = ax
		bw = bu
		goto H
	}
	dq = 1
	if ax == bu {
		bs = bs + dq
		bt = bt + dq
		goto bE
	}
	bv = ax
	bw = bu
H:
	if bv-bw == 0 {
		K = C
		L = D
		goto u
	}
	dr = t + 1
	if dr < D {
		goto bF
	}
	ds = dr
bG:
	if t < C {
		goto bH
	}
	dt = C
bI:
	K = dt
	L = ds
	goto u
bF:
	ds = D
	goto bG
bH:
	dt = t
	goto bI
bw:
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = 7
	goto bx
ac:
	m.StepsLeft = c - 1
	m.T0[dz].(func(*base.Module, int32))(m, b+112)
	a = m.M
	c = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto ad
ae:
	m.StepsLeft = c - 1
	m.T0[dA].(func(*base.Module, int32))(m, b+212)
	a = m.M
	c = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto af
ag:
	m.StepsLeft = c - 1
	m.T0[dB].(func(*base.Module, int32))(m, b+164)
	a = m.M
	c = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto ah
ai:
	m.StepsLeft = c - 1
	m.T0[dC].(func(*base.Module, int32))(m, b+260)
	a = m.M
	c = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto aj
ak:
	m.StepsLeft = c - 1
	m.T0[dD].(func(*base.Module, int32))(m, b+312)
	a = m.M
	c = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto al
am:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m.StepsLeft = c - 1
	Fn13604(m, dE, gL)
	a = m.M
	c = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto an
ao:
	i = 6
	goto e
ap:
	dJ = dH | 2581
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dJ
	dK = dJ
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dK | 256
	goto as
at:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if by == 0 {
		goto k
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if dM == 0 {
		goto bJ
	}
	N = by
	dN = dM
	ay = bx
bK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dO = dN & 255
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if dO == bz {
		goto bL
	}
	dP = dO - 32
	if dP != 13 {
		goto bM
	}
	dQ = 0
bN:
	if dQ == 0 {
		goto bO
	}
	switch bz - 32 {
	case 0, 13:
		dR = N
		goto I
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto k
	default:
	}
	if bz != 0 {
		goto k
	}
	az = N
	goto s
bJ:
	az = 8541383
	goto s
bP:
	az = 8541383
	goto s
J:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if dT != 0 {
		N = bA
		dN = dT
		ay = dS
		goto bK
	}
	goto bP
I:
	bA = dR
	dS = ay + 1
	goto J
bL:
	dR = N + 1
	goto I
bM:
	dQ = dP
	goto bN
bO:
	bA = N + 1
	dS = ay
	goto J
au:
	dW = dV
	goto av
ax:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	d1 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if base.B2i32(bH == 0)|base.B2i32(bH != d1) != 0 {
		bL = bH
		bM = d1
		goto K
	}
	bI = O + 1
	bJ = 8608475
bQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if aB == 0 {
		bL = aB
		bM = bK
		goto K
	}
	d2 = 1
	if aB == bK {
		bI = bI + d2
		bJ = bJ + d2
		goto bQ
	}
	bL = aB
	bM = bK
K:
	if bL-bM != 0 {
		goto v
	}
	goto ay
az:
	d7 = 1000
	*(*uint16)(unsafe.Add(a, uint32(l1)+68)) = uint16(d7)
	d8 = d7
	goto aA
aB:
	eb = d9
	goto aC
aD:
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(ee)
	hC = *(*int64)(unsafe.Add(a, uint32(l1)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l1)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l1)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+1508)) = base.I64_rotl(hE, int64(32))
	g0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+82)) = uint8(g0)
	g1 = *(*int32)(unsafe.Add(a, uint32(l1)+420))
	if g1 <= ee {
		aC = P
		goto L
	}
	ef = b + 1528
	m.StepsLeft = c - 1
	g2 = Fn13872(m, ec, 0, ef, b+8)
	a = m.M
	c = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	if g2 != 0 {
		goto M
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+128))
	bP = *(*int32)(unsafe.Add(a, uint32(g5)+52))
	if bP == 0 {
		goto M
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	m.StepsLeft = c - 1
	m.T0[g8].(func(*base.Module, int32, int32))(m, g6, ef)
	a = m.M
	c = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
M:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+420))
	if ha < 2 {
		aC = eg
		goto L
	}
	bQ = eg
	bR = 1
bR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eh = b + 1528
	m.StepsLeft = c - 1
	hb = Fn13872(m, b+12, bR, eh, b+8)
	a = m.M
	c = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if hb != 0 {
		goto N
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	he = *(*int32)(unsafe.Add(a, uint32(hd)+128))
	bS = *(*int32)(unsafe.Add(a, uint32(he)+52))
	if bS == 0 {
		goto N
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(bS)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	m.StepsLeft = c - 1
	m.T0[hh].(func(*base.Module, int32, int32))(m, hf, eh)
	a = m.M
	c = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
N:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bQ < ei {
		goto bS
	}
	bT = bQ
bT:
	ej = bR + 1
	hj = *(*int32)(unsafe.Add(a, uint32(l1)+420))
	if ej < hj {
		bQ = bT
		bR = ej
		goto bR
	}
	aC = bT
L:
	hk = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	m.StepsLeft = c - 1
	m.T0[hl].(func(*base.Module, int32))(m, b+12)
	a = m.M
	c = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	hn = int32(uint32((aC+aC>>31+32768)&-65536) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(l1)+76)) = uint16(hn)
	goto aE
bS:
	bT = ei
	goto bT
aF:
	i = 0
	goto e
p:
	en = *(*int32)(unsafe.Add(a, uint32(aD)))
	if en == 0 {
		i = em
		goto e
	}
	eo = 0
	m.StepsLeft = c - 1
	hy = Fn13661(m, en, eo, b+12, eo)
	a = m.M
	c = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	i = hy
	goto e
aI:
	hx = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(hx)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1818326065
	aD = Q + 12
	goto p
aG:
	hw = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(hw)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1094992451
	aD = Q + 8
	goto p
aJ:
	hv = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(hv)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1094992453
	aD = Q + 4
	goto p
aH:
	hu = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(hu)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1094995778
	aD = Q
	goto p
}
func Fn14094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, eH, c, l, aK, eI, f, eJ, b4, eK, eL, aL, V, eM, eN, b5 int32
	var eO, y, t, o, b6, W, X, Y, eP, b7, u, I, Z, b8, aa, eQ int32
	var eR, eS, eT, b9, eU, ca, ab, cb, cc, eV, eW, ac, J, K, cd, eX int32
	var z, eY, ce, g, ad, eZ, e0, e1, aM, cf, e2, e3, aN, e4, ae, e5 int32
	var e6, cg, e7, ch, e8, e9, fa, ci, af, fb, fc, fd, fe, L, d, aO int32
	var ff, fg, fh, fi, cj, fj, ck, fk, cl, fl, aP, fm, cm, cn, fn, fo int32
	var fp, co, fq, cp, fr, cq, fs, ft, cr, ag, fu, cs, ct, cu, i, fv int32
	var r, fw, cv, fx, cw, fy, aQ, fz, cx, fA, fB, fC, fD, cy, n, fE int32
	var aR, v, N, fF, cz, fG, cA, cB, fH, cC, fI, cD, cE, fJ, fK, A int32
	var w, fL, cF, fM, cG, fN, cH, fO, cI, fP, aS, aT, j, fQ, fR, cJ int32
	var fS, cK, fT, cL, fU, ah, aU, cM, fV, cN, ai, aV, aW, aj, ak, al int32
	var am, cO, an, aX, aY, x, ao, ap, aq, cP, aZ, a0, cQ, a1, a2, a3 int32
	var cR, cS, cT, cU, a4, a5, p, a6, ar, q, a7, a8, a9, O, P, ba int32
	var B, fW, cV, cW, cX, bb, Q, fX, fY, cY, fZ, f0, cZ, f1, f2, c0 int32
	var f3, f4, bc, c1, as, c2, f5, f6, c3, c4, C, f7, f8, bd, D, f9 int32
	var ga, be, E, gb, gc, R, c5, c6, bf, S, gd, ge, c7, gf, gg, c8 int32
	var gh, gi, c9, gj, gk, bg, da, at, db, gl, gm, dc, dd, de, gn, bh int32
	var df, gp, e, gq, dg, dh, gr, di, bi, dj, dk, dl, dm, gs, dn, bj int32
	var do, bk, dp, dq, bl, dr, gt, gu, ds, gv, dt, du, dv, gw, dw, gx int32
	var bm, dx, gy, bn, dy, bo, bp, dz, bq, dA, dB, gz, au, dC, gA, br int32
	var dD, dE, dF, gB, dG, T, dH, dI, dJ, F, dK, gC, dL, av, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, aw, bs, dV, bt, bu, dW, dX, dY, bv int32
	var G, bw, ax, ay, gD, bx, by, dZ, bz, d0, d1, az, d2, gE, gF, d3 int32
	var d4, d5, gG, bA, gH, d6, d7, aA, bB, d8, H, aB, aC, aD, d9, gI int32
	var ea, eb, ec, U, ed, ee, aE, gJ, bC, gK, gL, gM, gN, ef, eg, gO int32
	var gP, eh, gQ, s, gR, ei, gS, gT, gU, bD, bE, ej, bF, bG, bH, aF int32
	var ek, bI, bJ, bK, el, bL, bM, bN, aG, em, bO, bP, en, gV, gW, bQ int32
	var eo, bR, bS, bT, aH, ep, bU, bV, eq, bW, er, bX, bY, bZ, aI, es int32
	var b0, b1, et, eu, gX, gY, gZ, g0, ev, g1, g2, h int32
	var b2, ew, ex, g3, b3, ey, ez, eA, eB, g4, eC, aJ, eD, eE, eF, eG int64
	var g5 int64
	_ = gD
	k = 0
	eH = m.G0
	c = eH - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	m.StepsLeft = b - 1
	aK = Fn13677(m, l0, k)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aK
	if aK != 0 {
		h = aK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	m.StepsLeft = b - 1
	f = Fn13602(m, l, 48, c+24)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b4 == 0 {
		goto P
	}
	if f == 0 {
		L = b4
		d = k
		goto Q
	}
	af = k
l:
	fb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	Fn13604(m, l, fb)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	m.StepsLeft = b - 1
	Fn13604(m, l, f)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = fe
	d = af
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	if L&255 != 176 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn14097(m, l1)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	h = 2
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
P:
	eK = 32767
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(eK)
	*(*int32)(unsafe.Add(a, uint32(f))) = 20480
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = l
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = eL
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 9107
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	V = Fn13649(m, aL, 1024, c+28)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if eN != 0 {
		z = V
		goto c
	}
	m.StepsLeft = b - 1
	b5 = Fn13683(m, l0, V, 1024)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if b5 == 0 {
		z = V
		goto c
	}
	y = 1024
	t = b5
	o = V
	b6 = 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 0
	X = b6
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(W) {
		u = W
		goto w
	}
	Y = W
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = int32(*(*int8)(unsafe.Add(a, uint32(Y+o))))
	if 31 < eP {
		u = Y
		goto w
	}
	b7 = Y + 1
	if t != b7 {
		Y = b7
		goto U
	}
	u = t
w:
	I = u + o
	Z = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(Z+u+1) {
		goto W
	}
	b8 = 1
	aa = Z + b8
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(Z+I+b8))))
	if 31 < eQ {
		Z = aa
		goto V
	}
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+I))) = uint8(eR)
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if eS != 35 {
		goto X
	}
Y:
	ca = 1
	W = aa + u + ca
	X = X + ca
	goto T
c:
	m.StepsLeft = b - 1
	Fn13604(m, aL, z)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ce
	g = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if ce == 0 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	Fn14096(m, g)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.StepsLeft = b - 1
	Fn13604(m, l, e9)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ci
	af = ci
	goto l
ab:
	z = K
	goto c
W:
	if u == 0 {
		goto ac
	}
	ab = t - u
	if ab == 0 {
		ac = y
		J = ab
		K = o
		goto x
	}
	base.MemoryCopy(m, o, I, ab)
	ac = y
	J = ab
	K = o
x:
	m.StepsLeft = b - 1
	cd = Fn13683(m, l0, J+K, ac-J)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if cd != 0 {
		y = ac
		t = cd + J
		o = K
		b6 = X
		goto S
	}
	goto ab
X:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	b9 = m.T0[eT].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, I, aa, X, f, c+8)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b9
	if b9 != 0 {
		z = o
		goto c
	}
	goto Y
ad:
	cb = y << 2
	m.StepsLeft = b - 1
	cc = Fn13660(m, aL, 1, y, cb, o, c+28)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if eW != 0 {
		z = cc
		goto c
	}
	ac = cb
	J = t
	K = cc
	goto x
ac:
	if uint32(y) < 65536 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3
	z = o
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3
	af = 0
	goto l
Z:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto af
	}
	if ad&1 == 0 {
		goto ae
	}
ag:
	if ad&32 != 0 {
		goto ah
	}
	ch = 185
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ch
	goto aa
af:
	if ad&4096 == 0 {
		goto m
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+48))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if eZ|e0 == 0 {
		goto m
	}
	e1 = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(f)+12)))
	cf = e1 - aM
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if cf != e2 {
		goto aj
	}
ak:
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if e3 != aM&65535 {
		goto al
	}
am:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+18)))
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if aN != e4 {
		goto an
	}
ao:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(f)+20)))
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if ae != e5 {
		goto ap
	}
aq:
	cg = base.I32_extend16_s(ae) + base.I32_extend16_s(aN)
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if cg == e7 {
		goto m
	}
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(cg)
m:
	if ad&1 != 0 {
		goto ag
	}
	af = g
	goto l
aj:
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cf)
	goto ak
al:
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(aM)
	goto am
an:
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(aN)
	goto ao
ap:
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(ae)
	e6 = 0 - ae
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(e6)
	goto aq
ah:
	ch = 186
	goto ai
n:
	m.StepsLeft = b - 1
	B = Fn13649(m, fu, a6, c+8)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = B
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cV != 0 {
		h = cV
		goto b
	}
	if ar != 0 {
		goto ar
	}
	C = B
as:
	if a8 == 0 {
		goto at
	}
	D = C
au:
	if a5 == 0 {
		goto av
	}
	E = D
aw:
	if ba != 0 {
		goto ax
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if gb != E {
		goto ay
	}
	R = E
az:
	if q != 0 {
		goto aA
	}
aB:
	if q == 0 {
		goto y
	}
	c5 = q & 3
	c6 = 0
	if 4 <= uint32(q) {
		goto aC
	}
	da = c6
aD:
	at = R + da
	db = c5
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if gl == 32 {
		goto aF
	}
aG:
	dc = 1
	dd = db - dc
	if dd != 0 {
		at = at + dc
		db = dd
		goto aE
	}
y:
	de = R + q
aH:
	gn = 0
	*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(gn)
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bh
	if bh != 0 {
		h = bh
		goto b
	}
	df = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = df
	gp = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = gp + df
	m.StepsLeft = b - 1
	e = Fn13602(m, l, 16, c+20)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = e
	dg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dg != 0 {
		h = dg
		goto b
	}
	m.StepsLeft = b - 1
	dh = Fn14098(m, d, 8786167)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if dh == 0 {
		goto aI
	}
	bi = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bi
	dj = d + 36
	if bi < 32768 {
		dk = bi
		dl = dj
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = 32767
A:
	m.StepsLeft = b - 1
	dm = Fn14098(m, d, 8786122)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	if dm == 0 {
		goto aJ
	}
	bj = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bj
	do = d + 40
	if bj < 32768 {
		bk = bj
		dp = do
		goto B
	}
	dq = do
	bl = 32767
aK:
	*(*int32)(unsafe.Add(a, uint32(dq))) = bl
	dr = bl
aL:
	gt = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gu = dr + gt
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(gu)
	m.StepsLeft = b - 1
	ds = Fn14098(m, d, 8814946)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if ds != 0 {
		goto aM
	}
	gw = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	dw = 1
	gx = base.I32_div_s(gw<<(uint(dw)%32)|dw, int32(3))
	bm = gx
C:
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(bm)
	m.StepsLeft = b - 1
	dx = Fn14098(m, d, 8819477)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if dx != 0 {
		goto aN
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bq != 0 {
		goto aO
	}
	gz = int32(*(*int16)(unsafe.Add(a, uint32(e)+2)))
	au = gz << 6
o:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = au
	m.StepsLeft = b - 1
	dC = Fn14098(m, d, 8819532)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	if dC != 0 {
		goto aP
	}
aQ:
	m.StepsLeft = b - 1
	dF = Fn14098(m, d, 8781902)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if dF != 0 {
		goto aR
	}
	dG = d + 20
aS:
	T = *(*int32)(unsafe.Add(a, uint32(dG)))
	if T == 0 {
		F = 0
		goto D
	}
	if uint32(T-32768) < 4294901761 {
		F = 32767
		goto D
	}
	dH = 0
	dI = 16
	if T < dH {
		goto aT
	}
	dJ = T
aU:
	F = dJ
D:
	m.StepsLeft = b - 1
	dK = Fn14098(m, d, 8778665)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	if dK != 0 {
		goto aV
	}
	dL = d + 24
aW:
	av = *(*int32)(unsafe.Add(a, uint32(dL)))
	if av != 0 {
		goto aX
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dQ != 0 {
		az = dQ
		goto p
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dR
	az = dR
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	m.StepsLeft = b - 1
	d2 = Fn14098(m, d, 8803752)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	if d2 != 0 {
		goto aY
	}
	d3 = -1
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	d5 = 0
	gG = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	bA = Fn13660(m, l, 8, d5, gG, d5, c+20)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = bA
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d6 != 0 {
		h = d6
		goto b
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+148)) = d7
	aA = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aA == d7 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aA != 1 {
		goto a0
	}
	U = 0
a1:
	ed = bA + U<<3
	*(*uint16)(unsafe.Add(a, uint32(ed)+4)) = uint16(U)
	ee = *(*int32)(unsafe.Add(a, uint32(d4+U*36)+4))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	if ee != bB {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+148)) = U
q:
	m.StepsLeft = b - 1
	aE = Fn14098(m, d, 8778885)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bC = Fn14098(m, d, 8817844)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if base.B2i32(aE == 0)|base.B2i32(bC == 0) != 0 {
		goto e
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if gL != 1 {
		goto e
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if gM != 1 {
		goto e
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if gN == 0 {
		goto e
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if ef == 0 {
		goto e
	}
	eg = c + 20
	m.StepsLeft = b - 1
	gO = Fn13706(m, l, ef, eg)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = gO
	eh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eh != 0 {
		h = eh
		goto b
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	m.StepsLeft = b - 1
	s = Fn13706(m, l, gQ, eg)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = s
	ei = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ei != 0 {
		h = ei
		goto b
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if gS|32 != 105 {
		goto i
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if gT|32 != 115 {
		goto i
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if gU|32 != 111 {
		goto i
	}
	bD = s + 3
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	ej = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if base.B2i32(bE == 0)|base.B2i32(bE != ej) != 0 {
		bI = bE
		bJ = ej
		goto E
	}
	bF = s + 4
	bG = 8865129
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if aF == 0 {
		bI = aF
		bJ = bH
		goto E
	}
	ek = 1
	if aF == bH {
		bF = bF + ek
		bG = bG + ek
		goto a2
	}
	bI = aF
	bJ = bH
E:
	if bI-bJ == 0 {
		goto F
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	el = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(bK == 0)|base.B2i32(bK != el) != 0 {
		bO = bK
		bP = el
		goto G
	}
	bL = s + 4
	bM = 8853943
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if aG == 0 {
		bO = aG
		bP = bN
		goto G
	}
	em = 1
	if aG == bN {
		bL = bL + em
		bM = bM + em
		goto a3
	}
	bO = aG
	bP = bN
G:
	if bO-bP != 0 {
		goto H
	}
	en = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if gV != 49 {
		goto H
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(en)+1)))
	if gW == 0 {
		goto F
	}
H:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	eo = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if base.B2i32(bQ == 0)|base.B2i32(bQ != eo) != 0 {
		bU = bQ
		bV = eo
		goto I
	}
	bR = s + 4
	bS = 8889608
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if aH == 0 {
		bU = aH
		bV = bT
		goto I
	}
	ep = 1
	if aH == bT {
		bR = bR + ep
		bS = bS + ep
		goto a4
	}
	bU = aH
	bV = bT
I:
	if bU-bV != 0 {
		goto i
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	er = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if base.B2i32(bW == 0)|base.B2i32(bW != er) != 0 {
		b0 = bW
		b1 = er
		goto J
	}
	bX = eq + 1
	bY = 8783495
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if aI == 0 {
		b0 = aI
		b1 = bZ
		goto J
	}
	es = 1
	if aI == bZ {
		bX = bX + es
		bY = bY + es
		goto a5
	}
	b0 = aI
	b1 = bZ
J:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	if b0-b1 != 0 {
		goto K
	}
a6:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 281489831782755
K:
	ev = 0
	m.StepsLeft = b - 1
	g1 = Fn13661(m, 11271056, ev, c+8, ev)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	h = g1
	goto b
L:
	cT = 0
	cU = 1
	a4 = cT
	a5 = 1
	p = ct
	a6 = cs
	ar = cu
	q = ag
	a7 = cT
	a8 = cU
	a9 = k
	O = k
	P = k
	ba = cU
	goto n
r:
	if n != 0 {
		goto a7
	}
	aZ = an
	a0 = k
a8:
	if x != 0 {
		goto a9
	}
	a1 = aZ
	a2 = 0
ba:
	a3 = 0
	cR = base.B2i32(n == a3)
	cS = base.B2i32(x == a3)
	if a1 == a3 {
		a4 = n
		a5 = cR
		p = ct
		a6 = cs
		ar = cu
		q = a2
		a7 = x
		a8 = aq
		a9 = ao
		O = ap
		P = a0
		ba = cS
		goto n
	}
	a4 = n
	a5 = cR
	p = aX
	a6 = a1
	ar = aY
	q = a2
	a7 = x
	a8 = aq
	a9 = ao
	O = ap
	P = a0
	ba = cS
	goto n
s:
	if A != 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	cO = Fn18585(m, w)
	a = m.M
	b = m.StepsLeft
	an = am + cO + 1
	aX = aj
	aY = ak
	x = al
	ao = w
	ap = cO
	aq = 0
	goto r
t:
	aj = r
	ak = aV
	al = aW
	am = 0
	goto s
j:
	aV = 0
	aW = ai
	goto t
bc:
	cN = 0
	aj = r
	ak = cN
	al = j
	am = cN
	goto s
R:
	if L != 0 {
		h = L
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = d
	aO = 0
	if base.B2i32(l2&65535 == aO)|base.B2i32(l2 <= aO) == aO {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = 1
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fg | 18
	if d == 0 {
		goto d
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if fh == 0 {
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(d)+88))
	m.StepsLeft = b - 1
	cj = Fn13619(m, 8818158, fi)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if cj == 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if ck == 0 {
		goto d
	}
	fk = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+fk<<4)+12))
	if cl == 0 {
		goto d
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	switch fl - 67 {
	case 0, 32:
		goto be
	default:
	case 10, 42:
		goto bf
	case 13, 45:
		aP = 8
		goto u
	}
d:
	fm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cm = 16
	cn = fm - cm
	if base.B2i32(cn == 0)|base.B2i32(cn == cm) != 0 {
		goto bg
	}
bh:
	fo = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if fo == 0 {
		goto k
	}
	fp = *(*int32)(unsafe.Add(a, uint32(d)+88))
	m.StepsLeft = b - 1
	co = Fn13619(m, 8822218, fp)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if co == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if cp == 0 {
		goto k
	}
	fr = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+fr<<4)+12))
	if cq == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	fs = Fn13706(m, l, cq, c+20)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = fs
	cr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cr == 0 {
		goto M
	}
	h = cr
	goto b
bd:
	m.StepsLeft = b - 1
	Fn14097(m, l1)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	h = 6
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aP
	goto d
be:
	aP = 32
	goto u
bf:
	aP = 16
	goto u
bg:
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fn | 4
	goto bh
M:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	cs = 8
	ct = 7
	cu = 8541383
	i = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if i == ag {
		goto L
	}
	fv = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if fv == 0 {
		goto L
	}
	r = 0
	fw = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	cv = Fn13619(m, 8786229, fw)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	if cv == 0 {
		n = r
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)+76))
	if cw == 0 {
		n = r
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cv)))
	aQ = cw + fy<<4
	fz = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if fz != 1 {
		n = r
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if cx == 0 {
		n = r
		goto f
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	switch fA - 73 {
	case 0, 6, 32, 38:
		goto bi
	default:
		n = r
	}
f:
	fE = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if fE == 0 {
		goto bj
	}
	v = 0
	N = 1
	fF = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	cz = Fn13619(m, 8822841, fF)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if cz == 0 {
		A = N
		w = v
		goto g
	}
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(i)+76))
	if cB == cA {
		A = N
		w = cA
		goto g
	}
	fH = *(*int32)(unsafe.Add(a, uint32(cz)))
	cC = cB + fH<<4
	fI = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if fI != 1 {
		A = N
		w = 0
		goto g
	}
	cD = 0
	cE = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	if cE == cD {
		A = N
		w = cD
		goto g
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if fJ|32 != 98 {
		A = N
		w = 0
		goto g
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = fK | 2
	A = 0
	w = 8714360
g:
	fL = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if fL == 0 {
		ai = v
		goto j
	}
	cF = 0
	fM = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	cG = Fn13619(m, 8823013, fM)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if cG == 0 {
		j = v
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)+76))
	if cH == 0 {
		j = v
		goto h
	}
	fO = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = cH + fO<<4
	fP = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if fP != 1 {
		j = v
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if aS == 0 {
		j = v
		goto h
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if base.B2i32(aT == 0)|base.B2i32(aT == 78)|base.B2i32(aT == 110) != 0 {
		j = v
		goto h
	}
	j = aS
h:
	fQ = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if fQ == 0 {
		aV = cF
		aW = j
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	cJ = Fn13619(m, 8823027, fR)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	if cJ == 0 {
		ai = j
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)+76))
	if cK == 0 {
		ai = j
		goto j
	}
	fT = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = cK + fT<<4
	fU = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if fU != 1 {
		aV = cF
		aW = j
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	if ah == 0 {
		ai = j
		goto j
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if base.B2i32(aU == 0)|base.B2i32(aU == 78)|base.B2i32(aU == 110) != 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	cM = Fn18585(m, ah)
	a = m.M
	b = m.StepsLeft
	aj = cM
	ak = ah
	al = j
	am = cM + 1
	goto s
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto M
bi:
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = fB | 1
	fC = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if fD&223 == 79 {
		goto bk
	}
	cy = 8762474
bl:
	n = cy
	goto f
bk:
	cy = 8641475
	goto bl
bj:
	aR = 0
	an = aR
	aX = r
	aY = aR
	x = aR
	ao = k
	ap = k
	aq = 1
	goto r
bb:
	an = am
	aX = aj
	aY = ak
	x = al
	ao = 0
	ap = k
	aq = 1
	goto r
a7:
	m.StepsLeft = b - 1
	cP = Fn18585(m, n)
	a = m.M
	b = m.StepsLeft
	aZ = an + cP + 1
	a0 = cP
	goto a8
a9:
	m.StepsLeft = b - 1
	cQ = Fn18585(m, x)
	a = m.M
	b = m.StepsLeft
	a1 = aZ + cQ + 1
	a2 = cQ
	goto ba
ar:
	if p != 0 {
		goto bm
	}
bn:
	if p == 0 {
		goto N
	}
	cW = p & 3
	cX = 0
	if 4 <= uint32(p) {
		goto bo
	}
	c1 = cX
bp:
	as = B + c1
	c2 = cW
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if f5 == 32 {
		goto br
	}
bs:
	c3 = 1
	c4 = c2 - c3
	if c4 != 0 {
		as = as + c3
		c2 = c4
		goto bq
	}
N:
	C = p + B
	goto as
bm:
	base.MemoryCopy(m, B, ar, p)
	goto bn
bo:
	bb = cX
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = B + bb
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if fX == 32 {
		goto bu
	}
bv:
	cY = Q + 1
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if fZ == 32 {
		goto bw
	}
bx:
	cZ = Q + 2
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if f1 == 32 {
		goto by
	}
bz:
	c0 = Q + 3
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if f3 == 32 {
		goto bA
	}
bB:
	bc = bb + 4
	if p&-4 != bc {
		bb = bc
		goto bt
	}
	if cW == 0 {
		goto N
	}
	c1 = bc
	goto bp
bu:
	fY = 45
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(fY)
	goto bv
bw:
	f0 = 45
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(f0)
	goto bx
by:
	f2 = 45
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(f2)
	goto bz
bA:
	f4 = 45
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(f4)
	goto bB
br:
	f6 = 45
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(f6)
	goto bs
at:
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f7 != C {
		goto bC
	}
	bd = C
bD:
	if O != 0 {
		goto bE
	}
bF:
	D = bd + O
	goto au
bC:
	f8 = 32
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(f8)
	bd = C + 1
	goto bD
bE:
	base.MemoryCopy(m, bd, a9, O)
	goto bF
av:
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f9 != D {
		goto bG
	}
	be = D
bH:
	if P != 0 {
		goto bI
	}
bJ:
	E = be + P
	goto aw
bG:
	ga = 32
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ga)
	be = D + 1
	goto bH
bI:
	base.MemoryCopy(m, be, a4, P)
	goto bJ
ax:
	de = E
	goto aH
ay:
	gc = 32
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(gc)
	R = E + 1
	goto az
aA:
	base.MemoryCopy(m, R, a7, q)
	goto aB
aC:
	bf = c6
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = R + bf
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if gd == 32 {
		goto bL
	}
bM:
	c7 = S + 1
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if gf == 32 {
		goto bN
	}
bO:
	c8 = S + 2
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if gh == 32 {
		goto bP
	}
bQ:
	c9 = S + 3
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if gj == 32 {
		goto bR
	}
bS:
	bg = bf + 4
	if q&-4 != bg {
		bf = bg
		goto bK
	}
	if c5 == 0 {
		goto y
	}
	da = bg
	goto aD
bL:
	ge = 45
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(ge)
	goto bM
bN:
	gg = 45
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(gg)
	goto bO
bP:
	gi = 45
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(gi)
	goto bQ
bR:
	gk = 45
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(gk)
	goto bS
aF:
	gm = 45
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(gm)
	goto aG
z:
	if 0 <= dk {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	goto A
aI:
	di = int32(*(*int16)(unsafe.Add(a, uint32(d)+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = di
	dk = di
	dl = d + 36
	goto z
B:
	if 0 <= bk {
		dr = bk
		goto aL
	}
	dq = dp
	bl = 0
	goto aK
aJ:
	dn = int32(*(*int16)(unsafe.Add(a, uint32(d)+14)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dn
	bk = dn
	dp = d + 40
	goto B
aM:
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	if uint32(dt-327666) < 4294311965 {
		bm = 32767
		goto C
	}
	du = base.I32_div_s(dt+5, int32(10))
	dv = du >> 31
	bm = du ^ dv - dv
	goto C
aN:
	bn = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	if uint32(bn-328899) < 4294309499 {
		au = 32767
		goto o
	}
	dy = bn >> 31
	bo = bn ^ dy - dy
	b2 = base.I64_extend_i32_s(int32(72270))
	if b2 == 0 {
		goto bT
	}
	ew = base.I64_extend_i32_s(bo)
	if bo < 0 {
		goto bU
	}
	ex = ew
bV:
	g3 = base.I64_div_u_s(base.I64_extend_i32_s(int32(460800))*ex+int64(uint64(b2)>>1), b2)
	bp = base.I32_wrap_i64(g3)
bW:
	if bo>>31|1 < 0 {
		goto bX
	}
	dz = bp
bY:
	au = dz
	goto o
bT:
	bp = 2147483647
	goto bW
bU:
	ex = 0 - ew
	goto bV
bX:
	dz = 0 - bp
	goto bY
aO:
	dA = 32767
	if uint32(dA) < uint32(bq) {
		goto bZ
	}
	dB = bq << 6
b0:
	au = dB
	goto o
bZ:
	dB = dA
	goto b0
aP:
	br = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	dD = br >> 31
	if uint32(br-32768) < 4294901761 {
		goto b1
	}
	dE = (br ^ dD - dD) << 6
b2:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dE
	goto aQ
b1:
	dE = 2097088
	goto b2
aR:
	dG = dF + 12
	goto aS
aT:
	dJ = (dH - T<<(uint(dI)%32)) >> (uint(dI) % 32)
	goto aU
v:
	if F == 0 {
		az = G
		goto p
	}
	ax = bw & 65535
	ay = 0
	eC = base.I64_extend_i32_s(ax)
	gD = base.B2i32(ax < ay)
	if ax < ay {
		goto b3
	}
	aJ = eC
b4:
	if aJ == 0 {
		goto b5
	}
	eD = base.I64_extend_i32_s(F)
	if F < 0 {
		goto b6
	}
	eE = eD
b7:
	eF = base.I64_extend_i32_s(G)
	if G < 0 {
		goto b8
	}
	eG = eF
b9:
	g5 = base.I64_div_u_s(eE*eG+int64(uint64(aJ)>>1), aJ)
	bx = base.I32_wrap_i64(g5)
ca:
	by = 0
	dZ = G>>31 | 1
	if F < by {
		goto cb
	}
	bz = dZ
cc:
	if ax < ay {
		goto cd
	}
	d0 = bz
ce:
	if d0 < 0 {
		goto cf
	}
	d1 = bx
cg:
	az = d1
	goto p
O:
	bt = bs & 65535
	b3 = base.I64_extend_i32_s(int32(72))
	if b3 == 0 {
		goto ch
	}
	ey = base.I64_extend_i32_s(bt)
	if bt < 0 {
		goto ci
	}
	ez = ey
cj:
	eA = base.I64_extend_i32_s(aw)
	if aw < 0 {
		goto ck
	}
	eB = eA
cl:
	g4 = base.I64_div_u_s(ez*eB+int64(uint64(b3)>>1), b3)
	bu = base.I32_wrap_i64(g4)
cm:
	dW = 0
	dX = aw>>31 | 1
	if bt < dW {
		goto cn
	}
	dY = dX
co:
	if dY < 0 {
		goto cp
	}
	bv = bu
cq:
	*(*int32)(unsafe.Add(a, uint32(dV))) = bv
	G = bv
	bw = bs
	goto v
cr:
	dS = 32767
	dT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dT != 0 {
		G = dT
		bw = dS
		goto v
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dU
	aw = dU
	bs = dS
	dV = e + 12
	goto O
aV:
	dL = dK + 12
	goto aW
aX:
	if uint32(av-32768) < 4294901761 {
		goto cr
	}
	dM = av >> 31
	dN = av ^ dM - dM
	dO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dO != 0 {
		G = dO
		bw = dN
		goto v
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dP
	aw = dP
	bs = dN
	dV = e + 12
	goto O
ch:
	bu = 2147483647
	goto cm
ci:
	ez = 0 - ey
	goto cj
ck:
	eB = 0 - eA
	goto cl
cn:
	dY = dW - dX
	goto co
cp:
	bv = 0 - bu
	goto cq
b3:
	aJ = 0 - eC
	goto b4
b5:
	bx = 2147483647
	goto ca
b6:
	eE = 0 - eD
	goto b7
b8:
	eG = 0 - eF
	goto b9
cb:
	bz = by - dZ
	goto cc
cd:
	d0 = by - bz
	goto ce
cf:
	d1 = ay - bx
	goto cg
aY:
	gF = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	d3 = gF
	goto aZ
a0:
	d8 = 1
	H = bA
	aB = d4 + 40
	aC = d8
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = aC - 1
	*(*uint16)(unsafe.Add(a, uint32(H+4))) = uint16(aD)
	d9 = *(*int32)(unsafe.Add(a, uint32(aB-36)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d9
	if bB == d9 {
		goto ct
	}
cu:
	gI = aD + 1
	*(*uint16)(unsafe.Add(a, uint32(H+12))) = uint16(gI)
	ea = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = ea
	if bB == ea {
		goto cv
	}
cw:
	eb = 2
	ec = aC + eb
	if aD+eb != aA&-2 {
		H = H + 16
		aB = aB + 72
		aC = ec
		goto cs
	}
	if aA&d8 == 0 {
		goto q
	}
	U = ec - 1
	goto a1
ct:
	*(*int32)(unsafe.Add(a, uint32(l1)+148)) = aD
	goto cu
cv:
	*(*int32)(unsafe.Add(a, uint32(l1)+148)) = aC
	goto cw
F:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	goto a6
e:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 31159766850
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	et = 0
	m.StepsLeft = b - 1
	eu = Fn13661(m, 11271056, et, c+8, et)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if gY == 0 {
		h = eu
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = g0
	h = eu
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	goto K
}
func Fn14430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, am, d, eR, u, eS, an, eT, eU, f, lW, g, lX, eV, lY, lZ int32
	var cU, eW, eX, eY, eZ, e0, e1, e2, cV, cW, e3, e4, e5, l4, l5, l6 int32
	var l7, cX, e6, ao, l8, e7, l9, e8, e9, cY, fa, ma, mb, fb, mc, fc int32
	var md, fd, fe, ff, l, fg, fh, me, fi, ap, mf, mg, fj, cZ, c0, fk int32
	var fl, fm, c1, c2, c3, c4, c5, c6, c7, c8, bB, c9, da, db, dc, dd int32
	var fn, aq, c, e, de, fo, df, fp, dg, mh, mi, fq, mj, dh, mk, fr int32
	var bC, bD, bE, B, C, D, E, ml, bF, fs, bG, ft, fu, fv, di, dj int32
	var dk, dl, fw, fx, fy, fz, dm, dn, do, dp, fA, mm, fB, mn, fC, mo int32
	var fD, mp, fE, fF, fG, fH, fI, fJ, fK, fL, v, fM, ar, fN, F, G int32
	var mq, mr, dq, H, ms, dr, I, fO, fP, mt, mu, ds, fQ, dt, du, mv int32
	var dv, bH, fR, dw, fS, bI, fT, fU, n, J, as, fV, fW, fX, fY, dx int32
	var bJ, dy, fZ, h, at, f0, f1, o, mw, f2, f3, mx, f4, f5, f6, f7 int32
	var f8, au, dz, K, av, bK, f9, my, ga, aw, gb, gc, gd, ge, gf, gg int32
	var gh, gi, mz, gj, gk, gl, bL, gm, gn, gp, gq, gr, dA, gs, bM, L int32
	var gt, ax, ay, gu, gv, az, gw, gx, bN, gy, gz, aA, bO, bP, gA, gB int32
	var dB, gC, bQ, bR, aB, dC, aC, aD, mA, gD, gE, gF, gG, gH, mB, N int32
	var gI, aE, aF, gJ, gK, aG, gL, gM, bS, gN, gO, aH, bT, bU, gP, gQ int32
	var dD, gR, bV, bW, aI, dE, aJ, aK, mC, gS, gT, gU, gV, gW, mD, gX int32
	var gY, mE, dF, gZ, O, g0, mF, dG, g1, g2, g3, g4, g5, g6, bX, g7 int32
	var g8, g9, dH, ha, hb, aL, dI, dJ, hc, hd, he, hf, hg, P, aM, hh int32
	var hi, hj, hk, dK, bY, dL, hl, i, aN, hm, hn, p, mG, ho, hp, mH int32
	var hq, hr, hs, ht, hu, aO, dM, Q, aP, bZ, hv, mI, hw, aQ, hx, hy int32
	var hz, hA, hB, hC, hD, hE, mJ, hF, hG, hH, b0, hI, hJ, hK, hL, hM int32
	var dN, hN, aR, hO, aS, b1, b2, b3, mK, hP, dO, mL, dP, dQ, b4, mM int32
	var dR, mN, dS, hQ, mO, mP, dT, dU, mQ, dV, hR, hS, hT, hU, hV, hW int32
	var hX, hY, R, S, hZ, aT, aU, h0, h1, aV, h2, h3, b5, h4, h5, aW int32
	var b6, b7, h6, h7, dW, h8, b8, b9, aX, dX, aY, aZ, mR, h9, ia, ib int32
	var ic, id, mS, T, ie, a0, a1, ig, ih, a2, ii, ij, ca, ik, il, a3 int32
	var cb, cc, im, in, dY, io, cd, ce, a4, dZ, a5, a6, mT, ip, iq, ir int32
	var is, it, mU, iu, iv, iw, cf, d0, ix, iy, iz, iA, cg, d1, iB, U int32
	var d2, d3, mV, mW, a7, iC, iD, iE, iF, iG, d4, iH, V, d5, d6, iI int32
	var iJ, iK, iL, iM, iN, W, a8, iO, iP, iQ, iR, d7, ch, d8, iS, j int32
	var a9, iT, iU, q, mX, iV, iW, mY, iX, iY, iZ, i0, i1, ba, d9, X int32
	var bb, ci, i2, mZ, i3, bc, i4, i5, i6, i7, i8, i9, ja, jb, m0, jc int32
	var jd, je, cj, jf, jg, jh, ji, jj, ea, jk, bd, jl, be, ck, cl, cm int32
	var cn, m1, jm, eb, m2, ec, ed, co, m3, ee, m4, ef, eg, m5, m6, eh int32
	var ei, m7, ej, jn, jo, jp, jq, jr, js, jt, Y, Z, ju, bf, bg, jv int32
	var jw, bh, jx, jy, cp, jz, jA, bi, cq, cr, jB, jC, ek, jD, cs, ct int32
	var bj, el, bk, bl, m8, jE, jF, jG, jH, jI, m9, aa, jJ, bm, bn, jK int32
	var jL, bo, jM, jN, cu, jO, jP, bp, cv, cw, jQ, jR, em, jS, cx, cy int32
	var bq, en, br, bs, na, jT, jU, jV, jW, jX, nb, jY, jZ, ab, w, cz int32
	var eo, k, nc, j0, j1, j2, j3, nd, j4, j5, j6, j7, ep, j8, j9, ka int32
	var kb, kc, kd, eq, er, es, et, eu, ev, ew, ke, kf, ex, kg, ey, kh int32
	var ki, ez, bt, x, eA, eB, cA, kj, eC, kk, kl, eD, km, eE, bu, eF int32
	var kn, ko, kp, kq, kr, eG, ks, kt, ku, cB, cC, ne, eH, bv, kv, kw int32
	var kx, ky, cD, kz, kA, nf, kB, kC, kD, ac, y, ad, ae, bw, cE, cF int32
	var ng, nh, z, A int32
	var bx, ni, nj, nk, nl, eI, eJ, eK, kE, nm, nn, no, np, kF, cG, kG int64
	var kH, nq, kI, kJ, cH, cI, cJ, kK, kL, kM, kN, kO, nr, ns, kP, kQ int64
	var kR, kS, nt, nu, kT, eL, eM, cK, kU, cL, by, bz, kV, kW, kX, kY int64
	var kZ, k0, k1, k2, k3, k4, k5, k6, k7, cM, k8, k9, nv, la, lb, cN int64
	var cO, cP, lc, ld, le, nw, nx, lf, lg, lh, li, ny, nz, lj, eN, cQ int64
	var eO, cR, bA, lk, af, r, s, eP, ll, eQ, lm, ln, lo, lp, lq, lr int64
	var ls, lt, lu, lv, ag, ah, ai, lw, lx, ly, lz, lA, lB, lC, lD, cS int64
	var lE, lF, nA, lG, lH, aj, ak, al, lI, lJ, lK, lL, lM, lN, nB, nC int64
	var lO, lP, lQ, lR, nD, nE, lS, nF, nG, nH, lT, cT, lU, lV, nI int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mw, mx, my, mz, mB, mD, mG, mH, mI, mJ, mS, mU, mX, mY, mZ, m0
	_, _ = m9, nb
	t = 0
	am = m.G0
	d = am + -64
	m.G0 = d
	eR = 6
	if l1 == t {
		z = d
		A = eR
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		z = d
		A = eR
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if eS != 0 {
		goto t
	}
	fb = t
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fb
	mc = *(*int32)(unsafe.Add(a, uint32(l0)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = fe
	ff = 6
	if base.B2i32(l3 == fe)|base.B2i32(uint32(l2-33) < 4294967265) != 0 {
		ac = ff
		y = d
		ad = t
		ae = t
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == 0 {
		goto v
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l3)))
	fh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	me = base.I32_div_u_s(int32(2147483647), fh)
	if uint32(me) < uint32(fg) {
		ac = 10
		y = d
		ad = l
		ae = t
		goto c
	}
	fi = 0
	m.StepsLeft = b - 1
	ap = Fn13607(m, l, 12, fi, fg*fh, fi, am+-20)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if mg != 0 {
		bw = d
		cE = l
		cF = ap
		goto e
	}
	fj = 19
	cZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if cZ == 0 {
		ac = fj
		y = d
		ad = l
		ae = ap
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c0 == 0 {
		ac = fj
		y = d
		ad = l
		ae = ap
		goto c
	}
	fk = l2 << 16
	fl = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if fm != 0 {
		goto w
	}
	ez = d
	bt = cZ
	x = fk
	eA = c0
	eB = l
	cA = ap
	kj = fl
	eC = fd
	kk = fc
x:
	if eA <= 0 {
		bw = ez
		cE = eB
		cF = cA
		goto e
	}
	if eC != 0 {
		goto y
	}
	kl = -1
z:
	eD = cA
	km = 0
	eE = kj
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < bt {
		goto B
	}
C:
	kD = km + 1
	if kD != eA {
		eD = eD + bt*12
		km = kD
		eE = bt + eE
		goto A
	}
	bw = ez
	cE = eB
	cF = cA
e:
	m.StepsLeft = b - 1
	Fn13604(m, cE, cF)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	nh = *(*int32)(unsafe.Add(a, uint32(bw)+44))
	z = bw
	A = nh
b:
	m.G0 = z - -64
	m.StepsLeft = b
	return A
t:
	an = eS
	eT = t
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	if eU != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	ao = Fn13649(m, u, 16, d)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if e7 != 0 {
		z = d
		A = e7
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(ao))) = 0
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = l9
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = eT
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if e9 != 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn13604(m, u, an)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if e8 != 0 {
		an = e8
		eT = ao
		goto D
	}
	fb = ao
	goto u
E:
	f = eU
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lW = *(*int32)(unsafe.Add(a, uint32(f)+32))
	switch lW - 1 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
		z = d
		A = 6
		goto b
	}
M:
	goto F
p:
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if e6 != 0 {
		f = e6
		goto I
	}
	goto M
q:
	if cX != 0 {
		z = d
		A = cX
		goto b
	}
	goto p
L:
	nm = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = no
	np = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = np
	m.StepsLeft = b - 1
	l6 = Fn14434(m, u, d, 32, am+-16)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	cX = l6
	goto q
K:
	eI = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eK
	cU = 1
	eW = base.I32_wrap_i64(eK) + (base.I32_wrap_i64(eI) - base.I32_wrap_i64(eJ)<<(uint(cU)%32))
	eX = 31
	eY = eW >> (uint(eX) % 32)
	eZ = eW ^ eY - eY
	kE = 32
	e0 = base.I32_wrap_i64(int64(uint64(eK)>>(uint(kE)%64))) + (base.I32_wrap_i64(int64(uint64(eI)>>(uint(kE)%64))) - base.I32_wrap_i64(int64(uint64(eJ)>>31))&-2)
	e1 = e0 >> (uint(eX) % 32)
	e2 = e0 ^ e1 - e1
	if uint32(e2) < uint32(eZ) {
		goto N
	}
	cV = e2
O:
	if 9 <= uint32(cV) {
		goto P
	}
	e5 = cU
Q:
	m.StepsLeft = b - 1
	l4 = Fn14433(m, u, d, e5, am+-16)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	cX = l4
	goto q
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	g = Fn13649(m, u, 40, d)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)))
	if eV != 0 {
		z = d
		A = eV
		goto b
	}
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bx
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bx
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bx
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(g))) = bx
	lY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = lY
	ni = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = nl
	lZ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = lZ
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g
	goto p
a:
	m.StepsLeft = b
	return 0
N:
	cV = eZ
	goto O
P:
	cW = cV
	e3 = cU
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = e3 << 1
	if 35 < uint32(cW) {
		cW = int32(uint32(cW) >> 2)
		e3 = e4
		goto R
	}
	e5 = e4
	goto Q
G:
	cY = e9
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cY)+36))
	m.StepsLeft = b - 1
	Fn13604(m, u, cY)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	if fa != 0 {
		cY = fa
		goto S
	}
	goto H
c:
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = ac
	bw = y
	cE = ad
	cF = ae
	goto e
v:
	ac = ff
	y = d
	ad = 0
	ae = t
	goto c
w:
	c1 = l2
	c2 = d
	c3 = cZ
	c4 = fk
	c5 = c0
	c6 = l
	c7 = ap
	c8 = fl
	bB = fm
	c9 = md
	da = fd
	db = am + -55
	dc = fc
	dd = base.B2i32(mc == 1)
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if fn != 0 {
		goto U
	}
	kd = c1
	eq = c2
	er = c3
	es = c4
	et = c5
	eu = c6
	ev = c7
	ew = c8
	ke = bB
	kf = c9
	ex = da
	kg = db
	ey = dc
	kh = dd
V:
	ki = *(*int32)(unsafe.Add(a, uint32(ke)+12))
	if ki != 0 {
		c1 = kd
		c2 = eq
		c3 = er
		c4 = es
		c5 = et
		c6 = eu
		c7 = ev
		c8 = ew
		bB = ki
		c9 = kf
		da = ex
		db = kg
		dc = ey
		dd = kh
		goto T
	}
	ez = eq
	bt = er
	x = es
	eA = et
	eB = eu
	cA = ev
	kj = ew
	eC = ex
	kk = ey
	goto x
U:
	aq = c1
	c = c2
	e = fn
	de = c3
	fo = c4
	df = c5
	fp = c6
	dg = c7
	mh = c8
	mi = bB
	fq = c9
	mj = da
	dh = db
	mk = dc
	fr = dd
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bE = 0
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	ml = *(*int32)(unsafe.Add(a, uint32(e)+32))
	switch ml - 1 {
	case 0:
		dm = E
		dn = D
		do = E
		dp = D
		goto r
	case 1:
		di = C
		dj = B
		dk = B
		dl = C
		goto s
	case 2:
		goto X
	default:
		fE = bE
		fF = bE
		fG = bE
		fH = bE
	}
Y:
	fI = fE - aq
	fJ = aq + fF
	if fJ <= fI {
		goto Z
	}
	fK = aq + fG
	fL = fH - aq
	v = fI
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fL < fK {
		goto ab
	}
ac:
	kb = v + 1
	if kb < fJ {
		v = kb
		goto aa
	}
Z:
	kc = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if kc != 0 {
		e = kc
		goto W
	}
	kd = aq
	eq = c
	er = de
	es = fo
	et = df
	eu = fp
	ev = dg
	ew = mh
	ke = mi
	kf = fq
	ex = mj
	kg = dh
	ey = mk
	kh = fr
	goto V
r:
	if dn < bC {
		goto ad
	}
	fA = dn
ae:
	mm = base.I32_div_s(fA+63, int32(64))
	if bC < dp {
		goto af
	}
	fB = dp
ag:
	mn = base.I32_div_s(fB-63, int32(64))
	if do < bD {
		goto ah
	}
	fC = do
ai:
	mo = base.I32_div_s(fC+63, int32(64))
	if bD < dm {
		goto aj
	}
	fD = dm
ak:
	mp = base.I32_div_s(fD-63, int32(64))
	fE = mn
	fF = mm
	fG = mo
	fH = mp
	goto Y
s:
	if D < dk {
		goto al
	}
	fw = dk
am:
	if E < dl {
		goto an
	}
	fx = dl
ao:
	if dj < D {
		goto ap
	}
	fy = dj
aq:
	if di < E {
		goto ar
	}
	fz = di
as:
	dm = fx
	dn = fy
	do = fz
	dp = fw
	goto r
X:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if B < bF {
		goto at
	}
	fs = bF
au:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if C < bG {
		goto av
	}
	ft = bG
aw:
	if bF < B {
		goto ax
	}
	fu = bF
ay:
	if bG < C {
		goto az
	}
	fv = bG
aA:
	di = fv
	dj = fu
	dk = fs
	dl = ft
	goto s
at:
	fs = B
	goto au
av:
	ft = C
	goto aw
ax:
	fu = B
	goto ay
az:
	fv = C
	goto aA
al:
	fw = D
	goto am
an:
	fx = E
	goto ao
ap:
	fy = D
	goto aq
ar:
	fz = E
	goto as
ad:
	fA = bC
	goto ae
af:
	fB = bC
	goto ag
ah:
	fC = bD
	goto ai
aj:
	fD = bD
	goto ak
aB:
	ac = 6
	y = c
	ad = fp
	ae = dg
	goto c
ab:
	if fq != 0 {
		goto aC
	}
	fM = df + (v ^ -1)
aD:
	ar = v<<6 | 32
	fN = ar << 10
	F = fL
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(F|v < 0)|base.B2i32(de <= F)|base.B2i32(df <= v) != 0 {
		goto d
	}
	G = F<<6 | 32
	mq = *(*int32)(unsafe.Add(a, uint32(e)+32))
	switch mq - 1 {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2:
		goto aH
	default:
		goto aB
	}
aC:
	fM = v
	goto aD
d:
	ka = F + 1
	if ka < fK {
		F = ka
		goto aE
	}
	goto ac
f:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	if fo < w {
		goto d
	}
	if fr != 0 {
		goto aI
	}
	eo = cz
aJ:
	k = dg + fM*de*12 + F*12
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if nc != 0 {
		goto aK
	}
aL:
	j9 = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+9)) = uint16(j9)
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(eo)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*uint8)(unsafe.Add(a, uint32(k)+11)) = uint8(j9)
	goto d
aH:
	iw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ix = 1
	iy = iw + (cf - d0<<(uint(ix)%32))
	iz = 6
	iA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	iB = iA + (cg - d1<<(uint(ix)%32))
	U = 3
	d2 = (d0 - cf) * U
	d3 = (d1 - cg) * U
	eN = base.I64_extend_i32_s(iy * U)
	mV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cQ = base.I64_extend_i32_s(mV + ((d0-iw)*U - cf))
	eO = base.I64_extend_i32_s(iB * U)
	mW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = base.I64_extend_i32_s(mW + ((d1-iA)*U - cg))
	a7 = 0
	iC = a7
	iD = 2147483647
	iE = a7
	iF = a7
	iG = a7
	d4 = a7
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = iC
	V = d4 << 14
	d5 = iD
	d6 = 0
	iI = iE
	iJ = iF
	iK = iG
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = base.I64_extend_i32_u(V)
	lk = bA * base.I64_extend_i32_s(d2)
	af = 63
	r = 32768
	s = 16
	eP = int64(uint64(bA*bA+r) >> (uint(s) % 64))
	ll = 4294967295
	eQ = eP & ll
	lm = eQ * eN
	ln = int64(uint64(bA*eQ+r)>>(uint(s)%64)) & ll
	lo = ln * cQ
	iL = cf + base.I32_wrap_i64(int64(uint64(lk+lk>>(uint(af)%64)+r)>>(uint(s)%64))) + base.I32_wrap_i64(int64(uint64(lm+lm>>(uint(af)%64)+r)>>(uint(s)%64))) + base.I32_wrap_i64(int64(uint64(lo+lo>>(uint(af)%64)+r)>>(uint(s)%64)))
	iM = 10
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = (iL - ar) << (uint(iM) % 32)
	lp = cR * ln
	lq = eO * eQ
	lr = bA * base.I64_extend_i32_s(d3)
	iN = base.I32_wrap_i64(int64(uint64(lp+lp>>(uint(af)%64)+r)>>(uint(s)%64))) + (base.I32_wrap_i64(int64(uint64(lq+lq>>(uint(af)%64)+r)>>(uint(s)%64))) + (cg + base.I32_wrap_i64(int64(uint64(lr+lr>>(uint(af)%64)+r)>>(uint(s)%64)))))
	*(*int32)(unsafe.Add(a, uint32(c))) = (iN - G) << (uint(iM) % 32)
	if c == 0 {
		goto aO
	}
	ls = *(*int64)(unsafe.Add(a, uint32(c)))
	lt = int64(uint64(ls) >> 32)
	W = base.I32_wrap_i64(lt)
	a8 = base.I32_wrap_i64(ls)
	if a8 == 0 {
		goto aP
	}
	iP = a8 >> 31
	iQ = a8 ^ iP - iP
	if lt == 0 {
		goto aQ
	}
	iR = W >> 31
	d7 = iQ | (W ^ iR - iR)
	ch = base.I32_clz(d7)
	d8 = ch - 2
	if uint32(d7) <= 1073741823 {
		goto aR
	}
	iS = 2 - ch
	j = W >> (uint(iS) % 32)
	a9 = a8 >> (uint(iS) % 32)
aS:
	iT = 0
	iU = iT - j
	q = iT - a9
	if a9 < j {
		goto aT
	}
	mY = base.B2i32(j < q)
	if j < q {
		goto aU
	}
	iX = j
aV:
	if j < q {
		goto aW
	}
	iY = a9
aX:
	iZ = iX
	i0 = iY
aY:
	i1 = 1
	ba = i1
	d9 = i0
	X = iZ
	bb = i1
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = 0
	i2 = (ba + d9) >> (uint(bb) % 32)
	mZ = base.B2i32(ci < X)
	if ci < X {
		goto a0
	}
	i3 = i2
a1:
	bc = X + i3
	i4 = 0
	i5 = (ba + X) >> (uint(bb) % 32)
	if ci < X {
		goto a2
	}
	i6 = i4 - i5
a3:
	i7 = d9 + i6
	i8 = 1
	i9 = ba << (uint(i8) % 32)
	ja = bb + i8
	jb = (i7 + i9) >> (uint(ja) % 32)
	m0 = base.B2i32(0 < bc)
	if 0 < bc {
		goto a4
	}
	jc = jb
a5:
	jd = (bc + i9) >> (uint(ja) % 32)
	if 0 < bc {
		goto a6
	}
	je = 0 - jd
a7:
	cj = i7 + je
	jf = 2
	jg = bb + jf
	if jg != 23 {
		ba = ba << (uint(jf) % 32)
		d9 = cj
		X = bc + jc
		bb = jg
		goto aZ
	}
	jh = 0
	ji = cj >> 31
	jj = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cj^ji-ji)*3688454934+1073741824) >> 32))
	if cj < jh {
		goto a8
	}
	ea = jj
a9:
	if uint32(d7) <= 536870911 {
		goto ba
	}
	jk = ea << (uint(2-ch) % 32)
bb:
	bd = jk
g:
	if bd < d5 {
		goto bc
	}
	be = iH
	ck = d5
	cl = iI
	cm = iJ
	cn = iK
bd:
	m1 = *(*int32)(unsafe.Add(a, uint32(c)))
	jm = 1024
	eb = base.I32_div_s(m1, jm)
	*(*int32)(unsafe.Add(a, uint32(c))) = eb
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = base.I32_div_s(m2, jm)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ec
	lu = eP * 3 & 4294967295
	lv = lu * cQ
	ag = 63
	ah = 32768
	ai = 16
	lw = base.I64_extend_i32_u(V << 1)
	lx = lw * eN
	ed = base.I32_wrap_i64(int64(uint64(lv+lv>>(uint(ag)%64)+ah)>>(uint(ai)%64))) + (d2 + base.I32_wrap_i64(int64(uint64(lx+lx>>(uint(ag)%64)+ah)>>(uint(ai)%64))))
	co = 64
	m3 = base.I32_div_s(ec*ed, co)
	ly = lu * cR
	lz = lw * eO
	ee = base.I32_wrap_i64(int64(uint64(ly+ly>>(uint(ag)%64)+ah)>>(uint(ai)%64))) + (d3 + base.I32_wrap_i64(int64(uint64(lz+lz>>(uint(ag)%64)+ah)>>(uint(ai)%64))))
	m4 = base.I32_div_s(eb*ee, co)
	ef = m3 + m4
	eg = 6
	lA = base.I64_extend_i32_u(V * eg)
	lB = lA * cR
	m5 = base.I32_div_s(eb*(iB*iz+base.I32_wrap_i64(int64(uint64(lB+lB>>(uint(ag)%64)+ah)>>(uint(ai)%64)))), co)
	lC = cQ * lA
	m6 = base.I32_div_s(ec*(iy*iz+base.I32_wrap_i64(int64(uint64(lC+lC>>(uint(ag)%64)+ah)>>(uint(ai)%64)))), co)
	eh = int32(uint32(ee*ee)>>(uint(eg)%32)) + int32(uint32(ed*ed)>>(uint(eg)%32)) + m5 + m6
	ei = 0
	lD = base.I64_extend_i32_s(eh)
	m7 = base.B2i32(eh < ei)
	if eh < ei {
		goto be
	}
	cS = lD
bf:
	if cS == 0 {
		goto bg
	}
	lE = base.I64_extend_i32_s(ef)
	if ef < 0 {
		goto bh
	}
	lF = lE
bi:
	nA = base.I64_div_u_s(lF<<16+int64(uint64(cS)>>1), cS)
	ej = base.I32_wrap_i64(nA)
bj:
	if base.B2i32(ef < 0)^m7 != 0 {
		goto bk
	}
	jn = ej
bl:
	jo = V - jn
	if uint32(jo) <= 65536 {
		goto bm
	}
bn:
	jp = d4 + 1
	if jp != 5 {
		iC = be
		iD = ck
		iE = cl
		iF = cm
		iG = cn
		d4 = jp
		goto aM
	}
	lG = base.I64_extend_i32_u(be << 1)
	lH = lG * eO
	aj = 63
	ak = 32768
	al = 16
	lI = base.I64_extend_i32_s(cm * 3)
	lJ = cR * lI
	jq = base.I32_wrap_i64(int64(uint64(lH+lH>>(uint(aj)%64)+ak)>>(uint(al)%64))) + (d3 + base.I32_wrap_i64(int64(uint64(lJ+lJ>>(uint(aj)%64)+ak)>>(uint(al)%64))))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jq
	lK = lG * eN
	lL = cQ * lI
	jr = base.I32_wrap_i64(int64(uint64(lK+lK>>(uint(aj)%64)+ak)>>(uint(al)%64))) + (d2 + base.I32_wrap_i64(int64(uint64(lL+lL>>(uint(aj)%64)+ak)>>(uint(al)%64))))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jr
	js = cn - G<<10
	lM = base.I64_extend_i32_s(jr) * base.I64_extend_i32_s(js)
	jt = cl - fN
	lN = base.I64_extend_i32_s(jq) * base.I64_extend_i32_s(jt)
	if be&-65537 == 0 {
		goto bo
	}
	jY = 65536
bp:
	if base.I32_wrap_i64(int64(uint64(lM+lM>>(uint(aj)%64)+ak)>>(uint(al)%64))) < base.I32_wrap_i64(int64(uint64(lN+lN>>(uint(aj)%64)+ak)>>(uint(al)%64))) {
		goto bq
	}
	jZ = -1
br:
	ab = jY
	w = ck
	cz = jZ
	goto f
aG:
	mE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	O = 1
	g0 = mE + (dF - gZ<<(uint(O)%32))
	mF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(e)))
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g2 = mF + (dG - g1<<(uint(O)%32))
	g3 = gZ - dF
	g4 = g3 << (uint(O) % 32)
	g5 = g1 - dG
	g6 = g5 << (uint(O) % 32)
	eL = base.I64_extend_i32_s(g0)
	eM = base.I64_extend_i32_s(g2)
	bX = 0
	g7 = bX
	g8 = 2147483647
	g9 = bX
	dH = bX
	ha = bX
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = g7
	aL = dH << 14
	dI = g8
	dJ = 0
	hc = g9
	hd = ha
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = base.I64_extend_i32_u(aL)
	kU = cK * base.I64_extend_i32_s(g4)
	cL = 63
	by = 32768
	bz = 16
	kV = int64(uint64(cK*cK+by)>>(uint(bz)%64)) & 4294967295
	kW = kV * eL
	he = dF + base.I32_wrap_i64(int64(uint64(kU+kU>>(uint(cL)%64)+by)>>(uint(bz)%64))) + base.I32_wrap_i64(int64(uint64(kW+kW>>(uint(cL)%64)+by)>>(uint(bz)%64)))
	hf = 10
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = (he - ar) << (uint(hf) % 32)
	kX = eM * kV
	kY = cK * base.I64_extend_i32_s(g6)
	hg = base.I32_wrap_i64(int64(uint64(kX+kX>>(uint(cL)%64)+by)>>(uint(bz)%64))) + (dG + base.I32_wrap_i64(int64(uint64(kY+kY>>(uint(cL)%64)+by)>>(uint(bz)%64))))
	*(*int32)(unsafe.Add(a, uint32(c))) = (hg - G) << (uint(hf) % 32)
	if c == 0 {
		goto bu
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(c)))
	k0 = int64(uint64(kZ) >> 32)
	P = base.I32_wrap_i64(k0)
	aM = base.I32_wrap_i64(kZ)
	if aM == 0 {
		goto bv
	}
	hi = aM >> 31
	hj = aM ^ hi - hi
	if k0 == 0 {
		goto bw
	}
	hk = P >> 31
	dK = hj | (P ^ hk - hk)
	bY = base.I32_clz(dK)
	dL = bY - 2
	if uint32(dK) <= 1073741823 {
		goto bx
	}
	hl = 2 - bY
	i = P >> (uint(hl) % 32)
	aN = aM >> (uint(hl) % 32)
by:
	hm = 0
	hn = hm - i
	p = hm - aN
	if aN < i {
		goto bz
	}
	mH = base.B2i32(i < p)
	if i < p {
		goto bA
	}
	hq = i
bB:
	if i < p {
		goto bC
	}
	hr = aN
bD:
	hs = hq
	ht = hr
bE:
	hu = 1
	aO = hu
	dM = ht
	Q = hs
	aP = hu
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = 0
	hv = (aO + dM) >> (uint(aP) % 32)
	mI = base.B2i32(bZ < Q)
	if bZ < Q {
		goto bG
	}
	hw = hv
bH:
	aQ = Q + hw
	hx = 0
	hy = (aO + Q) >> (uint(aP) % 32)
	if bZ < Q {
		goto bI
	}
	hz = hx - hy
bJ:
	hA = dM + hz
	hB = 1
	hC = aO << (uint(hB) % 32)
	hD = aP + hB
	hE = (hA + hC) >> (uint(hD) % 32)
	mJ = base.B2i32(0 < aQ)
	if 0 < aQ {
		goto bK
	}
	hF = hE
bL:
	hG = (aQ + hC) >> (uint(hD) % 32)
	if 0 < aQ {
		goto bM
	}
	hH = 0 - hG
bN:
	b0 = hA + hH
	hI = 2
	hJ = aP + hI
	if hJ != 23 {
		aO = aO << (uint(hI) % 32)
		dM = b0
		Q = aQ + hF
		aP = hJ
		goto bF
	}
	hK = 0
	hL = b0 >> 31
	hM = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(b0^hL-hL)*3688454934+1073741824) >> 32))
	if b0 < hK {
		goto bO
	}
	dN = hM
bP:
	if uint32(dK) <= 536870911 {
		goto bQ
	}
	hN = dN << (uint(2-bY) % 32)
bR:
	aR = hN
h:
	if aR < dI {
		goto bS
	}
	aS = hb
	b1 = dI
	b2 = hc
	b3 = hd
bT:
	mK = *(*int32)(unsafe.Add(a, uint32(c)))
	hP = 1024
	dO = base.I32_div_s(mK, hP)
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	mL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = base.I32_div_s(mL, hP)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dP
	k1 = base.I64_extend_i32_u(aL << 1)
	k2 = k1 * eL
	k3 = 63
	k4 = 32768
	k5 = 16
	dQ = g4 + base.I32_wrap_i64(int64(uint64(k2+k2>>(uint(k3)%64)+k4)>>(uint(k5)%64)))
	b4 = 64
	mM = base.I32_div_s(dP*dQ, b4)
	k6 = k1 * eM
	dR = g6 + base.I32_wrap_i64(int64(uint64(k6+k6>>(uint(k3)%64)+k4)>>(uint(k5)%64)))
	mN = base.I32_div_s(dO*dR, b4)
	dS = mM + mN
	hQ = 6
	mO = base.I32_div_s(dO*(g2<<(uint(O)%32)), b4)
	mP = base.I32_div_s(dP*(g0<<(uint(O)%32)), b4)
	dT = int32(uint32(dR*dR)>>(uint(hQ)%32)) + int32(uint32(dQ*dQ)>>(uint(hQ)%32)) + mO + mP
	dU = 0
	k7 = base.I64_extend_i32_s(dT)
	mQ = base.B2i32(dT < dU)
	if dT < dU {
		goto bU
	}
	cM = k7
bV:
	if cM == 0 {
		goto bW
	}
	k8 = base.I64_extend_i32_s(dS)
	if dS < 0 {
		goto bX
	}
	k9 = k8
bY:
	nv = base.I64_div_u_s(k9<<16+int64(uint64(cM)>>1), cM)
	dV = base.I32_wrap_i64(nv)
bZ:
	if base.B2i32(dS < 0)^mQ != 0 {
		goto b0
	}
	hR = dV
b1:
	hS = aL - hR
	if uint32(hS) <= 65536 {
		goto b2
	}
b3:
	hT = dH + 1
	if hT != 5 {
		g7 = aS
		g8 = b1
		g9 = b2
		dH = hT
		ha = b3
		goto bs
	}
	la = base.I64_extend_i32_s(aS)
	lb = eM * la
	cN = 63
	cO = 32768
	cP = 16
	hU = 1
	hV = (g5 + base.I32_wrap_i64(int64(uint64(lb+lb>>(uint(cN)%64)+cO)>>(uint(cP)%64)))) << (uint(hU) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hV
	lc = eL * la
	hW = (g3 + base.I32_wrap_i64(int64(uint64(lc+lc>>(uint(cN)%64)+cO)>>(uint(cP)%64)))) << (uint(hU) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hW
	hX = b3 - G<<10
	ld = base.I64_extend_i32_s(hW) * base.I64_extend_i32_s(hX)
	hY = b2 - fN
	le = base.I64_extend_i32_s(hV) * base.I64_extend_i32_s(hY)
	if aS&-65537 == 0 {
		goto b4
	}
	iu = 65536
b5:
	if base.I32_wrap_i64(int64(uint64(ld+ld>>(uint(cN)%64)+cO)>>(uint(cP)%64))) < base.I32_wrap_i64(int64(uint64(le+le>>(uint(cN)%64)+cO)>>(uint(cP)%64))) {
		goto b6
	}
	iv = -1
b7:
	ab = iu
	w = b1
	cz = iv
	goto f
aF:
	mr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	H = mr - dq
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	ms = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = ms - dr
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	fO = 65536
	fP = 64
	mt = base.I32_div_s(I*(ar-dr), fP)
	mu = base.I32_div_s(H*(G-dq), fP)
	ds = mt + mu
	fQ = 6
	dt = int32(uint32(I*I)>>(uint(fQ)%32)) + int32(uint32(H*H)>>(uint(fQ)%32))
	du = 0
	kF = base.I64_extend_i32_s(dt)
	mv = base.B2i32(dt < du)
	if dt < du {
		goto b8
	}
	cG = kF
b9:
	if cG == 0 {
		goto ca
	}
	kG = base.I64_extend_i32_s(ds)
	if ds < 0 {
		goto cb
	}
	kH = kG
cc:
	nq = base.I64_div_u_s(kH<<16+int64(uint64(cG)>>1), cG)
	dv = base.I32_wrap_i64(nq)
cd:
	if base.B2i32(ds < 0)^mv != 0 {
		goto ce
	}
	bH = dv
cf:
	fR = 0
	if fR < bH {
		goto cg
	}
	dw = fR
ch:
	if 65536 <= dw {
		goto ci
	}
	fS = dw
cj:
	kI = base.I64_extend_i32_u(fS)
	bI = 10
	kJ = kI * base.I64_extend_i32_s(I<<(uint(bI)%32))
	cH = 63
	cI = 32768
	cJ = 16
	fT = base.I32_wrap_i64(int64(uint64(kJ+kJ>>(uint(cH)%64)+cI)>>(uint(cJ)%64))) + (dr-ar)<<(uint(bI)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fT
	kK = kI * base.I64_extend_i32_s(H<<(uint(bI)%32))
	fU = base.I32_wrap_i64(int64(uint64(kK+kK>>(uint(cH)%64)+cI)>>(uint(cJ)%64))) + (dq-G)<<(uint(bI)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fU
	kL = base.I64_extend_i32_s(fU) * base.I64_extend_i32_s(I)
	kM = base.I64_extend_i32_s(fT) * base.I64_extend_i32_s(H)
	n = c + 48
	if n == 0 {
		goto ck
	}
	kN = *(*int64)(unsafe.Add(a, uint32(n)))
	kO = int64(uint64(kN) >> 32)
	J = base.I32_wrap_i64(kO)
	as = base.I32_wrap_i64(kN)
	if as == 0 {
		goto cl
	}
	fW = as >> 31
	fX = as ^ fW - fW
	if kO == 0 {
		goto cm
	}
	fY = J >> 31
	dx = fX | (J ^ fY - fY)
	bJ = base.I32_clz(dx)
	dy = bJ - 2
	if uint32(dx) <= 1073741823 {
		goto cn
	}
	fZ = 2 - bJ
	h = J >> (uint(fZ) % 32)
	at = as >> (uint(fZ) % 32)
co:
	f0 = 0
	f1 = f0 - h
	o = f0 - at
	if at < h {
		goto cp
	}
	mx = base.B2i32(h < o)
	if h < o {
		goto cq
	}
	f4 = h
cr:
	if h < o {
		goto cs
	}
	f5 = at
ct:
	f6 = f4
	f7 = f5
cu:
	f8 = 1
	au = f8
	dz = f7
	K = f6
	av = f8
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = 0
	f9 = (au + dz) >> (uint(av) % 32)
	my = base.B2i32(bK < K)
	if bK < K {
		goto cw
	}
	ga = f9
cx:
	aw = K + ga
	gb = 0
	gc = (au + K) >> (uint(av) % 32)
	if bK < K {
		goto cy
	}
	gd = gb - gc
cz:
	ge = dz + gd
	gf = 1
	gg = au << (uint(gf) % 32)
	gh = av + gf
	gi = (ge + gg) >> (uint(gh) % 32)
	mz = base.B2i32(0 < aw)
	if 0 < aw {
		goto cA
	}
	gj = gi
cB:
	gk = (aw + gg) >> (uint(gh) % 32)
	if 0 < aw {
		goto cC
	}
	gl = 0 - gk
cD:
	bL = ge + gl
	gm = 2
	gn = av + gm
	if gn != 23 {
		au = au << (uint(gm) % 32)
		dz = bL
		K = aw + gj
		av = gn
		goto cv
	}
	gp = 0
	gq = bL >> 31
	gr = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bL^gq-gq)*3688454934+1073741824) >> 32))
	if bL < gp {
		goto cE
	}
	dA = gr
cF:
	if uint32(dx) <= 536870911 {
		goto cG
	}
	gs = dA << (uint(2-bJ) % 32)
cH:
	bM = gs
i:
	if 65535 <= uint32(bH-1) {
		goto cI
	}
	gX = fO
cJ:
	if base.I32_wrap_i64(int64(uint64(kL+kL>>(uint(cH)%64)+cI)>>(uint(cJ)%64))) < base.I32_wrap_i64(int64(uint64(kM+kM>>(uint(cH)%64)+cI)>>(uint(cJ)%64))) {
		goto cK
	}
	gY = -1
cL:
	ab = gX
	w = bM
	cz = gY
	goto f
b8:
	cG = 0 - kF
	goto b9
ca:
	dv = 2147483647
	goto cd
cb:
	kH = 0 - kG
	goto cc
ce:
	bH = du - dv
	goto cf
cg:
	dw = bH
	goto ch
ci:
	fS = fO
	goto cj
ck:
	bM = 0
	goto i
cl:
	fV = J >> 31
	bM = J ^ fV - fV
	goto i
cm:
	gs = fX
	goto cH
cn:
	h = J << (uint(dy) % 32)
	at = as << (uint(dy) % 32)
	goto co
cp:
	mw = base.B2i32(o < h)
	if o < h {
		goto cM
	}
	f2 = f1
cN:
	if o < h {
		goto cO
	}
	f3 = o
cP:
	f6 = f2
	f7 = f3
	goto cu
cM:
	f2 = o
	goto cN
cO:
	f3 = h
	goto cP
cq:
	f4 = at
	goto cr
cs:
	f5 = f1
	goto ct
cw:
	ga = bK - f9
	goto cx
cy:
	gd = gc
	goto cz
cA:
	gj = gb - gi
	goto cB
cC:
	gl = gk
	goto cD
cE:
	dA = gp - gr
	goto cF
cG:
	bM = int32(int64(dA)+int64(int32(1)<<(uint(bJ-3)%32))) >> (uint(dy) % 32)
	goto i
cI:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gt = L >> 31
	ax = L ^ gt - gt
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		goto cQ
	}
	gv = ay >> 31
	az = ay ^ gv - gv
	if L == 0 {
		goto cR
	}
	gx = 1
	if uint32(ax) < uint32(az) {
		goto cS
	}
	bN = ax + int32(uint32(az)>>(uint(gx)%32))
cT:
	gy = base.I32_clz(bN)
	if uint32(bN) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(gy)%32))) {
		goto cU
	}
	gz = -16
cV:
	aA = gz + gy
	if 0 < aA {
		goto cW
	}
	dB = 0 - aA
	gC = int32(uint32(bN) >> (uint(dB) % 32))
	bQ = int32(uint32(ax) >> (uint(dB) % 32))
	bR = int32(uint32(az) >> (uint(dB) % 32))
cX:
	aB = 65536 - gC
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = 16
	aC = aB*bR>>(uint(dC)%32) + bR
	aD = aB*bQ>>(uint(dC)%32) + bQ
	mA = base.I32_div_s(aC*aC+aD*aD, int32(-512))
	gD = mA * ((aB + 65536) >> 8)
	if 65535 < gD {
		aB = int32(uint32(gD)>>(uint(dC)%32)) + aB
		goto cY
	}
	gE = 0
	if L < gE {
		goto cZ
	}
	gF = aD
c0:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gF
	gG = 0
	if ay < gG {
		goto c1
	}
	gH = aC
c2:
	*(*int32)(unsafe.Add(a, uint32(c))) = gH
	mB = base.I32_div_s(bR*aC+bQ*aD, int32(65536))
	if !(0 < aA) {
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gI = N >> 31
	aE = N ^ gI - gI
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if aF == 0 {
		goto c3
	}
	gK = aF >> 31
	aG = aF ^ gK - gK
	if N == 0 {
		goto c4
	}
	gM = 1
	if uint32(aE) < uint32(aG) {
		goto c5
	}
	bS = aE + int32(uint32(aG)>>(uint(gM)%32))
c6:
	gN = base.I32_clz(bS)
	if uint32(bS) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(gN)%32))) {
		goto c7
	}
	gO = -16
c8:
	aH = gO + gN
	if 0 < aH {
		goto c9
	}
	dD = 0 - aH
	gR = int32(uint32(bS) >> (uint(dD) % 32))
	bV = int32(uint32(aE) >> (uint(dD) % 32))
	bW = int32(uint32(aG) >> (uint(dD) % 32))
da:
	aI = 65536 - gR
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = 16
	aJ = aI*bW>>(uint(dE)%32) + bW
	aK = aI*bV>>(uint(dE)%32) + bV
	mC = base.I32_div_s(aJ*aJ+aK*aK, int32(-512))
	gS = mC * ((aI + 65536) >> 8)
	if 65535 < gS {
		aI = int32(uint32(gS)>>(uint(dE)%32)) + aI
		goto db
	}
	gT = 0
	if N < gT {
		goto dc
	}
	gU = aK
dd:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = gU
	gV = 0
	if aF < gV {
		goto de
	}
	gW = aJ
df:
	*(*int32)(unsafe.Add(a, uint32(n))) = gW
	mD = base.I32_div_s(bW*aJ+bV*aK, int32(65536))
	if !(0 < aH) {
	}
k:
	nr = int64(*(*int32)(unsafe.Add(a, uint32(c)+52)))
	ns = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	kP = nr * ns
	kQ = 63
	kR = 32768
	kS = 16
	nt = int64(*(*int32)(unsafe.Add(a, uint32(c)+48)))
	nu = int64(*(*int32)(unsafe.Add(a, uint32(c)+4)))
	kT = nt * nu
	gX = base.I32_wrap_i64(int64(uint64(kP+kP>>(uint(kQ)%64)+kR)>>(uint(kS)%64))) - base.I32_wrap_i64(int64(uint64(kT+kT>>(uint(kQ)%64)+kR)>>(uint(kS)%64)))
	goto cJ
cQ:
	if L == 0 {
		goto j
	}
	if L < 0 {
		goto dg
	}
	gu = 65536
dh:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gu
	goto j
dg:
	gu = -65536
	goto dh
cR:
	if ay < 0 {
		goto di
	}
	gw = 65536
dj:
	*(*int32)(unsafe.Add(a, uint32(c))) = gw
	goto j
di:
	gw = -65536
	goto dj
cS:
	bN = int32(uint32(ax)>>(uint(gx)%32)) + az
	goto cT
cU:
	gz = -15
	goto cV
cW:
	bO = az << (uint(aA) % 32)
	bP = ax << (uint(aA) % 32)
	gA = 1
	if uint32(bP) < uint32(bO) {
		goto dk
	}
	gB = int32(int64(int32(uint32(bO)>>(uint(gA)%32))) + int64(bP))
dl:
	gC = gB
	bQ = bP
	bR = bO
	goto cX
dk:
	gB = int32(int64(bO) + int64(int32(uint32(bP)>>(uint(gA)%32))))
	goto dl
cZ:
	gF = gE - aD
	goto c0
c1:
	gH = gG - aC
	goto c2
c3:
	if N == 0 {
		goto k
	}
	if N < 0 {
		goto dm
	}
	gJ = 65536
dn:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = gJ
	goto k
dm:
	gJ = -65536
	goto dn
c4:
	if aF < 0 {
		goto do
	}
	gL = 65536
dp:
	*(*int32)(unsafe.Add(a, uint32(n))) = gL
	goto k
do:
	gL = -65536
	goto dp
c5:
	bS = int32(uint32(aE)>>(uint(gM)%32)) + aG
	goto c6
c7:
	gO = -15
	goto c8
c9:
	bT = aG << (uint(aH) % 32)
	bU = aE << (uint(aH) % 32)
	gP = 1
	if uint32(bU) < uint32(bT) {
		goto dq
	}
	gQ = int32(int64(int32(uint32(bT)>>(uint(gP)%32))) + int64(bU))
dr:
	gR = gQ
	bV = bU
	bW = bT
	goto da
dq:
	gQ = int32(int64(bT) + int64(int32(uint32(bU)>>(uint(gP)%32))))
	goto dr
dc:
	gU = gT - aK
	goto dd
de:
	gW = gV - aJ
	goto df
cK:
	gY = 1
	goto cL
bu:
	aR = 0
	goto h
bv:
	hh = P >> 31
	aR = P ^ hh - hh
	goto h
bw:
	hN = hj
	goto bR
bx:
	i = P << (uint(dL) % 32)
	aN = aM << (uint(dL) % 32)
	goto by
bz:
	mG = base.B2i32(p < i)
	if p < i {
		goto ds
	}
	ho = hn
dt:
	if p < i {
		goto du
	}
	hp = p
dv:
	hs = ho
	ht = hp
	goto bE
ds:
	ho = p
	goto dt
du:
	hp = i
	goto dv
bA:
	hq = aN
	goto bB
bC:
	hr = hn
	goto bD
bG:
	hw = bZ - hv
	goto bH
bI:
	hz = hy
	goto bJ
bK:
	hF = hx - hE
	goto bL
bM:
	hH = hG
	goto bN
bO:
	dN = hK - hM
	goto bP
bQ:
	aR = int32(int64(dN)+int64(int32(1)<<(uint(bY-3)%32))) >> (uint(dL) % 32)
	goto h
bS:
	hO = 10
	aS = aL
	b1 = aR
	b2 = he << (uint(hO) % 32)
	b3 = hg << (uint(hO) % 32)
	goto bT
bU:
	cM = 0 - k7
	goto bV
bW:
	dV = 2147483647
	goto bZ
bX:
	k9 = 0 - k8
	goto bY
b0:
	hR = dU - dV
	goto b1
b2:
	if uint32(dJ&65535) < 3 {
		hb = aS
		aL = hS
		dI = b1
		dJ = dJ + 1
		hc = b2
		hd = b3
		goto bt
	}
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hY
	*(*int32)(unsafe.Add(a, uint32(c))) = hX
	R = c + 48
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hZ = S >> 31
	aT = S ^ hZ - hZ
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if aU == 0 {
		goto dw
	}
	h1 = aU >> 31
	aV = aU ^ h1 - h1
	if S == 0 {
		goto dx
	}
	h3 = 1
	if uint32(aT) < uint32(aV) {
		goto dy
	}
	b5 = aT + int32(uint32(aV)>>(uint(h3)%32))
dz:
	h4 = base.I32_clz(b5)
	if uint32(b5) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(h4)%32))) {
		goto dA
	}
	h5 = -16
dB:
	aW = h5 + h4
	if 0 < aW {
		goto dC
	}
	dW = 0 - aW
	h8 = int32(uint32(b5) >> (uint(dW) % 32))
	b8 = int32(uint32(aT) >> (uint(dW) % 32))
	b9 = int32(uint32(aV) >> (uint(dW) % 32))
dD:
	aX = 65536 - h8
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = 16
	aY = aX*b9>>(uint(dX)%32) + b9
	aZ = aX*b8>>(uint(dX)%32) + b8
	mR = base.I32_div_s(aY*aY+aZ*aZ, int32(-512))
	h9 = mR * ((aX + 65536) >> 8)
	if 65535 < h9 {
		aX = int32(uint32(h9)>>(uint(dX)%32)) + aX
		goto dE
	}
	ia = 0
	if S < ia {
		goto dF
	}
	ib = aZ
dG:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ib
	ic = 0
	if aU < ic {
		goto dH
	}
	id = aY
dI:
	*(*int32)(unsafe.Add(a, uint32(R))) = id
	mS = base.I32_div_s(b9*aY+b8*aZ, int32(65536))
	if !(0 < aW) {
	}
l:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ie = T >> 31
	a0 = T ^ ie - ie
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1 == 0 {
		goto dJ
	}
	ih = a1 >> 31
	a2 = a1 ^ ih - ih
	if T == 0 {
		goto dK
	}
	ij = 1
	if uint32(a0) < uint32(a2) {
		goto dL
	}
	ca = a0 + int32(uint32(a2)>>(uint(ij)%32))
dM:
	ik = base.I32_clz(ca)
	if uint32(ca) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(ik)%32))) {
		goto dN
	}
	il = -16
dO:
	a3 = il + ik
	if 0 < a3 {
		goto dP
	}
	dY = 0 - a3
	io = int32(uint32(ca) >> (uint(dY) % 32))
	cd = int32(uint32(a0) >> (uint(dY) % 32))
	ce = int32(uint32(a2) >> (uint(dY) % 32))
dQ:
	a4 = 65536 - io
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = 16
	a5 = a4*ce>>(uint(dZ)%32) + ce
	a6 = a4*cd>>(uint(dZ)%32) + cd
	mT = base.I32_div_s(a5*a5+a6*a6, int32(-512))
	ip = mT * ((a4 + 65536) >> 8)
	if 65535 < ip {
		a4 = int32(uint32(ip)>>(uint(dZ)%32)) + a4
		goto dR
	}
	iq = 0
	if T < iq {
		goto dS
	}
	ir = a6
dT:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ir
	is = 0
	if a1 < is {
		goto dU
	}
	it = a5
dV:
	*(*int32)(unsafe.Add(a, uint32(c))) = it
	mU = base.I32_div_s(ce*a5+cd*a6, int32(65536))
	if !(0 < a3) {
	}
m:
	nw = int64(*(*int32)(unsafe.Add(a, uint32(c)+4)))
	nx = int64(*(*int32)(unsafe.Add(a, uint32(c)+48)))
	lf = nw * nx
	lg = 63
	lh = 32768
	li = 16
	ny = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	nz = int64(*(*int32)(unsafe.Add(a, uint32(c)+52)))
	lj = ny * nz
	iu = base.I32_wrap_i64(int64(uint64(lf+lf>>(uint(lg)%64)+lh)>>(uint(li)%64))) - base.I32_wrap_i64(int64(uint64(lj+lj>>(uint(lg)%64)+lh)>>(uint(li)%64)))
	goto b5
dw:
	if S == 0 {
		goto l
	}
	if S < 0 {
		goto dW
	}
	h0 = 65536
dX:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = h0
	goto l
dW:
	h0 = -65536
	goto dX
dx:
	if aU < 0 {
		goto dY
	}
	h2 = 65536
dZ:
	*(*int32)(unsafe.Add(a, uint32(R))) = h2
	goto l
dY:
	h2 = -65536
	goto dZ
dy:
	b5 = int32(uint32(aT)>>(uint(h3)%32)) + aV
	goto dz
dA:
	h5 = -15
	goto dB
dC:
	b6 = aV << (uint(aW) % 32)
	b7 = aT << (uint(aW) % 32)
	h6 = 1
	if uint32(b7) < uint32(b6) {
		goto d0
	}
	h7 = int32(int64(int32(uint32(b6)>>(uint(h6)%32))) + int64(b7))
d1:
	h8 = h7
	b8 = b7
	b9 = b6
	goto dD
d0:
	h7 = int32(int64(b6) + int64(int32(uint32(b7)>>(uint(h6)%32))))
	goto d1
dF:
	ib = ia - aZ
	goto dG
dH:
	id = ic - aY
	goto dI
dJ:
	if T == 0 {
		goto m
	}
	if T < 0 {
		goto d2
	}
	ig = 65536
d3:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ig
	goto m
d2:
	ig = -65536
	goto d3
dK:
	if a1 < 0 {
		goto d4
	}
	ii = 65536
d5:
	*(*int32)(unsafe.Add(a, uint32(c))) = ii
	goto m
d4:
	ii = -65536
	goto d5
dL:
	ca = int32(uint32(a0)>>(uint(ij)%32)) + a2
	goto dM
dN:
	il = -15
	goto dO
dP:
	cb = a2 << (uint(a3) % 32)
	cc = a0 << (uint(a3) % 32)
	im = 1
	if uint32(cc) < uint32(cb) {
		goto d6
	}
	in = int32(int64(int32(uint32(cb)>>(uint(im)%32))) + int64(cc))
d7:
	io = in
	cd = cc
	ce = cb
	goto dQ
d6:
	in = int32(int64(cb) + int64(int32(uint32(cc)>>(uint(im)%32))))
	goto d7
dS:
	ir = iq - a6
	goto dT
dU:
	it = is - a5
	goto dV
b6:
	iv = 1
	goto b7
aO:
	bd = 0
	goto g
aP:
	iO = W >> 31
	bd = W ^ iO - iO
	goto g
aQ:
	jk = iQ
	goto bb
aR:
	j = W << (uint(d8) % 32)
	a9 = a8 << (uint(d8) % 32)
	goto aS
aT:
	mX = base.B2i32(q < j)
	if q < j {
		goto d8
	}
	iV = iU
d9:
	if q < j {
		goto ea
	}
	iW = q
eb:
	iZ = iV
	i0 = iW
	goto aY
d8:
	iV = q
	goto d9
ea:
	iW = j
	goto eb
aU:
	iX = a9
	goto aV
aW:
	iY = iU
	goto aX
a0:
	i3 = ci - i2
	goto a1
a2:
	i6 = i5
	goto a3
a4:
	jc = i4 - jb
	goto a5
a6:
	je = jd
	goto a7
a8:
	ea = jh - jj
	goto a9
ba:
	bd = int32(int64(ea)+int64(int32(1)<<(uint(ch-3)%32))) >> (uint(d8) % 32)
	goto g
bc:
	jl = 10
	be = V
	ck = bd
	cl = iL << (uint(jl) % 32)
	cm = base.I32_wrap_i64(eP)
	cn = iN << (uint(jl) % 32)
	goto bd
be:
	cS = 0 - lD
	goto bf
bg:
	ej = 2147483647
	goto bj
bh:
	lF = 0 - lE
	goto bi
bk:
	jn = ei - ej
	goto bl
bm:
	if uint32(d6&65535) < 3 {
		iH = be
		V = jo
		d5 = ck
		d6 = d6 + 1
		iI = cl
		iJ = cm
		iK = cn
		goto aN
	}
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jt
	*(*int32)(unsafe.Add(a, uint32(c))) = js
	Y = c + 48
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ju = Z >> 31
	bf = Z ^ ju - ju
	bg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bg == 0 {
		goto ec
	}
	jw = bg >> 31
	bh = bg ^ jw - jw
	if Z == 0 {
		goto ed
	}
	jy = 1
	if uint32(bf) < uint32(bh) {
		goto ee
	}
	cp = bf + int32(uint32(bh)>>(uint(jy)%32))
ef:
	jz = base.I32_clz(cp)
	if uint32(cp) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(jz)%32))) {
		goto eg
	}
	jA = -16
eh:
	bi = jA + jz
	if 0 < bi {
		goto ei
	}
	ek = 0 - bi
	jD = int32(uint32(cp) >> (uint(ek) % 32))
	cs = int32(uint32(bf) >> (uint(ek) % 32))
	ct = int32(uint32(bh) >> (uint(ek) % 32))
ej:
	bj = 65536 - jD
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = 16
	bk = bj*ct>>(uint(el)%32) + ct
	bl = bj*cs>>(uint(el)%32) + cs
	m8 = base.I32_div_s(bk*bk+bl*bl, int32(-512))
	jE = m8 * ((bj + 65536) >> 8)
	if 65535 < jE {
		bj = int32(uint32(jE)>>(uint(el)%32)) + bj
		goto ek
	}
	jF = 0
	if Z < jF {
		goto el
	}
	jG = bl
em:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = jG
	jH = 0
	if bg < jH {
		goto en
	}
	jI = bk
eo:
	*(*int32)(unsafe.Add(a, uint32(Y))) = jI
	m9 = base.I32_div_s(ct*bk+cs*bl, int32(65536))
	if !(0 < bi) {
	}
n:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jJ = aa >> 31
	bm = aa ^ jJ - jJ
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if bn == 0 {
		goto ep
	}
	jL = bn >> 31
	bo = bn ^ jL - jL
	if aa == 0 {
		goto eq
	}
	jN = 1
	if uint32(bm) < uint32(bo) {
		goto er
	}
	cu = bm + int32(uint32(bo)>>(uint(jN)%32))
es:
	jO = base.I32_clz(cu)
	if uint32(cu) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(jO)%32))) {
		goto et
	}
	jP = -16
eu:
	bp = jP + jO
	if 0 < bp {
		goto ev
	}
	em = 0 - bp
	jS = int32(uint32(cu) >> (uint(em) % 32))
	cx = int32(uint32(bm) >> (uint(em) % 32))
	cy = int32(uint32(bo) >> (uint(em) % 32))
ew:
	bq = 65536 - jS
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = 16
	br = bq*cy>>(uint(en)%32) + cy
	bs = bq*cx>>(uint(en)%32) + cx
	na = base.I32_div_s(br*br+bs*bs, int32(-512))
	jT = na * ((bq + 65536) >> 8)
	if 65535 < jT {
		bq = int32(uint32(jT)>>(uint(en)%32)) + bq
		goto ex
	}
	jU = 0
	if aa < jU {
		goto ey
	}
	jV = bs
ez:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jV
	jW = 0
	if bn < jW {
		goto eA
	}
	jX = br
eB:
	*(*int32)(unsafe.Add(a, uint32(c))) = jX
	nb = base.I32_div_s(cy*br+cx*bs, int32(65536))
	if !(0 < bp) {
	}
o:
	nB = int64(*(*int32)(unsafe.Add(a, uint32(c)+4)))
	nC = int64(*(*int32)(unsafe.Add(a, uint32(c)+48)))
	lO = nB * nC
	lP = 63
	lQ = 32768
	lR = 16
	nD = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	nE = int64(*(*int32)(unsafe.Add(a, uint32(c)+52)))
	lS = nD * nE
	jY = base.I32_wrap_i64(int64(uint64(lO+lO>>(uint(lP)%64)+lQ)>>(uint(lR)%64))) - base.I32_wrap_i64(int64(uint64(lS+lS>>(uint(lP)%64)+lQ)>>(uint(lR)%64)))
	goto bp
ec:
	if Z == 0 {
		goto n
	}
	if Z < 0 {
		goto eC
	}
	jv = 65536
eD:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = jv
	goto n
eC:
	jv = -65536
	goto eD
ed:
	if bg < 0 {
		goto eE
	}
	jx = 65536
eF:
	*(*int32)(unsafe.Add(a, uint32(Y))) = jx
	goto n
eE:
	jx = -65536
	goto eF
ee:
	cp = int32(uint32(bf)>>(uint(jy)%32)) + bh
	goto ef
eg:
	jA = -15
	goto eh
ei:
	cq = bh << (uint(bi) % 32)
	cr = bf << (uint(bi) % 32)
	jB = 1
	if uint32(cr) < uint32(cq) {
		goto eG
	}
	jC = int32(int64(int32(uint32(cq)>>(uint(jB)%32))) + int64(cr))
eH:
	jD = jC
	cs = cr
	ct = cq
	goto ej
eG:
	jC = int32(int64(cq) + int64(int32(uint32(cr)>>(uint(jB)%32))))
	goto eH
el:
	jG = jF - bl
	goto em
en:
	jI = jH - bk
	goto eo
ep:
	if aa == 0 {
		goto o
	}
	if aa < 0 {
		goto eI
	}
	jK = 65536
eJ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jK
	goto o
eI:
	jK = -65536
	goto eJ
eq:
	if bn < 0 {
		goto eK
	}
	jM = 65536
eL:
	*(*int32)(unsafe.Add(a, uint32(c))) = jM
	goto o
eK:
	jM = -65536
	goto eL
er:
	cu = int32(uint32(bm)>>(uint(jN)%32)) + bo
	goto es
et:
	jP = -15
	goto eu
ev:
	cv = bo << (uint(bp) % 32)
	cw = bm << (uint(bp) % 32)
	jQ = 1
	if uint32(cw) < uint32(cv) {
		goto eM
	}
	jR = int32(int64(int32(uint32(cv)>>(uint(jQ)%32))) + int64(cw))
eN:
	jS = jR
	cx = cw
	cy = cv
	goto ew
eM:
	jR = int32(int64(cv) + int64(int32(uint32(cw)>>(uint(jQ)%32))))
	goto eN
ey:
	jV = jU - bs
	goto ez
eA:
	jX = jW - br
	goto eB
bq:
	jZ = 1
	goto br
aI:
	eo = 0 - cz
	goto aJ
aK:
	j0 = *(*int32)(unsafe.Add(a, uint32(k)))
	j1 = j0 - w
	j2 = j1 >> 31
	if uint32(j1^j2-j2) <= 32 {
		goto eO
	}
	if j0 <= w {
		goto d
	}
	goto aL
eO:
	j3 = 0
	*(*uint16)(unsafe.Add(a, uint32(dh))) = uint16(j3)
	*(*uint8)(unsafe.Add(a, uint32(dh)+2)) = uint8(j3)
	nF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = nF
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	nd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nd
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(eo)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	j5 = 31
	j6 = j4 >> (uint(j5) % 32)
	j7 = ab >> (uint(j5) % 32)
	if uint32(ab^j7-j7) < uint32(j4^j6-j6) {
		goto eP
	}
	ep = c
eQ:
	nG = *(*int64)(unsafe.Add(a, uint32(ep)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = nG
	j8 = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j8
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j8
	nH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k))) = nH
	goto d
eP:
	ep = c + 48
	goto eQ
y:
	kl = eC>>31 | 1
	goto z
B:
	bu = eD
	eF = eE
	kn = kl
	ko = bt
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(bu+8))))
	if kp != 0 {
		goto eS
	}
	eG = kn
	ks = x
eT:
	kt = base.I32_extend8_s(eG)
	if kk != 0 {
		goto eU
	}
	ku = kt
eV:
	cB = ks * ku
	*(*int32)(unsafe.Add(a, uint32(bu))) = cB
	cC = 0
	lT = base.I64_extend_i32_s(x)
	ne = base.B2i32(x < cC)
	if x < cC {
		goto eW
	}
	cT = lT
eX:
	if cT == 0 {
		goto eY
	}
	lU = base.I64_extend_i32_s(cB)
	if cB < 0 {
		goto eZ
	}
	lV = lU
e0:
	nI = base.I64_div_u_s(lV<<16+int64(uint64(cT)>>1), cT)
	eH = base.I32_wrap_i64(nI)
e1:
	if base.B2i32(cB < 0)^ne != 0 {
		goto e2
	}
	bv = eH
e3:
	kv = bv >> 31
	kw = bv ^ kv - kv
	kx = int32(uint32(kw) >> 9)
	if 65535 < uint32(kw) {
		goto e4
	}
	ky = kx
e5:
	if 0 < bv {
		goto e6
	}
	cD = kx
e7:
	if 128 <= uint32(cD) {
		goto e8
	}
	kz = cD
e9:
	if bv < 0 {
		goto fa
	}
	kA = cD
fb:
	nf = kA ^ 128
	*(*uint8)(unsafe.Add(a, uint32(eF))) = uint8(nf)
	kB = 1
	kC = ko - kB
	if kC != 0 {
		bu = bu + 12
		eF = eF + kB
		kn = eG
		ko = kC
		goto eR
	}
	goto C
eS:
	kq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if kq < x {
		goto fc
	}
	kr = x
fd:
	eG = kp
	ks = kr
	goto eT
fc:
	kr = kq
	goto fd
eU:
	ku = 0 - kt
	goto eV
eW:
	cT = 0 - lT
	goto eX
eY:
	eH = 2147483647
	goto e1
eZ:
	lV = 0 - lU
	goto e0
e2:
	bv = cC - eH
	goto e3
e4:
	ky = 127
	goto e5
e6:
	cD = ky
	goto e7
e8:
	kz = 128
	goto e9
fa:
	kA = cC - kz
	goto fb
}
func Fn14774(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, dp, d, h, dq, dr, ds, aw, dt, du, dv, dw, dx, dy, j, dz int32
	var dA, dB, c, dC, k, dD, dE, i, bp, dF, dG, ax, dH, dI, bq, dJ int32
	var dK, br, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, bs, dV, dW, bt int32
	var dX, dY, ay, bu, bv, dZ, d0, d1, d2, bw, bx, by, d3, d4, bz, bA int32
	var bB, d5, d6, d7, d8, bC, d9, ea, bD, eb, ec, ed, ee, ef, l, bE int32
	var bF, bG, eg, bH, eh, ei, az, ej, ek, bI, el, em, bJ, en, eo, aA int32
	var ep, bK, bL, bM, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, aB, bN, bO, eE, bP, bQ, bR, eF, eG, aC, aD, aE, bS, eH int32
	var eI, bT, bU, eJ, eK, eL, eM, eN, K, L, aF, eO, eP, bV, bW, bX int32
	var bY, eQ, eR, bZ, eS, b0, eT, eU, b1, aG, b2, q, eV, aH, eW, b3 int32
	var b4, eX, eY, eZ, e0, e1, e2, e3, g, e4, e5, f, n, b5, b6, aI int32
	var e6, aJ, b7, b8, e7, e8, e9, fa, fb, fc, b9, fd, fe, ff, fg, fh int32
	var fi, fj, ca, r, cb, fk, cc, N, fl, cd, ce, fm, fn, fo, fp, s int32
	var fq, O, cf, fr, fs, cg, ft, o, aK, fu, fv, fw, fx, fy, fz, ch int32
	var ci, cj, aL, fA, P, Q, R, fB, fC, ck, fD, fE, fF, fG, fH, fI int32
	var fJ, t, cl, fK, cm, S, fL, cn, co, fM, fN, cp, fO, fP, T, U int32
	var aM, fQ, V, cq, cr, cs, aN, fR, fS, aO, u, W, aP, fT, X, ct int32
	var cu, cv, aQ, fU, fV, aR, v, Y, aS, fW, Z, cw, cx, cy, aT, fX int32
	var fY, aU, w, x, aV, fZ, aa, cz, cA, cB, aW, f0, f1, aX, y, aY int32
	var f2, aZ, a0, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ab, ac int32
	var a1, ge, ad, cC, cD, cE, a2, gf, gg, a3, z, ae, a4, gh, af, cF int32
	var cG, cH, a5, gi, gj, a6, A, ag, a7, gk, ah, cI, cJ, cK, a8, gl int32
	var gm, a9, B, C, ba, gn, ai, cL, cM, cN, bb, gp, gq, bc, D, bd int32
	var gr, be, cO, cP, cQ, aj, ak, al, am, cR, gs, cS, bf, cT, E, gt int32
	var gu, cU, an, ao, cV, bg, cW, gv, gw, gx, gy, gz, cX, gA, gB, gC int32
	var gD, gE, gF, gG, gH, F, cY, gI, cZ, ap, gJ, c0, c1, gK, gL, bh int32
	var gM, gN, aq, gO, c2, gP, gQ, gR, bi, gS, bj, c3, c4, gT, gU, gV int32
	var gW, gX, gY, c5, gZ, g0, g1, g2, g3, g4, g5, g6, c6, G, c7, g7 int32
	var bk, H, g8, bl, g9, ha, hb, ar, hc, c8, hd, c9, he, hf, as, hg int32
	var da, hh, db, dc, hi, hj, hk, hl, bm, hm, bn, dd, de, hn, ho, hp int32
	var hq, hr, hs, df, ht, hu, hv, hw, hx, hy, hz, dg, I, dh, hA, di int32
	var at, hB, dj, dk, hC, hD, hE, hF, au, bo, dl, hG, hH, av, hI, dm int32
	var hJ, dn, e, hK, hL, hM, hN, J int32
	var do int64
	p = 0
	dp = m.G0
	d = dp - 48
	m.G0 = d
	m.StepsLeft = b - 1
	h = Fn5027(m, 1, 16)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if h == 0 {
		J = p
		goto h
	}
	m.StepsLeft = b - 1
	dr = Fn14538(m, h, l0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		goto e
	}
	aw = h + 4
	m.StepsLeft = b - 1
	dt = Fn14540(m, aw, l0)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	dv = Fn14538(m, h+8, l0)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	dx = Fn14538(m, h+10, l0)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == 0 {
		goto e
	}
	j = h + 12
	m.StepsLeft = b - 1
	dz = Fn14540(m, j, l0)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz == 0 {
		goto e
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if dB != 19778 {
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn5027(m, 1, 64)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	k = c + 4
	m.StepsLeft = b - 1
	dD = Fn14540(m, k, l0)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(k)))
	switch i - 12 {
	case 0:
		goto R
	case 1, 2, 3:
		goto b
	case 4:
		goto o
	default:
	}
	switch i - 52 {
	case 0, 4:
		goto i
	case 1, 2, 3:
		goto b
	default:
	}
	if i == 40 {
		goto i
	}
	if i == 64 {
		goto o
	}
	if i == 124 {
		goto i
	}
	if i != 108 {
		goto b
	}
i:
	bp = c + 8
	m.StepsLeft = b - 1
	dF = Fn14540(m, bp, l0)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF == 0 {
		goto b
	}
	ax = c + 12
	m.StepsLeft = b - 1
	dH = Fn14540(m, ax, l0)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH == 0 {
		goto b
	}
	bq = c + 18
	m.StepsLeft = b - 1
	dJ = Fn14538(m, bq, l0)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ == 0 {
		goto b
	}
	br = c + 20
	m.StepsLeft = b - 1
	dL = Fn14538(m, br, l0)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dN = Fn14540(m, c+24, l0)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dP = Fn14540(m, c+28, l0)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dR = Fn14540(m, c+32, l0)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dT = Fn14540(m, c+36, l0)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT == 0 {
		goto b
	}
	bs = c + 40
	m.StepsLeft = b - 1
	dV = Fn14540(m, bs, l0)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV == 0 {
		goto b
	}
	bt = c + 44
	m.StepsLeft = b - 1
	dX = Fn14540(m, bt, l0)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	bu = -2147483648
	if ay|bu == bu {
		goto b
	}
	if ay < 0 {
		goto S
	}
	bv = p
T:
	dZ = 2
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dZ)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bv)
	if uint32(i) < 41 {
		goto p
	}
	if uint32(i) < 52 {
		goto b
	}
	d0 = base.B2i32(55 < uint32(i))
	m.StepsLeft = b - 1
	d1 = Fn14775(m, l0, c, d0)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 != 0 {
		goto b
	}
	if 55 < uint32(i) {
		goto U
	}
	bw = -12
V:
	bx = bw + i - 39
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = bx - 1
	if by == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	d3 = Fn14536(m, d, l0)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 != 0 {
		bx = by
		goto W
	}
b:
	m.StepsLeft = b - 1
	Fn4966(m, h)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	J = p
h:
	m.G0 = d + 48
	m.StepsLeft = b
	return J
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn4966(m, h)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	J = p
	goto h
q:
	J = 0
	goto h
r:
	if g == 0 {
		goto X
	}
	f = 1
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	switch n - f {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2, 4, 5, 6:
		e = f
		goto c
	case 3:
		goto aa
	case 7:
		goto ab
	default:
	}
	b5 = 16
	b6 = n - b5
	if uint32(b5) < uint32(b6) {
		e = f
		goto c
	}
	if int32(1)<<(uint(b6)%32)&65793 != 0 {
		goto ac
	}
	e = f
c:
	m.StepsLeft = b - 1
	Fn4966(m, h)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	if e == 0 {
		J = g
		goto h
	}
	m.StepsLeft = b - 1
	Fn14457(m, g)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto q
ad:
	m.StepsLeft = b - 1
	e2 = Fn14455(m, b4, b3)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	g = e2
	goto r
j:
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	eH = *(*int32)(unsafe.Add(a, uint32(k)))
	if bS < eH+14 {
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if base.B2i32(aE != 1)|base.B2i32(eI|bS < 0) != 0 {
		goto b
	}
	bT = 1
	bU = aC&65535 - bT
	if base.B2i32(31 < uint32(bU))|base.B2i32(bT<<(uint(bU)%32)&-2139062133 == 0) != 0 {
		goto b
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if eJ != 0 {
		goto ae
	}
af:
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	eM = Fn14447(m, aD, eL)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if eM != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if K < 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if L < 0 {
		goto b
	}
	aF = 0
	if base.B2i32(K == aF)|base.B2i32(L == aF) == aF {
		goto ag
	}
ah:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if base.B2i32(6 < uint32(bV))|base.B2i32(int32(1)<<(uint(bV)%32)&73 == 0) != 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bY = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	m.StepsLeft = b - 1
	eQ = Fn14447(m, bX, bY)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if eQ != 0 {
		goto b
	}
	bZ = bX * bY
	if 2147483616 < bZ {
		goto b
	}
	eS = base.I32_div_s(bZ+31, int32(32))
	b0 = eS << 2
	m.StepsLeft = b - 1
	eT = Fn14447(m, b0, bW)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT != 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aG = b0 * bW
	if b1 != aG {
		goto ai
	}
	b2 = 0
aj:
	if b2 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(aw)))
	if q == 0 {
		goto k
	}
	if aG < 0 {
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = eV + aG
	if q < aH {
		goto ak
	}
al:
	if q <= aH {
		goto k
	}
	if 1048577 <= q-aH {
		goto b
	}
k:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eX = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if eX < 16 {
		goto ad
	}
	m.StepsLeft = b - 1
	eY = Fn14456(m, b4, b3)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	g = eY
	goto r
o:
	m.StepsLeft = b - 1
	eh = Fn14540(m, c+8, l0)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh == 0 {
		goto b
	}
	az = c + 12
	m.StepsLeft = b - 1
	ej = Fn14540(m, az, l0)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej == 0 {
		goto b
	}
	bI = c + 18
	m.StepsLeft = b - 1
	el = Fn14538(m, bI, l0)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el == 0 {
		goto b
	}
	bJ = c + 20
	m.StepsLeft = b - 1
	en = Fn14538(m, bJ, l0)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == 0 {
		goto b
	}
	aA = c + 24
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ep == 16 {
		goto am
	}
	m.StepsLeft = b - 1
	eq = Fn14540(m, aA, l0)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	es = Fn14540(m, c+28, l0)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	eu = Fn14540(m, c+32, l0)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ew = Fn14540(m, c+36, l0)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ey = Fn14540(m, c+40, l0)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	eA = Fn14540(m, c+44, l0)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	eC = Fn14542(m, d, 24, l0)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC == 0 {
		goto b
	}
an:
	aB = *(*int32)(unsafe.Add(a, uint32(az)))
	bN = -2147483648
	if aB|bN == bN {
		goto b
	}
	if aB < 0 {
		goto ao
	}
	bO = p
ap:
	eE = 2
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(eE)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bP <= 0 {
		goto b
	}
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(bI))))
	if bQ <= 0 {
		goto b
	}
	bR = int32(*(*int16)(unsafe.Add(a, uint32(bJ))))
	if bR <= 0 {
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eF < 0 {
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if eG < 0 {
		goto b
	}
	aC = bR
	aD = bP
	aE = bQ
	goto j
R:
	m.StepsLeft = b - 1
	d7 = Fn14538(m, c+8, l0)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 == 0 {
		goto b
	}
	bC = c + 12
	m.StepsLeft = b - 1
	d9 = Fn14538(m, bC, l0)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 == 0 {
		goto b
	}
	bD = c + 18
	m.StepsLeft = b - 1
	eb = Fn14538(m, bD, l0)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if eb == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ed = Fn14538(m, c+20, l0)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if ed == 0 {
		goto b
	}
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ef)
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	switch l - 4 {
	case 0, 4:
		goto s
	case 1, 2, 3:
		goto b
	default:
	}
	if base.B2i32(l == 1)|base.B2i32(l == 24) != 0 {
		goto s
	}
	if l != 16 {
		goto b
	}
s:
	bE = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bE)
	if uint32(l) < 9 {
		goto aq
	}
	bF = 0
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bG <= 0 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bC)))
	if eg <= 0 {
		goto b
	}
	bH = int32(*(*int16)(unsafe.Add(a, uint32(bD))))
	if bH <= 0 {
		goto b
	}
	aC = l
	aD = bG
	aE = bH
	goto j
S:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0 - ay
	bv = 1
	goto T
p:
	bz = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bz <= 0 {
		goto b
	}
	bA = int32(*(*int16)(unsafe.Add(a, uint32(bq))))
	if bA <= 0 {
		goto b
	}
	bB = int32(*(*int16)(unsafe.Add(a, uint32(br))))
	if bB <= 0 {
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if d5 < 0 {
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 0 <= d6 {
		aC = bB
		aD = bz
		aE = bA
		goto j
	}
	goto b
U:
	bw = -16
	goto V
aq:
	bF = bE << (uint(l) % 32)
	goto ar
am:
	do = 0
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = do
	*(*int64)(unsafe.Add(a, uint32(aA))) = do
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bK
	bL = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if bL < 9 {
		goto as
	}
	bM = bK
at:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bM
	goto an
as:
	bM = int32(1) << (uint(bL) % 32)
	goto at
ao:
	*(*int32)(unsafe.Add(a, uint32(az))) = 0 - aB
	bO = 1
	goto ap
ae:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(eK-1) < 2 {
		goto b
	}
	goto af
ag:
	eO = base.I32_div_u_s(K, L)
	if 1000 < uint32(eO) {
		goto b
	}
	eP = base.I32_div_u_s(L, K)
	if 1000 < uint32(eP) {
		goto b
	}
	goto ah
ai:
	b2 = b1
	goto aj
ak:
	eW = *(*int32)(unsafe.Add(a, uint32(k)))
	if q != eW+14 {
		goto b
	}
	goto al
X:
	m.StepsLeft = b - 1
	Fn4966(m, h)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto q
d:
	e = 1
	goto c
Z:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bm
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bm
	hm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hm != 0 {
		e = f
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bn == 0 {
		goto au
	}
	if 4 < uint32(bn) {
		e = f
		goto c
	}
	de = bn
av:
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	m.StepsLeft = b - 1
	ho = Fn14776(m, g, l0, de, base.B2i32(hn == 2))
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	if ho != 0 {
		e = f
		goto c
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = hq
	m.StepsLeft = b - 1
	hr = Fn14544(m, l0)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if hr != df {
		goto aw
	}
ax:
	hv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hw = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	m.StepsLeft = b - 1
	hx = Fn14777(m, hv, hw, d+44)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	if hx != 0 {
		e = f
		goto c
	}
	hz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dg = 0
	I = dg
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dh <= I {
		e = dg
		goto c
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if hA != 0 {
		goto az
	}
	di = dh + (I ^ -1)
aA:
	at = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hB <= at {
		goto aC
	}
	m.StepsLeft = b - 1
	hE = Fn14536(m, d+40, l0)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	if hE == 0 {
		goto d
	}
	au = 6
	bo = 0
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au < 0 {
		goto t
	}
	dl = bo>>1 + at
	hG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hG <= dl {
		goto t
	}
	hH = *(*int32)(unsafe.Add(a, uint32(d)+40))
	av = hH >> (uint(au) % 32) & 3
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	hI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if hI <= av {
		goto d
	}
	dm = g + 3088 + av<<2
	hJ = *(*int32)(unsafe.Add(a, uint32(dm)))
	if hJ != 0 {
		goto aE
	}
aF:
	m.StepsLeft = b - 1
	Fn14469(m, g, dl, di, av)
	a = m.M
	b = m.StepsLeft
	dn = 2
	au = au - dn
	bo = bo + dn
	goto aD
g:
	e = 0
	goto c
aa:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bi
	gS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch gS {
	case 0, 2:
		goto aG
	default:
		e = f
		goto c
	}
ab:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cR
	gs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 1 < uint32(gs) {
		e = f
		goto c
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bf == 0 {
		goto aH
	}
	if 1024 < uint32(bf) {
		e = f
		goto c
	}
	E = bf
aI:
	gt = *(*int32)(unsafe.Add(a, uint32(j)))
	gu = *(*int32)(unsafe.Add(a, uint32(k)))
	if cS == 2 {
		goto aJ
	}
	cU = 3
aK:
	an = base.I32_div_s(gt-gu-14, cU)
	if an <= 0 {
		e = f
		goto c
	}
	if uint32(E) < uint32(an) {
		goto aL
	}
	ao = an
aM:
	if base.B2i32(uint32(ao) < 257)&base.B2i32(uint32(E) <= uint32(an)) == 0 {
		goto aN
	}
	cW = E
aO:
	m.StepsLeft = b - 1
	gv = Fn14776(m, g, l0, cW, base.B2i32(cS == 2))
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if gv != 0 {
		e = f
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = gx
	m.StepsLeft = b - 1
	gy = Fn14544(m, l0)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if gy != cX {
		goto aP
	}
aQ:
	gC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gD = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	m.StepsLeft = b - 1
	gE = Fn14777(m, gC, gD, d+44)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if gE != 0 {
		e = f
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch gG {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
		e = f
		goto c
	}
ac:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n != 32 {
		goto aT
	}
	switch aK {
	case 0:
		ch = 65280
		ci = 16711680
		cj = 255
		goto u
	default:
		e = f
		goto c
	case 3:
		goto l
	case 6:
		goto m
	}
Y:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aI
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e6 != 0 {
		e = f
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aJ == 0 {
		goto aU
	}
	if 2 < uint32(aJ) {
		e = f
		goto c
	}
	b8 = aJ
aV:
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	m.StepsLeft = b - 1
	e8 = Fn14776(m, g, l0, b8, base.B2i32(e7 == 2))
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if e8 != 0 {
		e = f
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fa
	m.StepsLeft = b - 1
	fb = Fn14544(m, l0)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if fb != b9 {
		goto aW
	}
aX:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fg = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	m.StepsLeft = b - 1
	fh = Fn14777(m, ff, fg, d+44)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fh != 0 {
		e = f
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ca = 0
	r = ca
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cb <= r {
		e = ca
		goto c
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if fk != 0 {
		goto aZ
	}
	cc = cb + (r ^ -1)
a0:
	N = 0
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fl <= N {
		goto a2
	}
	m.StepsLeft = b - 1
	fo = Fn14536(m, d+40, l0)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if fo == 0 {
		goto d
	}
	s = 0
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 8 {
		goto v
	}
	fq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	O = int32(uint32(fq<<(uint(s)%32)&128) >> 7)
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	cf = N + s
	fr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fr <= cf {
		goto v
	}
	fs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fs <= O {
		goto d
	}
	cg = g + 3088 + O<<2
	ft = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ft != 0 {
		goto a4
	}
a5:
	m.StepsLeft = b - 1
	Fn14469(m, g, cf, cc, O)
	a = m.M
	b = m.StepsLeft
	s = s + 1
	goto a3
aU:
	b7 = 2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b7
	b8 = b7
	goto aV
aW:
	m.StepsLeft = b - 1
	fd = Fn14543(m, l0, b9)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if fd == 0 {
		e = f
		goto c
	}
	goto aX
aZ:
	cc = r
	goto a0
a6:
	r = r + 1
	goto aY
a2:
	cd = fj + 1
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = cd - 1
	if ce <= 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	fm = Fn14536(m, d, l0)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm != 0 {
		cd = ce
		goto a7
	}
	goto d
a8:
	N = N + 8
	goto a1
v:
	goto a8
a4:
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	goto a5
f:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	fA = base.B2i32(aL != 16)
	if base.B2i32(aL != 32)&fA != 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if P == 0 {
		e = f
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Q == 0 {
		e = f
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if base.B2i32(R == 0)|Q&P|(R&P|Q&R) != 0 {
		e = f
		goto c
	}
	if aL != 16 {
		goto w
	}
	if 65535 < uint32(Q|P|R) {
		e = f
		goto c
	}
w:
	m.StepsLeft = b - 1
	fB = Fn14544(m, l0)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if fB != ck {
		goto a9
	}
ba:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fG = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	m.StepsLeft = b - 1
	fH = Fn14777(m, fF, fG, d)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if fH != 0 {
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 0
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cl <= t {
		goto g
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if fK != 0 {
		goto bc
	}
	cm = cl + (t ^ -1)
bd:
	S = 0
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fL <= S {
		goto bf
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if cp != 24 {
		goto bg
	}
	a0 = 1
	m.StepsLeft = b - 1
	f3 = Fn14536(m, d+36, l0)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if f3 == 0 {
		e = a0
		goto c
	}
	m.StepsLeft = b - 1
	f5 = Fn14536(m, d+40, l0)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if f5 == 0 {
		e = a0
		goto c
	}
	m.StepsLeft = b - 1
	f7 = Fn14536(m, d+44, l0)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if f7 == 0 {
		e = a0
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ga = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aj = gb
	ak = f9
	al = ga
	am = 0
n:
	m.StepsLeft = b - 1
	Fn14469(m, g, S, cm, al<<8+ak+aj<<16+am<<24)
	a = m.M
	b = m.StepsLeft
	S = S + 1
	goto be
u:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cj
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ci
	goto f
m:
	fx = *(*int32)(unsafe.Add(a, uint32(k)))
	if fx != 40 {
		goto f
	}
	m.StepsLeft = b - 1
	fy = Fn14775(m, l0, c, 1)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if fy != 0 {
		e = f
		goto c
	}
	goto f
bh:
	if n != 16 {
		e = f
		goto c
	}
	goto m
l:
	fu = *(*int32)(unsafe.Add(a, uint32(k)))
	if fu != 40 {
		goto f
	}
	m.StepsLeft = b - 1
	fv = Fn14775(m, l0, c, 0)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv != 0 {
		goto d
	}
	goto f
bi:
	switch aK {
	case 0:
		goto f
	default:
		e = f
		goto c
	case 3:
		goto bj
	case 6:
		goto bh
	}
aT:
	if n != 16 {
		goto bi
	}
	switch aK {
	case 0:
		ch = 992
		ci = 31744
		cj = 31
		goto u
	default:
		e = f
		goto c
	case 3:
		goto l
	case 6:
		goto m
	}
bj:
	if n == 24 {
		e = f
		goto c
	}
	goto l
a9:
	m.StepsLeft = b - 1
	fD = Fn14543(m, l0, ck)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if fD == 0 {
		goto d
	}
	goto ba
bc:
	cm = t
	goto bd
x:
	aj = cO
	ak = cP
	al = cQ
	am = 0
	goto n
bk:
	t = t + 1
	goto bb
bf:
	cn = fJ + 1
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = cn - 1
	if co <= 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	fM = Fn14536(m, d+44, l0)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM != 0 {
		cn = co
		goto bl
	}
	goto d
bm:
	m.StepsLeft = b - 1
	gc = Fn14540(m, d+28, l0)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a1 = 0
	if ac == a1 {
		a3 = a1
		goto y
	}
	m.StepsLeft = b - 1
	ge = Fn14782(m, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ad = Fn14781(m, ac)
	a = m.M
	b = m.StepsLeft
	if ad <= 0 {
		a3 = a1
		goto y
	}
	cC = int32(uint32(ab&ac) >> (uint(ge) % 32))
	if 32 <= uint32(ad) {
		goto bn
	}
	cD = cC * 255
	cE = -1
	a2 = int32(int64(cE<<(uint(ad)%32)) ^ int64(cE))
	if 8 <= uint32(ad) {
		goto bo
	}
	gg = base.I32_div_u_s(int32(uint32(a2)>>1)+cD, a2)
	a3 = gg
y:
	z = a3
z:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = z
	ae = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a4 = 0
	if ae == a4 {
		a6 = a4
		goto A
	}
	m.StepsLeft = b - 1
	gh = Fn14782(m, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	af = Fn14781(m, ae)
	a = m.M
	b = m.StepsLeft
	if af <= 0 {
		a6 = a4
		goto A
	}
	cF = int32(uint32(ab&ae) >> (uint(gh) % 32))
	if 32 <= uint32(af) {
		goto bp
	}
	cG = cF * 255
	cH = -1
	a5 = int32(int64(cH<<(uint(af)%32)) ^ int64(cH))
	if 8 <= uint32(af) {
		goto bq
	}
	gj = base.I32_div_u_s(int32(uint32(a5)>>1)+cG, a5)
	a6 = gj
A:
	A = a6
B:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	ag = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a7 = 0
	if ag == a7 {
		a9 = a7
		goto C
	}
	m.StepsLeft = b - 1
	gk = Fn14782(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ah = Fn14781(m, ag)
	a = m.M
	b = m.StepsLeft
	if ah <= 0 {
		a9 = a7
		goto C
	}
	cI = int32(uint32(ab&ag) >> (uint(gk) % 32))
	if 32 <= uint32(ah) {
		goto br
	}
	cJ = cI * 255
	cK = -1
	a8 = int32(int64(cK<<(uint(ah)%32)) ^ int64(cK))
	if 8 <= uint32(ah) {
		goto bs
	}
	gm = base.I32_div_u_s(int32(uint32(a8)>>1)+cJ, a8)
	a9 = gm
C:
	B = a9
D:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if C == 0 {
		cO = z
		cP = B
		cQ = A
		goto x
	}
	ba = 0
	if C == ba {
		bc = ba
		goto E
	}
	m.StepsLeft = b - 1
	gn = Fn14782(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ai = Fn14781(m, C)
	a = m.M
	b = m.StepsLeft
	if ai <= 0 {
		bc = ba
		goto E
	}
	cL = int32(uint32(ab&C) >> (uint(gn) % 32))
	if 32 <= uint32(ai) {
		goto bt
	}
	cM = cL * 255
	cN = -1
	bb = int32(int64(cN<<(uint(ai)%32)) ^ int64(cN))
	if 8 <= uint32(ai) {
		goto bu
	}
	gq = base.I32_div_u_s(int32(uint32(bb)>>1)+cM, bb)
	bc = gq
E:
	D = bc
F:
	if D <= 0 {
		goto bv
	}
	if 254 < uint32(D) {
		goto bw
	}
	bd = 127
	gr = base.I32_div_u_s((D*bd+bd)&65535, int32(255))
	be = bd - gr
G:
	aj = z
	ak = B
	al = A
	am = be
	goto n
bg:
	if cp != 16 {
		goto bm
	}
	m.StepsLeft = b - 1
	fO = Fn14538(m, d+34, l0)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if fO == 0 {
		goto d
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d)+34)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aM = 0
	if U == aM {
		aO = aM
		goto H
	}
	m.StepsLeft = b - 1
	fQ = Fn14782(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	V = Fn14781(m, U)
	a = m.M
	b = m.StepsLeft
	if V <= 0 {
		aO = aM
		goto H
	}
	cq = int32(uint32(T&U) >> (uint(fQ) % 32))
	if 32 <= uint32(V) {
		goto bx
	}
	cr = cq * 255
	cs = -1
	aN = int32(int64(cs<<(uint(V)%32)) ^ int64(cs))
	if 8 <= uint32(V) {
		goto by
	}
	fS = base.I32_div_u_s(int32(uint32(aN)>>1)+cr, aN)
	aO = fS
H:
	u = aO
I:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = u
	W = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aP = 0
	if W == aP {
		aR = aP
		goto J
	}
	m.StepsLeft = b - 1
	fT = Fn14782(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	X = Fn14781(m, W)
	a = m.M
	b = m.StepsLeft
	if X <= 0 {
		aR = aP
		goto J
	}
	ct = int32(uint32(T&W) >> (uint(fT) % 32))
	if 32 <= uint32(X) {
		goto bz
	}
	cu = ct * 255
	cv = -1
	aQ = int32(int64(cv<<(uint(X)%32)) ^ int64(cv))
	if 8 <= uint32(X) {
		goto bA
	}
	fV = base.I32_div_u_s(int32(uint32(aQ)>>1)+cu, aQ)
	aR = fV
J:
	v = aR
K:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = v
	Y = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aS = 0
	if Y == aS {
		aU = aS
		goto L
	}
	m.StepsLeft = b - 1
	fW = Fn14782(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Z = Fn14781(m, Y)
	a = m.M
	b = m.StepsLeft
	if Z <= 0 {
		aU = aS
		goto L
	}
	cw = int32(uint32(T&Y) >> (uint(fW) % 32))
	if 32 <= uint32(Z) {
		goto bB
	}
	cx = cw * 255
	cy = -1
	aT = int32(int64(cy<<(uint(Z)%32)) ^ int64(cy))
	if 8 <= uint32(Z) {
		goto bC
	}
	fY = base.I32_div_u_s(int32(uint32(aT)>>1)+cx, aT)
	aU = fY
L:
	w = aU
M:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if x == 0 {
		cO = u
		cP = w
		cQ = v
		goto x
	}
	aV = 0
	if x == aV {
		aX = aV
		goto N
	}
	m.StepsLeft = b - 1
	fZ = Fn14782(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aa = Fn14781(m, x)
	a = m.M
	b = m.StepsLeft
	if aa <= 0 {
		aX = aV
		goto N
	}
	cz = int32(uint32(T&x) >> (uint(fZ) % 32))
	if 32 <= uint32(aa) {
		goto bD
	}
	cA = cz * 255
	cB = -1
	aW = int32(int64(cB<<(uint(aa)%32)) ^ int64(cB))
	if 8 <= uint32(aa) {
		goto bE
	}
	f1 = base.I32_div_u_s(int32(uint32(aW)>>1)+cA, aW)
	aX = f1
N:
	y = aX
O:
	if y <= 0 {
		goto bF
	}
	if 254 < uint32(y) {
		goto bG
	}
	aY = 127
	f2 = base.I32_div_u_s((y*aY+aY)&65535, int32(255))
	aZ = aY - f2
P:
	aj = u
	ak = w
	al = v
	am = aZ
	goto n
bx:
	u = int32(uint32(cq) >> 24)
	goto I
by:
	fR = base.I32_div_u_s(cr, aN)
	u = fR
	goto I
bz:
	v = int32(uint32(ct) >> 24)
	goto K
bA:
	fU = base.I32_div_u_s(cu, aQ)
	v = fU
	goto K
bB:
	w = int32(uint32(cw) >> 24)
	goto M
bC:
	fX = base.I32_div_u_s(cx, aT)
	w = fX
	goto M
bD:
	y = int32(uint32(cz) >> 24)
	goto O
bE:
	f0 = base.I32_div_u_s(cA, aW)
	y = f0
	goto O
bF:
	aZ = 127
	goto P
bG:
	aZ = 0
	goto P
bn:
	z = int32(uint32(cC) >> 24)
	goto z
bo:
	gf = base.I32_div_u_s(cD, a2)
	z = gf
	goto z
bp:
	A = int32(uint32(cF) >> 24)
	goto B
bq:
	gi = base.I32_div_u_s(cG, a5)
	A = gi
	goto B
br:
	B = int32(uint32(cI) >> 24)
	goto D
bs:
	gl = base.I32_div_u_s(cJ, a8)
	B = gl
	goto D
bt:
	D = int32(uint32(cL) >> 24)
	goto F
bu:
	gp = base.I32_div_u_s(cM, bb)
	D = gp
	goto F
bv:
	be = 127
	goto G
bw:
	be = 0
	goto G
aH:
	cT = 256
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cT
	E = cT
	goto aI
aJ:
	cU = 4
	goto aK
aL:
	ao = E
	goto aM
aN:
	cV = 256
	if uint32(cV) <= uint32(ao) {
		goto bH
	}
	bg = ao
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bg
	cW = bg
	goto aO
bH:
	bg = cV
	goto bI
aP:
	m.StepsLeft = b - 1
	gA = Fn14543(m, l0, cX)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 0 {
		e = f
		goto c
	}
	goto aQ
aS:
	m.StepsLeft = b - 1
	gQ = Fn14780(m, g, l0, c)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if gQ != 0 {
		e = f
		goto c
	}
	goto g
aR:
	gH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	F = 0
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cY <= F {
		goto g
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if gI != 0 {
		goto bK
	}
	cZ = cY + (F ^ -1)
bL:
	ap = 0
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gJ <= ap {
		goto bN
	}
	bh = 1
	m.StepsLeft = b - 1
	gM = Fn14536(m, d, l0)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	if gM == 0 {
		e = bh
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq < 0 {
		e = bh
		goto c
	}
	gO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if gO <= aq {
		e = bh
		goto c
	}
	c2 = g + 3088 + aq<<2
	gP = *(*int32)(unsafe.Add(a, uint32(c2)))
	if gP != 0 {
		goto bO
	}
bP:
	m.StepsLeft = b - 1
	Fn14469(m, g, ap, cZ, aq)
	a = m.M
	b = m.StepsLeft
	ap = ap + 1
	goto bM
bK:
	cZ = F
	goto bL
bQ:
	F = F + 1
	goto bJ
bN:
	c0 = gH + 1
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = c0 - 1
	if c1 <= 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	gK = Fn14536(m, d, l0)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK != 0 {
		c0 = c1
		goto bR
	}
	goto d
bO:
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	goto bP
aG:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bj == 0 {
		goto bS
	}
	if 16 < uint32(bj) {
		e = f
		goto c
	}
	c4 = bj
bT:
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	m.StepsLeft = b - 1
	gU = Fn14776(m, g, l0, c4, base.B2i32(gT == 2))
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if gU != 0 {
		e = f
		goto c
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = gW
	m.StepsLeft = b - 1
	gX = Fn14544(m, l0)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if gX != c5 {
		goto bU
	}
bV:
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g2 = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	m.StepsLeft = b - 1
	g3 = Fn14777(m, g1, g2, d+44)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	if g3 != 0 {
		e = f
		goto c
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch g5 {
	case 0:
		goto bW
	default:
		e = f
		goto c
	case 2:
		goto bX
	}
bS:
	c3 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c3
	c4 = c3
	goto bT
bU:
	m.StepsLeft = b - 1
	gZ = Fn14543(m, l0, c5)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	if gZ == 0 {
		e = f
		goto c
	}
	goto bV
bX:
	m.StepsLeft = b - 1
	hk = Fn14780(m, g, l0, c)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if hk != 0 {
		e = f
		goto c
	}
	goto g
bW:
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	c6 = g + 3088
	G = 0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c7 <= G {
		goto g
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if g7 != 0 {
		goto bZ
	}
	bk = c7 + (G ^ -1)
b0:
	H = 0
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g8 <= H {
		goto Q
	}
	bl = 1
	m.StepsLeft = b - 1
	g9 = Fn14536(m, d+40, l0)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	if g9 == 0 {
		e = bl
		goto c
	}
	hb = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ar = int32(uint32(hb)>>4) & 15
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	hc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if hc <= ar {
		e = bl
		goto c
	}
	c8 = c6 + ar<<2
	hd = *(*int32)(unsafe.Add(a, uint32(c8)))
	if hd != 0 {
		goto b2
	}
b3:
	m.StepsLeft = b - 1
	Fn14469(m, g, H, bk, ar)
	a = m.M
	b = m.StepsLeft
	c9 = H + 1
	he = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if he <= c9 {
		goto Q
	}
	hf = *(*int32)(unsafe.Add(a, uint32(d)+40))
	as = hf & 15
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	hg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if hg <= as {
		e = bl
		goto c
	}
	da = c6 + as<<2
	hh = *(*int32)(unsafe.Add(a, uint32(da)))
	if hh != 0 {
		goto b4
	}
b5:
	m.StepsLeft = b - 1
	Fn14469(m, g, c9, bk, as)
	a = m.M
	b = m.StepsLeft
	H = H + 2
	goto b1
bZ:
	bk = G
	goto b0
b6:
	db = g6 + 1
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = db - 1
	if 0 < dc {
		goto b8
	}
	G = G + 1
	goto bY
Q:
	goto b6
b2:
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	goto b5
b8:
	m.StepsLeft = b - 1
	hi = Fn14536(m, d, l0)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if hi != 0 {
		db = dc
		goto b7
	}
	goto d
au:
	dd = 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dd
	de = dd
	goto av
aw:
	m.StepsLeft = b - 1
	ht = Fn14543(m, l0, df)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if ht == 0 {
		e = f
		goto c
	}
	goto ax
az:
	di = I
	goto aA
b9:
	I = I + 1
	goto ay
aC:
	dj = hz + 1
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = dj - 1
	if dk <= 0 {
		goto b9
	}
	m.StepsLeft = b - 1
	hC = Fn14536(m, d, l0)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	if hC != 0 {
		dj = dk
		goto ca
	}
	goto d
cb:
	at = at + 4
	goto aB
t:
	goto cb
aE:
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	goto aF
}
func Fn14867(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bH, cV, eI, aJ, y, eJ, eK, aK, eL, cW, cX, bI, bJ, cY, cZ int32
	var eM, eN, c0, aL, c1, aM, c2, eO, bK, c3, aN, eP, V, eQ, c4, c5 int32
	var c6, eR, eS, aO, aP, aQ, aR, aS, eT, W, X, eU, c, r, eV, c7 int32
	var Y, c8, c9, eW, eX, eY, eZ, e0, z, e1, A, e2, aT, e3, e4, e5 int32
	var e6, e7, e8, da, e9, fa, fb, fc, fd, Z, db, dc, dd, B, fe, ff int32
	var f, de, df, dg, dh, bL, bM, bN, bO, di, fg, dj, k, l, aa, n int32
	var C, bP, bQ, aU, D, dk, dl, fh, fi, O, dm, fj, fk, P, aV, fl int32
	var dn, fm, bR, fn, fo, ab, ac, do, fp, dp, fq, s, ad, dq, fr, bS int32
	var bT, bU, fs, dr, ds, dt, d, E, F, G, j, ft, fu, bV, fv, fw int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, du, dv, fR, dw, fS, dx, dy, fT, fU, dz, dA, dB int32
	var ae, H, fV, fW, fX, dC, fY, fZ, f0, dD, f1, f2, f3, dE, f4, f5 int32
	var bW, f6, f7, f8, bX, af, dF, aW, bY, f9, I, bZ, b0, b1, aX, b2 int32
	var ga, aY, gb, gc, gd, ge, gf, gg, dG, gh, gi, gj, gk, gl, ag, b3 int32
	var dH, gm, gn, dI, b4, t, b5, u, gp, aZ, gq, gr, gs, gt, gu, gv int32
	var dJ, gw, gx, gy, gz, gA, ah, b6, ai, gB, a0, gC, gD, gE, gF, gG int32
	var gH, dK, gI, gJ, gK, gL, gM, aj, b7, dL, gN, gO, gP, dM, Q, gQ int32
	var gR, a1, ak, b8, al, v, am, a2, gS, gT, gU, gV, gW, gX, dN, gY int32
	var gZ, g0, g1, g2, an, dO, ao, g3, a3, o, e, R, ap, p, h, w int32
	var dP, dQ, dR, dS, g4, g5, dT, dU, dV, dW, a4, b9, ca, a5, g6, g7 int32
	var dX, cb, cc, g8, g9, dY, a6, cd, ce, a7, ha, hb, dZ, hc, d0, a8 int32
	var a9, cf, cg, ba, hd, he, hf, d1, hg, d2, bb, aq, hh, d3, hi, hj int32
	var d4, hk, hl, hm, d5, d6, d7, d8, bc, bd, be, bf, bg, bh, bi, hn int32
	var ch, ar, J, ho, bj, hp, hq, hr, hs, ht, hu, d9, hv, hw, hx, hy int32
	var hz, as, S, hA, ci, bk, hB, hC, hD, hE, bl, bm, bn, bo, ea, hF int32
	var at, cj, ck, hG, hH, eb, cl, cm, cn, hI, hJ, ec, co, cp, cq, hK int32
	var hL, ed, cr, cs, ct, hM, hN, ee, cu, hO, hP, cv, au, K, ef, bp int32
	var hQ, hR, hS, hT, hU, hV, eg, hW, hX, hY, hZ, h0, av, T, h1, h2 int32
	var h3, cw, h4, h5, h6, h7, eh, h8, h9, ia, ei, ib, ic, id, cx, aw int32
	var L, ej, bq, ie, ig, ih, ii, ij, ik, ek, il, im, in, io, ip, ax int32
	var ay, iq, cy, cz, ir, is, it, br, bs, bt, cA, cB, iu, iv, el, cC int32
	var cD, cE, iw, ix, em, cF, cG, cH, iy, iz, en, cI, iA, iB, iC, cJ int32
	var az, N, eo, bu, iD, iE, iF, iG, iH, iI, ep, iJ, iK, iL, iM, iN int32
	var aA, eq, iO, iP, bv, bw, iQ, cK, cL, i, er, q, aB, es, et, bx int32
	var U, by, iR, iS, iT, iU, iV, iW, eu, iX, iY, iZ, i0, i1, aC, bz int32
	var ev, bA, bB, i2, i3, i4, i5, i6, i7, ew, i8, i9, ja, jb, jc, aD int32
	var cM, ex, jd, je, jf, jg, cN, ey, ez, eA, cO, bC, cP, aE, bD, bE int32
	var jh, ji, jj, jk, jl, jm, eB, jn, jo, jp, jq, jr, aF, cQ, bF, js int32
	var jt, ju, jv, jw, jx, eC, jy, jz, jA, jB, jC, aG, cR, eD, jD, jE int32
	var aH, jF, jG, cS, x, eE, jH, jI, jJ, jK, eF, jL, jM, jN, jO, jP int32
	var jQ, bG, jR, cT, jS, jT, jU, jV, jW, eG, eH, jX, jY, cU, jZ, j0 int32
	var aI, j1, j2, j3, j4, j5 int32
	_, _, _, _, _, _ = fn, ft, jJ, jM, jP, jZ
	g = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bH-4) <= 4294967292 {
		goto ae
	}
	aJ = l0 + 48
	y = *(*int32)(unsafe.Add(a, _consts[58]))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if eJ == 8 {
		goto af
	}
	bK = y
ag:
	c3 = 1
	if bK != 0 {
		goto ah
	}
	aO = 9
	aP = aJ
	aQ = 18
	aR = g
	aS = c3
y:
	m.StepsLeft = b - 1
	Fn673(m, aO, aS, aR, aQ, aP)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	eU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	c = *(*int32)(unsafe.Add(a, uint32(eU-40)))
	m.StepsLeft = b - 1
	r = Fn14854(m, X, 2)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if r == 0 {
		goto ai
	}
	if W != 0 {
		goto aj
	}
	c7 = 0
ak:
	Y = 0
	if base.B2i32(c == Y)|base.B2i32(r == Y) != 0 {
		goto f
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < c8 {
		goto al
	}
am:
	m.StepsLeft = b - 1
	Fn14452(m, 8896783, 0)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
f:
	j4 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	m.StepsLeft = b - 1
	m.T0[j4].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
an:
	W = 0
	X = V
	goto e
ae:
	cV = 1
	m.StepsLeft = b - 1
	Fn672(m, cV, 3)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI == 0 {
		aO = cV
		aP = g
		aQ = g
		aR = g
		aS = g
		goto y
	}
a:
	m.StepsLeft = b
	return
ah:
	eS = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	aO = 3
	aP = aJ
	aQ = 0
	aR = eS + 16
	aS = c3
	goto y
z:
	aN = 1
	if bH == aN {
		W = aN
		X = g
		goto e
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if eP != 1 {
		goto ao
	}
	V = 0
ap:
	if bH != 3 {
		W = aN
		X = V
		goto e
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch eQ - 2 {
	case 0:
		goto an
	case 1:
		W = aN
		X = V
		goto e
	default:
	}
	c4 = 3
	c5 = l0 + 80
	m.StepsLeft = b - 1
	c6 = Fn694(m, c5, c4)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if c6 == 2 {
		goto aq
	}
	W = base.B2i32(c6 != 0)
	X = V
	goto e
af:
	if y == 0 {
		goto z
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(eK)+16))
	if aK == y {
		goto z
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if eL&1 != 0 {
		goto ar
	}
	c0 = aK
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	c1 = base.B2i32(aL == y)
	if aL == y {
		aM = c1
		goto A
	}
	if aL != 0 {
		c0 = aL
		goto as
	}
	aM = c1
A:
	c2 = aM
at:
	if c2 != 0 {
		goto z
	}
	eO = *(*int32)(unsafe.Add(a, _consts[58]))
	bK = eO
	goto ag
ar:
	cW = *(*int32)(unsafe.Add(a, uint32(aK)+272))
	if cW == 0 {
		goto au
	}
	cX = cW + 1
	bI = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = cX - 1
	cY = 0
	cZ = base.B2i32(bJ != cY)
	if bJ == cY {
		aM = cZ
		goto A
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aK)+288))
	eN = *(*int32)(unsafe.Add(a, uint32(eM+bI)))
	if eN != y {
		cX = bJ
		bI = bI + 4
		goto av
	}
	aM = cZ
	goto A
au:
	c2 = 0
	goto at
ao:
	V = l0 - -64
	goto ap
aq:
	aO = 9
	aP = c5
	aQ = 2
	aR = 0
	aS = c4
	goto y
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
aj:
	c7 = -1
	goto ak
aw:
	m.StepsLeft = b - 1
	eX = Fn14447(m, c8, c9)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if eX != 0 {
		goto ax
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if e0 != 0 {
		goto ay
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dc < 3 {
		B = 1
		goto az
	}
	if uint32(dc) < 17 {
		goto aA
	}
	dd = 8
aB:
	B = dd
az:
	fe = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if fe != 0 {
		goto d
	}
	switch B - 4 {
	case 0, 4:
		goto aC
	case 1, 2, 3:
		f = B
		goto g
	default:
	}
	if B != 1 {
		f = B
		goto g
	}
aC:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if int32(1)<<(uint(B)%32) < ff {
		goto d
	}
	f = B
g:
	de = 1
	switch c7 + de {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	case 3:
		goto aG
	default:
	}
d:
	if c == c {
		goto f
	}
	m.StepsLeft = b - 1
	Fn14457(m, c)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	goto f
al:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < c9 {
		goto aw
	}
	goto am
ax:
	m.StepsLeft = b - 1
	Fn14452(m, 8683678, 0)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto f
ay:
	z = g
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e1 <= z {
		goto aI
	}
	A = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e2 <= A {
		goto aK
	}
	aT = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if z < e3 {
		Z = aT
		goto h
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if e4 < z {
		Z = aT
		goto h
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if A < e5 {
		Z = aT
		goto h
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if e6 < A {
		Z = aT
		goto h
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if e7 != 0 {
		goto aL
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb+z<<2)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc+A))))
	Z = fd
h:
	db = Z
aM:
	if db&2130706432 == 0 {
		A = A + 1
		goto aJ
	}
	f = 32
	goto g
aI:
	f = 24
	goto g
aK:
	z = z + 1
	goto aH
aL:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	da = 2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+z<<(uint(da)%32))))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+A<<(uint(da)%32))))
	db = fa
	goto aM
aA:
	dd = 4
	goto aB
B:
	dk = bP & base.B2i32(D == 3)
	if dk != 0 {
		goto aN
	}
	dl = 0
aO:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = base.I32_div_s(fh*f+31, int32(32))
	O = fi << 2
	dm = 1
	if uint32(dm) < uint32(D-dm) {
		bT = g
		bU = D
		goto C
	}
	fj = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if fj != 0 {
		dr = g
		ds = D
		dt = g
		goto J
	}
	fk = m.G0
	P = fk - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 0
	m.StepsLeft = b - 1
	aV = Fn18367(m, 8719636, P+12)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if dn == 0 {
		s = aV
		goto i
	}
	m.StepsLeft = b - 1
	fm = Fn18434(m, dn+16)
	a = m.M
	b = m.StepsLeft
	bR = 0
	if base.B2i32(fm == bR)|base.B2i32(aV == bR) == bR {
		goto aP
	}
	ab = aV
aQ:
	ac = *(*int32)(unsafe.Add(a, uint32(P)+12))
	do = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if do&64 != 0 {
		s = ab
		goto i
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ac)))
	dp = fp - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dp
	if dp != 0 {
		s = ab
		goto i
	}
	if do&128 != 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn4966(m, ac)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	s = ab
i:
	m.G0 = P + 16
	if s == 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	dq = Fn14525(m, s)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if dq != 0 {
		goto aT
	}
	bS = 0
	switch f - 4 {
	case 0, 4:
		bT = s
		bU = bS
		goto C
	default:
		d = r
		E = bS
		F = s
		G = bS
		j = g
	}
D:
	m.StepsLeft = b - 1
	ft = Fn14541(m, 8810149, 2, d)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	bV = aa + aU + dl + 14
	m.StepsLeft = b - 1
	Fn14768(m, d, j+bV)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14769(m, d, 0)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14769(m, d, 0)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14768(m, d, bV)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14768(m, d, aa)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn14768(m, d, fA)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn14768(m, d, fC)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14769(m, d, 1)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14769(m, d, f)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14768(m, d, G)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14768(m, d, j)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14768(m, d, 0)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14768(m, d, 0)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14768(m, d, int32(uint32(aU)>>2))
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14768(m, d, 0)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if aa == 108 {
		goto aU
	}
	if dk == 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn14768(m, d, l)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	dx = n
	dy = k
aW:
	m.StepsLeft = b - 1
	Fn14768(m, d, dx)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14768(m, d, dy)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
aV:
	if bQ == 0 {
		goto K
	}
	dz = int32(1) << (uint(f) % 32)
	dA = 0
	if dA < dz {
		goto aX
	}
	dB = dA
aY:
	ae = c + 2064
	H = 0
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dB == H {
		goto K
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H < fV {
		goto a0
	}
	dE = 0
	m.StepsLeft = b - 1
	Fn14532(m, dE, d)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14532(m, 0, d)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	bW = dE
L:
	m.StepsLeft = b - 1
	Fn14532(m, bW&255, d)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14532(m, 0, d)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	ae = ae + 4
	H = H + 1
	goto aZ
E:
	di = 0
	fg = base.B2i32(uint32(f) < 9)
	if uint32(f) < 9 {
		goto a1
	}
	dj = di
a2:
	k = bO
	l = bN
	aa = 40
	n = bM
	C = di
	bP = 1
	bQ = fg
	aU = dj
	D = bL
	goto B
M:
	bL = dg
	bM = Y
	bN = dh
	bO = g
	goto E
N:
	dg = df
	dh = 0
	goto M
F:
	df = 0
	goto N
O:
	bL = 3
	bM = 2016
	bN = 63488
	bO = 31
	goto E
aE:
	if f == 32 {
		goto a3
	}
	if f != 16 {
		goto F
	}
	goto O
P:
	dg = 2
	dh = 0
	goto M
aG:
	if f != 4 {
		goto d
	}
	goto P
aF:
	if f == 8 {
		df = 1
		goto N
	}
	goto d
aD:
	if base.I32_popcnt(f) != 1 {
		goto F
	}
	switch base.I32_ctz(f) - 2 {
	case 0:
		goto P
	case 1:
		bL = de
		bM = Y
		bN = Y
		bO = g
		goto E
	case 2:
		goto O
	case 3:
		k = 255
		l = 16711680
		aa = 108
		n = 65280
		C = -16777216
		bP = g
		bQ = g
		aU = g
		D = 3
		goto B
	default:
		goto F
	}
a3:
	k = 255
	l = 16711680
	aa = 108
	n = 65280
	C = -16777216
	bP = g
	bQ = g
	aU = g
	D = 3
	goto B
a1:
	dj = int32(4) << (uint(f) % 32)
	goto a2
aN:
	dl = 12
	goto aO
J:
	d = r
	E = 0
	F = dr
	G = ds
	j = dt
	goto D
C:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dr = bT
	ds = bU
	dt = fs * O
	goto J
aP:
	m.StepsLeft = b - 1
	fn = Fn18532(m, aV)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	ab = 0
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn18598(m, ac)
	a = m.M
	b = m.StepsLeft
	s = ab
	goto i
aS:
	ad = 0
	switch f - 4 {
	case 0, 4:
		bT = ad
		bU = ad
		goto C
	default:
		d = r
		E = ad
		F = ad
		G = ad
		j = g
		goto D
	}
aT:
	d = dq
	E = r
	F = s
	G = D
	j = g
	goto D
aU:
	m.StepsLeft = b - 1
	Fn14768(m, d, l)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14768(m, d, n)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14768(m, d, k)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14768(m, d, C)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14768(m, d, 1934772034)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	du = 10
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = 0
	m.StepsLeft = b - 1
	Fn14768(m, d, dv)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dw = du - 1
	if dw != 0 {
		du = dw
		goto a4
	}
	dx = dv
	dy = 0
	goto aW
K:
	switch f - 4 {
	case 0:
		goto a5
	case 1, 2, 3:
		goto b
	case 4:
		goto a6
	default:
	}
	if f == 32 {
		goto a7
	}
	if f == 16 {
		goto a8
	}
	if f == 24 {
		goto a9
	}
	if f != 1 {
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bX = f8
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bX <= 0 {
		x = j
		goto c
	}
	af = bX - 1
	dF = 0
	aW = dF
	bY = dF
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aW < f9 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn14770(m, d, O-bY)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	bX = af
	goto ba
aX:
	dB = dz
	goto aY
a0:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if fW != 0 {
		goto bd
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ae)))
	dC = fX
be:
	m.StepsLeft = b - 1
	Fn14532(m, dC&255, d)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if fZ != 0 {
		goto bf
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ae-1024)))
	dD = f0
bg:
	m.StepsLeft = b - 1
	Fn14532(m, dD&255, d)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if f2 != 0 {
		goto bh
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ae-2048)))
	bW = f3
	goto L
bd:
	dC = H
	goto be
bf:
	dD = int32(uint32(H) >> 8)
	goto bg
bh:
	bW = int32(uint32(H) >> 16)
	goto L
G:
	if aI == 0 {
		goto d
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	m.StepsLeft = b - 1
	m.T0[j1].(func(*base.Module, int32))(m, aI)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	goto d
Q:
	eH = 0
	if base.B2i32(E == 0)|base.B2i32(eG == eH) == eH {
		goto bi
	}
	cU = E
bj:
	if F == 0 {
		aI = cU
		goto G
	}
	m.StepsLeft = b - 1
	jZ = Fn18532(m, F)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	aI = cU
	goto G
c:
	eE = 1
	if uint32(G-eE) <= uint32(eE) {
		goto bk
	}
bl:
	if F == 0 {
		aI = E
		goto G
	}
	m.StepsLeft = b - 1
	jP = Fn14543(m, d, 0)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bG = Fn5026(m, 1024)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if bG != 0 {
		goto R
	}
bm:
	eG = 1
	goto Q
b:
	eG = base.B2i32(F != 0)
	goto Q
bn:
	cK = dI
	cL = j
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cK <= 0 {
		x = cL
		goto c
	}
	i = cK - 1
	er = 0
	q = er
	aB = er
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q < es {
		goto bq
	}
	if aB < 0 {
		goto b
	}
	aH = aB
j:
	m.StepsLeft = b - 1
	Fn14532(m, 0, d)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14532(m, 0, d)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	cK = i
	cL = aH + cL + 2
	goto bo
k:
	m.StepsLeft = b - 1
	Fn4966(m, Q)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if bv == 0 {
		goto b
	}
	x = bw
	goto c
br:
	iC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cJ = iC
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cJ <= 0 {
		x = j
		goto c
	}
	az = cJ - 1
	N = 0
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N < eo {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn14770(m, d, O-eo)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	cJ = az
	goto bs
a8:
	id = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = id
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cx <= 0 {
		x = j
		goto c
	}
	aw = cx - 1
	L = 0
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L < ej {
		goto bx
	}
	m.StepsLeft = b - 1
	Fn14770(m, d, O-ej<<1)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	cx = aw
	goto bv
a9:
	hP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cv = hP
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cv <= 0 {
		x = j
		goto c
	}
	au = cv - 1
	K = 0
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K < ef {
		goto bA
	}
	m.StepsLeft = b - 1
	Fn14770(m, d, ef*-3+O)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	cv = au
	goto by
a7:
	hn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ch = hn
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ch <= 0 {
		x = j
		goto c
	}
	ar = ch - 1
	J = 0
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ho <= J {
		ch = ar
		goto bB
	}
	bj = 0
	hp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if ar < hp {
		as = bj
		goto l
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if hq < ar {
		as = bj
		goto l
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if J < hr {
		as = bj
		goto l
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if hs < J {
		as = bj
		goto l
	}
	ht = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if ht != 0 {
		goto bD
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx+ar<<2)))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(hy+J))))
	as = hz
l:
	S = as
bE:
	hA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if hA != 0 {
		goto bF
	}
	bk = S << 2
	hB = *(*int32)(unsafe.Add(a, uint32(c+6200+bk)))
	hC = *(*int32)(unsafe.Add(a, uint32(bk+(c+2064))))
	hD = *(*int32)(unsafe.Add(a, uint32(bk+(c+1040))))
	hE = *(*int32)(unsafe.Add(a, uint32(bk+(c+16))))
	bl = hB
	bm = hC
	bn = hD
	bo = hE
bG:
	if bl <= 0 {
		at = 255
		goto S
	}
	if 126 < uint32(bl) {
		at = 0
		goto S
	}
	ea = 127
	hF = base.I32_div_u_s((ea-bl)*255&65535, ea)
	at = hF
S:
	cj = 0
	if l == cj {
		cl = cj
		goto T
	}
	m.StepsLeft = b - 1
	ck = Fn14781(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hG = Fn14782(m, l)
	a = m.M
	b = m.StepsLeft
	if ck <= 0 {
		cl = cj
		goto T
	}
	hH = base.I32_div_u_s(bo<<(uint(ck)%32)-bo+127, int32(255))
	if 32 <= uint32(ck) {
		goto bH
	}
	eb = hH
bI:
	cl = eb << (uint(hG) % 32) & l
T:
	cm = 0
	if n == cm {
		co = cm
		goto U
	}
	m.StepsLeft = b - 1
	cn = Fn14781(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hI = Fn14782(m, n)
	a = m.M
	b = m.StepsLeft
	if cn <= 0 {
		co = cm
		goto U
	}
	hJ = base.I32_div_u_s(bn<<(uint(cn)%32)-bn+127, int32(255))
	if 32 <= uint32(cn) {
		goto bJ
	}
	ec = hJ
bK:
	co = ec << (uint(hI) % 32) & n
U:
	cp = 0
	if k == cp {
		cr = cp
		goto V
	}
	m.StepsLeft = b - 1
	cq = Fn14781(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hK = Fn14782(m, k)
	a = m.M
	b = m.StepsLeft
	if cq <= 0 {
		cr = cp
		goto V
	}
	hL = base.I32_div_u_s(bm<<(uint(cq)%32)-bm+127, int32(255))
	if 32 <= uint32(cq) {
		goto bL
	}
	ed = hL
bM:
	cr = ed << (uint(hK) % 32) & k
V:
	cs = 0
	if C == cs {
		cu = cs
		goto W
	}
	m.StepsLeft = b - 1
	ct = Fn14781(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hM = Fn14782(m, C)
	a = m.M
	b = m.StepsLeft
	if ct <= 0 {
		cu = cs
		goto W
	}
	hN = base.I32_div_u_s(at<<(uint(ct)%32)-at+127, int32(255))
	if 32 <= uint32(ct) {
		goto bN
	}
	ee = hN
bO:
	cu = ee << (uint(hM) % 32) & C
W:
	m.StepsLeft = b - 1
	Fn14768(m, d, cl|co|cr|cu)
	a = m.M
	b = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	J = J + 1
	goto bC
a6:
	if G != 1 {
		goto br
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = 1
	m.StepsLeft = b - 1
	Q = Fn5027(m, gP<<(uint(dM)%32), dM)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = gR
	ak = j
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = base.B2i32(a1 <= 0)
	if a1 <= 0 {
		bv = b8
		bw = ak
		goto k
	}
	al = a1 - 1
	v = 0
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v < am {
		goto bR
	}
	m.StepsLeft = b - 1
	ao = Fn5026(m, am)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	if ao == 0 {
		bv = b8
		bw = ak
		goto k
	}
	if am != 0 {
		goto bS
	}
bT:
	a3 = 0
	o = ao
	e = a3
	R = a3
	ap = a3
	p = ao
	h = Q
	w = a3
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R < am {
		goto bV
	}
	if e != 0 {
		goto bW
	}
	aq = w
bX:
	m.StepsLeft = b - 1
	Fn4966(m, ao)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if aq < 0 {
		bv = b8
		bw = ak
		goto k
	}
	d3 = aq + ak
	m.StepsLeft = b - 1
	hi = Fn14541(m, Q, aq, d)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if hi != aq {
		goto bY
	}
	m.StepsLeft = b - 1
	Fn14532(m, 0, d)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14532(m, 0, d)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	a1 = al
	ak = d3 + 2
	goto bP
a5:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == 2 {
		goto bn
	}
	b4 = dI
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b4 <= 0 {
		x = j
		goto c
	}
	t = b4 - 1
	b5 = O
	u = 0
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u < gp {
		goto b1
	}
	m.StepsLeft = b - 1
	Fn14770(m, d, b5)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	b4 = t
	goto bZ
bc:
	bZ = aW
	b1 = 0
	b2 = 7
	I = bZ
	b0 = b1
	aX = b2
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX == -1 {
		goto X
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ga <= I {
		goto X
	}
	aY = 0
	gb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if af < gb {
		ag = aY
		goto m
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if gc < af {
		ag = aY
		goto m
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if I < gd {
		ag = aY
		goto m
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if ge < I {
		ag = aY
		goto m
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if gf != 0 {
		goto b3
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj+af<<2)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk+I))))
	ag = gl
m:
	b3 = ag
b4:
	if 1 < uint32(b3) {
		goto b
	}
	dH = 1
	bZ = I + dH
	b1 = int32(int64(b3<<(uint(aX)%32)) | int64(b0))
	b2 = aX - dH
	I = bZ
	b0 = b1
	aX = b2
	goto b2
b5:
	m.StepsLeft = b - 1
	Fn14532(m, b0, d)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	aW = aW + 8
	bY = bY + 1
	goto bb
X:
	goto b5
b3:
	gg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	dG = 2
	gh = *(*int32)(unsafe.Add(a, uint32(gg+af<<(uint(dG)%32))))
	gi = *(*int32)(unsafe.Add(a, uint32(gh+I<<(uint(dG)%32))))
	b3 = gi
	goto b4
b1:
	aZ = 0
	gq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if t < gq {
		ah = aZ
		goto n
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if gr < t {
		ah = aZ
		goto n
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if u < gs {
		ah = aZ
		goto n
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if gt < u {
		ah = aZ
		goto n
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if gu != 0 {
		goto b6
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy+t<<2)))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(gz+u))))
	ah = gA
n:
	b6 = ah
b7:
	if 15 < uint32(b6) {
		goto b
	}
	ai = u + 1
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai < gB {
		goto b8
	}
	dL = 0
b9:
	m.StepsLeft = b - 1
	Fn14532(m, dL|b6<<4, d)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	b5 = b5 - 1
	u = u + 2
	goto b0
b6:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	dJ = 2
	gw = *(*int32)(unsafe.Add(a, uint32(gv+t<<(uint(dJ)%32))))
	gx = *(*int32)(unsafe.Add(a, uint32(gw+u<<(uint(dJ)%32))))
	b6 = gx
	goto b7
b8:
	a0 = 0
	gC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if t < gC {
		aj = a0
		goto o
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if gD < t {
		aj = a0
		goto o
	}
	gE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if ai < gE {
		aj = a0
		goto o
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if gF < ai {
		aj = a0
		goto o
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if gG != 0 {
		goto ca
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK+t<<2)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL+ai))))
	aj = gM
o:
	b7 = aj
cb:
	if 15 < uint32(b7) {
		goto b
	}
	dL = b7
	goto b9
ca:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	dK = 2
	gI = *(*int32)(unsafe.Add(a, uint32(gH+t<<(uint(dK)%32))))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI+ai<<(uint(dK)%32))))
	b7 = gJ
	goto cb
bR:
	a2 = 0
	gS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if al < gS {
		an = a2
		goto p
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if gT < al {
		an = a2
		goto p
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if v < gU {
		an = a2
		goto p
	}
	gV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if gV < v {
		an = a2
		goto p
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if gW != 0 {
		goto cc
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0+al<<2)))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1+v))))
	an = g2
p:
	dO = an
cd:
	*(*uint8)(unsafe.Add(a, uint32(v+Q))) = uint8(dO)
	v = v + 1
	goto bQ
cc:
	gX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	dN = 2
	gY = *(*int32)(unsafe.Add(a, uint32(gX+al<<(uint(dN)%32))))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY+v<<(uint(dN)%32))))
	dO = gZ
	goto cd
bS:
	base.MemoryCopy(m, ao, Q, am)
	goto bT
q:
	o = bc
	e = bi
	R = bd + 1
	ap = be
	p = bf
	h = bg
	w = bh
	goto bU
Y:
	d8 = 1
	bc = o + d8
	bd = R
	be = 0
	bf = p
	bg = h
	bh = w
	bi = e + d8
	goto q
Z:
	bc = o
	bd = R - 1
	be = d6
	bf = p
	bg = d5 + h
	bh = d7
	bi = 0
	goto q
bV:
	switch e {
	case 0:
		goto ce
	case 1:
		goto cf
	default:
	}
	if ap != 1 {
		goto cg
	}
	if 127 < e {
		goto ch
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dT = g5
	dU = g4
ci:
	dV = 255
	if dT&dV == dU&dV {
		goto cj
	}
ch:
	dW = 1
	if uint32(e) <= 128 {
		goto ck
	}
	dX = 0
cl:
	cb = dX
cm:
	d5 = cb
	d6 = dW
	d7 = cb + w
	goto Z
cg:
	if e <= 127 {
		goto cn
	}
co:
	dY = 0
	if uint32(e) <= 128 {
		goto cp
	}
	d0 = 0
cq:
	a8 = d0
aa:
	d5 = a8
	d6 = dY
	d7 = a8 + w
	goto Z
cj:
	cc = 1
	bc = o + cc
	bd = R
	be = cc
	bf = p
	bg = h
	bh = w
	bi = e + cc
	goto q
cf:
	dQ = 1
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(o-dQ))))
	if base.B2i32(ap == dQ)|base.B2i32(dR == dS) != 0 {
		dT = dR
		dU = dS
		goto ci
	}
	goto Y
ce:
	dP = 1
	bc = o + dP
	bd = R
	be = 0
	bf = o
	bg = h
	bh = w
	bi = dP
	goto q
ck:
	if dW|base.B2i32(2 < uint32(e)) == 0 {
		goto cr
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(e)
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(g7)
	cb = 2
	goto cm
cs:
	dX = e << 1
	goto cl
cr:
	a4 = h
	b9 = e
	ca = p
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b9 == 0 {
		goto cs
	}
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(a5)
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	*(*uint8)(unsafe.Add(a, uint32(a4+a5))) = uint8(g6)
	a4 = a4 + 2
	b9 = b9 - a5
	ca = ca + a5
	goto ct
cn:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	if g8 != g9 {
		goto Y
	}
	goto co
cp:
	if dY|base.B2i32(2 < uint32(e)) == 0 {
		goto cu
	}
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(e)
	hb = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(hb)
	dZ = h + 2
	if e != 0 {
		goto cv
	}
cw:
	if e&1 == 0 {
		goto cx
	}
	hc = 0
	*(*uint8)(unsafe.Add(a, uint32(dZ+e))) = uint8(hc)
	a8 = e + 3
	goto aa
cy:
	d0 = e << 1
	goto cq
cu:
	a6 = h
	cd = e
	ce = p
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cd == 0 {
		goto cy
	}
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(a7)
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	*(*uint8)(unsafe.Add(a, uint32(a6+a7))) = uint8(ha)
	a6 = a6 + 2
	cd = cd - a7
	ce = ce + a7
	goto cz
cv:
	base.MemoryCopy(m, dZ, p, e)
	goto cw
cx:
	a8 = e + 2
	goto aa
bW:
	if uint32(e) <= 128 {
		goto cA
	}
	d2 = 0
cB:
	bb = d2
H:
	aq = bb + w
	goto bX
cA:
	if ap|base.B2i32(2 < uint32(e)) == 0 {
		goto cC
	}
	if ap != 0 {
		goto cD
	}
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(e)
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(hf)
	d1 = h + 2
	if e != 0 {
		goto cE
	}
cF:
	if e&1 == 0 {
		goto cG
	}
	hg = 0
	*(*uint8)(unsafe.Add(a, uint32(d1+e))) = uint8(hg)
	bb = e + 3
	goto H
cH:
	d2 = e << 1
	goto cB
cC:
	a9 = h
	cf = e
	cg = p
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cf == 0 {
		goto cH
	}
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ba)
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	*(*uint8)(unsafe.Add(a, uint32(a9+ba))) = uint8(hd)
	a9 = a9 + 2
	cf = cf - ba
	cg = cg + ba
	goto cI
cD:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(e)
	he = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(he)
	bb = 2
	goto H
cE:
	base.MemoryCopy(m, d1, p, e)
	goto cF
cG:
	bb = e + 2
	goto H
bY:
	d4 = 0
	m.StepsLeft = b - 1
	Fn14452(m, 8965711, d4)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	bv = d4
	bw = d3
	goto k
bD:
	hu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	d9 = 2
	hv = *(*int32)(unsafe.Add(a, uint32(hu+ar<<(uint(d9)%32))))
	hw = *(*int32)(unsafe.Add(a, uint32(hv+J<<(uint(d9)%32))))
	S = hw
	goto bE
bF:
	ci = 255
	bl = int32(uint32(S)>>24) & 127
	bm = S & ci
	bn = int32(uint32(S)>>8) & ci
	bo = int32(uint32(S)>>16) & ci
	goto bG
bH:
	eb = bo << 24
	goto bI
bJ:
	ec = bn << 24
	goto bK
bL:
	ed = bm << 24
	goto bM
bN:
	ee = at << 24
	goto bO
bA:
	bp = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if au < hQ {
		av = bp
		goto r
	}
	hR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if hR < au {
		av = bp
		goto r
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if K < hS {
		av = bp
		goto r
	}
	hT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if hT < K {
		av = bp
		goto r
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if hU != 0 {
		goto cJ
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY+au<<2)))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ+K))))
	av = h0
r:
	T = av
cK:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if h1 != 0 {
		goto cL
	}
	cw = T << 2
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+2064+cw))))
	m.StepsLeft = b - 1
	Fn14532(m, h4, d)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if h6 != 0 {
		goto cM
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cw+(c+1040))))
	eh = h7
cN:
	m.StepsLeft = b - 1
	Fn14532(m, eh&255, d)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if h9 == 0 {
		goto cO
	}
cP:
	ei = int32(uint32(T) >> 16)
cQ:
	m.StepsLeft = b - 1
	Fn14532(m, ei&255, d)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	K = K + 1
	goto bz
cJ:
	hV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	eg = 2
	hW = *(*int32)(unsafe.Add(a, uint32(hV+au<<(uint(eg)%32))))
	hX = *(*int32)(unsafe.Add(a, uint32(hW+K<<(uint(eg)%32))))
	T = hX
	goto cK
cO:
	ia = *(*int32)(unsafe.Add(a, uint32(cw+(c+16))))
	ei = ia
	goto cQ
cL:
	m.StepsLeft = b - 1
	Fn14532(m, T&255, d)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14532(m, int32(uint32(T)>>8)&255, d)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	goto cP
cM:
	eh = int32(uint32(T) >> 8)
	goto cN
bx:
	bq = 0
	ie = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if aw < ie {
		ax = bq
		goto s
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if ig < aw {
		ax = bq
		goto s
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if L < ih {
		ax = bq
		goto s
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if ii < L {
		ax = bq
		goto s
	}
	ij = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if ij != 0 {
		goto cR
	}
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	io = *(*int32)(unsafe.Add(a, uint32(in+aw<<2)))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(io+L))))
	ax = ip
s:
	ay = ax
cS:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if iq != 0 {
		goto cT
	}
	cz = ay << 2
	ir = *(*int32)(unsafe.Add(a, uint32(c+2064+cz)))
	is = *(*int32)(unsafe.Add(a, uint32(cz+(c+1040))))
	it = *(*int32)(unsafe.Add(a, uint32(cz+(c+16))))
	br = ir
	bs = is
	bt = it
cU:
	cA = 0
	if l == cA {
		cC = cA
		goto ab
	}
	m.StepsLeft = b - 1
	cB = Fn14781(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iu = Fn14782(m, l)
	a = m.M
	b = m.StepsLeft
	if cB <= 0 {
		cC = cA
		goto ab
	}
	iv = base.I32_div_u_s(bt<<(uint(cB)%32)-bt+127, int32(255))
	if 32 <= uint32(cB) {
		goto cV
	}
	el = iv
cW:
	cC = el << (uint(iu) % 32) & l
ab:
	cD = 0
	if n == cD {
		cF = cD
		goto ac
	}
	m.StepsLeft = b - 1
	cE = Fn14781(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iw = Fn14782(m, n)
	a = m.M
	b = m.StepsLeft
	if cE <= 0 {
		cF = cD
		goto ac
	}
	ix = base.I32_div_u_s(bs<<(uint(cE)%32)-bs+127, int32(255))
	if 32 <= uint32(cE) {
		goto cX
	}
	em = ix
cY:
	cF = em << (uint(iw) % 32) & n
ac:
	cG = 0
	if k == cG {
		cI = cG
		goto ad
	}
	m.StepsLeft = b - 1
	cH = Fn14781(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iy = Fn14782(m, k)
	a = m.M
	b = m.StepsLeft
	if cH <= 0 {
		cI = cG
		goto ad
	}
	iz = base.I32_div_u_s(br<<(uint(cH)%32)-br+127, int32(255))
	if 32 <= uint32(cH) {
		goto cZ
	}
	en = iz
c0:
	cI = en << (uint(iy) % 32) & k
ad:
	m.StepsLeft = b - 1
	Fn14769(m, d, cC|cF|cI)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	L = L + 1
	goto bw
cR:
	ik = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	ek = 2
	il = *(*int32)(unsafe.Add(a, uint32(ik+aw<<(uint(ek)%32))))
	im = *(*int32)(unsafe.Add(a, uint32(il+L<<(uint(ek)%32))))
	ay = im
	goto cS
cT:
	cy = 255
	br = ay & cy
	bs = int32(uint32(ay)>>8) & cy
	bt = int32(uint32(ay)>>16) & cy
	goto cU
cV:
	el = bt << 24
	goto cW
cX:
	em = bs << 24
	goto cY
cZ:
	en = br << 24
	goto c0
bu:
	bu = 0
	iD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if az < iD {
		aA = bu
		goto t
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if iE < az {
		aA = bu
		goto t
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if N < iF {
		aA = bu
		goto t
	}
	iG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if iG < N {
		aA = bu
		goto t
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if iH != 0 {
		goto c1
	}
	iL = *(*int32)(unsafe.Add(a, uint32(c)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL+az<<2)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(iM+N))))
	aA = iN
t:
	eq = aA
c2:
	m.StepsLeft = b - 1
	Fn14532(m, eq&255, d)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	N = N + 1
	goto bt
c1:
	iI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	ep = 2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI+az<<(uint(ep)%32))))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ+N<<(uint(ep)%32))))
	eq = iK
	goto c2
I:
	q = q + U
	aB = cS
	goto bp
bq:
	et = 255
	bx = es - q
	if et <= bx {
		goto c3
	}
	U = bx
c4:
	if bx <= 2 {
		goto c5
	}
	m.StepsLeft = b - 1
	Fn14532(m, 0, d)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14532(m, U, d)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	cN = 1
	ey = U + cN
	ez = int32(uint32(ey) >> (uint(cN) % 32))
	eA = aB + ez
	cO = ez
	bC = cN
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cO != 0 {
		goto c7
	}
	if ey&2 == 0 {
		cS = eA + 2
		goto I
	}
	m.StepsLeft = b - 1
	Fn14532(m, 0, d)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	cS = eA + 3
	goto I
c3:
	U = et
	goto c4
c5:
	by = 0
	iR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if i < iR {
		aC = by
		goto u
	}
	iS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if iS < i {
		aC = by
		goto u
	}
	iT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if q < iT {
		aC = by
		goto u
	}
	iU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if iU < q {
		aC = by
		goto u
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if iV != 0 {
		goto c8
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ+i<<2)))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(i0+q))))
	aC = i1
u:
	bz = aC
c9:
	if 15 < uint32(bz) {
		goto da
	}
	if bx == 2 {
		goto db
	}
	ex = bz
dc:
	m.StepsLeft = b - 1
	Fn14532(m, U&255, d)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14532(m, ex|bz<<4, d)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	cS = aB + 2
	goto I
c8:
	iW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	eu = 2
	iX = *(*int32)(unsafe.Add(a, uint32(iW+i<<(uint(eu)%32))))
	iY = *(*int32)(unsafe.Add(a, uint32(iX+q<<(uint(eu)%32))))
	bz = iY
	goto c9
da:
	aH = 1
	goto j
db:
	ev = 1
	bA = q + ev
	bB = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if i < i2 {
		aD = bB
		goto v
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if i3 < i {
		aD = bB
		goto v
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if bA < i4 {
		aD = bB
		goto v
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if i5 < bA {
		aD = bB
		goto v
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if i6 != 0 {
		goto dd
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja+i<<2)))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb+bA))))
	aD = jc
v:
	cM = aD
de:
	if 15 < uint32(cM) {
		aH = ev
		goto j
	}
	ex = cM
	goto dc
dd:
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	ew = 2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7+i<<(uint(ew)%32))))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8+bA<<(uint(ew)%32))))
	cM = i9
	goto de
c7:
	cP = 1
	aE = bC + q
	bD = aE - cP
	bE = 0
	jh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if i < jh {
		aF = bE
		goto w
	}
	ji = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if ji < i {
		aF = bE
		goto w
	}
	jj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if bD < jj {
		aF = bE
		goto w
	}
	jk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if jk < bD {
		aF = bE
		goto w
	}
	jl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if jl != 0 {
		goto df
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp+i<<2)))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq+bD))))
	aF = jr
w:
	cQ = aF
dg:
	if 15 < uint32(cQ) {
		aH = cP
		goto j
	}
	if bC < U {
		goto dh
	}
	eD = 0
di:
	m.StepsLeft = b - 1
	Fn14532(m, eD|cQ<<4, d)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	cO = cO - 1
	bC = bC + 2
	goto c6
df:
	jm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	eB = 2
	jn = *(*int32)(unsafe.Add(a, uint32(jm+i<<(uint(eB)%32))))
	jo = *(*int32)(unsafe.Add(a, uint32(jn+bD<<(uint(eB)%32))))
	cQ = jo
	goto dg
dh:
	bF = 0
	js = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if i < js {
		aG = bF
		goto x
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if jt < i {
		aG = bF
		goto x
	}
	ju = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if aE < ju {
		aG = bF
		goto x
	}
	jv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if jv < aE {
		aG = bF
		goto x
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if jw != 0 {
		goto dj
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA+i<<2)))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB+aE))))
	aG = jC
x:
	cR = aG
dk:
	if 15 < uint32(cR) {
		aH = cP
		goto j
	}
	eD = cR
	goto di
dj:
	jx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	eC = 2
	jy = *(*int32)(unsafe.Add(a, uint32(jx+i<<(uint(eC)%32))))
	jz = *(*int32)(unsafe.Add(a, uint32(jy+aE<<(uint(eC)%32))))
	cR = jz
	goto dk
bk:
	m.StepsLeft = b - 1
	Fn14532(m, 0, d)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14532(m, 1, d)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jJ = Fn14543(m, d, 2)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	eF = x + 2
	m.StepsLeft = b - 1
	Fn14768(m, d, eF+bV)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jM = Fn14543(m, d, 34)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14768(m, d, eF)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	goto bl
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cT = Fn14542(m, bG, 1024, d)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	if 4294967293 < uint32(cT-1) {
		goto dl
	}
	m.StepsLeft = b - 1
	jT = Fn14541(m, bG, cT, E)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	if jT == cT {
		goto R
	}
	m.StepsLeft = b - 1
	Fn14452(m, 8965711, 0)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
dl:
	m.StepsLeft = b - 1
	Fn4966(m, bG)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	goto bm
bi:
	jX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	m.T0[jX].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	cU = 0
	goto bj
}
func Fn15161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, dY, c, C, bw, D, dZ, E, d0, d1, bx, d2, by, bz, bA, d3 int32
	var d4, d5, F, d6, d7, bB, G, bC, H, v, bD, bE, d8, I, d9, ea int32
	var bF, w, J, bG, bH, eb, K, x, L, bI, N, ec, O, ed, ee, bJ int32
	var ef, bK, bL, bM, eg, eh, P, Q, bN, ei, R, S, ej, ek, bO, T int32
	var U, el, V, em, W, bP, en, eo, ep, X, bQ, Y, eq, er, bR, bS int32
	var h, s, e, d, bT, es, bU, y, Z, aa, bV, ab, et, ac, eu, ev int32
	var bW, ew, bX, bY, bZ, ex, ey, ez, z, ad, b0, ae, eA, af, eB, eC int32
	var b1, eD, b2, b3, b4, eE, eF, i, b5, j, eG, f, b6, ag, eH, ah int32
	var eI, eJ, b7, eK, b8, b9, ca, cb, eL, eM, eN, cc, ai, eO, aj, eP int32
	var eQ, cd, eR, ce, cf, cg, ch, eS, eT, eU, ak, ci, al, eV, am, eW int32
	var eX, cj, eY, ck, cl, cm, eZ, A, an, cn, ao, e0, ap, e1, e2, co int32
	var e3, cp, cq, cr, e4, cs, ct, cu, aq, cv, ar, e5, as, e6, e7, cw int32
	var e8, at, cx, cy, t, e9, au, fa, fb, fc, fd, k, av, cz, aw, fe int32
	var ax, ff, fg, cA, fh, ay, cB, cC, u, fi, az, fj, fk, fl, fm, cD int32
	var g, aA, l, cE, aB, fn, aC, fo, fp, cF, fq, cG, cH, cI, cJ, fr int32
	var fs, ft, cK, aD, fu, aE, fv, fw, cL, fx, cM, cN, cO, fy, fz, cP int32
	var aF, fA, aG, fB, fC, cQ, fD, cR, cS, cT, fE, fF, n, fG, aH, fH int32
	var aI, fI, fJ, fK, cU, aJ, fL, fM, cV, aK, fN, aL, fO, fP, cW, fQ int32
	var cX, cY, cZ, fR, fS, aM, c0, aN, fT, aO, fU, fV, c1, fW, c2, c3 int32
	var c4, fX, fY, aP, c5, aQ, fZ, aR, f0, f1, c6, f2, c7, c8, c9, f3 int32
	var f4, aS, da, aT, f5, aU, f6, f7, db, f8, dc, dd, de, f9, ga, aV int32
	var df, aW, gb, aX, gc, gd, dg, ge, dh, di, dj, gf, gg, aY, dk, aZ int32
	var gh, a0, gi, gj, dl, gk, dm, dn, do, gl, gm, o, dp, a1, gn, a2 int32
	var gp, gq, dq, gr, dr, ds, dt, du, gs, gt, gu, gv, a3, gw, a4, gx int32
	var gy, gz, dv, a5, gA, gB, p, dw, a6, gC, a7, gD, gE, dx, gF, dy int32
	var dz, dA, dB, gG, gH, gI, gJ, a8, gK, a9, gL, gM, gN, dC, ba, gO int32
	var gP, q, dD, bb, gQ, bc, gR, gS, dE, gT, dF, dG, dH, dI, gU, gV int32
	var gW, gX, bd, gY, be, gZ, g0, g1, dJ, bf, g2, g3, r, dK, bg, g4 int32
	var bh, g5, g6, dL, g7, dM, dN, dO, dP, g8, g9, ha, hb, bi, hc, bj int32
	var hd, he, hf, dQ, bk, hg, hh, bl, dR, bm, hi, bn, hj, hk, dS, hl int32
	var bo, dT, dU, bp, hm, hn, bq, dV, ho, br, hp, bs, hq, bt, hr, hs int32
	var ht, dW, bu, hu, hv, bv int32
	var dX float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d0, ed, en, eu, eB, eI, eP, eW, e1, e6, ff, fo, fv, fB, fI, fO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fU, f0, f6, gc, gi, gp, gx, gD, gL, gR, gZ, g5, hd, hj, hr
	B = 0
	dY = m.G0
	c = dY - 48
	m.G0 = c
	if l2 == B {
		goto l
	}
	if l3&32 == 0 {
		goto e
	}
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < d5 {
		goto e
	}
	F = 0
	m.StepsLeft = b - 1
	d6 = Fn4688(m, l1, l2, c+4, c+8, F, F, F)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	switch d6 - 4 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bN = l2 + Q + 2
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bN) < uint32(ei) {
		T = P
		U = Q
		goto g
	}
	R = bN
	S = Q
p:
	m.StepsLeft = b - 1
	ej = Fn5047(m, l0, R, 1)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if base.B2i32(ej == 0)|base.B2i32(R == -1) != 0 {
		bv = -1
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bO != 0 {
		T = bO
		U = S
		goto g
	}
	W = 1
	bP = S
q:
	m.StepsLeft = b - 1
	en = Fn5047(m, l0, W, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = W
	bQ = ep
	Y = bP
r:
	eq = 34
	*(*uint8)(unsafe.Add(a, uint32(X+bQ+15))) = uint8(eq)
	er = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(er)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	bR = l3 & 256
	bS = l3 & 1
	h = l1
	s = l2
	e = B
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(h+e+d))))
	es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bT)>>3)&28)+uint32(_consts[65])))
	if int32(uint32(es)>>(uint(bT)%32))&1 != 0 {
		goto u
	}
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + d + bU
	y = d + bU
	if s != y {
		d = y
		goto t
	}
	Z = e + y
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa != 0 {
		goto v
	}
	ac = Z
w:
	m.StepsLeft = b - 1
	eu = Fn5047(m, l0, ac, 0)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	ew = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	bX = bW
	bY = ew
	bZ = ac
x:
	if Z != 0 {
		goto y
	}
z:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ex)+12)) = bZ
A:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	if br == 0 {
		goto B
	}
	hp = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = hp + 1
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bs) < uint32(hq) {
		dW = br
		bu = bs
		goto C
	}
	bt = bs
D:
	m.StepsLeft = b - 1
	hr = Fn5047(m, l0, bt, 0)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)))
	dW = ht
	bu = bt
C:
	hu = 34
	*(*uint8)(unsafe.Add(a, uint32(dW+bu+15))) = uint8(hu)
	hv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hv)+12)) = bu
f:
	bv = 0
h:
	m.G0 = c + 48
	m.StepsLeft = b
	return bv
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == 0 {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bw + 2
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(dZ) {
		by = bw
		bz = D
		bA = C
		goto F
	}
	E = D
G:
	m.StepsLeft = b - 1
	d0 = Fn5047(m, l0, E, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	by = d2
	bz = E
	bA = bx
F:
	d3 = 8738
	*(*uint16)(unsafe.Add(a, uint32(by+bA)+16)) = uint16(d3)
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = bz
	goto f
E:
	E = 2
	goto G
a:
	m.StepsLeft = b
	return 0
n:
	dX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(dX)&9223372036854775807) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn15162(m, l0, dX, l3)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto f
m:
	bB = c + 47
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G < 0 {
		goto H
	}
	ea = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ea)
	bF = bB
	w = G
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = bF - 1
	bG = 10
	bH = base.I32_div_u_s(w, bG)
	eb = w - bH*bG | 48
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(eb)
	if 9 < uint32(w) {
		bF = J
		w = bH
		goto I
	}
	K = J
J:
	x = bB - K
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 0 {
		goto K
	}
	O = x
L:
	m.StepsLeft = b - 1
	ed = Fn5047(m, l0, O, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	ef = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = O
	bL = bJ
	bM = ef
M:
	if x != 0 {
		goto N
	}
O:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = bK
	goto f
H:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bC)
	H = c + 46
	v = bC - G
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 10
	bE = base.I32_div_u_s(v, bD)
	d8 = v - bE*bD | 48
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(d8)
	I = H - 1
	if 9 < uint32(v) {
		H = I
		v = bE
		goto P
	}
	d9 = 45
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(d9)
	K = I
	goto J
K:
	bI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = bI + x
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) < uint32(ec) {
		bK = N
		bL = L
		bM = bI
		goto M
	}
	O = N
	goto L
N:
	base.MemoryCopy(m, bL+bM+16, K, x)
	goto O
g:
	el = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = el + 1
	em = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(V) < uint32(em) {
		X = V
		bQ = T
		Y = U
		goto r
	}
	W = V
	bP = U
	goto q
o:
	R = l2 + 2
	S = B
	goto p
u:
	ey = *(*int32)(unsafe.Add(a, _consts[1]))
	if ey != 0 {
		goto Q
	}
	z = e + d
	if z != 0 {
		goto R
	}
	i = h
S:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if 0 <= b5 {
		goto T
	}
	m.StepsLeft = b - 1
	j = Fn1271(m, 0, i, s-d, c+16, c+8)
	a = m.M
	b = m.StepsLeft
	eG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eG == 0 {
		goto U
	}
	if l3&1048576 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&2097152 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 5
	if l3&512 == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak == 0 {
		goto W
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = ci + 4
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(al) < uint32(eV) {
		ck = ci
		cl = al
		cm = ak
		goto X
	}
	am = al
Y:
	m.StepsLeft = b - 1
	eW = Fn5047(m, l0, am, 0)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	eY = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ck = eY
	cl = am
	cm = cj
X:
	*(*int32)(unsafe.Add(a, uint32(ck+cm)+16)) = 1819047278
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eZ)+12)) = cl
i:
	bv = -1
	goto h
v:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = bV + e + y
	et = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ab) < uint32(et) {
		bX = aa
		bY = bV
		bZ = ab
		goto x
	}
	ac = ab
	goto w
y:
	base.MemoryCopy(m, bX+bY+16, h, Z)
	goto z
j:
	if bq == 0 {
		goto A
	}
	ho = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = dV
	s = bq
	e = ho
	goto s
T:
	g = b5 & 255
	switch g - 8 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto d
	case 4:
		goto ac
	case 5:
		goto ad
	default:
	}
	switch g - 34 {
	case 0:
		goto ae
	case 1, 2, 3:
		goto d
	case 4:
		goto af
	case 5:
		goto ag
	default:
	}
	switch g - 60 {
	case 0:
		goto ah
	case 1:
		goto d
	case 2:
		goto ai
	default:
	}
	if g == 47 {
		goto aj
	}
	if g != 92 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aA != 0 {
		goto ak
	}
	aG = 2
al:
	m.StepsLeft = b - 1
	fB = Fn5047(m, l0, aG, 0)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	fD = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	cR = cQ
	cS = aG
	cT = fD
am:
	fE = 23644
	*(*uint16)(unsafe.Add(a, uint32(cR+cT)+16)) = uint16(fE)
	fF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fF)+12)) = cS
b:
	bq = d ^ -1 + s
	dV = i + 1
	goto j
c:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	bq = s - cD - d
	dV = i + cD
	goto j
U:
	if bR != 0 {
		goto an
	}
	if uint32(j) < 65536 {
		k = j
		goto k
	}
	cs = j + 16711680
	ct = int32(uint32(cs) >> 10)
	cu = ct&10239 | 55296
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq == 0 {
		goto ao
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = cv + 6
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ar) < uint32(e5) {
		at = aq
		cx = ar
		cy = cv
		goto ap
	}
	as = ar
aq:
	m.StepsLeft = b - 1
	e6 = Fn5047(m, l0, as, 0)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	e8 = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	at = cw
	cx = as
	cy = e8
ap:
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cx
	t = at + cy
	e9 = 30044
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(e9)
	au = 15
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ct&au)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+21)) = uint8(fa)
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cu)>>12))+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+18)) = uint8(fb)
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cs)>>14)&au)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(fc)
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cu)>>8)&au)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+19)) = uint8(fd)
	k = j&1023 | 56320
k:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if av == 0 {
		goto ar
	}
	cz = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = cz + 6
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aw) < uint32(fe) {
		ay = av
		cB = aw
		cC = cz
		goto as
	}
	ax = aw
at:
	m.StepsLeft = b - 1
	ff = Fn5047(m, l0, ax, 0)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	fh = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	ay = cA
	cB = ax
	cC = fh
as:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cB
	u = ay + cC
	fi = 30044
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(fi)
	az = 15
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(k&az)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+21)) = uint8(fj)
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>12))+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+18)) = uint8(fk)
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>4)&az)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+20)) = uint8(fl)
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>8)&az)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+19)) = uint8(fm)
	goto c
Q:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ez)+12)) = Y
	goto i
R:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad != 0 {
		goto au
	}
	af = z
av:
	m.StepsLeft = b - 1
	eB = Fn5047(m, l0, af, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eD = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = af
	b3 = b1
	b4 = eD
aw:
	if z != 0 {
		goto ax
	}
ay:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = b2
	eF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	i = h + eF
	goto S
au:
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = e + b0 + d
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(eA) {
		b2 = ae
		b3 = ad
		b4 = b0
		goto aw
	}
	af = ae
	goto av
ax:
	base.MemoryCopy(m, b3+b4+16, h, z)
	goto ay
V:
	if bR != 0 {
		goto az
	}
	if f == 0 {
		goto aA
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = cc + 6
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ai) < uint32(eO) {
		ce = f
		cf = ai
		cg = cc
		goto aB
	}
	aj = ai
aC:
	m.StepsLeft = b - 1
	eP = Fn5047(m, l0, aj, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	eR = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	ce = cd
	cf = aj
	cg = eR
aB:
	ch = ce + cg
	eS = int32(*(*uint16)(unsafe.Add(a, _consts[67])))
	*(*uint16)(unsafe.Add(a, uint32(ch)+20)) = uint16(eS)
	eT = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(ch)+16)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eU)+12)) = cf
	goto c
az:
	if f == 0 {
		goto aD
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = b6 + 3
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(eH) {
		b8 = f
		b9 = ag
		ca = b6
		goto aE
	}
	ah = ag
aF:
	m.StepsLeft = b - 1
	eI = Fn5047(m, l0, ah, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eK = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b8 = b7
	b9 = ah
	ca = eK
aE:
	cb = b8 + ca
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	*(*uint8)(unsafe.Add(a, uint32(cb)+18)) = uint8(eL)
	eM = int32(*(*uint16)(unsafe.Add(a, _consts[70])))
	*(*uint16)(unsafe.Add(a, uint32(cb)+16)) = uint16(eM)
	eN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eN)+12)) = b9
	goto c
aD:
	ah = 3
	goto aF
aA:
	aj = 6
	goto aC
W:
	am = 4
	goto Y
an:
	if base.B2i32(l3&2048 == 0)&base.B2i32(4294967293 < uint32(j-8234)) != 0 {
		k = j
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if an != 0 {
		goto aG
	}
	ap = A
aH:
	m.StepsLeft = b - 1
	e1 = Fn5047(m, l0, ap, 0)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	e3 = *(*int32)(unsafe.Add(a, uint32(co)+12))
	cp = ap
	cq = co
	cr = e3
aI:
	if A != 0 {
		goto aJ
	}
aK:
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = cp
	goto c
aG:
	cn = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = cn + A
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ao) < uint32(e0) {
		cp = ao
		cq = an
		cr = cn
		goto aI
	}
	ap = ao
	goto aH
aJ:
	base.MemoryCopy(m, cq+cr+16, i, A)
	goto aK
ao:
	as = 6
	goto aq
ar:
	ax = 6
	goto at
d:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bl == 0 {
		goto aL
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = dR + 6
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bm) < uint32(hi) {
		bo = bl
		dT = bm
		dU = dR
		goto aM
	}
	bn = bm
aN:
	m.StepsLeft = b - 1
	hj = Fn5047(m, l0, bn, 0)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)))
	hl = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bo = dS
	dT = bn
	dU = hl
aM:
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = dT
	bp = bo + dU
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = 808482140
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(g&15)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(bp)+21)) = uint8(hm)
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>4))+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(bp)+20)) = uint8(hn)
	goto b
ag:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&4 != 0 {
		goto aO
	}
	if r == 0 {
		goto aP
	}
	hb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bi = hb + 1
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bi) < uint32(hc) {
		dQ = r
		bk = bi
		goto aQ
	}
	bj = bi
aR:
	m.StepsLeft = b - 1
	hd = Fn5047(m, l0, bj, 0)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l0)))
	dQ = hf
	bk = bj
aQ:
	hg = 39
	*(*uint8)(unsafe.Add(a, uint32(dQ+bk+15))) = uint8(hg)
	hh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hh)+12)) = bk
	goto b
af:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&2 != 0 {
		goto aS
	}
	if q == 0 {
		goto aT
	}
	gX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bd = gX + 1
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bd) < uint32(gY) {
		dJ = q
		bf = bd
		goto aU
	}
	be = bd
aV:
	m.StepsLeft = b - 1
	gZ = Fn5047(m, l0, be, 0)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dJ = g1
	bf = be
aU:
	g2 = 38
	*(*uint8)(unsafe.Add(a, uint32(dJ+bf+15))) = uint8(g2)
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g3)+12)) = bf
	goto b
ai:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bS != 0 {
		goto aW
	}
	if p == 0 {
		goto aX
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a8 = gJ + 1
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a8) < uint32(gK) {
		dC = p
		ba = a8
		goto aY
	}
	a9 = a8
aZ:
	m.StepsLeft = b - 1
	gL = Fn5047(m, l0, a9, 0)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0)))
	dC = gN
	ba = a9
aY:
	gO = 62
	*(*uint8)(unsafe.Add(a, uint32(dC+ba+15))) = uint8(gO)
	gP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gP)+12)) = ba
	goto b
ah:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bS != 0 {
		goto a0
	}
	if o == 0 {
		goto a1
	}
	gv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a3 = gv + 1
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a3) < uint32(gw) {
		dv = o
		a5 = a3
		goto a2
	}
	a4 = a3
a3:
	m.StepsLeft = b - 1
	gx = Fn5047(m, l0, a4, 0)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l0)))
	dv = gz
	a5 = a4
a2:
	gA = 60
	*(*uint8)(unsafe.Add(a, uint32(dv+a5+15))) = uint8(gA)
	gB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gB)+12)) = a5
	goto b
aa:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aY == 0 {
		goto a4
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = dk + 2
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aZ) < uint32(gh) {
		dm = aY
		dn = aZ
		do = dk
		goto a5
	}
	a0 = aZ
a6:
	m.StepsLeft = b - 1
	gi = Fn5047(m, l0, a0, 0)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	gk = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	dm = dl
	dn = a0
	do = gk
a5:
	gl = 29788
	*(*uint16)(unsafe.Add(a, uint32(dm+do)+16)) = uint16(gl)
	gm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gm)+12)) = dn
	goto b
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aV == 0 {
		goto a7
	}
	df = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = df + 2
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aW) < uint32(gb) {
		dh = aV
		di = aW
		dj = df
		goto a8
	}
	aX = aW
a9:
	m.StepsLeft = b - 1
	gc = Fn5047(m, l0, aX, 0)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)))
	ge = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	dh = dg
	di = aX
	dj = ge
a8:
	gf = 29276
	*(*uint16)(unsafe.Add(a, uint32(dh+dj)+16)) = uint16(gf)
	gg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gg)+12)) = di
	goto b
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aS == 0 {
		goto ba
	}
	da = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = da + 2
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aT) < uint32(f5) {
		dc = aS
		dd = aT
		de = da
		goto bb
	}
	aU = aT
bc:
	m.StepsLeft = b - 1
	f6 = Fn5047(m, l0, aU, 0)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	f8 = *(*int32)(unsafe.Add(a, uint32(db)+12))
	dc = db
	dd = aU
	de = f8
bb:
	f9 = 28252
	*(*uint16)(unsafe.Add(a, uint32(dc+de)+16)) = uint16(f9)
	ga = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ga)+12)) = dd
	goto b
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aP == 0 {
		goto bd
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = c5 + 2
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aQ) < uint32(fZ) {
		c7 = aP
		c8 = aQ
		c9 = c5
		goto be
	}
	aR = aQ
bf:
	m.StepsLeft = b - 1
	f0 = Fn5047(m, l0, aR, 0)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	c7 = c6
	c8 = aR
	c9 = f2
be:
	f3 = 26204
	*(*uint16)(unsafe.Add(a, uint32(c7+c9)+16)) = uint16(f3)
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f4)+12)) = c8
	goto b
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM == 0 {
		goto bg
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = c0 + 2
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aN) < uint32(fT) {
		c2 = aM
		c3 = aN
		c4 = c0
		goto bh
	}
	aO = aN
bi:
	m.StepsLeft = b - 1
	fU = Fn5047(m, l0, aO, 0)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fW = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	c2 = c1
	c3 = aO
	c4 = fW
bh:
	fX = 25180
	*(*uint16)(unsafe.Add(a, uint32(c2+c4)+16)) = uint16(fX)
	fY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fY)+12)) = c3
	goto b
aj:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&64 != 0 {
		goto bj
	}
	if n == 0 {
		goto bk
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aK = cV + 2
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aK) < uint32(fN) {
		cX = n
		cY = aK
		cZ = cV
		goto bl
	}
	aL = aK
bm:
	m.StepsLeft = b - 1
	fO = Fn5047(m, l0, aL, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	cX = cW
	cY = aL
	cZ = fQ
bl:
	fR = 12124
	*(*uint16)(unsafe.Add(a, uint32(cX+cZ)+16)) = uint16(fR)
	fS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fS)+12)) = cY
	goto b
ak:
	cP = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aF = cP + 2
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aF) < uint32(fA) {
		cR = aA
		cS = aF
		cT = cP
		goto am
	}
	aG = aF
	goto al
ae:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&8 != 0 {
		goto bn
	}
	if l == 0 {
		goto bo
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aD = cK + 2
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aD) < uint32(fu) {
		cM = l
		cN = aD
		cO = cK
		goto bp
	}
	aE = aD
bq:
	m.StepsLeft = b - 1
	fv = Fn5047(m, l0, aE, 0)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)))
	fx = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	cM = cL
	cN = aE
	cO = fx
bp:
	fy = 8796
	*(*uint16)(unsafe.Add(a, uint32(cM+cO)+16)) = uint16(fy)
	fz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fz)+12)) = cN
	goto b
bn:
	if l == 0 {
		goto br
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aB = cE + 6
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aB) < uint32(fn) {
		cG = l
		cH = aB
		cI = cE
		goto bs
	}
	aC = aB
bt:
	m.StepsLeft = b - 1
	fo = Fn5047(m, l0, aC, 0)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	fq = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	cG = cF
	cH = aC
	cI = fq
bs:
	cJ = cG + cI
	fr = int32(*(*uint16)(unsafe.Add(a, _consts[71])))
	*(*uint16)(unsafe.Add(a, uint32(cJ)+20)) = uint16(fr)
	fs = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ft)+12)) = cH
	goto b
br:
	aC = 6
	goto bt
bo:
	aE = 2
	goto bq
bj:
	if n == 0 {
		goto bu
	}
	fG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = fG + 1
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aH) < uint32(fH) {
		cU = n
		aJ = aH
		goto bv
	}
	aI = aH
bw:
	m.StepsLeft = b - 1
	fI = Fn5047(m, l0, aI, 0)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l0)))
	cU = fK
	aJ = aI
bv:
	fL = 47
	*(*uint8)(unsafe.Add(a, uint32(cU+aJ+15))) = uint8(fL)
	fM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fM)+12)) = aJ
	goto b
bu:
	aI = 1
	goto bw
bk:
	aL = 2
	goto bm
bg:
	aO = 2
	goto bi
bd:
	aR = 2
	goto bf
ba:
	aU = 2
	goto bc
a7:
	aX = 2
	goto a9
a4:
	a0 = 2
	goto a6
a0:
	if o == 0 {
		goto bx
	}
	dp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a1 = dp + 6
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a1) < uint32(gn) {
		dr = o
		ds = a1
		dt = dp
		goto by
	}
	a2 = a1
bz:
	m.StepsLeft = b - 1
	gp = Fn5047(m, l0, a2, 0)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	gr = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	dr = dq
	ds = a2
	dt = gr
by:
	du = dr + dt
	gs = int32(*(*uint16)(unsafe.Add(a, _consts[73])))
	*(*uint16)(unsafe.Add(a, uint32(du)+20)) = uint16(gs)
	gt = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(du)+16)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gu)+12)) = ds
	goto b
bx:
	a2 = 6
	goto bz
a1:
	a4 = 1
	goto a3
aW:
	if p == 0 {
		goto bA
	}
	dw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a6 = dw + 6
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a6) < uint32(gC) {
		dy = p
		dz = a6
		dA = dw
		goto bB
	}
	a7 = a6
bC:
	m.StepsLeft = b - 1
	gD = Fn5047(m, l0, a7, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	gF = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	dy = dx
	dz = a7
	dA = gF
bB:
	dB = dy + dA
	gG = int32(*(*uint16)(unsafe.Add(a, _consts[75])))
	*(*uint16)(unsafe.Add(a, uint32(dB)+20)) = uint16(gG)
	gH = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(dB)+16)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gI)+12)) = dz
	goto b
bA:
	a7 = 6
	goto bC
aX:
	a9 = 1
	goto aZ
aS:
	if q == 0 {
		goto bD
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bb = dD + 6
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bb) < uint32(gQ) {
		dF = q
		dG = bb
		dH = dD
		goto bE
	}
	bc = bb
bF:
	m.StepsLeft = b - 1
	gR = Fn5047(m, l0, bc, 0)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)))
	gT = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	dF = dE
	dG = bc
	dH = gT
bE:
	dI = dF + dH
	gU = int32(*(*uint16)(unsafe.Add(a, _consts[77])))
	*(*uint16)(unsafe.Add(a, uint32(dI)+20)) = uint16(gU)
	gV = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(dI)+16)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gW)+12)) = dG
	goto b
bD:
	bc = 6
	goto bF
aT:
	be = 1
	goto aV
aO:
	if r == 0 {
		goto bG
	}
	dK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bg = dK + 6
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bg) < uint32(g4) {
		dM = r
		dN = bg
		dO = dK
		goto bH
	}
	bh = bg
bI:
	m.StepsLeft = b - 1
	g5 = Fn5047(m, l0, bh, 0)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)))
	g7 = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	dM = dL
	dN = bh
	dO = g7
bH:
	dP = dM + dO
	g8 = int32(*(*uint16)(unsafe.Add(a, _consts[79])))
	*(*uint16)(unsafe.Add(a, uint32(dP)+20)) = uint16(g8)
	g9 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(dP)+16)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ha)+12)) = dN
	goto b
bG:
	bh = 6
	goto bI
aP:
	bj = 1
	goto aR
aL:
	bn = 6
	goto aN
B:
	bt = 1
	goto D
}
func Fn15553(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, en, c, eo, aU, b7, b8, ep, K, eq, aV, aW, er, es, aX, aY int32
	var et, eu, aZ, a0, ev, w, b9, ca, a1, ew, al, ex, cb, cc, ey, cd int32
	var ez, am, ce, cf, eA, an, cg, ao, a2, eB, ch, ci, eC, cj, ap, eD int32
	var eE, aq, ar, eF, ck, cl, eG, cm, eH, as, cn, eI, co, a3, at, eJ int32
	var eK, cp, cq, eL, cr, eM, L, a4, au, cs, ct, cu, eN, cv, av, eO int32
	var eP, C, eQ, eR, eS, eT, eU, eV, eW, eX, h, N, cw, eY, eZ, a5 int32
	var D, f, e, i, t, a6, d, a7, cx, l, cy, aw, O, e0, cz, e1 int32
	var cA, cB, cC, a8, E, e2, cD, e3, cE, cF, e4, P, e5, e6, e7, cG int32
	var e8, e9, a9, fa, fb, cH, fc, cI, fd, ba, x, F, fe, cJ, cK, cL int32
	var ff, Q, fg, fh, fi, cM, fj, fk, fl, fm, cN, fn, cO, bb, bc, cP int32
	var R, S, T, U, cQ, cR, ax, ay, az, aA, V, W, X, Y, Z, cS int32
	var aB, fo, cT, cU, fp, bd, aa, be, cV, u, cW, bf, fq, ab, fr, cX int32
	var fs, bg, ft, fu, G, cY, bh, cZ, bi, ac, ad, bj, fv, fw, c0, c1 int32
	var c2, aC, aD, fx, fy, fz, c3, bk, fA, ae, fB, c4, fC, bl, fD, fE int32
	var y, fF, fG, bm, fH, n, aE, fI, c5, fJ, bn, c6, fK, fL, aF, bo int32
	var af, fM, aG, c7, c8, fN, c9, fO, ag, bp, aH, fP, da, db, aI, dc int32
	var fQ, bq, aJ, dd, fR, fS, fT, fU, fV, fW, de, df, ah, g, z, fX int32
	var dg, dh, fY, fZ, f0, f1, f2, di, br, dj, ai, f3, f4, aK, f5, dk int32
	var f6, bs, aL, dl, f7, dm, f8, aM, f9, ga, dn, gb, do, gc, gd, ge int32
	var dp, gf, A, gg, H, dq, bt, gh, bu, gi, gj, dr, gk, ds, dt, bv int32
	var du, gl, dv, bw, bx, gm, by, gn, gp, dw, gq, aN, dx, dy, dz, bz int32
	var gr, aj, bA, dA, bB, gs, bC, gt, gu, dB, gv, dC, dD, bD, dE, gw int32
	var dF, bE, bF, gx, bG, gy, gz, dG, gA, bH, dH, dI, bI, bJ, gB, aO int32
	var bK, dJ, bL, dK, bM, gC, gD, dL, gE, gF, aP, aQ, dM, dN, dO, gG int32
	var bN, bO, gH, gI, dP, gJ, dQ, dR, gK, aR, o, dS, bP, gL, bQ, gM int32
	var gN, dT, gO, dU, bR, dV, dW, gP, dX, bS, bT, gQ, bU, gR, gS, dY int32
	var gT, dZ, bV, d0, aS, gU, bW, gV, bX, bY, aT, bZ, d1, b0, gW, b1 int32
	var gX, gY, d2, gZ, b2, d3, d4, d5, g0, d6, d7, b3, j, v, g1, g2 int32
	var g3, ak, g4, g5, I, g6, d8, d9, ea, eb, g7, g8, b4, b5, g9, J int32
	var ha, ec, hb, hc, b6, ed, hd, he, B, ee, hf, hg, ef, hh, hi, eg int32
	var hj, hk, eh, hl, ei, hm, ej, hn, ho, hp, hq, ek, hr, el, em, p int32
	var q, r, s, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = e8, fd, fj, f9, gi, gn, gt, gy, gC, gH, gM, gR, gX
	k = 0
	en = m.G0
	c = en - 96
	m.G0 = c
	eo = *(*int32)(unsafe.Add(a, _consts[81]))
	aU = -52
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = aU + 4
	if b7 == 0 {
		goto T
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[82])))
	ep = *(*int32)(unsafe.Add(a, uint32(b8)))
	if ep != eo {
		aU = b7
		goto S
	}
	K = b8
U:
	if K == 0 {
		goto V
	}
	eq = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aV = 13584000
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW != 0 {
		goto X
	}
Y:
	es = *(*int32)(unsafe.Add(a, uint32(K)+20))
	aX = 13584000
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != 0 {
		goto aa
	}
ab:
	eu = *(*int32)(unsafe.Add(a, uint32(K)+24))
	aZ = 13584000
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 != 0 {
		goto ad
	}
ae:
	w = aW
	b9 = base.B2i32(aY == 11415752)
	ca = a0
af:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(a1-6) <= 4294967292 {
		goto ag
	}
	al = l0 + 48
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ex != 6 {
		goto ah
	}
	cd = *(*int32)(unsafe.Add(a, uint32(al)))
	if cd != 0 {
		am = cd
		goto u
	}
	ez = *(*int32)(unsafe.Add(a, 12))
	an = ez
	cg = 0
ai:
	ao = l0 - -64
	a2 = 16
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if eB != 6 {
		goto aj
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cj != 0 {
		ap = cj
		goto v
	}
	aq = 0
ak:
	ar = l0 + 80
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if eF != 6 {
		goto al
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cm != 0 {
		as = cm
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, 12))
	co = 0
	a3 = eH
am:
	if a1 == 3 {
		h = k
		N = k
		goto g
	}
	at = l0 + 96
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch eJ - 6 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
	cp = 4
	m.StepsLeft = b - 1
	cq = Fn690(m, at, cp)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if cq == 0 {
		goto ap
	}
	cr = cq
aq:
	L = cr
	a4 = 0
ar:
	if a1 != 5 {
		C = k
		goto h
	}
	au = l0 + 112
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if cs != 6 {
		goto as
	}
	cv = *(*int32)(unsafe.Add(a, uint32(au)))
	if cv == 0 {
		C = k
		goto h
	}
	av = cv
at:
	eO = *(*int32)(unsafe.Add(a, uint32(av)+12))
	m.StepsLeft = b - 1
	eP = Fn18585(m, av+16)
	a = m.M
	b = m.StepsLeft
	if eO == eP {
		C = av
		goto h
	}
	p = 5
	q = 17
	r = au
	s = 9
b:
	m.StepsLeft = b - 1
	Fn673(m, s, p, 0, q, r)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
d:
	m.G0 = c + 96
	m.StepsLeft = b
	return
T:
	K = 0
	goto U
V:
	w = 12087632
	b9 = 1
	ca = 11415752
	goto af
X:
	er = *(*int32)(unsafe.Add(a, uint32(aW)))
	if er != eq {
		aV = aV + 4
		goto W
	}
	goto Y
aa:
	et = *(*int32)(unsafe.Add(a, uint32(aY)))
	if et != es {
		aX = aX + 4
		goto Z
	}
	goto ab
ad:
	ev = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ev != eu {
		aZ = aZ + 4
		goto ac
	}
	goto ae
ag:
	m.StepsLeft = b - 1
	Fn672(m, 3, 5)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew == 0 {
		p = k
		q = k
		r = k
		s = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
u:
	ce = 16
	cf = *(*int32)(unsafe.Add(a, uint32(am)+12))
	m.StepsLeft = b - 1
	eA = Fn18585(m, am+ce)
	a = m.M
	b = m.StepsLeft
	if cf == eA {
		an = cf
		cg = am
		goto ai
	}
	p = 1
	q = ce
	r = al
	s = 9
	goto b
ah:
	cb = 1
	m.StepsLeft = b - 1
	cc = Fn690(m, al, cb)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if cc != 0 {
		am = cc
		goto u
	}
	p = cb
	q = 16
	r = al
	s = 9
	goto b
x:
	p = el
	q = a2
	r = em
	s = 9
	goto b
v:
	eD = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	m.StepsLeft = b - 1
	eE = Fn18585(m, ap+16)
	a = m.M
	b = m.StepsLeft
	if eD == eE {
		aq = ap
		goto ak
	}
	p = 2
	q = a2
	r = ao
	s = 9
	goto b
aj:
	ch = 2
	m.StepsLeft = b - 1
	ci = Fn690(m, ao, ch)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if ci != 0 {
		ap = ci
		goto v
	}
	el = ch
	em = ao
	goto x
w:
	cn = *(*int32)(unsafe.Add(a, uint32(as)+12))
	m.StepsLeft = b - 1
	eI = Fn18585(m, as+16)
	a = m.M
	b = m.StepsLeft
	if cn == eI {
		co = as
		a3 = cn
		goto am
	}
	p = 3
	q = a2
	r = ar
	s = 9
	goto b
al:
	ck = 3
	m.StepsLeft = b - 1
	cl = Fn690(m, ar, ck)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if cl == 0 {
		el = ck
		em = ar
		goto x
	}
	as = cl
	goto w
g:
	cw = 0
	m.StepsLeft = b - 1
	Fn4539(m, c+36, cw, 131, cw)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = 0
	D = h + 16
	f = a5
	e = a5
	i = a5
	t = -1
	a6 = eZ
	d = k
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 == 0 {
		goto y
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch a7 - 9 {
	case 0:
		goto z
	case 1:
		goto av
	case 2, 3:
		goto A
	case 4:
		goto aw
	default:
	}
	if a7 == 32 {
		goto z
	}
	if a7 != 58 {
		goto A
	}
	cx = 1
	l = e + base.B2i32(t == cx)
	if uint32(i) <= uint32(cx) {
		goto ax
	}
	ax = f
	ay = l + 1
	az = i
	aA = d
k:
	V = ax
	W = ay
	X = az
	Y = 0
	Z = aA
i:
	cS = 1
	D = D + cS
	f = V
	e = W
	i = X
	t = Y
	a6 = a6 - cS
	d = Z
	goto au
ao:
	eM = *(*int32)(unsafe.Add(a, uint32(at)))
	L = 0
	a4 = eM
	goto ar
ap:
	p = cp
	q = 26
	r = at
	s = 9
	goto b
an:
	eK = *(*int32)(unsafe.Add(a, uint32(at)))
	cr = eK
	goto aq
h:
	if L != 0 {
		goto ay
	}
	if a4 == 0 {
		h = k
		N = C
		goto g
	}
	m.StepsLeft = b - 1
	eV = Fn2830(m, a4)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, _consts[2]))
	if eX != 0 {
		goto d
	}
	h = eV
	N = C
	goto g
as:
	if cs == 1 {
		C = k
		goto h
	}
	ct = 5
	m.StepsLeft = b - 1
	cu = Fn690(m, au, ct)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if cu != 0 {
		av = cu
		goto at
	}
	p = ct
	q = 17
	r = au
	s = 9
	goto b
ay:
	eQ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	m.StepsLeft = b - 1
	eR = Fn18585(m, L+16)
	a = m.M
	b = m.StepsLeft
	if eQ != eR {
		goto az
	}
	m.StepsLeft = b - 1
	eT = Fn1571(m, L, 2)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	h = eT
	N = C
	goto g
az:
	m.StepsLeft = b - 1
	Fn680(m, 4, 8491310, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto d
c:
	m.StepsLeft = b - 1
	aB = Fn4536(m, c+36, 8660644, 12)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		n = w
		goto e
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aB)))
	cT = 59
	m.StepsLeft = b - 1
	cU = Fn18577(m, fo+16, cT)
	a = m.M
	b = m.StepsLeft
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if fp == cT {
		goto aA
	}
	bd = 0
aB:
	if bd == 0 {
		n = w
		goto e
	}
	aa = bd + 1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if base.B2i32(be == 9)|base.B2i32(be == 32) != 0 {
		goto aD
	}
	if be == 0 {
		n = w
		goto e
	}
	cV = 8949843
	u = c + 80
	if aa != 0 {
		bf = aa
		goto B
	}
	cW = *(*int32)(unsafe.Add(a, uint32(u)))
	if cW != 0 {
		bf = cW
		goto B
	}
	G = 0
l:
	if G == 0 {
		n = w
		goto e
	}
	cY = 8449299
	bh = 0
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cZ == bh {
		aC = cY
		aD = bh
		goto m
	}
	bi = G + 1
	ac = cY
	ad = cZ
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bj == 0 {
		goto aF
	}
	if ad == bj {
		goto C
	}
	m.StepsLeft = b - 1
	fv = Fn18479(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fw = Fn18479(m, bj)
	a = m.M
	b = m.StepsLeft
	if fv == fw {
		goto C
	}
	aC = ac
	aD = ad
m:
	m.StepsLeft = b - 1
	fx = Fn18479(m, aD)
	a = m.M
	b = m.StepsLeft
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	m.StepsLeft = b - 1
	fz = Fn18479(m, fy)
	a = m.M
	b = m.StepsLeft
	if fx-fz != 0 {
		n = w
		goto e
	}
	c3 = 8943412
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if bk != 0 {
		goto aG
	}
	y = 0
n:
	if y != 0 {
		goto aH
	}
	bm = w
aI:
	if bm != 0 {
		n = bm
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8611224, c+16)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	n = 12094132
e:
	m.StepsLeft = b - 1
	aE = Fn4536(m, c+36, 8629844, 25)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		aF = ca
		goto D
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aE)))
	c5 = fI + 16
	m.StepsLeft = b - 1
	fJ = Fn18585(m, c5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bn = Fn15426(m, c5, fJ)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		goto E
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 7 < uint32(c6) {
		goto E
	}
	if int32(1)<<(uint(c6)%32)&196 != 0 {
		aF = bn
		goto D
	}
E:
	fK = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fK + 16
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8446922, c)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	aF = 11415656
D:
	bo = cg + 16
	if an == 0 {
		aJ = bo
		goto F
	}
	m.StepsLeft = b - 1
	af = Fn5024(m, bo, an)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	aG = an
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 0 {
		goto G
	}
	c7 = 1
	c8 = aG + af - c7
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	c9 = fN - 9
	if base.B2i32(23 < uint32(c9))|base.B2i32(c7<<(uint(c9)%32)&8388639 == 0) != 0 {
		goto G
	}
	fO = 0
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(fO)
	aG = aG - 1
	goto aJ
f:
	cQ = 1
	if t == cQ {
		goto aK
	}
	cR = cQ
aL:
	ax = R
	ay = S + cR
	az = T
	aA = U
	goto k
H:
	R = D
	S = 0
	T = cP
	U = d
	goto f
o:
	R = D
	S = bc
	T = bb
	U = 0
	goto f
I:
	bb = cO
	bc = 0
	goto o
y:
	if i&-2 != 2 {
		goto c
	}
	fd = base.B2i32(i == 2)
	if i == 2 {
		goto aM
	}
	ba = f
aN:
	if ba == 0 {
		goto J
	}
	if i == 2 {
		goto aO
	}
	x = e
aP:
	if x == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	F = Fn5014(m, x&-8+24)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	cJ = F + 16
	if x != 0 {
		goto aQ
	}
aR:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(x+cJ))) = uint8(cK)
	if d == cK {
		goto c
	}
	cL = d + 16
	ff = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = cL
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Q) < uint32(cL+ff) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = F
	fi = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if fi&64 != 0 {
		goto aU
	}
	cM = 262
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cM
	m.StepsLeft = b - 1
	fj = Fn4572(m, c+36, d, c+80)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
aW:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if fl&64 != 0 {
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	cN = fm - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto c
A:
	switch i {
	case 0:
		goto aX
	default:
		R = f
		S = e
		T = i
		U = d
		goto f
	case 2:
		goto aY
	case 3:
		goto aZ
	case 4:
		goto a0
	}
z:
	switch t + 1 {
	case 0:
		goto a1
	default:
		cC = e
	case 2:
		goto a2
	}
a3:
	ax = f
	ay = cC + base.B2i32(i&-3 == 1)
	az = i
	aA = d
	goto k
aw:
	cA = 1
	V = f
	W = e + base.B2i32(t == cA)
	X = i
	Y = cA
	Z = d
	goto i
av:
	if t == -1 {
		goto y
	}
	V = f
	W = e
	X = i
	Y = -1
	Z = d
	goto i
ax:
	cy = 2
	aw = 0
	if base.B2i32(f == aw)|base.B2i32(l == aw) != 0 {
		V = f
		W = l
		X = cy
		Y = aw
		Z = d
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn5014(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = 94489280513
	cz = O + 16
	if l != 0 {
		goto a4
	}
a5:
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l+cz))) = uint8(e1)
	V = f
	W = l
	X = cy
	Y = aw
	Z = O
	goto i
a4:
	base.MemoryCopy(m, cz, f, l)
	goto a5
a2:
	cC = e + 1
	goto a3
a1:
	if i == 3 {
		goto a6
	}
	cB = 5
a7:
	ax = f
	ay = e
	az = cB
	aA = d
	goto k
a6:
	cB = 4
	goto a7
K:
	R = f
	S = cI
	T = 3
	U = d
	goto f
a0:
	cI = e + 1
	goto K
L:
	a8 = 0
	if base.B2i32(f == a8)|base.B2i32(e == a8) == a8 {
		goto a8
	}
	if d != 0 {
		goto M
	}
	cO = 1
	goto I
aZ:
	if t != -1 {
		cI = e
		goto K
	}
	goto L
aY:
	if t == -1 {
		goto L
	}
	cP = 3
	goto H
aX:
	cP = 1
	goto H
M:
	a9 = 1
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if fa&64 != 0 {
		bb = a9
		bc = 0
		goto o
	}
	fb = *(*int32)(unsafe.Add(a, uint32(d)))
	cH = fb - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		bb = a9
		bc = 0
		goto o
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cO = a9
	goto I
a9:
	cF = d + 16
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = cF
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P) < uint32(cF+e4) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = E
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if e7&64 != 0 {
		goto bc
	}
	cG = 262
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cG
	m.StepsLeft = b - 1
	e8 = Fn4572(m, c+36, d, c+80)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto M
a8:
	m.StepsLeft = b - 1
	E = Fn5014(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 94489280513
	cD = E + 16
	if e != 0 {
		goto be
	}
bf:
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint32(e+cD))) = uint8(e3)
	if d != 0 {
		goto a9
	}
	cE = 0
	R = D
	S = cE
	T = 1
	U = cE
	goto f
be:
	base.MemoryCopy(m, cD, f, e)
	goto bf
bb:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(e6)
	P = P + 1
	goto ba
bc:
	cG = 6
	goto bd
J:
	if d == 0 {
		goto c
	}
	goto aW
aM:
	ba = 8993003
	goto aN
aO:
	x = 0
	goto aP
aQ:
	base.MemoryCopy(m, cJ, ba, x)
	goto aR
aT:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(fh)
	Q = Q + 1
	goto aS
aU:
	cM = 6
	goto aV
aK:
	cR = 2
	goto aL
aA:
	bd = cU
	goto aB
aD:
	aa = aa + 1
	goto aC
B:
	m.StepsLeft = b - 1
	fq = Fn18592(m, bf, cV)
	a = m.M
	b = m.StepsLeft
	ab = fq + bf
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if fr == 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	fs = Fn18580(m, ab, cV)
	a = m.M
	b = m.StepsLeft
	bg = fs + ab
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if ft != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	G = ab
	goto l
bg:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = cX
	G = cX
	goto l
bh:
	fu = 0
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(fu)
	*(*int32)(unsafe.Add(a, uint32(u))) = bg + 1
	G = ab
	goto l
bi:
	aC = c1
	aD = bh
	goto m
aF:
	aC = ac
	aD = ad
	goto m
C:
	c0 = 1
	c1 = ac + c0
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if c2 != 0 {
		bi = bi + c0
		ac = c1
		ad = c2
		goto aE
	}
	goto bi
aG:
	m.StepsLeft = b - 1
	fA = Fn18592(m, bk, c3)
	a = m.M
	b = m.StepsLeft
	ae = fA + bk
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if fB == 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	fC = Fn18580(m, ae, c3)
	a = m.M
	b = m.StepsLeft
	bl = fC + ae
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if fD != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	y = ae
	goto n
bj:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = c4
	y = c4
	goto n
bk:
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(fE)
	*(*int32)(unsafe.Add(a, uint32(u))) = bl + 1
	y = ae
	goto n
aH:
	m.StepsLeft = b - 1
	fF = Fn18585(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fG = Fn15426(m, y, fF)
	a = m.M
	b = m.StepsLeft
	bm = fG
	goto aI
F:
	dd = *(*int32)(unsafe.Add(a, _consts[84]))
	if dd == 12099968 {
		goto bl
	}
	de = dd
bm:
	df = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if df != 0 {
		goto bn
	}
	ah = 8992899
bo:
	if df != 0 {
		goto bp
	}
	g = 2
bq:
	m.StepsLeft = b - 1
	z = Fn15554(m, aq, de, n, b9, ah, g, g+26)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	dg = co + 16
	dh = *(*int32)(unsafe.Add(a, _consts[84]))
	if dh == 12099968 {
		goto br
	}
	di = dh
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	br = 1
	dj = c + 32
	m.StepsLeft = b - 1
	ai = Fn15438(m, dg, a3, di, n, 63, br, dj)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	m.StepsLeft = b - 1
	aK = Fn15438(m, ai+16, f4, 11415656, aF, 63, 1, dj)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if dk&64 != 0 {
		goto N
	}
	if dk&128 != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn4966(m, ai)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
N:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	if h == 0 {
		A = br
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bs == 0 {
		A = br
		goto j
	}
	aL = 0
	dl = h + 15
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(bs+dl))))
	dm = bs - base.B2i32(f7 == 10)
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(dm+dl))))
	aM = dm - base.B2i32(f8 == 13)
	m.StepsLeft = b - 1
	f9 = Fn5047(m, c+80, aM, aL)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if aM != 0 {
		goto bu
	}
bv:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(gc)+12)) = aM
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if gd&64 != 0 {
		A = aL
		goto j
	}
	ge = *(*int32)(unsafe.Add(a, uint32(h)))
	dp = ge - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dp
	if dp != 0 {
		A = aL
		goto j
	}
	m.StepsLeft = b - 1
	Fn4966(m, h)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	A = aL
j:
	m.StepsLeft = b - 1
	gg = Fn4536(m, c+36, 8574784, 12)
	a = m.M
	b = m.StepsLeft
	if gg == 0 {
		goto bw
	}
	if aB != 0 {
		aR = A
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if A != 0 {
		goto bx
	}
	if aj == 0 {
		bC = g
		goto by
	}
	bA = aj
bz:
	dA = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bB = dA + g
	gs = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(bB) < uint32(gs) {
		dC = bA
		dD = dA
		bD = bB
		goto bA
	}
	bC = bB
by:
	m.StepsLeft = b - 1
	gt = Fn5047(m, c+80, bC, 0)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gv = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	dC = dB
	dD = gv
	bD = bC
bA:
	if g != 0 {
		goto bB
	}
bC:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = bD
	dF = dE
	bE = bD
bD:
	bF = bE + 24
	gx = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(bF) < uint32(gx) {
		bH = dF
		dH = bF
		dI = bE
		goto bE
	}
	bG = bF
bF:
	m.StepsLeft = b - 1
	gy = Fn5047(m, c+80, bG, 0)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gA = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bH = dG
	dH = bG
	dI = gA
bE:
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = dH
	bI = bH + dI
	hv = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(bI)+32)) = hv
	hw = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(bI)+24)) = hw
	hx = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(bI)+16)) = hx
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bJ != 0 {
		goto bG
	}
bH:
	aO = 0
bI:
	if aO == 0 {
		aR = 0
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bK == 0 {
		goto bJ
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = dJ + 10
	dK = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(bL) < uint32(dK) {
		aP = bK
		aQ = bL
		dM = dJ
		dN = dK
		goto bK
	}
	bM = bL
bL:
	m.StepsLeft = b - 1
	gC = Fn5047(m, c+80, bM, 0)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gE = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aP = dL
	aQ = bM
	dM = gE
	dN = gF
bK:
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aQ
	dO = aP + dM
	gG = int32(*(*uint16)(unsafe.Add(a, _consts[89])))
	*(*uint16)(unsafe.Add(a, uint32(dO)+24)) = uint16(gG)
	hy = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(dO)+16)) = hy
	m.StepsLeft = b - 1
	bN = Fn18585(m, aO)
	a = m.M
	b = m.StepsLeft
	bO = bN + aQ
	if uint32(dN) <= uint32(bO) {
		goto bM
	}
	dQ = aP
	dR = aQ
bN:
	if bN != 0 {
		goto bO
	}
bP:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(gK)+12)) = bO
	aR = 0
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if aE == 0 {
		goto bQ
	}
	if o == 0 {
		goto bR
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d6 = g0
	d7 = o
bS:
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(d6+d7)+16)) = uint8(b3)
	j = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if j == b3 {
		b5 = b3
		goto O
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(g1) <= uint32(v) {
		goto bT
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if g2&64 != 0 {
		goto P
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if g3 != 1 {
		goto P
	}
	m.StepsLeft = b - 1
	ak = Fn5019(m, j, 1, v, 24)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = v
	g5 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = g5 & -513
	b4 = ak
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = v
	b5 = b4
O:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	J = b5
bU:
	ha = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	ec = Fn4536(m, ha, 8474583, 27)
	a = m.M
	b = m.StepsLeft
	if ec != 0 {
		goto bV
	}
	b6 = 0
bW:
	if b6 == 0 {
		goto bX
	}
	ed = b6
bY:
	m.StepsLeft = b - 1
	hd = Fn2185(m, ed)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	B = hd
bZ:
	ee = 16
	m.StepsLeft = b - 1
	hf = Fn2834(m, aJ, z+ee, aK+16, J+ee, B)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if hf != 0 {
		goto b0
	}
	ef = 2
b1:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ef
	if B == 0 {
		goto q
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if hh&64 != 0 {
		goto q
	}
	hi = *(*int32)(unsafe.Add(a, uint32(B)))
	eg = hi - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = eg
	if eg != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4966(m, B)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
q:
	if aJ != bo {
		goto b2
	}
b3:
	eh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if eh&64 != 0 {
		goto r
	}
	hl = *(*int32)(unsafe.Add(a, uint32(z)))
	ei = hl - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ei
	if ei != 0 {
		goto r
	}
	if eh&128 != 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	Fn4966(m, z)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
r:
	ej = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if ej&64 != 0 {
		goto R
	}
	if ej&128 != 0 {
		goto b5
	}
	m.StepsLeft = b - 1
	Fn4966(m, aK)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
R:
	m.StepsLeft = b - 1
	Fn4598(m, c+36)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if hp&64 != 0 {
		goto d
	}
	hq = *(*int32)(unsafe.Add(a, uint32(J)))
	ek = hq - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = ek
	if ek != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4966(m, J)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	goto d
b6:
	ag = 0
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = ag + af
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if aH == 0 {
		aJ = af
		goto F
	}
	if base.B2i32(aH == 127)|base.B2i32(uint32(aH) < 32) == 0 {
		bq = ag
		goto s
	}
	if aH != 13 {
		goto t
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bp+1))))
	if fP != 10 {
		goto t
	}
	da = ag + 2
	db = int32(*(*uint8)(unsafe.Add(a, uint32(af+da))))
	if base.B2i32(db != 32)&base.B2i32(db != 9) != 0 {
		goto t
	}
	aI = da
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aI+af+1))))
	if base.B2i32(dc != 32)&base.B2i32(dc != 9) != 0 {
		goto b9
	}
	aI = aI + 1
	goto b8
G:
	goto b6
s:
	ag = bq + 1
	goto b7
b9:
	bq = aI
	goto s
t:
	fQ = 32
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(fQ)
	bq = ag
	goto s
bl:
	fR = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	fS = *(*int32)(unsafe.Add(a, _consts[92]))
	fT = *(*int32)(unsafe.Add(a, _consts[93]))
	fU = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	m.StepsLeft = b - 1
	fV = Fn15522(m, aq+16, fR, fS, fT, fU, 0)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	de = fV
	goto bm
bn:
	ah = 8992977
	goto bo
bp:
	g = 1
	goto bq
br:
	fY = *(*int32)(unsafe.Add(a, _consts[92]))
	fZ = *(*int32)(unsafe.Add(a, _consts[93]))
	f0 = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	m.StepsLeft = b - 1
	f1 = Fn15522(m, dg, a3, fY, fZ, f0, 0)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	di = f1
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn18598(m, ai)
	a = m.M
	b = m.StepsLeft
	goto N
bu:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gb = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	do = 16
	base.MemoryCopy(m, dn+gb+do, h+do, aM)
	goto bv
bx:
	if aj == 0 {
		goto ca
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	dF = aj
	bE = gw
	goto bD
bw:
	H = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if A == 0 {
		goto cb
	}
	if H == 0 {
		goto cc
	}
	gl = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dv = H
	bw = gl
cd:
	bx = bw + 17
	gm = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(bx) < uint32(gm) {
		aN = dv
		dx = bx
		dy = bw
		goto ce
	}
	by = bx
cf:
	m.StepsLeft = b - 1
	gn = Fn5047(m, c+80, by, 0)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gq = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	aN = dw
	dx = by
	dy = gq
ce:
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = dx
	dz = 0
	bz = aN + dy
	gr = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	*(*uint8)(unsafe.Add(a, uint32(bz)+32)) = uint8(gr)
	ht = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(bz)+24)) = ht
	hu = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(bz)+16)) = hu
	if aB == dz {
		bA = aN
		goto bz
	}
	aR = dz
	goto p
cb:
	if H != 0 {
		goto cg
	}
	bu = g
ch:
	m.StepsLeft = b - 1
	gi = Fn5047(m, c+80, bu, 0)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gk = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	ds = dr
	dt = gk
	bv = bu
ci:
	if g != 0 {
		goto cj
	}
ck:
	du = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = bv
	dv = du
	bw = bv
	goto cd
cg:
	dq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bt = dq + g
	gh = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(bt) < uint32(gh) {
		ds = H
		dt = dq
		bv = bt
		goto ci
	}
	bu = bt
	goto ch
cj:
	base.MemoryCopy(m, ds+dt+16, ah, g)
	goto ck
cc:
	by = 17
	goto cf
bB:
	base.MemoryCopy(m, dC+dD+16, ah, g)
	goto bC
ca:
	bG = 24
	goto bF
bG:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if gB != 0 {
		aO = bJ
		goto bI
	}
	goto bH
bJ:
	bM = 10
	goto bL
bM:
	m.StepsLeft = b - 1
	gH = Fn5047(m, c+80, bO, 0)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gJ = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	dQ = dP
	dR = gJ
	goto bN
bO:
	base.MemoryCopy(m, dQ+dR+16, aO, bN)
	goto bP
bR:
	g9 = *(*int32)(unsafe.Add(a, _consts[98]))
	J = g9
	goto bU
bQ:
	if aR == 0 {
		goto cl
	}
	if o == 0 {
		goto cm
	}
	gP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dX = o
	bS = gP
cn:
	bT = bS + 27
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(bT) < uint32(gQ) {
		dZ = bT
		bV = dX
		d0 = bS
		goto co
	}
	bU = bT
cp:
	m.StepsLeft = b - 1
	gR = Fn5047(m, c+80, bU, 0)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gT = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	dZ = bU
	bV = dY
	d0 = gT
co:
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = dZ
	aS = bV + d0
	gU = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(aS)+39)) = gU
	hz = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(aS)+32)) = hz
	hA = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(aS)+24)) = hA
	hB = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(aS)+16)) = hB
	bW = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if bW != 0 {
		goto cq
	}
cr:
	bX = 0
cs:
	if bX != 0 {
		goto ct
	}
	bY = 8446984
cu:
	m.StepsLeft = b - 1
	aT = Fn18585(m, bY)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bZ != 0 {
		goto cv
	}
	b1 = aT
cw:
	m.StepsLeft = b - 1
	gX = Fn5047(m, c+80, b1, 0)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gZ = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	b2 = b1
	d3 = d2
	d4 = gZ
cx:
	if aT != 0 {
		goto cy
	}
cz:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = b2
	d6 = b2
	d7 = d5
	goto bS
cl:
	if o != 0 {
		goto cA
	}
	bQ = g
cB:
	m.StepsLeft = b - 1
	gM = Fn5047(m, c+80, bQ, 0)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gO = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	dU = dT
	bR = bQ
	dV = gO
cC:
	if g != 0 {
		goto cD
	}
cE:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = bR
	dX = dW
	bS = bR
	goto cn
cA:
	dS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bP = dS + g
	gL = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(bP) < uint32(gL) {
		dU = o
		bR = bP
		dV = dS
		goto cC
	}
	bQ = bP
	goto cB
cD:
	base.MemoryCopy(m, dU+dV+16, ah, g)
	goto cE
cm:
	bU = 27
	goto cp
cq:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if gV != 0 {
		bX = bW
		goto cs
	}
	goto cr
ct:
	bY = bX
	goto cu
cv:
	d1 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = d1 + aT
	gW = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(b0) < uint32(gW) {
		b2 = b0
		d3 = bZ
		d4 = d1
		goto cx
	}
	b1 = b0
	goto cw
cy:
	base.MemoryCopy(m, d3+d4+16, bY, aT)
	goto cz
bT:
	b5 = j
	goto O
P:
	m.StepsLeft = b - 1
	I = Fn5014(m, v&-8+24)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 94489280513
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(v) < uint32(d8) {
		goto cF
	}
	d9 = d8
cG:
	ea = d9 + 1
	if ea != 0 {
		goto cH
	}
cI:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if g7&64 != 0 {
		b4 = I
		goto Q
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g8 - 1
	b4 = I
	goto Q
cF:
	d9 = v
	goto cG
cH:
	eb = 16
	base.MemoryCopy(m, I+eb, j+eb, ea)
	goto cI
bV:
	hb = *(*int32)(unsafe.Add(a, uint32(ec)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+20))
	b6 = hc
	goto bW
bX:
	if N == 0 {
		B = 0
		goto bZ
	}
	ed = N
	goto bY
b0:
	ef = 3
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn4966(m, aJ)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn18598(m, z)
	a = m.M
	b = m.StepsLeft
	goto r
b5:
	m.StepsLeft = b - 1
	Fn18598(m, aK)
	a = m.M
	b = m.StepsLeft
	goto R
}
func Fn16828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ag, d, ah, e, w, ai, aj, x, j, y, ak, s, z, A, al int32
	var B, am, C, l, an, ao, t, D, c, E, ap, aq, ar, F, k, G int32
	var as, H, at, f, n, o, I, J, h, K, g, au, L, N, av, aw int32
	var O, P, Q, R, ax, ay, az, S, aA, aB, T, aC, aD, aE, aF, i int32
	var U, aG, aH, u, V, W, aI, aJ, X, aK, aL, v, Y, Z, aa, aM int32
	var aN, p, aO int32
	var ab, ac, aP, ad, ae, af, q int64
	r = 0
	ag = m.G0
	d = ag - 16
	m.G0 = d
	if l3 != 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	af = 56
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if al&8 != 0 {
		l = r
		q = af
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		l = r
		q = af
		goto c
	}
	m.StepsLeft = b - 1
	am = Fn18585(m, B)
	a = m.M
	b = m.StepsLeft
	C = am & 1073741823
	l = C + 1
	q = base.I64_extend_i32_u((C + 60) & 2147483640)
c:
	m.StepsLeft = b - 1
	an = Fn16258(m, l0, q)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	t = l
	D = r
	c = an
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	if c == 0 {
		goto g
	}
	E = 52
	if l2 == 0 {
		k = E
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if ap&2 != 0 {
		k = E
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aq != 0 {
		k = 16412
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ar != 0 {
		goto o
	}
	F = 65548
p:
	k = F
d:
	if 0 <= t {
		f = t
		goto e
	}
	G = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if as&8 != 0 {
		f = G
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		f = G
		goto e
	}
	m.StepsLeft = b - 1
	at = Fn18585(m, H)
	a = m.M
	b = m.StepsLeft
	f = at&1073741823 + 1
e:
	if l2 != 0 {
		goto q
	}
	o = 52
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I&16384 != 0 {
		goto r
	}
	J = o
s:
	if I&65536 != 0 {
		goto t
	}
	h = J
u:
	if h != 0 {
		goto v
	}
w:
	if 51 < uint32(h) {
		g = o
		goto b
	}
	K = 52 - h
	if K == 0 {
		g = o
		goto b
	}
	base.MemoryFill(m, c+h, int32(0), K)
	g = o
b:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = au&-134299649 | (k&81920 | D)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	if f != 0 {
		goto x
	}
	O = L
	P = g
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c + (P+7)&-8
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if (O|Q)&8454144 != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if Q&4096 != 0 {
		goto z
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if az != 146 {
		goto A
	}
	S = 0
B:
	m.StepsLeft = b - 1
	aA = Fn16847(m, l0, R, S)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	T = aA
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if aC&1 != 0 {
		goto D
	}
E:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l2 != 0 {
		goto F
	}
	if U == 178 {
		v = i
		goto h
	}
	if i == 0 {
		goto G
	}
	X = 0
	m.StepsLeft = b - 1
	aK = Fn16828(m, l0, i, X, X)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	v = aK
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Z == Y {
		p = Y
		goto f
	}
	aa = 0
	m.StepsLeft = b - 1
	aM = Fn16828(m, l0, Z, aa, aa)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	p = aM
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
g:
	if l3 != 0 {
		goto H
	}
I:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = -1
	D = 134217728
	c = ah
	goto n
m:
	e = l1
	ab = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w&131072 != 0 {
		j = 52
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ai != 0 {
		j = 28
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aj != 0 {
		goto K
	}
	x = 12
L:
	j = x
i:
	if w&2048 != 0 {
		s = j
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y == 0 {
		s = j
		goto j
	}
	m.StepsLeft = b - 1
	ak = Fn18585(m, y)
	a = m.M
	b = m.StepsLeft
	s = ak&1073741823 + j + 1
j:
	ac = base.I64_extend_i32_u((s + 7) & -8)
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z != 0 {
		goto M
	}
	ad = ac
N:
	ae = ad + ab
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != 0 {
		e = A
		ab = ae
		goto J
	}
	l = -1
	q = ae
	goto c
K:
	x = 28
	goto L
M:
	m.StepsLeft = b - 1
	aP = Fn17009(m, z)
	a = m.M
	b = m.StepsLeft
	ad = aP + ac
	goto N
a:
	m.StepsLeft = b
	return 0
o:
	F = 16412
	goto p
q:
	n = k & 60
	if n == 0 {
		g = n
		goto b
	}
	base.MemoryCopy(m, c, l1, n)
	g = n
	goto b
r:
	J = 28
	goto s
t:
	h = 12
	goto u
v:
	base.MemoryCopy(m, c, l1, h)
	goto w
x:
	N = c + g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	if f != 0 {
		goto O
	}
P:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = aw
	P = f + g
	goto y
O:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, N, av, f)
	goto P
z:
	m.StepsLeft = b - 1
	ax = Fn16846(m, l0, R, l2)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	T = ax
	goto C
A:
	S = l2
	goto B
D:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	m.StepsLeft = b - 1
	aE = Fn17004(m, l0, c, aD)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aE
	goto E
F:
	if U == 178 {
		u = i
		goto k
	}
	if i == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	aG = Fn16828(m, l0, i, 1, d+12)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	u = aG
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W == V {
		p = V
		goto f
	}
	m.StepsLeft = b - 1
	aI = Fn16828(m, l0, W, 1, d+12)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	p = aI
	goto f
Q:
	u = 0
	goto k
G:
	v = 0
	goto h
H:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aO
	goto I
}
func Fn16846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, A, e, d, i, j, c, B, C, D, E, F, G, H, k, I int32
	var J, l, K, L, N, n, O, P, o, Q, R, S, T, p, U, V int32
	var q, W, X, Y, Z, aa, r, s, g, t, h, ab, u, ac, v, w int32
	var ad, ae, x, af, ag, ah, y, ai, aj, z, ak int32
	_ = af
	f = 0
	A = m.G0
	e = A - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if l1 == f {
		goto b
	}
	d = l1
	i = f
	j = e
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	c = Fn16258(m, l0, 68)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	D = Fn16847(m, l0, C, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	F = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	G = Fn16959(m, l0, F, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	k = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if k != 0 {
		goto d
	}
	l = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	K = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	L = Fn16847(m, l0, K, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n != 0 {
		goto f
	}
	o = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	Q = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	R = Fn16847(m, l0, Q, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
	p = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if p != 0 {
		goto h
	}
	q = 0
i:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = q
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = b - 1
	Z = Fn17003(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Z
	s = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	if s != 0 {
		goto j
	}
	v = 0
k:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ad != 0 {
		goto l
	}
	y = w
m:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	if y&255 == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	m.StepsLeft = b - 1
	Fn16640(m, l0, c, 1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	m.G0 = e + 32
	m.StepsLeft = b
	return ak
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	I = Fn16828(m, l0, k, l2, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = I
	goto e
f:
	m.StepsLeft = b - 1
	O = Fn16828(m, l0, n, l2, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = O
	goto g
h:
	m.StepsLeft = b - 1
	U = Fn16828(m, l0, p, l2, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = U
	goto i
j:
	g = s
	t = e + 4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	h = Fn17004(m, l0, 0, g)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	if h == 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if u != 0 {
		g = u
		t = h + 36
		goto p
	}
q:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = ac
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	z = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if z != 0 {
		d = z
		i = c
		j = c + 44
		goto c
	}
	goto b
l:
	if w&255 != 0 {
		goto r
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 10784
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10785
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	m.StepsLeft = b - 1
	af = Fn16679(m, e+4, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	y = ah
	goto m
r:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	goto o
}
func Fn16847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, F, G, H, I, J, K, L, q, e, N, O, P, Q, i, j int32
	var f, z, g, k, h, d, R, S, r, T, l, U, V, s, t, A int32
	var n, o, u, v, W, w, X, Y, Z, aa, p, x, B, C, ab, ac int32
	var D, ad, y int32
	var E int64
	c = 0
	if l1 == c {
		y = c
		goto d
	}
	if l0 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if uint32(F) <= uint32(l1) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(G) <= uint32(l1) {
		q = 128
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(H) {
		goto b
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+318)))
	q = I
e:
	m.StepsLeft = b - 1
	e = Fn16258(m, l0, base.I64_extend_i32_s(q))
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e == 0 {
		y = c
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < Q {
		goto g
	}
h:
	y = e
d:
	m.StepsLeft = b
	return y
b:
	J = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		q = K
		goto e
	}
a:
	m.StepsLeft = b
	return 0
g:
	i = c
	j = c
	f = c
	z = c
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = e + j
	k = j + (l1 + 8)
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	if h == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	d = Fn16828(m, l0, h, l2, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = d
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(d == 0)|base.B2i32(S != 178) != 0 {
		n = i
		o = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r != 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if f != l {
		goto l
	}
	t = i
	A = f
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	n = t
	o = A
c:
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if v == u {
		x = u
		goto f
	}
	m.StepsLeft = b - 1
	W = Fn18585(m, v)
	a = m.M
	b = m.StepsLeft
	w = W + 1
	E = base.I64_extend_i32_u(w)
	if l0 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Z = Fn16244(m, E)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = Z
o:
	if p == 0 {
		x = u
		goto f
	}
	if w != 0 {
		goto p
	}
q:
	x = p
f:
	B = 12
	*(*int32)(unsafe.Add(a, uint32(g+B))) = x
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, uint32(g+C))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k+B)))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = ac
	D = z + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D < ad {
		i = n
		j = j + C
		f = o
		z = D
		goto i
	}
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 0
	n = i
	o = f
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	T = *(*int32)(unsafe.Add(a, uint32(h)+16))
	n = r
	o = T
	goto c
l:
	if l != 0 {
		goto r
	}
	s = 0
s:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	t = s
	A = l
	goto m
r:
	m.StepsLeft = b - 1
	U = Fn16828(m, l0, l, l2, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = U
	goto s
n:
	m.StepsLeft = b - 1
	X = Fn16258(m, l0, E)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = X
	goto o
p:
	base.MemoryCopy(m, p, v, w)
	goto q
}
func Fn16959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, an, h, ao, L, ap, i, N, e, O, c, aq, ar, as, at, au int32
	var av, P, aw, ax, ay, j, az, aA, aB, aC, aD, s, aE, aF, aG, t int32
	var aH, aI, aJ, aK, u, d, Q, R, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, S, a3, a4, k, a5, v int32
	var a6, w, a7, a8, a9, ba, l, f, n, T, x, bb, y, bc, bd, be int32
	var bf, o, z, A, bg, B, bh, bi, bj, bk, p, C, U, bl, V, D int32
	var E, bm, F, bn, bo, bp, bq, q, G, W, br, bs, bt, X, bu, Y int32
	var H, bv, bw, Z, r, bx, aa, I, by, bz, bA, ab, bB, bC, J, ac int32
	var ad, bD, K int32
	var ae, af, ag, ah, bE, ai, aj, ak, al, am, bF int64
	_, _, _ = aF, aX, aZ
	g = 0
	if l1 == g {
		K = g
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	h = Fn16258(m, l0, base.I64_extend_i32_u(an*48|8))
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if h == 0 {
		K = g
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ap {
		goto n
	}
o:
	K = h
d:
	m.StepsLeft = b
	return K
a:
	m.StepsLeft = b
	return 0
n:
	i = g
	N = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = h + i
	O = 20
	c = l1 + i
	aq = *(*int32)(unsafe.Add(a, uint32(c+O)))
	*(*int32)(unsafe.Add(a, uint32(e+O))) = aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	if ar&4 != 0 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+52)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+23))))
	if a5&1 != 0 {
		goto r
	}
	v = 0
	if k == v {
		f = v
		goto c
	}
	m.StepsLeft = b - 1
	a6 = Fn18585(m, k)
	a = m.M
	b = m.StepsLeft
	w = a6 + 1
	aj = base.I64_extend_i32_u(w)
	if l0 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	a9 = Fn16244(m, aj)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	l = a9
t:
	if l == 0 {
		f = v
		goto c
	}
	if w != 0 {
		goto u
	}
v:
	f = l
c:
	*(*int32)(unsafe.Add(a, uint32(e+52))) = f
	n = 0
	T = 8
	x = *(*int32)(unsafe.Add(a, uint32(c+T)))
	if x == n {
		z = n
		goto e
	}
	m.StepsLeft = b - 1
	bb = Fn18585(m, x)
	a = m.M
	b = m.StepsLeft
	y = bb + 1
	ak = base.I64_extend_i32_u(y)
	if l0 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	be = Fn16244(m, ak)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	o = be
x:
	if o == 0 {
		z = 0
		goto e
	}
	if y != 0 {
		goto y
	}
z:
	z = o
e:
	*(*int32)(unsafe.Add(a, uint32(e+T))) = z
	A = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if A == 0 {
		C = n
		goto f
	}
	m.StepsLeft = b - 1
	bg = Fn18585(m, A)
	a = m.M
	b = m.StepsLeft
	B = bg + 1
	al = base.I64_extend_i32_u(B)
	if l0 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	bj = Fn16244(m, al)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	p = bj
B:
	if p == 0 {
		C = n
		goto f
	}
	if B != 0 {
		goto C
	}
D:
	C = p
f:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = C
	U = 24
	bl = *(*int32)(unsafe.Add(a, uint32(c+U)))
	*(*int32)(unsafe.Add(a, uint32(e+U))) = bl
	V = int32(*(*uint16)(unsafe.Add(a, uint32(e+21))))
	if V&2 != 0 {
		goto E
	}
	if V&8 != 0 {
		goto F
	}
	X = 40
	bu = *(*int32)(unsafe.Add(a, uint32(c+X)))
	*(*int32)(unsafe.Add(a, uint32(e+X))) = bu
g:
	Y = 44
	H = *(*int32)(unsafe.Add(a, uint32(c+Y)))
	*(*int32)(unsafe.Add(a, uint32(e+Y))) = H
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e+22))))
	if bv&2 != 0 {
		goto G
	}
H:
	Z = 16
	r = *(*int32)(unsafe.Add(a, uint32(c+Z)))
	*(*int32)(unsafe.Add(a, uint32(e+Z))) = r
	if r != 0 {
		goto I
	}
J:
	aa = 48
	I = *(*int32)(unsafe.Add(a, uint32(c+aa)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+22))))
	if by&8 != 0 {
		goto K
	}
	ab = 0
	if I == ab {
		J = ab
		goto h
	}
	m.StepsLeft = b - 1
	bB = Fn16828(m, l0, I, l2, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	J = bB
h:
	*(*int32)(unsafe.Add(a, uint32(e+aa))) = J
	ac = 32
	bF = *(*int64)(unsafe.Add(a, uint32(c+ac)))
	*(*int64)(unsafe.Add(a, uint32(e+ac))) = bF
	ad = N + 1
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad < bD {
		i = i + 48
		N = ad
		goto p
	}
	goto o
q:
	if l0 != 0 {
		goto L
	}
	au = *(*int32)(unsafe.Add(a, _consts[104]))
	if au != 0 {
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	u = aJ
N:
	if u == 0 {
		goto b
	}
	d = u
i:
	Q = *(*int32)(unsafe.Add(a, uint32(c+52)))
	bE = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bE
	ai = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ai
	m.StepsLeft = b - 1
	R = Fn16846(m, l0, base.I32_wrap_i64(ai), l2)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		f = d
		goto c
	}
	if l0 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(aM) <= uint32(d) {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(aN) <= uint32(d) {
		goto O
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(d) < uint32(aP) {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
b:
	S = e + 21
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	a4 = a3 & 65531
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(a4)
	f = 0
	goto c
L:
	m.StepsLeft = b - 1
	as = Fn16258(m, l0, 16)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	u = as
	goto N
M:
	av = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	P = m.T0[av].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(ax) <= 15 {
		goto P
	}
Q:
	ae = *(*int64)(unsafe.Add(a, _consts[108]))
	if ae <= 0 {
		goto l
	}
	af = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	ag = base.I64_extend_i32_s(P)
	if ae-ag <= af {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = 0
l:
	ay = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	j = m.T0[ay].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[109]))
	s = aB + aD
	*(*int32)(unsafe.Add(a, _consts[109])) = s
	aE = *(*int32)(unsafe.Add(a, _consts[111]))
	if uint32(aE) < uint32(s) {
		goto S
	}
T:
	aF = 13710288
	aG = *(*int32)(unsafe.Add(a, _consts[112]))
	t = aG + 1
	*(*int32)(unsafe.Add(a, _consts[112])) = t
	aH = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(t) <= uint32(aH) {
		d = j
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = t
	d = j
	goto i
P:
	*(*int32)(unsafe.Add(a, _consts[107])) = 16
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[110])) = 1
	ah = *(*int64)(unsafe.Add(a, _consts[114]))
	if base.B2i32(ah == 0)|base.B2i32(af < ah-ag) != 0 {
		goto l
	}
	goto b
S:
	*(*int32)(unsafe.Add(a, _consts[111])) = s
	goto T
j:
	aT = *(*int32)(unsafe.Add(a, _consts[104]))
	if aT != 0 {
		goto U
	}
V:
	a1 = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
k:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if aR == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn16238(m, l0, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
O:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = d
	goto b
U:
	aU = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 13710252
	aY = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = aY - aV
	aZ = 13710288
	a0 = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = a0 - 1
	goto V
r:
	f = k
	goto c
s:
	m.StepsLeft = b - 1
	a7 = Fn16258(m, l0, aj)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	l = a7
	goto t
u:
	base.MemoryCopy(m, l, k, w)
	goto v
w:
	m.StepsLeft = b - 1
	bc = Fn16258(m, l0, ak)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	o = bc
	goto x
y:
	base.MemoryCopy(m, o, x, y)
	goto z
A:
	m.StepsLeft = b - 1
	bh = Fn16258(m, l0, al)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	p = bh
	goto B
C:
	base.MemoryCopy(m, p, A, B)
	goto D
E:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if E == D {
		G = D
		goto m
	}
	m.StepsLeft = b - 1
	bm = Fn18585(m, E)
	a = m.M
	b = m.StepsLeft
	F = bm + 1
	am = base.I64_extend_i32_u(F)
	if l0 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	bp = Fn16244(m, am)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	q = bp
X:
	if q == 0 {
		G = D
		goto m
	}
	if F != 0 {
		goto Y
	}
Z:
	G = q
m:
	*(*int32)(unsafe.Add(a, uint32(e+40))) = G
	goto g
W:
	m.StepsLeft = b - 1
	bn = Fn16258(m, l0, am)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	q = bn
	goto X
Y:
	base.MemoryCopy(m, q, E, F)
	goto Z
F:
	W = 40
	br = *(*int32)(unsafe.Add(a, uint32(c+W)))
	m.StepsLeft = b - 1
	bs = Fn16847(m, l0, br, l2)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+W))) = bs
	goto g
G:
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bw + 1
	goto H
I:
	bx = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = bx + 1
	goto J
K:
	m.StepsLeft = b - 1
	bz = Fn17007(m, l0, I)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	J = bz
	goto h
}
func Fn17003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, y, i, z, A, B, C, c, o, e, p, f, q, g, D, E int32
	var F, r, G, H, I, s, t, j, J, k, K, L, N, O, h, l int32
	var u, P, v, Q, n int32
	var w, x int64
	d = 0
	if l1 == d {
		n = d
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = y*24 + 12
	w = base.I64_extend_i32_u(i)
	if l0 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn16244(m, w)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
e:
	if c == 0 {
		n = d
		goto b
	}
	if i != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	if 0 < o {
		goto h
	}
i:
	n = c
b:
	m.StepsLeft = a
	return n
d:
	m.StepsLeft = a - 1
	z = Fn16258(m, l0, w)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		c = z
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	base.MemoryFill(m, c, int32(0), i)
	goto g
h:
	e = 0
	p = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = e + c
	q = 20
	g = l1 + e
	D = *(*int32)(unsafe.Add(b, uint32(g+q)))
	m.StepsLeft = a - 1
	E = Fn16846(m, l0, D, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f+q))) = E
	r = 16
	G = *(*int32)(unsafe.Add(b, uint32(g+r)))
	m.StepsLeft = a - 1
	H = Fn16847(m, l0, G, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f+r))) = H
	s = 12
	t = 0
	j = *(*int32)(unsafe.Add(b, uint32(g+s)))
	if j == t {
		l = t
		goto c
	}
	m.StepsLeft = a - 1
	J = Fn18585(m, j)
	b = m.M
	a = m.StepsLeft
	k = J + 1
	x = base.I64_extend_i32_u(k)
	if l0 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	N = Fn16244(m, x)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = N
l:
	if h == 0 {
		l = 0
		goto c
	}
	if k != 0 {
		goto m
	}
n:
	l = h
c:
	*(*int32)(unsafe.Add(b, uint32(f+s))) = l
	u = 32
	P = int32(*(*uint8)(unsafe.Add(b, uint32(g+u))))
	*(*uint8)(unsafe.Add(b, uint32(f+u))) = uint8(P)
	v = p + 1
	Q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v < Q {
		e = e + 24
		p = v
		goto j
	}
	goto i
k:
	m.StepsLeft = a - 1
	K = Fn16258(m, l0, x)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = K
	goto l
m:
	base.MemoryCopy(m, h, j, k)
	goto n
}
func Fn17004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, J, K, L, N, t, O, P, Q, f, R, S, T, U, V, i int32
	var W, X, Y, j, Z, aa, ab, ac, k, c, l, n, ad, o, ae, af int32
	var ag, ah, g, p, q, ai, r, aj, ak, al, am, h, s, u, v, an int32
	var ao, w, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, x int32
	var y, aC, aD, z, A, B, aE, aF, C, aG, e int32
	var D, E, F, G, H, I, aH int64
	_ = X
	d = 0
	if l2 == d {
		e = d
		goto b
	}
	if l0 != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[104]))
	if L != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = ab
i:
	if k == 0 {
		e = d
		goto b
	}
	c = k
c:
	l = 0
	base.MemoryFill(m, c, l, int32(100))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n == l {
		p = l
		goto d
	}
	m.StepsLeft = b - 1
	ad = Fn18585(m, n)
	a = m.M
	b = m.StepsLeft
	o = ad + 1
	H = base.I64_extend_i32_u(o)
	if l0 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ag = Fn16244(m, H)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = ag
k:
	if g == 0 {
		p = 0
		goto d
	}
	if o != 0 {
		goto l
	}
m:
	p = g
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if q == 0 {
		s = d
		goto e
	}
	m.StepsLeft = b - 1
	ai = Fn18585(m, q)
	a = m.M
	b = m.StepsLeft
	r = ai + 1
	I = base.I64_extend_i32_u(r)
	if l0 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	al = Fn16244(m, I)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = al
o:
	if h == 0 {
		s = d
		goto e
	}
	if r != 0 {
		goto p
	}
q:
	s = h
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	u = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if u != 0 {
		goto r
	}
	w = 0
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	ar = Fn16847(m, l0, aq, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	at = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	au = Fn16847(m, l0, at, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aw)
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+17)))
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+96)))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(aB)
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if x != 0 {
		goto t
	}
	z = 0
u:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if A != 0 {
		goto v
	}
	C = 0
w:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+19)))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aG)
	e = c
b:
	m.StepsLeft = b
	return e
g:
	m.StepsLeft = b - 1
	J = Fn16258(m, l0, 100)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		k = J
		goto i
	}
a:
	m.StepsLeft = b
	return 0
h:
	N = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	t = m.T0[N].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(P) <= 99 {
		goto x
	}
y:
	D = *(*int64)(unsafe.Add(a, _consts[108]))
	if D <= 0 {
		goto f
	}
	E = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	F = base.I64_extend_i32_s(t)
	if D-F <= E {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = 0
f:
	Q = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	f = m.T0[Q].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f == 0 {
		e = d
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[109]))
	i = T + V
	*(*int32)(unsafe.Add(a, _consts[109])) = i
	W = *(*int32)(unsafe.Add(a, _consts[111]))
	if uint32(W) < uint32(i) {
		goto A
	}
B:
	X = 13710288
	Y = *(*int32)(unsafe.Add(a, _consts[112]))
	j = Y + 1
	*(*int32)(unsafe.Add(a, _consts[112])) = j
	Z = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(j) <= uint32(Z) {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = j
	c = f
	goto c
x:
	*(*int32)(unsafe.Add(a, _consts[107])) = 100
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[110])) = 1
	G = *(*int64)(unsafe.Add(a, _consts[114]))
	if base.B2i32(G == 0)|base.B2i32(E < G-F) != 0 {
		goto f
	}
	e = d
	goto b
A:
	*(*int32)(unsafe.Add(a, _consts[111])) = i
	goto B
j:
	m.StepsLeft = b - 1
	ae = Fn16258(m, l0, H)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = ae
	goto k
l:
	base.MemoryCopy(m, g, n, o)
	goto m
n:
	m.StepsLeft = b - 1
	aj = Fn16258(m, l0, I)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = aj
	goto o
p:
	base.MemoryCopy(m, h, q, r)
	goto q
r:
	v = 0
	m.StepsLeft = b - 1
	an = Fn16828(m, l0, u, v, v)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = an
	goto s
t:
	y = 0
	m.StepsLeft = b - 1
	aC = Fn16828(m, l0, x, y, y)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	z = aC
	goto u
v:
	B = 0
	m.StepsLeft = b - 1
	aE = Fn16828(m, l0, A, B, B)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	C = aE
	goto w
}
func Fn17049(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, fg, aH, T, t, fh, cC, fi, fj, fk, fl, cD, fm, aq, U, cE int32
	var fn, aI, fo, cF, ad, ar, ae, fp, cG, fq, fr, fs, as, cH, cI, ft int32
	var fu, aJ, aK, cJ, cK, cL, cM, a9, cN, cO, cP, cQ, ba, bb, af, fv int32
	var fw, cR, at, cS, fx, cT, J, cU, fy, V, fz, cV, ag, fA, bc, cW int32
	var cX, C, cY, bd, be, bf, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, aL, db, dc, dd, de, bg, aM, bh, df, bi, aN, aO, dg, dh int32
	var di, dj, ah, dk, bj, bk, dl, dm, dn, do, bl, dp, dq, dr, aP, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, ds, W, ai, j, au int32
	var fB, fC, k, fD, av, d, D, fE, o, aw, aQ, dt, fF, l, fG, ax int32
	var fH, fI, du, dv, dw, dx, fJ, dy, dz, dA, fK, bO, dB, fL, u, v int32
	var fM, fN, x, X, y, fO, fP, e, fQ, dC, fR, fS, fT, fU, E, dD int32
	var dE, dF, fV, fW, fX, aR, dG, dH, dI, bP, dJ, dK, dL, dM, bQ, fY int32
	var dN, dO, aS, dP, dQ, dR, bR, dS, dT, dU, dV, bS, fZ, dW, bT, dX int32
	var dY, dZ, d0, d1, d2, d3, aT, d4, d5, d6, bU, d7, d8, d9, f0, ea int32
	var eb, ay, Y, Z, f1, f2, bV, K, F, bW, p, ec, f3, ed, f4, ee int32
	var bX, ef, eg, eh, ei, f5, f6, f7, ej, ek, f8, f9, ga, gb, gc, gd int32
	var bY, q, z, ge, gf, gg, el, em, en, L, aU, bZ, aV, az, b0, gh int32
	var eo, ep, eq, aW, aA, aj, er, b1, b2, es, et, gi, eu, aX, aB, ak int32
	var aY, ev, aZ, ew, ex, gj, f, g, h, i, ey, N, aC, al, am, G int32
	var b3, b4, an, a0, ez, ao, b5, b6, b7, b8, b9, ca, cb, eA, cc, eB int32
	var cd, ce, cf, cg, ch, eC, eD, eE, eF, eG, eH, ci, eI, eJ, a1, eK int32
	var O, eL, eM, eN, eO, eP, gk, gl, cj, ck, cl, eQ, eR, gm, c, cm int32
	var w, r, P, n, cn, gn, gp, gq, eS, gr, gs, gt, gu, gv, gw, gx int32
	var eT, gy, H, a2, Q, gz, gA, eU, gB, eV, eW, eX, eY, gC, gD, eZ int32
	var gE, gF, gG, gH, e0, gI, aa, R, e1, gJ, gK, e2, gL, gM, gN, gO int32
	var gP, gQ, gR, gS, gT, A, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, g8, g9, ha, s, ap, a3, hb, B, hc, hd, he, hf int32
	var hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, I int32
	var a4, aD, ab, ac, ht, e3, aE, aF, e4, co, hu, aG, a5, hv, cp, e5 int64
	var hw, cq, cr, e6, a6, cs, e7, ct, e8, cu, cv, cw, e9, a7, cx, fa int64
	var cy, fb, cz, fc, cA, fd, a8, cB, fe, ff, hx, hy, hz, hA, hB, hC int64
	var hD int64
	_, _, _, _ = g5, g7, hn, hp
	S = 0
	fg = m.G0
	aH = fg - 16
	m.G0 = aH
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if uint32(t) < 2 {
		J = 1
		goto l
	}
	if t == 2 {
		J = 5
		goto l
	}
	fh = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if fh != 0 {
		J = 1
		goto l
	}
	if uint32(t) < 4 {
		goto g
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if cC&16 != 0 {
		goto g
	}
	fi = *(*int32)(unsafe.Add(a, uint32(T)))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi)+123)))
	if fj&32 != 0 {
		goto g
	}
	fk = cC | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(fk)
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cD = fl + 8
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aq = fm
	U = S
	a4 = 1
	aD = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = cD + U*48
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+12)))
	if fn&34 != 0 {
		goto G
	}
	if aq != 0 {
		ad = aq
		goto r
	}
	at = 0
	aG = aD
h:
	cS = U + 1
	if cS != t {
		aq = at
		U = cS
		a4 = a4 << 1
		aD = aG
		goto F
	}
g:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if fx&32 != 0 {
		goto H
	}
	cT = 12
I:
	J = cT
l:
	if l1 == 0 {
		V = S
		goto s
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cU == 0 {
		V = S
		goto s
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cU)))
	V = fy
s:
	fz = *(*int32)(unsafe.Add(a, uint32(T)))
	cV = t << 2
	m.StepsLeft = b - 1
	ag = Fn16258(m, fz, base.I64_extend_i32_s((V+J*(cV+32))<<1))
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto b
	}
	if ag == 0 {
		I = aH
		goto c
	}
	bc = 1
	cW = V << (uint(bc) % 32)
	cX = J << 5
	C = ag + cX
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = a5
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = a5
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(C))) = a5
	cY = J<<(uint(bc)%32) | bc
	bd = ag + 24
	be = cX + C
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bf = cV + be
	cZ = 1
	c0 = cY - cZ
	if uint32(cZ) < uint32(c0) {
		cY = c0
		bd = bd + 32
		be = bf
		goto J
	}
	if V == 0 {
		goto K
	}
	if cW != 0 {
		goto L
	}
M:
	if t != 0 {
		goto N
	}
	c4 = V
O:
	*(*uint8)(unsafe.Add(a, uint32(C)+22)) = uint8(c4)
	c5 = 48
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(T)+16)))
	if c5 <= c6 {
		goto P
	}
	c7 = c6
Q:
	c8 = bf
	c9 = c7
R:
	*(*uint16)(unsafe.Add(a, uint32(C)+16)) = uint16(c9)
	if t == 0 {
		goto S
	}
	da = 10
	aL = 1
	db = J - aL
	dc = t - aL
	dd = l0
	de = l1
	bg = ag
	aM = ag
	bh = t
	df = S
	bi = C
	aN = aH
	aO = T
	dg = S
	dh = J
	di = V
	dj = c8
	ah = S
	dk = S
	bj = dc
	bk = aL
	dl = l1 - da
	dm = db & -2
	dn = db & aL
	do = base.B2i32(da < l1)
	bl = dc
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk <= 0 {
		goto U
	}
	dr = 0
	aP = dd
	bm = de
	bn = bg
	bo = aM
	bp = bh
	bq = df
	br = bi
	bs = aN
	bt = dr
	bu = bi
	bv = aO
	bw = dg
	bx = dh
	by = di
	bz = dj
	bA = ah
	bB = dk
	bC = bj
	bD = ah << 2
	bE = bk
	bF = dr
	bG = dl
	bH = dm
	bI = dn
	bJ = do
	bK = bl
	bL = bg + 84
	bM = ah & 65535
	bN = base.B2i32(ah == bl)
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aP)+60))
	if ds != 0 {
		goto W
	}
	N = aP
	aC = bm
	al = bn
	am = bo
	G = bp
	b3 = bq
	b4 = br
	an = bs
	a0 = bt
	ez = bu
	ao = bv
	b5 = bw
	b6 = bx
	b7 = by
	b8 = bz
	b9 = bA
	ca = bB
	cb = bC
	eA = bD
	cc = bE
	eB = bF
	cd = bG
	ce = bH
	cf = bI
	cg = bJ
	ch = bK
	eC = bL
	eD = bM
	eE = bN
X:
	eF = eB + 1
	if eF != cc {
		aP = N
		bm = aC
		bn = al
		bo = am
		bp = G
		bq = b3
		br = b4
		bs = an
		bt = a0
		bu = ez + 32
		bv = ao
		bw = b5
		bx = b6
		by = b7
		bz = b8
		bA = b9
		bB = ca
		bC = cb
		bD = eA
		bE = cc
		bF = eF
		bG = cd
		bH = ce
		bI = cf
		bJ = cg
		bK = ch
		bL = eC
		bM = eD
		bN = eE
		goto V
	}
	eG = 1
	eH = b9 + eG
	if eH != G {
		dd = N
		de = aC
		bg = b4
		aM = am
		bh = G
		df = b3
		bi = al
		aN = an
		aO = ao
		dg = b5
		dh = b6
		di = b7
		dj = b8
		ah = eH
		dk = ca
		bj = cb - eG
		bk = a0
		dl = cd
		dm = ce
		dn = cf
		do = cg
		bl = ch
		goto T
	}
	if a0 == 0 {
		s = am
		ap = an
		a3 = ao
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(al)+24))
	eJ = 0
	if G != 1 {
		goto Y
	}
	ck = eJ
Z:
	cl = N + 760 + ck*104
	eQ = *(*int32)(unsafe.Add(a, uint32(eI+ck<<2)))
	*(*int32)(unsafe.Add(a, uint32(cl)+88)) = eQ
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+16)))
	*(*uint8)(unsafe.Add(a, uint32(cl)+68)) = uint8(eR)
	gm = *(*int32)(unsafe.Add(a, uint32(ci+eR*48)+24))
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = gm
	c = N
	cm = aC
	w = al
	r = am
	P = G
	n = an
	cn = ao
t:
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+40)))
	if base.B2i32(cm == 0)|base.B2i32(gn&384 != 256) != 0 {
		goto n
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if gp != 0 {
		goto n
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eS = P - 1
	gr = *(*int32)(unsafe.Add(a, uint32(w)+24))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+eS<<2)))
	m.StepsLeft = b - 1
	gt = Fn17072(m, c, gq, w, 128, eS&65535, gs, n+8)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	if gt != gw {
		goto n
	}
	gx = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(gx)
n:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	gy = eT & 251
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(gy)
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H == 0 {
		goto i
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(w)+22)))
	*(*uint8)(unsafe.Add(a, uint32(c)+45)) = uint8(a2)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+40)))
	if Q&128 != 0 {
		goto aa
	}
	hB = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hB
	if a2 <= 0 {
		goto ab
	}
	e0 = 0
	if base.B2i32(P == e0)|(base.B2i32(Q&3 == e0)|base.B2i32(a2 != 1)) != 0 {
		aa = Q
		R = H
		goto d
	}
	gI = eT | 4
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(gI)
	aa = Q
	R = H
d:
	e1 = 0
	if base.B2i32(aa&512 == e1)|base.B2i32(P == e1) != 0 {
		goto i
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(R)))
	gK = int32(*(*int8)(unsafe.Add(a, uint32(c)+45)))
	if gJ != gK {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	e2 = P - 1
	gL = *(*int32)(unsafe.Add(a, uint32(w)+24))
	gM = *(*int32)(unsafe.Add(a, uint32(gL+e2<<2)))
	m.StepsLeft = b - 1
	gN = Fn17072(m, c, R, w, 0, e2, gM, n+8)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	if gN != gQ {
		goto i
	}
	hD = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hD
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	gS = gR | 8
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(gS)
i:
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(w)+16)))
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(gT)
	A = *(*int32)(unsafe.Add(a, uint32(cn)))
	if A == 0 {
		goto u
	}
	gU = *(*int32)(unsafe.Add(a, uint32(A)+364))
	if uint32(gU) <= uint32(r) {
		goto v
	}
	gV = *(*int32)(unsafe.Add(a, uint32(A)+356))
	if uint32(gV) <= uint32(r) {
		goto ac
	}
	gX = *(*int32)(unsafe.Add(a, uint32(A)+360))
	if uint32(r) < uint32(gX) {
		goto v
	}
	gY = *(*int32)(unsafe.Add(a, uint32(A)+344))
	*(*int32)(unsafe.Add(a, uint32(r))) = gY
	*(*int32)(unsafe.Add(a, uint32(A)+344)) = r
	I = n
c:
	m.G0 = I + 16
	m.StepsLeft = b
	return
r:
	ar = ad
	ae = 0
	ab = 0
	ac = aD
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	cG = cD + fp*48
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+12)))
	if fq&34 == 0 {
		goto ae
	}
	cI = ae
	e4 = ab
	co = ac
af:
	if cI < 3 {
		at = ad
		aG = co
		goto h
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	fu = ft | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(fu)
	aJ = ad
	aK = 32768
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+16)))
	if uint32(U) <= uint32(cJ) {
		goto ah
	}
	a9 = aK
ai:
	cN = *(*int32)(unsafe.Add(a, uint32(aJ)+56))
	if cN != 0 {
		aJ = cN
		aK = a9
		goto ag
	}
	cO = a9
aj:
	cP = 32767
	cQ = base.I32_extend16_s(cO) + 1
	if cP <= cQ {
		goto ak
	}
	ba = cQ
al:
	if ba <= -32768 {
		goto am
	}
	bb = ba
an:
	af = ad
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if hu&e4 == 0 {
		goto o
	}
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(af)+44)))
	if fv != 0 {
		goto o
	}
	fw = int32(*(*int16)(unsafe.Add(a, uint32(af)+20)))
	if base.I32_extend16_s(bb) <= fw {
		goto o
	}
	*(*uint16)(unsafe.Add(a, uint32(af)+20)) = uint16(bb)
o:
	cR = *(*int32)(unsafe.Add(a, uint32(af)+56))
	if cR != 0 {
		af = cR
		goto ao
	}
	at = ad
	aG = co
	goto h
G:
	if uint32(t) < uint32(U+3) {
		goto g
	}
	if aq == 0 {
		goto ap
	}
	aI = aq
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+16)))
	if uint32(U&255) < uint32(fo) {
		ad = aI
		goto r
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aI)+56))
	if cF != 0 {
		aI = cF
		goto aq
	}
	at = 0
	aG = aD
	goto h
ap:
	at = 0
	aG = aD
	goto h
ae:
	ht = *(*int64)(unsafe.Add(a, uint32(ar)))
	if ht&a4 == 0 {
		as = ae
		aE = ab
		aF = ac
		goto p
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	if e3&(ab|ac) != 0 {
		as = ae
		aE = ab
		aF = ac
		goto p
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	if fr == fs {
		goto ar
	}
	as = ae + 1
	aE = ab | e3
	aF = ac
p:
	cH = *(*int32)(unsafe.Add(a, uint32(ar)+56))
	if cH != 0 {
		ar = cH
		ae = as
		ab = aE
		ac = aF
		goto ad
	}
	cI = as
	e4 = aE
	co = aF
	goto af
ar:
	as = ae
	aE = ab
	aF = a4 | ac
	goto p
ah:
	if uint32(U) < uint32(cJ) {
		cO = aK
		goto aj
	}
	cK = int32(*(*int16)(unsafe.Add(a, uint32(aJ)+20)))
	cL = base.I32_extend16_s(aK)
	if cL < cK {
		goto as
	}
	cM = cL
at:
	a9 = cM
	goto ai
as:
	cM = cK
	goto at
ak:
	ba = cP
	goto al
am:
	bb = -32768
	goto an
H:
	cT = 18
	goto I
b:
	m.StepsLeft = b
	return
K:
	c1 = 48
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(T)+16)))
	if c1 <= c2 {
		goto au
	}
	c3 = c2
av:
	c8 = 0
	c9 = c3
	goto R
au:
	c3 = c1
	goto av
L:
	base.MemoryFill(m, bf, int32(0), cW)
	goto M
N:
	c4 = -1
	goto O
P:
	c7 = c5
	goto Q
m:
	m.StepsLeft = b - 1
	Fn16295(m, a3, 8557320, 0)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(a3)))
	if B == 0 {
		goto w
	}
	hc = *(*int32)(unsafe.Add(a, uint32(B)+364))
	if uint32(hc) <= uint32(s) {
		goto x
	}
	hd = *(*int32)(unsafe.Add(a, uint32(B)+356))
	if uint32(hd) <= uint32(s) {
		goto aw
	}
	hf = *(*int32)(unsafe.Add(a, uint32(B)+360))
	if uint32(s) < uint32(hf) {
		goto x
	}
	hg = *(*int32)(unsafe.Add(a, uint32(B)+344))
	*(*int32)(unsafe.Add(a, uint32(s))) = hg
	*(*int32)(unsafe.Add(a, uint32(B)+344)) = s
	I = ap
	goto c
S:
	c = l0
	cm = l1
	w = C
	r = ag
	P = t
	n = aH
	cn = T
	goto t
U:
	if ah+1 == bh {
		s = aM
		ap = aN
		a3 = aO
		goto m
	}
	dp = bj
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = dp - 1
	if dq != 0 {
		dp = dq
		goto ax
	}
	s = aM
	ap = aN
	a3 = aO
	goto m
W:
	W = aP
	ai = bm
	j = ds
	au = bn
	fB = bo
	fC = bp
	k = bq
	fD = br
	av = bs
	d = bt
	D = bu
	fE = bv
	o = bw
	aw = bx
	aQ = by
	dt = bz
	fF = bA
	l = bB
	fG = bC
	ax = bD
	fH = bE
	fI = bF
	du = bG
	dv = bH
	dw = bI
	dx = bJ
	fJ = bK
	dy = bL
	dz = bM
	dA = bN
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = *(*int64)(unsafe.Add(a, uint32(j)))
	cp = *(*int64)(unsafe.Add(a, uint32(D)))
	if hv&(cp^-1) != 0 {
		f = k
		g = d
		h = o
		i = l
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if e5&cp != 0 {
		f = k
		g = d
		h = o
		i = l
		goto a
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+41)))
	bO = int32(*(*int16)(unsafe.Add(a, uint32(D)+16)))
	if bO < 3 {
		goto az
	}
	dB = 0
aA:
	if dB != 0 {
		f = k
		g = d
		h = o
		i = l
		goto a
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(j)+20)))
	u = base.I32_extend16_s(bO + fL)
	v = int32(*(*int16)(unsafe.Add(a, uint32(j)+18)))
	if v == 0 {
		x = u
		goto e
	}
	if u <= v {
		goto aB
	}
	if v+49 < u {
		x = u
		goto e
	}
	if v+31 < u {
		goto aC
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(u-v)+uint32(_consts[116]))))
	x = u + fN
e:
	X = base.I32_extend16_s(x)
	y = int32(*(*int16)(unsafe.Add(a, uint32(D)+20)))
	if y <= X {
		goto aD
	}
	if X+49 < y {
		e = y
		goto f
	}
	if X+31 < y {
		goto aE
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(y-X)+uint32(_consts[116]))))
	e = y + fP
f:
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+22)))
	dC = int32(*(*int8)(unsafe.Add(a, uint32(D)+22)))
	if dC < 0 {
		goto aF
	}
	hw = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = hw
	E = dC
aG:
	dD = 0
	if base.B2i32(E < dD)|base.B2i32(aQ <= E) == dD {
		goto aH
	}
	K = e - 2
	F = e
j:
	bW = base.I32_extend16_s(fQ + bO)
	if 0 < d {
		goto aI
	}
aJ:
	f4 = base.B2i32(d < aw)
	if d < aw {
		bX = d
		goto y
	}
	if base.I32_extend16_s(k) < base.I32_extend16_s(F) {
		f = k
		g = d
		h = o
		i = l
		goto a
	}
	ee = 65535
	if F&ee != k&ee {
		bX = l
		goto y
	}
	if base.I32_extend16_s(o) <= base.I32_extend16_s(K) {
		f = k
		g = d
		h = o
		i = l
		goto a
	}
	bX = l
y:
	q = au + bX<<5
	z = f4 + d
k:
	hy = *(*int64)(unsafe.Add(a, uint32(j)+8))
	hz = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(q))) = hy | hz
	*(*uint8)(unsafe.Add(a, uint32(q)+22)) = uint8(E)
	*(*uint16)(unsafe.Add(a, uint32(q)+20)) = uint16(K)
	*(*uint16)(unsafe.Add(a, uint32(q)+18)) = uint16(F)
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(bW)
	hA = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = hA
	if ax != 0 {
		goto aK
	}
aL:
	gg = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(gg+ax))) = j
	if z < aw {
		f = k
		g = z
		h = o
		i = l
		goto a
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(au)+16)))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(au)+18)))
	if uint32(aw) < 2 {
		goto aM
	}
	en = 0
	L = dy
	aU = en
	bZ = en
	aV = el
	az = em
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(L-34))))
	if base.I32_extend16_s(az) < b0 {
		goto aO
	}
	eo = 65535
	if b0&eo != az&eo {
		aW = bZ
		aA = aV
		aj = az
		goto z
	}
	ep = int32(*(*int16)(unsafe.Add(a, uint32(L-32))))
	if ep <= base.I32_extend16_s(aV) {
		aW = bZ
		aA = aV
		aj = az
		goto z
	}
	eq = ep
aP:
	aW = aU + 1
	aA = eq
	aj = b0
z:
	er = 2
	b1 = aU + er
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(L-er))))
	if b2 <= base.I32_extend16_s(aj) {
		goto aQ
	}
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	eu = gi
aR:
	aX = b1
	aB = eu
	ak = b2
A:
	aY = L - -64
	if b1 != dv {
		L = aY
		aU = b1
		bZ = aX
		aV = aB
		az = ak
		goto aN
	}
	if dw == 0 {
		goto q
	}
	ev = aU + 3
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(aY-34))))
	if aZ <= base.I32_extend16_s(ak) {
		goto aS
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(aY-32))))
	f = aZ
	g = z
	h = gj
	i = ev
a:
	ey = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if ey != 0 {
		j = ey
		k = f
		d = g
		o = h
		l = i
		goto ay
	}
	N = W
	aC = ai
	al = au
	am = fB
	G = fC
	b3 = f
	b4 = fD
	an = av
	a0 = g
	ez = D
	ao = fE
	b5 = h
	b6 = aw
	b7 = aQ
	b8 = dt
	b9 = fF
	ca = i
	cb = fG
	eA = ax
	cc = fH
	eB = fI
	cd = du
	ce = dv
	cf = dw
	cg = dx
	ch = fJ
	eC = dy
	eD = dz
	eE = dA
	goto X
az:
	dB = fK & 64
	goto aA
aB:
	if u+49 < v {
		goto aT
	}
	if u+31 < v {
		goto aU
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(v-u)+uint32(_consts[116]))))
	x = v + fM
	goto e
aT:
	x = v
	goto e
aU:
	x = v + 1
	goto e
aC:
	x = u + 1
	goto e
aD:
	if y+49 < X {
		goto aV
	}
	if y+31 < X {
		goto aW
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(X-y)+uint32(_consts[116]))))
	e = x + fO
	goto f
aV:
	e = x
	goto f
aW:
	e = x + 1
	goto f
aE:
	e = y + 1
	goto f
aF:
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(W)+40)))
	m.StepsLeft = b - 1
	fT = Fn17072(m, W, fR, D, fS, dz, j, av+8)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto b
	}
	E = fT
	goto aG
aH:
	dE = dt + E<<1
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(dE))))
	if dF == 0 {
		goto aX
	}
	ay = dF
aY:
	Y = base.I32_extend16_s(e)
	Z = base.I32_extend16_s(ay)
	if Z <= Y {
		goto aZ
	}
	if Y+49 < Z {
		bV = ay
		goto B
	}
	if Y+31 < Z {
		goto a0
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z-Y)+uint32(_consts[116]))))
	bV = ay + f2
B:
	K = e
	F = bV + 3
	goto j
aX:
	fV = *(*int32)(unsafe.Add(a, uint32(W)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	aR = base.I32_div_s(fX+59, int32(30))
	cq = base.I64_extend_i32_s(aR)
	if 8 <= uint32(aR) {
		goto a1
	}
	if uint32(aR) < 2 {
		dN = 0
		goto a2
	}
	dL = 40
	ct = cq
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = ct << 1
	dM = dL - 10
	if uint64(ct) < 4 {
		dL = dM
		ct = e8
		goto a3
	}
	bQ = dM
	cu = e8
C:
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cu)&7<<1)+uint32(_consts[117]))))
	dN = bQ + fY - 10
a2:
	dO = dN + ai
	if E != 0 {
		goto a4
	}
	bT = dO
a5:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(W)+40)))
	if dX&16384 != 0 {
		goto a6
	}
	if int32(uint32(dX&256)>>8) != 0 {
		goto a7
	}
	d1 = ai
a8:
	if dx != 0 {
		goto a9
	}
	d2 = ai
ba:
	d3 = bT
	aT = d2
bb:
	if 11 <= base.I32_extend16_s(aT) {
		goto bc
	}
	ea = 0
bd:
	eb = ea + d3
	*(*uint16)(unsafe.Add(a, uint32(dE))) = uint16(eb)
	ay = eb
	goto aY
a1:
	dG = 40
	if 256 <= uint32(aR) {
		goto be
	}
	bP = dG
	a6 = cq
bf:
	if uint64(a6) < 16 {
		bQ = bP
		cu = a6
		goto C
	}
	dJ = bP
	cs = a6
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int64(uint64(cs) >> 1)
	dK = dJ + 10
	if 31 < uint64(cs) {
		dJ = dK
		cs = e7
		goto bg
	}
	bQ = dK
	cu = e7
	goto C
be:
	dH = dG
	cr = cq
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int64(uint64(cr) >> 4)
	dI = dH + 40
	if 4095 < uint64(cr) {
		dH = dI
		cr = e6
		goto bh
	}
	bP = dI
	a6 = e6
	goto bf
a4:
	aS = base.I32_div_s((aQ-E)*100, aQ)
	cv = base.I64_extend_i32_s(aS)
	if 8 <= uint32(aS) {
		goto bi
	}
	if uint32(aS) < 2 {
		dW = 65470
		goto bj
	}
	dU = 40
	cy = cv
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = cy << 1
	dV = dU - 10
	if uint64(cy) < 4 {
		dU = dV
		cy = fb
		goto bk
	}
	bS = dV
	cz = fb
D:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cz)&7<<1)+uint32(_consts[117]))))
	dW = bS + fZ - 76
bj:
	bT = dW + dO
	goto a5
bi:
	dP = 40
	if 256 <= uint32(aS) {
		goto bl
	}
	bR = dP
	a7 = cv
bm:
	if uint64(a7) < 16 {
		bS = bR
		cz = a7
		goto D
	}
	dS = bR
	cx = a7
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int64(uint64(cx) >> 1)
	dT = dS + 10
	if 31 < uint64(cx) {
		dS = dT
		cx = fa
		goto bn
	}
	bS = dT
	cz = fa
	goto D
bl:
	dQ = dP
	cw = cv
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int64(uint64(cw) >> 4)
	dR = dQ + 40
	if 4095 < uint64(cw) {
		dQ = dR
		cw = e9
		goto bo
	}
	bR = dR
	a7 = e9
	goto bm
a6:
	if E != 0 {
		goto bp
	}
	dY = 10
bq:
	dZ = int32(*(*int16)(unsafe.Add(a, uint32(W)+42)))
	if dZ < ai {
		goto br
	}
	d0 = ai
bs:
	d3 = bT + dY
	aT = d0
	goto bb
bp:
	dY = 16
	goto bq
br:
	d0 = dZ
	goto bs
a7:
	d1 = du
	goto a8
a9:
	d2 = d1
	goto ba
bc:
	fc = base.I64_extend_i32_u(aT) & 65535
	d4 = 40
	if 256 <= uint32(aT&65535) {
		goto bt
	}
	bU = d4
	a8 = fc
bu:
	if 16 <= uint64(a8) {
		goto bv
	}
	d9 = bU
	ff = a8
bw:
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(ff)&7<<1)+uint32(_consts[117]))))
	ea = d9 + f0 - 43
	goto bd
bt:
	d5 = d4
	cA = fc
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = int64(uint64(cA) >> 4)
	d6 = d5 + 40
	if 4095 < uint64(cA) {
		d5 = d6
		cA = fd
		goto bx
	}
	bU = d6
	a8 = fd
	goto bu
bv:
	d7 = bU
	cB = a8
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = d7 + 10
	fe = int64(uint64(cB) >> 1)
	if 31 < uint64(cB) {
		d7 = d8
		cB = fe
		goto by
	}
	d9 = d8
	ff = fe
	goto bw
aZ:
	if Z+49 < Y {
		bV = e
		goto B
	}
	if !(Z+31 < Y) {
		f1 = int32(*(*uint8)(unsafe.Add(a, uint32(Y-Z)+uint32(_consts[116]))))
		K = e
		F = e + f1 + 3
		goto j
	}
	K = e
	F = e + 4
	goto j
a0:
	K = e
	F = ay + 4
	goto j
bz:
	ef = int32(*(*int16)(unsafe.Add(a, uint32(p+18))))
	if ef < base.I32_extend16_s(F) {
		f = k
		g = d
		h = o
		i = l
		goto a
	}
	eg = 65535
	if ef&eg != F&eg {
		q = p
		z = d
		goto k
	}
	eh = int32(*(*int16)(unsafe.Add(a, uint32(p+16))))
	if eh < bW {
		f = k
		g = d
		h = o
		i = l
		goto a
	}
	if eh != bW {
		q = p
		z = d
		goto k
	}
	ei = p + 20
	f5 = int32(*(*int16)(unsafe.Add(a, uint32(ei))))
	if f5 < base.I32_extend16_s(K) {
		f = k
		g = d
		h = o
		i = l
		goto a
	}
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	if f6 != K&65535 {
		q = p
		z = d
		goto k
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(p+24)))
	ej = *(*int32)(unsafe.Add(a, uint32(f7+ax)))
	ek = 1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+41)))
	if f8&2 == 0 {
		bY = ek
		goto E
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+41)))
	if f9&2 == 0 {
		bY = ek
		goto E
	}
	ga = *(*int32)(unsafe.Add(a, uint32(j)+32))
	gb = int32(*(*int16)(unsafe.Add(a, uint32(ga)+48)))
	gc = *(*int32)(unsafe.Add(a, uint32(ej)+32))
	gd = int32(*(*int16)(unsafe.Add(a, uint32(gc)+48)))
	bY = base.B2i32(gd <= gb)
E:
	if bY != 0 {
		f = k
		g = d
		h = o
		i = l
		goto a
	}
	q = p
	z = d
	goto k
aI:
	p = au
	ec = d
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = *(*int64)(unsafe.Add(a, uint32(p)))
	if cp|e5 == hx {
		goto bB
	}
bC:
	ed = ec - 1
	if ed != 0 {
		p = p + 32
		ec = ed
		goto bA
	}
	goto aJ
bB:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(p+22))))
	if base.B2i32(0 <= base.I32_extend8_s(f3^E))|dA != 0 {
		goto bz
	}
	goto bC
aK:
	ge = *(*int32)(unsafe.Add(a, uint32(q)+24))
	gf = *(*int32)(unsafe.Add(a, uint32(D)+24))
	base.MemoryCopy(m, ge, gf, ax)
	goto aL
aM:
	f = em
	g = z
	h = el
	i = 0
	goto a
aO:
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(L-32))))
	eq = gh
	goto aP
aQ:
	es = 65535
	if b2&es != aj&es {
		aX = aW
		aB = aA
		ak = aj
		goto A
	}
	et = int32(*(*int16)(unsafe.Add(a, uint32(L))))
	if et <= base.I32_extend16_s(aA) {
		aX = aW
		aB = aA
		ak = aj
		goto A
	}
	eu = et
	goto aR
q:
	f = ak
	g = z
	h = aB
	i = aX
	goto a
aS:
	ew = 65535
	if aZ&ew != ak&ew {
		goto q
	}
	ex = int32(*(*int16)(unsafe.Add(a, uint32(aY-32))))
	if ex <= base.I32_extend16_s(aB) {
		goto q
	}
	f = aZ
	g = z
	h = ex
	i = ev
	goto a
Y:
	a1 = eI
	eK = eJ
	O = N
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(O+848))) = eL
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+16)))
	*(*uint8)(unsafe.Add(a, uint32(O+828))) = uint8(eM)
	eN = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	*(*int32)(unsafe.Add(a, uint32(O+952))) = eN
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+16)))
	*(*uint8)(unsafe.Add(a, uint32(O+932))) = uint8(eO)
	eP = 48
	gk = *(*int32)(unsafe.Add(a, uint32(ci+eM*eP)+24))
	*(*int32)(unsafe.Add(a, uint32(O+764))) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(ci+eO*eP)+24))
	*(*int32)(unsafe.Add(a, uint32(O+868))) = gl
	cj = eK + 2
	if G&254 != cj {
		a1 = a1 + 8
		eK = cj
		O = O + 208
		goto bD
	}
	if G&1 == 0 {
		c = N
		cm = aC
		w = al
		r = am
		P = G
		n = an
		cn = ao
		goto t
	}
	ck = cj
	goto Z
aa:
	gz = *(*int32)(unsafe.Add(a, uint32(H)))
	if gz != a2 {
		aa = Q
		R = H
		goto d
	}
	gA = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(gA)
	aa = Q
	R = H
	goto d
ab:
	eU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+45)) = uint8(eU)
	if P == eU {
		aa = Q
		R = H
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(w)+24))
	eV = P - 1
	eW = *(*int32)(unsafe.Add(a, uint32(gB+eV<<2)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+40))
	eY = 260
	if eX&4096|base.B2i32(eX&eY == eY) != 0 {
		aa = Q
		R = H
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	m.StepsLeft = b - 1
	gC = Fn17072(m, c, H, w, 2048, eV, eW, n+8)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if gC == gE {
		goto bE
	}
bF:
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+40)))
	aa = gH
	R = eZ
	goto d
bE:
	hC = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hC
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	gG = gF | 4
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(gG)
	goto bF
u:
	g1 = *(*int32)(unsafe.Add(a, _consts[104]))
	if g1 != 0 {
		goto bG
	}
bH:
	g9 = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	m.T0[g9].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto b
	}
	I = n
	goto c
v:
	gZ = *(*int32)(unsafe.Add(a, uint32(A)+536))
	if gZ == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn16238(m, A, r)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto b
	}
	I = n
	goto c
ac:
	gW = *(*int32)(unsafe.Add(a, uint32(A)+352))
	*(*int32)(unsafe.Add(a, uint32(r))) = gW
	*(*int32)(unsafe.Add(a, uint32(A)+352)) = r
	I = n
	goto c
bG:
	g2 = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	g3 = m.T0[g2].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto b
	}
	g5 = 13710252
	g6 = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = g6 - g3
	g7 = 13710288
	g8 = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = g8 - 1
	goto bH
w:
	hj = *(*int32)(unsafe.Add(a, _consts[104]))
	if hj != 0 {
		goto bI
	}
bJ:
	hr = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	m.T0[hr].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto b
	}
	I = ap
	goto c
x:
	hh = *(*int32)(unsafe.Add(a, uint32(B)+536))
	if hh == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn16238(m, B, s)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto b
	}
	I = ap
	goto c
aw:
	he = *(*int32)(unsafe.Add(a, uint32(B)+352))
	*(*int32)(unsafe.Add(a, uint32(s))) = he
	*(*int32)(unsafe.Add(a, uint32(B)+352)) = s
	I = ap
	goto c
bI:
	hk = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	hl = m.T0[hk].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto b
	}
	hn = 13710252
	ho = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = ho - hl
	hp = 13710288
	hq = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = hq - 1
	goto bJ
}
func Fn17095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cu, eN, i, eO, bd, eP, eQ, cv, ag, cw, cx, eR, bD, bE, eS, cy int32
	var cz, bF, cA, cB, cC, aM, eT, eU, cD, cE, eV, aW, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, bG, e7, e8, bH, cF, e9, be, cG, cH int32
	var cI, bI, cJ, cK, cL, fa, aX, cM, aY, cN, cO, k, j, d, l, c int32
	var h, r, g, s, t, f, p, z, n, o, q, u, D, A, v, w int32
	var x, E, F, G, H, I, J, aE, fb, fc, bJ, fd, fe, ff, aN, fg int32
	var cP, cQ, cR, fh, fi, fj, fk, cS, fl, fm, fn, fo, fp, fq, bf, cT int32
	var cU, bK, aZ, fr, bL, bM, cV, cW, cX, cY, bg, bN, cZ, bh, bO, fs int32
	var ft, fu, c0, bi, a0, bP, fv, fw, fx, c1, a1, a2, bQ, bR, c2, bj int32
	var bS, fy, fz, fA, c3, bk, bl, bm, c4, a3, c5, c6, c7, bT, c8, c9 int32
	var da, db, bU, fB, av, fC, fD, fE, dc, dd, de, bV, df, dg, dh, fF int32
	var di, dj, fG, fH, fI, dk, dl, dm, bW, bX, fJ, dn, do, fK, dp, fL int32
	var bn, dq, bo, dr, fM, ds, fN, dt, du, fO, bp, dv, fP, dw, dx, fQ int32
	var dy, fR, fS, bY, fT, dz, bq, fU, ah, bZ, b0, fV, fW, aO, K, fX int32
	var fY, dA, fZ, f0, dB, f1, b1, f2, dC, f3, f4, b2, b3, dD, f5, f6 int32
	var br, dE, dF, dG, dH, dI, dJ, dK, f7, f8, f9, b4, dL, b5, ga, dM int32
	var dN, gb, dO, gc, gd, ge, gf, dP, gg, gh, a4, gi, dQ, bs, gj, a5 int32
	var gk, dR, gl, b6, dS, gm, dT, gn, gp, gq, b7, b8, b9, dU, dV, gr int32
	var gs, dW, aw, ca, dX, bt, gt, gu, gv, gw, gx, dY, dZ, d0, gy, gz int32
	var d1, cb, gA, gB, gC, B, L, N, ae, aF, d2, gD, d3, gE, d4, d5 int32
	var gF, gG, gH, gI, gJ, d6, gK, gL, cc, d7, d8, bu, aG, bv, bw, ax int32
	var aH, d9, gM, ea, aP, eb, gN, gO, ec, cd, ed, ee, ef, eg, ce, eh int32
	var cf, cg, ch, ci, bx, aI, ei, ej, ek, el, gP, em, gQ, gR, gS, gT int32
	var a6, aJ, gU, gV, ay, aK, aA, gW, gX, aL, cj, gY, gZ, g0, g1, g2 int32
	var g3, g4, g5, en, eo, ck, g6, g7, g8, by, g9, ha, ep, hb, hc, eq int32
	var hd, he, hf, hg, hh, hi, hj, O, P, Q, R, S, T, ai, U, C int32
	var aj, ak, al, am, V, W, X, Y, an, Z, aa, ab, ac, ao, ap, aq int32
	var ar, as, at, er, hk, a7, aQ, aB, a8, az, e, au, af, aR, aS, aT int32
	var aU, aV, a9, ba, bb, es, hl, hm, hn, et, ho, hp, hq, eu, hr, hs int32
	var bz, ht, hu, hv, ev, hw, hx, ew, hy, hz, ex, hA, hB, ey, hC, hD int32
	var hE, aC, aD int32
	var ez, eA, cl, eB, bA, cm, eC, eD, y, eE, hF, hG, eF, hH, cn, co int64
	var eG, bB, cp, eH, cq, eI, cr, eJ, cs, eK, bC, ct, eL, eM, ad, bc int64
	_, _ = hi, hD
	cu = 0
	eN = m.G0
	i = eN - 96
	m.G0 = i
	eO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(bd)+40))
	if eP != 0 {
		goto F
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bd)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(cw)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	eR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = eR
	bD = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	if bD&32 != 0 {
		goto G
	}
	bE = 447
H:
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+55)))
	if eS&4 != 0 {
		goto I
	}
	cy = bE
J:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cy
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+22)))
	ez = *(*int64)(unsafe.Add(a, uint32(ag)))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+44)))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+46)))
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+28)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+26)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+24)))
	eT = 257
	*(*uint16)(unsafe.Add(a, uint32(i)+25)) = uint16(eT)
	eU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(eU+aM<<1))))
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(cE)+32)))
	if cD == eV {
		bG = 65535
		goto k
	}
	aW = base.I32_extend16_s(cD)
	if 0 <= aW {
		goto K
	}
	if aW != -2 {
		bG = aW
		goto k
	}
	e0 = 65534
	*(*uint16)(unsafe.Add(a, uint32(i)+72)) = uint16(e0)
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+aM<<4)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+aM<<2)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e4
	m.StepsLeft = b - 1
	e5 = Fn17044(m, i)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	bH = e5
L:
	cF = 0
	*(*uint16)(unsafe.Add(a, uint32(ag)+18)) = uint16(cF)
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	be = int32(*(*int16)(unsafe.Add(a, uint32(e9))))
	if 11 <= be {
		goto M
	}
	aX = cu
N:
	cM = bF + 1
	if bH == 0 {
		a7 = l0
		aQ = l1
		aB = l2
		a8 = l3
		az = cF
		e = ag
		au = aM
		af = i
		aR = cv
		aS = bF
		aT = cz
		aU = bD
		aV = cA
		a9 = cB
		ba = cC
		bb = cM
		bc = ez
		goto i
	}
	aY = base.I32_extend16_s(aX)
	cN = 31
	cO = 49
	k = l0
	j = l1
	d = l2
	l = l3
	c = ag
	h = bH
	r = 0
	g = aM
	s = i
	t = cu
	f = bd
	p = aY
	z = aX
	n = cv
	o = bF
	q = cz
	u = bD
	D = be
	A = cA
	v = cB
	w = cC
	x = cM
	E = aX + 1
	F = aX & 65535
	G = aY + cN
	H = aY + cO
	I = aY - cN
	J = aY - cO
	y = ez
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(h)+12)))
	if aE != 256 {
		goto P
	}
Q:
	fc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = int32(*(*int16)(unsafe.Add(a, uint32(fc+g<<1))))
	if 0 <= bJ {
		goto R
	}
	if bJ != -1 {
		goto l
	}
	O = k
	P = j
	Q = d
	R = l
	S = 0
	T = c
	ai = r
	U = g
	C = s
	aj = t
	ak = f
	al = p
	am = z
	V = n
	W = o
	X = q
	Y = u
	an = D
	Z = A
	aa = v
	ab = w
	ac = x
	ao = E
	ap = F
	aq = G
	ar = H
	as = I
	at = J
	ad = y
b:
	m.StepsLeft = b - 1
	er = Fn17043(m, C)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	if S != 0 {
		a7 = O
		aQ = P
		aB = Q
		a8 = R
		az = S
		e = T
		au = U
		af = C
		aR = V
		aS = W
		aT = X
		aU = Y
		aV = Z
		a9 = aa
		ba = ab
		bb = ac
		bc = ad
		goto i
	}
	if er != 0 {
		k = O
		j = P
		d = Q
		l = R
		c = T
		h = er
		r = ai
		g = U
		s = C
		t = aj
		f = ak
		p = al
		z = am
		n = V
		o = W
		q = X
		u = Y
		D = an
		A = Z
		v = aa
		w = ab
		x = ac
		E = ao
		F = ap
		G = aq
		H = ar
		I = as
		J = at
		y = ad
		goto O
	}
	a7 = O
	aQ = P
	aB = Q
	a8 = R
	az = S
	e = T
	au = U
	af = C
	aR = V
	aS = W
	aT = X
	aU = Y
	aV = Z
	a9 = aa
	ba = ab
	bb = ac
	bc = ad
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+46)) = uint16(aV)
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(a9)
	*(*uint16)(unsafe.Add(a, uint32(e)+26)) = uint16(ba)
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(au)
	*(*int64)(unsafe.Add(a, uint32(e))) = bc
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aU
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(aS)
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(aT)
	if au != aV {
		aC = az
		aD = af
		goto d
	}
	es = au + 1
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+50)))
	if base.B2i32(au != aS)|base.B2i32(uint32(hl) <= uint32(es)) != 0 {
		aC = az
		aD = af
		goto d
	}
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+55)))
	if hm&192 != 128 {
		aC = az
		aD = af
		goto d
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+121)))
	if hn&64 != 0 {
		aC = az
		aD = af
		goto d
	}
	et = es << 1
	ho = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	hp = int32(*(*int16)(unsafe.Add(a, uint32(et+ho))))
	if hp < 42 {
		aC = az
		aD = af
		goto d
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+15)))
	if hq&4 != 0 {
		aC = az
		aD = af
		goto d
	}
	m.StepsLeft = b - 1
	eu = Fn17076(m, aR, e, bb)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if eu != 0 {
		aC = eu
		aD = af
		goto d
	}
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	bz = 1
	ht = hs + bz
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(ht)
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(e)+46)))
	hv = hu + bz
	*(*uint16)(unsafe.Add(a, uint32(e)+46)) = uint16(hv)
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(e)+44)))
	hw = ev + bz
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(hw)
	hx = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = hx | 32768
	ew = 0
	hy = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(hy+ev<<2))) = ew
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	ex = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(ex+au<<(uint(bz)%32)))))
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(et+ex))))
	ey = hA - hB
	hC = hz - ey
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(hC)
	m.StepsLeft = b - 1
	hD = Fn17095(m, a7, aQ, aB, base.I32_extend16_s(a8+ey+5))
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+46)) = uint16(au)
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(au)
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aU
	aC = ew
	aD = af
d:
	m.G0 = aD + 96
	m.StepsLeft = b
	return aC
F:
	eQ = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	aC = eQ
	aD = i
	goto d
G:
	bE = 24
	goto H
I:
	cy = bE & 387
	goto J
k:
	*(*uint16)(unsafe.Add(a, uint32(i)+72)) = uint16(bG)
	m.StepsLeft = b - 1
	e7 = Fn17043(m, i)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	bH = e7
	goto L
K:
	eW = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(eW+aW*12)+5)))
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(eX)
	eY = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY+aM<<2)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = eZ
	bG = aW
	goto k
a:
	m.StepsLeft = b
	return 0
M:
	eA = base.I64_extend_i32_u(be) & 65535
	cG = 40
	if 256 <= uint32(be) {
		goto S
	}
	bI = cG
	bA = eA
T:
	if 16 <= uint64(bA) {
		goto U
	}
	cL = bI
	eD = bA
V:
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(eD)&7<<1)+uint32(_consts[117]))))
	aX = cL + fa - 43
	goto N
S:
	cH = cG
	cl = eA
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = int64(uint64(cl) >> 4)
	cI = cH + 40
	if 4095 < uint64(cl) {
		cH = cI
		cl = eB
		goto W
	}
	bI = cI
	bA = eB
	goto T
U:
	cJ = bI
	cm = bA
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = int64(uint64(cm) >> 1)
	cK = cJ + 10
	if 31 < uint64(cm) {
		cJ = cK
		cm = eC
		goto X
	}
	cL = cK
	eD = eC
	goto V
l:
	aN = 0
	eE = *(*int64)(unsafe.Add(a, uint32(c)+8))
	hF = *(*int64)(unsafe.Add(a, uint32(h)+32))
	if eE&hF != 0 {
		O = k
		P = j
		Q = d
		R = l
		S = aN
		T = c
		ai = r
		U = g
		C = s
		aj = t
		ak = f
		al = p
		am = z
		V = n
		W = o
		X = q
		Y = u
		an = D
		Z = A
		aa = v
		ab = w
		ac = x
		ao = E
		ap = F
		aq = G
		ar = H
		as = I
		at = J
		ad = y
		goto b
	}
	if aE == 16 {
		goto Y
	}
Z:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if cP&88 == 0 {
		goto s
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if cR&3 == 0 {
		O = k
		P = j
		Q = d
		R = l
		S = aN
		T = c
		ai = r
		U = g
		C = s
		aj = t
		ak = f
		al = p
		am = z
		V = n
		W = o
		X = q
		Y = u
		an = D
		Z = A
		aa = v
		ab = w
		ac = x
		ao = E
		ap = F
		aq = G
		ar = H
		as = I
		at = J
		ad = y
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cQ)+36))
	fi = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if fh != fi {
		O = k
		P = j
		Q = d
		R = l
		S = aN
		T = c
		ai = r
		U = g
		C = s
		aj = t
		ak = f
		al = p
		am = z
		V = n
		W = o
		X = q
		Y = u
		an = D
		Z = A
		aa = v
		ab = w
		ac = x
		ao = E
		ap = F
		aq = G
		ar = H
		as = I
		at = J
		ad = y
		goto b
	}
	if cP&24 == 0 {
		goto s
	}
	if cR&2 != 0 {
		O = k
		P = j
		Q = d
		R = l
		S = aN
		T = c
		ai = r
		U = g
		C = s
		aj = t
		ak = f
		al = p
		am = z
		V = n
		W = o
		X = q
		Y = u
		an = D
		Z = A
		aa = v
		ab = w
		ac = x
		ao = E
		ap = F
		aq = G
		ar = H
		as = I
		at = J
		ad = y
		goto b
	}
s:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+54)))
	if fj != 0 {
		goto aa
	}
ab:
	cS = 1
ac:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	fm = cS | fl
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(fm)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(g)
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+48)))
	if uint32(fn) <= uint32(o) {
		goto ad
	}
	bf = o
	eF = eE
ae:
	cT = 1
	cU = bf + cT
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(cU)
	bK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(bK+bf<<2))) = h
	hH = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = (hH | y) & (eF ^ -1)
	if aE&cT != 0 {
		goto af
	}
	if aE&130 != 0 {
		goto ag
	}
	if aE&256 != 0 {
		goto ah
	}
	du = 1
	fO = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if dv == 176 {
		goto ai
	}
	dw = dv
aj:
	dx = dw & 255
	if dx != 177 {
		goto ak
	}
	dy = bp
al:
	fR = *(*int32)(unsafe.Add(a, uint32(dy)+20))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	bY = fS
am:
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+52)))
	dz = fT - g
	if bY < dz {
		goto an
	}
	bq = dz
ao:
	if bq < 2 {
		aw = du
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ah = du
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = ah << 4
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	fV = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(bZ+fW)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(K)+5)))
	if fX&16 != 0 {
		goto aq
	}
	dA = K
ar:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if fZ != 168 {
		aw = ah
		goto c
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	if f0 != fU {
		aw = ah
		goto c
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+32)))
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = ah + g
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(f1+b1<<1))))
	if dB != f2 {
		aw = ah
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(dC+b1))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(g+dC))))
	if f3 != f4 {
		aw = ah
		goto c
	}
	b2 = base.I32_extend16_s(dB)
	m.StepsLeft = b - 1
	b3 = Fn16909(m, aO)
	a = m.M
	b = m.StepsLeft
	dD = 65
	f5 = *(*int32)(unsafe.Add(a, uint32(dA)+20))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+bZ)+8))
	m.StepsLeft = b - 1
	br = Fn16909(m, f6)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(b3 < dD)|base.B2i32(br < dD) == 0 {
		goto as
	}
	if br < 65 {
		goto at
	}
	dH = br
au:
	dI = dH | 64
av:
	dJ = 68
	if b2 < 0 {
		b4 = dJ
		goto t
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f7 = int32(*(*int16)(unsafe.Add(a, uint32(dK)+34)))
	if f7 <= b2 {
		b4 = dJ
		goto t
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8+b2*12)+5)))
	b4 = f9
t:
	dL = 255
	if dI&dL != b4&dL {
		aw = ah
		goto c
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if b5 == 139 {
		a4 = K
		goto m
	}
	if b5 == 176 {
		goto aw
	}
	dM = b5
ax:
	dN = dM & 255
	if dN != 177 {
		goto ay
	}
	dO = K
az:
	gc = *(*int32)(unsafe.Add(a, uint32(dO)+20))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if gd < 2 {
		a4 = K
		goto m
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	if ge == 139 {
		goto aA
	}
	dP = K
aB:
	gg = *(*int32)(unsafe.Add(a, uint32(dP)+20))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+bZ)+8))
	a4 = gh
m:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+5)))
	dQ = gi & 4
	if dQ != 0 {
		goto aC
	}
	bs = aO
aD:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+5)))
	if gj&2 != 0 {
		goto aE
	}
	if dQ != 0 {
		goto aF
	}
	a5 = a4
aG:
	if a5 != 0 {
		goto aH
	}
aI:
	m.StepsLeft = b - 1
	dR = Fn16431(m, f, bs)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	if dR != 0 {
		dT = dR
		goto aJ
	}
	b6 = a5
u:
	m.StepsLeft = b - 1
	dS = Fn16431(m, f, b6)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	if dS == 0 {
		aw = ah
		goto c
	}
	dT = dS
aJ:
	gn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+b1<<2)))
	gq = *(*int32)(unsafe.Add(a, uint32(dT)))
	b7 = gp
	b8 = gq
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if b9 == dU {
		goto aL
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[118]))))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[118]))))
	if gr != gs {
		aw = ah
		goto c
	}
aM:
	dW = 1
	b7 = b7 + dW
	b8 = b8 + dW
	goto aK
P:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if fb&128 == 0 {
		goto l
	}
	goto Q
R:
	fd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe+bJ*12)+4)))
	if ff&15 == 0 {
		goto l
	}
	O = k
	P = j
	Q = d
	R = l
	S = 0
	T = c
	ai = r
	U = g
	C = s
	aj = t
	ak = f
	al = p
	am = z
	V = n
	W = o
	X = q
	Y = u
	an = D
	Z = A
	aa = v
	ab = w
	ac = x
	ao = E
	ap = F
	aq = G
	ar = H
	as = I
	at = J
	ad = y
	goto b
Y:
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	if fg&256 != 0 {
		O = k
		P = j
		Q = d
		R = l
		S = aN
		T = c
		ai = r
		U = g
		C = s
		aj = t
		ak = f
		al = p
		am = z
		V = n
		W = o
		X = q
		Y = u
		an = D
		Z = A
		aa = v
		ab = w
		ac = x
		ao = E
		ap = F
		aq = G
		ar = H
		as = I
		at = J
		ad = y
		goto b
	}
	goto Z
aa:
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	if fk-1 == g {
		cS = 2
		goto ac
	}
	goto ab
ad:
	m.StepsLeft = b - 1
	fo = Fn17076(m, n, c, x)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if fo != 0 {
		a7 = k
		aQ = j
		aB = d
		a8 = l
		az = aN
		e = c
		au = g
		af = s
		aR = n
		aS = o
		aT = q
		aU = u
		aV = A
		a9 = v
		ba = w
		bb = x
		bc = y
		goto i
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	hG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bf = fq
	eF = hG
	goto ae
v:
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+55)))
	em = 3
	if gP&em == em {
		goto aN
	}
	gQ = int32(*(*int16)(unsafe.Add(a, uint32(d)+48)))
	gR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gS = int32(*(*int16)(unsafe.Add(a, uint32(gR)+40)))
	gT = base.I32_div_s(gQ*15, gS)
	a6 = gT + aI&65535 + 1
aO:
	aJ = base.I32_extend16_s(a6)
	if aJ <= p {
		goto aP
	}
	if H < aJ {
		ay = a6
		goto g
	}
	if G < aJ {
		goto aQ
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aJ-p)+uint32(_consts[116]))))
	ay = a6 + gV
g:
	if ek&67109184 != 0 {
		aL = ay
		goto f
	}
	aK = base.I32_extend16_s(ay)
	aA = base.I32_extend16_s(aI + 16)
	if aA <= aK {
		goto aR
	}
	if aK+49 < aA {
		goto aS
	}
	if aK+31 < aA {
		goto aT
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(aA-aK)+uint32(_consts[116]))))
	aL = aA + gX
f:
	cj = l + ej
	gY = aI + cj
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(gY)
	gZ = aL + cj
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(gZ)
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	Fn17094(m, g0, c, D)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	if g2&4 != 0 {
		goto aU
	}
aV:
	m.StepsLeft = b - 1
	g4 = Fn17092(m, k, c)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if en&2 != 0 {
		goto aW
	}
	eo = aI
aX:
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(eo)
	if en&16 != 0 {
		goto n
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+52)))
	if uint32(g6) <= uint32(ck) {
		goto n
	}
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	if uint32(g7) <= uint32(ck) {
		goto aY
	}
aZ:
	if uint32(ck) < 4 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	g9 = *(*int32)(unsafe.Add(a, uint32(by)+304))
	if g9 != 0 {
		goto a0
	}
a1:
	ep = *(*int32)(unsafe.Add(a, uint32(by)+380))
	if ep == 0 {
		goto o
	}
	hb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if hb == 9 {
		goto w
	}
	hc = *(*int32)(unsafe.Add(a, uint32(f)+104))
	eq = hc + 1
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = eq
	hd = *(*int32)(unsafe.Add(a, uint32(by)+388))
	if uint32(eq) < uint32(hd) {
		goto o
	}
	he = *(*int32)(unsafe.Add(a, uint32(by)+384))
	m.StepsLeft = b - 1
	hf = m.T0[ep].(func(*base.Module, int32) int32)(m, he)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if hf == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 9
	hh = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = hh + 1
w:
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 0
o:
	m.StepsLeft = b - 1
	hi = Fn17095(m, k, j, d, base.I32_extend16_s(cj))
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(q)
	O = k
	P = j
	Q = d
	R = l
	S = g4
	T = c
	ai = ei
	U = g
	C = s
	aj = el
	ak = f
	al = p
	am = z
	V = n
	W = o
	X = q
	Y = u
	an = D
	Z = A
	aa = v
	ab = w
	ac = x
	ao = E
	ap = F
	aq = G
	ar = H
	as = I
	at = J
	ad = y
	goto b
p:
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(bx)
	aI = bx
	ei = cf
	ej = cg
	ek = ch
	el = ci
	goto v
j:
	if ax == 0 {
		aP = aH
		goto x
	}
	d9 = int32(*(*int16)(unsafe.Add(a, uint32(ax)+8)))
	if d9 <= 0 {
		goto a2
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+10)))
	if gM&128 != 0 {
		goto a3
	}
	ea = aH - 20
a4:
	aP = ea
x:
	eb = 0
	if base.B2i32(aG == eb)|base.B2i32(ax == eb) != 0 {
		cd = aP
		goto y
	}
	gN = int32(*(*int16)(unsafe.Add(a, uint32(aG)+8)))
	if gN <= 0 {
		cd = aP
		goto y
	}
	gO = int32(*(*int16)(unsafe.Add(a, uint32(ax)+8)))
	if 0 < gO {
		goto a5
	}
	ec = aP
a6:
	cd = ec
y:
	ed = 0
	ee = base.I32_extend16_s(bu) - base.B2i32(aG != ed) - base.B2i32(ax != ed)
	ef = 10
	eg = base.I32_extend16_s(cd)
	if eg <= ef {
		goto a7
	}
	ce = eg
a8:
	if ee < ce {
		goto a9
	}
	eh = ce
ba:
	cf = aG
	cg = bv
	ch = bw
	ci = ax
	bx = eh
	goto p
bb:
	d7 = 0
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	bu = d8
	aG = d7
	bv = d7
	bw = cb
	ax = h
	aH = d8
	goto j
e:
	if N&2 != 0 {
		goto bc
	}
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	d4 = gE + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(d4)
	d5 = int32(*(*int16)(unsafe.Add(a, uint32(h)+8)))
	if 0 < d5 {
		goto z
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gG = int32(*(*int16)(unsafe.Add(a, uint32(gF+g<<1))))
	if gG < 0 {
		goto z
	}
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	cf = B
	cg = L
	ch = N
	ci = ae
	bx = gH + (d5 - L)
	goto p
af:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+5)))
	if fr&16 != 0 {
		goto bd
	}
	bm = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	if c4 == bm {
		av = bm
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if a3 == 0 {
		av = bm
		goto h
	}
	cn = base.I64_extend_i32_s(a3)
	if 8 <= uint32(a3) {
		goto be
	}
	if a3 == 1 {
		av = bm
		goto h
	}
	da = 40
	cq = cn
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = cq << 1
	db = da - 10
	if uint64(cq) < 4 {
		da = db
		cq = eI
		goto bf
	}
	bU = db
	cr = eI
A:
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cr)&7<<1)+uint32(_consts[117]))))
	av = base.I32_extend16_s(bU + fB - 10)
h:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	if base.B2i32(fC&128 == 0)|base.B2i32(p < 10) != 0 {
		goto B
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(fD+g<<1))))
	if 11 <= av {
		goto bg
	}
	di = 0
bh:
	if (di+(fE-(av+F))+10)&32768 == 0 {
		goto B
	}
	dj = 0
	if 1 < l {
		O = k
		P = j
		Q = d
		R = l
		S = dj
		T = c
		ai = r
		U = g
		C = s
		aj = t
		ak = f
		al = p
		am = z
		V = n
		W = o
		X = q
		Y = u
		an = D
		Z = A
		aa = v
		ab = w
		ac = x
		ao = E
		ap = F
		aq = G
		ar = H
		as = I
		at = J
		ad = y
		goto b
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+122)))
	if fG&2 != 0 {
		O = k
		P = j
		Q = d
		R = l
		S = dj
		T = c
		ai = r
		U = g
		C = s
		aj = t
		ak = f
		al = p
		am = z
		V = n
		W = o
		X = q
		Y = u
		an = D
		Z = A
		aa = v
		ab = w
		ac = x
		ao = E
		ap = F
		aq = G
		ar = H
		as = I
		at = J
		ad = y
		goto b
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fH | 1048576
B:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dk = fI | 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dk
	B = r
	L = av
	N = dk
	ae = t
	goto e
bd:
	bL = 46
	bM = cU & 65535
	if uint32(bM) < 2 {
		av = bL
		goto h
	}
	if bM == 2 {
		goto bi
	}
	cW = 1
	cX = bM - cW
	cY = 0
	bg = bK
	bN = bL
	cZ = cY
	bh = cY
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bO == 0 {
		bi = bN
		a0 = bh
		goto C
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bO)))
	if fs != aZ {
		bi = bN
		a0 = bh
		goto C
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bO)+28))
	fu = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if ft == fu {
		goto bk
	}
	c0 = bh
bl:
	bi = 0
	a0 = c0
C:
	bP = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	if bP == 0 {
		a1 = bi
		a2 = a0
		goto D
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bP)))
	if fv != aZ {
		a1 = bi
		a2 = a0
		goto D
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bP)+28))
	fx = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if fw == fx {
		goto bm
	}
	c1 = a0
bn:
	a1 = 0
	a2 = c1
D:
	bQ = cZ + 2
	if cX&-2 != bQ {
		bg = bg + 8
		bN = a1
		cZ = bQ
		bh = a2
		goto bj
	}
	if cX&cW == 0 {
		bk = a1
		bl = a2
		goto q
	}
	bR = a1
	c2 = bQ
	bj = a2
bo:
	bS = *(*int32)(unsafe.Add(a, uint32(bK+c2<<2)))
	if bS == 0 {
		bk = bR
		bl = bj
		goto q
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bS)))
	if fy != aZ {
		bk = bR
		bl = bj
		goto q
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bS)+28))
	fA = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if fz == fA {
		goto bp
	}
	c3 = bj
bq:
	bk = 0
	bl = c3
q:
	if bl == 0 {
		av = bk
		goto h
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(bf)
	O = k
	P = j
	Q = d
	R = l
	S = 0
	T = c
	ai = r
	U = g
	C = s
	aj = t
	ak = f
	al = p
	am = z
	V = n
	W = o
	X = q
	Y = u
	an = D
	Z = A
	aa = v
	ab = w
	ac = x
	ao = E
	ap = F
	aq = G
	ar = H
	as = I
	at = J
	ad = y
	goto b
bi:
	cV = 0
	bR = bL
	c2 = cV
	bj = cV
	goto bo
bk:
	c0 = 1
	goto bl
bm:
	c1 = 1
	goto bn
bp:
	c3 = 1
	goto bq
be:
	c5 = 40
	if 256 <= uint32(a3) {
		goto br
	}
	bT = c5
	bB = cn
bs:
	if uint64(bB) < 16 {
		bU = bT
		cr = bB
		goto A
	}
	c8 = bT
	cp = bB
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = int64(uint64(cp) >> 1)
	c9 = c8 + 10
	if 31 < uint64(cp) {
		c8 = c9
		cp = eH
		goto bt
	}
	bU = c9
	cr = eH
	goto A
br:
	c6 = c5
	co = cn
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = int64(uint64(co) >> 4)
	c7 = c6 + 40
	if 4095 < uint64(co) {
		c6 = c7
		co = eG
		goto bu
	}
	bT = c7
	bB = eG
	goto bs
bg:
	eJ = base.I64_extend_i32_u(av)
	dc = 40
	if 256 <= uint32(av) {
		goto bv
	}
	bV = dc
	bC = eJ
bw:
	if 16 <= uint64(bC) {
		goto bx
	}
	dh = bV
	eM = bC
by:
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(eM)&7<<1)+uint32(_consts[117]))))
	di = (dh + fF - 43) & 65535
	goto bh
bv:
	dd = dc
	cs = eJ
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int64(uint64(cs) >> 4)
	de = dd + 40
	if 4095 < uint64(cs) {
		dd = de
		cs = eK
		goto bz
	}
	bV = de
	bC = eK
	goto bw
bx:
	df = bV
	ct = bC
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = df + 10
	eL = int64(uint64(ct) >> 1)
	if 31 < uint64(ct) {
		df = dg
		ct = eL
		goto bA
	}
	dh = dg
	eM = eL
	goto by
ag:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dm = 1
	bW = dl | dm
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bW
	bX = 4097
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dn = int32(*(*int16)(unsafe.Add(a, uint32(fJ+g<<(uint(dm)%32)))))
	if dn == -1 {
		bn = bX
		goto r
	}
	if l|base.B2i32(dn < 0) != 0 {
		bo = bW
		goto E
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	if do-1 != g {
		bo = bW
		goto E
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	if fK&8 != 0 {
		bn = bX
		goto r
	}
	dp = 0
	if base.B2i32(aE&2 == dp)|base.B2i32(do != 1) == dp {
		goto bB
	}
bC:
	bn = 65537
r:
	dq = bn | dl
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dq
	bo = dq
E:
	dr = 0
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+25)))
	if uint32(fM) < 2 {
		B = r
		L = dr
		N = bo
		ae = t
		goto e
	}
	ds = bo | 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ds
	B = r
	L = dr
	N = ds
	ae = t
	goto e
bB:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+54)))
	if fL != 0 {
		bn = bX
		goto r
	}
	goto bC
ah:
	fN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dt = fN | 8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dt
	B = r
	L = 0
	N = dt
	ae = t
	goto e
c:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aE&36 != 0 {
		goto bD
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aw)
	cb = ca | 18
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cb
	if ca&32 == 0 {
		goto bb
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	gC = *(*int32)(unsafe.Add(a, uint32(gA+gB<<2-8)))
	B = gC
	L = 0
	N = cb
	ae = h
	goto e
ai:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+2)))
	dw = fP
	goto aj
ak:
	if dx != 139 {
		bY = 1
		goto am
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	dy = fQ
	goto al
an:
	bq = bY
	goto ao
aq:
	fY = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dA = fY
	goto ar
as:
	dE = 67
	if 66 < uint32(br) {
		goto bE
	}
	dF = 65
bF:
	if 66 < uint32(b3) {
		goto bG
	}
	dG = dF
bH:
	dI = dG
	goto av
bE:
	dF = dE
	goto bF
bG:
	dG = dE
	goto bH
at:
	dH = b3
	goto au
aw:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	dM = ga
	goto ax
ay:
	if dN != 139 {
		a4 = K
		goto m
	}
	gb = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dO = gb
	goto az
aA:
	gf = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dP = gf
	goto aB
aC:
	bs = a4
	goto aD
aE:
	b6 = bs
	goto u
aF:
	a5 = aO
	goto aG
aH:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+5)))
	if gk&2 != 0 {
		b6 = a5
		goto u
	}
	goto aI
aL:
	if b9 != 0 {
		goto aM
	}
	dV = ah + 1
	if dV != bq {
		ah = dV
		goto ap
	}
	aw = bq
	goto c
bD:
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(aw)
	dX = ca | 34
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dX
	bt = 0
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(h)+11)))
	if gt&1 == bt {
		B = h
		L = bt
		N = dX
		ae = bt
		goto e
	}
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	m.StepsLeft = b - 1
	gv = Fn17076(m, n, c, gu+1)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if gv == 0 {
		gx = *(*int32)(unsafe.Add(a, uint32(c)+52))
		dY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
		dZ = h + 48
		*(*int32)(unsafe.Add(a, uint32(gx+dY<<2))) = dZ
		d0 = 1
		gy = dY + d0
		*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(gy)
		gz = *(*int32)(unsafe.Add(a, uint32(c)+40))
		d1 = gz | 16
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = d1
		*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(d0)
		B = h
		L = bt
		N = d1
		ae = dZ
		goto e
	}
	a7 = k
	aQ = j
	aB = d
	a8 = l
	az = 0
	e = c
	au = g
	af = s
	aR = n
	aS = o
	aT = q
	aU = u
	aV = A
	a9 = v
	ba = w
	bb = x
	bc = y
	goto i
bc:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if B == 0 {
		goto bI
	}
	d2 = int32(*(*int16)(unsafe.Add(a, uint32(B)+8)))
	if d2 <= 0 {
		goto bJ
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(B)+10)))
	if gD&128 != 0 {
		goto bK
	}
	d3 = aF - 20
bL:
	bu = aF
	aG = B
	bv = L
	bw = N
	ax = ae
	aH = d3
	goto j
bI:
	bu = aF
	aG = 0
	bv = L
	bw = N
	ax = ae
	aH = aF
	goto j
bJ:
	bu = aF
	aG = B
	bv = L
	bw = N
	ax = ae
	aH = aF + d2
	goto j
bK:
	d3 = aF
	goto bL
z:
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d6 = gJ + d4&65535<<1
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(d6-2))))
	cc = gI + (gK - gL)
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(cc)
	if aE&256 == 0 {
		aI = cc
		ei = B
		ej = L
		ek = N
		el = ae
		goto v
	}
	cf = B
	cg = L
	ch = N
	ci = ae
	bx = cc + 10
	goto p
a2:
	aP = aH + d9
	goto x
a3:
	ea = aH
	goto a4
a5:
	ec = aP - 20
	goto a6
a7:
	ce = ef
	goto a8
a9:
	eh = ee
	goto ba
aN:
	a6 = aI + 16
	goto aO
aP:
	if aJ < J {
		ay = z
		goto g
	}
	if aJ < I {
		ay = E
		goto g
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(p-aJ)+uint32(_consts[116]))))
	ay = z + gU
	goto g
aQ:
	ay = a6 + 1
	goto g
aR:
	if aA+49 < aK {
		aL = ay
		goto f
	}
	if !(aA+31 < aK) {
		gW = int32(*(*uint8)(unsafe.Add(a, uint32(aK-aA)+uint32(_consts[116]))))
		aL = ay + gW
		goto f
	}
	aL = ay + 1
	goto f
aS:
	aL = aA
	goto f
aT:
	aL = aI + 17
	goto f
aU:
	g3 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(g3)
	goto aV
aW:
	eo = q
	goto aX
aY:
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+55)))
	if g8&3 == 2 {
		goto n
	}
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 9
	ha = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ha + 1
	goto a1
}
func Fn17549(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, aL, c, W, U, d, aM, X, aN, aO, aP, aQ, aR, aS, e, aT int32
	var Y, aU, aV, aW, aX, aY, aZ, f, a0, Z, a1, a2, a3, a4, a5, a6 int32
	var g, a7, aa, a8, a9, ba, bb, bc, bd, h, be, ab, bf, bg, bh, bi int32
	var bj, bk, i, bl, ac, bm, bn, bo, bp, bq, br, j, bs, ad, bt, bu int32
	var bv, bw, bx, by, k, bz, ae, bA, bB, bC, bD, bE, bF, l, bG, af int32
	var bH, bI, bJ, bK, bL, bM, n, bN, ag, bO, bP, bQ, bR, bS, bT, o int32
	var bU, ah, bV, bW, bX, bY, bZ, b0, p, b1, ai, b2, b3, b4, b5, b6 int32
	var b7, q, b8, aj, b9, ca, cb, cc, cd, ce, r, cf, ak, cg, ch, ci int32
	var cj, ck, cl, s, cm, al, cn, co, cp, cq, cr, cs, t, ct, am, cu int32
	var cv, cw, cx, cy, cz, u, cA, an, cB, cC, cD, cE, cF, cG, v, cH int32
	var ao, cI, cJ, cK, cL, cM, cN, w, cO, ap, cP, cQ, cR, cS, cT, cU int32
	var x, cV, aq, cW, cX, cY, cZ, c0, c1, y, c2, ar, c3, c4, c5, c6 int32
	var c7, c8, z, c9, as, da, db, dc, dd, de, df, A, dg, at, dh, di int32
	var dj, dk, dl, dm, B, dn, au, do, dp, dq, dr, ds, dt, C, du, av int32
	var dv, dw, dx, dy, dz, dA, D, dB, aw, dC, dD, dE, dF, dG, dH, E int32
	var dI, ax, dJ, dK, dL, dM, dN, dO, F, dP, ay, dQ, dR, dS, dT, dU int32
	var dV, G, dW, az, dX, dY, dZ, d0, d1, d2, H, d3, aA, d4, d5, d6 int32
	var d7, d8, d9, I, ea, aB, eb, ec, ed, ee, ef, eg, J, eh, aC, ei int32
	var ej, ek, el, em, en, K, eo, aD, ep, eq, er, es, et, eu, L, ev int32
	var aE, ew, ex, ey, ez, eA, eB, N, eC, aF, eD, eE, eF, eG, eH, eI int32
	var O, eJ, aG, eK, eL, eM, eN, eO, eP, P, eQ, aH, eR, eS, eT, eU int32
	var eV, eW, Q, eX, aI, eY, eZ, e0, e1, e2, e3, R, e4, aJ, e5, e6 int32
	var e7, e8, e9, fa, S, fb, aK, fc, fd, fe, ff, fg, fh, T, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, fv, fw, fx int64
	V = 0
	aL = m.G0
	c = aL - 16
	m.G0 = c
	base.MemoryFill(m, l0, V, int32(320))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+144)) = uint8(W)
	U = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	d = l0 + 276
	m.StepsLeft = b - 1
	Fn4539(m, d, V, 11242, W)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	X = Fn4578(m, d, 8479133, 4, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if X != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	Y = Fn4578(m, d, 8765711, 1, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if Y != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	Z = Fn4578(m, d, 8764174, 2, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if Z != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aa = Fn4578(m, d, 8544987, 3, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if aa != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ab = Fn4578(m, d, 8903302, 3, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if ab != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ac = Fn4578(m, d, 8708065, 3, c)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if ac != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ad = Fn4578(m, d, 8619938, 1, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if ad != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ae = Fn4578(m, d, 8620594, 3, c)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if ae != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	af = Fn4578(m, d, 8620623, 3, c)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if af != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ag = Fn4578(m, d, 8418005, 3, c)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if ag != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ah = Fn4578(m, d, 8708094, 3, c)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if ah != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ai = Fn4578(m, d, 8547092, 3, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if ai != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aj = Fn4578(m, d, 8761516, 3, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if aj != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ak = Fn4578(m, d, 8609206, 3, c)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if ak != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	al = Fn4578(m, d, 8545628, 3, c)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if al != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	am = Fn4578(m, d, 8471428, 3, c)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if am != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	an = Fn4578(m, d, 8635074, 3, c)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if an != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ao = Fn4578(m, d, 8590111, 3, c)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if ao != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ap = Fn4578(m, d, 8598368, 4, c)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if ap != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aq = Fn4578(m, d, 8486272, 5, c)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if aq != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ar = Fn4578(m, d, 8554864, 3, c)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if ar != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	as = Fn4578(m, d, 8667483, 3, c)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if as != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	at = Fn4578(m, d, 8620328, 3, c)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if at != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	au = Fn4578(m, d, 8632259, 4, c)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if au != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	av = Fn4578(m, d, 8487290, 2, c)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if av != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aw = Fn4578(m, d, 8611449, 4, c)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if aw != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ax = Fn4578(m, d, 8718017, 3, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if ax != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	ay = Fn4578(m, d, 8709343, 3, c)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if ay != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	az = Fn4578(m, d, 8415268, 3, c)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if az != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aA = Fn4578(m, d, 8874779, 3, c)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if aA != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aB = Fn4578(m, d, 8620324, 3, c)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if aB != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aC = Fn4578(m, d, 8632242, 4, c)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if aC != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aD = Fn4578(m, d, 8635624, 3, c)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if aD != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aE = Fn4578(m, d, 8620666, 3, c)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if aE != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aF = Fn4578(m, d, 8633246, 3, c)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if aF != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aG = Fn4578(m, d, 8634996, 3, c)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if aG != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aH = Fn4578(m, d, 8635311, 4, c)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if aH != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aI = Fn4578(m, d, 8415982, 3, c)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if aI != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aJ = Fn4578(m, d, 8594529, 3, c)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if aJ != 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	aK = Fn4578(m, d, 8598245, 3, c)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if aK != 0 {
		goto aB
	}
aC:
	fj = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[120])) = fj
	fr = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, _consts[122])) = fr
	fs = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, _consts[124])) = fs
	ft = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, _consts[126])) = ft
	fu = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, _consts[128])) = fu
	fv = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, _consts[130])) = fv
	fw = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, _consts[132])) = fw
	fx = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, _consts[134])) = fx
	fk = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[136])) = fk
	fl = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[138])) = fl
	fm = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[140])) = fm
	fn = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[142])) = fn
	fo = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[144])) = fo
	fp = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[146])) = fp
	fq = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[148])) = fq
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if aO&128 != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	aR = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = aR
aE:
	*(*int32)(unsafe.Add(a, uint32(X))) = e
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(e))) = 8598348
	goto c
aD:
	m.StepsLeft = b - 1
	aP = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = aP
	goto aE
d:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if aV&128 != 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	aY = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	f = aY
aG:
	*(*int32)(unsafe.Add(a, uint32(Y))) = f
	a0 = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(f))) = 8578472
	goto e
aF:
	m.StepsLeft = b - 1
	aW = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	f = aW
	goto aG
f:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if a2&128 != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	a5 = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	g = a5
aI:
	*(*int32)(unsafe.Add(a, uint32(Z))) = g
	a7 = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(g))) = 8578472
	goto g
aH:
	m.StepsLeft = b - 1
	a3 = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	g = a3
	goto aI
h:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if a9&128 != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	bc = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	h = bc
aK:
	*(*int32)(unsafe.Add(a, uint32(aa))) = h
	be = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(h))) = 8578472
	goto i
aJ:
	m.StepsLeft = b - 1
	ba = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	h = ba
	goto aK
j:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if bg&128 != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	bj = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	i = bj
aM:
	*(*int32)(unsafe.Add(a, uint32(ab))) = i
	bl = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(i))) = 8578472
	goto k
aL:
	m.StepsLeft = b - 1
	bh = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	i = bh
	goto aM
l:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if bn&128 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	bq = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	j = bq
aO:
	*(*int32)(unsafe.Add(a, uint32(ac))) = j
	bs = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(j))) = 8578472
	goto m
aN:
	m.StepsLeft = b - 1
	bo = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	j = bo
	goto aO
n:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if bu&128 != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	bx = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	k = bx
aQ:
	*(*int32)(unsafe.Add(a, uint32(ad))) = k
	bz = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(k))) = 8578472
	goto o
aP:
	m.StepsLeft = b - 1
	bv = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	k = bv
	goto aQ
p:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if bB&128 != 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	bE = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	l = bE
aS:
	*(*int32)(unsafe.Add(a, uint32(ae))) = l
	bG = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(l))) = 8578472
	goto q
aR:
	m.StepsLeft = b - 1
	bC = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	l = bC
	goto aS
r:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if bI&128 != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	bL = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	n = bL
aU:
	*(*int32)(unsafe.Add(a, uint32(af))) = n
	bN = 2
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(n))) = 8578472
	goto s
aT:
	m.StepsLeft = b - 1
	bJ = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	n = bJ
	goto aU
t:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if bP&128 != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	bS = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	o = bS
aW:
	*(*int32)(unsafe.Add(a, uint32(ag))) = o
	bU = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(bU)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(o))) = 8578472
	goto u
aV:
	m.StepsLeft = b - 1
	bQ = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	o = bQ
	goto aW
v:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if bW&128 != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	bZ = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	p = bZ
aY:
	*(*int32)(unsafe.Add(a, uint32(ah))) = p
	b1 = 2
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(p))) = 8578472
	goto w
aX:
	m.StepsLeft = b - 1
	bX = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	p = bX
	goto aY
x:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if b3&128 != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	b6 = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	q = b6
a0:
	*(*int32)(unsafe.Add(a, uint32(ai))) = q
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(q))) = 8993003
	goto y
aZ:
	m.StepsLeft = b - 1
	b4 = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	q = b4
	goto a0
z:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if ca&128 != 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	cd = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	r = cd
a2:
	*(*int32)(unsafe.Add(a, uint32(aj))) = r
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(r))) = 8993003
	goto A
a1:
	m.StepsLeft = b - 1
	cb = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	r = cb
	goto a2
B:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if ch&128 != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	ck = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	s = ck
a4:
	*(*int32)(unsafe.Add(a, uint32(ak))) = s
	cm = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(s))) = 8609200
	goto C
a3:
	m.StepsLeft = b - 1
	ci = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	s = ci
	goto a4
D:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if co&128 != 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	cr = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	t = cr
a6:
	*(*int32)(unsafe.Add(a, uint32(al))) = t
	ct = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(t))) = 8545617
	goto E
a5:
	m.StepsLeft = b - 1
	cp = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	t = cp
	goto a6
F:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if cv&128 != 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	cy = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	u = cy
a8:
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	cA = 2
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(u))) = 8471423
	goto G
a7:
	m.StepsLeft = b - 1
	cw = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	u = cw
	goto a8
H:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if cC&128 != 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	cF = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	v = cF
ba:
	*(*int32)(unsafe.Add(a, uint32(an))) = v
	cH = 2
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(v))) = 8635063
	goto I
a9:
	m.StepsLeft = b - 1
	cD = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	v = cD
	goto ba
J:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if cJ&128 != 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	cM = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	w = cM
bc:
	*(*int32)(unsafe.Add(a, uint32(ao))) = w
	cO = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(cO)
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(w))) = 8598348
	goto K
bb:
	m.StepsLeft = b - 1
	cK = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	w = cK
	goto bc
L:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if cQ&128 != 0 {
		goto bd
	}
	m.StepsLeft = b - 1
	cT = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	x = cT
be:
	*(*int32)(unsafe.Add(a, uint32(ap))) = x
	cV = 2
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(cV)
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(x))) = 8598348
	goto M
bd:
	m.StepsLeft = b - 1
	cR = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	x = cR
	goto be
N:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if cX&128 != 0 {
		goto bf
	}
	m.StepsLeft = b - 1
	c0 = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	y = c0
bg:
	*(*int32)(unsafe.Add(a, uint32(aq))) = y
	c2 = 2
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(c2)
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(y))) = 8598348
	goto O
bf:
	m.StepsLeft = b - 1
	cY = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	y = cY
	goto bg
P:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if c4&128 != 0 {
		goto bh
	}
	m.StepsLeft = b - 1
	c7 = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	z = c7
bi:
	*(*int32)(unsafe.Add(a, uint32(ar))) = z
	c9 = 2
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(c9)
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 13
	*(*int32)(unsafe.Add(a, uint32(z))) = 8554856
	goto Q
bh:
	m.StepsLeft = b - 1
	c5 = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	z = c5
	goto bi
R:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if db&128 != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	de = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	A = de
bk:
	*(*int32)(unsafe.Add(a, uint32(as))) = A
	dg = 2
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(A))) = 8632247
	goto S
bj:
	m.StepsLeft = b - 1
	dc = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	A = dc
	goto bk
T:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if di&128 != 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	dl = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	B = dl
bm:
	*(*int32)(unsafe.Add(a, uint32(at))) = B
	dn = 2
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(dn)
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(B))) = 8632247
	goto U
bl:
	m.StepsLeft = b - 1
	dj = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	B = dj
	goto bm
V:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if dp&128 != 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	ds = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	C = ds
bo:
	*(*int32)(unsafe.Add(a, uint32(au))) = C
	du = 2
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(du)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(C))) = 8632247
	goto W
bn:
	m.StepsLeft = b - 1
	dq = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	C = dq
	goto bo
X:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if dw&128 != 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	dz = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	D = dz
bq:
	*(*int32)(unsafe.Add(a, uint32(av))) = D
	dB = 2
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(dB)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 26
	*(*int32)(unsafe.Add(a, uint32(D))) = 8431646
	goto Y
bp:
	m.StepsLeft = b - 1
	dx = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	D = dx
	goto bq
Z:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if dD&128 != 0 {
		goto br
	}
	m.StepsLeft = b - 1
	dG = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	E = dG
bs:
	*(*int32)(unsafe.Add(a, uint32(aw))) = E
	dI = 2
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(dI)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(E))) = 8611443
	goto aa
br:
	m.StepsLeft = b - 1
	dE = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	E = dE
	goto bs
ab:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if dK&128 != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	dN = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	F = dN
bu:
	*(*int32)(unsafe.Add(a, uint32(ax))) = F
	dP = 2
	*(*uint8)(unsafe.Add(a, uint32(F)+8)) = uint8(dP)
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(F))) = 8611443
	goto ac
bt:
	m.StepsLeft = b - 1
	dL = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	F = dL
	goto bu
ad:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if dR&128 != 0 {
		goto bv
	}
	m.StepsLeft = b - 1
	dU = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	G = dU
bw:
	*(*int32)(unsafe.Add(a, uint32(ay))) = G
	dW = 2
	*(*uint8)(unsafe.Add(a, uint32(G)+8)) = uint8(dW)
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(G))) = 8709312
	goto ae
bv:
	m.StepsLeft = b - 1
	dS = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	G = dS
	goto bw
af:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if dY&128 != 0 {
		goto bx
	}
	m.StepsLeft = b - 1
	d1 = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	H = d1
by:
	*(*int32)(unsafe.Add(a, uint32(az))) = H
	d3 = 2
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(d3)
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(H))) = 8669319
	goto ag
bx:
	m.StepsLeft = b - 1
	dZ = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	H = dZ
	goto by
ah:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if d5&128 != 0 {
		goto bz
	}
	m.StepsLeft = b - 1
	d8 = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	I = d8
bA:
	*(*int32)(unsafe.Add(a, uint32(aA))) = I
	ea = 2
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(ea)
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(I))) = 8874773
	goto ai
bz:
	m.StepsLeft = b - 1
	d6 = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	I = d6
	goto bA
aj:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if ec&128 != 0 {
		goto bB
	}
	m.StepsLeft = b - 1
	ef = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	J = ef
bC:
	*(*int32)(unsafe.Add(a, uint32(aB))) = J
	eh = 2
	*(*uint8)(unsafe.Add(a, uint32(J)+8)) = uint8(eh)
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(J))) = 8632236
	goto ak
bB:
	m.StepsLeft = b - 1
	ed = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	J = ed
	goto bC
al:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if ej&128 != 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	em = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	K = em
bE:
	*(*int32)(unsafe.Add(a, uint32(aC))) = K
	eo = 2
	*(*uint8)(unsafe.Add(a, uint32(K)+8)) = uint8(eo)
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(K))) = 8632236
	goto am
bD:
	m.StepsLeft = b - 1
	ek = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	K = ek
	goto bE
an:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if eq&128 != 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	et = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	L = et
bG:
	*(*int32)(unsafe.Add(a, uint32(aD))) = L
	ev = 2
	*(*uint8)(unsafe.Add(a, uint32(L)+8)) = uint8(ev)
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(L))) = 8635612
	goto ao
bF:
	m.StepsLeft = b - 1
	er = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	L = er
	goto bG
ap:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if ex&128 != 0 {
		goto bH
	}
	m.StepsLeft = b - 1
	eA = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	N = eA
bI:
	*(*int32)(unsafe.Add(a, uint32(aE))) = N
	eC = 2
	*(*uint8)(unsafe.Add(a, uint32(N)+8)) = uint8(eC)
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(N))) = 8620655
	goto aq
bH:
	m.StepsLeft = b - 1
	ey = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	N = ey
	goto bI
ar:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if eE&128 != 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	eH = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	O = eH
bK:
	*(*int32)(unsafe.Add(a, uint32(aF))) = O
	eJ = 2
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(eJ)
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 29
	*(*int32)(unsafe.Add(a, uint32(O))) = 8616052
	goto as
bJ:
	m.StepsLeft = b - 1
	eF = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	O = eF
	goto bK
at:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if eL&128 != 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	eO = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	P = eO
bM:
	*(*int32)(unsafe.Add(a, uint32(aG))) = P
	eQ = 2
	*(*uint8)(unsafe.Add(a, uint32(P)+8)) = uint8(eQ)
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(P))) = 8635299
	goto au
bL:
	m.StepsLeft = b - 1
	eM = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	P = eM
	goto bM
av:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if eS&128 != 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	eV = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	Q = eV
bO:
	*(*int32)(unsafe.Add(a, uint32(aH))) = Q
	eX = 2
	*(*uint8)(unsafe.Add(a, uint32(Q)+8)) = uint8(eX)
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(Q))) = 8635299
	goto aw
bN:
	m.StepsLeft = b - 1
	eT = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	Q = eT
	goto bO
ax:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if eZ&128 != 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	e2 = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	R = e2
bQ:
	*(*int32)(unsafe.Add(a, uint32(aI))) = R
	e4 = 2
	*(*uint8)(unsafe.Add(a, uint32(R)+8)) = uint8(e4)
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(R))) = 8415976
	goto ay
bP:
	m.StepsLeft = b - 1
	e0 = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	R = e0
	goto bQ
az:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if e6&128 != 0 {
		goto bR
	}
	m.StepsLeft = b - 1
	e9 = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	S = e9
bS:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = S
	fb = 2
	*(*uint8)(unsafe.Add(a, uint32(S)+8)) = uint8(fb)
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(S))) = 8594518
	goto aA
bR:
	m.StepsLeft = b - 1
	e7 = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	S = e7
	goto bS
aB:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if fd&128 != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	fg = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	T = fg
bU:
	*(*int32)(unsafe.Add(a, uint32(aK))) = T
	fi = 2
	*(*uint8)(unsafe.Add(a, uint32(T)+8)) = uint8(fi)
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(T))) = 8598179
	goto aC
bT:
	m.StepsLeft = b - 1
	fe = Fn4964(m, 12)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	T = fe
	goto bU
}
