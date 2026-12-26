package p17

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p11"
	"math"
	"unsafe"
)

func Fn54(m *base.Module) int32 {
	return 0
}
func Fn392(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var di, aW, b, dj, dk, dl, dm, dn, aX, g, K, aY, aZ, do, w, a0 int32
	var L, dp, x, a1, N, dq, a2, a3, O, dr, P, y, Q, ds, dt, a4 int32
	var du, R, S, p, z, a5, A, dv, dw, dx, a6, dy, a7, a8, dz, a9 int32
	var ba, dA, bb, T, B, U, V, dB, W, bc, bd, dC, dD, be, dE, bf int32
	var X, bg, Y, bh, bi, C, dF, dG, dH, dI, bj, dJ, bk, bl, dK, dL int32
	var bm, dM, h, q, dN, bn, Z, dO, aa, dP, ab, dQ, dR, dS, ac, bo int32
	var dT, dU, dV, bp, j, bq, ad, dW, ae, dX, dY, br, dZ, bs, af, bt int32
	var bu, d0, d1, bv, d2, bw, bx, ag, d3, ah, d4, d5, d6, by, r, d7 int32
	var bz, bA, ai, f, d8, d9, ea, bB, eb, bC, bD, bE, bF, ec, e, ed int32
	var ee, ef, bG, eg, bH, bI, bJ, eh, ei, d, ej, aj, ak, al, ek, el int32
	var em, bK, en, bL, bM, bN, eo, am, ep, eq, er, bO, es, an, bP, bQ int32
	var et, bR, eu, k, i, ev, ew, bS, bT, ex, ey, l, ez, ao, eA, ap int32
	var eB, eC, bU, eD, bV, bW, bX, bY, eE, eF, eG, aq, eH, ar, eI, eJ int32
	var bZ, eK, b0, b1, b2, eL, as, eM, at, eN, eO, b3, eP, b4, b5, b6 int32
	var eQ, au, eR, av, eS, eT, eU, s, b7, eV, b8, b9, ca, cb, D, n int32
	var eW, eX, eY, cc, eZ, cd, ce, cf, aw, e0, e1, E, e2, e3, e4, cg int32
	var e5, ch, ci, cj, e6, e7, ck, cl, cm, F, e8, e9, fa, fb, cn, fc int32
	var fd, fe, ff, ax, fg, ay, fh, fi, co, fj, cp, cq, cr, fk, fl, az int32
	var fm, aA, fn, fo, cs, fp, ct, cu, cv, cw, fq, fr, fs, t, cx, cy int32
	var G, aB, ft, aC, fu, fv, cz, fw, cA, cB, cC, cD, fx, cE, fy, fz int32
	var fA, cF, H, aD, fB, aE, fC, fD, cG, fE, I, cH, cI, cJ, cK, u int32
	var fF, fG, fH, cL, fI, cM, cN, fJ, cO, fK, cP, aF, aG, fL, fM, fN int32
	var cQ, fO, cR, cS, cT, fP, aH, fQ, aI, fR, fS, cU, fT, cV, aJ, cW int32
	var cX, fU, o, fV, J, aK, cY, aL, fW, aM, fX, fY, cZ, fZ, c0, c1 int32
	var c2, c3, f0, f1, f2, c4, f3, c5, aN, c6, aO, f4, aP, f5, f6, c7 int32
	var f7, c8, c9, da, f8, f9, db, aQ, ga, aR, gb, aS, gc, gd, ge, dc int32
	var v, gf, aT, gg, aU, gh, gi, gj, dd, gk, de, df, gl, gm, gn, gp int32
	var dg, aV, gq, gr, gs, dh int32
	var gt, gu int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dk, ds, dw, dC, dG, dQ, dX, d4, d9, ee, el, eq, eB, eI, eN, eS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = eX, e3, e9, fh, fn, fu, fC, fG, fM, fR, fX, f5, gc, gi
	di = m.G0
	aW = 16
	b = di - aW
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if dj&aW != 0 {
		goto i
	}
	g = 0
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if K != 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a3 = a2 + 16
	O = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if g == 0 {
		goto l
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = g
	T = a3
	B = O
	U = dr
m:
	V = B + U
	dB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(V) < uint32(dB) {
		bf = bb
		X = V
		bg = T
		Y = B
		bh = U
		goto n
	}
	W = V
	bc = T
	bd = B
o:
	m.StepsLeft = c - 1
	dC = Fn5011(m, b+8, W, 0)
	a = m.M
	c = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bf = be
	X = W
	bg = bc
	Y = bd
	bh = dE
n:
	if Y != 0 {
		goto p
	}
q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = X
	C = X + 1
	dF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(dF) <= uint32(C) {
		goto r
	}
	bj = bi
s:
	dJ = 40
	*(*uint8)(unsafe.Add(a, uint32(bj+C+15))) = uint8(dJ)
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = C
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bl == 0 {
		aQ = bk
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = dK + int32(uint32(dL)>>14)&1
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = bl
	q = 0
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if q != bm {
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if db != 0 {
		aQ = db
		goto f
	}
	aS = 1
v:
	m.StepsLeft = c - 1
	gc = Fn5011(m, b+8, aS, 0)
	a = m.M
	c = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dc = ge
	v = aS
w:
	gf = 41
	*(*uint8)(unsafe.Add(a, uint32(dc+v+15))) = uint8(gf)
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = v
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if gg&32 == 0 {
		aV = aT
		goto g
	}
	aU = v + 2
	gh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(gh) <= uint32(aU) {
		goto x
	}
	de = aT
	df = v
y:
	gl = 8250
	*(*uint16)(unsafe.Add(a, uint32(de+df)+16)) = uint16(gl)
	gm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gm)+12)) = aU
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = c - 1
	Fn395(m, b+8, l1, gn-20, 1)
	a = m.M
	c = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dg != 0 {
		aV = dg
		goto g
	}
	dh = 0
z:
	m.G0 = b + 16
	m.StepsLeft = c
	return dh
i:
	m.StepsLeft = c - 1
	dk = Fn5011(m, b+8, 1, 0)
	a = m.M
	c = m.StepsLeft
	dl = m.ExcPending
	if dl == 0 {
		dm = *(*int32)(unsafe.Add(a, uint32(b)+8))
		dn = 38
		*(*uint8)(unsafe.Add(a, uint32(dm+16))) = uint8(dn)
		aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(aX)+12)) = 1
		g = aX
		goto j
	}
a:
	m.StepsLeft = c
	return 0
c:
	if z != 0 {
		goto A
	}
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = p
	A = p + 2
	dv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(dv) <= uint32(A) {
		goto C
	}
	a7 = a5
	a8 = p
D:
	dz = 14906
	*(*uint16)(unsafe.Add(a, uint32(a7+a8)+16)) = uint16(dz)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = A
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = a9
	T = ba + 16
	B = dA
	U = A
	goto m
d:
	m.StepsLeft = c - 1
	ds = Fn5011(m, b+8, y, 0)
	a = m.M
	c = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	du = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	R = a4
	S = du
	p = y
	z = Q
	goto c
h:
	y = P
	Q = P
	goto d
k:
	aY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aZ = aY + 16
	do = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if do&4 != 0 {
		goto E
	}
	x = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if g == 0 {
		P = x
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = a1 + x
	dq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(N) < uint32(dq) {
		R = g
		S = a1
		p = N
		z = x
		goto c
	}
	y = N
	Q = x
	goto d
E:
	m.StepsLeft = c - 1
	w = Fn10596(m, aZ)
	a = m.M
	c = m.StepsLeft
	if g == 0 {
		P = w
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = a0 + w
	dp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(dp) <= uint32(L) {
		y = L
		Q = w
		goto d
	}
	R = g
	S = a0
	p = L
	z = w
	goto c
l:
	W = O
	bc = a3
	bd = O
	goto o
A:
	base.MemoryCopy(m, R+S+16, aZ, z)
	goto B
C:
	m.StepsLeft = c - 1
	dw = Fn5011(m, b+8, A, 0)
	a = m.M
	c = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = a6
	a8 = dy
	goto D
p:
	base.MemoryCopy(m, bf+bh+16, bg, Y)
	goto q
r:
	m.StepsLeft = c - 1
	dG = Fn5011(m, b+8, C, 0)
	a = m.M
	c = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = dI
	goto s
f:
	ga = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aR = ga + 1
	gb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aR) < uint32(gb) {
		dc = aQ
		v = aR
		goto w
	}
	aS = aR
	goto v
u:
	m.StepsLeft = c - 1
	Fn395(m, b+8, l1, h, 0)
	a = m.M
	c = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bn&100663296 != 0 {
		goto F
	}
	bp = bn
G:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bp&134217728 != 0 {
		goto H
	}
	if j == 0 {
		goto I
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bw = j
	bx = d2
J:
	ag = bx + 1
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ag) < uint32(d3) {
		by = bw
		r = ag
		goto K
	}
	ah = ag
L:
	m.StepsLeft = c - 1
	d4 = Fn5011(m, b+8, ah, 0)
	a = m.M
	c = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = d6
	r = ah
K:
	d7 = 36
	*(*uint8)(unsafe.Add(a, uint32(by+r+15))) = uint8(d7)
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = r
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	f = ai + r
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d8) <= uint32(f) {
		goto M
	}
	bC = r
	bD = bz
N:
	if ai != 0 {
		goto O
	}
P:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = f
	if uint32(q) < uint32(dM) {
		goto b
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(h)+11)))
	if ec&8 != 0 {
		goto b
	}
	e = f + 3
	ed = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ed) <= uint32(e) {
		goto Q
	}
	bH = bF
	bI = f
R:
	bJ = bI + bH
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(bJ)+18)) = uint8(eh)
	ei = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	*(*uint16)(unsafe.Add(a, uint32(bJ)+16)) = uint16(ei)
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ej == 1 {
		goto S
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = bR
	i = 0
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(k) < uint32(bR+eu*28) {
		goto U
	}
	if i == 0 {
		goto b
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if ex != 64 {
		goto b
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(i)+26)))
	if ey == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch ez - 1 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
	case 5:
		goto Y
	case 6:
		goto Z
	case 10:
		goto aa
	}
	m.StepsLeft = c - 1
	o = Fn4671(m, l)
	a = m.M
	c = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK != 0 {
		goto ab
	}
	aM = J
ac:
	m.StepsLeft = c - 1
	fX = Fn5011(m, b+8, aM, 0)
	a = m.M
	c = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	c0 = cZ
	c1 = aM
	c2 = fZ
ad:
	if J != 0 {
		goto ae
	}
af:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f0)+12)) = c1
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if f1&64 != 0 {
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(o)))
	c4 = f2 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = c4
	if c4 != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4930(m, o)
	a = m.M
	c = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
b:
	c5 = q + 1
	if uint32(c5) < uint32(bm) {
		goto ag
	}
ah:
	h = h + 20
	q = c5
	goto t
F:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z == 0 {
		goto ai
	}
	dO = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = dO + 1
	dP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aa) < uint32(dP) {
		ac = aa
		bo = Z
		goto aj
	}
	ab = aa
ak:
	m.StepsLeft = c - 1
	dQ = Fn5011(m, b+8, ab, 0)
	a = m.M
	c = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = ab
	bo = dS
aj:
	dT = 38
	*(*uint8)(unsafe.Add(a, uint32(ac+bo+15))) = uint8(dT)
	dU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = ac
	dV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bp = dV
	goto G
ai:
	ab = 1
	goto ak
H:
	if j == 0 {
		goto al
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ad = bq + 3
	dW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ad) < uint32(dW) {
		bs = j
		af = ad
		bt = bq
		goto am
	}
	ae = ad
an:
	m.StepsLeft = c - 1
	dX = Fn5011(m, b+8, ae, 0)
	a = m.M
	c = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = br
	af = ae
	bt = dZ
am:
	bu = bs + bt
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	*(*uint8)(unsafe.Add(a, uint32(bu)+18)) = uint8(d0)
	d1 = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	*(*uint16)(unsafe.Add(a, uint32(bu)+16)) = uint16(d1)
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = af
	bw = bv
	bx = af
	goto J
al:
	ae = 3
	goto an
I:
	ah = 1
	goto L
M:
	m.StepsLeft = c - 1
	d9 = Fn5011(m, b+8, f, 0)
	a = m.M
	c = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bC = eb
	bD = bB
	goto N
O:
	bE = 16
	base.MemoryCopy(m, bC+bD+bE, bA+bE, ai)
	goto P
Q:
	m.StepsLeft = c - 1
	ee = Fn5011(m, b+8, e, 0)
	a = m.M
	c = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = bG
	bI = eg
	goto R
S:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aj != 0 {
		goto ao
	}
	am = f + 12
	ep = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ep) <= uint32(am) {
		goto ap
	}
	an = d
	bP = e
aq:
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = am
	bQ = an + bP
	et = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	*(*uint8)(unsafe.Add(a, uint32(bQ)+24)) = uint8(et)
	gt = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(bQ)+16)) = gt
	goto b
ao:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = ak + e
	ek = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ek) <= uint32(al) {
		goto ar
	}
	bL = d
	bM = e
as:
	if ak != 0 {
		goto at
	}
au:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(eo)+12)) = al
	goto b
ar:
	m.StepsLeft = c - 1
	el = Fn5011(m, b+8, al, 0)
	a = m.M
	c = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	en = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = bK
	bM = en
	goto as
at:
	bN = 16
	base.MemoryCopy(m, bL+bM+bN, aj+bN, ak)
	goto au
ap:
	m.StepsLeft = c - 1
	eq = Fn5011(m, b+8, am, 0)
	a = m.M
	c = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	es = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	an = bO
	bP = es
	goto aq
U:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(k+24))))
	if uint32((ev-63)&255) <= 1 {
		goto av
	}
	bT = i
aw:
	k = k + 28
	i = bT
	goto T
av:
	ew = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if ew == q+1 {
		goto ax
	}
	bS = i
ay:
	bT = bS
	goto aw
ax:
	bS = k
	goto ay
aa:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(t)+8)))
	if cx != 517 {
		goto az
	}
	cE = *(*int32)(unsafe.Add(a, uint32(t)+20))
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	if fy != 64 {
		goto e
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+16)))
	if fz != 6 {
		goto e
	}
	fA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	H = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	if d != 0 {
		goto aA
	}
	aE = H
aB:
	m.StepsLeft = c - 1
	fC = Fn5011(m, b+8, aE, 0)
	a = m.M
	c = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	I = aE
	cH = cG
	cI = fE
aC:
	if H != 0 {
		goto aD
	}
aE:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = I
	u = I + 2
	fF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(fF) <= uint32(u) {
		goto aF
	}
	cM = cK
	cN = I
aG:
	fJ = 14906
	*(*uint16)(unsafe.Add(a, uint32(cN+cM)+16)) = uint16(fJ)
	cO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = u
	fK = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(fK)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	aG = aF + u
	fL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(fL) <= uint32(aG) {
		goto aH
	}
	cR = cO
	cS = u
aI:
	if aF != 0 {
		goto aJ
	}
aK:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fP)+12)) = aG
	goto b
Z:
	fe = *(*int32)(unsafe.Add(a, uint32(l)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+24))
	if ff == 0 {
		goto aL
	}
	if d == 0 {
		goto aM
	}
	az = f + 8
	fm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(az) < uint32(fm) {
		ct = az
		cu = d
		cv = e
		goto aN
	}
	aA = az
aO:
	m.StepsLeft = c - 1
	fn = Fn5011(m, b+8, aA, 0)
	a = m.M
	c = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	ct = aA
	cu = cs
	cv = fp
aN:
	cw = cu + cv
	fq = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(cw)+20)) = uint8(fq)
	fr = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cw)+16)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fs)+12)) = ct
	goto b
Y:
	if d == 0 {
		goto aP
	}
	au = f + 4
	eR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(au) < uint32(eR) {
		s = au
		b7 = d
		goto aQ
	}
	av = au
aR:
	m.StepsLeft = c - 1
	eS = Fn5011(m, b+8, av, 0)
	a = m.M
	c = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = av
	b7 = eU
aQ:
	eV = 39
	*(*uint8)(unsafe.Add(a, uint32(s+b7+15))) = uint8(eV)
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = s
	b9 = 10
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if uint32(b9) <= uint32(cb) {
		goto aS
	}
	D = cb
aT:
	n = D + s
	eW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(eW) <= uint32(n) {
		goto aU
	}
	cd = s
	ce = b8
aV:
	if D != 0 {
		goto aW
	}
aX:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = n
	e0 = *(*int32)(unsafe.Add(a, uint32(l)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	if uint32(e1) < 11 {
		goto aY
	}
	E = n + 3
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e2) <= uint32(E) {
		goto aZ
	}
	ch = aw
	ci = n
a0:
	cj = ci + ch
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	*(*uint8)(unsafe.Add(a, uint32(cj)+18)) = uint8(e6)
	e7 = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	*(*uint16)(unsafe.Add(a, uint32(cj)+16)) = uint16(e7)
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = E
	cl = E
	cm = ck
a1:
	F = cl + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e8) <= uint32(F) {
		goto a2
	}
	cn = cm
a3:
	fc = 39
	*(*uint8)(unsafe.Add(a, uint32(cn+F+15))) = uint8(fc)
	fd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fd)+12)) = F
	goto b
V:
	if d == 0 {
		goto a4
	}
	as = f + 7
	eM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(as) < uint32(eM) {
		b4 = as
		b5 = d
		b6 = e
		goto a5
	}
	at = as
a6:
	m.StepsLeft = c - 1
	eN = Fn5011(m, b+8, at, 0)
	a = m.M
	c = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	b4 = at
	b5 = b3
	b6 = eP
a5:
	*(*int32)(unsafe.Add(a, uint32(b5+b6)+16)) = 1819047278
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(eQ)+12)) = b4
	goto b
X:
	if d == 0 {
		goto a7
	}
	aq = f + 7
	eH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aq) < uint32(eH) {
		b0 = aq
		b1 = d
		b2 = e
		goto a8
	}
	ar = aq
a9:
	m.StepsLeft = c - 1
	eI = Fn5011(m, b+8, ar, 0)
	a = m.M
	c = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = ar
	b1 = bZ
	b2 = eK
a8:
	*(*int32)(unsafe.Add(a, uint32(b1+b2)+16)) = 1702195828
	eL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(eL)+12)) = b0
	goto b
W:
	if d == 0 {
		goto ba
	}
	ao = f + 8
	eA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ao) < uint32(eA) {
		bV = ao
		bW = d
		bX = e
		goto bb
	}
	ap = ao
bc:
	m.StepsLeft = c - 1
	eB = Fn5011(m, b+8, ap, 0)
	a = m.M
	c = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bV = ap
	bW = bU
	bX = eD
bb:
	bY = bW + bX
	eE = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(bY)+20)) = uint8(eE)
	eF = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(eG)+12)) = bV
	goto b
ba:
	ap = 5
	goto bc
a7:
	ar = 4
	goto a9
a4:
	at = 4
	goto a6
aP:
	av = 1
	goto aR
aS:
	D = b9
	goto aT
aU:
	m.StepsLeft = c - 1
	eX = Fn5011(m, b+8, n, 0)
	a = m.M
	c = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	cd = eZ
	ce = cc
	goto aV
aW:
	cf = 16
	base.MemoryCopy(m, cd+ce+cf, ca+cf, D)
	goto aX
aY:
	cl = n
	cm = aw
	goto a1
aZ:
	m.StepsLeft = c - 1
	e3 = Fn5011(m, b+8, E, 0)
	a = m.M
	c = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	ch = cg
	ci = e5
	goto a0
a2:
	m.StepsLeft = c - 1
	e9 = Fn5011(m, b+8, F, 0)
	a = m.M
	c = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cn = fb
	goto a3
aL:
	if d == 0 {
		goto bd
	}
	ax = f + 5
	fg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ax) < uint32(fg) {
		cp = ax
		cq = d
		cr = e
		goto be
	}
	ay = ax
bf:
	m.StepsLeft = c - 1
	fh = Fn5011(m, b+8, ay, 0)
	a = m.M
	c = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(co)+12))
	cp = ay
	cq = co
	cr = fj
be:
	fk = 23899
	*(*uint16)(unsafe.Add(a, uint32(cq+cr)+16)) = uint16(fk)
	fl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fl)+12)) = cp
	goto b
bd:
	ay = 2
	goto bf
aM:
	aA = 5
	goto aO
e:
	if d == 0 {
		goto bg
	}
	aH = f + 15
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aH) < uint32(fQ) {
		cV = aH
		aJ = d
		cW = e
		goto bh
	}
	aI = aH
bi:
	m.StepsLeft = c - 1
	fR = Fn5011(m, b+8, aI, 0)
	a = m.M
	c = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	cV = aI
	aJ = cU
	cW = fT
bh:
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = cV
	cX = aJ + cW
	fU = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(cX)+24)) = fU
	gu = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(cX)+16)) = gu
	goto b
az:
	if cx != 65 {
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(t)+16))
	G = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	if d != 0 {
		goto bj
	}
	aC = G
bk:
	m.StepsLeft = c - 1
	fu = Fn5011(m, b+8, aC, 0)
	a = m.M
	c = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cA = aC
	cB = cz
	cC = fw
bl:
	if G != 0 {
		goto bm
	}
bn:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fx)+12)) = cA
	goto b
bj:
	aB = G + e
	ft = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aB) < uint32(ft) {
		cA = aB
		cB = d
		cC = e
		goto bl
	}
	aC = aB
	goto bk
bm:
	cD = 16
	base.MemoryCopy(m, cB+cC+cD, cy+cD, G)
	goto bn
aA:
	aD = H + e
	fB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aD) < uint32(fB) {
		I = aD
		cH = d
		cI = e
		goto aC
	}
	aE = aD
	goto aB
aD:
	cJ = 16
	base.MemoryCopy(m, cH+cI+cJ, cF+cJ, H)
	goto aE
aF:
	m.StepsLeft = c - 1
	fG = Fn5011(m, b+8, u, 0)
	a = m.M
	c = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	cM = cL
	cN = fI
	goto aG
aH:
	m.StepsLeft = c - 1
	fM = Fn5011(m, b+8, aG, 0)
	a = m.M
	c = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	cR = cQ
	cS = fO
	goto aI
aJ:
	cT = 16
	base.MemoryCopy(m, cR+cS+cT, cP+cT, aF)
	goto aK
bg:
	aI = 12
	goto bi
ab:
	cY = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = cY + J
	fW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aL) < uint32(fW) {
		c0 = aK
		c1 = aL
		c2 = cY
		goto ad
	}
	aM = aL
	goto ac
ae:
	c3 = 16
	base.MemoryCopy(m, c0+c2+c3, o+c3, J)
	goto af
ag:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aN == 0 {
		goto bo
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aO = c6 + 2
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aO) < uint32(f4) {
		c8 = aN
		c9 = aO
		da = c6
		goto bp
	}
	aP = aO
bq:
	m.StepsLeft = c - 1
	f5 = Fn5011(m, b+8, aP, 0)
	a = m.M
	c = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	c8 = c7
	c9 = aP
	da = f7
bp:
	f8 = 8236
	*(*uint16)(unsafe.Add(a, uint32(c8+da)+16)) = uint16(f8)
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f9)+12)) = c9
	goto ah
bo:
	aP = 2
	goto bq
g:
	gq = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	gr = 0
	*(*uint8)(unsafe.Add(a, uint32(aV+gq)+16)) = uint8(gr)
	gs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dh = gs
	goto z
x:
	m.StepsLeft = c - 1
	gi = Fn5011(m, b+8, aU, 0)
	a = m.M
	c = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	de = dd
	df = gk
	goto y
}
func Fn988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	ag = Fn4952(m)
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
	F = Fn4978(m, ak)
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
	aX = Fn972(m)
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
	aZ = Fn972(m)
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
	a1 = Fn976(m)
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
	Fn989(m, c, 8470375)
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
	if base.B2i32(aR != 32)&base.B2i32(4 < uint32((aR-9)&255)) != 0 {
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
	if base.B2i32(aU == 32)|base.B2i32(uint32((aU-9)&255) < 5) != 0 {
		O = aT
		goto P
	}
Q:
	ai = aS
	aV = aT + 1
	goto D
E:
	m.StepsLeft = b - 1
	Fn989(m, c, 8525432)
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
	Fn982(m, aW)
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
	af = Fn990(m, c)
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
	x = Fn991(m, c+76, 12)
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
	Fn989(m, c, 8472460)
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
	Fn4930(m, af)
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
	bw = Fn990(m, c)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bw
	C = c + 76
	m.StepsLeft = b - 1
	dT = Fn992(m, C, 4)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = dT
	m.StepsLeft = b - 1
	dU = Fn992(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = dU
	m.StepsLeft = b - 1
	dV = Fn992(m, C, 2)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = dV
	m.StepsLeft = b - 1
	dW = Fn992(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = dW
	m.StepsLeft = b - 1
	dX = Fn992(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = dX
	m.StepsLeft = b - 1
	dY = Fn992(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = dY
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	m.StepsLeft = b - 1
	Fn4930(m, bw)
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
	Fn4930(m, c0)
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
	Fn982(m, bo)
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
	Fn973(m, bp)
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
	Fn973(m, bq)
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
	Fn977(m, br)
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
	bb = Fn990(m, c)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bb
	z = c + 76
	m.StepsLeft = b - 1
	dN = Fn991(m, z, 4)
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
	dO = Fn991(m, z, 2)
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
	dP = Fn991(m, z, 2)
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
	dQ = Fn991(m, z, 2)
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
	dR = Fn991(m, z, 2)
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
	dS = Fn991(m, z, 2)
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
	Fn4930(m, bb)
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
	a6 = Fn990(m, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a6 + 1
	m.StepsLeft = b - 1
	dM = Fn991(m, c+76, 9)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto c
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+52)) = uint32(dM)
	m.StepsLeft = b - 1
	Fn4930(m, a6)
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
	Fn989(m, c, 8409964)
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
func Fn1259(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, gz, p, C, cL, gA, aG, gB, gC, cM, cN, gD, P, aH, gE, gF int32
	var cO, cP, gG, ac, cQ, cR, cS, ad, gH, gI, cT, gJ, gK, gL, Q, aI int32
	var gM, gN, cU, cV, gO, D, aJ, gP, gQ, cW, cX, gR, G, gS, cY, cZ int32
	var c0, gT, H, gU, c1, c2, c3, gV, c4, c5, c6, aK, aL, aM, I, J int32
	var K, L, gW, aN, aO, c7, gX, aP, gY, c8, c9, da, gZ, aQ, db, g0 int32
	var g1, g2, dc, h, e, f, g, aR, k, l, n, g3, g4, j, dd, g5 int32
	var aS, aT, de, g6, aU, g7, df, dg, dh, g8, aV, di, g9, dj, dk, dl int32
	var aW, aX, aY, aZ, ha, hb, dm, dn, a0, hc, hd, he, hf, do, hg, a1 int32
	var dp, dq, a2, a3, a4, a5, hh, hi, dr, ds, a6, hj, a7, ae, dt, a8 int32
	var a9, ba, bb, hk, hl, du, dv, bc, dw, hm, dx, dy, hn, dz, ho, hp int32
	var R, hq, hr, hs, ht, S, hu, hv, hw, hx, dA, dB, bd, be, bf, bg int32
	var hy, hz, dC, dD, bh, hA, hB, hC, af, ag, dE, bi, bj, bk, bl, hD int32
	var hE, dF, dG, bm, hF, hG, dH, dI, bn, bo, bp, bq, hH, hI, dJ, dK int32
	var br, hJ, bs, dL, dM, bt, bu, bv, bw, hK, hL, dN, dO, bx, hM, hN int32
	var dP, hO, dQ, hP, hQ, T, hR, hS, hT, hU, by, bz, dR, hV, bA, hW int32
	var dS, dT, dU, hX, bB, dV, hY, hZ, h0, q, r, s, t, u, v, w int32
	var x, o, y, bC, bD, bE, bF, ah, dW, dX, dY, h1, c, dZ, h2, h3 int32
	var ai, h4, d0, h5, d1, h6, d2, h7, d3, h8, d4, h9, d5, ia, d6, ib int32
	var d7, bG, bH, d8, ic, bI, id, d9, ea, eb, ie, bJ, ec, ig, ed, ih int32
	var ee, ii, ef, bK, bL, eg, ij, bM, ik, eh, ei, ej, il, bN, ek, im int32
	var el, bO, bP, em, in, bQ, io, en, eo, ep, ip, bR, eq, iq, ir, er int32
	var es, is, it, bS, et, iu, iv, eu, ev, iw, bT, bU, bV, ew, ix, bW int32
	var iy, ex, ey, ez, iz, bX, eA, iA, iB, eB, eC, iC, iD, aj, iE, eD int32
	var eE, iF, iG, ak, al, iH, iI, eF, iJ, eG, eH, eI, bY, iK, iL, iM int32
	var eJ, iN, bZ, eK, eL, eM, iO, iP, am, iQ, eN, eO, iR, iS, an, b0 int32
	var iT, iU, eP, iV, eQ, eR, eS, N, iW, iX, iY, iZ, eT, i0, eU, eV int32
	var ao, O, i1, ap, b1, eW, b2, i2, aq, i3, i4, eX, i5, eY, eZ, e0 int32
	var e1, i6, e2, i7, i8, e3, i9, ar, U, ja, jb, e4, jc, as, jd, at int32
	var je, jf, E, jg, e5, e6, jh, b3, ji, jj, e7, jk, e8, b4, jl, b5 int32
	var jm, jn, e9, jo, b6, fa, fb, fc, jp, V, jq, au, b7, fd, b8, jr int32
	var b9, js, jt, fe, ju, ff, fg, fh, fi, jv, fj, jw, jx, av, jy, ca int32
	var fk, cb, jz, cc, jA, jB, fl, jC, fm, fn, W, fo, jD, fp, cd, fq int32
	var aw, ce, fr, fs, jE, cf, jF, jG, ax, ft, cg, fu, fv, jH, ch, ci int32
	var fw, cj, jI, jJ, jK, fx, jL, fy, fz, jM, jN, ck, fA, cl, jO, cm int32
	var jP, jQ, fB, jR, ay, fC, fD, fE, jS, jT, fF, cn, co, jU, jV, jW int32
	var fG, jX, fH, fI, fJ, jY, jZ, cp, fK, cq, fL, cr, j0, j1, fM, j2 int32
	var j3, az, aA, fN, fO, fP, j4, cs, ct, j5, j6, fQ, j7, fR, fS, fT int32
	var j8, cu, fU, cv, j9, cw, ka, kb, fV, kc, fW, fX, fY, kd, cx, fZ int32
	var cy, ke, cz, kf, kg, f0, kh, cA, f1, f2, f3, ki, kj, aB, kk, f4 int32
	var cB, f5, cC, kl, km, f6, kn, ko, aC, aD, f7, f8, f9, kp, cD, cE int32
	var kq, kr, ga, ks, gb, gc, gd, ge, F, kt, gf, cF, ku, cG, kv, kw int32
	var gg, kx, aE, cH, gh, gi, gj, gk, aF, ky, X, gl, kz, gm, kA, i int32
	var gn, z, A, B, gp, kB, gq, kC, gr, kD, gs, kE, gt, kF, gu, kG int32
	var cI, cJ, Y, Z, aa, ab, kH int32
	var cK, gv, kI, kJ, kK, kL, kM, gw, kN, kO, kP, kQ, kR, kS int64
	var gx, gy float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iC, iH, iL, iO, iT, iX, jm, js, jA, jJ, jP, jV, j0, j5, ka, kf
	_, _, _ = kl, kq, kv
	d = 0
	gz = m.G0
	p = gz - 48
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-8) <= 4294967288 {
		goto ae
	}
	aG = l0 + 48
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if gB == 6 {
		goto af
	}
	cM = 1
	m.StepsLeft = b - 1
	cN = Fn689(m, aG, cM)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if cN == 0 {
		cI = aG
		cJ = cM
		goto l
	}
	P = cN
ag:
	if C == 1 {
		goto ah
	}
	aH = l0 - -64
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if gE == 6 {
		goto ai
	}
	cO = 2
	m.StepsLeft = b - 1
	cP = Fn689(m, aH, cO)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	if cP == 0 {
		cI = aH
		cJ = cO
		goto l
	}
	ac = cP
aj:
	if 3 <= uint32(C) {
		goto ak
	}
	cQ = ac
	cR = 1
	cS = 0
al:
	w = cS
	x = d
	o = d
	y = cQ
	bC = d
	bD = d
	bE = cR
	bF = d
p:
	cK = int64(*(*int32)(unsafe.Add(a, uint32(p)+44)))
	ah = 1
	dW = bC & ah
	dX = bF & ah
	dY = l2 ^ ah
	h1 = m.G0
	c = h1 - 112
	m.G0 = c
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dZ
	gv = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gv
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gv
	h2 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if h2 == dZ {
		goto am
	}
	ai = P + 16
	m.StepsLeft = b - 1
	h4 = Fn10591(m, ai, 8724207)
	a = m.M
	b = m.StepsLeft
	d0 = h4 + ai
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if h5 != 0 {
		goto an
	}
	d1 = 0
ao:
	if d1 != 0 {
		goto ap
	}
	if base.B2i32(y == 0)|dY != 0 {
		goto q
	}
	d2 = y + 16
	m.StepsLeft = b - 1
	h7 = Fn10591(m, d2, 8724208)
	a = m.M
	b = m.StepsLeft
	d3 = h7 + d2
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if h8 != 0 {
		goto aq
	}
	d4 = 0
ar:
	if d4 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8716490, 0)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	i = -1
b:
	m.G0 = c + 112
	if i != 0 {
		goto as
	}
	gn = 3
at:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = gn
	if bE != 0 {
		goto d
	}
	z = w
	A = x
	B = o
r:
	if z == 0 {
		goto g
	}
	gp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if gp&64 != 0 {
		goto g
	}
	kB = *(*int32)(unsafe.Add(a, uint32(z)))
	gq = kB - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = gq
	if gq != 0 {
		goto g
	}
	if gp&128 != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn4930(m, z)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
g:
	if A == 0 {
		goto h
	}
	gr = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if gr&64 != 0 {
		goto h
	}
	kD = *(*int32)(unsafe.Add(a, uint32(A)))
	gs = kD - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = gs
	if gs != 0 {
		goto h
	}
	if gr&128 != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn4930(m, A)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
h:
	if B == 0 {
		goto d
	}
	gt = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if gt&64 != 0 {
		goto d
	}
	kF = *(*int32)(unsafe.Add(a, uint32(B)))
	gu = kF - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = gu
	if gu != 0 {
		goto d
	}
	if gt&128 != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn4930(m, B)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
d:
	m.G0 = p + 48
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn672(m, Y, ab, 0, Z, aa)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	goto d
ae:
	cL = 1
	m.StepsLeft = b - 1
	Fn671(m, cL, 7)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA == 0 {
		Y = cL
		Z = d
		aa = d
		ab = d
		goto e
	}
a:
	m.StepsLeft = b
	return
l:
	Y = 9
	Z = 4
	aa = cI
	ab = cJ
	goto e
af:
	gC = *(*int32)(unsafe.Add(a, uint32(aG)))
	P = gC
	goto ag
ak:
	ad = l0 + 80
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch gH - 4 {
	case 0:
		goto ax
	default:
	case 3:
		goto ay
	}
	cT = 3
	m.StepsLeft = b - 1
	gJ = Fn696(m, ad, p+44, cT)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if gJ != 0 {
		goto s
	}
	Y = 9
	Z = 8
	aa = ad
	ab = cT
	goto e
ah:
	cQ = d
	cR = 1
	cS = 0
	goto al
ai:
	gF = *(*int32)(unsafe.Add(a, uint32(aH)))
	ac = gF
	goto aj
t:
	if C == 3 {
		aK = d
		aL = d
		aM = d
		goto m
	}
	aI = l0 + 96
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if gM == 6 {
		goto az
	}
	cU = 4
	m.StepsLeft = b - 1
	cV = Fn689(m, aI, cU)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	if cV != 0 {
		D = cV
		goto u
	}
	Y = 9
	Z = cU
	aa = aI
	ab = 4
	goto e
s:
	Q = 0
	goto t
ax:
	gL = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = gL
	goto s
ay:
	gI = *(*int32)(unsafe.Add(a, uint32(ad)))
	Q = gI
	goto t
f:
	if Q == 0 {
		goto aA
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4 <= uint32(gW) {
		goto aB
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	g2 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	dc = 0
	h = g2
	e = I
	f = J
	g = d
	aR = g1
	k = K
	l = L
	n = d
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aR == 0 {
		w = e
		x = f
		o = g
		y = ac
		bC = k
		bD = l
		bE = d
		bF = n
		goto p
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if g3&4 != 0 {
		goto aD
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	j = g4
	dd = h + 24
aE:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if g5 == 0 {
		q = e
		r = f
		s = g
		t = k
		u = l
		v = n
		goto c
	}
	if j == 0 {
		goto aF
	}
	dj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dj == 7 {
		goto aG
	}
	a1 = dj
aH:
	if a1 == 4 {
		goto aI
	}
	a7 = a1
aJ:
	if a7 != 6 {
		af = a7
		goto n
	}
	ae = j + 16
	dt = 8496520
	if ae == dt {
		goto aK
	}
	a8 = ae
	a9 = dt
	ba = 6
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba == 0 {
		goto aM
	}
	bb = 1
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+uint32(_consts[12]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+uint32(_consts[12]))))
	if du == dv {
		a8 = a8 + bb
		a9 = a9 + bb
		ba = ba - bb
		goto aL
	}
	bc = du - dv
v:
	if bc != 0 {
		goto aN
	}
	if f == 0 {
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dw&64 != 0 {
		goto i
	}
	hm = *(*int32)(unsafe.Add(a, uint32(f)))
	dx = hm - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dx
	if dx != 0 {
		goto i
	}
	if dw&128 == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
i:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ht == 6 {
		goto aP
	}
	m.StepsLeft = b - 1
	hw = Fn4671(m, h)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	q = e
	r = hw
	s = g
	t = k
	u = l
	v = n
c:
	dc = j
	h = dd
	e = q
	f = r
	g = s
	aR = aR - 1
	k = t
	l = u
	n = v
	goto aC
m:
	I = aK
	J = aL
	K = aM
	L = 0
	goto f
u:
	if uint32(C) < 5 {
		aK = D
		aL = d
		aM = d
		goto m
	}
	aJ = l0 + 112
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if gP == 6 {
		goto aQ
	}
	cW = 5
	m.StepsLeft = b - 1
	cX = Fn689(m, aJ, cW)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if cX == 0 {
		cI = aJ
		cJ = cW
		goto l
	}
	G = cX
aR:
	if C == 5 {
		I = D
		J = G
		K = d
		L = d
		goto f
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	switch gS - 2 {
	case 0:
		goto aS
	case 1:
		H = 1
		goto w
	default:
	}
	cY = 6
	cZ = l0 + 128
	m.StepsLeft = b - 1
	c0 = Fn693(m, cZ, cY)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if c0 == 2 {
		c4 = 2
		c5 = cZ
		c6 = cY
		goto x
	}
	H = base.B2i32(c0 != 0)
w:
	if C != 7 {
		I = D
		J = G
		K = H
		L = d
		goto f
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	switch gU - 2 {
	case 0:
		aK = D
		aL = G
		aM = H
		goto m
	case 1:
		I = D
		J = G
		K = H
		L = 1
		goto f
	default:
	}
	c1 = 7
	c2 = l0 + 144
	m.StepsLeft = b - 1
	c3 = Fn693(m, c2, c1)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if c3 == 2 {
		c4 = 2
		c5 = c2
		c6 = c1
		goto x
	}
	I = D
	J = G
	K = H
	L = base.B2i32(c3 != 0)
	goto f
az:
	gN = *(*int32)(unsafe.Add(a, uint32(aI)))
	D = gN
	goto u
aQ:
	gQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	G = gQ
	goto aR
x:
	Y = 9
	Z = c4
	aa = c5
	ab = c6
	goto e
aS:
	H = 0
	goto w
aA:
	w = I
	x = J
	o = d
	y = ac
	bC = K
	bD = L
	bE = 1
	bF = d
	goto p
aB:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[13]))
	if aO == aN {
		aQ = aN
		goto y
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if gX == 1 {
		da = c7
		goto z
	}
	m.StepsLeft = b - 1
	aP = Fn3189(m, aO)
	a = m.M
	b = m.StepsLeft
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	switch gY - 1 {
	case 0:
		da = aP
		goto z
	case 1:
		goto aT
	default:
		aQ = aN
	}
y:
	db = aQ
aU:
	*(*int32)(unsafe.Add(a, uint32(p))) = db
	m.StepsLeft = b - 1
	Fn4473(m, 8397535, p)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	goto d
z:
	gZ = *(*int32)(unsafe.Add(a, uint32(da)+8))
	aQ = gZ + 16
	goto y
aT:
	c8 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if c8 != 0 {
		goto aV
	}
	c9 = 8496529
aW:
	db = c9
	goto aU
aV:
	c9 = c8 + 16
	goto aW
aD:
	j = dc
	dd = h + 16
	goto aE
aF:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[13]))
	if aT == aS {
		aV = aS
		goto A
	}
	de = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if g6 == 1 {
		dh = de
		goto B
	}
	m.StepsLeft = b - 1
	aU = Fn3189(m, aT)
	a = m.M
	b = m.StepsLeft
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	switch g7 - 1 {
	case 0:
		dh = aU
		goto B
	case 1:
		goto aX
	default:
		aV = aS
	}
A:
	di = aV
aY:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = di
	m.StepsLeft = b - 1
	Fn4474(m, 8428576, p+16)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	z = e
	A = f
	B = g
	goto r
B:
	g8 = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	aV = g8 + 16
	goto A
aX:
	df = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if df != 0 {
		goto aZ
	}
	dg = 8496529
a0:
	di = dg
	goto aY
aZ:
	dg = df + 16
	goto a0
aG:
	dk = j + 16
	dl = 8449178
	if dk == dl {
		goto a1
	}
	aW = dk
	aX = dl
	aY = 7
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 0 {
		goto a3
	}
	aZ = 1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+uint32(_consts[12]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+uint32(_consts[12]))))
	if dm == dn {
		aW = aW + aZ
		aX = aX + aZ
		aY = aY - aZ
		goto a2
	}
	a0 = dm - dn
C:
	if a0 == 0 {
		goto a4
	}
	hg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a1 = hg
	goto aH
a1:
	a0 = 0
	goto C
a3:
	a0 = 0
	goto C
a4:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if hc == 4 {
		goto a5
	}
	m.StepsLeft = b - 1
	he = Fn4660(m, h, 0)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	do = he
a6:
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = do
	q = e
	r = f
	s = g
	t = k
	u = l
	v = n
	goto c
a5:
	hd = *(*int32)(unsafe.Add(a, uint32(h)))
	do = hd
	goto a6
a7:
	m.StepsLeft = b - 1
	hZ = Fn4671(m, h)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	q = hZ
	r = f
	s = g
	t = k
	u = l
	v = n
	goto c
n:
	if af != 8 {
		bs = af
		goto D
	}
	ag = j + 16
	dE = 8394360
	if ag == dE {
		goto a8
	}
	bi = ag
	bj = dE
	bk = 8
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk == 0 {
		goto ba
	}
	bl = 1
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+uint32(_consts[12]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+uint32(_consts[12]))))
	if dF == dG {
		bi = bi + bl
		bj = bj + bl
		bk = bk - bl
		goto a9
	}
	bm = dF - dG
E:
	if bm == 0 {
		goto bb
	}
	dH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dH != 8 {
		bs = dH
		goto D
	}
	dI = 8539467
	if ag == dI {
		goto bc
	}
	bn = ag
	bo = dI
	bp = 8
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bp == 0 {
		goto be
	}
	bq = 1
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+uint32(_consts[12]))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+uint32(_consts[12]))))
	if dJ == dK {
		bn = bn + bq
		bo = bo + bq
		bp = bp - bq
		goto bd
	}
	br = dJ - dK
F:
	if br == 0 {
		goto bf
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bs = hJ
D:
	if bs != 11 {
		goto G
	}
	dL = j + 16
	dM = 8590513
	if dL == dM {
		goto bg
	}
	bt = dL
	bu = dM
	bv = 11
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bv == 0 {
		goto bi
	}
	bw = 1
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[12]))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+uint32(_consts[12]))))
	if dN == dO {
		bt = bt + bw
		bu = bu + bw
		bv = bv - bw
		goto bh
	}
	bx = dN - dO
H:
	if bx != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	hM = Fn4685(m, h)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	q = e
	r = f
	s = g
	t = k
	u = l
	v = hM
	goto c
aN:
	dA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dA != 6 {
		af = dA
		goto n
	}
	dB = 8544157
	if ae == dB {
		goto bj
	}
	bd = ae
	be = dB
	bf = 6
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf == 0 {
		goto bl
	}
	bg = 1
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+uint32(_consts[12]))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+uint32(_consts[12]))))
	if dC == dD {
		bd = bd + bg
		be = be + bg
		bf = bf - bg
		goto bk
	}
	bh = dC - dD
I:
	if bh == 0 {
		goto bm
	}
	hC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = hC
	goto n
aO:
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	goto i
bn:
	if e == 0 {
		goto j
	}
	dy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dy&64 != 0 {
		goto j
	}
	hn = *(*int32)(unsafe.Add(a, uint32(e)))
	dz = hn - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dz
	if dz != 0 {
		goto j
	}
	if dy&128 != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
j:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if hp != 6 {
		goto a7
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if hq&64 != 0 {
		q = R
		r = f
		s = g
		t = k
		u = l
		v = n
		goto c
	}
	hr = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = hr + 1
	q = R
	r = f
	s = g
	t = k
	u = l
	v = n
	goto c
aI:
	dp = j + 16
	dq = 8519440
	if dp == dq {
		goto bp
	}
	a2 = dp
	a3 = dq
	a4 = 4
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 == 0 {
		goto br
	}
	a5 = 1
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+uint32(_consts[12]))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(hh)+uint32(_consts[12]))))
	if dr == ds {
		a2 = a2 + a5
		a3 = a3 + a5
		a4 = a4 - a5
		goto bq
	}
	a6 = dr - ds
J:
	if a6 == 0 {
		goto bn
	}
	hj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = hj
	goto aJ
bp:
	a6 = 0
	goto J
br:
	a6 = 0
	goto J
aK:
	bc = 0
	goto v
aM:
	bc = 0
	goto v
bo:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto j
aP:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if hu&64 != 0 {
		q = e
		r = S
		s = g
		t = k
		u = l
		v = n
		goto c
	}
	hv = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = hv + 1
	q = e
	r = S
	s = g
	t = k
	u = l
	v = n
	goto c
bj:
	bh = 0
	goto I
bl:
	bh = 0
	goto I
bm:
	m.StepsLeft = b - 1
	hA = Fn4685(m, h)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	q = e
	r = f
	s = g
	t = hA
	u = l
	v = n
	goto c
G:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[13]))
	if bz == by {
		bB = by
		goto K
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if hV == 1 {
		dU = dR
		goto L
	}
	m.StepsLeft = b - 1
	bA = Fn3189(m, bz)
	a = m.M
	b = m.StepsLeft
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	switch hW - 1 {
	case 0:
		dU = bA
		goto L
	case 1:
		goto bs
	default:
		bB = by
	}
K:
	dV = bB
bt:
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = dV
	m.StepsLeft = b - 1
	Fn4474(m, 8575840, p+32)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	z = e
	A = f
	B = g
	goto r
bf:
	if g == 0 {
		goto k
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dP&64 != 0 {
		goto k
	}
	hO = *(*int32)(unsafe.Add(a, uint32(g)))
	dQ = hO - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	if dQ != 0 {
		goto k
	}
	if dP&128 != 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
k:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if hQ == 6 {
		goto bv
	}
	m.StepsLeft = b - 1
	hT = Fn4671(m, h)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	q = e
	r = f
	s = hT
	t = k
	u = l
	v = n
	goto c
a8:
	bm = 0
	goto E
ba:
	bm = 0
	goto E
bb:
	m.StepsLeft = b - 1
	hF = Fn4685(m, h)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	q = e
	r = f
	s = g
	t = k
	u = hF
	v = n
	goto c
bc:
	br = 0
	goto F
be:
	br = 0
	goto F
bg:
	bx = 0
	goto H
bi:
	bx = 0
	goto H
bu:
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	goto k
bv:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if hR&64 != 0 {
		q = e
		r = f
		s = T
		t = k
		u = l
		v = n
		goto c
	}
	hS = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = hS + 1
	q = e
	r = f
	s = T
	t = k
	u = l
	v = n
	goto c
L:
	hX = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	bB = hX + 16
	goto K
bs:
	dS = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if dS != 0 {
		goto bw
	}
	dT = 8496529
bx:
	dV = dT
	goto bt
bw:
	dT = dS + 16
	goto bx
am:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	i = -1
	goto b
an:
	d1 = d0
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8716556, 0)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	i = -1
	goto b
q:
	if w == 0 {
		goto M
	}
	d5 = w + 16
	m.StepsLeft = b - 1
	ia = Fn10591(m, d5, 8724208)
	a = m.M
	b = m.StepsLeft
	d6 = ia + d5
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if ib != 0 {
		goto by
	}
	d7 = 0
bz:
	if d7 == 0 {
		goto M
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[13]))
	if bH == bG {
		bJ = bG
		goto N
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	if ic == 1 {
		eb = d8
		goto O
	}
	m.StepsLeft = b - 1
	bI = Fn3189(m, bH)
	a = m.M
	b = m.StepsLeft
	id = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	switch id - 1 {
	case 0:
		eb = bI
		goto O
	case 1:
		goto bA
	default:
		bJ = bG
	}
N:
	ec = bJ
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ec
	m.StepsLeft = b - 1
	Fn4474(m, 8716470, c+48)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	i = -1
	goto b
aq:
	d4 = d3
	goto ar
M:
	if x == 0 {
		goto P
	}
	ed = x + 16
	m.StepsLeft = b - 1
	ih = Fn10591(m, ed, 8724208)
	a = m.M
	b = m.StepsLeft
	ee = ih + ed
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if ii != 0 {
		goto bC
	}
	ef = 0
bD:
	if ef == 0 {
		goto P
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[13]))
	if bL == bK {
		bN = bK
		goto Q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if ij == 1 {
		ej = eg
		goto R
	}
	m.StepsLeft = b - 1
	bM = Fn3189(m, bL)
	a = m.M
	b = m.StepsLeft
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	switch ik - 1 {
	case 0:
		ej = bM
		goto R
	case 1:
		goto bE
	default:
		bN = bK
	}
Q:
	ek = bN
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ek
	m.StepsLeft = b - 1
	Fn4474(m, 8716382, c+32)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	i = -1
	goto b
by:
	d7 = d6
	goto bz
O:
	ie = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	bJ = ie + 16
	goto N
bA:
	d9 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if d9 != 0 {
		goto bG
	}
	ea = 8496529
bH:
	ec = ea
	goto bB
bG:
	ea = d9 + 16
	goto bH
P:
	el = 0
	if dW|base.B2i32(dX == el) == el {
		goto bI
	}
	if o == 0 {
		goto o
	}
	ir = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ir == 0 {
		goto o
	}
	er = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if er == 6 {
		goto bJ
	}
	bS = er
bK:
	if bS == 3 {
		goto bL
	}
	eu = bS
bM:
	if eu != 4 {
		goto bN
	}
	ev = 4
	m.StepsLeft = b - 1
	iw = Fn4695(m, o+16, ev, 8550229, ev)
	a = m.M
	b = m.StepsLeft
	bT = base.B2i32(iw == 0)
S:
	if bT != 0 {
		goto o
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[13]))
	if bV == bU {
		bX = bU
		goto T
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if ix == 1 {
		ez = ew
		goto U
	}
	m.StepsLeft = b - 1
	bW = Fn3189(m, bV)
	a = m.M
	b = m.StepsLeft
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	switch iy - 1 {
	case 0:
		ez = bW
		goto U
	case 1:
		goto bO
	default:
		bX = bU
	}
T:
	eA = bX
bP:
	*(*int32)(unsafe.Add(a, uint32(c))) = eA
	m.StepsLeft = b - 1
	Fn4474(m, 8718089, c)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	i = -1
	goto b
bC:
	ef = ee
	goto bD
R:
	il = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	bN = il + 16
	goto Q
bE:
	eh = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if eh != 0 {
		goto bQ
	}
	ei = 8496529
bR:
	ek = ei
	goto bF
bQ:
	ei = eh + 16
	goto bR
bI:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[13]))
	if bP == bO {
		bR = bO
		goto V
	}
	em = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if in == 1 {
		ep = em
		goto W
	}
	m.StepsLeft = b - 1
	bQ = Fn3189(m, bP)
	a = m.M
	b = m.StepsLeft
	io = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	switch io - 1 {
	case 0:
		ep = bQ
		goto W
	case 1:
		goto bS
	default:
		bR = bO
	}
V:
	eq = bR
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eq
	m.StepsLeft = b - 1
	Fn4474(m, 8485347, c+16)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	i = -1
	goto b
W:
	ip = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	bR = ip + 16
	goto V
bS:
	en = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if en != 0 {
		goto bU
	}
	eo = 8496529
bV:
	eq = eo
	goto bT
bU:
	eo = en + 16
	goto bV
o:
	if y != 0 {
		goto bW
	}
bX:
	eB = 12
	eC = c + 56
	m.StepsLeft = b - 1
	iC = Fn5011(m, eC, eB, 0)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iE = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	eD = 12
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = eD
	eE = aj + iE
	iF = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(eE)+24)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kI = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(eE)+16)) = kI
	ak = *(*int32)(unsafe.Add(a, uint32(P)+12))
	al = ak + eD
	if uint32(iG) <= uint32(al) {
		goto bY
	}
	eG = aj
	eH = eB
bZ:
	if ak != 0 {
		goto b0
	}
b1:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(eI)+12)) = al
	bY = ak + 70
	iK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(iK) <= uint32(bY) {
		goto b2
	}
	bZ = eI
	eK = al
b3:
	base.MemoryCopy(m, bZ+eK+16, int32(8678405), int32(58))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = bY
X:
	if w == 0 {
		goto Y
	}
	jN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if jN == 0 {
		goto Y
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ck == 0 {
		goto b4
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	cl = fA + 7
	jO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cl) < uint32(jO) {
		ay = cl
		fC = ck
		fD = fA
		goto b5
	}
	cm = cl
b6:
	m.StepsLeft = b - 1
	jP = Fn5011(m, c+56, cm, 0)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jR = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	ay = cm
	fC = fB
	fD = jR
b5:
	fE = fC + fD
	jS = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(fE)+19)) = jS
	jT = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(fE)+16)) = jT
	fF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(fF)+12)) = ay
	cn = *(*int32)(unsafe.Add(a, uint32(w)+12))
	co = cn + ay
	jU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(jU) <= uint32(co) {
		goto b7
	}
	fH = ay
	fI = fF
b8:
	if cn != 0 {
		goto b9
	}
ca:
	jY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(jY)+12)) = co
Y:
	if x == 0 {
		goto Z
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if jZ == 0 {
		goto Z
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cp == 0 {
		goto cb
	}
	fK = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cq = fK + 9
	fL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cq) < uint32(fL) {
		az = cp
		aA = cq
		fN = fL
		fO = fK
		goto cc
	}
	cr = cq
cd:
	m.StepsLeft = b - 1
	j0 = Fn5011(m, c+56, cr, 0)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	j2 = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	az = fM
	aA = cr
	fN = j3
	fO = j2
cc:
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	fP = az + fO
	j4 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(fP)+24)) = uint8(j4)
	kO = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(fP)+16)) = kO
	cs = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ct = cs + aA
	if uint32(fN) <= uint32(ct) {
		goto ce
	}
	fR = az
	fS = aA
cf:
	if cs != 0 {
		goto cg
	}
ch:
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(j8)+12)) = ct
Z:
	if dW != 0 {
		goto ci
	}
cj:
	if bD&ah != 0 {
		goto ck
	}
cl:
	if o == 0 {
		goto cm
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kk = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if kk == 0 {
		F = aB
		goto aa
	}
	if aB == 0 {
		goto cn
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	cB = f4 + 11
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cB) < uint32(f5) {
		aC = aB
		aD = cB
		f7 = f5
		f8 = f4
		goto co
	}
	cC = cB
cp:
	m.StepsLeft = b - 1
	kl = Fn5011(m, c+56, cC, 0)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kn = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	ko = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aC = f6
	aD = cC
	f7 = ko
	f8 = kn
co:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = aD
	f9 = aC + f8
	kp = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(f9)+23)) = kp
	kQ = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(f9)+16)) = kQ
	cD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cE = cD + aD
	if uint32(f7) <= uint32(cE) {
		goto cq
	}
	gb = aC
	gc = aD
cr:
	if cD != 0 {
		goto cs
	}
ct:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ge)+12)) = cE
	F = ge
aa:
	if dX == 0 {
		goto cu
	}
	if F == 0 {
		goto cv
	}
	gf = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cF = gf + 13
	ku = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cF) < uint32(ku) {
		aE = F
		cH = cF
		gh = gf
		goto cw
	}
	cG = cF
cx:
	m.StepsLeft = b - 1
	kv = Fn5011(m, c+56, cG, 0)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kx = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	aE = gg
	cH = cG
	gh = kx
cw:
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cH
	gi = aE + gh
	kR = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(gi)+21)) = kR
	kS = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(gi)+16)) = kS
	gj = aE
	gk = cH
cy:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gk
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gj + 16
	m.StepsLeft = b - 1
	aF = Fn1360(m, 1, c - -64)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gl = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if gl&64 != 0 {
		i = aF
		goto b
	}
	kz = *(*int32)(unsafe.Add(a, uint32(X)))
	gm = kz - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = gm
	if gm != 0 {
		i = aF
		goto b
	}
	if gl&128 != 0 {
		goto cz
	}
	m.StepsLeft = b - 1
	Fn4930(m, X)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	i = aF
	goto b
ab:
	bT = 1
	goto S
bJ:
	es = 6
	m.StepsLeft = b - 1
	is = Fn4695(m, o+16, es, 8424125, es)
	a = m.M
	b = m.StepsLeft
	if is == 0 {
		goto ab
	}
	it = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bS = it
	goto bK
bL:
	et = 3
	m.StepsLeft = b - 1
	iu = Fn4695(m, o+16, et, 8399441, et)
	a = m.M
	b = m.StepsLeft
	if iu == 0 {
		goto ab
	}
	iv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eu = iv
	goto bM
bN:
	bT = 0
	goto S
U:
	iz = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	bX = iz + 16
	goto T
bO:
	ex = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if ex != 0 {
		goto cA
	}
	ey = 8496529
cB:
	eA = ey
	goto bP
cA:
	ey = ex + 16
	goto cB
cC:
	eL = 12
	eM = c + 56
	m.StepsLeft = b - 1
	iO = Fn5011(m, eM, eL, 0)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iQ = *(*int32)(unsafe.Add(a, uint32(am)+12))
	eN = 12
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = eN
	eO = iQ + am
	iR = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(eO)+24)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kJ = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(eO)+16)) = kJ
	an = *(*int32)(unsafe.Add(a, uint32(P)+12))
	b0 = an + eN
	if uint32(iS) <= uint32(b0) {
		goto cD
	}
	eQ = eL
	eR = am
cE:
	if an != 0 {
		goto cF
	}
cG:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = b0
	N = an + 13
	iW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(iW) <= uint32(N) {
		goto cH
	}
	eT = eS
cI:
	i0 = 61
	*(*uint8)(unsafe.Add(a, uint32(N+eT+15))) = uint8(i0)
	eU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(eU)+12)) = N
	eV = y + 16
	ao = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if dY != 0 {
		goto cJ
	}
	as = N + ao
	jd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(jd) <= uint32(as) {
		goto cK
	}
	e5 = N
	e6 = eU
cL:
	if ao != 0 {
		goto cM
	}
cN:
	jh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(jh)+12)) = as
cO:
	if cK <= 0 {
		goto X
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b3 != 0 {
		goto cP
	}
	b5 = 10
cQ:
	m.StepsLeft = b - 1
	jm = Fn5011(m, c+56, b5, 0)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jo = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	b6 = e9
	fa = b5
	fb = jo
cR:
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = fa
	fc = b6 + fb
	jp = int32(*(*uint16)(unsafe.Add(a, _consts[24])))
	*(*uint16)(unsafe.Add(a, uint32(fc)+24)) = uint16(jp)
	kK = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(fc)+16)) = kK
	m.StepsLeft = b - 1
	V = Fn1107(m, 8616386, 21, cK, 0)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(V)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b7 != 0 {
		goto cS
	}
	b9 = au
cT:
	m.StepsLeft = b - 1
	js = Fn5011(m, c+56, b9, 0)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ju = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	ff = b9
	fg = fe
	fh = ju
cU:
	if au != 0 {
		goto cV
	}
cW:
	jv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(jv)+12)) = ff
	fj = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if fj&64 != 0 {
		goto ac
	}
	if fj&128 != 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	Fn4930(m, V)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
ac:
	jx = m.G0
	av = jx - 16
	m.G0 = av
	m.StepsLeft = b - 1
	jy = Fn10417(m, av)
	a = m.M
	b = m.StepsLeft
	if jy != 0 {
		goto cY
	}
	kM = *(*int64)(unsafe.Add(a, uint32(av)))
	gw = kM
cZ:
	m.G0 = av + 16
	gx = base.F64_convert_i64_s(cK - gw)
	if base.F64_lt(gx, float64(0)) != 0 {
		goto c0
	}
	gy = gx
c1:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ca == 0 {
		goto c2
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	cb = fk + 10
	jz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cb) < uint32(jz) {
		fm = cb
		fn = fk
		W = ca
		goto c3
	}
	cc = cb
c4:
	m.StepsLeft = b - 1
	jA = Fn5011(m, c+56, cc, 0)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jC = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	fm = cc
	fn = jC
	W = fl
c3:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = fm
	fo = fn + W
	jD = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(fo)+24)) = uint16(jD)
	kN = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(fo)+16)) = kN
	fp = c + 111
	cd = base.I32_trunc_sat_f64_s(gy)
	if cd < 0 {
		goto c5
	}
	jG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(jG)
	ax = cd
	ft = fp
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = ft - 1
	fu = 10
	fv = base.I32_div_u_s(ax, fu)
	jH = ax - fv*fu | 48
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(jH)
	if 9 < uint32(ax) {
		ax = fv
		ft = cg
		goto c6
	}
	ch = cg
c7:
	ci = fp - ch
	fw = *(*int32)(unsafe.Add(a, uint32(W)+12))
	cj = ci + fw
	jI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(jI) <= uint32(cj) {
		goto c8
	}
	fy = fw
	fz = W
c9:
	if ci != 0 {
		goto da
	}
db:
	jM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(jM)+12)) = cj
	goto X
bW:
	iB = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if iB != 0 {
		goto cC
	}
	goto bX
bY:
	m.StepsLeft = b - 1
	iH = Fn5011(m, eC, al, 0)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iJ = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	eG = eF
	eH = iJ
	goto bZ
b0:
	base.MemoryCopy(m, eG+eH+16, ai, ak)
	goto b1
b2:
	m.StepsLeft = b - 1
	iL = Fn5011(m, c+56, bY, 0)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iN = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	bZ = eJ
	eK = iN
	goto b3
cD:
	m.StepsLeft = b - 1
	iT = Fn5011(m, eM, b0, 0)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iV = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	eQ = iV
	eR = eP
	goto cE
cF:
	base.MemoryCopy(m, eQ+eR+16, ai, an)
	goto cG
cH:
	m.StepsLeft = b - 1
	iX = Fn5011(m, c+56, N, 0)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eT = iZ
	goto cI
cP:
	e8 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	b4 = e8 + 10
	jl = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(b4) < uint32(jl) {
		b6 = b3
		fa = b4
		fb = e8
		goto cR
	}
	b5 = b4
	goto cQ
dc:
	if E == 0 {
		i = at
		goto b
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if ji&64 != 0 {
		i = at
		goto b
	}
	jj = *(*int32)(unsafe.Add(a, uint32(E)))
	e7 = jj - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = e7
	if e7 != 0 {
		i = at
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, E)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	i = at
	goto b
cJ:
	m.StepsLeft = b - 1
	O = Fn849(m, eV, ao)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(O)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b1 != 0 {
		goto dd
	}
	aq = ap
de:
	m.StepsLeft = b - 1
	i3 = Fn5011(m, c+56, aq, 1)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if base.B2i32(i3 == 0)|base.B2i32(aq == -1) != 0 {
		e2 = 0
		goto df
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	i5 = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	eY = eX
	eZ = aq
	e0 = i5
dg:
	if ap != 0 {
		goto dh
	}
di:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(i6)+12)) = eZ
	e2 = 1
df:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if i7&64 != 0 {
		goto ad
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(O)))
	e3 = i8 - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = e3
	if e3 != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn4930(m, O)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
ad:
	if e2 != 0 {
		goto cO
	}
	ar = -1
	U = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if U == 0 {
		i = ar
		goto b
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if ja&64 != 0 {
		i = ar
		goto b
	}
	jb = *(*int32)(unsafe.Add(a, uint32(U)))
	e4 = jb - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = e4
	if e4 != 0 {
		i = ar
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, U)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	i = ar
	goto b
dd:
	eW = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = eW + ap
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(b2) < uint32(i2) {
		eY = b1
		eZ = b2
		e0 = eW
		goto dg
	}
	aq = b2
	goto de
dh:
	e1 = 16
	base.MemoryCopy(m, eY+e0+e1, O+e1, ap)
	goto di
cK:
	at = -1
	m.StepsLeft = b - 1
	je = Fn5011(m, c+56, as, 1)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if base.B2i32(je == 0)|base.B2i32(as == -1) != 0 {
		goto dc
	}
	jg = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e5 = jg
	e6 = E
	goto cL
cM:
	base.MemoryCopy(m, e5+e6+16, eV, ao)
	goto cN
cS:
	fd = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b8 = fd + au
	jr = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(b8) < uint32(jr) {
		ff = b8
		fg = b7
		fh = fd
		goto cU
	}
	b9 = b8
	goto cT
cV:
	fi = 16
	base.MemoryCopy(m, fg+fh+fi, V+fi, au)
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn10608(m, V)
	a = m.M
	b = m.StepsLeft
	goto ac
cY:
	m.StepsLeft = b - 1
	kL = Fn10421(m, 0)
	a = m.M
	b = m.StepsLeft
	gw = kL
	goto cZ
c0:
	gy = float64(0)
	goto c1
c2:
	cc = 10
	goto c4
c5:
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(fq)
	aw = fq - cd
	ce = c + 110
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = 10
	fs = base.I32_div_u_s(aw, fr)
	jE = aw - fs*fr | 48
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(jE)
	cf = ce - 1
	if 9 < uint32(aw) {
		aw = fs
		ce = cf
		goto dj
	}
	jF = 45
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(jF)
	ch = cf
	goto c7
c8:
	m.StepsLeft = b - 1
	jJ = Fn5011(m, c+56, cj, 0)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jL = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	fy = jL
	fz = fx
	goto c9
da:
	base.MemoryCopy(m, fy+fz+16, ch, ci)
	goto db
b4:
	cm = 7
	goto b6
b7:
	m.StepsLeft = b - 1
	jV = Fn5011(m, c+56, co, 0)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jX = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	fH = jX
	fI = fG
	goto b8
b9:
	fJ = 16
	base.MemoryCopy(m, fH+fI+fJ, w+fJ, cn)
	goto ca
cb:
	cr = 9
	goto cd
ce:
	m.StepsLeft = b - 1
	j5 = Fn5011(m, c+56, ct, 0)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	j7 = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	fR = fQ
	fS = j7
	goto cf
cg:
	fT = 16
	base.MemoryCopy(m, fR+fS+fT, x+fT, cs)
	goto ch
ci:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cu == 0 {
		goto dk
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cv = fU + 8
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cv) < uint32(j9) {
		fW = cu
		fX = cv
		fY = fU
		goto dl
	}
	cw = cv
dm:
	m.StepsLeft = b - 1
	ka = Fn5011(m, c+56, cw, 0)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kc = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	fW = fV
	fX = cw
	fY = kc
dl:
	*(*int64)(unsafe.Add(a, uint32(fW+fY)+16)) = 7310034214939992123
	kd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(kd)+12)) = fX
	goto cj
dk:
	cw = 8
	goto dm
ck:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cx == 0 {
		goto dn
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = fZ + 10
	ke = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cy) < uint32(ke) {
		cA = cx
		f1 = cy
		f2 = fZ
		goto do
	}
	cz = cy
dp:
	m.StepsLeft = b - 1
	kf = Fn5011(m, c+56, cz, 0)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kh = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	cA = f0
	f1 = cz
	f2 = kh
do:
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = f1
	f3 = cA + f2
	ki = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(f3)+24)) = uint16(ki)
	kP = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(f3)+16)) = kP
	goto cl
dn:
	cz = 10
	goto dp
cm:
	kj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	F = kj
	goto aa
cn:
	cC = 11
	goto cp
cq:
	m.StepsLeft = b - 1
	kq = Fn5011(m, c+56, cE, 0)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ks = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	gb = ga
	gc = ks
	goto cr
cs:
	gd = 16
	base.MemoryCopy(m, gb+gc+gd, o+gd, cD)
	goto ct
cu:
	kt = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gj = F
	gk = kt
	goto cy
cv:
	cG = 13
	goto cx
cz:
	m.StepsLeft = b - 1
	Fn10608(m, X)
	a = m.M
	b = m.StepsLeft
	i = aF
	goto b
as:
	gn = 2
	goto at
au:
	m.StepsLeft = b - 1
	Fn10608(m, z)
	a = m.M
	b = m.StepsLeft
	goto g
av:
	m.StepsLeft = b - 1
	Fn10608(m, A)
	a = m.M
	b = m.StepsLeft
	goto h
aw:
	m.StepsLeft = b - 1
	Fn10608(m, B)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn1290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bZ, e1, e2, i, ax, b0, ay, b1, e3, az, b2, e4, e5, b3, e6 int32
	var b4, b5, b6, o, e, e7, b7, aA, e8, d, j, e9, F, aB, G, aC int32
	var k, aD, b8, aE, b9, fa, aF, fb, fc, ca, fd, cb, cc, cd, ce, fe int32
	var aG, cf, aH, cg, ff, aI, fg, fh, ch, fi, ci, cj, ck, fj, cl, fk int32
	var fl, fm, fn, fo, H, fp, fq, cm, fr, cn, I, fs, ft, co, fu, cp int32
	var fv, fw, t, u, p, c, f, n, fx, ab, fy, cq, cr, fz, cs, fA int32
	var fB, fC, aJ, ct, v, fD, fE, cu, cv, cw, aK, cx, aL, cy, fF, ac int32
	var fG, fH, cz, fI, cA, cB, cC, fJ, ad, aM, cD, cE, aN, cF, cG, fK int32
	var cH, cI, cJ, cK, fL, aO, fM, cL, cM, aP, J, aQ, K, aR, cN, fN int32
	var fO, aS, cO, cP, cQ, aT, aU, fP, fQ, fR, cR, cS, cT, fS, fT, cU int32
	var ae, aV, cV, g, w, fU, af, fV, cW, fW, cX, fX, aW, cY, fY, aX int32
	var cZ, x, fZ, f0, c0, f1, c1, B, c2, c3, aY, c4, aZ, c5, f2, ag int32
	var f3, f4, c6, f5, c7, c8, c9, f6, da, f7, a0, db, dc, dd, a1, L int32
	var a2, N, a3, de, f8, f9, a4, df, dg, dh, a5, a6, ga, gb, gc, di int32
	var dj, dk, dl, dm, dn, gd, a7, ge, do, dp, gf, gg, gh, a8, gi, dq int32
	var dr, a9, O, ba, P, bb, ds, gj, gk, bc, dt, du, dv, bd, be, gl int32
	var gm, gn, dw, bf, dx, dy, dz, q, gp, bg, ah, dA, dB, dC, bh, bi int32
	var bj, bk, gq, gr, dD, dE, bl, dF, gs, dG, dH, dI, dJ, bm, bn, bo int32
	var bp, gt, gu, dK, dL, bq, gv, dM, dN, gw, gx, gy, y, dO, gz, gA int32
	var br, bs, gB, dP, bt, dQ, ai, aj, gC, dR, gD, gE, dS, bu, dT, bv int32
	var ak, gF, gG, bw, gH, dU, dV, Q, r, gI, R, dW, dX, dY, gJ, al int32
	var gK, bx, dZ, by, S, T, bz, gL, gM, d0, d1, d2, am, an, gN, gO int32
	var gP, gQ, z, d3, gR, gS, bA, bB, gT, d4, bC, d5, ao, ap, gU, d6 int32
	var gV, gW, d7, bD, d8, bE, d9, gX, gY, bF, U, bG, ea, bH, eb, gZ int32
	var bI, g0, g1, ec, g2, ed, ee, ef, g3, aq, eg, eh, bJ, ar, g4, ei int32
	var ej, g5, as, g6, at, g7, ek, g8, el, g9, em, en, eo, ep, bK, C int32
	var eq, ha, hb, bL, D, er, hc, E, hd, he, s, es, hf, au, et, eu int32
	var ev, bM, h, ew, V, hg, ex, bN, l, bO, ey, bP, hh, hi, hj, ez int32
	var bQ, hk, W, eA, eB, eC, av, eD, bR, aw, eE, bS, eF, hl, eG, hm int32
	var eH, eI, bT, eJ, eK, eL, bU, hn, ho, eM, hp, eN, eO, bV, eP, eQ int32
	var eR, hq, X, hr, hs, ht, eS, hu, eT, bW, Y, hv, hw, eU, hx, eV int32
	var bX, Z, hy, hz, eW, hA, eX, hB, eY, bY, hC, hD, hE, aa, hF, hG int32
	var eZ, hH, e0 int32
	_, _, _, _, _, _, _, _, _, _, _ = e4, fb, fg, fG, f3, gx, gz, gR, g0, hh, hn
	A = 0
	if l5 != 0 {
		goto S
	}
	bZ = 12712160
T:
	e1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	if e2 != 0 {
		goto U
	}
	if l5 != 0 {
		goto V
	}
	F = 936
W:
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[30])))
	if aB == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if G == 0 {
		goto p
	}
	if l5 != 0 {
		goto X
	}
	aC = 12712144
Y:
	if l5 != 0 {
		goto Z
	}
	k = 944
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	if aD != 0 {
		goto ab
	}
	aF = G
ac:
	m.StepsLeft = b - 1
	fb = Fn5011(m, aC, aF, 0)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	fd = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	cb = fd
	cc = ca
	cd = aF
ad:
	if G != 0 {
		goto ae
	}
af:
	fe = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(fe)+12)) = cd
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	if aG != 0 {
		goto ag
	}
	aI = l1
ah:
	m.StepsLeft = b - 1
	fg = Fn5011(m, aC, aI, 0)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	fi = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	ci = ch
	cj = aI
	ck = fi
ai:
	if l1 != 0 {
		goto aj
	}
ak:
	fj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(fj)+12)) = cj
	cl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	fk = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	m.StepsLeft = b - 1
	fl = Fn4988(m, cl+16, fk)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fl
	fn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[30])))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = fo + l1
	H = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[30])))
	if H != 0 {
		goto al
	}
am:
	if l5 != 0 {
		goto an
	}
	cn = 12712140
ao:
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	if I != 0 {
		goto ap
	}
aq:
	if l5 != 0 {
		goto ar
	}
	cp = 12712148
as:
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	m.StepsLeft = b
	return
d:
	p = u
	c = aA
	f = t
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch p {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	case 4:
		goto ax
	case 5:
		goto ay
	default:
	}
	if d-f < 2 {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[31]))))
	if g6&32 != 0 {
		goto az
	}
	if 33 <= uint32(as) {
		goto aA
	}
aB:
	E = f + 1
i:
	m.StepsLeft = b - 1
	Fn1291(m, e, f, E)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	s = E
f:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30]))) = 2
	ev = s
aC:
	p = 3
	c = ev
	goto e
aD:
	t = aA
	u = 6
	goto d
aE:
	t = A
	u = 5
	goto d
aF:
	t = A
	u = 4
	goto d
aG:
	t = A
	u = 3
	goto d
aH:
	t = A
	u = 2
	goto d
aI:
	t = A
	u = 1
	goto d
aJ:
	t = A
	u = 0
	goto d
S:
	bZ = 12712024
	goto T
U:
	if l5 != 0 {
		goto aK
	}
	i = 936
aL:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if ax != 0 {
		goto aM
	}
	az = l1
aN:
	if l5 != 0 {
		goto aO
	}
	b2 = 12712136
aP:
	m.StepsLeft = b - 1
	e4 = Fn5011(m, b2, az, 0)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	e6 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	b4 = b3
	b5 = az
	b6 = e6
aQ:
	if l1 != 0 {
		goto aR
	}
aS:
	if l5 != 0 {
		goto aT
	}
	o = 912
aU:
	if l5 != 0 {
		goto aV
	}
	e = 12712112
aW:
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(e7)+12)) = b5
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	aA = b7 + 16
	e8 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	d = aA + e8
	if l5 != 0 {
		goto aX
	}
	j = 976
aY:
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	switch e9 {
	case 0:
		goto aI
	case 1:
		goto aH
	case 2:
		goto aG
	case 3:
		goto aF
	case 4:
		goto aE
	case 5:
		goto aD
	default:
		goto aJ
	}
aK:
	i = 800
	goto aL
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = b0 + l1
	if l5 != 0 {
		goto aZ
	}
	b1 = 940
a0:
	e3 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[30])))
	if uint32(ay) < uint32(e3) {
		b4 = ax
		b5 = ay
		b6 = b0
		goto aQ
	}
	az = ay
	goto aN
aZ:
	b1 = 804
	goto a0
aO:
	b2 = 12712000
	goto aP
a:
	m.StepsLeft = b
	return
aR:
	base.MemoryCopy(m, b4+b6+16, l0, l1)
	goto aS
aT:
	o = 776
	goto aU
aV:
	e = 12711976
	goto aW
aX:
	j = 840
	goto aY
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	m.StepsLeft = b - 1
	fv = Fn4988(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fv
	m.StepsLeft = b
	return
V:
	F = 800
	goto W
X:
	aC = 12712008
	goto Y
Z:
	k = 808
	goto aa
ab:
	b8 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = b8 + G
	if l5 != 0 {
		goto a1
	}
	b9 = 948
a2:
	fa = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[30])))
	if uint32(aE) < uint32(fa) {
		cb = b8
		cc = aD
		cd = aE
		goto ad
	}
	aF = aE
	goto ac
a1:
	b9 = 812
	goto a2
ae:
	ce = 16
	base.MemoryCopy(m, cb+cc+ce, aB+ce, G)
	goto af
ag:
	cf = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = cf + l1
	if l5 != 0 {
		goto a3
	}
	cg = 948
a4:
	ff = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[30])))
	if uint32(aH) < uint32(ff) {
		ci = aG
		cj = aH
		ck = cf
		goto ai
	}
	aI = aH
	goto ah
a3:
	cg = 812
	goto a4
aj:
	base.MemoryCopy(m, ci+ck+16, l0, l1)
	goto ak
al:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if fp&64 != 0 {
		goto q
	}
	fq = *(*int32)(unsafe.Add(a, uint32(H)))
	cm = fq - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4930(m, H)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[30]))) = 0
	goto am
an:
	cn = 12712004
	goto ao
ap:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if fs&64 != 0 {
		goto r
	}
	ft = *(*int32)(unsafe.Add(a, uint32(I)))
	co = ft - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = co
	if co != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4930(m, I)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30]))) = 0
	goto aq
ar:
	cp = 12712012
	goto as
b:
	ew = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if uint32(h) <= uint32(d) {
		goto a5
	}
	V = 0
a6:
	if V != 0 {
		goto a7
	}
	ex = ew
a8:
	*(*int32)(unsafe.Add(a, uint32(ex)+12)) = V
	if l5 != 0 {
		goto a9
	}
	bN = 12712144
ba:
	if l5 != 0 {
		goto bb
	}
	l = 944
bc:
	bO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	if bO != 0 {
		goto bd
	}
	bP = 0
	m.StepsLeft = b - 1
	hh = Fn5011(m, bN, bP, bP)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(hj)+12)) = ez
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	if bQ == ez {
		goto be
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	W = bP
	eA = hk
	eB = bQ
bf:
	eC = 0
	*(*uint8)(unsafe.Add(a, uint32(eA+eB)+16)) = uint8(eC)
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	if l4&12 == eC {
		eY = W
		bY = av
		goto bg
	}
	eD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	bR = eD + 16
	aw = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	if av == 0 {
		eH = W
		eI = bR
		bT = aw
		goto s
	}
	eE = *(*int32)(unsafe.Add(a, uint32(av)+12))
	bS = eE + aw
	if l5 != 0 {
		goto bh
	}
	eF = 948
bi:
	hl = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[30])))
	if uint32(bS) < uint32(hl) {
		eN = W
		eO = bR
		bV = aw
		eP = av
		eQ = eE
		eR = bS
		goto bj
	}
	eJ = W
	eK = bR
	eL = aw
	bU = bS
bk:
	m.StepsLeft = b - 1
	hn = Fn5011(m, bN, bU, 0)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	hp = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	eN = eJ
	eO = eK
	bV = eL
	eP = eM
	eQ = hp
	eR = bU
bj:
	if bV != 0 {
		goto bl
	}
bm:
	hq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(hq)+12)) = eR
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	hr = *(*int32)(unsafe.Add(a, uint32(X)+12))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if hs&64 != 0 {
		goto t
	}
	ht = *(*int32)(unsafe.Add(a, uint32(X)))
	eS = ht - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = eS
	if eS != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4930(m, X)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))) = 0
	if l5 != 0 {
		goto bn
	}
	eT = 12712140
bo:
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0
	if l5 != 0 {
		goto bp
	}
	bW = 928
bq:
	Y = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[30])))
	if Y != 0 {
		goto br
	}
bs:
	if l5 != 0 {
		goto bt
	}
	eV = 12712132
bu:
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	if l5 != 0 {
		goto bv
	}
	bX = 984
bw:
	Z = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[30])))
	if Z != 0 {
		goto bx
	}
by:
	if l5 != 0 {
		goto bz
	}
	eX = 12712188
bA:
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	eY = eN + hr
	bY = hB
bg:
	hC = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	m.StepsLeft = b - 1
	hD = Fn4988(m, bY+16, hC)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	if aa != 0 {
		goto bB
	}
bC:
	if l5 != 0 {
		goto bD
	}
	e0 = 12712148
bE:
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = hD
	*(*int32)(unsafe.Add(a, uint32(l3))) = eY
	m.StepsLeft = b
	return
bF:
	h = f
	goto b
h:
	goto bF
k:
	p = 0
	c = bM
	goto e
bG:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	p = 1
	c = eu
	goto e
v:
	switch et - 4 {
	case 0, 2, 3, 4:
		goto bG
	case 1:
		ev = au
		goto aC
	case 5:
		bM = au
		goto k
	default:
		eu = au
		goto u
	}
bH:
	es = c + 1
	m.StepsLeft = b - 1
	Fn1291(m, e, c, es)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	au = es
	et = 9
	goto v
l:
	ar = bJ + 1
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(ar) {
		h = c
		goto b
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	ei = ar + 1
	if g4 == 32 {
		ar = ei
		goto bI
	}
	ej = ei - 1
	m.StepsLeft = b - 1
	Fn1291(m, e, c, ej)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30]))) = 5
	p = 6
	f = ej
	goto e
bJ:
	if dm != 32 {
		s = c
		goto f
	}
	aq = c + 2
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(aq) {
		h = c
		goto b
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	eh = aq + 1
	if eg == 32 {
		aq = eh
		goto bK
	}
	if eg != 61 {
		s = c
		goto f
	}
	bJ = eh - 1
	goto l
w:
	dp = do + 1
	m.StepsLeft = b - 1
	Fn1291(m, e, g, dp)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[30])))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	if gh == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	gi = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if gi != 4 {
		goto c
	}
	dq = 8505691
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(a8+16))))
	if dr != 0 {
		goto bL
	}
	dv = dq
bM:
	bd = dv
	be = 0
x:
	m.StepsLeft = b - 1
	gl = Fn10497(m, be)
	a = m.M
	b = m.StepsLeft
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	m.StepsLeft = b - 1
	gn = Fn10497(m, gm)
	a = m.M
	b = m.StepsLeft
	if gl-gn != 0 {
		goto c
	}
	if l5 != 0 {
		goto bN
	}
	dw = 12712184
bO:
	bf = *(*int32)(unsafe.Add(a, uint32(dw)))
	if bf == 0 {
		goto j
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if dx == 0 {
		goto j
	}
	if l5 != 0 {
		goto bP
	}
	dy = 12712180
bQ:
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	m.StepsLeft = b - 1
	q = Fn837(m, bf+16, dx)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	if dz != 0 {
		goto bR
	}
	bg = 12712204
bS:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if ah == 0 {
		goto m
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if dA == 4 {
		goto bT
	}
	dG = ah
	dH = dA
bU:
	if dH == 5 {
		goto bV
	}
bW:
	m.StepsLeft = b - 1
	Fn836(m, q)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
c:
	bM = dp
	goto k
y:
	m.StepsLeft = b - 1
	Fn1291(m, e, g, a7)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	bM = a7
	goto k
bX:
	dn = g + 1
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if gd == 62 {
		do = dn
		goto w
	}
	a7 = dn
	goto y
n:
	a7 = g + 1
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30]))) = 3
	p = 4
	c = g
	goto e
bY:
	if 26 <= uint32((w-97)&255) {
		goto n
	}
	goto z
ay:
	if d-c < 2 {
		h = c
		goto b
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dl == 61 {
		bJ = c
		goto l
	}
	if dl != 32 {
		s = c
		goto f
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dm != 61 {
		goto bJ
	}
	bJ = c + 1
	goto l
ax:
	if uint32(d) <= uint32(c) {
		h = c
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(65 <= uint32(aW))&(base.B2i32(uint32(aW) < 91)|base.B2i32(uint32((aW-97)&255) <= 25)) == 0 {
		goto bZ
	}
	aX = 0
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = aX + c + 1
	if uint32(d) <= uint32(cZ) {
		h = c
		goto b
	}
	x = aX + 1
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	f0 = int32(*(*int8)(unsafe.Add(a, uint32(fZ)+uint32(_consts[32]))))
	if f0 < 0 {
		aX = x
		goto b0
	}
	c0 = x + c
	m.StepsLeft = b - 1
	Fn1291(m, e, c, c0)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if l5 != 0 {
		goto b1
	}
	c1 = 12712120
b2:
	if l5 != 0 {
		goto b3
	}
	B = 920
b4:
	c2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[30])))
	if c2 == 0 {
		ag = x
		goto A
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = c3
	aY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[30])))
	if aY == c3 {
		ag = x
		goto A
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = c4 + x
	if l5 != 0 {
		goto b5
	}
	c5 = 924
b6:
	f2 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[30])))
	if uint32(aZ) < uint32(f2) {
		c7 = aZ
		c8 = aY
		c9 = c4
		goto b7
	}
	ag = aZ
A:
	m.StepsLeft = b - 1
	f3 = Fn5011(m, c1, ag, 0)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[30])))
	f5 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	c7 = ag
	c8 = c6
	c9 = f5
b7:
	if x != 0 {
		goto b8
	}
b9:
	f6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(f6)+12)) = c7
	if l5 != 0 {
		goto ca
	}
	da = 992
cb:
	f7 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[30])))
	if f7 == 1 {
		goto cc
	}
cd:
	dj = 0
ce:
	if l5 != 0 {
		goto cf
	}
	dk = 12712196
cg:
	*(*int32)(unsafe.Add(a, uint32(dk))) = dj
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30]))) = 4
	p = 5
	c = c0
	goto e
aw:
	if l5 != 0 {
		goto ch
	}
	ae = 944
ci:
	if l5 != 0 {
		goto cj
	}
	aV = 952
ck:
	if l5 != 0 {
		goto cl
	}
	cV = 12712144
cm:
	g = c
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d-g < 2 {
		h = g
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	fU = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[33]))))
	if fU < 0 {
		goto co
	}
	if uint32(w) <= 62 {
		goto cp
	}
	if 90 < uint32(w) {
		goto bY
	}
	if uint32(w) <= 64 {
		goto n
	}
	goto z
av:
	if uint32(d) <= uint32(c) {
		h = c
		goto b
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	fC = int32(*(*int8)(unsafe.Add(a, uint32(fB)+uint32(_consts[34]))))
	if 0 <= fC {
		goto bH
	}
	aJ = 0
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = aJ + c + 1
	if uint32(d) <= uint32(ct) {
		h = c
		goto b
	}
	v = aJ + 1
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	fE = int32(*(*int8)(unsafe.Add(a, uint32(fD)+uint32(_consts[34]))))
	if fE < 0 {
		aJ = v
		goto cq
	}
	cu = v + c
	cv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	if cv == 0 {
		ac = v
		goto B
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = cw
	aK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	if aK == cw {
		ac = v
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = cx + v
	if l5 != 0 {
		goto cr
	}
	cy = 916
cs:
	fF = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[30])))
	if uint32(aL) < uint32(fF) {
		cA = aL
		cB = aK
		cC = cx
		goto ct
	}
	ac = aL
B:
	m.StepsLeft = b - 1
	fG = Fn5011(m, e, ac, 0)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	fI = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cA = ac
	cB = cz
	cC = fI
ct:
	if v != 0 {
		goto cu
	}
cv:
	fJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(fJ)+12)) = cA
	ad = 16
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	cD = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if uint32(ad-16) < uint32(cD) {
		goto cx
	}
	if l5 != 0 {
		goto cy
	}
	cG = 1000
cz:
	fK = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[30])))
	m.StepsLeft = b - 1
	cH = Fn4501(m, fK, aM+16, cD)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto cA
	}
	if l5 != 0 {
		goto cB
	}
	cK = 12712172
cC:
	fL = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = fL
	aO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	fM = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if fM != 4 {
		goto C
	}
	cL = 8505691
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aO+16))))
	if cM != 0 {
		goto cD
	}
	cQ = cL
cE:
	aT = cQ
	aU = 0
D:
	m.StepsLeft = b - 1
	fP = Fn10497(m, aU)
	a = m.M
	b = m.StepsLeft
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	m.StepsLeft = b - 1
	fR = Fn10497(m, fQ)
	a = m.M
	b = m.StepsLeft
	if fP-fR != 0 {
		goto C
	}
	if l5 != 0 {
		goto cF
	}
	cR = 12712192
cG:
	*(*int32)(unsafe.Add(a, uint32(cR))) = 1
cH:
	cT = 2
cI:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30]))) = cT
	m.StepsLeft = b - 1
	Fn1291(m, e, c, cu)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	if fT != 0 {
		goto cJ
	}
	cU = 3
cK:
	au = cu
	et = cU
	goto v
au:
	n = c
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(n) {
		h = n
		goto b
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if fx != 60 {
		goto cM
	}
	cs = n + 1
	m.StepsLeft = b - 1
	Fn1291(m, e, n, cs)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30]))) = 1
	p = 2
	c = cs
	goto e
at:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30]))) = 0
	eu = c
	goto u
cM:
	ab = n + 1
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(ab) {
		h = n
		goto b
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	cq = ab + 1
	if fy != 60 {
		ab = cq
		goto cN
	}
	cr = cq - 1
	m.StepsLeft = b - 1
	Fn1291(m, e, n, cr)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	n = cr
	goto cL
cr:
	cy = 780
	goto cs
cu:
	base.MemoryCopy(m, cB+cC+16, c, v)
	goto cv
cx:
	cE = aM + ad
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if uint32(aN-65) < 26 {
		goto cO
	}
	cF = aN
cP:
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(cF)
	ad = ad + 1
	goto cw
cO:
	cF = aN | 32
	goto cP
cy:
	cG = 864
	goto cz
cA:
	if l5 != 0 {
		goto cQ
	}
	cI = 12712172
cR:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	cT = cJ
	goto cI
cQ:
	cI = 12712036
	goto cR
cB:
	cK = 12712036
	goto cC
C:
	if l5 != 0 {
		goto cS
	}
	cS = 12712192
cT:
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	goto cH
cD:
	aP = aO + 17
	J = cL
	aQ = 3
	K = cM
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	cN = 0
	if base.B2i32(aR == cN)|base.B2i32(aQ == cN) != 0 {
		aT = J
		aU = K
		goto D
	}
	if K != aR {
		goto cV
	}
cW:
	aS = 1
	cO = J + aS
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if cP != 0 {
		aP = aP + aS
		J = cO
		aQ = aQ - aS
		K = cP
		goto cU
	}
	cQ = cO
	goto cE
cV:
	m.StepsLeft = b - 1
	fN = Fn10497(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fO = Fn10497(m, aR)
	a = m.M
	b = m.StepsLeft
	if fN != fO {
		aT = J
		aU = K
		goto D
	}
	goto cW
cF:
	cR = 12712056
	goto cG
cS:
	cS = 12712056
	goto cT
cJ:
	cU = 5
	goto cK
ch:
	ae = 808
	goto ci
cj:
	aV = 816
	goto ck
cl:
	cV = 12712008
	goto cm
co:
	af = g + 1
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(af) {
		h = g
		goto b
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cW = af + 1
	fW = int32(*(*int8)(unsafe.Add(a, uint32(fV)+uint32(_consts[33]))))
	if fW < 0 {
		af = cW
		goto cX
	}
	cX = cW - 1
	m.StepsLeft = b - 1
	Fn1291(m, e, g, cX)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	g = cX
	goto cn
cp:
	if w == 47 {
		goto bX
	}
	if w != 62 {
		goto n
	}
	do = g
	goto w
bZ:
	cY = c + 1
	m.StepsLeft = b - 1
	Fn1291(m, e, c, cY)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	s = cY
	goto f
b1:
	c1 = 12711984
	goto b2
b3:
	B = 784
	goto b4
b5:
	c5 = 788
	goto b6
b8:
	base.MemoryCopy(m, c8+c9+16, c, x)
	goto b9
ca:
	da = 856
	goto cb
cc:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[30])))
	db = 8489603
	dc = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if dc == 0 {
		goto cY
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(a0+16))))
	if dd != 0 {
		goto cZ
	}
	dh = db
c0:
	a5 = dh
	a6 = 0
E:
	m.StepsLeft = b - 1
	ga = Fn10497(m, a6)
	a = m.M
	b = m.StepsLeft
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	m.StepsLeft = b - 1
	gc = Fn10497(m, gb)
	a = m.M
	b = m.StepsLeft
	di = ga - gc
c1:
	if di == 0 {
		dj = 1
		goto ce
	}
	goto cd
cY:
	di = 0
	goto c1
cZ:
	a1 = a0 + 17
	L = db
	a2 = dc - 1
	N = dd
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	de = 0
	if base.B2i32(a3 == de)|base.B2i32(a2 == de) != 0 {
		a5 = L
		a6 = N
		goto E
	}
	if N != a3 {
		goto c3
	}
c4:
	a4 = 1
	df = L + a4
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if dg != 0 {
		a1 = a1 + a4
		L = df
		a2 = a2 - a4
		N = dg
		goto c2
	}
	dh = df
	goto c0
c3:
	m.StepsLeft = b - 1
	f8 = Fn10497(m, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f9 = Fn10497(m, a3)
	a = m.M
	b = m.StepsLeft
	if f8 != f9 {
		a5 = L
		a6 = N
		goto E
	}
	goto c4
cf:
	dk = 12712060
	goto cg
bL:
	a9 = a8 + 17
	O = dq
	ba = 3
	P = dr
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ds = 0
	if base.B2i32(bb == ds)|base.B2i32(ba == ds) != 0 {
		bd = O
		be = P
		goto x
	}
	if P != bb {
		goto c6
	}
c7:
	bc = 1
	dt = O + bc
	du = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if du != 0 {
		a9 = a9 + bc
		O = dt
		ba = ba - bc
		P = du
		goto c5
	}
	dv = dt
	goto bM
c6:
	m.StepsLeft = b - 1
	gj = Fn10497(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gk = Fn10497(m, bb)
	a = m.M
	b = m.StepsLeft
	if gj != gk {
		bd = O
		be = P
		goto x
	}
	goto c7
j:
	bF = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[30])))
	if bF == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	if U == 0 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[30])))
	if bG != 0 {
		goto c8
	}
	bI = U
c9:
	m.StepsLeft = b - 1
	g0 = Fn5011(m, cV, bI, 0)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[30])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	ed = bI
	ee = g2
	ef = ec
da:
	if U != 0 {
		goto db
	}
dc:
	g3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(g3)+12)) = ed
	goto c
bN:
	dw = 12712048
	goto bO
bP:
	dy = 12712044
	goto bQ
bR:
	bg = 12712068
	goto bS
m:
	dM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if dM == 0 {
		goto F
	}
	if dz != 0 {
		goto dd
	}
	dN = 1028
de:
	gw = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[30])))
	if gw != 0 {
		goto g
	}
	gx = 12716056
	gy = *(*int32)(unsafe.Add(a, _consts[35]))
	y = *(*int32)(unsafe.Add(a, uint32(gy)+292))
	dO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if dO == 0 {
		goto df
	}
	br = dO
dg:
	bs = *(*int32)(unsafe.Add(a, _consts[36]))
	gB = *(*int32)(unsafe.Add(a, _consts[37]))
	dP = *(*int32)(unsafe.Add(a, uint32(bs+(gB|br)<<2)))
	if dP == -1 {
		goto G
	}
	bt = dP + bs
	dQ = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	if dQ == y {
		bv = bt
		goto H
	}
	ai = bt
	aj = dQ
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if base.B2i32(aj == 0)|base.B2i32(gC != br) != 0 {
		goto I
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if dR != gD {
		goto I
	}
	m.StepsLeft = b - 1
	gE = Fn10583(m, aj+16, y+16, dR)
	a = m.M
	b = m.StepsLeft
	if gE == 0 {
		bv = ai
		goto H
	}
I:
	dS = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if dS == -1 {
		goto G
	}
	bu = dS + bs
	dT = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	if dT != y {
		ai = bu
		aj = dT
		goto dh
	}
	bv = bu
H:
	ak = bv
di:
	if ak == 0 {
		goto g
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if gF != 7 {
		goto g
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.StepsLeft = b - 1
	bw = Fn4501(m, gG, 8616618, 9)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto g
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+8)))
	if gH != 6 {
		goto g
	}
	dU = dM + 16
	dV = *(*int32)(unsafe.Add(a, uint32(bw)))
	Q = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	m.StepsLeft = b - 1
	r = Fn4978(m, Q&-8+24)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	R = r + 16
	if Q != 0 {
		goto dj
	}
dk:
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(R+Q))) = uint8(dW)
	dX = 58
	m.StepsLeft = b - 1
	dY = Fn10588(m, R, dX)
	a = m.M
	b = m.StepsLeft
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if gJ == dX {
		goto dl
	}
	al = dW
dm:
	if al != 0 {
		goto dn
	}
do:
	bx = 0
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if dZ == bx {
		am = dU
		an = bx
		goto o
	}
	by = r + 17
	S = dU
	T = dZ
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bz == 0 {
		goto dq
	}
	if T == bz {
		goto J
	}
	m.StepsLeft = b - 1
	gL = Fn10497(m, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gM = Fn10497(m, bz)
	a = m.M
	b = m.StepsLeft
	if gL == gM {
		goto J
	}
	am = S
	an = T
o:
	m.StepsLeft = b - 1
	gN = Fn10497(m, an)
	a = m.M
	b = m.StepsLeft
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	m.StepsLeft = b - 1
	gP = Fn10497(m, gO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	m.StepsLeft = b - 1
	Fn4930(m, r)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	if gN-gP == 0 {
		goto F
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if d3 == 0 {
		goto dr
	}
	bA = d3
ds:
	bB = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bB+(gT|bA)<<2)))
	if d4 == -1 {
		goto K
	}
	bC = d4 + bB
	d5 = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	if d5 == z {
		bE = bC
		goto L
	}
	ao = bC
	ap = d5
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if base.B2i32(ap == 0)|base.B2i32(gU != bA) != 0 {
		goto M
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if d6 != gV {
		goto M
	}
	m.StepsLeft = b - 1
	gW = Fn10583(m, ap+16, z+16, d6)
	a = m.M
	b = m.StepsLeft
	if gW == 0 {
		bE = ao
		goto L
	}
M:
	d7 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if d7 == -1 {
		goto K
	}
	bD = d7 + bB
	d8 = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	if d8 != z {
		ao = bD
		ap = d8
		goto dt
	}
	bE = bD
L:
	d9 = bE
du:
	m.StepsLeft = b - 1
	Fn836(m, q)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if d9 == 0 {
		goto c
	}
	goto j
bT:
	dB = ah + 16
	dC = 8478602
	if dB == dC {
		goto dv
	}
	bh = dB
	bi = dC
	bj = 4
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj == 0 {
		goto dx
	}
	bk = 1
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(gr)+uint32(_consts[12]))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+uint32(_consts[12]))))
	if dD == dE {
		bh = bh + bk
		bi = bi + bk
		bj = bj - bk
		goto dw
	}
	bl = dD - dE
N:
	if bl == 0 {
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	gs = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	dG = dF
	dH = gs
	goto bU
dv:
	bl = 0
	goto N
dx:
	bl = 0
	goto N
bV:
	dI = dG + 16
	dJ = 8441208
	if dI == dJ {
		goto dy
	}
	bm = dI
	bn = dJ
	bo = 5
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bo == 0 {
		goto dA
	}
	bp = 1
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(gu)+uint32(_consts[12]))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(gt)+uint32(_consts[12]))))
	if dK == dL {
		bm = bm + bp
		bn = bn + bp
		bo = bo - bp
		goto dz
	}
	bq = dK - dL
O:
	if bq == 0 {
		goto m
	}
	goto bW
dy:
	bq = 0
	goto O
dA:
	bq = 0
	goto O
F:
	m.StepsLeft = b - 1
	Fn836(m, q)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	goto j
dd:
	dN = 892
	goto de
df:
	m.StepsLeft = b - 1
	gz = Fn4485(m, y)
	a = m.M
	b = m.StepsLeft
	gA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	br = gA
	goto dg
G:
	ak = 0
	goto di
dj:
	base.MemoryCopy(m, R, dV+16, Q)
	goto dk
dl:
	al = dY
	goto dm
dn:
	gK = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(gK)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = al - R
	goto do
dB:
	am = d1
	an = bx
	goto o
dq:
	am = S
	an = T
	goto o
J:
	d0 = 1
	d1 = S + d0
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if d2 != 0 {
		by = by + d0
		S = d1
		T = d2
		goto dp
	}
	goto dB
dr:
	m.StepsLeft = b - 1
	gR = Fn4485(m, z)
	a = m.M
	b = m.StepsLeft
	gS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bA = gS
	goto ds
K:
	d9 = 0
	goto du
c8:
	ea = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = ea + U
	if l5 != 0 {
		goto dC
	}
	eb = 948
dD:
	gZ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[30])))
	if uint32(bH) < uint32(gZ) {
		ed = bH
		ee = ea
		ef = bG
		goto da
	}
	bI = bH
	goto c9
dC:
	eb = 812
	goto dD
db:
	base.MemoryCopy(m, ee+ef+16, bF+16, U)
	goto dc
az:
	at = f + 1
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(at) {
		goto h
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	ek = at + 1
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+uint32(_consts[31]))))
	if g8&32 != 0 {
		at = ek
		goto dE
	}
	el = ek - 1
	m.StepsLeft = b - 1
	Fn1292(m, e, f, el, 0, 32)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	s = el
	goto f
dF:
	m.StepsLeft = b - 1
	Fn1292(m, e, f, D, 1, 39)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	s = D
	goto f
dG:
	bL = ep
	D = f + 2
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = bL & 255
	if base.B2i32(er == 39)|base.B2i32(er == 62) == 0 {
		goto dI
	}
	if uint32(bL&255) <= 39 {
		goto dF
	}
	E = eo
	goto i
dJ:
	bK = en
	C = f + 2
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = bK & 255
	if base.B2i32(eq == 34)|base.B2i32(eq == 62) == 0 {
		goto dL
	}
	if 34 < uint32(bK&255) {
		E = em
		goto i
	}
	m.StepsLeft = b - 1
	Fn1292(m, e, f, C, 1, 34)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	s = C
	goto f
dM:
	eo = f + 1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ep == 62 {
		E = eo
		goto i
	}
	goto dG
dN:
	em = f + 1
	en = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if en == 62 {
		E = em
		goto i
	}
	goto dJ
aA:
	if uint32(as) < 35 {
		goto dN
	}
	if uint32(as) < 40 {
		goto dM
	}
	goto aB
dL:
	if uint32(d) <= uint32(C) {
		goto h
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	bK = ha
	C = C + 1
	goto dK
dI:
	if uint32(d) <= uint32(D) {
		goto h
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bL = hc
	D = D + 1
	goto dH
a5:
	V = d - h
	goto a6
a7:
	if V != 0 {
		goto dO
	}
dP:
	hg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	ex = hg
	goto a8
dO:
	base.MemoryCopy(m, ew+16, h, V)
	goto dP
a9:
	bN = 12712008
	goto ba
s:
	eJ = eH
	eK = eI
	eL = bT
	bU = bT
	goto bk
be:
	eG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	hm = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	eH = 0
	eI = eG + 16
	bT = hm
	goto s
bb:
	l = 808
	goto bc
bd:
	ey = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	W = ey
	eA = ey
	eB = bO
	goto bf
bh:
	eF = 812
	goto bi
bl:
	base.MemoryCopy(m, eP+eQ+16, eO, bV)
	goto bm
bn:
	eT = 12712004
	goto bo
bp:
	bW = 792
	goto bq
br:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if hv&64 != 0 {
		goto P
	}
	hw = *(*int32)(unsafe.Add(a, uint32(Y)))
	eU = hw - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eU
	if eU != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4930(m, Y)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
P:
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[30]))) = 0
	goto bs
bt:
	eV = 12711996
	goto bu
bv:
	bX = 848
	goto bw
bx:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if hy&64 != 0 {
		goto Q
	}
	hz = *(*int32)(unsafe.Add(a, uint32(Z)))
	eW = hz - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eW
	if eW != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4930(m, Z)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[30]))) = 0
	goto by
bz:
	eX = 12712052
	goto bA
bB:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if hF&64 != 0 {
		goto R
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aa)))
	eZ = hG - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eZ
	if eZ != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn4930(m, aa)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30]))) = 0
	goto bC
bD:
	e0 = 12712012
	goto bE
}
func Fn1531(m *base.Module, l0 int32, l1 int32) {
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
func Fn3203(m *base.Module, l0 int32, l1 int32) int32 {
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
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if cn != 1 {
		f = aD
		goto b
	}
	co = *(*int32)(unsafe.Add(a, _consts[39]))
	if co != 0 {
		goto J
	}
	cr = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Fn708(m, l1)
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
	cu = Fn769(m, aG, ct, Y, Y, N, c+aF)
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
	Fn3247(m, d)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, _consts[40]))
	if cL == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn708(m, q)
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
	Fn4630(m, e)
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
	Fn5007(m)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[40]))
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
	cw = *(*int32)(unsafe.Add(a, _consts[40]))
	if cw != 0 {
		goto T
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	x = Fn766(m, aG, cx)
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
	Fn4470(m, 0, 8460875, c)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4930(m, cB)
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
	Fn4930(m, aJ)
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
	Fn4369(m, e)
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
	cS = *(*int32)(unsafe.Add(a, _consts[41]))
	ab = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(cS-ab) < uint32(aa) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = ab + aa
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
	ds = *(*int32)(unsafe.Add(a, _consts[41]))
	bd = *(*int32)(unsafe.Add(a, _consts[42]))
	if 17 <= uint32(ds-bd) {
		goto ak
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = 1
	m.StepsLeft = b - 1
	bf = Fn3284(m, du, dv-be, be)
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
	Fn3259(m, d, ai)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, _consts[40]))
	if dD != 0 {
		goto f
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if dE != 0 {
		goto as
	}
at:
	m.StepsLeft = b - 1
	C = Fn4954(m)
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
	cT = Fn3225(m, aa)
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
	*(*int32)(unsafe.Add(a, _consts[42])) = ch
i:
	m.StepsLeft = b - 1
	Fn708(m, q)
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
	Fn3259(m, d, aV)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[40]))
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
	u = Fn4954(m)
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
	dQ = Fn3290(m, Q)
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
	*(*int32)(unsafe.Add(a, _consts[42])) = ao
j:
	m.StepsLeft = b - 1
	Fn708(m, q)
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
	bb = Fn3289(m, c+44, B, c+20, c+8)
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
	Fn4470(m, bc, 8415242, bc)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto f
ak:
	*(*int32)(unsafe.Add(a, _consts[42])) = bd + 16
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
	ek = 12716212
	el = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = 0
	em = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if em == 2 {
		goto aS
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(eI)+8)) = 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eJ = 12716208
	eK = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aw)+32)) = eK
	*(*int32)(unsafe.Add(a, _consts[13])) = aw
	eL = *(*int32)(unsafe.Add(a, _consts[44]))
	if eL != -1 {
		goto aT
	}
aU:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bT = *(*int32)(unsafe.Add(a, _consts[45]))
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
	eR = *(*int32)(unsafe.Add(a, _consts[44]))
	if eR == -1 {
		w = S
		goto z
	}
	eS = *(*int32)(unsafe.Add(a, _consts[46]))
	if S != eS {
		w = S
		goto z
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn146(m, S, eT)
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
	*(*int32)(unsafe.Add(a, _consts[13])) = eW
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
	Fn4565(m, T)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
k:
	e6 = *(*int32)(unsafe.Add(a, _consts[40]))
	if e6 == 0 {
		goto A
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn4647(m, e7)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = 0
A:
	fa = 12716246
	fb = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	b1 = 0
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(b1)
	if fb&1 == b1 {
		goto l
	}
	fc = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if fc == 1 {
		goto aZ
	}
	fd = *(*int32)(unsafe.Add(a, _consts[39]))
	if fd != 0 {
		goto a0
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[49]))
	if b2 == 0 {
		goto l
	}
	fi = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn4630(m, J)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, _consts[43])) = el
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
	Fn4630(m, e)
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
	*(*int32)(unsafe.Add(a, _consts[42])) = b6
o:
	s = 0
	fK = *(*int32)(unsafe.Add(a, _consts[40]))
	if fK == s {
		f = s
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[13]))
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
	*(*int32)(unsafe.Add(a, _consts[50])) = b9
	*(*int32)(unsafe.Add(a, uint32(U))) = 12716576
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
	Fn4646(m, dU)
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
	dY = 12716200
	n = *(*int32)(unsafe.Add(a, _consts[51]))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, _consts[42])) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, _consts[41])) = d0
	*(*int32)(unsafe.Add(a, _consts[51])) = ap
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bv = d1 - n
	if bv == 16384 {
		goto a6
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[52]))
	if 31 < uint32(d7) {
		goto C
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[53]))
	if bv == d8 {
		d9 = 12717308
		ea = *(*int32)(unsafe.Add(a, _consts[54]))
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = ea
		*(*int32)(unsafe.Add(a, _consts[54])) = n
		eb = 12717312
		ec = *(*int32)(unsafe.Add(a, _consts[52]))
		*(*int32)(unsafe.Add(a, _consts[52])) = ec + 1
		goto j
	}
C:
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto j
a6:
	d2 = *(*int32)(unsafe.Add(a, _consts[55]))
	if 31 < uint32(d2) {
		goto C
	}
	d3 = 12717316
	d4 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d4
	*(*int32)(unsafe.Add(a, _consts[56])) = n
	d5 = 12717320
	d6 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = d6 + 1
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
	en = *(*int32)(unsafe.Add(a, _consts[57]))
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ep = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn3282(m, d)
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
	*(*int32)(unsafe.Add(a, _consts[13])) = g
	eC = *(*int32)(unsafe.Add(a, _consts[44]))
	if eC != -1 {
		goto be
	}
bf:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eG = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[eG].(func(*base.Module, int32))(m, eF)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = en
	goto A
a7:
	eq = *(*int32)(unsafe.Add(a, _consts[59]))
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
	eA = *(*int32)(unsafe.Add(a, _consts[59]))
	eB = *(*int32)(unsafe.Add(a, uint32(eA+av)))
	bS = eB
	goto bd
be:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn145(m, eD)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto bf
aT:
	m.StepsLeft = b - 1
	Fn145(m, aw)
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
	Fn4646(m, eZ)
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
	Fn3204(m)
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
	Fn5007(m)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn4647(m, ff)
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
	Fn4369(m, J)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto m
a2:
	m.StepsLeft = b - 1
	Fn4369(m, e)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto n
a3:
	fu = 12716200
	o = *(*int32)(unsafe.Add(a, _consts[51]))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, _consts[42])) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, _consts[41])) = fw
	*(*int32)(unsafe.Add(a, _consts[51])) = ay
	fx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b7 = fx - o
	if b7 == 16384 {
		goto bo
	}
	fD = *(*int32)(unsafe.Add(a, _consts[52]))
	if 31 < uint32(fD) {
		goto G
	}
	fE = *(*int32)(unsafe.Add(a, _consts[53]))
	if b7 == fE {
		fF = 12717308
		fG = *(*int32)(unsafe.Add(a, _consts[54]))
		*(*int32)(unsafe.Add(a, uint32(o)+8)) = fG
		*(*int32)(unsafe.Add(a, _consts[54])) = o
		fH = 12717312
		fI = *(*int32)(unsafe.Add(a, _consts[52]))
		*(*int32)(unsafe.Add(a, _consts[52])) = fI + 1
		goto o
	}
G:
	m.StepsLeft = b - 1
	Fn4930(m, o)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto o
bo:
	fy = *(*int32)(unsafe.Add(a, _consts[55]))
	if 31 < uint32(fy) {
		goto G
	}
	fz = 12717316
	fA = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fA
	*(*int32)(unsafe.Add(a, _consts[56])) = o
	fB = 12717320
	fC = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = fC + 1
	goto o
a4:
	m.StepsLeft = b - 1
	Fn500(m, 0)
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
	Fn4646(m, fR)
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
	Fn3287(m, fU)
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
	fX = 12716200
	p = *(*int32)(unsafe.Add(a, _consts[51]))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, _consts[42])) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, _consts[41])) = fZ
	*(*int32)(unsafe.Add(a, _consts[51])) = aA
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cj = f0 - p
	if cj == 16384 {
		goto bq
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[52]))
	if 31 < uint32(f6) {
		goto I
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[53]))
	if cj == f7 {
		f8 = 12717308
		f9 = *(*int32)(unsafe.Add(a, _consts[54]))
		*(*int32)(unsafe.Add(a, uint32(p)+8)) = f9
		*(*int32)(unsafe.Add(a, _consts[54])) = p
		ga = 12717312
		gb = *(*int32)(unsafe.Add(a, _consts[52]))
		*(*int32)(unsafe.Add(a, _consts[52])) = gb + 1
		goto i
	}
I:
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto i
bq:
	f1 = *(*int32)(unsafe.Add(a, _consts[55]))
	if 31 < uint32(f1) {
		goto I
	}
	f2 = 12717316
	f3 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = f3
	*(*int32)(unsafe.Add(a, _consts[56])) = p
	f4 = 12717320
	f5 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = f5 + 1
	goto i
}
func Fn5019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bG, gl, ba, d, k, bH, dg, c, dh, di, i, h, l, p, gm, ad int32
	var u, bb, aA, aB, dj, aC, gn, dk, gp, gq, gr, dl, bI, gs, bJ, gt int32
	var bK, gu, gv, gw, dm, bL, gx, bM, bN, dn, bO, bP, ae, bQ, af, ag int32
	var ah, ai, aj, bR, bc, bd, be, bf, do, dp, dq, dr, ds, gy, dt, bg int32
	var bS, bT, du, bU, bV, dv, dw, gz, bW, dx, dy, dz, bh, bX, bY, bZ int32
	var b0, gA, ak, P, dA, dB, dC, dD, dE, dF, bi, b1, dG, dH, b2, b3 int32
	var dI, dJ, gB, dK, dL, dM, aD, aE, aF, aG, aH, j, e, bj, bk, aI int32
	var b4, v, f, I, n, b5, al, b6, gC, dN, dO, dP, aJ, gD, gE, dQ int32
	var Q, am, gF, g, R, q, aK, b7, gG, gH, dR, gI, dS, b8, b9, dT int32
	var dU, dV, dW, dX, dY, ca, J, aL, dZ, d0, cb, cc, gJ, gK, d1, cd int32
	var d2, d3, gL, gM, d4, aM, gN, gO, d5, d6, d7, aN, d8, ce, cf, gP int32
	var gQ, d9, cg, ea, eb, gR, gS, ec, bl, ch, gT, ed, ee, gU, gV, ef int32
	var eg, aO, eh, ei, ci, cj, gW, gX, ck, ej, ek, el, gY, gZ, em, bm int32
	var en, g0, eo, ep, g1, g2, an, g3, eq, er, es, cl, g4, K, aP, g5 int32
	var g6, cm, cn, et, g7, eu, ao, ev, g8, co, aQ, ew, ex, ey, g9, ha int32
	var ez, cp, hb, hc, eA, cq, hd, L, aR, he, hf, cr, cs, eB, hg, eC int32
	var ap, eD, eE, eF, hh, ct, aS, eG, eH, aT, eI, hi, hj, eJ, eK, eL int32
	var hk, eM, cu, hl, aq, cv, eN, eO, bn, eP, eQ, hm, eR, hn, ho, hp int32
	var eS, eT, hq, hr, eU, hs, ht, bo, bp, eV, eW, eX, eY, cw, eZ, e0 int32
	var cx, cy, e1, e2, e3, cz, cA, hu, e4, e5, e6, hv, hw, hx, hy, hz int32
	var e7, hA, bq, br, bs, bt, bu, bv, bw, bx, by, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, e8, cO, cP, cQ, cR, cS, cT, e9 int32
	var hB, w, x, y, z, A, B, C, D, fa, fb, fc, fd, fe, ff, fg int32
	var fh, fi, E, F, r, ar, s, G, t, H, fj, bz, aU, fk, hC, fl int32
	var hD, hE, hF, fm, cU, hG, cV, hH, cW, hI, hJ, hK, fn, cX, hL, hM int32
	var cY, fo, fp, cZ, N, as, aV, hN, fq, hO, hP, hQ, hR, c0, fr, fs int32
	var hS, ft, fu, fv, hT, fw, hU, hV, hW, fx, hX, c1, fy, fz, fA, hY int32
	var fB, at, fC, fD, fE, hZ, fF, h0, h1, h2, fG, c2, aW, fH, fI, c3 int32
	var fJ, c4, h3, c5, h4, h5, fK, h6, fL, fM, fN, h7, o, fO, fP, au int32
	var aX, h8, fQ, h9, ia, ib, ic, fR, c6, fS, id, ie, fT, fU, ig, fV int32
	var ih, ii, ij, fW, ik, fX, c7, fY, fZ, il, im, in, io, f0, ip, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac int32
	var iq, ir, is, it, iu, iv, iw, c8, O, f1, f2, f3, bA, f4, ix, iy int64
	var iz, iA, bB, c9, f5, iB, iC, iD, iE, aY, da, f6, av, db, aZ, a0 int64
	var bC, f7, a1, f8, f9, dc, iF, iG, iH, ga, bD, gb, aw, gc, a2, a3 int64
	var ax, dd, a4, a5, bE, gd, a6, ge, gf, de, iI, iJ, iK, gg, bF, gh int64
	var ay, gi, a7, a8, gj, df, gk int64
	var iL, a9, iM, az float64
	_, _, _, _, _, _, _, _ = gu, gC, g6, hf, hI, hU, h4, ih
	bG = 0
	gl = m.G0
	ba = gl - 1120
	m.G0 = ba
	d = l0
	k = l1
	bH = l2
	dg = l3
	c = ba
	dh = bG
	di = bG
	i = l0 + 4
	h = bG
	l = ba + 1109
	p = ba + 32 | 1
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	ad = bH
	u = dg
	bb = gm
	aA = dh
	aB = di
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = bb & 255
	if dj != 37 {
		goto P
	}
	bM = 1
	bN = 0
	dn = 32
	bO = int32(*(*int8)(unsafe.Add(a, uint32(ad)+1)))
	if base.B2i32(bO < bN)|base.B2i32(uint32((bO-97)&255) < 26) != 0 {
		goto Q
	}
	bP = 0
	ae = ad + 2
	bQ = bO
	af = bP
	ag = bP
	ah = bP
	ai = bM
	aj = dn
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = bQ & 255
	switch bR - 43 {
	case 0:
		goto S
	case 1, 3, 4:
		goto T
	case 2:
		do = 0
		dp = af
		dq = ag
		dr = ah
		ds = aj
		goto v
	case 5:
		goto U
	default:
	}
	switch bR - 32 {
	case 0:
		goto V
	default:
	case 3:
		goto W
	}
T:
	dt = (bQ - 48) & 255
	if uint32(dt) <= 9 {
		goto X
	}
	if bR != 42 {
		goto Y
	}
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	dx = bW >> 31
	dy = 0
	if dy <= bW {
		goto Z
	}
	dz = dy
aa:
	bh = ae
	bX = u + 4
	bY = bW ^ dx - dx
	bZ = dz
	b0 = 1
w:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	ak = bh
	P = bX
	dA = gA
	dB = bY
	dC = bZ
	dD = b0
ab:
	if dA&255 != 46 {
		goto ac
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	dF = dE - 48
	if uint32(dF&255) <= 9 {
		goto ad
	}
	dK = 1
	if dE != 42 {
		goto ae
	}
	dL = *(*int32)(unsafe.Add(a, uint32(P)))
	if dL < 0 {
		goto af
	}
	dM = dL
ag:
	aD = ak + 2
	aE = P + 4
	aF = dK
	aG = dM
h:
	j = aD
	e = aE
	bj = af
	bk = ag
	aI = ah
	b4 = dC
	v = aF
	f = aG
	I = dB
	n = aj
	b5 = dD
ah:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch al - 104 {
	case 0:
		goto ai
	case 1, 3, 5, 6, 7:
		g = j
		R = al
		q = bN
		goto x
	case 2:
		goto aj
	case 4:
		goto ak
	case 8:
		goto al
	default:
	}
	if al == 122 {
		goto am
	}
	if al == 116 {
		goto an
	}
	if al != 76 {
		g = j
		R = al
		q = bN
		goto x
	}
	Q = j + 1
	am = 6
e:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	g = Q
	R = gF
	q = am
x:
	aK = R & 255
	if aK == 0 {
		ad = g
		u = e
		bb = R
		aA = f
		aB = I
		goto O
	}
	switch aK - 83 {
	case 0:
		eX = g
		goto y
	case 1, 2, 3, 4, 6, 8, 9, 10, 11, 12, 13, 14, 15, 21, 23, 25, 26, 30, 31, 33, 35, 36:
		goto n
	case 5, 37:
		goto ao
	case 7:
		goto ap
	case 16:
		goto aq
	case 17, 22:
		goto ar
	case 18, 19:
		goto z
	case 20, 24:
		goto A
	case 27:
		goto as
	case 28:
		goto at
	case 29:
		goto au
	case 32:
		goto av
	case 34:
		goto aw
	default:
	}
	switch aK - 69 {
	case 0, 1:
		goto z
	case 2, 3:
		goto A
	default:
	}
	if aK != 37 {
		goto n
	}
	hp = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(hp)
	eS = e
	eT = c + 30
ax:
	w = g
	x = eS
	y = 1
	z = eT
	A = 0
	B = f
	C = 32
	D = h
b:
	fa = w
	fb = x
	fc = y
	fd = z
	fe = A
	ff = 0
	fg = B
	fh = C
	fi = D
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = fc
	E = fa
	F = fb
	r = fd
	ar = fe
	s = ff
	G = fg
	t = fh
	H = fi
f:
	fj = 0
	bz = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	if base.B2i32(b5&base.B2i32(b4 == 1) == fj)|base.B2i32(uint32(I) <= uint32(bz)) == fj {
		goto az
	}
	if k == 0 {
		aW = bz
		fH = r
		fI = I
		goto B
	}
	at = bz
	fC = r
	fD = I
aA:
	fE = *(*int32)(unsafe.Add(a, uint32(d)))
	if fE != 0 {
		goto aB
	}
aC:
	m.StepsLeft = b - 1
	Fn5015(m, d, at)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(d)))
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fG = h1
	c2 = h2
aD:
	if at != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(i))) = at + c2
	o = fD
aG:
	fO = 0
	if b5&base.B2i32(b4 == fO) == fO {
		goto o
	}
	fP = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	if uint32(o) <= uint32(fP) {
		goto o
	}
	au = o - fP
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		goto aH
	}
	if aX == 0 {
		goto aI
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	fU = fT + au
	ig = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(fU) < uint32(ig) {
		fX = aX
		c7 = au
		fY = fT
		goto aJ
	}
	fV = fU
aK:
	m.StepsLeft = b - 1
	ih = Fn5011(m, d, fV, 0)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	fW = *(*int32)(unsafe.Add(a, uint32(d)))
	ik = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	fX = fW
	c7 = o - ij
	fY = ik
aJ:
	if c7 != 0 {
		goto aL
	}
aM:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)))
	il = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	im = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	*(*int32)(unsafe.Add(a, uint32(fZ)+12)) = il + (o - im)
o:
	if s == 0 {
		S = d
		T = k
		U = E
		V = F
		W = c
		X = G
		Y = o
		Z = i
		aa = H
		ab = l
		ac = p
		goto c
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if in&64 != 0 {
		S = d
		T = k
		U = E
		V = F
		W = c
		X = G
		Y = o
		Z = i
		aa = H
		ab = l
		ac = p
		goto c
	}
	io = *(*int32)(unsafe.Add(a, uint32(s)))
	f0 = io - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = f0
	if f0 != 0 {
		S = d
		T = k
		U = E
		V = F
		W = c
		X = G
		Y = o
		Z = i
		aa = H
		ab = l
		ac = p
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, s)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	S = d
	T = k
	U = E
	V = F
	W = c
	X = G
	Y = o
	Z = i
	aa = H
	ab = l
	ac = p
c:
	d = S
	k = T
	bH = U + 1
	dg = V
	c = W
	dh = X
	di = Y
	i = Z
	h = aa
	l = ab
	p = ac
	goto N
p:
	cT = 1
	e9 = cQ - cT
	*(*uint8)(unsafe.Add(a, uint32(e9))) = uint8(cP)
	hB = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	w = g
	x = cO
	y = hB + cT
	z = e9
	A = cT
	B = cR
	C = n
	D = cS
	goto b
aN:
	e8 = 0
	E = g
	F = cG
	r = cF
	ar = e8
	s = e8
	G = cH
	t = n
	H = cI
	goto f
q:
	cO = cL
	cP = cJ
	cQ = cK
	cR = cM
	cS = cN
	goto p
C:
	if cE == 0 {
		goto aN
	}
	cJ = cE
	cK = cF
	cL = cG
	cM = cH
	cN = cI
	goto q
D:
	E = g
	F = aN
	r = bl
	ar = ch
	s = 0
	G = f
	t = n
	H = h
	goto f
r:
	w = g
	x = e + 4
	y = cB
	z = cC
	A = cD
	B = f
	C = 32
	D = h
	goto b
i:
	w = bv
	x = bw
	y = bx
	z = by
	A = 0
	B = f
	C = n
	D = h
	goto b
j:
	cE = br
	cF = bs
	cG = bq
	cH = bt
	cI = bu
	goto C
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cx
	e7 = 16
	m.StepsLeft = b - 1
	Fn4466(m, e7, 8715003, c+e7)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	cO = ao
	cP = 43
	cQ = cp
	cR = f
	cS = aQ
	goto p
n:
	hy = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(hy)
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(hz)
	w = g
	x = e
	y = 2
	z = c + 30
	A = 0
	B = f
	C = 32
	D = h
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	m.StepsLeft = b - 1
	Fn4464(m, 1, 8510599, c)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto n
aQ:
	if eW != 112 {
		goto aR
	}
	cy = eV
aS:
	e1 = 4
	e2 = e + e1
	gj = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	df = gj
	e3 = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = e3 - 1
	cA = cz + l
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(df)&15)+uint32(_consts[60]))))
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(hu)
	gk = int64(uint64(df) >> (uint(base.I64_extend_i32_u(e1)) % 64))
	if gk != 0 {
		df = gk
		e3 = cz
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c+1116))) = 0 - cz
	if gj == 0 {
		goto aU
	}
	e5 = 2
	e6 = cA - e5
	hv = 30768
	*(*uint16)(unsafe.Add(a, uint32(e6))) = uint16(hv)
	hw = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	w = cy
	x = e2
	y = hw + e5
	z = e6
	A = 0
	B = f
	C = 32
	D = h
	goto b
y:
	eY = *(*int32)(unsafe.Add(a, uint32(e)))
	cw = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	if uint32(f) < uint32(cw) {
		goto aV
	}
	eZ = cw
aW:
	if v != 0 {
		goto aX
	}
	e0 = cw
aY:
	bv = eX
	bw = e + 4
	bx = e0
	by = eY + 16
	goto i
s:
	eV = bo + 1
	eW = bp & 255
	if eW != 83 {
		goto aQ
	}
	eX = eV
	goto y
Q:
	aH = 0
	j = ad + bM
	e = u
	bj = aH
	bk = aH
	aI = aH
	b4 = bM
	v = aH
	f = aA
	I = aB
	n = dn
	b5 = aH
	goto ah
aZ:
	m.G0 = c + 1120
	m.StepsLeft = b
	return
P:
	if dj == 0 {
		goto aZ
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		goto a0
	}
	if aC == 0 {
		goto a1
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	bJ = gs + 1
	gt = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bJ) < uint32(gt) {
		dm = aC
		bL = bJ
		goto a2
	}
	bK = bJ
a3:
	m.StepsLeft = b - 1
	gu = Fn5011(m, d, bK, 0)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(d)))
	dm = gw
	bL = bK
a2:
	*(*uint8)(unsafe.Add(a, uint32(dm+bL+15))) = uint8(bb)
	gx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(gx)+12)) = bL
	S = d
	T = k
	U = ad
	V = u
	W = c
	X = aA
	Y = aB
	Z = i
	aa = h
	ab = l
	ac = p
	goto c
a0:
	if aC != 0 {
		goto a4
	}
a5:
	m.StepsLeft = b - 1
	Fn5015(m, d, 1)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(d)))
	gr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = gq
	bI = gr
a6:
	*(*int32)(unsafe.Add(a, uint32(i))) = bI + 1
	*(*uint8)(unsafe.Add(a, uint32(dl+bI))) = uint8(bb)
	S = d
	T = k
	U = ad
	V = u
	W = c
	X = aA
	Y = aB
	Z = i
	aa = h
	ab = l
	ac = p
	goto c
a4:
	gn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 1 < uint32(gn-dk) {
		dl = aC
		bI = dk
		goto a6
	}
	goto a5
a:
	m.StepsLeft = b
	return
a1:
	bK = 1
	goto a3
v:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	ae = ae + 1
	bQ = gy
	af = dp
	ag = dq
	ah = dr
	ai = do
	aj = ds
	goto R
k:
	do = ai
	dp = bc
	dq = bd
	dr = be
	ds = bf
	goto v
U:
	bc = af
	bd = ag
	be = ah
	bf = 48
	goto k
V:
	bc = 1
	bd = ag
	be = ah
	bf = aj
	goto k
W:
	bc = af
	bd = ag
	be = 1
	bf = aj
	goto k
S:
	bc = af
	bd = 1
	be = ah
	bf = aj
	goto k
X:
	bg = ae
	bS = dt
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if 9 < uint32((bT-48)&255) {
		goto a8
	}
	du = bg + 1
	bU = bS*10 + bT - 48
	if bU < 214748364 {
		bg = du
		bS = bU
		goto a7
	}
	bV = du
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = 1
	dw = bV + dv
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if uint32((gz-48)&255) < 10 {
		bV = dw
		goto a9
	}
	bh = dw
	bX = u
	bY = bU
	bZ = ai
	b0 = dv
	goto w
a8:
	ak = bg
	P = u
	dA = bT
	dB = bS
	dC = ai
	dD = 1
	goto ab
Y:
	bh = ae - 1
	bX = u
	bY = aB
	bZ = ai
	b0 = 0
	goto w
Z:
	dz = ai
	goto aa
ac:
	aD = ak
	aE = P
	aF = 0
	aG = aA
	goto h
ad:
	bi = ak + 2
	b1 = dF
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if 9 < uint32((dG-48)&255) {
		goto bb
	}
	dH = bi + 1
	b2 = b1*10 + dG - 48
	if b2 < 214748364 {
		bi = dH
		b1 = b2
		goto ba
	}
	b3 = dH
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = 1
	dJ = b3 + dI
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if uint32((gB-48)&255) < 10 {
		b3 = dJ
		goto bc
	}
	aD = dJ
	aE = P
	aF = dI
	aG = b2
	goto h
bb:
	aD = bi
	aE = P
	aF = 1
	aG = b1
	goto h
ae:
	aD = ak + 1
	aE = P
	aF = dK
	aG = 0
	goto h
af:
	dM = -1
	goto ag
ai:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if gE == 104 {
		goto bd
	}
	dQ = j + 1
be:
	Q = dQ
	am = 0
	goto e
al:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch aJ - 117 {
	case 0, 3:
		goto E
	case 1, 2:
		bo = j
		bp = aJ
		goto s
	default:
	}
	if aJ == 111 {
		goto E
	}
	if aJ != 100 {
		bo = j
		bp = aJ
		goto s
	}
E:
	m.StepsLeft = b - 1
	Fn4466(m, 16, 8618016, 0)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Q = j + 1
	am = 2
	goto e
aj:
	dP = 1
	Q = j + dP
	am = dP
	goto e
am:
	Q = j + 1
	am = 4
	goto e
ak:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	gC = base.B2i32(b6 == 108)
	if b6 == 108 {
		goto bf
	}
	dN = j + 1
bg:
	if b6 == 108 {
		goto bh
	}
	dO = 5
bi:
	Q = dN
	am = dO
	goto e
bf:
	dN = j + 2
	goto bg
bh:
	dO = 3
	goto bi
bd:
	dQ = j + 2
	goto be
au:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bo = g
	bp = ht
	goto s
as:
	hq = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto bj
	}
	hr = *(*int32)(unsafe.Add(a, uint32(d)))
	eU = hr + 12
bk:
	hs = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs
	S = d
	T = k
	U = g
	V = e + 4
	W = c
	X = f
	Y = I
	Z = i
	aa = h
	ab = l
	ac = p
	goto c
aq:
	ho = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(ho)
	eS = e + 4
	eT = c + 30
	goto ax
A:
	if q != 0 {
		goto bl
	}
	eC = (e + 7) & -8
	iM = *(*float64)(unsafe.Add(a, uint32(eC)))
	ap = eC + 8
	az = iM
bm:
	if base.F64_ne(az, az) != 0 {
		goto bn
	}
	if base.F64_eq(base.F64_abs(az), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bo
	}
	if h == 0 {
		goto bp
	}
	ct = R
	aS = h
bq:
	eG = 1
	if uint32(f) <= uint32(eG) {
		goto br
	}
	eH = f
bs:
	if v != 0 {
		goto bt
	}
	aT = 6
bu:
	eI = ct & 255
	if base.B2i32(eI == 72)|base.B2i32(eI == 107) != 0 {
		goto bv
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aS)))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	eJ = hj
bw:
	if uint32((ct-71)&255) < 2 {
		goto bx
	}
	eK = 101
by:
	m.StepsLeft = b - 1
	eL = Fn310(m, az, aT, base.I32_extend8_s(eJ), eK, p)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	cu = 45
	hl = base.B2i32(eM == cu)
	aq = eL + hl
	m.StepsLeft = b - 1
	cv = Fn10596(m, aq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = cv
	if bj&1 != 0 {
		goto bz
	}
	eN = 0
bA:
	if bk&1 != 0 {
		goto bB
	}
	eO = eN
bC:
	if eM == cu {
		goto bD
	}
	bn = eO
bE:
	if aI&1 == 0 {
		bq = ap
		br = bn
		bs = aq
		bt = aT
		bu = aS
		goto j
	}
	eP = 46
	m.StepsLeft = b - 1
	eQ = Fn10588(m, aq, eP)
	a = m.M
	b = m.StepsLeft
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if hm == eP {
		goto bF
	}
	eR = 0
bG:
	if eR != 0 {
		bq = ap
		br = bn
		bs = aq
		bt = aT
		bu = aS
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = cv + 1
	hn = 46
	*(*uint8)(unsafe.Add(a, uint32(aq+cv))) = uint8(hn)
	bq = ap
	br = bn
	bs = aq
	bt = aT
	bu = aS
	goto j
z:
	if q != 0 {
		goto bH
	}
	eu = (e + 7) & -8
	iL = *(*float64)(unsafe.Add(a, uint32(eu)))
	ao = eu + 8
	a9 = iL
bI:
	ev = 3
	if base.F64_ne(a9, a9) != 0 {
		goto bJ
	}
	if base.F64_eq(base.F64_abs(a9), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bK
	}
	if h == 0 {
		goto bL
	}
	co = R
	aQ = h
bM:
	ew = co & 255
	if ew == 102 {
		goto bN
	}
	ex = co
bO:
	if v != 0 {
		goto bP
	}
	ey = 6
bQ:
	if ew == 102 {
		goto bR
	}
	ez = 46
bS:
	m.StepsLeft = b - 1
	cp = Fn875(m, base.I32_extend8_s(ex), a9, aI&1, ey, base.I32_extend8_s(ez), c+29, p, c+1116)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if hc != 0 {
		goto bT
	}
	if bk&1 != 0 {
		goto aP
	}
	if bj&1 != 0 {
		goto bU
	}
	eA = 0
bV:
	bq = ao
	br = eA
	bs = cp
	bt = f
	bu = aQ
	goto j
av:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		goto bW
	}
	if v == 0 {
		goto bX
	}
	eq = 0
	m.StepsLeft = b - 1
	er = Fn10582(m, an, eq, f)
	a = m.M
	b = m.StepsLeft
	if er != 0 {
		goto bY
	}
	es = f
bZ:
	cB = es
	cC = an
	cD = eq
	goto r
ao:
	switch q - 1 {
	case 0:
		goto b0
	case 1:
		goto b1
	case 2:
		goto b2
	default:
	case 5:
		goto d
	}
	iB = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	aO = e + 4
	aY = iB
t:
	if base.I32_extend8_s(R) == 88 {
		goto b3
	}
	eh = 8829872
b4:
	da = aY
	ei = 0
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = ei - 1
	cj = ci + l
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(eh+base.I32_wrap_i64(da)&15))))
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(gW)
	f6 = int64(uint64(da) >> (uint(base.I64_extend_i32_u(int32(4))) % 64))
	if f6 != 0 {
		da = f6
		ei = ci
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c+1116))) = 0 - ci
	if v == 0 {
		bm = cj
		goto F
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	ck = cj
	ej = gX
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(ej) {
		bm = ck
		goto F
	}
	ek = 1
	el = ck - ek
	gY = 48
	*(*uint8)(unsafe.Add(a, uint32(el))) = uint8(gY)
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	em = gZ + ek
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = em
	ck = el
	ej = em
	goto b6
at:
	switch q - 1 {
	case 0:
		goto b7
	case 1:
		goto b8
	case 2:
		goto b9
	default:
	case 5:
		goto d
	}
	ix = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	aN = e + 4
	bB = ix
u:
	c9 = bB
	d8 = 0
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = d8 - 1
	cf = ce + l
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(c9)&7)+uint32(_consts[60]))))
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(gP)
	f5 = int64(uint64(c9) >> (uint(base.I64_extend_i32_u(int32(3))) % 64))
	if f5 != 0 {
		c9 = f5
		d8 = ce
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c+1116))) = 0 - ce
	if v == 0 {
		bl = cf
		goto G
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	d9 = gQ
	cg = cf
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(d9) {
		bl = cg
		goto G
	}
	ea = 1
	eb = cg - ea
	gR = 48
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(gR)
	gS = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	ec = gS + ea
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = ec
	d9 = ec
	cg = eb
	goto cb
g:
	if aL != 0 {
		goto cc
	}
	f1 = 63
	f2 = O >> (uint(f1) % 64)
	f3 = O ^ f2 - f2
	dZ = base.I32_wrap_i64(int64(uint64(O) >> (uint(f1) % 64)))
cd:
	*(*uint8)(unsafe.Add(a, uint32(c+29))) = uint8(dZ)
	bA = f3
	d0 = 0
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = d0 - 1
	cc = cb + l
	f4 = base.I64_div_u_s(bA, int64(10))
	gJ = base.I32_wrap_i64(f4*246+bA) + 48
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(gJ)
	if 9 < uint64(bA) {
		bA = f4
		d0 = cb
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c+1116))) = 0 - cb
	if v == 0 {
		aM = cc
		goto H
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	d1 = gK
	cd = cc
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(d1) {
		aM = cd
		goto H
	}
	d2 = 1
	d3 = cd - d2
	gL = 48
	*(*uint8)(unsafe.Add(a, uint32(d3))) = uint8(gL)
	gM = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	d4 = gM + d2
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = d4
	d1 = d4
	cd = d3
	goto cf
ar:
	switch q - 1 {
	case 0:
		goto cg
	default:
	case 2:
		goto ch
	case 5:
		goto d
	}
	iw = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	ca = e + 4
	c8 = iw
I:
	J = ca
	O = c8
	aL = 0
	goto g
aw:
	switch q - 1 {
	case 0:
		goto ci
	case 1:
		goto cj
	case 2:
		goto ck
	default:
	case 5:
		goto d
	}
	iq = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	J = e + 4
	O = iq
	aL = 1
	goto g
ap:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+8)))
	if gG == 6 {
		goto cl
	}
	m.StepsLeft = b - 1
	dR = Fn4671(m, b7)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	dS = dR
	b8 = dR
cm:
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if uint32(f) < uint32(b9) {
		goto cn
	}
	dT = b9
co:
	if v != 0 {
		goto cp
	}
	dU = b9
cq:
	fa = g
	fb = e + 4
	fc = dU
	fd = b8 + 16
	fe = 0
	ff = dS
	fg = f
	fh = n
	fi = h
	goto ay
cl:
	gH = *(*int32)(unsafe.Add(a, uint32(b7)))
	dS = 0
	b8 = gH
	goto cm
cn:
	dT = f
	goto co
cp:
	dU = dT
	goto cq
cj:
	it = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	J = e + 4
	O = it
	aL = 1
	goto g
ci:
	dW = (e + 7) & -8
	is = *(*int64)(unsafe.Add(a, uint32(dW)))
	J = dW + 8
	O = is
	aL = 1
	goto g
ck:
	dV = (e + 7) & -8
	ir = *(*int64)(unsafe.Add(a, uint32(dV)))
	J = dV + 8
	O = ir
	aL = 1
	goto g
cg:
	dY = (e + 7) & -8
	iv = *(*int64)(unsafe.Add(a, uint32(dY)))
	ca = dY + 8
	c8 = iv
	goto I
ch:
	dX = (e + 7) & -8
	iu = *(*int64)(unsafe.Add(a, uint32(dX)))
	ca = dX + 8
	c8 = iu
	goto I
cc:
	f3 = O
	dZ = 0
	goto cd
H:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if gN == 117 {
		goto cr
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if gO != 0 {
		goto cs
	}
	if bk&1 == 0 {
		goto ct
	}
	cJ = 43
	cK = aM
	cL = J
	cM = f
	cN = h
	goto q
cr:
	E = g
	F = J
	r = aM
	ar = 0
	s = 0
	G = f
	t = n
	H = h
	goto f
cs:
	cJ = 45
	cK = aM
	cL = J
	cM = f
	cN = h
	goto q
ct:
	if bj&1 != 0 {
		goto cu
	}
	d5 = 0
cv:
	cE = d5
	cF = aM
	cG = J
	cH = f
	cI = h
	goto C
cu:
	d5 = 32
	goto cv
b8:
	iA = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	aN = e + 4
	bB = iA
	goto u
b7:
	d7 = (e + 7) & -8
	iz = *(*int64)(unsafe.Add(a, uint32(d7)))
	aN = d7 + 8
	bB = iz
	goto u
b9:
	d6 = (e + 7) & -8
	iy = *(*int64)(unsafe.Add(a, uint32(d6)))
	aN = d6 + 8
	bB = iy
	goto u
G:
	ch = 0
	if aI&1 == ch {
		goto D
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if gT == 48 {
		goto D
	}
	ed = 1
	ee = bl - ed
	gU = 48
	*(*uint8)(unsafe.Add(a, uint32(ee))) = uint8(gU)
	gV = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	w = g
	x = aN
	y = gV + ed
	z = ee
	A = ch
	B = f
	C = n
	D = h
	goto b
b1:
	iE = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	aO = e + 4
	aY = iE
	goto t
b0:
	eg = (e + 7) & -8
	iD = *(*int64)(unsafe.Add(a, uint32(eg)))
	aO = eg + 8
	aY = iD
	goto t
b2:
	ef = (e + 7) & -8
	iC = *(*int64)(unsafe.Add(a, uint32(ef)))
	aO = ef + 8
	aY = iC
	goto t
b3:
	eh = 8829904
	goto b4
F:
	en = 0
	if (base.B2i32(aY == 0)|(aI^-1))&1 == 0 {
		g0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		eo = 2
		ep = bm - eo
		g1 = 48
		*(*uint8)(unsafe.Add(a, uint32(ep))) = uint8(g1)
		*(*uint8)(unsafe.Add(a, uint32(bm-1))) = uint8(g0)
		g2 = *(*int32)(unsafe.Add(a, uint32(c)+1116))
		w = g
		x = aO
		y = g2 + eo
		z = ep
		A = en
		B = f
		C = n
		D = h
		goto b
	}
	E = g
	F = aO
	r = bm
	ar = en
	s = 0
	G = f
	t = n
	H = h
	goto f
bW:
	cB = 6
	cC = 8691201
	cD = 0
	goto r
bX:
	m.StepsLeft = b - 1
	g3 = Fn10596(m, an)
	a = m.M
	b = m.StepsLeft
	cB = g3
	cC = an
	cD = 0
	goto r
bY:
	es = er - an
	goto bZ
bH:
	if q != 6 {
		goto d
	}
	cl = (e + 15) & -16
	av = *(*int64)(unsafe.Add(a, uint32(cl)))
	db = *(*int64)(unsafe.Add(a, uint32(cl)+8))
	g4 = m.G0
	K = g4 - 32
	m.G0 = K
	aZ = db & 281474976710655
	a0 = int64(uint64(db)>>48) & 32767
	aP = base.I32_wrap_i64(a0)
	if uint32(aP-15361) <= 2045 {
		goto cw
	}
	if base.B2i32(av|aZ == 0)|base.B2i32(a0 != 32767) == 0 {
		goto cx
	}
	if 17406 < uint32(aP) {
		goto cy
	}
	g6 = base.B2i32(a0 == 0)
	if a0 == 0 {
		goto cz
	}
	cm = 15361
cA:
	cn = cm - aP
	if 112 < cn {
		goto cB
	}
	if a0 == 0 {
		goto cC
	}
	dc = aZ | 281474976710656
cD:
	if aP != cm {
		goto cE
	}
	et = 0
cF:
	m.StepsLeft = b - 1
	Fn10624(m, K, av, dc, cn)
	a = m.M
	b = m.StepsLeft
	iH = *(*int64)(unsafe.Add(a, uint32(K)+8))
	ga = *(*int64)(unsafe.Add(a, uint32(K)))
	bD = iH<<4 | int64(uint64(ga)>>60)
	gb = base.I64_extend_i32_u(et) | ga&1152921504606846975
	if 576460752303423489 <= uint64(gb) {
		goto cG
	}
	if gb != 576460752303423488 {
		aw = bD
		goto J
	}
	aw = bD&1 + bD
J:
	g7 = base.B2i32(4503599627370495 < uint64(aw))
	if 4503599627370495 < uint64(aw) {
		goto cH
	}
	gc = aw
cI:
	a2 = gc
	a3 = base.I64_extend_i32_u(g7)
l:
	m.G0 = K + 32
	ao = cl + 16
	a9 = base.F64_reinterpret_i64(db&int64(-9223372036854775807-1) | a3<<52 | a2)
	goto bI
cw:
	bC = aZ<<4 | int64(uint64(av)>>60)
	f7 = av & 1152921504606846975
	if 576460752303423489 <= uint64(f7) {
		goto cJ
	}
	if f7 != 576460752303423488 {
		a1 = bC
		goto K
	}
	a1 = bC&1 + bC
K:
	g5 = base.B2i32(4503599627370495 < uint64(a1))
	if 4503599627370495 < uint64(a1) {
		goto cK
	}
	f8 = a1
cL:
	a2 = f8
	a3 = base.I64_extend_i32_u(g5) + base.I64_extend_i32_u(aP-15360)
	goto l
cJ:
	a1 = bC + 1
	goto K
cK:
	f8 = 0
	goto cL
cx:
	a2 = aZ<<4 | int64(uint64(av)>>60) | 2251799813685248
	a3 = 2047
	goto l
cy:
	a2 = 0
	a3 = 2047
	goto l
cz:
	cm = 15360
	goto cA
cB:
	f9 = 0
	a2 = f9
	a3 = f9
	goto l
cC:
	dc = aZ
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn10623(m, K+16, av, dc, 128-cn)
	a = m.M
	b = m.StepsLeft
	iF = *(*int64)(unsafe.Add(a, uint32(K)+16))
	iG = *(*int64)(unsafe.Add(a, uint32(K)+24))
	et = base.B2i32(iF|iG != 0)
	goto cF
cG:
	aw = bD + 1
	goto J
cH:
	gc = aw ^ 4503599627370496
	goto cI
bJ:
	bv = g
	bw = ao
	bx = ev
	by = 8502775
	goto i
bK:
	bv = g
	bw = ao
	bx = ev
	by = 8530702
	goto i
bL:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	co = g8
	aQ = 11743716
	goto bM
bN:
	ex = 70
	goto bO
bP:
	ey = f
	goto bQ
bR:
	g9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9))))
	ez = ha
	goto bS
bT:
	cO = ao
	cP = 45
	cQ = cp
	cR = f
	cS = aQ
	goto p
bU:
	eA = 32
	goto bV
bl:
	if q != 6 {
		goto d
	}
	cq = (e + 15) & -16
	ax = *(*int64)(unsafe.Add(a, uint32(cq)))
	dd = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	hd = m.G0
	L = hd - 32
	m.G0 = L
	a4 = dd & 281474976710655
	a5 = int64(uint64(dd)>>48) & 32767
	aR = base.I32_wrap_i64(a5)
	if uint32(aR-15361) <= 2045 {
		goto cM
	}
	if base.B2i32(ax|a4 == 0)|base.B2i32(a5 != 32767) == 0 {
		goto cN
	}
	if 17406 < uint32(aR) {
		goto cO
	}
	hf = base.B2i32(a5 == 0)
	if a5 == 0 {
		goto cP
	}
	cr = 15361
cQ:
	cs = cr - aR
	if 112 < cs {
		goto cR
	}
	if a5 == 0 {
		goto cS
	}
	de = a4 | 281474976710656
cT:
	if aR != cr {
		goto cU
	}
	eB = 0
cV:
	m.StepsLeft = b - 1
	Fn10624(m, L, ax, de, cs)
	a = m.M
	b = m.StepsLeft
	iK = *(*int64)(unsafe.Add(a, uint32(L)+8))
	gg = *(*int64)(unsafe.Add(a, uint32(L)))
	bF = iK<<4 | int64(uint64(gg)>>60)
	gh = base.I64_extend_i32_u(eB) | gg&1152921504606846975
	if 576460752303423489 <= uint64(gh) {
		goto cW
	}
	if gh != 576460752303423488 {
		ay = bF
		goto L
	}
	ay = bF&1 + bF
L:
	hg = base.B2i32(4503599627370495 < uint64(ay))
	if 4503599627370495 < uint64(ay) {
		goto cX
	}
	gi = ay
cY:
	a7 = gi
	a8 = base.I64_extend_i32_u(hg)
m:
	m.G0 = L + 32
	ap = cq + 16
	az = base.F64_reinterpret_i64(dd&int64(-9223372036854775807-1) | a8<<52 | a7)
	goto bm
cM:
	bE = a4<<4 | int64(uint64(ax)>>60)
	gd = ax & 1152921504606846975
	if 576460752303423489 <= uint64(gd) {
		goto cZ
	}
	if gd != 576460752303423488 {
		a6 = bE
		goto M
	}
	a6 = bE&1 + bE
M:
	he = base.B2i32(4503599627370495 < uint64(a6))
	if 4503599627370495 < uint64(a6) {
		goto c0
	}
	ge = a6
c1:
	a7 = ge
	a8 = base.I64_extend_i32_u(he) + base.I64_extend_i32_u(aR-15360)
	goto m
cZ:
	a6 = bE + 1
	goto M
c0:
	ge = 0
	goto c1
cN:
	a7 = a4<<4 | int64(uint64(ax)>>60) | 2251799813685248
	a8 = 2047
	goto m
cO:
	a7 = 0
	a8 = 2047
	goto m
cP:
	cr = 15360
	goto cQ
cR:
	gf = 0
	a7 = gf
	a8 = gf
	goto m
cS:
	de = a4
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn10623(m, L+16, ax, de, 128-cs)
	a = m.M
	b = m.StepsLeft
	iI = *(*int64)(unsafe.Add(a, uint32(L)+16))
	iJ = *(*int64)(unsafe.Add(a, uint32(L)+24))
	eB = base.B2i32(iI|iJ != 0)
	goto cV
cW:
	ay = bF + 1
	goto L
cX:
	gi = ay ^ 4503599627370496
	goto cY
bn:
	w = g
	x = ap
	y = 3
	z = 8634535
	A = 0
	B = f
	C = n
	D = h
	goto b
bo:
	eD = base.F64_gt(az, float64(0))
	if eD != 0 {
		goto c2
	}
	eE = 8640223
c3:
	if eD != 0 {
		goto c4
	}
	eF = 4
c5:
	bv = g
	bw = ap
	bx = eF
	by = eE
	goto i
c2:
	eE = 8640224
	goto c3
c4:
	eF = 3
	goto c5
bp:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ct = hh
	aS = 11743716
	goto bq
br:
	eH = eG
	goto bs
bt:
	aT = eH
	goto bu
bv:
	eJ = 46
	goto bw
bx:
	eK = 69
	goto by
bz:
	eN = 32
	goto bA
bB:
	eO = 43
	goto bC
bD:
	bn = cu
	goto bE
bF:
	eR = eQ
	goto bG
bj:
	eU = i
	goto bk
aV:
	eZ = f
	goto aW
aX:
	e0 = eZ
	goto aY
aR:
	cx = base.I32_extend8_s(bp)
	if base.B2i32(uint32(cx-48) < 10)|base.B2i32(uint32(cx|32-97) < 26) != 0 {
		goto aO
	}
	cy = bo
	goto aS
aU:
	e4 = 0
	E = cy
	F = e2
	r = cA
	ar = e4
	s = e4
	G = f
	t = 32
	H = h
	goto f
B:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c3 != 0 {
		goto c6
	}
	c5 = aW
c7:
	m.StepsLeft = b - 1
	h4 = Fn5011(m, d, c5, 0)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)))
	h6 = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	fL = fK
	fM = c5
	fN = h6
c8:
	if aW != 0 {
		goto c9
	}
da:
	h7 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h7)+12)) = fM
	o = fI
	goto aG
az:
	if ar^1|base.B2i32(t != 48) == 0 {
		goto db
	}
	fp = bz
	cZ = r
	N = I
dc:
	as = N - fp
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		goto dd
	}
	if aV == 0 {
		goto de
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	fv = fu + as
	hT = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(fv) < uint32(hT) {
		c1 = as
		fy = fu
		fz = aV
		goto df
	}
	fw = fv
dg:
	m.StepsLeft = b - 1
	hU = Fn5011(m, d, fw, 0)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	fx = *(*int32)(unsafe.Add(a, uint32(d)))
	hX = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	c1 = N - hW
	fy = hX
	fz = fx
df:
	if c1 != 0 {
		goto dh
	}
di:
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	hY = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	*(*int32)(unsafe.Add(a, uint32(fA)+12)) = hY + (N - fB)
	aW = fB
	fH = cZ
	fI = N
	goto B
db:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if k != 0 {
		goto dj
	}
	if aU == 0 {
		goto dk
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	cV = hG + 1
	hH = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cV) < uint32(hH) {
		fn = aU
		cX = cV
		goto dl
	}
	cW = cV
dm:
	m.StepsLeft = b - 1
	hI = Fn5011(m, d, cW, 0)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(d)))
	fn = hK
	cX = cW
dl:
	*(*uint8)(unsafe.Add(a, uint32(fn+cX+15))) = uint8(fk)
	hL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(hL)+12)) = cX
dn:
	hM = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	cY = 1
	fo = hM - cY
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = fo
	fp = fo
	cZ = r + cY
	N = I - cY
	goto dc
dj:
	if aU != 0 {
		goto do
	}
dp:
	m.StepsLeft = b - 1
	Fn5015(m, d, 1)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(d)))
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fm = hE
	cU = hF
dq:
	*(*int32)(unsafe.Add(a, uint32(i))) = cU + 1
	*(*uint8)(unsafe.Add(a, uint32(fm+cU))) = uint8(fk)
	goto dn
do:
	hC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 1 < uint32(hC-fl) {
		fm = aU
		cU = fl
		goto dq
	}
	goto dp
dk:
	cW = 1
	goto dm
dd:
	if aV != 0 {
		goto dr
	}
ds:
	m.StepsLeft = b - 1
	Fn5015(m, d, as)
	a = m.M
	b = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	hQ = *(*int32)(unsafe.Add(a, uint32(d)))
	hR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c0 = N - hP
	fr = hR
	fs = hQ
dt:
	if c0 != 0 {
		goto du
	}
dv:
	hS = *(*int32)(unsafe.Add(a, uint32(i)))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	*(*int32)(unsafe.Add(a, uint32(i))) = hS + (N - ft)
	at = ft
	fC = cZ
	fD = N
	goto aA
dr:
	hN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(as) < uint32(hN-fq) {
		c0 = as
		fr = fq
		fs = aV
		goto dt
	}
	goto ds
du:
	base.MemoryFill(m, fr+fs, t, c0)
	goto dv
de:
	fw = as
	goto dg
dh:
	base.MemoryFill(m, fy+fz+16, t, c1)
	goto di
aB:
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(at) < uint32(hZ-fF) {
		fG = fE
		c2 = fF
		goto aD
	}
	goto aC
aE:
	base.MemoryCopy(m, fG+c2, fC, at)
	goto aF
c6:
	fJ = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	c4 = fJ + aW
	h3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(c4) < uint32(h3) {
		fL = c3
		fM = c4
		fN = fJ
		goto c8
	}
	c5 = c4
	goto c7
c9:
	base.MemoryCopy(m, fL+fN+16, fH, aW)
	goto da
aH:
	if aX != 0 {
		goto dw
	}
dx:
	m.StepsLeft = b - 1
	Fn5015(m, d, au)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	ib = *(*int32)(unsafe.Add(a, uint32(d)))
	ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fR = ib
	c6 = o - ia
	fS = ic
dy:
	if c6 != 0 {
		goto dz
	}
dA:
	id = *(*int32)(unsafe.Add(a, uint32(i)))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	*(*int32)(unsafe.Add(a, uint32(i))) = id + (o - ie)
	goto o
dw:
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(au) < uint32(h8-fQ) {
		fR = aX
		c6 = au
		fS = fQ
		goto dy
	}
	goto dx
dz:
	base.MemoryFill(m, fR+fS, t, c6)
	goto dA
aI:
	fV = au
	goto aK
aL:
	base.MemoryFill(m, fX+fY+16, t, c7)
	goto aM
}
func Fn5165(m *base.Module, l0 int32) int32 {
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
	ec = *(*int32)(unsafe.Add(a, _consts[61]))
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
	es = *(*int32)(unsafe.Add(a, _consts[62]))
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
	cA = Fn5166(m, y, c+12)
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
	eK = Fn10564(m, aY+p, cB-p, 8603184, c)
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
	cW = 8555876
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
	dt = Fn5166(m, l, c+12)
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
	fw = *(*int32)(unsafe.Add(a, _consts[62]))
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
	fF = *(*int32)(unsafe.Add(a, _consts[62]))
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
	fI = *(*int32)(unsafe.Add(a, _consts[63]))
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
	eh = *(*int32)(unsafe.Add(a, _consts[62]))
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
	ee = *(*int32)(unsafe.Add(a, _consts[62]))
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
	ek = *(*int32)(unsafe.Add(a, _consts[62]))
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
	cU = Fn5166(m, e, c+12)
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
	cl = Fn5166(m, ap, c+12)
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
	ev = *(*int32)(unsafe.Add(a, _consts[62]))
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
	eE = *(*int32)(unsafe.Add(a, _consts[62]))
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
	cD = Fn5166(m, e, c+12)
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
	eQ = *(*int32)(unsafe.Add(a, _consts[62]))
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
	c0 = Fn5166(m, g, c+12)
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
	e8 = *(*int32)(unsafe.Add(a, _consts[62]))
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
	dh = Fn5166(m, l, c+12)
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
	fi = *(*int32)(unsafe.Add(a, _consts[62]))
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
	fp = *(*int32)(unsafe.Add(a, _consts[62]))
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
	fz = *(*int32)(unsafe.Add(a, _consts[62]))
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
func Fn6639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	jz = Fn5268(m, jy)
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
	Fn5302(m, j, l2)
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
	jX = Fn5311(m, jW)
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
	j1 = Fn5260(m, j0, 1, 8761975)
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
	Fn4563(m, c+8)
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
	Fn4504(m, c - -64, 8, eH, eH)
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
	Fn4563(m, c - -64)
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
	k7 = *(*int32)(unsafe.Add(b, _consts[64]))
	if k7 != 0 {
		l = p
		goto g
	}
	k8 = *(*int32)(unsafe.Add(b, _consts[65]))
	fh = *(*int32)(unsafe.Add(b, uint32(l2)+36))
	if fh == 0 {
		goto aH
	}
	m.StepsLeft = a - 1
	k9 = Fn6525(m, fh, k8)
	b = m.M
	a = m.StepsLeft
	fi = k9
aI:
	if fi != 0 {
		goto aJ
	}
	lf = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	lg = Fn5260(m, lf, 1, 8683458)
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
	lj = Fn5260(m, li, 1, 8664280)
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
	eE = int32(*(*uint8)(unsafe.Add(b, _consts[66])))
	if base.B2i32(bl == 0)|base.B2i32(bl != eE) != 0 {
		bp = bl
		bq = eE
		goto G
	}
	bm = f + 1
	bn = 8568526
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
	j6 = Fn6642(m, j5, c+56)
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
	js = Fn5291(m, bi, et)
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
	ju = Fn5260(m, bi, 1, 8665135)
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
	jw = Fn6647(m, bi, l2)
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
	jm = Fn5260(m, bh, 9, 8614366)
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
	jq = Fn5260(m, bh, 3, 8663976)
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
	eh = Fn10588(m, bd, eg)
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
	ej = 8509289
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
	i1 = Fn10497(m, L)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i2 = Fn10497(m, bg)
	b = m.M
	a = m.StepsLeft
	if i1 == i2 {
		goto I
	}
	ah = K
	ai = L
s:
	m.StepsLeft = a - 1
	i3 = Fn10497(m, ai)
	b = m.M
	a = m.StepsLeft
	i4 = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	m.StepsLeft = a - 1
	i5 = Fn10497(m, i4)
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
	v = Fn5039(m, aj, N+12)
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
	u = Fn5039(m, ag, I+12)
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
	t = Fn5039(m, af, G+12)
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
	iy = Fn5268(m, ix)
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
	iB = Fn5298(m, iA, d9)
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
	iE = Fn5311(m, iD)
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
	iG = Fn6639(m, l0, l1, bb, l3, l4, l5, l6)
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
	iv = Fn6639(m, l0, l1, ba, l3, l4, l5, l6)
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
	g8 = Fn5260(m, g7, 1, 8664608)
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
	Fn4504(m, c+dh, dh, di, di)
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
	hs = *(*int32)(unsafe.Add(b, _consts[67]))
	dI = *(*int32)(unsafe.Add(b, uint32(l2)+36))
	if dI == 0 {
		goto bd
	}
	m.StepsLeft = a - 1
	ht = Fn6525(m, dI, hs)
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
	hw = Fn6642(m, hv, c+56)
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
	g5 = Fn10729(m, g4, 0, 1)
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
	hc = *(*int32)(unsafe.Add(b, _consts[68]))
	dl = *(*int32)(unsafe.Add(b, uint32(x)+36))
	if dl == 0 {
		goto bh
	}
	m.StepsLeft = a - 1
	hd = Fn6525(m, dl, hc)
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
	s = 8762000
bl:
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	dt = int32(*(*uint8)(unsafe.Add(b, _consts[66])))
	if base.B2i32(aE == 0)|base.B2i32(aE != dt) != 0 {
		aI = aE
		aJ = dt
		goto M
	}
	aF = s + 1
	aG = 8568526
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
	dv = Fn10596(m, s)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dw = Fn4501(m, hg, s, dv)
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
	dp = 8762000
bs:
	A = dp
	goto j
bq:
	A = 8762000
	goto j
br:
	dp = do
	goto bs
bk:
	dr = *(*int32)(unsafe.Add(b, uint32(dq)+40))
	if dr != 0 {
		goto bt
	}
	ds = 8762000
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
	Fn6638(m, c+52, r, dA, dC, dv)
	b = m.M
	a = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ho = Fn10596(m, r)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = 13
	if dB != 0 {
		goto bx
	}
	dD = 8762000
by:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = dD
	m.StepsLeft = a - 1
	hp = Fn4543(m, c+8, r, ho, c - -64)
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
	hm = Fn10589(m, X, r)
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
	aV = 8762000
bF:
	m.StepsLeft = a - 1
	dO = Fn4501(m, hC, aV, dN)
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
	hF = Fn10596(m, F)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dT = Fn4501(m, c+8, F, hF)
	b = m.M
	a = m.StepsLeft
	if dT != 0 {
		goto bJ
	}
bK:
	m.StepsLeft = a - 1
	hI = Fn6641(m, n, F)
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
	ig = Fn6642(m, ie, c+56)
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
	ij = Fn5260(m, ii, 8, 8716060)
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
	im = Fn6645(m, il, d, d7)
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
	ip = Fn5260(m, io, 1, 8718297)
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
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 8509289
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
	hA = Fn10589(m, d, f)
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
	hB = Fn10596(m, d)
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
	hH = Fn6641(m, hG, aV)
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
	dY = int32(*(*uint8)(unsafe.Add(b, _consts[69])))
	if base.B2i32(aZ == dX)|base.B2i32(aZ != dY) != 0 {
		a3 = aZ
		a4 = dY
		goto W
	}
	a0 = n + 1
	a1 = 8443008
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
	d3 = Fn10596(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	hK = Fn4501(m, d2, n, d3)
	b = m.M
	a = m.StepsLeft
	if hK != 0 {
		goto b3
	}
	m.StepsLeft = a - 1
	Fn6638(m, c+52, n, 0, d, a6)
	b = m.M
	a = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = d
	m.StepsLeft = a - 1
	hO = Fn4543(m, c+8, n, d3, c - -64)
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
	hS = Fn6642(m, hR, c+56)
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
	hV = Fn5260(m, hU, 7, 8664811)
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
	hY = Fn5291(m, hX, a7)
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
	h1 = Fn5260(m, h0, 2, 8716243)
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
	h4 = Fn6645(m, h3, d, 1)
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
	h7 = Fn5260(m, h6, 1, 8718297)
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
	hJ = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	a6 = hJ
	goto b2
b3:
	m.StepsLeft = a - 1
	hL = Fn6644(m, c+52, d2, d, a6, l4)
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
	it = Fn6642(m, is, c+56)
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
	ic = Fn10589(m, f, d)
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
	iN = Fn6645(m, iI, iM, 0)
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
	iU = Fn5260(m, bc, 4, 8686453)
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
	iY = Fn5260(m, bc, 3, 8664082)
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
	iS = Fn10604(m, H, 8686455)
	b = m.M
	a = m.StepsLeft
	if iS != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	ee = Fn10596(m, H)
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
	iW = Fn5291(m, bc, ef)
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
	jb = Fn5260(m, J, 2, 8648525)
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
	je = Fn5291(m, J, jd)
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
	jg = Fn5260(m, J, 1, 8724185)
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
	jk = Fn5260(m, J, 2, 8663987)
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
	ja = Fn10604(m, i9, 8663987)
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
	ji = Fn5291(m, J, eq)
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
	jo = Fn5291(m, bh, er)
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
	Fn5301(m, j, l2)
	b = m.M
	a = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto B
q:
	m.StepsLeft = a - 1
	Fn6010(m)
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
	Fn5147(m, jS, l2, ew, jT&1)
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
	ez = 8635465
cq:
	m.StepsLeft = a - 1
	jG = Fn5300(m, j, ez)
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
	Fn5147(m, jI, l2, jJ, jK&1)
	b = m.M
	a = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(j)+8))
	m.StepsLeft = a - 1
	jM = Fn5268(m, y)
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
	Fn5245(m, eA)
	b = m.M
	a = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = 0
	jP = *(*int32)(unsafe.Add(b, uint32(y)+16))
	m.StepsLeft = a - 1
	Fn5126(m, jP)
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
	Fn4563(m, c - -64)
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
	lM = Fn5260(m, q, 1, 8724185)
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
	lT = Fn10729(m, lS, 0, 1)
	b = m.M
	a = m.StepsLeft
	if lT != 0 {
		goto e
	}
	gU = *(*int32)(unsafe.Add(b, uint32(h)+8))
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(gU))))
	gV = int32(*(*uint8)(unsafe.Add(b, _consts[69])))
	if base.B2i32(c7 == 0)|base.B2i32(c7 != gV) != 0 {
		db = c7
		dc = gV
		goto aa
	}
	c8 = gU + 1
	c9 = 8443008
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
	lV = Fn6647(m, q, h)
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
	ay = 8762000
cA:
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	gS = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
	if base.B2i32(c1 == 0)|base.B2i32(c1 != gS) != 0 {
		c5 = c1
		c6 = gS
		goto ab
	}
	c2 = ay + 1
	c3 = 8680782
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
	kl = Fn10596(m, o)
	b = m.M
	a = m.StepsLeft
	km = *(*int32)(unsafe.Add(b, uint32(c+52)))
	if o != 0 {
		goto cE
	}
	bv = 8762000
cF:
	m.StepsLeft = a - 1
	eO = Fn4501(m, km, bv, kl)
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
	kp = Fn10596(m, Q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eT = Fn4501(m, c+8, Q, kp)
	b = m.M
	a = m.StepsLeft
	if eT != 0 {
		goto cJ
	}
cK:
	m.StepsLeft = a - 1
	ks = Fn6641(m, kk, Q)
	b = m.M
	a = m.StepsLeft
	if ks == 0 {
		goto cL
	}
	eV = Q
cI:
	R = eV
cM:
	kt = *(*int32)(unsafe.Add(b, _consts[68]))
	eX = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if eX == 0 {
		goto cN
	}
	m.StepsLeft = a - 1
	ku = Fn6525(m, eX, kt)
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
	kM = Fn10596(m, o)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	kN = Fn6644(m, c+52, c+8, o, kM, l4)
	b = m.M
	a = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	bR = kN
cS:
	m.StepsLeft = a - 1
	kV = Fn5260(m, q, 7, 8664811)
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
	kX = Fn5291(m, q, bR)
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
	kZ = Fn5260(m, q, 2, 8716243)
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
	k1 = Fn6645(m, q, o, 1)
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
	k3 = Fn5260(m, q, 1, 8718297)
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
	O = Fn10596(m, eK)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	P = Fn4978(m, O&-8+24)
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
	kf = Fn4549(m, c - -64, D)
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
	Fn4930(m, D)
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
	kb = Fn10596(m, bs)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	kc = Fn10596(m, eM)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	kd = Fn4499(m, bs, kb, 8762000, 1, eM, kc)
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
	kr = Fn6641(m, kq, bv)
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
	k = 8762000
c2:
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	e2 = int32(*(*uint8)(unsafe.Add(b, _consts[66])))
	if base.B2i32(bz == 0)|base.B2i32(bz != e2) != 0 {
		bD = bz
		bE = e2
		goto ae
	}
	bA = k + 1
	bB = 8568526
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
	kA = Fn10596(m, e7)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e8 = Fn4501(m, c+8, e7, kA)
	b = m.M
	a = m.StepsLeft
	if e8 != 0 {
		goto c6
	}
c7:
	T = *(*int32)(unsafe.Add(b, uint32(h)+8))
	kB = *(*int32)(unsafe.Add(b, uint32(c)+52))
	m.StepsLeft = a - 1
	kC = Fn10596(m, k)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fd = Fn4501(m, kB, k, kC)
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
	e1 = 8762000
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
	kz = Fn10589(m, S, k)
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
	kI = Fn10589(m, as, T)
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
	kQ = Fn10596(m, o)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn6638(m, c+52, at, 0, o, kQ)
	b = m.M
	a = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	kS = Fn10596(m, at)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+168)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+160)) = o
	m.StepsLeft = a - 1
	kT = Fn4543(m, c+8, at, kS, c+160)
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
	kK = Fn10596(m, bQ)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	kL = Fn4501(m, c+8, bQ, kK)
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
	au = Fn10596(m, g)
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
	ld = Fn5260(m, lc, 2, 8683457)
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
	cJ = 8502467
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
	cM = 8565864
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
	cB = 8411516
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
	cF = 8506776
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
	cx = 8475695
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
	cq = 8475739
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
	ct = 8468117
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
	b5 = 8597037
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
	b8 = 8551950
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
	cc = 8404315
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
	ch = 8507108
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
	cm = 8515311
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
	bT = 8612940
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
	bW = 8543029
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
	bZ = 8514534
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
	b2 = 8609020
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
	ll = *(*int32)(unsafe.Add(b, _consts[65]))
	gA = *(*int32)(unsafe.Add(b, uint32(l2)+36))
	if gA == 0 {
		goto d9
	}
	m.StepsLeft = a - 1
	lm = Fn6525(m, gA, ll)
	b = m.M
	a = m.StepsLeft
	gB = lm
ea:
	if gB == 0 {
		goto ap
	}
	cO = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	gC = 8540506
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
	gI = Fn4575(m, gH, base.I32_rotl(l2, int32(29)))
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
	lA = Fn5260(m, lz, 2, 8680981)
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
	lD = Fn6642(m, lC, c+56)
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
	lG = Fn5260(m, lF, 1, 8664280)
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
	lt = Fn6639(m, l0, c+52, aw, B, l4, gJ, l6)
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
	lr = Fn6648(m, lq, gz)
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
	lx = Fn6648(m, lw, l5)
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
	lK = 8443007
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(cU))))
	gM = int32(*(*uint8)(unsafe.Add(b, _consts[69])))
	if base.B2i32(cV == 0)|base.B2i32(cV != gM) != 0 {
		cZ = cV
		c0 = gM
		goto as
	}
	cW = cU + 1
	cX = 8443008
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
	gR = 8762000
er:
	ay = gR
	goto cA
eq:
	gR = gQ
	goto er
cu:
	m.StepsLeft = a - 1
	lO = Fn5291(m, q, w)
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
	lQ = Fn5260(m, q, 1, 8665135)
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
	Fn6640(m, c+52)
	b = m.M
	a = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto D
	goto D
}
func Fn8007(m *base.Module, l0 int32) int32 {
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
	h = Fn4991(m, 1, 16)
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
	dr = Fn7771(m, h, l0)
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
	dt = Fn7773(m, aw, l0)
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
	dv = Fn7771(m, h+8, l0)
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
	dx = Fn7771(m, h+10, l0)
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
	dz = Fn7773(m, j, l0)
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
	c = Fn4991(m, 1, 64)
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
	dD = Fn7773(m, k, l0)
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
	dF = Fn7773(m, bp, l0)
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
	dH = Fn7773(m, ax, l0)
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
	dJ = Fn7771(m, bq, l0)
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
	dL = Fn7771(m, br, l0)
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
	dN = Fn7773(m, c+24, l0)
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
	dP = Fn7773(m, c+28, l0)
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
	dR = Fn7773(m, c+32, l0)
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
	dT = Fn7773(m, c+36, l0)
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
	dV = Fn7773(m, bs, l0)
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
	dX = Fn7773(m, bt, l0)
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
	d1 = Fn8008(m, l0, c, d0)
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
	d3 = Fn7769(m, d, l0)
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
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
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
	Fn4930(m, h)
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
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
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
	Fn7713(m, g)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto q
ad:
	m.StepsLeft = b - 1
	e2 = Fn7711(m, b4, b3)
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
	eM = Fn7704(m, aD, eL)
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
	eQ = Fn7704(m, bX, bY)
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
	eT = Fn7704(m, b0, bW)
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
	eY = Fn7712(m, b4, b3)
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
	eh = Fn7773(m, c+8, l0)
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
	ej = Fn7773(m, az, l0)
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
	el = Fn7771(m, bI, l0)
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
	en = Fn7771(m, bJ, l0)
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
	eq = Fn7773(m, aA, l0)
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
	es = Fn7773(m, c+28, l0)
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
	eu = Fn7773(m, c+32, l0)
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
	ew = Fn7773(m, c+36, l0)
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
	ey = Fn7773(m, c+40, l0)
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
	eA = Fn7773(m, c+44, l0)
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
	eC = Fn7775(m, d, 24, l0)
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
	d7 = Fn7771(m, c+8, l0)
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
	d9 = Fn7771(m, bC, l0)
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
	eb = Fn7771(m, bD, l0)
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
	ed = Fn7771(m, c+20, l0)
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
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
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
	ho = Fn8009(m, g, l0, de, base.B2i32(hn == 2))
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
	hr = Fn7777(m, l0)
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
	hx = Fn8010(m, hv, hw, d+44)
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
	hE = Fn7769(m, d+40, l0)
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
	Fn7725(m, g, dl, di, av)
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
	gv = Fn8009(m, g, l0, cW, base.B2i32(cS == 2))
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
	gy = Fn7777(m, l0)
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
	gE = Fn8010(m, gC, gD, d+44)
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
	e8 = Fn8009(m, g, l0, b8, base.B2i32(e7 == 2))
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
	fb = Fn7777(m, l0)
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
	fh = Fn8010(m, ff, fg, d+44)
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
	fo = Fn7769(m, d+40, l0)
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
	Fn7725(m, g, cf, cc, O)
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
	fd = Fn7776(m, l0, b9)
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
	fm = Fn7769(m, d, l0)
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
	fB = Fn7777(m, l0)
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
	fH = Fn8010(m, fF, fG, d)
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
	f3 = Fn7769(m, d+36, l0)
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
	f5 = Fn7769(m, d+40, l0)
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
	f7 = Fn7769(m, d+44, l0)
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
	Fn7725(m, g, S, cm, al<<8+ak+aj<<16+am<<24)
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
	fy = Fn8008(m, l0, c, 1)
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
	fv = Fn8008(m, l0, c, 0)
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
	fD = Fn7776(m, l0, ck)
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
	fM = Fn7769(m, d+44, l0)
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
	gc = Fn7773(m, d+28, l0)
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
	ge = Fn8015(m, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ad = Fn8014(m, ac)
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
	gh = Fn8015(m, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	af = Fn8014(m, ae)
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
	gk = Fn8015(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ah = Fn8014(m, ag)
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
	gn = Fn8015(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ai = Fn8014(m, C)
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
	fO = Fn7771(m, d+34, l0)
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
	fQ = Fn8015(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	V = Fn8014(m, U)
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
	fT = Fn8015(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	X = Fn8014(m, W)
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
	fW = Fn8015(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Z = Fn8014(m, Y)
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
	fZ = Fn8015(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aa = Fn8014(m, x)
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
	gA = Fn7776(m, l0, cX)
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
	gQ = Fn8013(m, g, l0, c)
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
	gM = Fn7769(m, d, l0)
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
	Fn7725(m, g, ap, cZ, aq)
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
	gK = Fn7769(m, d, l0)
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
	gU = Fn8009(m, g, l0, c4, base.B2i32(gT == 2))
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
	gX = Fn7777(m, l0)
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
	g3 = Fn8010(m, g1, g2, d+44)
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
	gZ = Fn7776(m, l0, c5)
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
	hk = Fn8013(m, g, l0, c)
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
	g9 = Fn7769(m, d+40, l0)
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
	Fn7725(m, g, H, bk, ar)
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
	Fn7725(m, g, c9, bk, as)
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
	hi = Fn7769(m, d, l0)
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
	ht = Fn7776(m, l0, df)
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
	hC = Fn7769(m, d, l0)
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
func Fn8256(m *base.Module, l0 int32, l1 int32) {
	ac := m.StepsLeft
	a := m.M
	var bE, dj, o, e, f, g, h, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, u, G, v, H, I, J, K, L, ad int32
	var N, ae, O, af, ag, w, ah, ai, bj, bV, bW, aj, p, q, ak, n int32
	var r, al, d, am, P, an, ao, i, dk, bX, dl, j, b, dm, k, dn int32
	var l, do, bY, x, ap, aq, dp, dq, dr, ds, bZ, ar, as, dt, du, dv int32
	var dw, b0, at, au, dx, dy, dz, dA, b1, av, aw, ax, ay, az, aA, dB int32
	var dC, dD, dE, b2, aB, aC, dF, dG, dH, dI, b3, aD, aE, dJ, dK, dL int32
	var dM, b4, aF, aG, dN, dO, dP, dQ, b5, aH, dR, dS, dT, dU, b6, aI int32
	var dV, dW, dX, dY, b7, aJ, dZ, d0, d1, d2, b8, aK, d3, d4, d5, d6 int32
	var b9, aL, d7, d8, d9, ea, ca, aM, eb, ec, ed, ee, cb, aN, ef, eg int32
	var eh, ei, cc, aO, ej, ek, el, em, cd, aP, en, eo, ep, eq, ce, aQ int32
	var er, es, et, eu, cf, aR, ev, ew, ex, ey, cg, aS, ez, eA, eB, eC int32
	var ch, aT, eD, eE, eF, eG, ci, aU, eH, eI, eJ, eK, cj, aV, eL, eM int32
	var eN, eO, ck, aW, eP, eQ, eR, eS, cl, aX, eT, eU, eV, eW, cm, aY int32
	var eX, eY, eZ, e0, cn, aZ, e1, e2, e3, e4, co, a0, e5, e6, e7, e8 int32
	var cp, a1, e9, fa, fb, fc, cq, a2, fd, fe, ff, fg, cr, a3, fh, fi int32
	var fj, fk, cs, a4, fl, fm, fn, fo, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, s, c, a5, y, Q, cW, z, bk, bl, cX, bm int32
	var bn, bo, bp, A, bq, br, cY, a6, a7, bs, t, cZ, c0, a8, bt, a9 int32
	var c1, bu, c2, ba, c3, R, B, bb, bv, bc, bw, bx, c4, c5, by, bz int32
	var c6, bd, c7, bA, S, bB, c8, be, c9, da, db, dc, T, dd, de, C int32
	var bf, D, df, dg, bC, bg, dh, U, bD, V, W, X, bh, E, F, Y int32
	var Z, aa, ab, bi, di int32
	bE = 0
	dj = m.G0
	o = dj - 32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = e + 3072
	g = e + 2048
	h = e + 1024
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = bP
	G = bR
	v = bQ
	H = bU
	I = bJ
	J = bI
	K = bK
	L = bL
	ad = bO
	N = bT
	ae = bF
	O = bS
	af = bG
	ag = bH
	w = bE
	ah = bM
	ai = bN
	bj = bE
	for {
		ac--
		if ac < 0 {
			ac = base.StepsOut(m, ac)
		}
		if uint32(bj) <= 7 {
			bV = l0 + w
			bW = *(*int32)(unsafe.Add(a, uint32(bV)))
			aj = G ^ I
			p = 16
			q = 16711680
			ak = u ^ L
			n = 8
			r = 65280
			al = ae ^ ai
			d = 255
			am = N ^ ag
			P = 24
			an = aj<<(uint(p)%32)&q | (ak<<(uint(n)%32)&r | al&d) | am<<(uint(P)%32)
			ao = bW + an
			i = 2
			dk = *(*int32)(unsafe.Add(a, uint32(e+ao&d<<(uint(i)%32))))
			bX = 4
			dl = *(*int32)(unsafe.Add(a, uint32(bV+bX)))
			j = 6
			b = 1020
			dm = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(ao)>>(uint(j)%32))&b)))
			k = 14
			dn = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(ao)>>(uint(k)%32))&b)))
			l = 22
			do = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(ao)>>(uint(l)%32))&b)))
			bY = dk ^ dl ^ dm ^ dn ^ do
			x = -16777216
			ap = am<<(uint(p)%32)&x | (aj<<(uint(n)%32)&q | (ak&r | int32(uint32(al)>>(uint(n)%32))&d))
			aq = bY + ap
			dp = *(*int32)(unsafe.Add(a, uint32(e+aq&d<<(uint(i)%32))))
			dq = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aq)>>(uint(j)%32))&b)))
			dr = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aq)>>(uint(k)%32))&b)))
			ds = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aq)>>(uint(l)%32))&b)))
			bZ = dp ^ dq ^ dr ^ ds ^ bW
			ar = am<<(uint(n)%32)&x | (aj&q | (int32(uint32(ak)>>(uint(n)%32))&r | int32(uint32(al)>>(uint(p)%32))&d))
			as = bZ + ar
			dt = *(*int32)(unsafe.Add(a, uint32(e+as&d<<(uint(i)%32))))
			du = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(as)>>(uint(j)%32))&b)))
			dv = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(as)>>(uint(k)%32))&b)))
			dw = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(as)>>(uint(l)%32))&b)))
			b0 = dt ^ du ^ dv ^ dw ^ bY
			at = am&x | (int32(uint32(aj)>>(uint(n)%32))&q | (int32(uint32(ak)>>(uint(p)%32))&r | int32(uint32(al)>>(uint(P)%32))))
			au = b0 + at
			dx = *(*int32)(unsafe.Add(a, uint32(e+au&d<<(uint(i)%32))))
			dy = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(au)>>(uint(j)%32))&b)))
			dz = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(au)>>(uint(k)%32))&b)))
			dA = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(au)>>(uint(l)%32))&b)))
			b1 = dx ^ dy ^ dz ^ dA ^ bZ
			av = J ^ O
			aw = v ^ K
			ax = ad ^ ah
			ay = H ^ af
			az = av<<(uint(p)%32)&q | (aw<<(uint(n)%32)&r | ax&d) | ay<<(uint(P)%32)
			aA = b1 + az
			dB = *(*int32)(unsafe.Add(a, uint32(e+aA&d<<(uint(i)%32))))
			dC = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aA)>>(uint(j)%32))&b)))
			dD = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aA)>>(uint(k)%32))&b)))
			dE = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aA)>>(uint(l)%32))&b)))
			b2 = dB ^ dC ^ dD ^ dE ^ b0
			aB = ay<<(uint(p)%32)&x | (av<<(uint(n)%32)&q | (aw&r | int32(uint32(ax)>>(uint(n)%32))&d))
			aC = b2 + aB
			dF = *(*int32)(unsafe.Add(a, uint32(e+aC&d<<(uint(i)%32))))
			dG = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aC)>>(uint(j)%32))&b)))
			dH = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aC)>>(uint(k)%32))&b)))
			dI = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aC)>>(uint(l)%32))&b)))
			b3 = dF ^ dG ^ dH ^ dI ^ b1
			aD = ay<<(uint(n)%32)&x | (av&q | (int32(uint32(aw)>>(uint(n)%32))&r | int32(uint32(ax)>>(uint(p)%32))&d))
			aE = b3 + aD
			dJ = *(*int32)(unsafe.Add(a, uint32(e+aE&d<<(uint(i)%32))))
			dK = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aE)>>(uint(j)%32))&b)))
			dL = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aE)>>(uint(k)%32))&b)))
			dM = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aE)>>(uint(l)%32))&b)))
			b4 = dJ ^ dK ^ dL ^ dM ^ b2
			aF = ay&x | (int32(uint32(av)>>(uint(n)%32))&q | (int32(uint32(aw)>>(uint(p)%32))&r | int32(uint32(ax)>>(uint(P)%32))))
			aG = b4 + aF
			dN = *(*int32)(unsafe.Add(a, uint32(e+aG&d<<(uint(i)%32))))
			dO = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aG)>>(uint(j)%32))&b)))
			dP = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aG)>>(uint(k)%32))&b)))
			dQ = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aG)>>(uint(l)%32))&b)))
			b5 = dN ^ dO ^ dP ^ dQ ^ b3
			aH = b5 + an
			dR = *(*int32)(unsafe.Add(a, uint32(e+aH&d<<(uint(i)%32))))
			dS = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aH)>>(uint(j)%32))&b)))
			dT = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aH)>>(uint(k)%32))&b)))
			dU = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aH)>>(uint(l)%32))&b)))
			b6 = dR ^ dS ^ dT ^ dU ^ b4
			aI = b6 + ap
			dV = *(*int32)(unsafe.Add(a, uint32(e+aI&d<<(uint(i)%32))))
			dW = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aI)>>(uint(j)%32))&b)))
			dX = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aI)>>(uint(k)%32))&b)))
			dY = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aI)>>(uint(l)%32))&b)))
			b7 = dV ^ dW ^ dX ^ dY ^ b5
			aJ = b7 + ar
			dZ = *(*int32)(unsafe.Add(a, uint32(e+aJ&d<<(uint(i)%32))))
			d0 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aJ)>>(uint(j)%32))&b)))
			d1 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aJ)>>(uint(k)%32))&b)))
			d2 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aJ)>>(uint(l)%32))&b)))
			b8 = dZ ^ d0 ^ d1 ^ d2 ^ b6
			aK = b8 + at
			d3 = *(*int32)(unsafe.Add(a, uint32(e+aK&d<<(uint(i)%32))))
			d4 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aK)>>(uint(j)%32))&b)))
			d5 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aK)>>(uint(k)%32))&b)))
			d6 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aK)>>(uint(l)%32))&b)))
			b9 = d3 ^ d4 ^ d5 ^ d6 ^ b7
			aL = b9 + az
			d7 = *(*int32)(unsafe.Add(a, uint32(e+aL&d<<(uint(i)%32))))
			d8 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aL)>>(uint(j)%32))&b)))
			d9 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aL)>>(uint(k)%32))&b)))
			ea = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aL)>>(uint(l)%32))&b)))
			ca = d7 ^ d8 ^ d9 ^ ea ^ b8
			aM = ca + aB
			eb = *(*int32)(unsafe.Add(a, uint32(e+aM&d<<(uint(i)%32))))
			ec = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aM)>>(uint(j)%32))&b)))
			ed = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aM)>>(uint(k)%32))&b)))
			ee = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aM)>>(uint(l)%32))&b)))
			cb = eb ^ ec ^ ed ^ ee ^ b9
			aN = cb + aD
			ef = *(*int32)(unsafe.Add(a, uint32(e+aN&d<<(uint(i)%32))))
			eg = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aN)>>(uint(j)%32))&b)))
			eh = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aN)>>(uint(k)%32))&b)))
			ei = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aN)>>(uint(l)%32))&b)))
			cc = ef ^ eg ^ eh ^ ei ^ ca
			aO = cc + aF
			ej = *(*int32)(unsafe.Add(a, uint32(e+aO&d<<(uint(i)%32))))
			ek = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aO)>>(uint(j)%32))&b)))
			el = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aO)>>(uint(k)%32))&b)))
			em = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aO)>>(uint(l)%32))&b)))
			cd = ej ^ ek ^ el ^ em ^ cb
			aP = cd + an
			en = *(*int32)(unsafe.Add(a, uint32(e+aP&d<<(uint(i)%32))))
			eo = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aP)>>(uint(j)%32))&b)))
			ep = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aP)>>(uint(k)%32))&b)))
			eq = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aP)>>(uint(l)%32))&b)))
			ce = en ^ eo ^ ep ^ eq ^ cc
			aQ = ce + ap
			er = *(*int32)(unsafe.Add(a, uint32(e+aQ&d<<(uint(i)%32))))
			es = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aQ)>>(uint(j)%32))&b)))
			et = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aQ)>>(uint(k)%32))&b)))
			eu = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aQ)>>(uint(l)%32))&b)))
			cf = er ^ es ^ et ^ eu ^ cd
			aR = cf + ar
			ev = *(*int32)(unsafe.Add(a, uint32(e+aR&d<<(uint(i)%32))))
			ew = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aR)>>(uint(j)%32))&b)))
			ex = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aR)>>(uint(k)%32))&b)))
			ey = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aR)>>(uint(l)%32))&b)))
			cg = ev ^ ew ^ ex ^ ey ^ ce
			aS = cg + at
			ez = *(*int32)(unsafe.Add(a, uint32(e+aS&d<<(uint(i)%32))))
			eA = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aS)>>(uint(j)%32))&b)))
			eB = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aS)>>(uint(k)%32))&b)))
			eC = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aS)>>(uint(l)%32))&b)))
			ch = ez ^ eA ^ eB ^ eC ^ cf
			aT = ch + az
			eD = *(*int32)(unsafe.Add(a, uint32(e+aT&d<<(uint(i)%32))))
			eE = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aT)>>(uint(j)%32))&b)))
			eF = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aT)>>(uint(k)%32))&b)))
			eG = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aT)>>(uint(l)%32))&b)))
			ci = eD ^ eE ^ eF ^ eG ^ cg
			aU = ci + aB
			eH = *(*int32)(unsafe.Add(a, uint32(e+aU&d<<(uint(i)%32))))
			eI = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aU)>>(uint(j)%32))&b)))
			eJ = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aU)>>(uint(k)%32))&b)))
			eK = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aU)>>(uint(l)%32))&b)))
			cj = eH ^ eI ^ eJ ^ eK ^ ch
			aV = cj + aD
			eL = *(*int32)(unsafe.Add(a, uint32(e+aV&d<<(uint(i)%32))))
			eM = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aV)>>(uint(j)%32))&b)))
			eN = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aV)>>(uint(k)%32))&b)))
			eO = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aV)>>(uint(l)%32))&b)))
			ck = eL ^ eM ^ eN ^ eO ^ ci
			aW = ck + aF
			eP = *(*int32)(unsafe.Add(a, uint32(e+aW&d<<(uint(i)%32))))
			eQ = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aW)>>(uint(j)%32))&b)))
			eR = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aW)>>(uint(k)%32))&b)))
			eS = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aW)>>(uint(l)%32))&b)))
			cl = eP ^ eQ ^ eR ^ eS ^ cj
			aX = cl + aF
			eT = *(*int32)(unsafe.Add(a, uint32(e+aX&d<<(uint(i)%32))))
			eU = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aX)>>(uint(j)%32))&b)))
			eV = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aX)>>(uint(k)%32))&b)))
			eW = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aX)>>(uint(l)%32))&b)))
			cm = eT ^ eU ^ eV ^ eW ^ ck
			aY = cm + aD
			eX = *(*int32)(unsafe.Add(a, uint32(e+aY&d<<(uint(i)%32))))
			eY = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aY)>>(uint(j)%32))&b)))
			eZ = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aY)>>(uint(k)%32))&b)))
			e0 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aY)>>(uint(l)%32))&b)))
			cn = eX ^ eY ^ eZ ^ e0 ^ cl
			aZ = cn + aB
			e1 = *(*int32)(unsafe.Add(a, uint32(e+aZ&d<<(uint(i)%32))))
			e2 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aZ)>>(uint(j)%32))&b)))
			e3 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aZ)>>(uint(k)%32))&b)))
			e4 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aZ)>>(uint(l)%32))&b)))
			co = e1 ^ e2 ^ e3 ^ e4 ^ cm
			a0 = co + az
			e5 = *(*int32)(unsafe.Add(a, uint32(e+a0&d<<(uint(i)%32))))
			e6 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a0)>>(uint(j)%32))&b)))
			e7 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a0)>>(uint(k)%32))&b)))
			e8 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a0)>>(uint(l)%32))&b)))
			cp = e5 ^ e6 ^ e7 ^ e8 ^ cn
			a1 = cp + at
			e9 = *(*int32)(unsafe.Add(a, uint32(e+a1&d<<(uint(i)%32))))
			fa = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a1)>>(uint(j)%32))&b)))
			fb = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a1)>>(uint(k)%32))&b)))
			fc = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a1)>>(uint(l)%32))&b)))
			cq = e9 ^ fa ^ fb ^ fc ^ co
			a2 = cq + ar
			fd = *(*int32)(unsafe.Add(a, uint32(e+a2&d<<(uint(i)%32))))
			fe = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a2)>>(uint(j)%32))&b)))
			ff = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a2)>>(uint(k)%32))&b)))
			fg = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a2)>>(uint(l)%32))&b)))
			cr = fd ^ fe ^ ff ^ fg ^ cp
			a3 = cr + ap
			fh = *(*int32)(unsafe.Add(a, uint32(e+a3&d<<(uint(i)%32))))
			fi = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a3)>>(uint(j)%32))&b)))
			fj = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a3)>>(uint(k)%32))&b)))
			fk = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a3)>>(uint(l)%32))&b)))
			cs = fh ^ fi ^ fj ^ fk ^ cq
			a4 = cs + an
			fl = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a4)>>(uint(l)%32))&b)))
			fm = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a4)>>(uint(k)%32))&b)))
			fn = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a4)>>(uint(j)%32))&b)))
			fo = *(*int32)(unsafe.Add(a, uint32(e+a4&d<<(uint(i)%32))))
			ct = o + w
			*(*int32)(unsafe.Add(a, uint32(ct))) = cs
			*(*int32)(unsafe.Add(a, uint32(ct+bX))) = fl ^ (fm ^ (fo ^ fn)) ^ cr
			if w != P {
				cu = v ^ ad
				cv = u ^ ae
				if w != 8 {
					cy = G
					cz = N
					cA = O
					cB = cu
					cC = v
					cD = u
					cE = H
					cF = cv
				} else {
					cw = -16711936
					cx = 16711935
					cy = G ^ cx
					cz = N ^ 16776960
					cA = O ^ cx
					cB = cu ^ -16711681
					cC = v ^ cw
					cD = u ^ cw
					cE = H ^ -16776961
					cF = cv ^ 255
				}
				cG = cy
				cH = cz
				cI = cA
				cJ = cB
				cK = L ^ ai
				cL = K ^ ah
				cM = af
				cN = ag
				cO = cC
				cP = cF
				cQ = cD
				cR = cE
				cS = J ^ K
				cT = I ^ L
				cU = J
				cV = I
			} else {
				cG = u
				cH = G
				cI = v
				cJ = H
				cK = I
				cL = J
				cM = K
				cN = L
				cO = ad
				cP = N
				cQ = ae
				cR = O
				cS = af
				cT = ag
				cU = ah
				cV = ai
			}
			u = cG
			G = cH
			v = cI
			H = cJ
			I = cK
			J = cL
			K = cM
			L = cN
			ad = cO
			N = cP
			ae = cQ
			O = cR
			af = cS
			ag = cT
			w = w + 8
			ah = cU
			ai = cV
			bj = bj + 2
			continue
		}
		break
		break
	}
	s = *(*int32)(unsafe.Add(a, uint32(o)+28))
	c = 16
	a5 = int32(uint32(s) >> (uint(c) % 32))
	y = *(*int32)(unsafe.Add(a, uint32(o)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cW = int32(uint32(Q) >> (uint(c) % 32))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	bk = z << (uint(c) % 32)
	bl = cW | bk
	cX = y ^ (bl ^ bL)
	bm = int32(uint32(z) >> (uint(c) % 32))
	bn = (a5^(cX^bm^z^Q))<<(uint(c)%32) ^ bO
	bo = s ^ bM
	bp = bn ^ int32(uint32(bo)>>(uint(c)%32))
	A = 65535
	bq = y ^ bN
	br = int32(uint32(bq)>>(uint(c)%32)) ^ bF
	cY = bo << (uint(c) % 32)
	a6 = br ^ cY
	a7 = int32(uint32(a6) >> (uint(c) % 32))
	bs = br << (uint(c) % 32)
	t = -65536
	cZ = a6 & t
	c0 = a7 | bs ^ cZ
	a8 = int32(uint32(y) >> (uint(c) % 32))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a9 = bt << (uint(c) % 32)
	c1 = Q << (uint(c) % 32)
	bu = Q & A
	c2 = a9 ^ (c1 ^ (bu ^ (bK ^ z&A ^ bl ^ y)))
	ba = int32(uint32(bt) >> (uint(c) % 32))
	c3 = (a8^(c2^ba)^a5^s)<<(uint(c)%32) ^ bP
	R = y << (uint(c) % 32)
	B = c3 ^ int32(uint32(R^(a9^cX)^s)>>(uint(c)%32))
	bb = int32(uint32(c3) >> (uint(c) % 32))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bc = bv << (uint(c) % 32)
	bw = z & t
	bx = int32(uint32(bv) >> (uint(c) % 32))
	c4 = bc ^ (bw ^ (s&t ^ bI ^ bk ^ bm) ^ bu ^ bt ^ ba) ^ bx
	c5 = a5 ^ a8
	by = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bz = int32(uint32(by) >> (uint(c) % 32))
	c6 = (c4^(c5^bz))<<(uint(c)%32) ^ bR
	bd = int32(uint32(c6) >> (uint(c) % 32))
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bA = c7 << (uint(c) % 32)
	S = s << (uint(c) % 32)
	bB = by << (uint(c) % 32)
	c8 = int32(uint32(bA^(S^(R^(c4^bB))))>>(uint(c)%32)) ^ bS
	be = c8 << (uint(c) % 32)
	c9 = int32(uint32(c7) >> (uint(c) % 32))
	da = c9 ^ (bG ^ (bw | s&A) ^ a8 ^ bk ^ bu ^ c1 ^ ba ^ bc ^ by ^ bz ^ bA)
	db = (da^a5)<<(uint(c)%32) ^ bT
	dc = y ^ bH ^ z ^ cW ^ a9 ^ bv ^ bx
	T = db ^ int32(uint32(R^(dc^bB^bA)^S)>>(uint(c)%32))
	dd = bl ^ Q&t ^ bJ ^ bw ^ bm ^ a9 ^ ba
	de = (dd^(s^c5^bx))<<(uint(c)%32) ^ bQ
	C = de ^ int32(uint32(R^(bc^c2)^S)>>(uint(c)%32))
	bf = C << (uint(c) % 32)
	D = T << (uint(c) % 32)
	df = (dc ^ bz ^ c9 ^ a8) << (uint(c) % 32)
	dg = S ^ da
	bC = bq&t ^ bq<<(uint(c)%32) | int32(uint32(dg)>>(uint(c)%32)) ^ bU
	bg = df ^ (cY ^ (dg^bo)&t) ^ bC
	dh = bg & t
	U = int32(uint32(bg) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bp&A ^ c0 ^ B ^ bb ^ bd ^ be ^ T ^ bf ^ D ^ dh ^ U
	bD = bC & A
	V = B << (uint(c) % 32)
	W = c6 ^ int32(uint32(R^(dd^bc)^S^bB)>>(uint(c)%32))
	X = int32(uint32(bn) >> (uint(c) % 32))
	bh = bn & t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bD ^ (V ^ (W ^ (X ^ (bh ^ c0) ^ bb ^ B ^ bd) ^ be) ^ bf ^ D) ^ U
	E = bC << (uint(c) % 32)
	F = int32(uint32(db) >> (uint(c) % 32))
	Y = df ^ c8
	Z = int32(uint32(Y) >> (uint(c) % 32))
	aa = W << (uint(c) % 32)
	ab = int32(uint32(de) >> (uint(c) % 32))
	bi = bp << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E ^ (F ^ (Z ^ (aa ^ (ab ^ (bi ^ (X ^ (br&A | bs) ^ bh) ^ V) ^ C)) ^ T) ^ bD) ^ U
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bi | a7 ^ bp ^ bb ^ B ^ Y ^ ab ^ C ^ aa ^ Z ^ F ^ bf ^ D ^ E
	di = bs ^ cZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = X ^ (di | a7) ^ bh ^ Y ^ V ^ ab ^ aa ^ Z ^ F ^ E ^ bD ^ U
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a6 ^ a7 ^ X ^ bi ^ W ^ Y ^ V ^ ab ^ C ^ aa ^ Z ^ F ^ D ^ E ^ bg
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B ^ a6 ^ bb ^ W ^ bd ^ be ^ Y ^ C ^ Z ^ F ^ T ^ bf ^ D ^ E ^ bg
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bi ^ di | X ^ bh ^ B ^ bd ^ W ^ be ^ V ^ ab ^ C ^ aa ^ F ^ T ^ D ^ E ^ U ^ dh
	m.StepsLeft = ac
	return
}
func Fn8390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d6 = Fn4653(m, l1, l2, c+4, c+8, F, F, F)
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
	ej = Fn5011(m, l0, R, 1)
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
	en = Fn5011(m, l0, W, 0)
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
	es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bT)>>3)&28)+uint32(_consts[71])))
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
	eu = Fn5011(m, l0, ac, 0)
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
	hr = Fn5011(m, l0, bt, 0)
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
	d0 = Fn5011(m, l0, E, 0)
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
	Fn8391(m, l0, dX, l3)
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
	ed = Fn5011(m, l0, O, 0)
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
	ey = *(*int32)(unsafe.Add(a, _consts[39]))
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
	j = Fn1266(m, 0, i, s-d, c+16, c+8)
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
	eW = Fn5011(m, l0, am, 0)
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
	fB = Fn5011(m, l0, aG, 0)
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
	e6 = Fn5011(m, l0, as, 0)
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
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ct&au)+uint32(_consts[72]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+21)) = uint8(fa)
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cu)>>12))+uint32(_consts[72]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+18)) = uint8(fb)
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cs)>>14)&au)+uint32(_consts[72]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(fc)
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cu)>>8)&au)+uint32(_consts[72]))))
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
	ff = Fn5011(m, l0, ax, 0)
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
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(k&az)+uint32(_consts[72]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+21)) = uint8(fj)
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>12))+uint32(_consts[72]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+18)) = uint8(fk)
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>4)&az)+uint32(_consts[72]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+20)) = uint8(fl)
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>8)&az)+uint32(_consts[72]))))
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
	eB = Fn5011(m, l0, af, 0)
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
	eP = Fn5011(m, l0, aj, 0)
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
	eS = int32(*(*uint16)(unsafe.Add(a, _consts[73])))
	*(*uint16)(unsafe.Add(a, uint32(ch)+20)) = uint16(eS)
	eT = *(*int32)(unsafe.Add(a, _consts[74]))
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
	eI = Fn5011(m, l0, ah, 0)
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
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint8)(unsafe.Add(a, uint32(cb)+18)) = uint8(eL)
	eM = int32(*(*uint16)(unsafe.Add(a, _consts[76])))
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
	e1 = Fn5011(m, l0, ap, 0)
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
	hj = Fn5011(m, l0, bn, 0)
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
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(g&15)+uint32(_consts[72]))))
	*(*uint8)(unsafe.Add(a, uint32(bp)+21)) = uint8(hm)
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>4))+uint32(_consts[72]))))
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
	hd = Fn5011(m, l0, bj, 0)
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
	gZ = Fn5011(m, l0, be, 0)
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
	gL = Fn5011(m, l0, a9, 0)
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
	gx = Fn5011(m, l0, a4, 0)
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
	gi = Fn5011(m, l0, a0, 0)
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
	gc = Fn5011(m, l0, aX, 0)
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
	f6 = Fn5011(m, l0, aU, 0)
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
	f0 = Fn5011(m, l0, aR, 0)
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
	fU = Fn5011(m, l0, aO, 0)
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
	fO = Fn5011(m, l0, aL, 0)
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
	fv = Fn5011(m, l0, aE, 0)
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
	fo = Fn5011(m, l0, aC, 0)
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
	fr = int32(*(*uint16)(unsafe.Add(a, _consts[77])))
	*(*uint16)(unsafe.Add(a, uint32(cJ)+20)) = uint16(fr)
	fs = *(*int32)(unsafe.Add(a, _consts[78]))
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
	fI = Fn5011(m, l0, aI, 0)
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
	gp = Fn5011(m, l0, a2, 0)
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
	gs = int32(*(*uint16)(unsafe.Add(a, _consts[79])))
	*(*uint16)(unsafe.Add(a, uint32(du)+20)) = uint16(gs)
	gt = *(*int32)(unsafe.Add(a, _consts[80]))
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
	gD = Fn5011(m, l0, a7, 0)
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
	gG = int32(*(*uint16)(unsafe.Add(a, _consts[81])))
	*(*uint16)(unsafe.Add(a, uint32(dB)+20)) = uint16(gG)
	gH = *(*int32)(unsafe.Add(a, _consts[82]))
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
	gR = Fn5011(m, l0, bc, 0)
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
	gU = int32(*(*uint16)(unsafe.Add(a, _consts[83])))
	*(*uint16)(unsafe.Add(a, uint32(dI)+20)) = uint16(gU)
	gV = *(*int32)(unsafe.Add(a, _consts[84]))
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
	g5 = Fn5011(m, l0, bh, 0)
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
	g8 = int32(*(*uint16)(unsafe.Add(a, _consts[85])))
	*(*uint16)(unsafe.Add(a, uint32(dP)+20)) = uint16(g8)
	g9 = *(*int32)(unsafe.Add(a, _consts[86]))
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
func Fn8782(m *base.Module, l0 int32, l1 int32) {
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
	eo = *(*int32)(unsafe.Add(a, _consts[87]))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[88])))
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
	aV = 12617728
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
	aX = 12617728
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
	aZ = 12617728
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
	b9 = base.B2i32(aY == 10885064)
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
	cq = Fn689(m, at, cp)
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
	eP = Fn10596(m, av+16)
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
	Fn672(m, s, p, 0, q, r)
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
	w = 11556944
	b9 = 1
	ca = 10885064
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
	Fn671(m, 3, 5)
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
	eA = Fn10596(m, am+ce)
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
	cc = Fn689(m, al, cb)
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
	eE = Fn10596(m, ap+16)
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
	ci = Fn689(m, ao, ch)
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
	eI = Fn10596(m, as+16)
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
	cl = Fn689(m, ar, ck)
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
	Fn4504(m, c+36, cw, 131, cw)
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
	eV = Fn2795(m, a4)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, _consts[40]))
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
	cu = Fn689(m, au, ct)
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
	eR = Fn10596(m, L+16)
	a = m.M
	b = m.StepsLeft
	if eQ != eR {
		goto az
	}
	m.StepsLeft = b - 1
	eT = Fn1566(m, L, 2)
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
	Fn679(m, 4, 8447528, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto d
c:
	m.StepsLeft = b - 1
	aB = Fn4501(m, c+36, 8545324, 12)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		n = w
		goto e
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aB)))
	cT = 59
	m.StepsLeft = b - 1
	cU = Fn10588(m, fo+16, cT)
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
	cV = 8723264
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
	cY = 8421909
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
	fv = Fn10497(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fw = Fn10497(m, bj)
	a = m.M
	b = m.StepsLeft
	if fv == fw {
		goto C
	}
	aC = ac
	aD = ad
m:
	m.StepsLeft = b - 1
	fx = Fn10497(m, aD)
	a = m.M
	b = m.StepsLeft
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	m.StepsLeft = b - 1
	fz = Fn10497(m, fy)
	a = m.M
	b = m.StepsLeft
	if fx-fz != 0 {
		n = w
		goto e
	}
	c3 = 8718275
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
	Fn10345(m, 0, 2, 8517402, c+16)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	n = 11563444
e:
	m.StepsLeft = b - 1
	aE = Fn4501(m, c+36, 8528517, 25)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		aF = ca
		goto D
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aE)))
	c5 = fI + 16
	m.StepsLeft = b - 1
	fJ = Fn10596(m, c5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bn = Fn8655(m, c5, fJ)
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
	Fn10345(m, 0, 2, 8420553, c)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	aF = 10884968
D:
	bo = cg + 16
	if an == 0 {
		aJ = bo
		goto F
	}
	m.StepsLeft = b - 1
	af = Fn4988(m, bo, an)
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
	F = Fn4978(m, x&-8+24)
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
	fj = Fn4537(m, c+36, d, c+80)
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
	Fn4930(m, d)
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
	O = Fn4978(m, l&-8+24)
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
	Fn4930(m, d)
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
	e8 = Fn4537(m, c+36, d, c+80)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto M
a8:
	m.StepsLeft = b - 1
	E = Fn4978(m, e&-8+24)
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
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+uint32(_consts[12]))))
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
	ba = 8762000
	goto aN
aO:
	x = 0
	goto aP
aQ:
	base.MemoryCopy(m, cJ, ba, x)
	goto aR
aT:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+uint32(_consts[12]))))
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
	fq = Fn10603(m, bf, cV)
	a = m.M
	b = m.StepsLeft
	ab = fq + bf
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if fr == 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	fs = Fn10591(m, ab, cV)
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
	fA = Fn10603(m, bk, c3)
	a = m.M
	b = m.StepsLeft
	ae = fA + bk
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if fB == 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	fC = Fn10591(m, ae, c3)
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
	fF = Fn10596(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fG = Fn8655(m, y, fF)
	a = m.M
	b = m.StepsLeft
	bm = fG
	goto aI
F:
	dd = *(*int32)(unsafe.Add(a, _consts[89]))
	if dd == 11569280 {
		goto bl
	}
	de = dd
bm:
	df = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if df != 0 {
		goto bn
	}
	ah = 8761897
bo:
	if df != 0 {
		goto bp
	}
	g = 2
bq:
	m.StepsLeft = b - 1
	z = Fn8783(m, aq, de, n, b9, ah, g, g+26)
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
	dh = *(*int32)(unsafe.Add(a, _consts[89]))
	if dh == 11569280 {
		goto br
	}
	di = dh
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	br = 1
	dj = c + 32
	m.StepsLeft = b - 1
	ai = Fn8667(m, dg, a3, di, n, 63, br, dj)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	m.StepsLeft = b - 1
	aK = Fn8667(m, ai+16, f4, 10884968, aF, 63, 1, dj)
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
	Fn4930(m, ai)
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
	f9 = Fn5011(m, c+80, aM, aL)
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
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	A = aL
j:
	m.StepsLeft = b - 1
	gg = Fn4501(m, c+36, 8494704, 12)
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
	gt = Fn5011(m, c+80, bC, 0)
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
	gy = Fn5011(m, c+80, bG, 0)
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
	hv = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(bI)+32)) = hv
	hw = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(bI)+24)) = hw
	hx = *(*int64)(unsafe.Add(a, _consts[93]))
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
	gC = Fn5011(m, c+80, bM, 0)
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
	gG = int32(*(*uint16)(unsafe.Add(a, _consts[94])))
	*(*uint16)(unsafe.Add(a, uint32(dO)+24)) = uint16(gG)
	hy = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(dO)+16)) = hy
	m.StepsLeft = b - 1
	bN = Fn10596(m, aO)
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
	ak = Fn4983(m, j, 1, v, 24)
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
	ha = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	ec = Fn4501(m, ha, 8438355, 27)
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
	hd = Fn2150(m, ed)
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
	hf = Fn2799(m, aJ, z+ee, aK+16, J+ee, B)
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
	Fn4930(m, B)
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
	Fn4930(m, z)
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
	Fn4930(m, aK)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
R:
	m.StepsLeft = b - 1
	Fn4563(m, c+36)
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
	Fn4930(m, J)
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
	fS = *(*int32)(unsafe.Add(a, _consts[97]))
	fT = *(*int32)(unsafe.Add(a, _consts[98]))
	fU = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	m.StepsLeft = b - 1
	fV = Fn8751(m, aq+16, fR, fS, fT, fU, 0)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	de = fV
	goto bm
bn:
	ah = 8761975
	goto bo
bp:
	g = 1
	goto bq
br:
	fY = *(*int32)(unsafe.Add(a, _consts[97]))
	fZ = *(*int32)(unsafe.Add(a, _consts[98]))
	f0 = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	m.StepsLeft = b - 1
	f1 = Fn8751(m, dg, a3, fY, fZ, f0, 0)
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
	Fn10608(m, ai)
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
	gn = Fn5011(m, c+80, by, 0)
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
	gr = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	*(*uint8)(unsafe.Add(a, uint32(bz)+32)) = uint8(gr)
	ht = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(bz)+24)) = ht
	hu = *(*int64)(unsafe.Add(a, _consts[102]))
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
	gi = Fn5011(m, c+80, bu, 0)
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
	gH = Fn5011(m, c+80, bO, 0)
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
	g9 = *(*int32)(unsafe.Add(a, _consts[103]))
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
	gR = Fn5011(m, c+80, bU, 0)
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
	gU = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(aS)+39)) = gU
	hz = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(aS)+32)) = hz
	hA = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(aS)+24)) = hA
	hB = *(*int64)(unsafe.Add(a, _consts[107]))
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
	bY = 8420615
cu:
	m.StepsLeft = b - 1
	aT = Fn10596(m, bY)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bZ != 0 {
		goto cv
	}
	b1 = aT
cw:
	m.StepsLeft = b - 1
	gX = Fn5011(m, c+80, b1, 0)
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
	gM = Fn5011(m, c+80, bQ, 0)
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
	I = Fn4978(m, v&-8+24)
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
	Fn4930(m, aJ)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn10608(m, z)
	a = m.M
	b = m.StepsLeft
	goto r
b5:
	m.StepsLeft = b - 1
	Fn10608(m, aK)
	a = m.M
	b = m.StepsLeft
	goto R
}
func Fn9571(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bd, be, bf, bg, bh, bi, c, bj, v, bk, bl, bm, y, bn, bo, bp int32
	var bq, br, bs, bt, bu, d, bv, bw, bx, e, by, bz, bA, bB, bC, z int32
	var bD, f, bE, bF, bG, bH, bI, A, B, bJ, g, bK, bL, bM, bN, bO int32
	var C, D, E, bP, h, bQ, bR, bS, bT, bU, F, bV, i, bW, bX, bY int32
	var bZ, b0, G, H, b1, j, b2, b3, b4, b5, b6, I, b7, k, b8, b9 int32
	var ca, cb, cc, J, cd, l, ce, cf, cg, ch, ci, K, L, N, cj, n int32
	var ck, cl, cm, cn, co, O, P, cp, o, cq, cr, cs, ct, cu, Q, cv int32
	var p, cw, cx, cy, cz, cA, R, cB, q, cC, cD, cE, cF, cG, S, cH int32
	var r, cI, cJ, cK, cL, cM, T, U, cN, s, cO, cP, cQ, cR, cS, V int32
	var cT, t, cU, cV, cW, cX, cY, W, X, cZ, u, c0, c1, c2, c3, c4 int32
	var Y, c5, Z, c6, c7, aa, c8, ab, c9, da, db, dc, dd, w, de, df int32
	var dg, x, dh, di, dj, ac, dk, dl, ad, dm, ae, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, af, ag, dw, dx, ah, ai, dy, dz, aj, ak, dA, dB int32
	var al, am, dC, dD, an, ao, dE, dF, ap, aq, dG, dH, ar, as, dI, dJ int32
	var at, au, dK, dL, av, aw, dM, dN, ax, ay, dO, dP, az, aA, dQ, dR int32
	var aB, aC, dS, dT, aD, aE, dU, dV, aF, aG, dW, dX, aH, aI, dY, dZ int32
	var aJ, aK, d0, d1, aL, aM, d2, d3, aN, aO, d4, d5, aP, aQ, d6, d7 int32
	var aR, aS, d8, d9, aT, aU, ea, eb, aV, aW, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, en int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var eo, ep, eq, er, es, et, eu int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = be, bg, bz, bF, bL, bR, bX, b3, b9, cf, cl, cr, cx, cD, cJ, cP
	_, _, _, _ = cV, c1, c9, dn
	m.StepsLeft = b - 1
	Fn315(m, 11707168, l1, l0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = 12717432
	bf = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[109])) = bf
	*(*int32)(unsafe.Add(a, _consts[108])) = 5379
	bg = 12714012
	bh = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = 5380
	*(*int32)(unsafe.Add(a, _consts[111])) = bh
	bi = m.G0
	c = bi - 880
	m.G0 = c
	bj = *(*int32)(unsafe.Add(a, _consts[112]))
	v = c + 548
	base.MemoryFill(m, v, int32(0), int32(332))
	bk = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, 8485798, 13, 1)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+868)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+788)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = bl
	m.StepsLeft = b - 1
	bn = Fn760(m, v, bj, y)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = bn
	bp = *(*int32)(unsafe.Add(a, _consts[115]))
	bq = *(*int32)(unsafe.Add(a, _consts[116]))
	br = *(*int32)(unsafe.Add(a, _consts[117]))
	base.MemoryFill(m, v, int32(0), int32(332))
	bs = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	bt = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, 8476873, 4, 1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+868)) = 11693936
	*(*int32)(unsafe.Add(a, uint32(c)+788)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = bt
	m.StepsLeft = b - 1
	d = Fn760(m, v, br, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bp
	m.StepsLeft = b - 1
	Fn762(m, d, 2, c+144)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 8192
	bx = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	e = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, 8673015, 3, 1)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aX = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = aX
	m.StepsLeft = b - 1
	bz = Fn782(m, d, e, c+528, 1, 0, c+136)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bB&64 != 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	z = bC - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = 4096
	bD = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	f = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, 8614451, 2, 1)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aY = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = aY
	m.StepsLeft = b - 1
	bF = Fn782(m, d, f, c+504, 1, 0, c+128)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bH&64 != 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	A = bI - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
c:
	B = 4
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	g = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, 8642348, B, 1)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aZ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = aZ
	m.StepsLeft = b - 1
	bL = Fn782(m, d, g, c+480, 1, 0, c+120)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bN&64 != 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	C = bO - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
d:
	D = 4
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = D
	E = 1
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = E
	bP = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	h = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, 8631286, D, E)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	a0 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = a0
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = a0
	m.StepsLeft = b - 1
	bR = Fn782(m, d, h, c+456, 1, 0, c+112)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bT&64 != 0 {
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	F = bU - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 2
	bV = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	i = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, 8631247, 3, 1)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	a1 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = a1
	m.StepsLeft = b - 1
	bX = Fn782(m, d, i, c+432, 1, 0, c+104)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bZ&64 != 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	G = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn10608(m, i)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = 4
	H = 3
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = H
	b1 = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	j = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, 8631979, H, 1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	a2 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = a2
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = a2
	m.StepsLeft = b - 1
	b3 = Fn782(m, d, j, c+408, 1, 0, c+96)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if b5&64 != 0 {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	I = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn10608(m, j)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 61440
	b7 = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	k = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, 8646027, 10, 1)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	a3 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = a3
	m.StepsLeft = b - 1
	b9 = Fn782(m, d, k, c+384, 1, 0, c+88)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if cb&64 != 0 {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	J = cc - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn10608(m, k)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 0
	cd = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	l = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, 8632560, 3, 1)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	a4 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = a4
	m.StepsLeft = b - 1
	cf = Fn782(m, d, l, c+360, 1, 0, c+80)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ch&64 != 0 {
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	K = ci - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn10608(m, l)
	a = m.M
	b = m.StepsLeft
i:
	L = 4
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = L
	N = 1
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = N
	cj = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	n = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, 8626539, L, N)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	a5 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = a5
	m.StepsLeft = b - 1
	cl = Fn782(m, d, n, c+336, 1, 0, c+72)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cn&64 != 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	O = co - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10608(m, n)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 4
	P = 1
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = P
	cp = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	o = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, 8668993, 3, P)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	a6 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a6
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = a6
	m.StepsLeft = b - 1
	cr = Fn782(m, d, o, c+312, 1, 0, c - -64)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ct&64 != 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = cu - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10608(m, o)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 16
	cv = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	p = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, 8634993, 7, 1)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	a7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = a7
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = a7
	m.StepsLeft = b - 1
	cx = Fn782(m, d, p, c+288, 1, 0, c+56)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if cz&64 != 0 {
		goto l
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	R = cA - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn10608(m, p)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 17
	cB = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	q = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, 8667795, 14, 1)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a8 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a8
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = a8
	m.StepsLeft = b - 1
	cD = Fn782(m, d, q, c+264, 1, 0, c+48)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if cF&64 != 0 {
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	S = cG - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10608(m, q)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 18
	cH = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	r = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, 8673416, 14, 1)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	a9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a9
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = a9
	m.StepsLeft = b - 1
	cJ = Fn782(m, d, r, c+240, 1, 0, c+40)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if cL&64 != 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	T = cM - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10608(m, r)
	a = m.M
	b = m.StepsLeft
n:
	U = 4
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 2
	cN = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	s = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, 8677248, U, 1)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ba = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = ba
	m.StepsLeft = b - 1
	cP = Fn782(m, d, s, c+216, 1, 0, c+32)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if cR&64 != 0 {
		goto o
	}
	cS = *(*int32)(unsafe.Add(a, uint32(s)))
	V = cS - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	if V != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10608(m, s)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 3
	cT = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	t = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, 8667803, 6, 1)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bb = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = bb
	m.StepsLeft = b - 1
	cV = Fn782(m, d, t, c+192, 1, 0, c+24)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cX&64 != 0 {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(t)))
	W = cY - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = W
	if W != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn10608(m, t)
	a = m.M
	b = m.StepsLeft
p:
	X = 4
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = X
	cZ = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	u = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, 8673424, 6, 1)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bc = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = bc
	m.StepsLeft = b - 1
	c1 = Fn782(m, d, u, c+168, 1, 0, c+16)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if c3&64 != 0 {
		goto q
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	if Y != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn10608(m, u)
	a = m.M
	b = m.StepsLeft
q:
	m.StepsLeft = b - 1
	c5 = Fn4501(m, d+44, 8506144, 21)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, _consts[35]))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+328))
	aa = 0
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ab = 2
	m.StepsLeft = b - 1
	c9 = Fn249(m, Z+32, c7, aa, base.B2i32(c8 != ab), ab, aa)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = d
	db = *(*int32)(unsafe.Add(a, _consts[115]))
	dc = *(*int32)(unsafe.Add(a, _consts[116]))
	dd = *(*int32)(unsafe.Add(a, _consts[117]))
	w = c + 548
	base.MemoryFill(m, w, int32(0), int32(332))
	de = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	df = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, 8610552, 8, 1)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+868)) = 11697536
	*(*int32)(unsafe.Add(a, uint32(c)+788)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = df
	m.StepsLeft = b - 1
	x = Fn760(m, w, dd, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	m.StepsLeft = b - 1
	Fn762(m, x, 2, c)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dj = Fn4501(m, x+44, 8506144, 21)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, _consts[35]))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+328))
	ad = 0
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ae = 2
	m.StepsLeft = b - 1
	dn = Fn249(m, ac+32, dl, ad, base.B2i32(dm != ae), ae, ad)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = x
	dp = *(*int32)(unsafe.Add(a, _consts[120]))
	base.MemoryFill(m, w, int32(0), int32(332))
	dq = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	dr = m.T0[dq].(func(*base.Module, int32, int32, int32) int32)(m, 8482835, 12, 1)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+868)) = 11699648
	*(*int32)(unsafe.Add(a, uint32(c)+788)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = dr
	m.StepsLeft = b - 1
	dt = Fn760(m, w, dp, 0)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = dt
	m.G0 = c + 880
	*(*int32)(unsafe.Add(a, _consts[122])) = 0
	dv = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	af = Fn4501(m, dv, 8501748, 5)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[124])) = 0
	dx = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	ah = Fn4501(m, dx, 8431602, 17)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, _consts[125])) = 0
	dz = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	aj = Fn4501(m, dz, 8554995, 7)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, _consts[126])) = 0
	dB = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	al = Fn4501(m, dB, 8514497, 7)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[127])) = 0
	dD = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	an = Fn4501(m, dD, 8467813, 6)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, _consts[128])) = 0
	dF = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	ap = Fn4501(m, dF, 8467727, 7)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, _consts[129])) = 0
	dH = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	ar = Fn4501(m, dH, 8430052, 11)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, _consts[130])) = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	at = Fn4501(m, dJ, 8443449, 9)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[131])) = 0
	dL = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	av = Fn4501(m, dL, 8562123, 9)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, _consts[132])) = 0
	dN = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	ax = Fn4501(m, dN, 8532227, 8)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, _consts[133])) = 0
	dP = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	az = Fn4501(m, dP, 8470736, 9)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, _consts[134])) = 0
	dR = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	aB = Fn4501(m, dR, 8478233, 9)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[135])) = 0
	dT = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	aD = Fn4501(m, dT, 8551363, 9)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[136])) = 0
	dV = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	aF = Fn4501(m, dV, 8551199, 9)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, _consts[137])) = 0
	dX = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	aH = Fn4501(m, dX, 8551353, 9)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, _consts[138])) = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	aJ = Fn4501(m, dZ, 8544960, 8)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, _consts[139])) = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	aL = Fn4501(m, d1, 8557278, 11)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[140])) = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	aN = Fn4501(m, d3, 8559332, 11)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, _consts[141])) = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	aP = Fn4501(m, d5, 8557173, 13)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, _consts[142])) = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	aR = Fn4501(m, d7, 8427056, 5)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[143])) = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	aT = Fn4501(m, d9, 8427087, 4)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, _consts[144])) = 0
	eb = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	aV = Fn4501(m, eb, 8554971, 8)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto ah
	}
ai:
	ed = 0
	*(*uint8)(unsafe.Add(a, _consts[145])) = uint8(ed)
	ee = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[146])) = ee
	eo = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, _consts[147])) = eo
	ep = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, _consts[148])) = ep
	eq = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, _consts[149])) = eq
	er = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, _consts[150])) = er
	es = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, _consts[151])) = es
	et = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, _consts[152])) = et
	eu = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, _consts[153])) = eu
	ef = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[154])) = ef
	eg = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[155])) = eg
	eh = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[156])) = eh
	ei = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[157])) = ei
	ej = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[158])) = ej
	ek = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[159])) = ek
	el = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[160])) = el
	m.StepsLeft = b - 1
	em = Fn3149(m, 8476768, 11700384)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en == 0 {
		m.StepsLeft = b
		return em
	}
a:
	m.StepsLeft = b
	return 0
r:
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	dw = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, _consts[122])) = dw
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = 5255
	goto s
t:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	dy = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	*(*int32)(unsafe.Add(a, _consts[124])) = dy
	*(*int32)(unsafe.Add(a, uint32(ai)+56)) = 5256
	goto u
v:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	dA = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	*(*int32)(unsafe.Add(a, _consts[125])) = dA
	*(*int32)(unsafe.Add(a, uint32(ak)+56)) = 5257
	goto w
x:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	dC = *(*int32)(unsafe.Add(a, uint32(am)+56))
	*(*int32)(unsafe.Add(a, _consts[126])) = dC
	*(*int32)(unsafe.Add(a, uint32(am)+56)) = 5258
	goto y
z:
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	dE = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	*(*int32)(unsafe.Add(a, _consts[127])) = dE
	*(*int32)(unsafe.Add(a, uint32(ao)+56)) = 5259
	goto A
B:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	dG = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	*(*int32)(unsafe.Add(a, _consts[128])) = dG
	*(*int32)(unsafe.Add(a, uint32(aq)+56)) = 5260
	goto C
D:
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	dI = *(*int32)(unsafe.Add(a, uint32(as)+56))
	*(*int32)(unsafe.Add(a, _consts[129])) = dI
	*(*int32)(unsafe.Add(a, uint32(as)+56)) = 5261
	goto E
F:
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	dK = *(*int32)(unsafe.Add(a, uint32(au)+56))
	*(*int32)(unsafe.Add(a, _consts[130])) = dK
	*(*int32)(unsafe.Add(a, uint32(au)+56)) = 5262
	goto G
H:
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	dM = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	*(*int32)(unsafe.Add(a, _consts[131])) = dM
	*(*int32)(unsafe.Add(a, uint32(aw)+56)) = 5263
	goto I
J:
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	dO = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	*(*int32)(unsafe.Add(a, _consts[132])) = dO
	*(*int32)(unsafe.Add(a, uint32(ay)+56)) = 5264
	goto K
L:
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)+56))
	*(*int32)(unsafe.Add(a, _consts[133])) = dQ
	*(*int32)(unsafe.Add(a, uint32(aA)+56)) = 5265
	goto M
N:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	dS = *(*int32)(unsafe.Add(a, uint32(aC)+56))
	*(*int32)(unsafe.Add(a, _consts[134])) = dS
	*(*int32)(unsafe.Add(a, uint32(aC)+56)) = 5266
	goto O
P:
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	dU = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	*(*int32)(unsafe.Add(a, _consts[135])) = dU
	*(*int32)(unsafe.Add(a, uint32(aE)+56)) = 5267
	goto Q
R:
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	dW = *(*int32)(unsafe.Add(a, uint32(aG)+56))
	*(*int32)(unsafe.Add(a, _consts[136])) = dW
	*(*int32)(unsafe.Add(a, uint32(aG)+56)) = 5268
	goto S
T:
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	dY = *(*int32)(unsafe.Add(a, uint32(aI)+56))
	*(*int32)(unsafe.Add(a, _consts[137])) = dY
	*(*int32)(unsafe.Add(a, uint32(aI)+56)) = 5269
	goto U
V:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aK)+56))
	*(*int32)(unsafe.Add(a, _consts[138])) = d0
	*(*int32)(unsafe.Add(a, uint32(aK)+56)) = 5270
	goto W
X:
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	*(*int32)(unsafe.Add(a, _consts[139])) = d2
	*(*int32)(unsafe.Add(a, uint32(aM)+56)) = 5271
	goto Y
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+56))
	*(*int32)(unsafe.Add(a, _consts[140])) = d4
	*(*int32)(unsafe.Add(a, uint32(aO)+56)) = 5272
	goto aa
ab:
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aQ)+56))
	*(*int32)(unsafe.Add(a, _consts[141])) = d6
	*(*int32)(unsafe.Add(a, uint32(aQ)+56)) = 5273
	goto ac
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aS)+56))
	*(*int32)(unsafe.Add(a, _consts[142])) = d8
	*(*int32)(unsafe.Add(a, uint32(aS)+56)) = 5274
	goto ae
af:
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	ea = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	*(*int32)(unsafe.Add(a, _consts[143])) = ea
	*(*int32)(unsafe.Add(a, uint32(aU)+56)) = 5275
	goto ag
ah:
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	ec = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	*(*int32)(unsafe.Add(a, _consts[144])) = ec
	*(*int32)(unsafe.Add(a, uint32(aW)+56)) = 5276
	goto ai
}
func Fn10352(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, di, bm, c, bn, r, q, p, j, k, i, l, o, s, bo, dj int32
	var dk, dl, as, dm, dn, do, dp, dq, bp, dr, y, bq, br, bs, ds, dt int32
	var du, at, bt, bu, au, bv, dv, dw, dx, bw, bx, av, by, aw, bz, dy int32
	var ax, dz, dA, dB, ay, bA, bB, bC, az, aA, dC, bD, dD, z, bE, bF int32
	var bG, dE, dF, aB, bH, bI, aC, bJ, bK, dG, A, bL, bM, bN, dH, dI int32
	var dJ, aD, bO, bP, bQ, ad, dK, bR, dL, bS, dM, dN, bT, dO, bU, bV int32
	var aE, aF, dP, t, bW, bX, dQ, dR, dS, dT, dU, dV, dW, dX, bY, bZ int32
	var b0, aG, b1, aH, dY, b2, b3, dZ, b4, b5, aI, b6, aJ, b7, d0, aK int32
	var d1, d2, b8, b9, aL, ca, aM, cb, d3, aN, d4, aO, cc, cd, ce, Q int32
	var ae, d5, d6, d7, d8, d9, ea, aP, cf, cg, ch, af, B, ag, eb, ec int32
	var ed, ee, ef, eg, ci, aQ, cj, ck, cl, R, S, C, T, eh, ei, ej int32
	var ek, cm, el, D, cn, co, cp, em, en, eo, aR, cq, cr, cs, ah, ep int32
	var eq, er, es, et, ct, cu, aS, cv, aT, cw, eu, aU, ev, ew, cx, ex int32
	var ey, ez, eA, eB, aV, cy, cz, f, cA, E, F, G, H, v, I, ai int32
	var aj, eC, cB, eD, aW, eE, eF, cC, eG, eH, eI, aX, cD, cE, n, cF int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, cG, eJ, eK, eL, eM, ak, a6, eN int32
	var eO, cH, eP, eQ, cI, eR, cJ, w, U, cK, eS, cL, eT, al, eU, eV int32
	var eW, cM, eX, eY, eZ, cN, cO, cP, e0, e1, cQ, cR, cS, cT, cU, e2 int32
	var e3, e4, a7, cV, e5, e6, e7, a8, cW, cX, g, cY, V, W, am, X int32
	var J, Y, Z, an, e8, e9, cZ, fa, fb, fc, fd, a9, c0, c1, d, c2 int32
	var K, L, x, aa, N, O, P, ao, fe, c3, ff, fg, fh, c4, fi, fj int32
	var fk, c5, fl, fm, fn, ap, fo, fp, ab, fq, fr, c6, c7, fs, ft, fu int32
	var ac, fv, fw, fx, fy, c8, fz, fA, ba, bb, c9, fB, fC, fD, fE, fF int32
	var bc, da, db, h, dc, bd, be, bf, aq, bg, bh, bi, ar, dd, fG, fH int32
	var fI, fJ, fK, fL, fM, e, fN, de, df, bj, dg, bk, dh, fO, bl, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, f1, f2, f3 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dj, dt, dA, dE, dI, dM, d9, en, eA, eH, eP, eY, e6, fc, fo, fE
	_ = fL
	u = 0
	di = m.G0
	bm = di - 1632
	m.G0 = bm
	c = bm
	bn = -1
	r = u
	q = u
	p = u
	j = u
	k = u
	i = u
	l = u
	o = u
	s = u
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bn - 1 {
	case 0:
		h = c
		dc = r
		bd = q
		be = p
		bf = j
		aq = k
		bg = i
		bh = l
		bi = o
		ar = s
		goto d
	case 1:
		d = c
		c2 = r
		K = q
		L = p
		x = j
		aa = k
		N = i
		O = l
		P = o
		ao = s
		goto e
	case 2:
		g = c
		cY = r
		V = q
		W = p
		am = j
		X = k
		J = i
		Y = l
		Z = o
		an = s
		goto f
	case 3:
		n = c
		cF = r
		aY = q
		aZ = p
		a0 = j
		a1 = k
		a2 = i
		a3 = l
		a4 = o
		a5 = s
		goto g
	case 4:
		f = c
		cA = r
		E = q
		F = p
		G = j
		H = k
		v = l
		I = o
		ai = s
		goto h
	case 5:
		cl = r
		R = q
		S = p
		C = o
		T = s
		goto i
	case 6:
		ch = r
		af = q
		B = p
		ag = s
		goto j
	case 7:
		ce = r
		Q = q
		ae = s
		goto k
	case 8:
		bC = r
		az = q
		aA = s
		goto l
	default:
	}
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = bo
	*(*int32)(unsafe.Add(a, _consts[13])) = bo
	dj = 12716665
	dk = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	dl = dk | 1
	*(*uint8)(unsafe.Add(a, _consts[161])) = uint8(dl)
	as = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	dm = *(*int32)(unsafe.Add(a, _consts[44]))
	if dm != -1 {
		goto x
	}
y:
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	if dp == 1 {
		goto z
	}
A:
	dA = 12716144
	dB = *(*int32)(unsafe.Add(a, _consts[164]))
	ay = c + 1424
	*(*int32)(unsafe.Add(a, _consts[164])) = ay
	bA = c + 12
	bB = 0
	if 0|base.B2i32(bA == bB) == bB {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	fY = 0
	*(*uint8)(unsafe.Add(a, _consts[163])) = uint8(fY)
	m.G0 = h + 1632
	m.StepsLeft = b
	return
a:
	fN = int32(m.ExcTag)
	f3 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fN == 0 {
		goto D
	}
	m.ExcPending = 1
E:
	m.StepsLeft = b
	return
d:
	if dc == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[164])) = aq
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+1600)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+1604)) = bf
	*(*int32)(unsafe.Add(a, uint32(h)+1608)) = bg
	*(*int32)(unsafe.Add(a, uint32(h)+1612)) = bh
	*(*int32)(unsafe.Add(a, uint32(h)+1616)) = bi
	*(*int32)(unsafe.Add(a, uint32(h)+1620)) = be
	*(*int32)(unsafe.Add(a, uint32(h)+1624)) = bd
	fJ = ar & 1
	*(*uint8)(unsafe.Add(a, uint32(h)+1631)) = uint8(fJ)
	fK = *(*int32)(unsafe.Add(a, _consts[165]))
	m.StepsLeft = b - 1
	fL = Fn4996(m, fK)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		e = h
		goto a
	}
	goto C
e:
	if c2 == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, _consts[164])) = x
	fA = *(*int32)(unsafe.Add(a, _consts[166]))
	ba = fA
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1600)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+1608)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+1612)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+1616)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+1620)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+1624)) = K
	bb = ao & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1631)) = uint8(bb)
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	m.StepsLeft = b - 1
	Fn4930(m, ba)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		e = d
		goto a
	}
	if c9 != 0 {
		ba = c9
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+1600)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+1608)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+1612)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+1616)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+1620)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+1624)) = K
	*(*uint8)(unsafe.Add(a, uint32(d)+1631)) = uint8(bb)
	m.StepsLeft = b - 1
	Fn4563(m, 12715676)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+1600)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+1608)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+1612)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+1616)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+1620)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+1624)) = K
	*(*uint8)(unsafe.Add(a, uint32(d)+1631)) = uint8(bb)
	m.StepsLeft = b - 1
	Fn10353(m)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		e = d
		goto a
	}
	fE = 12716144
	fF = *(*int32)(unsafe.Add(a, _consts[164]))
	bc = d + 16
	*(*int32)(unsafe.Add(a, _consts[164])) = bc
	da = d + 12
	db = 0
	if 0|base.B2i32(da == db) == db {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if cY == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, _consts[164])) = J
	*(*int32)(unsafe.Add(a, uint32(g)+1600)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+1604)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+1608)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+1612)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+1616)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+1620)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+1624)) = V
	cZ = an & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1631)) = uint8(cZ)
	m.StepsLeft = b - 1
	Fn1357(m)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+1604)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+1600)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+1608)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+1612)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+1616)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+1620)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+1624)) = V
	*(*uint8)(unsafe.Add(a, uint32(g)+1631)) = uint8(cZ)
	m.StepsLeft = b - 1
	Fn1415(m)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		e = g
		goto a
	}
	fc = 12716144
	fd = *(*int32)(unsafe.Add(a, _consts[164]))
	a9 = g + 192
	*(*int32)(unsafe.Add(a, _consts[164])) = a9
	c0 = g + 12
	c1 = 0
	if 0|base.B2i32(c0 == c1) == c1 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if cF == 0 {
		goto O
	}
P:
	a8 = n + 368
	*(*int32)(unsafe.Add(a, _consts[164])) = a8
	cW = n + 12
	cX = 0
	if 0|base.B2i32(cW == cX) == cX {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if cA != 0 {
		goto m
	}
	aj = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == 6 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+1604)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+1600)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+1612)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+1620)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+1624)) = E
	eC = ai & 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1631)) = uint8(eC)
	cB = aj << 4
	m.StepsLeft = b - 1
	Fn4647(m, cB+12725952)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[167]))) = 0
	aj = aj + 1
	goto R
i:
	if cl == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[164])) = C
	ej = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	if ej == 1 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = R
	ew = T & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(ew)
	cx = *(*int32)(unsafe.Add(a, _consts[168]))
	if cx != 0 {
		goto W
	}
X:
	eA = 12716144
	eB = *(*int32)(unsafe.Add(a, _consts[164]))
	aV = c + 720
	*(*int32)(unsafe.Add(a, _consts[164])) = aV
	cy = c + 12
	cz = 0
	if 0|base.B2i32(cy == cz) == cz {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if ch == 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, _consts[164])) = B
	ed = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	if ed == 1 {
		goto ab
	}
	ci = B
ac:
	aQ = c + 896
	*(*int32)(unsafe.Add(a, _consts[164])) = aQ
	cj = c + 12
	ck = 0
	if 0|base.B2i32(cj == ck) == ck {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if ce == 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, _consts[164])) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = Q
	d7 = ae & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(d7)
	m.StepsLeft = b - 1
	Fn72(m, 12725924)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		e = c
		goto a
	}
	d9 = 12716144
	ea = *(*int32)(unsafe.Add(a, _consts[164]))
	aP = c + 1072
	*(*int32)(unsafe.Add(a, _consts[164])) = aP
	cf = c + 12
	cg = 0
	if 0|base.B2i32(cf == cg) == cg {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if bC == 0 {
		goto ah
	}
ai:
	aO = c + 1248
	*(*int32)(unsafe.Add(a, _consts[164])) = aO
	cc = c + 12
	cd = 0
	if 0|base.B2i32(cc == cd) == cd {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = q
	dn = as & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(dn)
	m.StepsLeft = b - 1
	Fn148(m)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		e = c
		goto a
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = q
	dq = as & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(dq)
	bp = 0
	dr = m.G0
	y = dr - 192
	m.G0 = y
	bq = bp
	br = bp
	bs = -1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bs != 1 {
		goto al
	}
	au = br
	bv = bq
am:
	if bv == 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, _consts[164])) = au
ap:
	m.G0 = y + 192
	goto A
al:
	ds = *(*int32)(unsafe.Add(a, _consts[30]))
	if ds == 0 {
		goto ap
	}
	dt = 12716144
	du = *(*int32)(unsafe.Add(a, _consts[164]))
	at = y + 16
	*(*int32)(unsafe.Add(a, _consts[164])) = at
	bt = y + 12
	bu = 0
	if 0|base.B2i32(bt == bu) == bu {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	au = du
	bv = 0
	goto am
aq:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(at))) = bt
	goto ar
an:
	dv = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	Fn4568(m, dv, 1143)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw == 0 {
		goto ao
	}
	dx = int32(m.ExcTag)
	fZ = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dx != 0 {
		m.ExcPending = 1
		e = c
		goto a
	}
	bw = int32(fZ)
	m.G0 = y
	bx = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = y + 12
	aw = 0
	bz = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if base.B2i32(bz == aw)|base.B2i32(by == aw) == aw {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if ax == 0 {
		goto au
	}
	bq = bx
	br = au
	bs = ax
	goto ak
as:
	dy = *(*int32)(unsafe.Add(a, uint32(av)))
	if dy == by {
		goto av
	}
	ax = 0
aw:
	goto at
av:
	ax = bz
	goto aw
au:
	m.StepsLeft = b - 1
	Fn10404(m, av, bx)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		e = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bC = 0
	az = dB
	aA = as
	goto l
B:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(ay))) = bA
	goto ax
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = az
	dC = aA & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(dC)
	bD = 0
	dD = m.G0
	z = dD - 192
	m.G0 = z
	bE = bD
	bF = bD
	bG = -1
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bG != 1 {
		goto az
	}
	aC = bF
	bJ = bE
aA:
	if bJ == 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, _consts[164])) = aC
	m.G0 = z + 192
	goto ai
az:
	dE = 12716144
	dF = *(*int32)(unsafe.Add(a, _consts[164]))
	aB = z + 16
	*(*int32)(unsafe.Add(a, _consts[164])) = aB
	bH = z + 12
	bI = 0
	if 0|base.B2i32(bH == bI) == bI {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	aC = dF
	bJ = 0
	goto aA
aD:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bH
	goto aE
aB:
	bK = 0
	dG = m.G0
	A = dG - 192
	m.G0 = A
	bL = bK
	bM = -1
	bN = bK
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM != 1 {
		goto aG
	}
	bQ = bL
	ad = bN
aH:
	if bQ == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = ad
	bY = *(*int32)(unsafe.Add(a, _consts[169]))
	if bY == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[170]))
	if uint32(bZ) < 2 {
		goto b
	}
	b0 = 4
	aG = bY + b0
	b1 = bZ<<2 - b0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH&1 == 0 {
		goto aK
	}
aL:
	b2 = 4
	b3 = b1 - b2
	if b3 != 0 {
		aG = aG + b2
		b1 = b3
		goto aJ
	}
b:
	*(*int32)(unsafe.Add(a, _consts[164])) = ad
	m.G0 = A + 192
	goto aC
n:
	d2 = int32(m.ExcTag)
	f1 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if d2 == 0 {
		goto aM
	}
	m.ExcPending = 1
	e = c
	goto a
aG:
	dH = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if dH == 1 {
		goto aN
	}
aO:
	dI = 12716144
	dJ = *(*int32)(unsafe.Add(a, _consts[164]))
	aD = A + 16
	*(*int32)(unsafe.Add(a, _consts[164])) = aD
	bO = A + 12
	bP = 0
	if 0|base.B2i32(bO == bP) == bP {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, _consts[172])) = 1726
	goto aO
aQ:
	bQ = 0
	ad = dJ
	goto aH
aP:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bO
	goto aQ
o:
	dZ = int32(m.ExcTag)
	f0 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dZ == 0 {
		goto aR
	}
	m.ExcPending = 1
	goto n
aI:
	dK = *(*int32)(unsafe.Add(a, _consts[173]))
	bR = dK
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn4570(m, 12716056, 1727)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, _consts[173]))
	if bR != bS {
		bR = bS
		goto aS
	}
	dM = 12716665
	dN = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	bT = 2
	dO = dN | bT
	*(*uint8)(unsafe.Add(a, _consts[161])) = uint8(dO)
	bU = *(*int32)(unsafe.Add(a, _consts[170]))
	if uint32(bU) < uint32(bT) {
		goto p
	}
	bV = bU
	aE = 4
	aF = 1
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bV) <= uint32(aF) {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, _consts[169]))
	t = *(*int32)(unsafe.Add(a, uint32(dP+aE)))
	if t&1 != 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bW&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bW | 256
	bX = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if dQ == 2720 {
		goto aU
	}
aV:
	dT = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = dT + 1
	dU = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	m.StepsLeft = b - 1
	m.T0[dU].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto o
	}
	dW = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = dW - 1
c:
	dX = *(*int32)(unsafe.Add(a, _consts[170]))
	bV = dX
	aE = aE + 4
	aF = aF + 1
	goto aT
p:
	goto b
aU:
	dR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+192))
	if dS == 0 {
		goto c
	}
	goto aV
aK:
	dY = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = dY | 256
	goto aL
aR:
	b4 = int32(f0)
	m.G0 = A
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = A + 12
	aJ = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if base.B2i32(b7 == aJ)|base.B2i32(b6 == aJ) == aJ {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	if aK == 0 {
		goto aY
	}
	bL = b5
	bM = aK
	bN = ad
	goto aF
aW:
	d0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if d0 == b6 {
		goto aZ
	}
	aK = 0
a0:
	goto aX
aZ:
	aK = b7
	goto a0
aY:
	m.StepsLeft = b - 1
	Fn10404(m, aI, b5)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	b8 = int32(f1)
	m.G0 = z
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = z + 12
	aM = 0
	cb = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if base.B2i32(cb == aM)|base.B2i32(ca == aM) == aM {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	if aN == 0 {
		goto a3
	}
	bE = b9
	bF = aC
	bG = aN
	goto ay
a1:
	d3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if d3 == ca {
		goto a4
	}
	aN = 0
a5:
	goto a2
a4:
	aN = cb
	goto a5
a3:
	m.StepsLeft = b - 1
	Fn10404(m, aL, b9)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		e = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	ce = 0
	Q = az
	ae = aA
	goto k
aj:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(aO))) = cc
	goto a6
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = Q
	d5 = ae & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(d5)
	m.StepsLeft = b - 1
	Fn1314(m)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		e = c
		goto a
	}
	goto af
a7:
	ch = 0
	af = Q
	B = ea
	ag = ae
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(aP))) = cf
	goto a7
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = af
	eb = ag & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(eb)
	ec = 0
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(ec)
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = af
	ee = ag & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(ee)
	m.StepsLeft = b - 1
	Fn759(m)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		e = c
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, _consts[164]))
	ci = eg
	goto ac
a8:
	cl = 0
	R = af
	S = B
	C = ci
	T = ag
	goto i
ad:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cj
	goto a8
S:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = R
	eh = T & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(eh)
	m.StepsLeft = b - 1
	Fn1302(m)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		e = c
		goto a
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = R
	ek = T & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(ek)
	cm = 0
	el = m.G0
	D = el - 192
	m.G0 = D
	cn = cm
	co = cm
	cp = -1
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cp != 1 {
		goto ba
	}
	cs = cn
	ah = co
bb:
	if cs == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = ah
bd:
	er = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	Fn4975(m, er)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = ah
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
be:
	m.G0 = D + 192
	goto V
ba:
	em = *(*int32)(unsafe.Add(a, _consts[30]))
	if em == 0 {
		goto be
	}
	en = 12716144
	eo = *(*int32)(unsafe.Add(a, _consts[164]))
	aR = D + 16
	*(*int32)(unsafe.Add(a, _consts[164])) = aR
	cq = D + 12
	cr = 0
	if 0|base.B2i32(cq == cr) == cr {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cs = 0
	ah = eo
	goto bb
bf:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cq
	goto bg
q:
	et = int32(m.ExcTag)
	f2 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if et == 0 {
		goto bh
	}
	m.ExcPending = 1
	e = c
	goto a
bc:
	ep = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	Fn4563(m, ep)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto q
	}
	goto bd
bh:
	ct = int32(f2)
	m.G0 = D
	cu = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = D + 12
	aT = 0
	cw = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if base.B2i32(cw == aT)|base.B2i32(cv == aT) == aT {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	if aU == 0 {
		goto bk
	}
	cn = cu
	co = ah
	cp = aU
	goto a9
bi:
	eu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if eu == cv {
		goto bl
	}
	aU = 0
bm:
	goto bj
bl:
	aU = cw
	goto bm
bk:
	m.StepsLeft = b - 1
	Fn10404(m, aS, cu)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		e = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn4563(m, cx)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		e = c
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, _consts[168]))
	m.StepsLeft = b - 1
	Fn4975(m, ey)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = 0
	goto X
bn:
	f = c
	cA = 0
	E = R
	F = S
	G = j
	H = k
	v = eB
	I = C
	ai = T
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(aV))) = cy
	goto bn
m:
	*(*int32)(unsafe.Add(a, _consts[164])) = v
	*(*int32)(unsafe.Add(a, uint32(f)+1600)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+1604)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+1612)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+1620)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+1624)) = E
	aW = ai & 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1631)) = uint8(aW)
	m.StepsLeft = b - 1
	Fn4456(m)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+1604)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+1600)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+1612)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+1620)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+1624)) = E
	*(*uint8)(unsafe.Add(a, uint32(f)+1631)) = uint8(aW)
	m.StepsLeft = b - 1
	Fn10353(m)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		e = f
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, _consts[174]))
	if cC != 0 {
		goto bo
	}
bp:
	*(*int64)(unsafe.Add(a, _consts[175])) = -4294967296
	eH = 12716144
	eI = *(*int32)(unsafe.Add(a, _consts[164]))
	aX = f + 544
	*(*int32)(unsafe.Add(a, _consts[164])) = aX
	cD = f + 12
	cE = 0
	if 0|base.B2i32(cD == cE) == cE {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(f)+1604)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+1600)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+1612)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+1620)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+1624)) = E
	*(*uint8)(unsafe.Add(a, uint32(f)+1631)) = uint8(aW)
	m.StepsLeft = b - 1
	Fn4930(m, cC)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[174])) = 0
	goto bp
br:
	n = f
	cF = 0
	aY = E
	aZ = F
	a0 = G
	a1 = H
	a2 = eI
	a3 = v
	a4 = I
	a5 = ai
	goto g
bq:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = cD
	goto br
O:
	*(*int32)(unsafe.Add(a, uint32(n)+1604)) = a0
	*(*int32)(unsafe.Add(a, uint32(n)+1600)) = a1
	*(*int32)(unsafe.Add(a, uint32(n)+1608)) = a2
	*(*int32)(unsafe.Add(a, uint32(n)+1612)) = a3
	*(*int32)(unsafe.Add(a, uint32(n)+1616)) = a4
	*(*int32)(unsafe.Add(a, uint32(n)+1620)) = aZ
	*(*int32)(unsafe.Add(a, uint32(n)+1624)) = aY
	cG = 1
	eJ = a5 & cG
	*(*uint8)(unsafe.Add(a, uint32(n)+1631)) = uint8(eJ)
	eK = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if eK == cG {
		goto bs
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[177]))
	a7 = e4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cV == 0 {
		goto r
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(cV)+68))
	m.StepsLeft = b - 1
	e6 = m.T0[e5].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		e = n
		goto a
	}
	a7 = a7 + 4
	goto bt
r:
	goto P
s:
	*(*int32)(unsafe.Add(a, _consts[178])) = U
	goto r
bs:
	eL = *(*int32)(unsafe.Add(a, _consts[178]))
	eM = *(*int32)(unsafe.Add(a, _consts[179]))
	ak = eM
	a6 = eL * 24
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 != 0 {
		goto bv
	}
	eR = *(*int32)(unsafe.Add(a, _consts[179]))
	cJ = *(*int32)(unsafe.Add(a, _consts[178]))
	w = eR + cJ*24
	U = cJ
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		goto s
	}
	cK = w - 24
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(w-16))))
	if eS == 0 {
		goto t
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+76)))
	if eT != 2 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(w-4)))
	m.StepsLeft = b - 1
	Fn757(m, cL)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		e = n
		goto a
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if eV&64 != 0 {
		goto u
	}
	eW = *(*int32)(unsafe.Add(a, uint32(al)))
	cM = eW - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = cM
	if cM != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4930(m, al)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		e = n
		goto a
	}
u:
	eY = 12622704
	eZ = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = eZ - 1
	cN = 24
	cO = U*cN - cN
	cP = *(*int32)(unsafe.Add(a, _consts[179]))
	e0 = *(*int32)(unsafe.Add(a, _consts[181]))
	e1 = *(*int32)(unsafe.Add(a, uint32(w-8)))
	cQ = cP + (e0|e1)<<2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if cO != cR {
		goto bx
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(w-12)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = e3
t:
	w = cK
	U = U - 1
	goto bw
bv:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ak+8))))
	if eN == 0 {
		goto v
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ak)))
	cH = *(*int32)(unsafe.Add(a, uint32(eO)+68))
	if cH == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	eP = m.T0[cH].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		e = n
		goto a
	}
v:
	cI = 24
	ak = ak + cI
	a6 = a6 - cI
	goto bu
bx:
	cS = cR
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = cS + cP
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	if cU != cO {
		cS = cU
		goto by
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(w-12)))
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = e2
	goto t
bz:
	g = n
	cY = 0
	V = aY
	W = aZ
	am = a0
	X = a1
	J = a2
	Y = a3
	Z = a4
	an = a5
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(a8))) = cW
	goto bz
L:
	*(*int32)(unsafe.Add(a, uint32(g)+1604)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+1600)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+1608)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+1612)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+1616)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+1620)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+1624)) = V
	e8 = an & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1631)) = uint8(e8)
	m.StepsLeft = b - 1
	Fn1356(m)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		e = g
		goto a
	}
	goto M
bA:
	d = g
	c2 = 0
	K = V
	L = W
	x = fd
	aa = X
	N = J
	O = Y
	P = Z
	ao = an
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(a9))) = c0
	goto bA
H:
	*(*int32)(unsafe.Add(a, uint32(d)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+1600)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+1608)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+1612)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+1616)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+1620)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+1624)) = K
	fe = ao & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1631)) = uint8(fe)
	*(*int32)(unsafe.Add(a, _consts[182])) = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[183]))
	if c3 != 0 {
		goto bB
	}
bC:
	c4 = *(*int32)(unsafe.Add(a, _consts[184]))
	if c4 != 0 {
		goto bD
	}
bE:
	c5 = *(*int32)(unsafe.Add(a, _consts[185]))
	if c5 != 0 {
		goto bF
	}
bG:
	*(*int64)(unsafe.Add(a, _consts[186])) = 0
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, _consts[187]))
	if ap != 0 {
		goto bI
	}
	fu = *(*int32)(unsafe.Add(a, _consts[188]))
	ac = fu
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = 0
	*(*int64)(unsafe.Add(a, _consts[188])) = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[190]))
	if c8 != 0 {
		goto bL
	}
bM:
	goto I
bB:
	m.StepsLeft = b - 1
	Fn4563(m, c3)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		e = d
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, _consts[183]))
	m.StepsLeft = b - 1
	Fn4930(m, fg)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = 0
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn4563(m, c4)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		e = d
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, _consts[184]))
	m.StepsLeft = b - 1
	Fn4930(m, fj)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[184])) = 0
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn4563(m, c5)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		e = d
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, _consts[185]))
	m.StepsLeft = b - 1
	Fn4930(m, fm)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[185])) = 0
	goto bG
bI:
	fo = 12712332
	fp = *(*int32)(unsafe.Add(a, _consts[189]))
	ab = fp - 1
	*(*int32)(unsafe.Add(a, _consts[189])) = ab
	fq = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(fq) < uint32(ab) {
		goto bN
	}
	c6 = 0
bO:
	c7 = c6
bP:
	*(*int32)(unsafe.Add(a, _consts[187])) = c7
	fs = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	Fn3048(m, fs)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ap))) = 0
	goto bH
bN:
	if !(uint32(ab) <= 8) {
		fr = *(*int32)(unsafe.Add(a, _consts[190]))
		c6 = fr + ab*12 - 108
		goto bO
	}
	c7 = ab*12 + 12712340
	goto bP
bK:
	fv = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = b - 1
	Fn3048(m, fw)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, ac)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		e = d
		goto a
	}
	ac = fv
	goto bJ
bL:
	m.StepsLeft = b - 1
	Fn4930(m, c8)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		e = d
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[190])) = 0
	goto bM
bQ:
	h = d
	dc = 0
	bd = K
	be = L
	bf = x
	aq = fF
	bg = N
	bh = O
	bi = P
	ar = ao
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = da
	goto bQ
F:
	*(*int32)(unsafe.Add(a, uint32(h)+1600)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+1604)) = bf
	*(*int32)(unsafe.Add(a, uint32(h)+1608)) = bg
	*(*int32)(unsafe.Add(a, uint32(h)+1612)) = bh
	*(*int32)(unsafe.Add(a, uint32(h)+1616)) = bi
	*(*int32)(unsafe.Add(a, uint32(h)+1620)) = be
	*(*int32)(unsafe.Add(a, uint32(h)+1624)) = bd
	dd = 1
	fG = ar & dd
	*(*uint8)(unsafe.Add(a, uint32(h)+1631)) = uint8(fG)
	fH = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	m.StepsLeft = b - 1
	Fn4999(m, (fH|(ar^-1))&dd, 0)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		e = h
		goto a
	}
	goto G
D:
	de = int32(f3)
	m.G0 = e
	df = *(*int32)(unsafe.Add(a, uint32(de+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = e + 12
	bk = 0
	dh = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if base.B2i32(dh == bk)|base.B2i32(dg == bk) == bk {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	if bl != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	Fn10404(m, bj, df)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	fO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if fO == dg {
		goto bU
	}
	bl = 0
bV:
	goto bS
bU:
	bl = dh
	goto bV
bT:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1631)))
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+1624))
	fR = *(*int32)(unsafe.Add(a, uint32(e)+1620))
	fS = *(*int32)(unsafe.Add(a, uint32(e)+1616))
	fT = *(*int32)(unsafe.Add(a, uint32(e)+1612))
	fU = *(*int32)(unsafe.Add(a, uint32(e)+1608))
	fV = *(*int32)(unsafe.Add(a, uint32(e)+1604))
	fW = *(*int32)(unsafe.Add(a, uint32(e)+1600))
	c = e
	bn = bl
	r = df
	q = fQ
	p = fR
	j = fV
	k = fW
	i = fU
	l = fT
	o = fS
	s = fP
	goto w
}
func Fn10509(m *base.Module, l0 float64, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var bj, ex, h, bk, n, bl, aq, bm, g, Q, ey, c, bn, bo, bp, x int32
	var s, k, y, bq, ar, br, bs, R, as, S, bt, ez, eA, T, at, bu int32
	var eB, e, au, bv, z, av, bw, U, V, bx, by, bz, aw, ax, bA, bB int32
	var bC, bD, d, bE, bF, W, X, bG, bH, Y, bI, bJ, bK, bL, bM, bN int32
	var A, B, ay, eC, bO, bP, bQ, bR, eD, az, Z, aA, bS, aa, C, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, aB, b1, aC, b2, b3, b4, b5, b6, ab int32
	var b7, b8, eE, aD, b9, ca, cb, cc, cd, D, t, E, ce, cf, cg, u int32
	var ch, ci, cj, eF, aE, eG, eH, eI, aF, ck, cl, cm, cn, aG, co, cp int32
	var eJ, cq, cr, cs, aH, ct, cu, cv, cw, eK, aI, cx, aJ, eL, aK, aL int32
	var cy, ac, eM, cz, ad, ae, cA, cB, cC, aM, aN, cD, l, cE, cF, cG int32
	var cH, F, cI, cJ, aO, cK, f, i, cL, cM, cN, cO, G, eN, af, ag int32
	var ah, cP, eO, cQ, eP, cR, ai, aj, aP, ak, cS, cT, cU, aQ, p, cV int32
	var al, aR, cW, am, cX, cY, cZ, c0, aS, c1, c2, c3, c4, c5, aT, v int32
	var c6, c7, c8, c9, w, aU, da, db, aV, dc, dd, de, j int32
	var q int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du float64
	var dv, dw, dx, dy, dz, dA, dB, dC, r, an, dD, aW, dE, H, dF, aX float64
	var dG, aY, dH, dI, aZ, a0, a1, dJ, dK, dL, dM, dN, dO, eQ, dP, dQ float64
	var dR, dS, dT, eR, eS, eT, eU, a2, dU, eV, eW, a3, a4, a5, dV, dW float64
	var dX, eX, dY, dZ, eY, a6, a7, d0, eZ, I, d1, d2, J, d3, d4, K float64
	var d5, a8, d6, d7, L, o, d8, d9, e0, e1, e2, e3, a9, ea, e4, e5 float64
	var ba, eb, ec, N, ao, bb, ed, ee, O, bc, ef, bd, eg, eh, ei, e6 float64
	var e7, e8, e9, fa, fb, fc, fd, be, ej, ek, fe, ff, el, bf, em, fg float64
	var en, bg, eo, fh, fi, fj, fk, ep, P, eq, fl, bh, er, fm, fn, fo float64
	var fp, bi, es, et, fq, eu, ap, ev, ew, fr, fs float64
	bj = 0
	ex = m.G0
	h = ex - 48
	m.G0 = h
	q = base.I64_reinterpret_f64(l0)
	bk = base.I32_wrap_i64(int64(uint64(q) >> 32))
	n = bk & 2147483647
	if uint32(n) <= 1074752122 {
		goto t
	}
	if uint32(n) <= 1075594811 {
		goto u
	}
	if 1094263290 < uint32(n) {
		goto v
	}
g:
	r = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	an = base.F64_add(l0, base.F64_mul(r, float64(-1.5707963267341256)))
	dD = base.F64_mul(r, float64(6.077100506506192e-11))
	aW = base.F64_sub(an, dD)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aW
	bl = int32(uint32(n) >> 20)
	if bl-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aW))>>52))&2047 < 17 {
		aZ = aW
		a0 = an
		a1 = dD
		goto i
	}
	dE = base.F64_mul(r, float64(6.077100506303966e-11))
	H = base.F64_sub(an, dE)
	dF = base.F64_sub(base.F64_mul(r, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(an, H), dE))
	aX = base.F64_sub(H, dF)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aX
	if bl-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aX))>>52))&2047 < 50 {
		goto w
	}
	dG = base.F64_mul(r, float64(2.0222662487111665e-21))
	aY = base.F64_sub(H, dG)
	dH = base.F64_sub(base.F64_mul(r, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(H, aY), dG))
	dI = base.F64_sub(aY, dH)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dI
	aZ = dI
	a0 = aY
	a1 = dH
i:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(a0, aZ), a1)
	j = base.I32_trunc_sat_f64_s(r)
a:
	m.G0 = h + 48
	m.StepsLeft = b
	return j
v:
	if 2146435072 <= uint32(n) {
		goto x
	}
	dK = base.F64_reinterpret_i64(q&4503599627370495 | 4710765210229538816)
	dL = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dK))
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = dL
	dM = float64(1.6777216e+07)
	dN = base.F64_mul(base.F64_sub(dK, dL), dM)
	dO = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dN))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dO
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_mul(base.F64_sub(dN, dO), dM)
	aq = h + 32
	bm = 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = bm - 1
	eQ = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.F64_eq(eQ, float64(0)) != 0 {
		aq = aq - 8
		bm = g
		goto y
	}
	Q = h + 16
	ey = m.G0
	c = ey - 560
	m.G0 = c
	bn = int32(uint32(n)>>20) - 1046
	bo = base.I32_div_s(bn-3, int32(24))
	bp = 0
	if bp < bo {
		goto z
	}
	x = bp
A:
	s = x*-24 + bn
	k = *(*int32)(unsafe.Add(a, _consts[191]))
	y = g - 1
	bq = k + y
	if bq < 0 {
		goto j
	}
	ar = x - y
	if bq != 0 {
		goto B
	}
	at = ar
	bu = bj
C:
	if at < 0 {
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[192])))
	dR = base.F64_convert_i32_s(eB)
E:
	*(*float64)(unsafe.Add(a, uint32(c+320+bu<<3))) = dR
j:
	e = s - 24
	au = 0
	if au < k {
		goto F
	}
	bv = au
G:
	z = au
	av = g<<3 + c + 304
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g <= 0 {
		goto I
	}
	bw = 0
	dS = float64(0)
	if y != 0 {
		goto J
	}
	dU = dS
	ax = bw
K:
	bA = 3
	eV = *(*float64)(unsafe.Add(a, uint32(Q+ax<<(uint(bA)%32))))
	eW = *(*float64)(unsafe.Add(a, uint32(c+320+(z+y-ax)<<(uint(bA)%32))))
	a3 = base.F64_add(base.F64_mul(eV, eW), dU)
k:
	*(*float64)(unsafe.Add(a, uint32(c+z<<3))) = a3
	if z != bv {
		z = z + 1
		av = av + 8
		goto H
	}
	bB = 48 - s
	bC = c + 476
	bD = 2
	d = k
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = d << 3
	a4 = *(*float64)(unsafe.Add(a, uint32(c+bE)))
	if d <= 0 {
		I = a4
		goto l
	}
	bF = 0
	if d == 1 {
		goto M
	}
	a5 = a4
	W = bE + (c - 16)
	X = c + 480
	bG = bF
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = float64(5.960464477539063e-08)
	dW = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a5, dV)))
	dX = float64(-1.6777216e+07)
	*(*int32)(unsafe.Add(a, uint32(X))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dW, dX), a5))
	bH = 8
	eX = *(*float64)(unsafe.Add(a, uint32(W+bH)))
	dY = base.F64_add(eX, dW)
	dZ = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(dY, dV)))
	*(*int32)(unsafe.Add(a, uint32(X+4))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dZ, dX), dY))
	eY = *(*float64)(unsafe.Add(a, uint32(W)))
	a6 = base.F64_add(eY, dZ)
	Y = bG + 2
	if d&2147483646 != Y {
		a5 = a6
		W = W - 16
		X = X + bH
		bG = Y
		goto N
	}
	if d&1 == 0 {
		I = a6
		goto l
	}
	a7 = a6
	bI = Y
	bJ = d - Y
O:
	d0 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a7, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(c+480+bI<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d0, float64(-1.6777216e+07)), a7))
	eZ = *(*float64)(unsafe.Add(a, uint32(c+bJ<<3-8)))
	I = base.F64_add(eZ, d0)
l:
	if 1024 <= e {
		goto P
	}
	if -1023 < e {
		J = I
		A = e
		goto b
	}
	d2 = base.F64_mul(I, float64(2.004168360008973e-292))
	if 4294965304 < uint32(e) {
		goto Q
	}
	bM = -2960
	if uint32(e) <= uint32(bM) {
		goto R
	}
	bN = e
S:
	J = base.F64_mul(d2, float64(2.004168360008973e-292))
	A = bN + 1938
b:
	d3 = base.F64_mul(J, base.F64_reinterpret_i64(base.I64_extend_i32_u(A+1023)<<52))
	d4 = base.F64_add(base.F64_mul(base.F64_floor(base.F64_mul(d3, float64(0.125))), float64(-8)), d3)
	B = base.I32_trunc_sat_f64_s(d4)
	K = base.F64_sub(d4, base.F64_convert_i32_s(B))
	ay = 0
	eC = base.B2i32(e <= ay)
	if eC == ay {
		goto T
	}
	if e != 0 {
		goto U
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d<<2+c+476)))
	az = B
	Z = eD >> 23
V:
	if Z <= 0 {
		o = K
		t = Z
		E = az
		goto c
	}
	aA = Z
	bS = az
W:
	if d <= 0 {
		ab = 1
		goto h
	}
	aa = 0
	if d != 1 {
		goto X
	}
	b2 = aa
	b3 = aa
Y:
	b4 = c + 480 + b2<<2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b3 != 0 {
		goto Z
	}
	if b5 == 0 {
		ab = 1
		goto h
	}
	b6 = 16777216
aa:
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - b5
	ab = 0
h:
	if e <= ay {
		goto m
	}
	switch s - 25 {
	case 0:
		b7 = 8388607
		goto n
	case 1:
		goto ab
	default:
	}
m:
	aD = bS + 1
	if aA != 2 {
		o = K
		t = aA
		E = aD
		goto c
	}
	d5 = base.F64_sub(float64(1), K)
	b9 = 2
	if ab != 0 {
		o = d5
		t = b9
		E = aD
		goto c
	}
	a8 = float64(1)
	if 1024 <= e {
		goto ac
	}
	if -1023 < e {
		L = a8
		D = e
		goto d
	}
	d7 = base.F64_mul(a8, float64(2.004168360008973e-292))
	if 4294965304 < uint32(e) {
		goto ad
	}
	cc = -2960
	if uint32(e) <= uint32(cc) {
		goto ae
	}
	cd = e
af:
	L = base.F64_mul(d7, float64(2.004168360008973e-292))
	D = cd + 1938
d:
	o = base.F64_sub(d5, base.F64_mul(L, base.F64_reinterpret_i64(base.I64_extend_i32_u(D+1023)<<52)))
	t = b9
	E = aD
c:
	if base.F64_eq(o, float64(0)) != 0 {
		goto ag
	}
	l = 24 - s
	if 1024 <= l {
		goto ah
	}
	if -1023 < l {
		N = o
		F = l
		goto e
	}
	ec = base.F64_mul(o, float64(2.004168360008973e-292))
	if 4294965304 < uint32(l) {
		goto ai
	}
	cG = -2960
	if uint32(l) <= uint32(cG) {
		goto aj
	}
	cH = l
ak:
	N = base.F64_mul(ec, float64(2.004168360008973e-292))
	F = cH + 1938
e:
	ao = base.F64_mul(N, base.F64_reinterpret_i64(base.I64_extend_i32_u(F+1023)<<52))
	if base.F64_ge(ao, float64(1.6777216e+07)) != 0 {
		goto al
	}
	cJ = base.I32_trunc_sat_f64_s(ao)
	aO = d
	cK = e
am:
	*(*int32)(unsafe.Add(a, uint32(c+480+aO<<2))) = cJ
	f = aO
	i = cK
an:
	if 0 <= f {
		goto ao
	}
ap:
	if f < 0 {
		goto aq
	}
	cZ = 3
	if f&cZ == cZ {
		goto ar
	}
	c0 = 3
	em = float64(0)
	aS = c + 160 + f<<(uint(c0)%32)
	c1 = f
	c2 = (f + 1) & c0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = 1
	c4 = c1 - c3
	fg = *(*float64)(unsafe.Add(a, uint32(aS)))
	en = base.F64_add(em, fg)
	c5 = c2 - c3
	if c5 != 0 {
		em = en
		aS = aS - 8
		c1 = c4
		c2 = c5
		goto as
	}
	bg = en
	aT = c4
at:
	if uint32(f) < 3 {
		P = bg
		goto o
	}
	eo = bg
	v = aT<<3 + c + 136
	c6 = aT + 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = *(*float64)(unsafe.Add(a, uint32(v+24)))
	fi = *(*float64)(unsafe.Add(a, uint32(v+16)))
	fj = *(*float64)(unsafe.Add(a, uint32(v+8)))
	fk = *(*float64)(unsafe.Add(a, uint32(v)))
	ep = base.F64_add(base.F64_add(base.F64_add(base.F64_add(eo, fh), fi), fj), fk)
	c7 = c6 - 4
	if c7 != 0 {
		eo = ep
		v = v - 32
		c6 = c7
		goto au
	}
	P = ep
o:
	if t != 0 {
		goto av
	}
	eq = P
aw:
	*(*float64)(unsafe.Add(a, uint32(h))) = eq
	fl = *(*float64)(unsafe.Add(a, uint32(c)+160))
	bh = base.F64_sub(fl, P)
	if f <= 0 {
		ap = bh
		goto p
	}
	c8 = 3
	c9 = f & c8
	if uint32(c8) <= uint32(f-1) {
		goto ax
	}
	es = bh
	db = 1
ay:
	et = es
	aV = c + 160 + db<<3
	dc = c9
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*float64)(unsafe.Add(a, uint32(aV)))
	eu = base.F64_add(et, fq)
	dd = dc - 1
	if dd != 0 {
		et = eu
		aV = aV + 8
		dc = dd
		goto az
	}
	ap = eu
p:
	if t != 0 {
		goto aA
	}
	ev = ap
aB:
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ev
	m.G0 = c + 560
	de = E & 7
	ew = *(*float64)(unsafe.Add(a, uint32(h)))
	if q < 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ew
	fs = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = fs
	j = de
	goto a
t:
	if bk&1048575 == 598523 {
		goto g
	}
	if uint32(n) <= 1073928572 {
		goto aD
	}
	if 0 <= q {
		goto aE
	}
	do = base.F64_add(l0, float64(3.1415926534682512))
	dp = float64(1.2154201013012384e-10)
	dq = base.F64_add(do, dp)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dq
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(do, dq), dp)
	j = -2
	goto a
aD:
	if !(0 <= q) {
		di = base.F64_add(l0, float64(1.5707963267341256))
		dj = float64(6.077100506506192e-11)
		dk = base.F64_add(di, dj)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dk
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(di, dk), dj)
		j = -1
		goto a
	}
	df = base.F64_add(l0, float64(-1.5707963267341256))
	dg = float64(-6.077100506506192e-11)
	dh = base.F64_add(df, dg)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dh
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(df, dh), dg)
	j = 1
	goto a
aE:
	dl = base.F64_add(l0, float64(-3.1415926534682512))
	dm = float64(-1.2154201013012384e-10)
	dn = base.F64_add(dl, dm)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dn
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dl, dn), dm)
	j = 2
	goto a
u:
	if uint32(n) <= 1075183036 {
		goto aF
	}
	if n == 1075388923 {
		goto g
	}
	if 0 <= q {
		goto aG
	}
	dA = base.F64_add(l0, float64(6.2831853069365025))
	dB = float64(2.430840202602477e-10)
	dC = base.F64_add(dA, dB)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dC
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dA, dC), dB)
	j = -4
	goto a
aF:
	if n == 1074977148 {
		goto g
	}
	if !(0 <= q) {
		du = base.F64_add(l0, float64(4.712388980202377))
		dv = float64(1.8231301519518578e-10)
		dw = base.F64_add(du, dv)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dw
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(du, dw), dv)
		j = -3
		goto a
	}
	dr = base.F64_add(l0, float64(-4.712388980202377))
	ds = float64(-1.8231301519518578e-10)
	dt = base.F64_add(dr, ds)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dt
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dr, dt), ds)
	j = 3
	goto a
aG:
	dx = base.F64_add(l0, float64(-6.2831853069365025))
	dy = float64(-2.430840202602477e-10)
	dz = base.F64_add(dx, dy)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dz
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dx, dz), dy)
	j = 4
	goto a
w:
	aZ = aX
	a0 = H
	a1 = dF
	goto i
x:
	dJ = base.F64_sub(l0, l0)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dJ
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = dJ
	j = 0
	goto a
z:
	x = bo
	goto A
B:
	br = g + k
	bs = 2
	R = c + 320
	as = bj
	S = x<<(uint(bs)%32) - g<<(uint(bs)%32) + 11744040
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = ar + as
	if 0 <= bt {
		goto aI
	}
	dP = float64(0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(R))) = dP
	if -1 <= bt {
		goto aK
	}
	dQ = float64(0)
aL:
	*(*float64)(unsafe.Add(a, uint32(R+8))) = dQ
	T = as + 2
	if br&-2 != T {
		R = R + 16
		as = T
		S = S + 8
		goto aH
	}
	if br&1 == 0 {
		goto j
	}
	at = ar + T
	bu = T
	goto C
aI:
	ez = *(*int32)(unsafe.Add(a, uint32(S-4)))
	dP = base.F64_convert_i32_s(ez)
	goto aJ
aK:
	eA = *(*int32)(unsafe.Add(a, uint32(S)))
	dQ = base.F64_convert_i32_s(eA)
	goto aL
D:
	dR = float64(0)
	goto E
F:
	bv = k
	goto G
I:
	a3 = float64(0)
	goto k
J:
	dT = dS
	U = av
	V = Q
	bx = bw
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 8
	eR = *(*float64)(unsafe.Add(a, uint32(V+by)))
	eS = *(*float64)(unsafe.Add(a, uint32(U)))
	eT = *(*float64)(unsafe.Add(a, uint32(V)))
	eU = *(*float64)(unsafe.Add(a, uint32(U+by)))
	a2 = base.F64_add(base.F64_mul(eR, eS), base.F64_add(base.F64_mul(eT, eU), dT))
	bz = 16
	aw = bx + 2
	if g&2147483646 != aw {
		dT = a2
		U = U - bz
		V = V + bz
		bx = aw
		goto aM
	}
	if g&1 == 0 {
		a3 = a2
		goto k
	}
	dU = a2
	ax = aw
	goto K
M:
	a7 = a4
	bI = bF
	bJ = d
	goto O
P:
	d1 = base.F64_mul(I, float64(8.98846567431158e+307))
	if uint32(e) < 2047 {
		goto aN
	}
	bK = 3069
	if uint32(bK) <= uint32(e) {
		goto aO
	}
	bL = e
aP:
	J = base.F64_mul(d1, float64(8.98846567431158e+307))
	A = bL - 2046
	goto b
aN:
	J = d1
	A = e - 1023
	goto b
aO:
	bL = bK
	goto aP
Q:
	J = d2
	A = e + 969
	goto b
R:
	bN = bM
	goto S
U:
	if base.F64_ge(K, float64(0.5)) != 0 {
		aA = 2
		bS = B
		goto W
	}
	o = K
	t = 0
	E = B
	goto c
T:
	bO = d<<2 + c + 476
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = bP >> (uint(bB) % 32)
	bR = bP - bQ<<(uint(bB)%32)
	*(*int32)(unsafe.Add(a, uint32(bO))) = bR
	az = bQ + B
	Z = bR >> (uint(47-s) % 32)
	goto V
X:
	C = c + 480
	bT = aa
	bU = aa
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if bU != 0 {
		goto aR
	}
	if bV == 0 {
		goto aS
	}
	bW = 16777216
aT:
	*(*int32)(unsafe.Add(a, uint32(C))) = bW - bV
	bX = 0
aU:
	bY = C + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bX != 0 {
		goto aV
	}
	b0 = 16777215
aW:
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - bZ
	aB = 1
	b1 = 0
aX:
	aC = bT + 2
	if d&2147483646 != aC {
		C = C + 8
		bT = aC
		bU = aB
		goto aQ
	}
	if d&1 == 0 {
		ab = b1
		goto h
	}
	b2 = aC
	b3 = aB
	goto Y
aS:
	bX = 1
	goto aU
aR:
	bW = 16777215
	goto aT
aY:
	aB = 0
	b1 = 1
	goto aX
aV:
	if bZ == 0 {
		goto aY
	}
	b0 = 16777216
	goto aW
Z:
	b6 = 16777215
	goto aa
n:
	b8 = d<<2 + c + 476
	eE = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = eE & b7
	goto m
ab:
	b7 = 4194303
	goto n
ac:
	d6 = base.F64_mul(a8, float64(8.98846567431158e+307))
	if uint32(e) < 2047 {
		goto aZ
	}
	ca = 3069
	if uint32(ca) <= uint32(e) {
		goto a0
	}
	cb = e
a1:
	L = base.F64_mul(d6, float64(8.98846567431158e+307))
	D = cb - 2046
	goto d
aZ:
	L = d6
	D = e - 1023
	goto d
a0:
	cb = ca
	goto a1
ad:
	L = d7
	D = e + 969
	goto d
ae:
	cd = cc
	goto af
ag:
	if d <= k {
		goto q
	}
	ce = d - k
	cf = ce & 3
	cg = 0
	if uint32(k-d) <= 4294967292 {
		goto a2
	}
	cm = cg
	cn = d
a3:
	aG = bC + cn<<2
	co = cm
	cp = cf
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	cq = eJ | co
	cr = cp - 1
	if cr != 0 {
		aG = aG - 4
		co = cq
		cp = cr
		goto a4
	}
	cs = cq
a5:
	if cs == 0 {
		goto q
	}
	aH = d<<2 + c + 476
	ct = d
	cu = e
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = ct - 1
	cw = cu - 24
	eK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eK == 0 {
		aH = aH - 4
		ct = cv
		cu = cw
		goto a6
	}
	f = cv
	i = cw
	goto an
q:
	aI = bC + k<<(uint(bD)%32)
	cx = d
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = cx + 1
	eL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if eL == 0 {
		aI = aI - 4
		cx = aJ
		goto a7
	}
	aK = d
	aL = c + 312 + (d+g)<<3
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = aK + g
	ac = aK + 1
	eM = *(*int32)(unsafe.Add(a, uint32(x<<(uint(bD)%32)+11744032+ac<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+320+cy<<3))) = base.F64_convert_i32_s(eM)
	if g <= 0 {
		goto a9
	}
	cz = 0
	d8 = float64(0)
	if y != 0 {
		goto ba
	}
	ea = d8
	aN = cz
bb:
	cD = 3
	e4 = *(*float64)(unsafe.Add(a, uint32(Q+aN<<(uint(cD)%32))))
	e5 = *(*float64)(unsafe.Add(a, uint32(c+320+(cy-aN)<<(uint(cD)%32))))
	ba = base.F64_add(base.F64_mul(e4, e5), ea)
r:
	*(*float64)(unsafe.Add(a, uint32(c+ac<<3))) = ba
	if ac < aJ {
		aK = ac
		aL = aL + 8
		goto a8
	}
	d = aJ
	goto L
a2:
	u = c + 464 + d<<2
	ch = cg
	ci = d
	cj = ce & -4
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = 4
	eG = *(*int32)(unsafe.Add(a, uint32(u+aE)))
	eH = *(*int32)(unsafe.Add(a, uint32(u+8)))
	eI = *(*int32)(unsafe.Add(a, uint32(u+12)))
	aF = eF | (eG | (eH | (eI | ch)))
	ck = ci - aE
	cl = cj - aE
	if cl != 0 {
		u = u - 16
		ch = aF
		ci = ck
		cj = cl
		goto bc
	}
	if cf == 0 {
		cs = aF
		goto a5
	}
	cm = aF
	cn = ck
	goto a3
a9:
	ba = float64(0)
	goto r
ba:
	d9 = d8
	ad = aL
	ae = Q
	cA = cz
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = 8
	e0 = *(*float64)(unsafe.Add(a, uint32(ae+cB)))
	e1 = *(*float64)(unsafe.Add(a, uint32(ad)))
	e2 = *(*float64)(unsafe.Add(a, uint32(ae)))
	e3 = *(*float64)(unsafe.Add(a, uint32(ad+cB)))
	a9 = base.F64_add(base.F64_mul(e0, e1), base.F64_add(base.F64_mul(e2, e3), d9))
	cC = 16
	aM = cA + 2
	if g&2147483646 != aM {
		d9 = a9
		ad = ad - cC
		ae = ae + cC
		cA = aM
		goto bd
	}
	if g&1 == 0 {
		ba = a9
		goto r
	}
	ea = a9
	aN = aM
	goto bb
ah:
	eb = base.F64_mul(o, float64(8.98846567431158e+307))
	if uint32(l) < 2047 {
		goto be
	}
	cE = 3069
	if uint32(cE) <= uint32(l) {
		goto bf
	}
	cF = l
bg:
	N = base.F64_mul(eb, float64(8.98846567431158e+307))
	F = cF - 2046
	goto e
be:
	N = eb
	F = l - 1023
	goto e
bf:
	cF = cE
	goto bg
ai:
	N = ec
	F = l + 969
	goto e
aj:
	cH = cG
	goto ak
al:
	cI = base.I32_trunc_sat_f64_s(base.F64_mul(ao, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(a, uint32(c+480+d<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i32_s(cI), float64(-1.6777216e+07)), ao))
	cJ = cI
	aO = d + 1
	cK = s
	goto am
ao:
	bb = float64(1)
	if 1024 <= i {
		goto bh
	}
	if -1023 < i {
		O = bb
		G = i
		goto f
	}
	ee = base.F64_mul(bb, float64(2.004168360008973e-292))
	if 4294965304 < uint32(i) {
		goto bi
	}
	cN = -2960
	if uint32(i) <= uint32(cN) {
		goto bj
	}
	cO = i
bk:
	O = base.F64_mul(ee, float64(2.004168360008973e-292))
	G = cO + 1938
f:
	bc = base.F64_mul(O, base.F64_reinterpret_i64(base.I64_extend_i32_u(G+1023)<<52))
	if f&1 != 0 {
		goto bl
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+480+f<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+f<<3))) = base.F64_mul(bc, base.F64_convert_i32_s(eN))
	ef = base.F64_mul(bc, float64(5.960464477539063e-08))
	af = f - 1
bm:
	if f != 0 {
		goto bn
	}
bo:
	ai = f
	aj = c + f<<3
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = f - ai
	if k < aP {
		goto bq
	}
	ak = aP
br:
	if ak < 0 {
		goto bs
	}
	cS = ak + 1
	cT = 3
	cU = cS & cT
	if uint32(ak) < uint32(cT) {
		goto bt
	}
	aQ = 0
	ei = float64(0)
	p = aQ
	cV = aQ
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	al = p + aj
	e7 = *(*float64)(unsafe.Add(a, uint32(al+24)))
	e8 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[194])))
	e9 = *(*float64)(unsafe.Add(a, uint32(al+16)))
	fa = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[195])))
	fb = *(*float64)(unsafe.Add(a, uint32(al+8)))
	fc = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[196])))
	fd = *(*float64)(unsafe.Add(a, uint32(al)))
	be = base.F64_add(base.F64_mul(e6, e7), base.F64_add(base.F64_mul(e8, e9), base.F64_add(base.F64_mul(fa, fb), base.F64_add(base.F64_mul(fc, fd), ei))))
	aR = cV - 4
	if aQ-cS&-4 != aR {
		ei = be
		p = p + 32
		cV = aR
		goto bu
	}
	if cU == 0 {
		bf = be
		goto s
	}
	ej = be
	cW = 0 - aR
bv:
	ek = ej
	am = cW << 3
	cX = cU
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[196])))
	ff = *(*float64)(unsafe.Add(a, uint32(am+aj)))
	el = base.F64_add(base.F64_mul(fe, ff), ek)
	cY = cX - 1
	if cY != 0 {
		ek = el
		am = am + 8
		cX = cY
		goto bw
	}
	bf = el
s:
	*(*float64)(unsafe.Add(a, uint32(c+160+aP<<3))) = bf
	if 0 < ai {
		ai = ai - 1
		aj = aj - 8
		goto bp
	}
	goto ap
bh:
	ed = base.F64_mul(bb, float64(8.98846567431158e+307))
	if uint32(i) < 2047 {
		goto bx
	}
	cL = 3069
	if uint32(cL) <= uint32(i) {
		goto by
	}
	cM = i
bz:
	O = base.F64_mul(ed, float64(8.98846567431158e+307))
	G = cM - 2046
	goto f
bx:
	O = ed
	G = i - 1023
	goto f
by:
	cM = cL
	goto bz
bi:
	O = ee
	G = i + 969
	goto f
bj:
	cO = cN
	goto bk
bl:
	ef = bc
	af = f
	goto bm
bn:
	bd = ef
	ag = af<<2 + c + 476
	ah = af<<3 + c - 8
	cP = af + 1
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = float64(5.960464477539063e-08)
	eh = base.F64_mul(bd, eg)
	eO = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_mul(eh, base.F64_convert_i32_s(eO))
	cQ = 8
	eP = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	*(*float64)(unsafe.Add(a, uint32(ah+cQ))) = base.F64_mul(bd, base.F64_convert_i32_s(eP))
	cR = cP - 2
	if cR != 0 {
		bd = base.F64_mul(eh, eg)
		ag = ag - cQ
		ah = ah - 16
		cP = cR
		goto bA
	}
	goto bo
bq:
	ak = k
	goto br
bs:
	bf = float64(0)
	goto s
bt:
	ej = float64(0)
	cW = 0
	goto bv
aq:
	P = float64(0)
	goto o
ar:
	bg = float64(0)
	aT = f
	goto at
av:
	eq = base.F64_neg(P)
	goto aw
ax:
	er = bh
	w = c + 192
	aU = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*float64)(unsafe.Add(a, uint32(w-24)))
	fn = *(*float64)(unsafe.Add(a, uint32(w-16)))
	fo = *(*float64)(unsafe.Add(a, uint32(w-8)))
	fp = *(*float64)(unsafe.Add(a, uint32(w)))
	bi = base.F64_add(base.F64_add(base.F64_add(base.F64_add(er, fm), fn), fo), fp)
	da = aU + 4
	if f&2147483644 != da {
		er = bi
		w = w + 32
		aU = da
		goto bB
	}
	if c9 == 0 {
		ap = bi
		goto p
	}
	es = bi
	db = aU + 5
	goto ay
aA:
	ev = base.F64_neg(ap)
	goto aB
aC:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(ew)
	fr = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(fr)
	j = 0 - de
	goto a
}
