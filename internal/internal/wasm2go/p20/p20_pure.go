package p20

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p14"
	"math"
	"unsafe"
)

func Fn164(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bt, af, ag, bu, ah, f, bv, ai, bw, bx, by, bz, bA, aj, bB, bC int32
	var ak, bD, bE, bF, bG, bH, al, am, bI, bJ, bK, an, ao, ap, bL, bM int32
	var bN, bO, bP, bQ, aq, bR, bS, bT, ar, c, d, as, bU, bV, bW, bX int32
	var bY, at, bZ, b0, b1, b2, b3, au, b4, b5, b6, B, av, b7, aw, ax int32
	var C, b8, b9, ca, cb, cc, cd, ce, t, cf, cg, n, ch, ay, D, ci int32
	var j, az, cj, ck, E, F, cl, aA, G, aB, u, v, cm, aC, cn, co int32
	var aD, H, aE, I, J, K, cp, aF, cq, aG, cr, cs, ct, cu, aH, L int32
	var N, cv, O, w, P, cw, Q, aI, aJ, aK, aL, cx, aM, aN, cy, cz int32
	var e, R, aO, aP, cA, aQ, cB, cC, cD, cE, cF, cG, aR, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aS, cY int32
	var aT, aU, cZ, aV, c0, c1, c2, aW, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, S, dd, de, df, q, T, dg, dh, di, dj, dk, aX, dl, dm int32
	var dn, do, aY, dp, dq, dr, ds, dt, du, dv, aZ, dw, a0, dx, dy, dz int32
	var dA, dB, dC, a1, dD, dE, dF, a2, U, dG, V, dH, x, dI, dJ, a3 int32
	var o, dK, a4, a5, r, g, W, X, k, Y, y, dL, dM, a6, a7, Z int32
	var dN, dO, l, dP, a8, aa, s, a9, ba, dQ, ab, z, ac, dR, dS, bb int32
	var bc, dT, bd, be, dU, dV, bf, bg, bh, h, i, dW, dX, dY, dZ, d0 int32
	var d1, bi, d2, bj, bk, bl, ad, p, d3, d4, bm, d5, d6, bn, d7, d8 int32
	var d9, bo, bp, A, bq, br, ea, ae, bs int32
	var eb, ec int64
	_ = cj
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bt != 1 {
		goto A
	}
B:
	m.StepsLeft = b
	return
A:
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if af&1 != 0 {
		goto C
	}
	aj = af
D:
	if aj&4 == 0 {
		goto h
	}
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if bB&4 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn74(m, 12712716, 48, l0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
h:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bD = *(*int32)(unsafe.Add(a, _consts[2]))
	if ak != bD {
		goto E
	}
F:
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if al != am {
		goto G
	}
	ao = al
H:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bL = *(*int32)(unsafe.Add(a, _consts[4]))
	if ap != bL {
		goto I
	}
	aq = ao
J:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bR | 33554432
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bS + base.B2i32(bT != -1)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c = ar
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(ar+aq*28) {
		goto L
	}
	a2 = m.G0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = dH << 2
	if 32769 <= uint32(x) {
		goto M
	}
	a3 = a2 - (x+15)&-16
	m.G0 = a3
	o = a3
N:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a4 = dK << 2
	if a4 != 0 {
		goto O
	}
P:
	a5 = U*28 + dG
	r = U
	g = a5
	W = U + 1
	X = a5 + 16
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto R
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if uint32(bf) < 2 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bh = 12
	h = bg + bf*bh - bh
	i = bg
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < uint32(h) {
		goto T
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bj = 12
	bk = d2*bj - bj
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ad = bk
	p = bl
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bk+bl) <= uint32(p) {
		goto f
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	d4 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if uint32(d4) < uint32(d3) {
		goto V
	}
	bn = 12
	ad = ad - bn
	p = p + bn
	goto U
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ah = ag + bu*28
	f = ag
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(f) < uint32(ah)) {
		bA = *(*int32)(unsafe.Add(a, _consts[0]))
		aj = bA
		goto D
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if bv != 101 {
		goto j
	}
	ai = f + 28
	if uint32(ai) < uint32(ah) {
		goto W
	}
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(bz)
j:
	f = f + 28
	goto i
W:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	if bw != 101 {
		by = *(*int32)(unsafe.Add(a, uint32(f)+48))
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = by
		goto j
	}
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(bx)
	f = ai
	goto i
b:
	m.StepsLeft = b
	return
E:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	bF = Fn4979(m, bE, ak<<2)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bF
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, _consts[2])) = bH
	goto F
G:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	bJ = Fn4979(m, bI, am*28)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bJ
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, _consts[3])) = an
	ao = an
	goto H
I:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	m.StepsLeft = b - 1
	bN = Fn4979(m, bM, ap<<4)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, _consts[4])) = bP
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bN
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aq = bQ
	goto J
L:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch d - 253 {
	case 0:
		goto X
	case 1, 2:
		goto Y
	default:
	}
	as = 2
	if base.B2i32(uint32(d-43) < uint32(as))|base.B2i32(uint32(d-46) < uint32(as)) != 0 {
		goto d
	}
	switch d - 62 {
	case 0:
		goto k
	case 1:
		goto a
	case 2:
		goto Z
	default:
	}
	switch d - 77 {
	case 0:
		goto d
	case 1:
		goto l
	default:
	}
	switch d - 107 {
	case 0:
		goto aa
	case 1, 2, 3:
		goto a
	case 4:
		goto k
	default:
	}
	switch d - 125 {
	case 0:
		goto d
	case 1:
		goto l
	default:
	}
	switch d - 151 {
	case 0:
		goto ab
	case 1:
		goto d
	default:
	}
	if uint32(d-187) < 2 {
		goto m
	}
	switch d - 195 {
	case 0:
		goto m
	case 1, 2:
		goto a
	case 3:
		goto d
	default:
	}
	if d == 42 {
		goto g
	}
	if d == 162 {
		goto ac
	}
	if base.B2i32(d == 169)|base.B2i32(d == 203) != 0 {
		goto d
	}
	if d != 208 {
		goto a
	}
d:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bU + bV*28
a:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if aX == 1 {
		goto ad
	}
	if aX&6 == 0 {
		goto n
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = (dn+do)<<4 + 48
n:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aY == 1 {
		goto ae
	}
	if aY&6 == 0 {
		goto o
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = (dr+ds)<<4 + 48
o:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if dt&6 != 0 {
		goto af
	}
ag:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[6]))))
	a0 = *(*int32)(unsafe.Add(a, _consts[7]))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(a0+aZ<<2)+2)))
	if dx&128 == 0 {
		goto p
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if uint32(dz) <= uint32(dy) {
		goto p
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(dB)
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(dA)
	ec = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = base.I64_rotl(ec, int64(32))
p:
	dC = *(*int32)(unsafe.Add(a, _consts[8]))
	a1 = 2
	dD = *(*int32)(unsafe.Add(a, uint32(a0+dw<<(uint(a1)%32))))
	m.StepsLeft = b - 1
	dE = Fn4348(m, dD, c)
	a = m.M
	b = m.StepsLeft
	dF = *(*int32)(unsafe.Add(a, uint32(dC+dE<<(uint(a1)%32))))
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	c = c + 28
	goto K
m:
	da = *(*int32)(unsafe.Add(a, _consts[9]))
	db = *(*int32)(unsafe.Add(a, uint32(da)+124))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(db+dc<<4)))
	dd = *(*int32)(unsafe.Add(a, uint32(S)+8))
	de = *(*int32)(unsafe.Add(a, uint32(S)+16))
	df = *(*int32)(unsafe.Add(a, uint32(S)+20))
	q = de
	T = df
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T != 0 {
		goto ai
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dj + dk*28 - c
	goto a
k:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if c8&1 == 0 {
		goto a
	}
	c9 = 161
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(c9)
	goto a
aa:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if c5&1 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c6 + c7*28
	goto a
l:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c3 + c4*28 - c
	goto a
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = cY * 28
	aU = aS + aT
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aU-4))))
	if cZ == 103 {
		goto aj
	}
	aV = -28
ak:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aU+aV)+27)))
	if c0 != 0 {
		goto al
	}
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(c1)
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aW = c2
am:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW + aT
	goto a
g:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cW + cX*28
	goto a
X:
	ce = m.G0
	t = ce - 16
	m.G0 = t
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = cf + cg<<4
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ay = base.I32_div_s(c-ch, int32(28))
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	if D == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if az == 0 {
		goto an
	}
	E = az
ao:
	F = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(F+(cl|E)<<2)))
	if aA == -1 {
		goto r
	}
	G = aA + F
	aB = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if aB == j {
		I = G
		goto s
	}
	u = G
	v = aB
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(cm != E) != 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aC != cn {
		goto t
	}
	m.StepsLeft = b - 1
	co = Fn10583(m, v+16, j+16, aC)
	a = m.M
	b = m.StepsLeft
	if co == 0 {
		I = u
		goto s
	}
t:
	aD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aD == -1 {
		goto r
	}
	H = aD + F
	aE = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if aE != j {
		u = H
		v = aE
		goto ap
	}
	I = H
s:
	J = I
aq:
	if J == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if cp == 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	cq = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = cq - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto u
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4930(m, cr)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
u:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	ct = *(*int32)(unsafe.Add(a, _consts[11]))
	cu = *(*int32)(unsafe.Add(a, uint32(K)))
	aH = c + 16
	L = ci
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cu == N {
		goto as
	}
	if N == -1 {
		goto at
	}
	aN = ct + N*20
	cy = *(*int32)(unsafe.Add(a, uint32(aN)))
	aH = aN + 12
	L = L + (cy^-1)>>31
	goto ar
Y:
	b5 = *(*int32)(unsafe.Add(a, _consts[11]))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = b6
	av = c + 4
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = b5 + b7*20
	if 2 <= B {
		goto av
	}
	if d == 254 {
		goto aw
	}
	ax = 4
ax:
	C = *(*int32)(unsafe.Add(a, uint32(aw+ax)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if b8&128 != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	cc = 42
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cd + C*28
	goto a
ac:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b2+b3<<4)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b4 + au*28
	goto a
Z:
	bW = *(*int32)(unsafe.Add(a, _consts[9]))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+124))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = bX + bY<<4
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if bZ != 11 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = (b0 + 7) & -8
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b1 + 16
	goto a
av:
	B = B - 1
	av = aw + 12
	goto au
aw:
	ax = 8
	goto ax
ay:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ca = base.I32_div_s(c-b9, int32(28))
	m.StepsLeft = b - 1
	Fn166(m, l0, ca, C)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	goto az
aA:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if cR&128 == 0 {
		goto g
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cT = base.I32_div_s(c-cS, int32(28))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn166(m, l0, cT, cU)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
	goto g
at:
	*(*int32)(unsafe.Add(a, _consts[9])) = l0
	cO = 1
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, _consts[13])) = cP
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8577238, 0)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[9])) = l0
	cK = 1
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, _consts[13])) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8707248, t)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	cj = Fn4485(m, j)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(j)+8))
	E = ck
	goto ao
r:
	J = 0
	goto aq
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 42
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1
	cz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cz
	e = c - 28
	R = w
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R != 0 {
		goto aD
	}
	m.G0 = t + 16
	goto aA
v:
	goto aB
as:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	O = cv
	w = L
	P = 12
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Q = cw + P
	aI = *(*int32)(unsafe.Add(a, uint32(Q-12)))
	if uint32(ay) < uint32(aI) {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Q-4)))
	aK = 0
	if base.B2i32(aJ == aK)|base.B2i32(uint32(aJ-1) <= uint32(ay)) == aK {
		goto aF
	}
	aM = w
aG:
	O = O - 1
	w = aM
	P = P + 16
	goto aE
aF:
	aL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	aM = w - (base.B2i32(uint32(aL) < uint32(aI)) | base.B2i32(uint32(cx) < uint32(aL)))
	goto aG
aD:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = -1
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = aO
	*(*int64)(unsafe.Add(a, uint32(e+8))) = -1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[6]))))
	aQ = *(*int32)(unsafe.Add(a, _consts[7]))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aP<<2)+2)))
	if cB&128 == aO {
		goto w
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	if uint32(cD) <= uint32(cC) {
		goto w
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(cF)
	*(*uint8)(unsafe.Add(a, uint32(e)+25)) = uint8(cE)
	eb = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = base.I64_rotl(eb, int64(32))
w:
	cG = *(*int32)(unsafe.Add(a, _consts[8]))
	aR = 2
	cH = *(*int32)(unsafe.Add(a, uint32(aQ+cA<<(uint(aR)%32))))
	m.StepsLeft = b - 1
	cI = Fn4348(m, cH, e)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(cG+cI<<(uint(aR)%32))))
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ
	e = e - 28
	R = R - 1
	goto aC
aj:
	aV = -56
	goto ak
al:
	aW = aS
	goto am
ai:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if dg != 0 {
		goto aH
	}
aI:
	q = q + (dd<<1&8 ^ 24)
	T = T - 1
	goto ah
aH:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	di = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = dh + di*28 - c
	goto aI
ad:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dl + dm<<4
	goto n
ae:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dp + dq<<4
	goto o
af:
	du = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = (du+dv)<<4 + 48
	goto ag
M:
	m.StepsLeft = b - 1
	dI = Fn4978(m, x)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto b
	}
	o = dI
	goto N
O:
	base.MemoryFill(m, o, int32(255), a4)
	goto P
e:
	bs = 28
	r = k
	g = g - bs
	W = W - 1
	X = X - bs
	goto Q
c:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(g-2))))
	if d8&6 == 0 {
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g-20)))
	bo = int32(uint32(d9)>>4) - V - 3
	bp = o + bo<<2
	A = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if base.B2i32(bq != 126)&base.B2i32(bq != 78) == 0 {
		goto aJ
	}
	if A != -1 {
		goto e
	}
	ae = k
x:
	*(*int32)(unsafe.Add(a, uint32(bp))) = ae
	goto e
aK:
	switch l - 98 {
	case 0, 3:
		goto c
	case 1, 2:
		goto aL
	default:
	}
	if base.B2i32(l == 48)|base.B2i32(l == 155) != 0 {
		goto c
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(aa))) = k - base.B2i32(l == 137)
	goto c
R:
	k = r - 1
	Y = g - 4
	y = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if y == 156 {
		goto e
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(g-1))))
	if base.B2i32(dL&6 == 0)|base.B2i32(y == 55)|(base.B2i32(y == 72)|base.B2i32(y == 147)) != 0 {
		goto y
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g-16)))
	a6 = int32(uint32(dM)>>4) - V - 3
	a7 = o + a6<<2
	Z = *(*int32)(unsafe.Add(a, uint32(a7)))
	if Z == -1 {
		goto y
	}
	if Z != r {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(a7))) = -1
y:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(g-3))))
	if dO&6 == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	dP = *(*int32)(unsafe.Add(a, uint32(g-24)))
	a8 = int32(uint32(dP)>>4) - V - 3
	aa = o + a8<<2
	s = *(*int32)(unsafe.Add(a, uint32(aa)))
	if s == -1 {
		goto aO
	}
	ba = base.B2i32(l == 127)
	if base.B2i32(ba == 0)&base.B2i32(l != 70) != 0 {
		goto c
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(g-12))))
	if dQ&1 == 0 {
		goto c
	}
	ab = W
	z = X
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if base.B2i32(ac != 127)&base.B2i32(ac != 70) != 0 {
		goto z
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if dR&1 == 0 {
		goto z
	}
	ab = ab + 1
	z = z + 28
	goto aP
aM:
	m.StepsLeft = b - 1
	Fn160(m, l0, a6, k, Z)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto b
	}
	goto aN
aO:
	a9 = l - 167
	if base.B2i32(30 < uint32(a9))|base.B2i32(int32(1)<<(uint(a9)%32)&1882193921 == 0) != 0 {
		goto aK
	}
	goto c
aQ:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bb = dS + s*28
	bc = base.B2i32(ac == 124) + ab
	if s != bc {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(aa))) = k
	bd = g - 20
	be = s - k
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+16)))
	if dU&1 == 0 {
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	*(*int32)(unsafe.Add(a, uint32(bd))) = dV + be
	goto c
z:
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn161(m, l0, a8, ba, bc, s)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto b
	}
	goto aS
f:
	if 32769 <= uint32(x) {
		goto aT
	}
aU:
	m.G0 = a2
	goto B
T:
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dX
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dY
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d0
	bi = 12
	h = h - bi
	i = i + bi
	goto S
V:
	bm = 12
	d5 = base.I32_div_s(ad, bm)
	m.StepsLeft = b - 1
	Fn68(m, p, d5+1, bm, 46, 47)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto b
	}
	goto f
aT:
	m.StepsLeft = b - 1
	Fn4930(m, o)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto b
	}
	goto aU
aJ:
	if A == -1 {
		goto e
	}
	br = -1
	if A == r {
		ae = br
		goto x
	}
	m.StepsLeft = b - 1
	Fn160(m, l0, bo, k, A)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto b
	}
	ae = br
	goto x
}
func Fn356(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bw, c, f, ao, bx, by, bz, ap, aq, ar, h, bA, bB, as, bC, bD int32
	var bE, F, at, au, av, bF, bG, bH, bI, G, bJ, H, bK, aw, I, J int32
	var K, ax, bL, bM, bN, ay, bO, bP, bQ, bR, u, bS, L, v, bT, bU int32
	var az, bV, bW, aA, i, w, bX, aB, x, y, aC, N, aD, bY, z, aE int32
	var aF, O, bZ, b0, aG, aH, b1, b2, aI, b3, b4, P, aJ, aK, aL, b5 int32
	var b6, b7, b8, Q, R, b9, aM, aN, S, T, U, aO, aP, j, aQ, aR int32
	var ca, aS, aT, cb, cc, cd, aU, ce, cf, cg, ch, A, ci, aV, V, cj int32
	var ck, B, aW, aX, cl, cm, W, aY, cn, co, aZ, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, C, X, cz, k, cA, cB, cC, cD, a0, cE, a1 int32
	var a2, a3, cF, cG, cH, cI, l, Y, cJ, cK, cL, cM, a4, cN, cO, cP int32
	var n, Z, cQ, aa, cR, cS, cT, cU, a5, a6, ab, cV, cW, cX, cY, o int32
	var ac, cZ, p, e, ad, a7, c0, a8, ae, a9, D, E, c1, ba, c2, c3 int32
	var bb, af, bc, ag, bd, c4, c5, c6, c7, c8, c9, da, q, be, ah, bf int32
	var bg, ai, g, db, r, dc, aj, dd, bh, de, bi, bj, bk, df, s, dg int32
	var dh, di, dj, dk, dl, dm, bl, dn, bm, do, dp, dq, dr, bn, ds, dt int32
	var bo, bp, du, dv, dw, bq, dx, dy, dz, dA, dB, dC, dD, br, dE, dF int32
	var bs, dG, dH, t, ak, dI, dJ, dK, dL, bt, d, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, al, eh, ei, ej, ek, el int32
	var em, en, eo, ep, am, bu, an, eq int32
	var er, es, bv, et, eu int64
	_ = c4
	bw = m.G0
	c = bw - 96
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao&1 != 0 {
		goto s
	}
	if f&268435491 == 0 {
		goto g
	}
	if f&268435456 != 0 {
		goto t
	}
	if f&32 != 0 {
		goto u
	}
	if f&3 != 0 {
		goto v
	}
g:
	ap = 65536
	aq = ao & ap
	ar = f & ap
	if aq == ar {
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dt
	if ar != 0 {
		goto x
	}
	bo = 8394587
y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ds
	if aq != 0 {
		goto z
	}
	bp = 8394600
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8621939, c+16)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if br == 0 {
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	Fn4524(m, l0+44, dE+br, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if l2 != 0 {
		goto B
	}
	bs = 125
C:
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	t = dH
	ak = dG * 24
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 0 {
		goto i
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if dI != 0 {
		goto E
	}
F:
	bt = 24
	t = t + bt
	ak = ak - bt
	goto D
t:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dC
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dB
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8623720, c - -64)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dz
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dy
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8622359, c+48)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dw
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dv
	if f&1 != 0 {
		goto G
	}
	bq = 8420911
H:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bq
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8622699, c+32)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if f&1 != 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bx
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8622539, c+80)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
w:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto c
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bA&64 != 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	as = bB - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bE | 131072
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if F != 0 {
		goto I
	}
J:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if P == 0 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK != 0 {
		goto K
	}
	aU = P << 4
	if aJ == 1 {
		goto L
	}
	m.StepsLeft = b - 1
	cg = Fn4978(m, aU)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	A = cg
M:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A
	aV = A
	V = A + ci<<4
N:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	B = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = B + (cj + ck<<4)
	aX = aW - 16
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aW-8))))
	if cl == 12 {
		goto P
	}
	W = aX
Q:
	aY = V + B
	*(*int32)(unsafe.Add(a, uint32(aY-16))) = W
	*(*int32)(unsafe.Add(a, uint32(aY-8))) = 12
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if cn == 11 {
		goto R
	}
S:
	aZ = B - 16
	if V+aZ != aV {
		B = aZ
		goto O
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cp + cq
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cr != 0 {
		goto b
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cs != 1 {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+76)))
	if cu != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	cv = Fn4476(m)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cv
b:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	C = cy
	X = cx * 24
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X != 0 {
		goto U
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if a3 == 0 {
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn4524(m, l0+88, cF+a3, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	l = cI
	Y = cH * 24
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 0 {
		goto j
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if cJ != 0 {
		goto W
	}
X:
	a4 = 24
	l = l + a4
	Y = Y - a4
	goto V
I:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if au != 0 {
		goto Y
	}
	ay = F << 4
	if at == 1 {
		goto Z
	}
	m.StepsLeft = b - 1
	bQ = Fn4978(m, ay)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	u = bQ
aa:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = u
	L = u
	v = u + bS<<4
ab:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = bT + bU<<4
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bV != bW {
		goto ac
	}
	x = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = x + az
	aC = 16
	N = *(*int32)(unsafe.Add(a, uint32(y-aC)))
	aD = 12
	bY = *(*int32)(unsafe.Add(a, uint32(y-aD)))
	z = x + v
	aE = 8
	aF = z - aE
	O = *(*int32)(unsafe.Add(a, uint32(y-aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = O
	*(*int32)(unsafe.Add(a, uint32(z-aD))) = bY
	*(*int32)(unsafe.Add(a, uint32(z-aC))) = N
	if O&65280 != 0 {
		goto ae
	}
	aG = O
af:
	aH = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(y-aH)))
	*(*int32)(unsafe.Add(a, uint32(z-aH))) = b1
	if aG&255 == 11 {
		goto ag
	}
ah:
	aI = x - 16
	if v+aI != L {
		x = aI
		goto ad
	}
ai:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b3 + b4
	goto J
Y:
	av = (F + au) << 4
	if at == 1 {
		goto aj
	}
	m.StepsLeft = b - 1
	bH = Fn4978(m, av)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	G = bH
ak:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aw = 4
	I = bK << (uint(aw) % 32)
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = I - 16
	K = J + (G + bJ<<(uint(aw)%32))
	ax = I + (H - 16)
	er = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(K))) = es
	if J != 0 {
		I = J
		goto al
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bL == 1 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn4930(m, H)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
an:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = bN
	v = K
	goto ab
aj:
	m.StepsLeft = b - 1
	bF = Fn4928(m, av)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	G = bF
	goto ak
am:
	m.StepsLeft = b - 1
	Fn10608(m, H)
	a = m.M
	b = m.StepsLeft
	goto an
Z:
	m.StepsLeft = b - 1
	bO = Fn4928(m, ay)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	u = bO
	goto aa
ac:
	aA = 16
	i = v - aA
	w = az - aA
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = bv
	et = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(i))) = et
	if base.I32_wrap_i64(bv)&255 == 11 {
		goto ap
	}
aq:
	aB = 16
	if base.B2i32(L == i) == 0 {
		i = i - aB
		w = w - aB
		goto ao
	}
	goto ai
ap:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bX&-33558529 | 33554432
	goto aq
ae:
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bZ + 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aG = b0
	goto af
ag:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b2&-33558529 | 33554432
	goto ah
K:
	aL = (P + aK) << 4
	if aJ == 1 {
		goto ar
	}
	m.StepsLeft = b - 1
	b7 = Fn4978(m, aL)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Q = b7
as:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Q
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aN = 4
	S = aM << (uint(aN) % 32)
	T = R
	U = Q + b9<<(uint(aN)%32)
	aO = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = T + S
	j = 16
	eu = *(*int64)(unsafe.Add(a, uint32(aP-j)))
	aQ = U + S
	aR = 8
	ca = *(*int32)(unsafe.Add(a, uint32(aP-aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ-aR))) = ca
	*(*int64)(unsafe.Add(a, uint32(aQ-j))) = eu
	aS = U - j
	aT = aO + j
	if S != aT {
		T = T - j
		U = aS
		aO = aT
		goto at
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cb == 1 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn4930(m, R)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
av:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aV = cd
	V = aM<<4 + aS
	goto N
ar:
	m.StepsLeft = b - 1
	b5 = Fn4928(m, aL)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Q = b5
	goto as
au:
	m.StepsLeft = b - 1
	Fn10608(m, R)
	a = m.M
	b = m.StepsLeft
	goto av
L:
	m.StepsLeft = b - 1
	ce = Fn4928(m, aU)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	A = ce
	goto M
P:
	cm = *(*int32)(unsafe.Add(a, uint32(aX)))
	W = cm
	goto Q
R:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = co&-67112961 | 67108864
	goto S
U:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(C+8))))
	if cz == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(C)))
	cA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cA != l0 {
		goto d
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if cB&16 != 0 {
		goto aw
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a0 == -1 {
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a1 = cE<<4 + a0
ax:
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
d:
	a2 = 24
	C = C + a2
	X = X - a2
	goto T
aw:
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a1 = cC + cD
	goto ax
j:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if cN == 0 {
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	n = cP
	Z = cO * 24
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		goto k
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if cQ == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if cR != l0 {
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	if cS == 0 {
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(n+20)))
	m.StepsLeft = b - 1
	Fn344(m, l0, aa, cT)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
e:
	a5 = 24
	n = n + a5
	Z = Z - a5
	goto ay
W:
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	cL = *(*int32)(unsafe.Add(a, uint32(l+20)))
	m.StepsLeft = b - 1
	Fn357(m, cK, cL, l0)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto X
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	if a6 == 0 {
		goto h
	}
	ab = l0 + 132
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	Fn4524(m, ab, cV+a6, 0)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	o = cY
	ac = cX * 24
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		goto h
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if cZ == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(o+20)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(ad+(a7|c0)<<2)))
	if a8 == -1 {
		goto l
	}
	ae = a8 + ad
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if a9 == e {
		ag = ae
		goto m
	}
	D = ae
	E = a9
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if base.B2i32(E == 0)|base.B2i32(c1 != a7) != 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ba != c2 {
		goto n
	}
	m.StepsLeft = b - 1
	c3 = Fn10583(m, E+16, e+16, ba)
	a = m.M
	b = m.StepsLeft
	if c3 == 0 {
		ag = D
		goto m
	}
n:
	bb = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bb == -1 {
		goto l
	}
	af = bb + ad
	bc = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if bc != e {
		D = af
		E = bc
		goto aA
	}
	ag = af
m:
	bd = ag
aB:
	if bd != 0 {
		goto aC
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if c6&4 != 0 {
		goto f
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if c7 != 11 {
		goto o
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c8&-16781313 | 16777216
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+16)))
	if da&128 == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	be = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 40 <= uint32(be-ah) {
		goto aD
	}
	bf = 56
	bg = be - q
	if uint32(bg) <= uint32(bf) {
		goto aE
	}
	ai = bg
aF:
	m.StepsLeft = b - 1
	g = Fn4978(m, ai)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[14])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + ai
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 56
	r = g + 16
aG:
	base.MemoryCopy(m, r, p, int32(40))
	dc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dc | 8
	aj = r
aH:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dd != 1 {
		goto aI
	}
	m.StepsLeft = b - 1
	bh = Fn4928(m, 40)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.MemoryCopy(m, bh, aj, int32(40))
	bi = bh
aJ:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bj + 1
	bk = bj * 24
	df = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	s = bk + df
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dg&64 != 0 {
		goto aK
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = dh & -17
	di = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if di&64 == 0 {
		goto aL
	}
aM:
	dk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dk == 0 {
		dl = *(*int32)(unsafe.Add(a, uint32(e)+12))
		m.StepsLeft = b - 1
		dm = Fn4486(m, e+16, dl)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = dm
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = e
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bl
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bm = (bl | dn) << 2
	do = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	dp = *(*int32)(unsafe.Add(a, uint32(bm+do)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(dq+bm))) = bk
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = dr + 1
f:
	bn = 24
	o = o + bn
	ac = ac - bn
	goto az
l:
	bd = 0
	goto aB
aC:
	m.StepsLeft = b - 1
	c4 = Fn358(m, l0, p, e)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto f
o:
	aj = p
	goto aH
aD:
	*(*int32)(unsafe.Add(a, uint32(q))) = ah + 40
	r = ah
	goto aG
aE:
	ai = bf
	goto aF
aI:
	bi = aj
	goto aJ
aL:
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dj + 1
	goto aM
x:
	bo = 8394710
	goto y
z:
	bp = 8394719
	goto A
G:
	bq = 8569652
	goto H
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+252))
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if dN == 0 {
		goto aN
	}
aO:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if dP == 0 {
		goto aP
	}
aQ:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if dR == 0 {
		goto aR
	}
aS:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if dT == 0 {
		goto aT
	}
aU:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if dV == 0 {
		goto aV
	}
aW:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if dX == 0 {
		goto aX
	}
aY:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if dZ == 0 {
		goto aZ
	}
a0:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if d1 == 0 {
		goto a1
	}
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if d3 == 0 {
		goto a3
	}
a4:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if d5 == 0 {
		goto a5
	}
a6:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if d7 == 0 {
		goto a7
	}
a8:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if d9 == 0 {
		goto a9
	}
ba:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if eb == 0 {
		goto bb
	}
bc:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if ed == 0 {
		goto bd
	}
be:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if ef == 0 {
		goto bf
	}
bg:
	al = *(*int32)(unsafe.Add(a, uint32(d)+188))
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if eh != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = al
p:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if em != 1 {
		goto bi
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if eo != 0 {
		goto bj
	}
q:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am&16 == 0 {
		an = am
		goto r
	}
	bu = am | 64
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bu
	an = bu
r:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = an | eq&1612759296
	m.G0 = c + 96
	m.StepsLeft = b
	return
B:
	bs = 113
	goto C
E:
	dJ = *(*int32)(unsafe.Add(a, uint32(t+20)))
	dK = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn359(m, dJ, dK, l0, 0, bs)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto F
aN:
	dO = *(*int32)(unsafe.Add(a, uint32(d)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = dO
	goto aO
aP:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+200))
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = dQ
	goto aQ
aR:
	dS = *(*int32)(unsafe.Add(a, uint32(d)+204))
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = dS
	goto aS
aT:
	dU = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = dU
	goto aU
aV:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = dW
	goto aW
aX:
	dY = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = dY
	goto aY
aZ:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = d0
	goto a0
a1:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = d2
	goto a2
a3:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = d4
	goto a4
a5:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = d6
	goto a6
a7:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = d8
	goto a8
a9:
	ea = *(*int32)(unsafe.Add(a, uint32(d)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = ea
	goto ba
bb:
	ec = *(*int32)(unsafe.Add(a, uint32(d)+268))
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = ec
	goto bc
bd:
	ee = *(*int32)(unsafe.Add(a, uint32(d)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = ee
	goto be
bf:
	eg = *(*int32)(unsafe.Add(a, uint32(d)+228))
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = eg
	goto bg
bh:
	if al == 0 {
		goto p
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if ei&32 == 0 {
		goto p
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(c))) = ej
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8698055, c)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = en
	goto r
bj:
	m.StepsLeft = b - 1
	Fn360(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn521(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bL, ei, c, bM, s, ej, ek, i, t, e, aa, el, em, bN, bO, bP int32
	var bQ, en, d, ab, eo, ac, ep, ad, eq, er, es, ae, bR, et, af, bS int32
	var u, ag, bT, bU, eu, ah, ev, ew, v, bV, ai, bW, bX, ex, aj, ak int32
	var bY, w, ey, ez, eA, bZ, eB, b0, b1, b2, x, eC, eD, eE, eF, b3 int32
	var eG, eH, eI, k, al, b4, eJ, b5, am, b6, y, z, eK, b7, eL, eM int32
	var b8, an, b9, ao, A, eN, eO, ap, ca, aq, eP, ar, eQ, eR, cb, eS int32
	var as, cc, cd, ce, cf, eT, l, at, cg, eU, ch, au, ci, B, C, eV int32
	var cj, eW, eX, ck, av, cl, aw, D, eY, eZ, e0, n, cm, E, ax, cn int32
	var ay, e1, az, e2, e3, co, e4, aA, cp, cq, cr, cs, F, e5, e6, e7 int32
	var e8, ct, e9, aB, cu, G, aC, cv, cw, fa, aD, fb, fc, H, cx, aE int32
	var cy, cz, fd, aF, aG, cA, o, fe, ff, fg, cB, fh, cC, cD, cE, aH int32
	var fi, fj, fk, cF, fl, cG, cH, cI, fm, fn, fo, aI, cJ, aJ, fp, aK int32
	var fq, fr, cK, fs, aL, cL, cM, aM, aN, aO, ft, f, cN, fu, fv, aP int32
	var aQ, fw, cO, aR, cP, I, J, fx, cQ, fy, fz, cR, aS, cS, aT, K int32
	var fA, fB, aU, cT, aV, fC, aW, fD, fE, cU, fF, aX, cV, cW, cX, fG int32
	var fH, cY, L, aY, cZ, aZ, fI, a0, fJ, fK, c0, fL, c1, c2, c3, fM int32
	var c4, c5, fN, g, c6, fO, fP, a1, a2, fQ, c7, a3, c8, N, O, fR int32
	var c9, fS, fT, da, a4, db, a5, P, fU, fV, fW, fX, a6, dc, a7, fY int32
	var a8, fZ, f0, dd, f1, a9, de, df, dg, f2, dh, Q, ba, di, bb, f3 int32
	var bc, f4, f5, dj, f6, dk, dl, dm, dn, f7, do, dp, f8, h, dq, f9 int32
	var ga, bd, be, gb, dr, bf, ds, R, S, gc, dt, gd, ge, du, bg, dv int32
	var bh, T, gf, gg, gh, gi, bi, dw, bj, gj, bk, gk, gl, dx, gm, dy int32
	var bl, dz, dA, gn, dB, U, bm, dC, bn, gp, bo, gq, gr, dD, gs, dE int32
	var dF, dG, dH, gt, bp, bq, br, gu, dI, dJ, bs, gv, bt, gw, gx, gy int32
	var bu, dK, gz, gA, gB, p, bv, dL, gC, dM, bw, dN, V, W, gD, dO int32
	var gE, gF, dP, bx, dQ, by, bz, gG, bA, dR, bB, gH, bC, gI, gJ, dS int32
	var gK, dT, dU, dV, gL, gM, bD, j, gN, bE, gO, bF, gP, gQ, gR, dW int32
	var q, gS, dX, dY, dZ, bG, X, d0, d1, gT, bH, gU, gV, d2, Y, bI int32
	var d3, d4, gW, bJ, bK, r, gX, gY, gZ, d5, g0, d6, d7, d8, Z, g1 int32
	var g2, g3, d9, g4, ea, eb, ec, g5, g6, ed, g7, ee, ef, g8, eg, g9 int32
	var eh int32
	var ha, hb, hc, hd, he, hf, hg, hh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eq, ez, eD, eQ, e2, e6, ff, fj, fq, fu, fD, fJ, fO, fZ, f4, f9
	_, _, _, _, _, _, _ = gk, gq, gw, gI, gP, gY, g2
	bL = 0
	ei = m.G0
	c = ei - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	bM = c + 78
	s = c + 79
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = ek
	t = bL
	e = bL
	aa = ej
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa != 0 {
		goto x
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if l1 != 0 {
		goto y
	}
	if j == 0 {
		goto z
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ee = j
	ef = g7
A:
	g8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ee+ef)+16)) = uint8(g8)
	eg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eg != 0 {
		eh = eg
		goto B
	}
z:
	g9 = *(*int32)(unsafe.Add(a, _consts[15]))
	eh = g9
B:
	m.G0 = c + 80
	m.StepsLeft = b
	return eh
x:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if el&4 != 0 {
		goto C
	}
	em = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bN = em
	bO = t
	bP = i + 24
D:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bQ != 7 {
		goto E
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ab != 0 {
		goto F
	}
	ad = 1
G:
	m.StepsLeft = b - 1
	eq = Fn5011(m, c+40, ad, 0)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ae = ad
	bR = es
H:
	et = 35
	*(*uint8)(unsafe.Add(a, uint32(ae+bR+15))) = uint8(et)
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ae
	if e < 0 {
		goto I
	}
	ew = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(ew)
	v = e
	bV = s
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = bV - 1
	bW = 10
	bX = base.I32_div_u_s(v, bW)
	ex = v - bX*bW | 48
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(ex)
	if 9 < uint32(v) {
		v = bX
		bV = ai
		goto J
	}
	aj = ai
K:
	ak = s - aj
	bY = *(*int32)(unsafe.Add(a, uint32(af)+12))
	w = ak + bY
	ey = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(ey) <= uint32(w) {
		goto L
	}
	b0 = bY
	b1 = af
M:
	if ak != 0 {
		goto N
	}
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = w
	x = w + 1
	eC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(eC) <= uint32(x) {
		goto P
	}
	b3 = b2
Q:
	eG = 32
	*(*uint8)(unsafe.Add(a, uint32(b3+x+15))) = uint8(eG)
	eH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = x
	eI = *(*int32)(unsafe.Add(a, _consts[16]))
	k = *(*int32)(unsafe.Add(a, uint32(eI)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(al+(b4|eJ)<<2)))
	if b5 == -1 {
		goto b
	}
	am = b5 + al
	b6 = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if b6 == k {
		ao = am
		goto c
	}
	y = am
	z = b6
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if base.B2i32(z == 0)|base.B2i32(eK != b4) != 0 {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if b7 != eL {
		goto d
	}
	m.StepsLeft = b - 1
	eM = Fn10583(m, z+16, k+16, b7)
	a = m.M
	b = m.StepsLeft
	if eM == 0 {
		ao = y
		goto c
	}
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if b8 == -1 {
		goto b
	}
	an = b8 + al
	b9 = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if b9 != k {
		y = an
		z = b9
		goto R
	}
	ao = an
c:
	A = ao
S:
	if A != 0 {
		goto T
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aI == 0 {
		goto U
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = cJ + 21
	fp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aJ) < uint32(fp) {
		aL = aI
		cL = aJ
		cM = cJ
		goto V
	}
	aK = aJ
W:
	m.StepsLeft = b - 1
	fq = Fn5011(m, c+40, aK, 0)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fs = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	aL = cK
	cL = aK
	cM = fs
V:
	aM = aL + cM
	hc = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(aM)+29)) = hc
	hd = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = hd
	he = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = he
	aN = aL
	aO = cL
e:
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = aO
	ft = *(*int32)(unsafe.Add(a, _consts[16]))
	f = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cN == 0 {
		goto X
	}
	aP = cN
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(aQ+(fw|aP)<<2)))
	if cO == -1 {
		goto f
	}
	aR = cO + aQ
	cP = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if cP == f {
		aT = aR
		goto g
	}
	I = aR
	J = cP
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if base.B2i32(J == 0)|base.B2i32(fx != aP) != 0 {
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cQ != fy {
		goto h
	}
	m.StepsLeft = b - 1
	fz = Fn10583(m, J+16, f+16, cQ)
	a = m.M
	b = m.StepsLeft
	if fz == 0 {
		aT = I
		goto g
	}
h:
	cR = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if cR == -1 {
		goto f
	}
	aS = cR + aQ
	cS = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if cS != f {
		I = aS
		J = cS
		goto Z
	}
	aT = aS
g:
	K = aT
aa:
	if K != 0 {
		goto ab
	}
ac:
	fN = *(*int32)(unsafe.Add(a, _consts[16]))
	g = *(*int32)(unsafe.Add(a, uint32(fN)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c6 == 0 {
		goto ad
	}
	a1 = c6
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(a2+(fQ|a1)<<2)))
	if c7 == -1 {
		goto i
	}
	a3 = c7 + a2
	c8 = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	if c8 == g {
		a5 = a3
		goto j
	}
	N = a3
	O = c8
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if base.B2i32(O == 0)|base.B2i32(fR != a1) != 0 {
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c9 != fS {
		goto k
	}
	m.StepsLeft = b - 1
	fT = Fn10583(m, O+16, g+16, c9)
	a = m.M
	b = m.StepsLeft
	if fT == 0 {
		a5 = N
		goto j
	}
k:
	da = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if da == -1 {
		goto i
	}
	a4 = da + a2
	db = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	if db != g {
		N = a4
		O = db
		goto af
	}
	a5 = a4
j:
	P = a5
ag:
	if P != 0 {
		goto ah
	}
ai:
	f8 = *(*int32)(unsafe.Add(a, _consts[16]))
	h = *(*int32)(unsafe.Add(a, uint32(f8)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dq == 0 {
		goto aj
	}
	bd = dq
ak:
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(be+(gb|bd)<<2)))
	if dr == -1 {
		goto l
	}
	bf = dr + be
	ds = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if ds == h {
		bh = bf
		goto m
	}
	R = bf
	S = ds
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if base.B2i32(S == 0)|base.B2i32(gc != bd) != 0 {
		goto n
	}
	dt = *(*int32)(unsafe.Add(a, uint32(S)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dt != gd {
		goto n
	}
	m.StepsLeft = b - 1
	ge = Fn10583(m, S+16, h+16, dt)
	a = m.M
	b = m.StepsLeft
	if ge == 0 {
		bh = R
		goto m
	}
n:
	du = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if du == -1 {
		goto l
	}
	bg = du + be
	dv = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if dv != h {
		R = bg
		S = dv
		goto al
	}
	bh = bg
m:
	T = bh
am:
	if T != 0 {
		goto an
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if br == 0 {
		goto ao
	}
	gu = *(*int32)(unsafe.Add(a, uint32(br)+12))
	dI = gu
	dJ = br
ap:
	bs = dI + 1
	gv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(bs) < uint32(gv) {
		bu = bs
		dK = dJ
		goto aq
	}
	bt = bs
ar:
	m.StepsLeft = b - 1
	gw = Fn5011(m, c+40, bt, 0)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bu = bt
	dK = gy
aq:
	gz = 40
	*(*uint8)(unsafe.Add(a, uint32(bu+dK+15))) = uint8(gz)
	gA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(gA)+12)) = bu
	gB = *(*int32)(unsafe.Add(a, _consts[16]))
	p = *(*int32)(unsafe.Add(a, uint32(gB)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bv+(dL|gC)<<2)))
	if dM == -1 {
		goto o
	}
	bw = dM + bv
	dN = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	if dN == p {
		by = bw
		goto p
	}
	V = bw
	W = dN
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if base.B2i32(W == 0)|base.B2i32(gD != dL) != 0 {
		goto q
	}
	dO = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if dO != gE {
		goto q
	}
	m.StepsLeft = b - 1
	gF = Fn10583(m, W+16, p+16, dO)
	a = m.M
	b = m.StepsLeft
	if gF == 0 {
		by = V
		goto p
	}
q:
	dP = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if dP == -1 {
		goto o
	}
	bx = dP + bv
	dQ = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	if dQ != p {
		V = bx
		W = dQ
		goto as
	}
	by = bx
p:
	bz = by
at:
	if bz != 0 {
		goto au
	}
av:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bA == 0 {
		goto aw
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bB = dR + 2
	gH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(bB) < uint32(gH) {
		dT = bA
		dU = bB
		dV = dR
		goto ax
	}
	bC = bB
ay:
	m.StepsLeft = b - 1
	gI = Fn5011(m, c+40, bC, 0)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gK = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	dT = dS
	dU = bC
	dV = gK
ax:
	gL = 2601
	*(*uint16)(unsafe.Add(a, uint32(dT+dV)+16)) = uint16(gL)
	gM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(gM)+12)) = dU
	bD = e + 1
r:
	i = bP
	t = bO
	e = bD
	aa = aa - 1
	goto w
C:
	bN = t
	bO = t + 1
	bP = i + 16
	goto D
E:
	if bQ == 0 {
		bD = e
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8402390, c)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en == 0 {
		bD = e
		goto r
	}
a:
	m.StepsLeft = b
	return 0
F:
	eo = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = eo + 1
	ep = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(ac) < uint32(ep) {
		ae = ac
		bR = ab
		goto H
	}
	ad = ac
	goto G
I:
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(bS)
	u = bS - e
	ag = bM
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = 10
	bU = base.I32_div_u_s(u, bT)
	eu = u - bU*bT | 48
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(eu)
	ah = ag - 1
	if 9 < uint32(u) {
		u = bU
		ag = ah
		goto az
	}
	ev = 45
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ev)
	aj = ah
	goto K
L:
	m.StepsLeft = b - 1
	ez = Fn5011(m, c+40, w, 0)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eB = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = eB
	b1 = bZ
	goto M
N:
	base.MemoryCopy(m, b0+b1+16, aj, ak)
	goto O
P:
	m.StepsLeft = b - 1
	eD = Fn5011(m, c+40, x, 0)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b3 = eF
	goto Q
b:
	A = 0
	goto S
T:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if eN != 6 {
		goto aA
	}
	cf = 0
	eT = *(*int32)(unsafe.Add(a, _consts[16]))
	l = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(at+(cg|eU)<<2)))
	if ch == -1 {
		goto s
	}
	au = ch + at
	ci = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if ci == l {
		aw = au
		goto t
	}
	B = au
	C = ci
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if base.B2i32(C == 0)|base.B2i32(eV != cg) != 0 {
		goto u
	}
	cj = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cj != eW {
		goto u
	}
	m.StepsLeft = b - 1
	eX = Fn10583(m, C+16, l+16, cj)
	a = m.M
	b = m.StepsLeft
	if eX == 0 {
		aw = B
		goto t
	}
u:
	ck = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ck == -1 {
		goto s
	}
	av = ck + at
	cl = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if cl != l {
		B = av
		C = cl
		goto aB
	}
	aw = av
t:
	D = aw
aC:
	if D == 0 {
		n = cf
		goto v
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if eY == 4 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8412478, 0)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	n = cf
v:
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	E = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ax != 0 {
		goto aE
	}
	az = E
aF:
	m.StepsLeft = b - 1
	e2 = Fn5011(m, c+40, az, 0)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e4 = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aA = az
	cp = co
	cq = e4
aG:
	if E != 0 {
		goto aH
	}
aI:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = aA
	F = aA + 1
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(e5) <= uint32(F) {
		goto aJ
	}
	ct = cs
aK:
	e9 = 40
	*(*uint8)(unsafe.Add(a, uint32(ct+F+15))) = uint8(e9)
	aB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = F
	if n < 0 {
		goto aL
	}
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(fc)
	H = n
	cx = s
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = cx - 1
	cy = 10
	cz = base.I32_div_u_s(H, cy)
	fd = H - cz*cy | 48
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(fd)
	if 9 < uint32(H) {
		H = cz
		cx = aE
		goto aM
	}
	aF = aE
aN:
	aG = s - aF
	cA = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	o = aG + cA
	fe = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(fe) <= uint32(o) {
		goto aO
	}
	cC = cA
	cD = aB
aP:
	if aG != 0 {
		goto aQ
	}
aR:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = o
	aH = o + 3
	fi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(fi) <= uint32(aH) {
		goto aS
	}
	cG = cE
	cH = o
aT:
	cI = cG + cH
	fm = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint8)(unsafe.Add(a, uint32(cI)+18)) = uint8(fm)
	fn = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(cI)+16)) = uint16(fn)
	fo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aN = fo
	aO = aH
	goto e
aA:
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8525969, 0)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ap == 0 {
		goto aU
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = ca + 16
	eP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aq) < uint32(eP) {
		as = ap
		cc = aq
		cd = ca
		goto aV
	}
	ar = aq
aW:
	m.StepsLeft = b - 1
	eQ = Fn5011(m, c+40, ar, 0)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eS = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	as = cb
	cc = ar
	cd = eS
aV:
	ce = as + cd
	ha = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(ce)+24)) = ha
	hb = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(ce)+16)) = hb
	aN = as
	aO = cc
	goto e
aU:
	ar = 16
	goto aW
s:
	D = 0
	goto aC
aD:
	eZ = *(*int32)(unsafe.Add(a, uint32(D)))
	n = eZ
	goto v
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = cn + E
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(ay) < uint32(e1) {
		aA = ay
		cp = ax
		cq = cn
		goto aG
	}
	az = ay
	goto aF
aH:
	cr = 16
	base.MemoryCopy(m, cp+cq+cr, cm+cr, E)
	goto aI
aJ:
	m.StepsLeft = b - 1
	e6 = Fn5011(m, c+40, F, 0)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ct = e8
	goto aK
aL:
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(cu)
	G = cu - n
	aC = bM
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = 10
	cw = base.I32_div_u_s(G, cv)
	fa = G - cw*cv | 48
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(fa)
	aD = aC - 1
	if 9 < uint32(G) {
		G = cw
		aC = aD
		goto aX
	}
	fb = 45
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(fb)
	aF = aD
	goto aN
aO:
	m.StepsLeft = b - 1
	ff = Fn5011(m, c+40, o, 0)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fh = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	cC = fh
	cD = cB
	goto aP
aQ:
	base.MemoryCopy(m, cC+cD+16, aF, aG)
	goto aR
aS:
	m.StepsLeft = b - 1
	fj = Fn5011(m, c+40, aH, 0)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fl = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	cG = cF
	cH = fl
	goto aT
U:
	aK = 21
	goto W
X:
	m.StepsLeft = b - 1
	fu = Fn4485(m, f)
	a = m.M
	b = m.StepsLeft
	fv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aP = fv
	goto Y
f:
	K = 0
	goto aa
ab:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if fA != 6 {
		goto aY
	}
	fH = *(*int32)(unsafe.Add(a, uint32(K)))
	cY = fH + 16
	m.StepsLeft = b - 1
	L = Fn10596(m, cY)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aY != 0 {
		goto aZ
	}
	a0 = L
a0:
	m.StepsLeft = b - 1
	fJ = Fn5011(m, c+40, a0, 0)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fL = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	c1 = a0
	c2 = c0
	c3 = fL
a1:
	if L != 0 {
		goto a2
	}
a3:
	fM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c4 = fM
	c5 = c1
a4:
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = c5
	goto ac
aY:
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8525937, 0)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aU == 0 {
		goto a5
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = cT + 9
	fC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aV) < uint32(fC) {
		aX = aU
		cV = aV
		cW = cT
		goto a6
	}
	aW = aV
a7:
	m.StepsLeft = b - 1
	fD = Fn5011(m, c+40, aW, 0)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fF = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	aX = cU
	cV = aW
	cW = fF
a6:
	cX = aX + cW
	fG = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(cX)+24)) = uint8(fG)
	hf = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(cX)+16)) = hf
	c4 = aX
	c5 = cV
	goto a4
a5:
	aW = 9
	goto a7
aZ:
	cZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = cZ + L
	fI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aZ) < uint32(fI) {
		c1 = aZ
		c2 = aY
		c3 = cZ
		goto a1
	}
	a0 = aZ
	goto a0
a2:
	base.MemoryCopy(m, c2+c3+16, cY, L)
	goto a3
ad:
	m.StepsLeft = b - 1
	fO = Fn4485(m, g)
	a = m.M
	b = m.StepsLeft
	fP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = fP
	goto ae
i:
	P = 0
	goto ag
ah:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if fU != 6 {
		goto a8
	}
	dh = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ba != 0 {
		goto a9
	}
	bc = Q
ba:
	m.StepsLeft = b - 1
	f4 = Fn5011(m, c+40, bc, 0)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f6 = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	dk = bc
	dl = dj
	dm = f6
bb:
	if Q != 0 {
		goto bc
	}
bd:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	do = f7
	dp = dk
be:
	*(*int32)(unsafe.Add(a, uint32(do)+12)) = dp
	goto ai
a8:
	fV = *(*int32)(unsafe.Add(a, _consts[16]))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fW
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8525995, c+32)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a6 == 0 {
		goto bf
	}
	dc = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = dc + 9
	fY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(a7) < uint32(fY) {
		a9 = a6
		de = a7
		df = dc
		goto bg
	}
	a8 = a7
bh:
	m.StepsLeft = b - 1
	fZ = Fn5011(m, c+40, a8, 0)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f1 = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	a9 = dd
	de = a8
	df = f1
bg:
	dg = a9 + df
	f2 = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(dg)+24)) = uint8(f2)
	hg = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(dg)+16)) = hg
	do = a9
	dp = de
	goto be
bf:
	a8 = 9
	goto bh
a9:
	di = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = di + Q
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(bb) < uint32(f3) {
		dk = bb
		dl = ba
		dm = di
		goto bb
	}
	bc = bb
	goto ba
bc:
	dn = 16
	base.MemoryCopy(m, dl+dm+dn, dh+dn, Q)
	goto bd
aj:
	m.StepsLeft = b - 1
	f9 = Fn4485(m, h)
	a = m.M
	b = m.StepsLeft
	ga = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bd = ga
	goto ak
l:
	T = 0
	goto am
an:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if gf != 6 {
		goto bi
	}
	dB = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bm != 0 {
		goto bj
	}
	bo = U
bk:
	m.StepsLeft = b - 1
	gq = Fn5011(m, c+40, bo, 0)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gs = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	dE = bo
	dF = dD
	dG = gs
bl:
	if U != 0 {
		goto bm
	}
bn:
	gt = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bp = dE
	bq = gt
bo:
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = bp
	dI = bp
	dJ = bq
	goto ap
bi:
	gg = *(*int32)(unsafe.Add(a, _consts[16]))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gh
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8525995, c+16)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bi == 0 {
		goto bp
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = dw + 9
	gj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(bj) < uint32(gj) {
		dy = bj
		bl = bi
		dz = dw
		goto bq
	}
	bk = bj
br:
	m.StepsLeft = b - 1
	gk = Fn5011(m, c+40, bk, 0)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gm = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	dy = bk
	bl = dx
	dz = gm
bq:
	dA = bl + dz
	gn = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(dA)+24)) = uint8(gn)
	hh = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(dA)+16)) = hh
	bp = dy
	bq = bl
	goto bo
bp:
	bk = 9
	goto br
bj:
	dC = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bn = dC + U
	gp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(bn) < uint32(gp) {
		dE = bn
		dF = bm
		dG = dC
		goto bl
	}
	bo = bn
	goto bk
bm:
	dH = 16
	base.MemoryCopy(m, dF+dG+dH, dB+dH, U)
	goto bn
ao:
	bt = 1
	goto ar
o:
	bz = 0
	goto at
au:
	m.StepsLeft = b - 1
	Fn519(m, bz, c+40)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	goto av
aw:
	bC = 2
	goto ay
y:
	if j == 0 {
		goto bs
	}
	gN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bE = gN + 1
	gO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(bE) < uint32(gO) {
		dW = j
		q = bE
		goto bt
	}
	bF = bE
bu:
	m.StepsLeft = b - 1
	gP = Fn5011(m, c+40, bF, 0)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dW = gR
	q = bF
bt:
	gS = 35
	*(*uint8)(unsafe.Add(a, uint32(dW+q+15))) = uint8(gS)
	dX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = q
	dY = c + 79
	if e < 0 {
		goto bv
	}
	gV = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(gV)
	d2 = dY
	Y = e
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = d2 - 1
	d3 = 10
	d4 = base.I32_div_u_s(Y, d3)
	gW = Y - d4*d3 | 48
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(gW)
	if 9 < uint32(Y) {
		d2 = bI
		Y = d4
		goto bw
	}
	bJ = bI
bx:
	bK = dY - bJ
	r = bK + q
	gX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(gX) <= uint32(r) {
		goto by
	}
	d6 = dX
	d7 = q
bz:
	if bK != 0 {
		goto bA
	}
bB:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(d8)+12)) = r
	Z = r + 7
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(g1) <= uint32(Z) {
		goto bC
	}
	ea = d8
	eb = r
bD:
	ec = ea + eb
	g5 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(ec)+19)) = g5
	g6 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(ec)+16)) = g6
	ed = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(ed)+12)) = Z
	ee = ed
	ef = Z
	goto A
bs:
	bF = 1
	goto bu
bv:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(dZ)
	bG = c + 78
	X = dZ - e
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = 10
	d1 = base.I32_div_u_s(X, d0)
	gT = X - d1*d0 | 48
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(gT)
	bH = bG - 1
	if 9 < uint32(X) {
		bG = bH
		X = d1
		goto bE
	}
	gU = 45
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(gU)
	bJ = bH
	goto bx
by:
	m.StepsLeft = b - 1
	gY = Fn5011(m, c+40, r, 0)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g0 = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	d6 = d5
	d7 = g0
	goto bz
bA:
	base.MemoryCopy(m, d6+d7+16, bJ, bK)
	goto bB
bC:
	m.StepsLeft = b - 1
	g2 = Fn5011(m, c+40, Z, 0)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g4 = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	ea = d9
	eb = g4
	goto bD
}
func Fn705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ce, n, aC, ah, D, r, w, x, E, F, aD, cf, cg, aE, ch int32
	var K, L, N, O, P, Q, G, ci, aF, V, H, cj, aG, aH, ai, aI int32
	var ck, aJ, cl, aK, cm, cn, W, aL, g, k, h, l, co, aj, cp, X int32
	var Y, aM, aN, aO, ak, i, cq, y, aP, I, cr, cs, c, aQ, o, d int32
	var aR, J, e, z, R, aS, f, aT, Z, ct, S, cu, cv, cw, cx, cy int32
	var q, j, aU, cz, cA, cB, cC, cD, aV, aW, cE, cF, cG, aX, cH, cI int32
	var aY, aZ, a0, cJ, a1, cK, a2, cL, a3, cM, a4, a5, cN, a6, aa, cO int32
	var a7, cP, cQ, a8, a9, al, cR, am, an, cS, cT, ba, bb, cU, bc, bd int32
	var be, cV, bf, bg, cW, bh, cX, cY, bi, cZ, bj, bk, bl, bm, bn, ao int32
	var bo, bp, bq, ap, c0, T, U, br, c1, c2, bs, c3, c4, c5, c6, c7 int32
	var c8, bt, bu, bv, bw, bx, by, bz, u, c9, da, ab, db, bA, bB, aq int32
	var ar, bC, bD, dc, dd, bE, ac, bF, ad, bG, de, df, bH, bI, A, dg int32
	var dh, di, bJ, bK, dj, bL, as, dk, dl, dm, dn, bM, ae, bN, do, dp int32
	var bO, dq, B, dr, ds, bP, bQ, at, au, bR, bS, dt, du, bT, af, bU int32
	var ag, bV, dv, bW, bX, av, dw, aw, bY, dx, dy, bZ, dz, ax, dA, dB int32
	var b0, b1, dC, b2, dD, dE, b3, dF, b4, dG, dH, b5, b6, dI, dJ, b7 int32
	var s, b8, b9, p, dK, v, dL, dM, dN, dO, dP, dQ, dR, dS, dT, ay int32
	var dU, az, ca, cb, aA, dV, cc, dW, dX, t int32
	var aB, dY, cd float64
	_, _ = do, dI
	C = 0
	ce = m.G0
	n = ce - 80
	m.G0 = n
	aC = *(*int32)(unsafe.Add(a, _consts[28]))
	ah = l1
	D = C
	r = C
	w = C
	x = C
	E = C
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	switch F - 90 {
	case 0, 7, 8, 10, 12, 14, 18, 20, 21, 22, 24, 25, 32:
		goto I
	case 1, 2, 3, 4, 5, 6, 9, 11, 13, 15, 16, 17, 19, 23, 26, 27, 28, 29, 30, 31, 33:
		goto j
	case 34:
		goto J
	default:
	}
	aD = F - 65
	if base.B2i32(18 < uint32(aD))|base.B2i32(int32(1)<<(uint(aD)%32)&313509 == 0) != 0 {
		goto K
	}
I:
	K = D
	L = r + 1
	N = w
	O = x
	P = E
h:
	ah = ah + 1
	D = K
	r = L
	w = N
	x = O
	E = P
	goto H
d:
	m.G0 = n + 80
	m.StepsLeft = b
	return t
L:
	m.StepsLeft = b - 1
	Fn706(m, 8579019)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Q = -1
	if E != 0 {
		goto N
	}
	G = r
O:
	ci = base.B2i32(uint32(l0) < uint32(G))
	aF = x & 1
	if aF != 0 {
		goto P
	}
	V = r
Q:
	if base.B2i32(ci == 0)&base.B2i32(uint32(l0) <= uint32(V)) == 0 {
		goto R
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	if uint32(l0) <= uint32(cn) {
		goto S
	}
	m.StepsLeft = b - 1
	Fn706(m, 8524570)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	goto M
U:
	if x&1 != 0 {
		goto L
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+27)))
	if cg&8 == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn10742(m, 8432352)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	t = -1
	goto d
j:
	m.StepsLeft = b - 1
	Fn706(m, 8438383)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	switch F - 42 {
	case 0, 1:
		goto U
	case 2, 3, 4:
		goto j
	case 5:
		K = D
		L = r
		N = w
		O = x
		P = E
		goto h
	default:
	}
	if F == 33 {
		K = D
		L = r
		N = w
		O = x
		P = E
		goto h
	}
	if F == 0 {
		goto T
	}
	goto j
J:
	K = r
	L = r
	N = w
	O = x
	P = 1
	goto h
a:
	m.StepsLeft = b
	return 0
V:
	aE = r + base.B2i32(F == 43)
	K = D
	L = aE
	N = aE
	O = 1
	P = E
	goto h
N:
	G = D
	goto O
P:
	V = -1
	goto Q
R:
	if l3&2 != 0 {
		t = Q
		goto d
	}
	m.StepsLeft = b - 1
	H = Fn3192(m)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n+16))) = l0
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if uint32(l0) < uint32(G) {
		goto W
	}
	aG = 8404636
X:
	if V == G {
		goto Y
	}
	aH = aG
Z:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aH
	if uint32(l0) < uint32(G) {
		goto aa
	}
	ai = V
ab:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ai
	if ai == 1 {
		goto ac
	}
	aI = 8461380
ad:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aI
	m.StepsLeft = b - 1
	Fn4473(m, 8500200, n)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if aJ&64 != 0 {
		t = Q
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	aK = cl - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = aK
	if aK != 0 {
		t = Q
		goto d
	}
	if aJ&128 != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn4930(m, H)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	t = Q
	goto d
W:
	aG = 8408348
	goto X
Y:
	aH = 8394277
	goto Z
aa:
	ai = G
	goto ab
ac:
	aI = 8762000
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn10608(m, H)
	a = m.M
	b = m.StepsLeft
	t = Q
	goto d
S:
	if aF != 0 {
		goto af
	}
	W = w
ag:
	aL = 0
	g = l0
	k = l1
	h = aL
	l = C
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		t = aL
		goto d
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aj = k + base.B2i32(co == 124)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cp&254 == 42 {
		goto ah
	}
	ak = aj
	i = l
ai:
	cq = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	aP = cq + h<<4
	I = aP + 48
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aP+56))))
	if cr == 10 {
		goto aj
	}
	c = I
ak:
	aQ = 1
	o = g - aQ
	d = h + aQ
	aR = 0
	J = ak
	e = aR
	z = I
	R = aR
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 1
	f = J + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aT == 33 {
		J = f
		e = aS
		goto g
	}
	if aT == 47 {
		goto al
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	switch y - 97 {
	case 0:
		goto q
	case 1:
		goto am
	case 2, 4, 6, 8, 9, 10, 12, 16, 19, 20, 21, 22, 23, 24:
		goto i
	case 3:
		goto an
	case 5:
		goto r
	case 7:
		goto s
	case 11:
		goto ao
	case 13:
		goto ap
	case 14:
		goto aq
	case 15:
		goto ar
	case 17:
		goto as
	case 18:
		goto at
	case 25:
		goto au
	default:
	}
	switch y - 65 {
	case 0:
		goto q
	case 1, 3, 4, 6:
		goto i
	case 2:
		goto av
	case 5:
		goto r
	case 7:
		goto s
	default:
	}
	switch y - 80 {
	case 0:
		goto aw
	case 1, 2:
		goto i
	case 3:
		goto ax
	default:
	}
	bz = 8
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + bz
	u = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if c9 == bz {
		goto ay
	}
az:
	if e&1 != 0 {
		goto aA
	}
aB:
	if u != 0 {
		goto aC
	}
aD:
	if e&1 != 0 {
		goto aE
	}
	bH = 18
aF:
	p = bH
c:
	dK = *(*int32)(unsafe.Add(a, _consts[29]))
	if dK != 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if l3&2 != 0 {
		goto aG
	}
	if v == 0 {
		goto f
	}
	switch p - 12 {
	case 0:
		goto aH
	case 1:
		goto aI
	case 2, 3, 4, 5:
		goto i
	case 6:
		goto aJ
	case 7:
		goto aK
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = v
	m.StepsLeft = b - 1
	Fn678(m, d, 8461360, n+32)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)+76))
	m.StepsLeft = b - 1
	Fn4930(m, dP)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn677(m, d, p, I)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
k:
	ay = -1
	if i == 0 {
		t = ay
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(i)))
	if dU == 0 {
		t = ay
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	t = ay
	goto d
af:
	W = r - w
	goto ag
t:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cc
	g = o
	k = f
	h = d
	l = i
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(j))) = aA + 16
	dV = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	cc = dV
	goto t
v:
	ca = 0
	if e&base.B2i32(az == ca) == ca {
		aA = az
		goto u
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	cc = cb
	goto t
aG:
	if base.B2i32(v == 0)|base.B2i32(4294967293 < uint32(p-20)) != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4930(m, v)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto k
aJ:
	m.StepsLeft = b - 1
	Fn675(m, d, v, I)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto f
i:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if e&1 != 0 {
		goto aL
	}
	b9 = 16
aM:
	p = b9
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(cM))) = b8
	g = o
	k = f
	h = d
	l = i
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	g = o
	k = f
	h = d
	l = i
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	g = o
	k = f
	h = d
	l = i
	goto b
y:
	dG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = dH
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = dG
	b5 = e & 1
	if b5 != 0 {
		goto aN
	}
	b6 = 8762000
aO:
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = b6
	m.StepsLeft = b - 1
	dI = Fn4445(m, n+76, 0, 8501053, n - -64)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if b5 != 0 {
		goto aP
	}
	b7 = 30
aQ:
	p = b7
	goto c
z:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = b4
	b8 = b4
	goto x
aR:
	b3 = g - W
	*(*int32)(unsafe.Add(a, uint32(aN))) = b3
	dF = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(Y))) = dF + h<<4 + 48
	g = W
	k = aM
	h = b3 + h
	l = Y
	goto b
ah:
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = X + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = X + 8
	aM = aj + 1
	aN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if g != W {
		goto aR
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	ak = aM
	i = Y
	goto ai
aj:
	cs = *(*int32)(unsafe.Add(a, uint32(I)))
	c = cs + 8
	goto ak
al:
	Z = 1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ct != 7 {
		J = f
		z = c
		R = Z
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(cu) < 2 {
		J = f
		z = c
		R = Z
		goto g
	}
	m.StepsLeft = b - 1
	cv = Fn4533(m, S)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if cx&64 != 0 {
		J = f
		z = c
		R = Z
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = cy - 1
	J = f
	z = c
	R = Z
	goto g
A:
	m.StepsLeft = b - 1
	dD = Fn696(m, c, j, d)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD != 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	p = e & 1
	goto c
aS:
	m.StepsLeft = b - 1
	b1 = Fn689(m, c, d)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	if e&1 != 0 {
		goto aT
	}
	b2 = 4
aU:
	p = b2
	goto c
aV:
	m.StepsLeft = b - 1
	dA = Fn700(m, c, j, d)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	if e&1 != 0 {
		goto aW
	}
	b0 = 22
aX:
	p = b0
	goto c
au:
	if e&1 == 0 {
		ax = z
		goto B
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if dz != 1 {
		ax = z
		goto B
	}
	ax = 0
B:
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	g = o
	k = f
	h = d
	l = i
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 8
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if e&1 == 0 {
		goto C
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dw != 1 {
		goto C
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = aw
	if y != 102 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
aY:
	m.StepsLeft = b - 1
	Fn708(m, av)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	g = o
	k = f
	h = d
	l = i
	goto b
av:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(bI == 1)&e != 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	switch bI - 6 {
	case 0:
		goto D
	default:
	case 2:
		goto aZ
	}
a0:
	di = *(*int32)(unsafe.Add(a, _consts[29]))
	if di == 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if e&1 != 0 {
		goto a3
	}
	bO = 30
a4:
	p = bO
	goto c
aq:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bv == 8 {
		s = c
		goto e
	}
	bw = 0
	bx = 1
	if (e^-1|base.B2i32(bv != bx))&bx == bw {
		s = bw
		goto e
	}
	if e&1 != 0 {
		goto a5
	}
	by = 18
a6:
	p = by
	goto c
s:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ap == 7 {
		goto a7
	}
	if base.B2i32(y != 72)|base.B2i32(ap != 8) == 0 {
		goto a8
	}
	bt = 1
	if (e^-1|base.B2i32(ap != bt))&bt == 0 {
		goto l
	}
	if e&1 != 0 {
		goto a9
	}
	bu = 6
ba:
	p = bu
	goto c
q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(ao == 7)|base.B2i32(y == 65)&base.B2i32(ao == 8) != 0 {
		s = c
		goto e
	}
	bo = 0
	bp = 1
	if (e^-1|base.B2i32(ao != bp))&bp == bo {
		s = bo
		goto e
	}
	if e&1 != 0 {
		goto bb
	}
	bq = 6
bc:
	p = bq
	goto c
as:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bk == 9 {
		s = c
		goto e
	}
	bl = 0
	bm = 1
	if (e^-1|base.B2i32(bk != bm))&bm == bl {
		s = bl
		goto e
	}
	if e&1 != 0 {
		goto bd
	}
	bn = 14
be:
	p = bn
	goto c
am:
	if e&1 != 0 {
		goto bf
	}
	bf = 0
bg:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch bg - 2 {
	case 0:
		goto bh
	case 1:
		goto bi
	default:
	}
	bh = 1
	if (e^-1|base.B2i32(bg != bh))&bh != 0 {
		goto bj
	}
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(cX)
bh:
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(cY)
	g = o
	k = f
	h = d
	l = i
	goto b
ax:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bb == 6 {
		goto bk
	}
	bc = 1
	if (e^-1|base.B2i32(bb != bc))&bc != 0 {
		goto aS
	}
	bd = 0
bl:
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	g = o
	k = f
	h = d
	l = i
	goto b
aw:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a8 != 6 {
		goto bm
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am == 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	an = am
bn:
	cS = *(*int32)(unsafe.Add(a, uint32(an)+12))
	m.StepsLeft = b - 1
	cT = Fn10596(m, an+16)
	a = m.M
	b = m.StepsLeft
	if cS == cT {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
bo:
	if e&1 != 0 {
		goto bp
	}
	ba = 16
bq:
	p = ba
	goto c
ar:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 8
	cM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a4 != 6 {
		goto br
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6 == 0 {
		goto z
	}
	aa = a6
bs:
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	a7 = aa + 16
	m.StepsLeft = b - 1
	cP = Fn10596(m, a7)
	a = m.M
	b = m.StepsLeft
	if cO != cP {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	b8 = cQ
	goto x
at:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 8
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a1 == 6 {
		goto bt
	}
	if e&base.B2i32(a1 == 1) != 0 {
		az = 0
		goto v
	}
	m.StepsLeft = b - 1
	a2 = Fn689(m, c, d)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if a2 != 0 {
		aA = a2
		goto u
	}
	if e&1 != 0 {
		goto bu
	}
	a3 = 4
bv:
	p = a3
	goto c
ap:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aY&254 == 4 {
		goto bw
	}
	aZ = 1
	if (e^-1|base.B2i32(aY != aZ))&aZ != 0 {
		goto aV
	}
	a0 = 0
bx:
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	g = o
	k = f
	h = d
	l = i
	goto b
an:
	if e&1 != 0 {
		goto by
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cG == 5 {
		goto E
	}
	aX = 20
bz:
	m.StepsLeft = b - 1
	aB = Fn699(m, c, d)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(j))) = aB
	if base.F64_eq(aB, aB) != 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	p = aX
	goto c
ao:
	if e&1 != 0 {
		goto bA
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cB != 4 {
		goto A
	}
bB:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = cC
bC:
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	g = o
	k = f
	h = d
	l = i
	goto b
bD:
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(cD)
	aV = 0
	goto bC
bA:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 8
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(cz)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch cA - 1 {
	case 0:
		goto bD
	default:
		goto A
	case 3:
		goto bB
	}
F:
	*(*float64)(unsafe.Add(a, uint32(j))) = cd
	g = o
	k = f
	h = d
	l = i
	goto b
bE:
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(cI)
	cd = float64(0)
	goto F
E:
	dY = *(*float64)(unsafe.Add(a, uint32(c)))
	cd = dY
	goto F
by:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 8
	aW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(cE)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch cF - 1 {
	case 0:
		goto bE
	default:
		aX = 21
		goto bz
	case 4:
		goto E
	}
bw:
	a0 = c
	goto bx
bt:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	az = cK
	goto v
bu:
	a3 = 5
	goto bv
br:
	if e&base.B2i32(a4 == 1) != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	a5 = Fn689(m, c, d)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if a5 != 0 {
		aa = a5
		goto bs
	}
	goto w
bm:
	a9 = 1
	if (e^-1|base.B2i32(a8 != a9))&a9 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	al = Fn689(m, c, d)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		an = al
		goto bn
	}
	goto bo
bp:
	ba = 17
	goto bq
bk:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = cU
	goto bl
bf:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 8
	be = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(cV)
	bf = be
	goto bg
bj:
	m.StepsLeft = b - 1
	bi = Fn693(m, c, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if bi != 2 {
		goto bF
	}
	if e&1 != 0 {
		goto bG
	}
	bj = 2
bH:
	p = bj
	goto c
bi:
	cW = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(cW)
	g = o
	k = f
	h = d
	l = i
	goto b
bF:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(base.B2i32(bi != 0))
	g = o
	k = f
	h = d
	l = i
	goto b
bG:
	bj = 3
	goto bH
bd:
	bn = 15
	goto be
bb:
	bq = 7
	goto bc
a7:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c0
	g = o
	k = f
	h = d
	l = i
	goto b
a8:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if R == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if U == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(br) < 2 {
		goto m
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if c1&64 != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = br - 1
	c2 = *(*int32)(unsafe.Add(a, uint32(T)+24))
	bs = c2
bJ:
	m.StepsLeft = b - 1
	c3 = Fn4533(m, bs)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = c3
m:
	c5 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+56))
	m.StepsLeft = b - 1
	c7 = m.T0[c6].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c7
	g = o
	k = f
	h = d
	l = i
	goto b
bI:
	bs = U
	goto bJ
a9:
	bu = 7
	goto ba
a5:
	by = 19
	goto a6
ay:
	if u == 0 {
		s = c
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(da)+16))
	if ab == u {
		s = c
		goto e
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if db&1 != 0 {
		goto bK
	}
	bE = ab
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	bF = base.B2i32(ac == u)
	if ac == u {
		ad = bF
		goto n
	}
	if ac != 0 {
		bE = ac
		goto bL
	}
	ad = bF
n:
	bG = ad
bM:
	if bG != 0 {
		s = c
		goto e
	}
	goto az
bK:
	bA = *(*int32)(unsafe.Add(a, uint32(ab)+272))
	if bA == 0 {
		goto bN
	}
	bB = bA + 1
	aq = 0
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = bB - 1
	bC = 0
	bD = base.B2i32(ar != bC)
	if ar == bC {
		ad = bD
		goto n
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ab)+288))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+aq)))
	if dd != u {
		bB = ar
		aq = aq + 4
		goto bO
	}
	ad = bD
	goto n
bN:
	bG = 0
	goto bM
aA:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if de == 1 {
		s = 0
		goto e
	}
	goto aB
aC:
	df = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = df + 16
	goto aD
aE:
	bH = 19
	goto aF
D:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	B = Fn3210(m, dq)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if A != 0 {
		goto bP
	}
	bW = B
bQ:
	if bW != 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	if e&1 != 0 {
		goto bR
	}
	bX = 30
bS:
	p = bX
	goto c
aZ:
	m.StepsLeft = b - 1
	dg = Fn689(m, c, d)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 0 {
		goto D
	}
	goto a0
a1:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bJ == 10 {
		goto bT
	}
	bL = c
	as = bJ
bU:
	switch as {
	case 0:
		bM = 8510066
		goto G
	default:
	case 2:
		goto bV
	case 3:
		goto bW
	case 8:
		goto bX
	}
	m.StepsLeft = b - 1
	dn = Fn667(m, as)
	a = m.M
	b = m.StepsLeft
	ae = dn
o:
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = ae
	if e&1 != 0 {
		goto bY
	}
	bN = 8762000
bZ:
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = bN
	m.StepsLeft = b - 1
	do = Fn4445(m, n+76, 0, 8498421, n+48)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a2
bT:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+16)))
	bL = bK + 8
	as = dj
	goto bU
G:
	ae = bM
	goto o
bW:
	bM = 8535465
	goto G
bV:
	ae = 8542427
	goto o
bX:
	dk = *(*int32)(unsafe.Add(a, uint32(bL)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	ae = dm + 16
	goto o
bY:
	bN = 8510062
	goto bZ
a3:
	bO = 31
	goto a4
bP:
	if B == 0 {
		goto y
	}
	if B == A {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if ds&1 != 0 {
		goto b0
	}
	bT = B
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	bU = base.B2i32(af == A)
	if af == A {
		ag = bU
		goto p
	}
	if af != 0 {
		bT = af
		goto b1
	}
	ag = bU
p:
	bV = ag
b2:
	if bV == 0 {
		goto y
	}
	dv = *(*int32)(unsafe.Add(a, uint32(j)))
	bW = dv
	goto bQ
b0:
	bP = *(*int32)(unsafe.Add(a, uint32(B)+272))
	if bP == 0 {
		goto b3
	}
	bQ = bP + 1
	at = 0
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = bQ - 1
	bR = 0
	bS = base.B2i32(au != bR)
	if au == bR {
		ag = bS
		goto p
	}
	dt = *(*int32)(unsafe.Add(a, uint32(B)+288))
	du = *(*int32)(unsafe.Add(a, uint32(dt+at)))
	if du != A {
		bQ = au
		at = at + 4
		goto b4
	}
	ag = bS
	goto p
b3:
	bV = 0
	goto b2
bR:
	bX = 31
	goto bS
b5:
	if bY == 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	if e&1 != 0 {
		goto b6
	}
	bZ = 12
b7:
	p = bZ
	goto c
C:
	m.StepsLeft = b - 1
	bY = Fn707(m, c, j, av, n+76)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if bY|base.B2i32(y != 102) != 0 {
		goto b5
	}
	goto aY
b6:
	bZ = 13
	goto b7
aW:
	b0 = 23
	goto aX
aT:
	b2 = 5
	goto aU
aN:
	b6 = 8510062
	goto aO
aP:
	b7 = 31
	goto aQ
aL:
	b9 = 17
	goto aM
aI:
	m.StepsLeft = b - 1
	Fn674(m, d, v)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto f
aH:
	m.StepsLeft = b - 1
	Fn673(m, d, v)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto f
aK:
	m.StepsLeft = b - 1
	Fn676(m, d, v, I)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1798(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bh, c, ar, bi, U, bj, as, bk, bl, V, at, bm, bn, bo, C int32
	var bp, au, bq, br, av, D, bs, bt, bu, aw, W, w, bv, X, ax, ay int32
	var az, bw, d, Y, E, bx, e, by, bz, f, bA, aA, aB, aC, aD, aE int32
	var bB, aF, aG, bC, bD, p, bE, bF, q, aH, bG, aI, bH, bI, i, bJ int32
	var aJ, F, x, G, bK, bL, bM, aK, bN, aL, bO, bP, j, bQ, aM, H int32
	var y, I, bR, bS, bT, aN, bU, bV, bW, bX, aO, bY, bZ, aP, Z, aa int32
	var b0, J, K, aQ, b1, aR, b2, aS, aT, b3, b4, b5, k, b6, aU, L int32
	var N, aV, ab, b7, b8, b9, aW, ca, aX, aY, cb, cc, cd, l, ce, aZ int32
	var O, P, a0, ac, cf, cg, a1, ch, ci, cj, r, s, a2, z, ck, a3 int32
	var cl, cm, cn, n, co, a4, a5, Q, ad, R, cp, ae, cq, cr, a6, A int32
	var cs, a7, ct, cu, cv, o, cw, a8, a9, S, af, T, cx, ag, cy, cz int32
	var ba, cA, cB, cC, cD, cE, cF, bb, bc, ah, ai, aj, ak, cG int32
	var t, g, bd, al, be, am, h, u, v, bf, an, cH, cI, ao, cJ, cK float64
	var bg, ap, cL, cM, aq, cN, cO, cP float64
	_, _, _ = bW, ci, cC
	B = 0
	bh = m.G0
	c = bh - 256
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = B
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar&-2 != 2 {
		goto o
	}
	U = l0 + 48
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if uint32((bj-4)&255) <= 2 {
		goto p
	}
	as = 1
	m.StepsLeft = b - 1
	bk = Fn701(m, U, c+252, as)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		bb = U
		bc = as
		goto g
	}
q:
	V = l0 - -64
	at = 2
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if uint32((bm-4)&255) <= uint32(at) {
		goto r
	}
	m.StepsLeft = b - 1
	bn = Fn701(m, V, c+248, 2)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		bb = V
		bc = at
		goto g
	}
s:
	if ar == 2 {
		goto h
	}
	C = l0 + 80
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bp&254 == 4 {
		goto t
	}
	au = 3
	m.StepsLeft = b - 1
	bq = Fn700(m, C, c+244, au)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto h
	}
	ah = 22
	ai = C
	aj = au
	ak = 9
i:
	m.StepsLeft = b - 1
	Fn672(m, ak, aj, 0, ah, ai)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
b:
	m.G0 = c + 256
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi == 0 {
		ah = 0
		ai = B
		aj = B
		ak = 1
		goto i
	}
a:
	m.StepsLeft = b
	return
g:
	ah = 24
	ai = bb
	aj = bc
	ak = 9
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = U
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = V
	goto s
j:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+252))
	m.StepsLeft = b - 1
	e = Fn1799(m, bx, 1, c+212, c+216)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+248))
	m.StepsLeft = b - 1
	f = Fn1799(m, bz, 2, c+196, c+200)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	if base.B2i32(5 < uint32(e))|base.B2i32(6 <= uint32(f)) == 0 {
		goto u
	}
	if base.B2i32(5 < uint32(f))&base.B2i32(6 <= uint32(e)) == 0 {
		goto v
	}
	if Y != 0 {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+252))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+16)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+248))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+16)))
	if uint32(q) < uint32(p) {
		goto x
	}
	if uint32(p) < uint32(q) {
		goto y
	}
	m.StepsLeft = b - 1
	aN = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 6
	bV = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = bV
	m.StepsLeft = b - 1
	bW = Fn4552(m, aN, c+224)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
k:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if bs == 5 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(D)))
	if w < 0 {
		goto A
	}
	X = w
B:
	ax = X
	ay = int32(uint32(w) >> 31)
	am = base.F64_convert_i32_u(X)
	az = 0
C:
	if base.F64_ne(am, float64(0)) != 0 {
		d = ax
		Y = az
		E = ay
		h = am
		goto j
	}
	m.StepsLeft = b - 1
	Fn679(m, 3, 8680699, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
h:
	av = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if av != 0 {
		D = av
		goto k
	}
	d = 1
	Y = 0
	E = B
	h = float64(1)
	goto j
t:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = C
	D = C
	goto k
z:
	t = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_eq(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto D
	}
	if base.F64_ne(t, t) != 0 {
		goto E
	}
	aw = base.F64_lt(t, float64(0))
	if aw != 0 {
		goto F
	}
	g = t
G:
	if base.F64_gt(g, float64(2.147483647e+09))|base.F64_lt(g, float64(-2.147483648e+09)) != 0 {
		goto H
	}
	W = base.I32_trunc_sat_f64_s(g)
I:
	ax = W
	ay = aw
	am = g
	az = base.F64_ne(base.F64_convert_i32_s(W), g)
	goto C
D:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8596341, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
E:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8596303, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
F:
	g = base.F64_neg(t)
	goto G
H:
	bd = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), bd)), g)
	if base.F64_lt(al, float64(0)) != 0 {
		goto J
	}
	be = al
K:
	W = base.I32_trunc_sat_f64_u(be)
	goto I
J:
	be = base.F64_add(base.F64_ceil(al), bd)
	goto K
A:
	if w != -2147483648 {
		X = 0 - w
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = -2147483648
	m.StepsLeft = b - 1
	Fn679(m, 3, 8603874, c+192)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8692225, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8451613, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
d:
	aQ = 5
	if Y|(base.B2i32(K == aQ)|base.B2i32(J == aQ)) == 1 {
		goto L
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+212))
	s = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if s < r {
		goto M
	}
	if r < s {
		goto N
	}
	m.StepsLeft = b - 1
	ba = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 4
	cB = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = cB
	m.StepsLeft = b - 1
	cC = Fn4552(m, ba, c+224)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto b
u:
	J = e
	K = f
	goto d
f:
	b0 = *(*int32)(unsafe.Add(a, _consts[29]))
	if b0 != 0 {
		goto b
	}
	J = Z
	K = aa
	goto d
l:
	Z = aP
	aa = f
	goto f
v:
	if uint32(e) <= 5 {
		goto O
	}
	if 5 < uint32(f) {
		aP = e
		goto l
	}
	aB = 4
	if e == 7 {
		aP = aB
		goto l
	}
	aC = aB
	aD = f
	aE = 8680251
P:
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, aE, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Z = aC
	aa = aD
	goto f
O:
	aA = 4
	if f == 7 {
		Z = e
		aa = aA
		goto f
	}
	aC = e
	aD = aA
	aE = 8680384
	goto P
Q:
	aO = 0
	m.StepsLeft = b - 1
	Fn10345(m, aO, 2, 8680149, aO)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[29]))
	if bZ != 0 {
		goto b
	}
	J = 4
	K = aF
	goto d
w:
	aF = 4
	aG = 6
	if base.B2i32(e == aG)|base.B2i32(f == aG) != 0 {
		goto Q
	}
	J = 4
	K = aF
	goto d
x:
	aH = p - q
	if aH < d {
		goto c
	}
	bG = base.I32_div_s(aH, d)
	m.StepsLeft = b - 1
	aI = Fn4508(m, bG+1)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI
	m.StepsLeft = b - 1
	Fn4514(m, aI)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	F = p
	x = aJ
	G = bJ + aJ<<4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(q <= F) {
		*(*int32)(unsafe.Add(a, uint32(i)+36)) = x
		*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
		bL = *(*int32)(unsafe.Add(a, uint32(i)+20))
		*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
		bM = *(*int32)(unsafe.Add(a, uint32(i)+24))
		*(*int32)(unsafe.Add(a, uint32(i)+24)) = bM - bL + x
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F&255<<2)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = 6
	*(*int32)(unsafe.Add(a, uint32(G))) = bK
	F = F - d
	x = x + 1
	G = G + 16
	goto R
y:
	if E != 0 {
		goto e
	}
	aK = q - p
	if aK < d {
		goto c
	}
	bN = base.I32_div_s(aK, d)
	m.StepsLeft = b - 1
	aL = Fn4508(m, bN+1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL
	m.StepsLeft = b - 1
	Fn4514(m, aL)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+20))
	H = p
	y = aM
	I = bQ + aM<<4
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(H <= q) {
		*(*int32)(unsafe.Add(a, uint32(j)+36)) = y
		*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
		bS = *(*int32)(unsafe.Add(a, uint32(j)+20))
		*(*int32)(unsafe.Add(a, uint32(j)+20)) = y
		bT = *(*int32)(unsafe.Add(a, uint32(j)+24))
		*(*int32)(unsafe.Add(a, uint32(j)+24)) = bT - bS + y
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(H&255<<2)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = 6
	*(*int32)(unsafe.Add(a, uint32(I))) = bR
	H = H + d
	y = y + 1
	I = I + 16
	goto S
L:
	u = *(*float64)(unsafe.Add(a, uint32(c)+216))
	v = *(*float64)(unsafe.Add(a, uint32(c)+200))
	if base.F64_gt(u, v) != 0 {
		goto T
	}
	if base.F64_lt(u, v) != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	a1 = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 5
	cP = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(c)+224)) = cP
	m.StepsLeft = b - 1
	ci = Fn4552(m, a1, c+224)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
T:
	bf = base.F64_sub(u, v)
	if base.F64_lt(bf, h) != 0 {
		goto c
	}
	an = base.F64_add(base.F64_div(bf, h), float64(1))
	if base.F64_ge(an, float64(3.3554432e+07)) != 0 {
		goto V
	}
	aR = 0
	m.StepsLeft = b - 1
	cH = Fn1462(m, an, aR, 1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aS = base.I32_trunc_sat_f64_u(cH)
	m.StepsLeft = b - 1
	aT = Fn4508(m, aS)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT
	m.StepsLeft = b - 1
	b4 = Fn4515(m, aT)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cI = *(*float64)(unsafe.Add(a, uint32(c)+216))
	L = b6 + aU<<4
	N = aR
	ao = cI
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aS) <= uint32(N) {
		goto m
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(c)+200))
	if base.F64_ge(ao, cJ) == 0 {
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(L))) = ao
	*(*int32)(unsafe.Add(a, uint32(L+8))) = 5
	cK = *(*float64)(unsafe.Add(a, uint32(c)+216))
	aV = N + 1
	L = L + 16
	N = aV
	ao = base.F64_sub(cK, base.F64_mul(h, base.F64_convert_i32_u(aV)))
	goto W
V:
	*(*int64)(unsafe.Add(a, uint32(c+32))) = 4719772409484279808
	*(*float64)(unsafe.Add(a, uint32(c+24))) = h
	*(*float64)(unsafe.Add(a, uint32(c+16))) = u
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(an, float64(-3.3554432e+07))
	m.StepsLeft = b - 1
	Fn4474(m, 8532071, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	ab = N + aU
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = ab
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ab
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ab + (b8 - b7)
	goto b
m:
	goto X
U:
	if E != 0 {
		goto e
	}
	bg = base.F64_sub(v, u)
	if base.F64_lt(bg, h) != 0 {
		goto c
	}
	ap = base.F64_add(base.F64_div(bg, h), float64(1))
	if base.F64_ge(ap, float64(3.3554432e+07)) != 0 {
		goto Y
	}
	aW = 0
	m.StepsLeft = b - 1
	cL = Fn1462(m, ap, aW, 1)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aX = base.I32_trunc_sat_f64_u(cL)
	m.StepsLeft = b - 1
	aY = Fn4508(m, aX)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aY
	m.StepsLeft = b - 1
	cc = Fn4515(m, aY)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cM = *(*float64)(unsafe.Add(a, uint32(c)+216))
	O = ce + aZ<<4
	P = aW
	aq = cM
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aX) <= uint32(P) {
		goto n
	}
	cN = *(*float64)(unsafe.Add(a, uint32(c)+200))
	if base.F64_le(aq, cN) == 0 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(O))) = aq
	*(*int32)(unsafe.Add(a, uint32(O+8))) = 5
	a0 = P + 1
	cO = *(*float64)(unsafe.Add(a, uint32(c)+216))
	O = O + 16
	P = a0
	aq = base.F64_add(base.F64_mul(h, base.F64_convert_i32_u(a0)), cO)
	goto Z
Y:
	*(*int64)(unsafe.Add(a, uint32(c+80))) = 4719772409484279808
	*(*float64)(unsafe.Add(a, uint32(c+72))) = h
	*(*float64)(unsafe.Add(a, uint32(c - -64))) = v
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = u
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_add(ap, float64(-3.3554432e+07))
	m.StepsLeft = b - 1
	Fn4474(m, 8532071, c+48)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 0
	ac = P + aZ
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = ac
	cf = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ac
	cg = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ac + (cg - cf)
	goto b
n:
	goto aa
M:
	a2 = r - s
	if uint32(a2) < uint32(d) {
		goto c
	}
	z = base.I32_div_u_s(a2, d)
	if 33554431 <= uint32(z) {
		goto ab
	}
	m.StepsLeft = b - 1
	a3 = Fn4508(m, z+1)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a3
	m.StepsLeft = b - 1
	cm = Fn4515(m, a3)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a5 = 0
	Q = co + a4<<4
	ad = a5
	R = a5
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) <= uint32(z) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	ae = R + a4
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = ae
	cq = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ae
	cr = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ae + (cr - cq)
	goto b
ab:
	*(*int64)(unsafe.Add(a, uint32(c+128))) = 33554432
	*(*int64)(unsafe.Add(a, uint32(c+120))) = base.I64_extend_i32_u(z)
	*(*int32)(unsafe.Add(a, uint32(c+112))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = base.I64_extend_i32_u(z - 33554431)
	m.StepsLeft = b - 1
	Fn4474(m, 8683541, c+96)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
ad:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = 4
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + cp
	Q = Q + 16
	ad = ad - d
	R = R + 1
	goto ac
N:
	if E != 0 {
		goto e
	}
	a6 = s - r
	if uint32(a6) < uint32(d) {
		goto c
	}
	A = base.I32_div_u_s(a6, d)
	if 33554431 <= uint32(A) {
		goto ae
	}
	m.StepsLeft = b - 1
	a7 = Fn4508(m, A+1)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	m.StepsLeft = b - 1
	cu = Fn4515(m, a7)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a9 = 0
	S = cw + a8<<4
	af = a9
	T = a9
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T) <= uint32(A) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
	ag = T + a8
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = ag
	cy = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ag
	cz = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ag + (cz - cy)
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(c+176))) = 33554432
	*(*int64)(unsafe.Add(a, uint32(c+168))) = base.I64_extend_i32_u(A)
	*(*int32)(unsafe.Add(a, uint32(c+160))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = base.I64_extend_i32_u(A - 33554431)
	m.StepsLeft = b - 1
	Fn4474(m, 8683541, c+144)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto b
ag:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = 4
	*(*int32)(unsafe.Add(a, uint32(S))) = af + cx
	S = S + 16
	af = af + d
	T = T + 1
	goto af
}
func Fn2900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, r, s, c, f, k, t, u, e, l, n, v, g, w, h, x int32
	var y, z, d, i, A, o, B, p, C, q int32
	j = 0
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = s
	f = r
	k = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		q = j
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if t&4 != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = u
	l = c + 24
h:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if n == 0 {
		goto a
	}
	if n == 10 {
		goto i
	}
	g = c
j:
	if e == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if w != 7 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if x&4 != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(h)+20))
	z = *(*int32)(unsafe.Add(b, uint32(h)+16))
	d = z
	i = y * 24
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if A == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(d+20)))
	if o == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3165(m, l0, e+16, o+16, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
d:
	p = 24
	d = d + p
	i = i - p
	goto k
b:
	m.StepsLeft = a
	return q
l:
	m.StepsLeft = a - 1
	Fn4474(m, 8535790, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	q = -1
	goto b
g:
	e = k
	l = c + 16
	goto h
c:
	goto l
a:
	c = l
	f = f - 1
	k = e
	goto f
i:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	g = v + 8
	goto j
e:
	m.StepsLeft = a
	return 0
}
func Fn2943(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, dj, c, bt, aC, dk, aD, dl, dm, bu, bv, dn, bw, aE, aF, do int32
	var z, dp, dq, dr, A, aG, aH, ds, dt, du, dv, dw, bx, dx, B, aI int32
	var by, dy, bz, aJ, bA, V, W, dz, bB, dA, dB, bC, aK, bD, aL, C int32
	var bE, bF, bG, dC, dD, D, aM, bH, dE, bI, aN, bJ, X, Y, dF, bK int32
	var dG, dH, bL, aO, bM, aP, E, bN, bO, bP, F, Z, aQ, bQ, dI, s int32
	var g, dJ, aR, dK, dL, dM, G, aS, aa, bR, bS, dN, bT, dO, aT, aU int32
	var l, bU, bV, bW, ab, dP, aV, H, n, aW, bX, bY, bZ, b0, dQ, aX int32
	var dR, b1, b2, dS, b3, b4, b5, aY, dT, dU, dV, e, I, aZ, b6, b7 int32
	var dW, dX, t, b8, a0, dY, ac, b9, dZ, d0, ca, d1, d2, cb, d3, d4 int32
	var d5, cc, ad, d6, d7, cd, d8, J, d9, ce, ea, a1, h, eb, ec, ed int32
	var o, cf, cg, ch, a2, d, K, f, ci, ee, ef, eg, a3, eh, ei, L int32
	var cj, ck, j, ae, ej, af, a4, ag, ek, ah, a5, ai, el, cl, aj, a6 int32
	var ak, em, cm, p, q, N, en, al, a7, eo, cn, co, cp, cq, a8, cr int32
	var a9, u, v, am, cs, ep, ct, cu, an, O, cv, cw, ao, ap, eq, er int32
	var es, cx, cy, aq, cz, cA, cB, cC, ba, ar, bb, bc, cD, cE, bd, cF int32
	var cG, cH, cI, cJ, cK, et, cL, eu, be, ev, as, ew, ex, ey, cM, cN int32
	var ez, P, cO, at, bf, cP, cQ, bg, bh, bi, cR, cS, cT, eA, eB, eC int32
	var cU, cV, eD, cW, r, eE, eF, eG, bj, cX, bk, eH, cY, eI, cZ, c0 int32
	var c1, eJ, c2, eK, eL, eM, eN, bl, eO, eP, c3, eQ, eR, eS, eT, au int32
	var i, eU, eV, c4, w, bm, Q, R, eW, c5, eX, c6, av, c7, aw, eY int32
	var eZ, S, ax, e0, e1, e2, c8, e3, c9, e4, da, db, ay, e5, e6, x int32
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, az, fh, fi, fj, fk, fl int32
	var fm, fn, T, fo, fp, fq, fr, fs, aA, ft, dc, fu, fv, dd, de, bn int32
	var bo, df, fw, fx, y, dg, fy, fz, aB, fA, fB, dh, fC, U, bp, bq int32
	var br, bs, fD, di int32
	_, _, _, _ = dC, fa, fe, fk
	k = 0
	dj = m.G0
	c = dj - 48
	m.G0 = c
	*(*uint16)(unsafe.Add(a, uint32(c)+46)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bt
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aC-4) <= 4294967292 {
		goto M
	}
	aD = l0 + 48
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if dl == 6 {
		goto N
	}
	bu = 1
	m.StepsLeft = b - 1
	bv = Fn689(m, aD, bu)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if bv != 0 {
		bw = bv
		goto q
	}
	bp = 9
	bq = 4
	br = aD
	bs = bu
r:
	m.StepsLeft = b - 1
	Fn672(m, bp, bs, 0, bq, br)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
M:
	m.StepsLeft = b - 1
	Fn671(m, 1, 3)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk == 0 {
		bp = bt
		bq = k
		br = k
		bs = k
		goto r
	}
a:
	m.StepsLeft = b
	return
q:
	aE = 1
	if aC == aE {
		goto O
	}
	aF = l0 - -64
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if do != 7 {
		goto P
	}
	if aC != 3 {
		A = aF
		aG = aE
		aH = k
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dp = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if dp != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4648(m, z+8)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 1
R:
	A = aF
	aG = 0
	aH = l0 + 80
s:
	ds = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if ds != 7 {
		goto S
	}
T:
	bx = *(*int32)(unsafe.Add(a, _consts[32]))
	dx = *(*int32)(unsafe.Add(a, _consts[16]))
	B = *(*int32)(unsafe.Add(a, uint32(dx)+200))
	aI = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	by = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(aI+(by|dy)<<2)))
	if bz == -1 {
		goto t
	}
	aJ = bz + aI
	bA = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if bA == B {
		aL = aJ
		goto u
	}
	V = aJ
	W = bA
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if base.B2i32(W == 0)|base.B2i32(dz != by) != 0 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bB != dA {
		goto v
	}
	m.StepsLeft = b - 1
	dB = Fn10583(m, W+16, B+16, bB)
	a = m.M
	b = m.StepsLeft
	if dB == 0 {
		aL = V
		goto u
	}
v:
	bC = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bC == -1 {
		goto t
	}
	aK = bC + aI
	bD = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if bD != B {
		V = aK
		W = bD
		goto U
	}
	aL = aK
u:
	C = aL
V:
	if C != 0 {
		goto W
	}
X:
	dC = 12716056
	dD = *(*int32)(unsafe.Add(a, _consts[16]))
	D = *(*int32)(unsafe.Add(a, uint32(dD)+200))
	aM = *(*int32)(unsafe.Add(a, _consts[33]))
	bH = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dE = *(*int32)(unsafe.Add(a, _consts[34]))
	bI = *(*int32)(unsafe.Add(a, uint32(aM+(bH|dE)<<2)))
	if bI == -1 {
		goto w
	}
	aN = bI + aM
	bJ = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if bJ == D {
		aP = aN
		goto x
	}
	X = aN
	Y = bJ
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if base.B2i32(Y == 0)|base.B2i32(dF != bH) != 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bK != dG {
		goto y
	}
	m.StepsLeft = b - 1
	dH = Fn10583(m, Y+16, D+16, bK)
	a = m.M
	b = m.StepsLeft
	if dH == 0 {
		aP = X
		goto x
	}
y:
	bL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if bL == -1 {
		goto w
	}
	aO = bL + aM
	bM = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if bM != D {
		X = aO
		Y = bM
		goto Y
	}
	aP = aO
x:
	E = aP
Z:
	if E == 0 {
		goto k
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if bN != 12 {
		F = E
		Z = bN
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+8)))
	if bP == 0 {
		goto k
	}
	F = bO
	Z = bP
l:
	if Z != 7 {
		goto aa
	}
	aQ = bw + 16
	bQ = 0
	dI = *(*int32)(unsafe.Add(a, uint32(F)))
	s = *(*int32)(unsafe.Add(a, uint32(dI)+24))
	m.StepsLeft = b - 1
	g = Fn4981(m, 4, s+1, bQ)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	dK = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	G = dL
	aS = dM
	aa = bQ
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS != 0 {
		goto ac
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(g+s<<2))) = bT
	m.StepsLeft = b - 1
	dO = Fn10596(m, aQ)
	a = m.M
	b = m.StepsLeft
	aT = dO
	aU = aQ
	l = bT
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	ab = Fn4981(m, 12, l, 0)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	aV = l * 12
	if aV != 0 {
		goto af
	}
ag:
	H = ab
	n = aQ
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bX = 255
	if base.B2i32(25 < uint32((aW&-33-65)&bX))&base.B2i32(10 <= uint32((aW-48)&bX)) == 0 {
		goto ai
	}
	if A == 0 {
		goto aj
	}
	dR = *(*int32)(unsafe.Add(a, uint32(A)))
	b1 = *(*int32)(unsafe.Add(a, uint32(dR)+24))
	m.StepsLeft = b - 1
	b2 = Fn4983(m, ab, 12, l+b1+1, 0)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	b3 = 12
	b4 = b2 + l*b3
	b5 = b1 * b3
	if b5 != 0 {
		goto ak
	}
al:
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	dT = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	e = b4
	I = dU
	aZ = dV
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ == 0 {
		a1 = e
		h = b2
		goto z
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(I+8))))
	if b6 != 6 {
		goto an
	}
	dX = *(*int32)(unsafe.Add(a, uint32(I)))
	t = 0
	b8 = dX
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = b - 1
	a0 = Fn4987(m, b8+16)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a0
	m.StepsLeft = b - 1
	ac = Fn10596(m, a0)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto f
	}
	b9 = ac + a0 - 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if dZ != 58 {
		goto f
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d0 + ca
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(d1)
	if ac == ca {
		goto f
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cb = d2 + ac - 2
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if d3 != 58 {
		goto f
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d4 + 1
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(d5)
f:
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cc)
	ad = e + 12
	if t == cc {
		J = ad
		goto g
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if d6&64 != 0 {
		J = ad
		goto g
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(t)))
	cd = d7 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		J = ad
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, t)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	J = ad
g:
	e = J
	I = I + (dT<<1&8 ^ 24)
	aZ = aZ - 1
	goto am
N:
	dm = *(*int32)(unsafe.Add(a, uint32(aD)))
	bw = dm
	goto q
O:
	A = 0
	aG = aE
	aH = k
	goto s
P:
	bp = 9
	bq = 6
	br = aF
	bs = 2
	goto r
Q:
	m.StepsLeft = b - 1
	Fn774(m, z, 1)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto R
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
S:
	dt = *(*int32)(unsafe.Add(a, _consts[16]))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+292))
	m.StepsLeft = b - 1
	dv = Fn4769(m, du)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv == 0 {
		goto k
	}
	goto T
t:
	C = 0
	goto V
W:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if bE != 12 {
		F = C
		Z = bE
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+8)))
	if bG != 0 {
		F = bF
		Z = bG
		goto l
	}
	goto X
w:
	E = 0
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
c:
	G = G + (dK<<1&8 ^ 24)
	aS = aS - 1
	aa = U
	goto ab
A:
	m.StepsLeft = b - 1
	fy = Fn4987(m, dg+16)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+aa<<2))) = fy
	aB = aa + 1
	if y == 0 {
		U = aB
		goto c
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if fA&64 != 0 {
		U = aB
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(y)))
	dh = fB - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = dh
	if dh != 0 {
		U = aB
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, y)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	U = aB
	goto c
z:
	*(*int64)(unsafe.Add(a, uint32(a1)+4)) = 0
	eb = 45
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(eb)
	m.StepsLeft = b - 1
	ec = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ec
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = -1
	o = c + 40
	if o != 0 {
		goto ap
	}
aq:
	cf = *(*int32)(unsafe.Add(a, _consts[36]))
	cg = 0
	if base.B2i32(cf == cg)|base.B2i32(cf == o) == cg {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, _consts[36])) = o
	a2 = -1
	d = c + 36
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if s <= K {
		au = a2
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(g+K<<2)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ee = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if ee == 0 {
		goto at
	}
	if ci != 45 {
		goto C
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if eh != 45 {
		goto C
	}
au:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if ei == 0 {
		goto av
	}
	L = f + 2
	m.StepsLeft = b - 1
	cj = Fn10596(m, f)
	a = m.M
	b = m.StepsLeft
	ck = 3
	j = cj - ck
	ae = 0
	if base.B2i32(L&ck == ae)|base.B2i32(j == ae) == ae {
		goto aw
	}
	p = L
	q = j
	N = base.B2i32(j != ae)
h:
	if N == 0 {
		goto D
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(61 == en)|base.B2i32(uint32(q) < 4) == 0 {
		goto ax
	}
	cr = p
	a9 = q
ay:
	if a9 == 0 {
		goto D
	}
	u = cr
	v = a9
d:
	am = u
	cs = v
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if 61 == ep {
		goto aA
	}
	ct = 1
	cu = cs - ct
	if cu != 0 {
		am = am + ct
		cs = cu
		goto az
	}
D:
	an = 0
aB:
	if an != 0 {
		goto aC
	}
	O = cj - 2
aD:
	if an != 0 {
		goto aE
	}
	cv = 2
aF:
	cw = *(*int32)(unsafe.Add(a, _consts[35]))
	ao = cw + 1
	ap = cw*12 + h + 20
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = ao
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ap-8))))
	if eq == 45 {
		goto aH
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	cA = 2
	cB = *(*int32)(unsafe.Add(a, uint32(g+cz<<(uint(cA)%32))))
	if O == 0 {
		goto aI
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB+cA))))
	if cC == 0 {
		goto aJ
	}
	ba = cB + 3
	ar = aq
	bb = O - 1
	bc = cC
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = 0
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if base.B2i32(bb == cD)|(base.B2i32(bc != cE)|base.B2i32(cE == cD)) != 0 {
		cH = ar
		cI = bc
		goto aL
	}
	bd = 1
	cF = ar + bd
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cG != 0 {
		ba = ba + bd
		ar = cF
		bb = bb - bd
		bc = cG
		goto aK
	}
	cH = cF
	cI = 0
aL:
	cJ = cH
	cK = cI
aM:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	cL = cK - et
aN:
	if cL != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	eu = Fn10596(m, aq)
	a = m.M
	b = m.StepsLeft
	if eu != O {
		goto n
	}
	be = 0
	*(*uint8)(unsafe.Add(a, _consts[37])) = uint8(be)
	*(*int32)(unsafe.Add(a, _consts[38])) = be
	P = ao
	cO = cz
	at = be
	bf = O + cv
aO:
	if P < 0 {
		goto aP
	}
	cW = P
	r = cO
aQ:
	eE = *(*int32)(unsafe.Add(a, uint32(h+cW*12)+4))
	if eE != 0 {
		goto aR
	}
	if bf < 2 {
		goto E
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g+r<<2)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if eO == 45 {
		goto aS
	}
aT:
	c3 = at + 1
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bl+c3))))
	if eQ == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = c3
F:
	eS = *(*int32)(unsafe.Add(a, _consts[35]))
	eT = int32(*(*int8)(unsafe.Add(a, uint32(h+eS*12))))
	au = eT
m:
	i = au
b:
	switch i + 2 {
	case 0:
		goto B
	case 1:
		goto aV
	case 2:
		goto aW
	default:
	}
	if i == 1 {
		goto aX
	}
	c4 = i
aY:
	*(*uint8)(unsafe.Add(a, uint32(c)+46)) = uint8(c4)
	w = c + 46
aZ:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bm != 0 {
		goto a0
	}
	c6 = 2
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c6
	m.StepsLeft = b - 1
	av = Fn10596(m, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if base.B2i32(c7 == 48)&base.B2i32(1 < uint32(av))|base.B2i32(57 < base.I32_extend8_s(c7)) != 0 {
		goto G
	}
	aw = 0
	m.StepsLeft = b - 1
	eY = Fn4653(m, w, av, c+12, aw, aw, aw, aw)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY != 4 {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if e0&4 != 0 {
		goto a2
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	da = c9 + (e4|ax)<<2
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	if db == -1 {
		goto o
	}
	ay = db + c9
	e5 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if ax == e5 {
		goto a4
	}
a5:
	da = ay + 12
	goto a3
aj:
	m.StepsLeft = b - 1
	ce = Fn4979(m, ab, aV+12)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	a1 = ce + l*12
	h = ce
	goto z
a6:
	d9 = *(*int32)(unsafe.Add(a, uint32(G)))
	y = 0
	dg = d9
	goto A
ac:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	if bR == 6 {
		goto a6
	}
	if bR == 0 {
		U = aa
		goto c
	}
	m.StepsLeft = b - 1
	bS = Fn4671(m, G)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	y = bS
	dg = bS
	goto A
ae:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	bV = 255
	bW = 1
	aT = aT - bW
	aU = aU + bW
	l = l + (base.B2i32(uint32((bU-48)&bV) < 10) | base.B2i32(uint32((bU&223-65)&bV) < 26))
	goto ad
af:
	base.MemoryFill(m, ab, int32(0), aV)
	goto ag
ai:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aW)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = 0
	bZ = H + 4
	b0 = 58
	*(*int32)(unsafe.Add(a, uint32(bZ))) = base.B2i32(bY == b0)
	if bY != b0 {
		aX = n + 1
		goto H
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if dQ != 58 {
		aX = n + 2
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 2
	aX = n + 3
H:
	H = H + 12
	n = aX
	goto ah
ak:
	base.MemoryFill(m, b4, int32(0), b5)
	goto al
an:
	if b6 == 0 {
		J = e
		goto g
	}
	m.StepsLeft = b - 1
	b7 = Fn4671(m, I)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	t = b7
	b8 = b7
	goto ao
aV:
	if aG != 0 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(aH)))
	fo = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if fo != 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn4648(m, T+8)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 4
	fs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = fs
I:
	if h == 0 {
		goto J
	}
	aA = h
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if ft == 45 {
		goto J
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	if dc != 0 {
		goto a9
	}
ba:
	aA = aA + 12
	goto a8
aW:
	eU = *(*int32)(unsafe.Add(a, _consts[35]))
	eV = *(*int32)(unsafe.Add(a, uint32(h+eU*12)+8))
	w = eV
	goto aZ
ap:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto aq
ar:
	ch = 0
	*(*uint8)(unsafe.Add(a, _consts[37])) = uint8(ch)
	*(*int32)(unsafe.Add(a, _consts[38])) = ch
	goto as
K:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(f+as))))
	if ew == 58 {
		goto bb
	}
	ez = *(*int32)(unsafe.Add(a, _consts[35]))
	P = ez
	cO = K
	at = as
	bf = as + 1
	goto aO
C:
	ev = *(*int32)(unsafe.Add(a, _consts[38]))
	as = ev
	goto K
at:
	if ci != 45 {
		au = a2
		goto m
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ef == 0 {
		au = a2
		goto m
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if eg == 45 {
		goto au
	}
	a3 = 1
	*(*int32)(unsafe.Add(a, _consts[38])) = a3
	*(*uint8)(unsafe.Add(a, _consts[37])) = uint8(a3)
	as = a3
	goto K
av:
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	i = -1
	goto b
aw:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ej == 61 {
		goto bc
	}
	af = j - 1
	a4 = 0
	di = 3
	ag = f + di
	if base.B2i32(ag&di == a4)|base.B2i32(af == a4) != 0 {
		p = ag
		q = af
		N = base.B2i32(af != a4)
		goto h
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ek == 61 {
		u = ag
		v = af
		goto d
	}
	ah = j - 2
	a5 = 0
	ai = f + 4
	if base.B2i32(ai&3 == a5)|base.B2i32(ah == a5) != 0 {
		p = ai
		q = ah
		N = base.B2i32(ah != a5)
		goto h
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if el == 61 {
		u = ai
		v = ah
		goto d
	}
	cl = 3
	aj = j - cl
	a6 = 0
	ak = f + 5
	if base.B2i32(ak&cl == a6)|base.B2i32(aj == a6) != 0 {
		p = ak
		q = aj
		N = base.B2i32(aj != a6)
		goto h
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if em == 61 {
		u = ak
		v = aj
		goto d
	}
	cm = j - 4
	p = f + 6
	q = cm
	N = base.B2i32(cm != 0)
	goto h
bc:
	u = L
	v = j
	goto d
ax:
	al = p
	a7 = q
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(al)))
	cn = eo ^ 1027423549
	co = -2139062144
	if (16843008-cn|cn)&co != co {
		u = al
		v = a7
		goto d
	}
	cp = 4
	cq = al + cp
	a8 = a7 - cp
	if 3 < uint32(a8) {
		al = cq
		a7 = a8
		goto bd
	}
	cr = cq
	a9 = a8
	goto ay
aA:
	an = am
	goto aB
aC:
	O = an - L
	goto aD
aE:
	cv = 3
	goto aF
aH:
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = er + 1
	es = m.G0
	cx = 48
	cy = es - cx
	m.G0 = cy
	m.G0 = cy + cx
	i = -2
	goto b
n:
	ao = ao + 1
	ap = ap + 12
	goto aG
aI:
	cL = 0
	goto aN
aJ:
	cJ = aq
	cK = 0
	goto aM
bb:
	ex = 0
	*(*uint8)(unsafe.Add(a, _consts[37])) = uint8(ex)
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	ey = m.G0
	cM = 48
	cN = ey - cM
	m.G0 = cN
	m.G0 = cN + cM
	i = -2
	goto b
aP:
	cP = 12
	cQ = P
	bg = P*cP + h + cP
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = cQ + 1
	*(*int32)(unsafe.Add(a, _consts[35])) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	cR = *(*int32)(unsafe.Add(a, uint32(g+bi<<2)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if cS == 45 {
		goto bf
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(at+cR))))
	if eD != cS {
		cQ = bh
		bg = bg + 12
		goto be
	}
	cW = bh
	r = bi
	goto aQ
bf:
	cT = at + 1
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(cR+cT))))
	if eA == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = cT
bh:
	eC = m.G0
	cU = 48
	cV = eC - cU
	m.G0 = cV
	m.G0 = cV + cU
	i = -2
	goto b
bg:
	eB = 0
	*(*uint8)(unsafe.Add(a, _consts[37])) = uint8(eB)
	*(*int32)(unsafe.Add(a, uint32(d))) = bi + 1
	goto bh
aR:
	eF = 0
	*(*uint8)(unsafe.Add(a, _consts[37])) = uint8(eF)
	eG = *(*int32)(unsafe.Add(a, uint32(g+r<<2)))
	bj = eG + bf
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if cX != 61 {
		goto bi
	}
	c2 = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj + c2
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eK + c2
i:
	eM = *(*int32)(unsafe.Add(a, _consts[35]))
	eN = int32(*(*int8)(unsafe.Add(a, uint32(h+eM*12))))
	i = eN
	goto b
bj:
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eL + 1
	goto i
bi:
	if cX != 0 {
		goto bj
	}
	bk = r + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	eH = *(*int32)(unsafe.Add(a, _consts[35]))
	cY = *(*int32)(unsafe.Add(a, uint32(h+eH*12)+4))
	if bk == s {
		goto bk
	}
	if cY != 1 {
		goto i
	}
	c1 = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = r + c1
	eJ = *(*int32)(unsafe.Add(a, uint32(g+bk<<(uint(c1)%32))))
	*(*int32)(unsafe.Add(a, uint32(o))) = eJ
	goto i
bk:
	if cY != 1 {
		goto i
	}
	eI = m.G0
	cZ = 48
	c0 = eI - cZ
	m.G0 = c0
	m.G0 = c0 + cZ
	i = -2
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	goto F
aS:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+1)))
	if eP == 45 {
		goto E
	}
	goto aT
aU:
	eR = 0
	*(*uint8)(unsafe.Add(a, _consts[37])) = uint8(eR)
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	goto F
aX:
	c4 = 45
	goto aY
a0:
	m.StepsLeft = b - 1
	Q = Fn10596(m, bm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	R = Fn4978(m, Q&-8+24)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = 94489280513
	c5 = R + 16
	if Q != 0 {
		goto bl
	}
bm:
	eX = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+c5))) = uint8(eX)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	c6 = 262
	goto a1
bl:
	base.MemoryCopy(m, c5, bm, Q)
	goto bm
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto B
G:
	fg = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	az = Fn4501(m, fg, w, av)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto bn
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, fm, w, av, c+16)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto j
bo:
	if x != 0 {
		goto bp
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l1)))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	fe = Fn4550(m, fc, fd, c+16)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto j
p:
	goto bo
o:
	x = 0
	goto p
a2:
	e1 = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if uint32(e1) <= uint32(ax) {
		goto o
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	c8 = e2 + ax<<4
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+8)))
	if e3 != 0 {
		x = c8
		goto p
	}
	goto o
a4:
	e6 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if e6 == 0 {
		x = ay
		goto p
	}
	goto a5
bp:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if e7 != 7 {
		goto bq
	}
br:
	e9 = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	fa = Fn4552(m, e9, c+16)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto j
bq:
	m.StepsLeft = b - 1
	Fn4669(m, x)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto br
bn:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if fh != 7 {
		goto bs
	}
bt:
	fj = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = b - 1
	fk = Fn4552(m, fj, c+16)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto j
bs:
	m.StepsLeft = b - 1
	Fn4669(m, az)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto bt
a7:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn774(m, T, fp)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	dd = 0
	if dd < s {
		goto bu
	}
	de = dd
bv:
	bn = de
	bo = g
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bn != 0 {
		goto bx
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto e
a9:
	m.StepsLeft = b - 1
	Fn4930(m, dc)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto ba
bu:
	de = s
	goto bv
bx:
	df = *(*int32)(unsafe.Add(a, uint32(bo)))
	if df != 0 {
		goto by
	}
L:
	bn = bn - 1
	bo = bo + 4
	goto bw
by:
	m.StepsLeft = b - 1
	Fn4930(m, df)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto L
	goto L
}
func Fn4129(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b2, c, aG, G, Q, aH, aI, R, g, f, aJ, j, S, b3, aK, b4 int32
	var b5, b6, v, b7, b8, b9, w, aL, T, U, ca, cb, o, aM, cc, cd int32
	var p, ce, V, cf, W, x, X, Y, cg, Z, aa, ab, aN, aO, aP, ac int32
	var aQ, ad, ch, aR, ae, af, ag, aS, ci, aT, cj, ck, aU, aV, cl, cm int32
	var cn, co, k, cp, cq, aW, d, ah, aX, ai, cr, cs, y, aY, ct, aZ int32
	var cu, cv, cw, aj, cx, a0, cy, a1, cz, cA, cB, a2, cC, cD, cE, ak int32
	var cF, a3, cG, a4, cH, cI, al, cJ, a5, h, z, a6, cK, am, a7, cL int32
	var a8, cM, cN, cO, a9, cP, cQ, cR, q, cS, cT, ba, cU, cV, bb, cW int32
	var A, cX, cY, bc, bd, be, cZ, an, bf, c0, H, c1, I, bg, c2, J int32
	var bh, bi, bj, c3, bk, ao, c4, c5, c6, c7, bl, K, c8, i, c9, da int32
	var db, ap, dc, bm, dd, bn, de, df, dg, dh, bo, di, dj, B, bp, dk int32
	var bq, r, dl, dm, dn, do, dp, s, dq, dr, br, ds, dt, du, e, aq int32
	var ar, dv, L, bs, C, dw, as, at, bt, bu, t, N, dx, dy, bv, u int32
	var D, dz, bw, dA, bx, dB, dC, l, dD, by, dE, au, bz, dF, av, bA int32
	var dG, bB, dH, dI, E, dJ, dK, dL, bC, aw, bD, dM, dN, bE, dO, dP int32
	var bF, dQ, bG, dR, dS, bH, dT, bI, dU, bJ, dV, ax, dW, bK, dX, dY int32
	var bL, dZ, ay, O, d0, d1, n, d2, bM, d3, d4, az, d5, d6, aA, bN int32
	var d7, bO, d8, d9, F, ea, eb, bP, ec, bQ, aB, bR, ed, ee, bS, ef int32
	var eg, eh, aC, aD, ei, ej, bT, ek, el, bU, bV, em, bW, aE, en, eo int32
	var ep, eq, bX, P, er, bY, es, et, eu, ev, ew, aF, ex, bZ, ey, b0 int32
	var ez, eA, eB, eC, b1 int32
	var eD, eE, eF, eG, eH, eI, eJ int64
	_ = di
	b2 = m.G0
	c = b2 - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if G&6|base.B2i32(G == 8) == 0 {
		goto A
	}
	Q = l0 + aG
p:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	R = aI + 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = R
	g = l0 + 4
	f = Q
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch aJ - 7 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	case 3:
		goto E
	}
	if base.B2i32(G != 8)|aJ == 0 {
		goto F
	}
G:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bU == 10 {
		goto H
	}
	bW = f
	aE = bU
I:
	switch aE {
	case 0:
		bX = 8510066
		goto q
	default:
	case 2:
		goto J
	case 3:
		goto K
	case 8:
		goto L
	}
	m.StepsLeft = b - 1
	eq = Fn667(m, aE)
	a = m.M
	b = m.StepsLeft
	P = eq
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	m.StepsLeft = b - 1
	Fn4472(m, 8499392, c)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
h:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ev&6 == 0 {
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = l0 + ew
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+9)))
	if ex == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	ey = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = ey - 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	if b0 != 0 {
		goto i
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.StepsLeft = b - 1
	Fn4646(m, ez)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
i:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = eB + 28
M:
	m.G0 = c + 112
	m.StepsLeft = b
	return b1
A:
	if G != 1 {
		Q = 0
		goto p
	}
	Q = aG
	goto p
c:
	eC = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = eC
	goto M
b:
	m.StepsLeft = b - 1
	Fn99(m, i)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto h
r:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
N:
	bY = 0
	m.StepsLeft = b - 1
	Fn4470(m, bY, 8527913, bY)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+88)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto b
E:
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	f = ek + 8
	goto B
D:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(c2)+16))
	if J != 0 {
		goto O
	}
P:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bi == 10 {
		goto Q
	}
	bk = f
	ao = bi
R:
	switch ao {
	case 0:
		bl = 8510066
		goto s
	default:
	case 2:
		goto S
	case 3:
		goto T
	case 8:
		goto U
	}
	m.StepsLeft = b - 1
	c7 = Fn667(m, ao)
	a = m.M
	b = m.StepsLeft
	K = c7
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	m.StepsLeft = b - 1
	Fn4472(m, 8499392, c+16)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto h
C:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+24))
	b3 = *(*int32)(unsafe.Add(a, _consts[39]))
	aK = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(S) < uint32((b3-aK)>>4) {
		goto V
	}
	m.StepsLeft = b - 1
	b4 = Fn3284(m, aH, aI, S)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
W:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if b6&12 == 0 {
		k = j
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(b7) < 2 {
		k = j
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = b9
	aL = 0
	T = R
	U = b8
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		k = j
		goto e
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ca&4 != 0 {
		goto Y
	}
	cb = *(*int32)(unsafe.Add(a, uint32(w)+20))
	o = cb
	aM = w + 24
Z:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if cc != 0 {
		goto aa
	}
	aU = T
ab:
	w = aM
	aL = o
	T = aU
	U = U - 1
	goto X
V:
	*(*int32)(unsafe.Add(a, _consts[40])) = aK + S<<4
	goto W
a:
	m.StepsLeft = b
	return 0
e:
	cp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aW = 0
	d = cq
	ah = aW
	aX = aW
	ai = cp
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 0 {
		goto h
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if cr&4 != 0 {
		goto ad
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	y = cs
	aY = d + 24
ae:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ct != 0 {
		goto af
	}
	bg = ah
ag:
	d = aY
	ah = bg
	aX = y
	ai = ai - 1
	goto ac
ah:
	m.StepsLeft = b - 1
	aV = Fn4533(m, v)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cm&64 != 0 {
		k = aV
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cn - 1
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	k = co
	goto e
Y:
	o = aL
	aM = w + 16
	goto Z
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	if o == 0 {
		goto ai
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+28))
	W = cf
	x = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != x {
		goto ak
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if ch&64 != 0 {
		goto al
	}
	aR = -1
am:
	ae = aR
t:
	af = V
	ag = ae + 1
an:
	aS = ag - 1
	if uint32(af) <= uint32(aS) {
		goto ao
	}
	aT = aS
ap:
	cj = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj+aT*20)+11)))
	if ck&6 != 0 {
		goto ah
	}
aq:
	aU = ag + 1
	goto ab
ai:
	ce = *(*int32)(unsafe.Add(a, uint32(p)+20))
	af = ce
	ag = T
	goto an
ak:
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if o == X {
		ae = x
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if Y == cg {
		goto ar
	}
as:
	W = W + 20
	x = x + 1
	goto aj
ar:
	Z = 0
	if Y == Z {
		ad = Z
		goto u
	}
	aa = o + 16
	ab = X + 16
	aN = Y
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aO == aP {
		goto au
	}
	ad = aO - aP
u:
	if ad == 0 {
		ae = x
		goto t
	}
	goto as
au:
	ac = 1
	aQ = aN - ac
	if aQ != 0 {
		aa = aa + ac
		ab = ab + ac
		aN = aQ
		goto at
	}
	ad = Z
	goto u
al:
	aR = V
	goto am
ao:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if ci&64 == 0 {
		goto aq
	}
	aT = af
	goto ap
ad:
	y = aX
	aY = d + 16
	goto ae
af:
	if y != 0 {
		goto av
	}
	if ah&1 != 0 {
		goto aw
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	cJ = *(*int32)(unsafe.Add(a, uint32(al)+28))
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = cJ + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	h = al + a5<<4 + 32
	z = a5
ax:
	a6 = z - 1
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if uint32(a7) <= uint32(a6) {
		goto ay
	}
	a8 = a6
az:
	cM = *(*int32)(unsafe.Add(a, uint32(am)+28))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM+a8*20)+11)))
	if cN&6 == 0 {
		goto v
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cO == 10 {
		goto aA
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cR&12 != 0 {
		goto aB
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if cV != 0 {
		goto aC
	}
aD:
	m.StepsLeft = b - 1
	A = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(A))) = 111669149697
	eE = *(*int64)(unsafe.Add(a, uint32(d)))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = cY
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = eE
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	I = z
k:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = I + 1
	bg = base.B2i32(y != 0)
	goto ag
av:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 0
	m.StepsLeft = b - 1
	aZ = Fn3289(m, g, y, c+108, c+88)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aZ != 0 {
		cB = *(*int32)(unsafe.Add(a, uint32(c)+108))
		h = aZ
		z = cB
		goto ax
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cv&6 == 0 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = l0 + cw
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+9)))
	if cx == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	cy = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = cy - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	if a1 != 0 {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.StepsLeft = b - 1
	Fn4646(m, cz)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto c
aw:
	a2 = 0
	m.StepsLeft = b - 1
	Fn4470(m, a2, 8527971, a2)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cD&6 == 0 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = l0 + cE
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+9)))
	if cF == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	cG = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cG - 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	if a4 != 0 {
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.StepsLeft = b - 1
	Fn4646(m, cH)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto c
v:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bc&65280 == 0 {
		H = d
		goto w
	}
	if bc&255 == 10 {
		goto aE
	}
	an = d
aF:
	bf = *(*int32)(unsafe.Add(a, uint32(an)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = c0 + 1
	H = an
w:
	eF = *(*int64)(unsafe.Add(a, uint32(H)))
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c1
	*(*int64)(unsafe.Add(a, uint32(h))) = eF
	I = z
	goto k
ay:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(am)+5)))
	if cL&64 == 0 {
		goto v
	}
	a8 = a7
	goto az
aA:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	cP = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cP + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	I = z
	goto k
aB:
	m.StepsLeft = b - 1
	q = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = 111669149698
	eD = *(*int64)(unsafe.Add(a, uint32(d)))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = cT
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = eD
	ba = 778
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	cU = *(*int32)(unsafe.Add(a, uint32(c)+108))
	I = cU
	goto k
aC:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	cW = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cW + 1
	goto aD
aE:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	be = bd + 8
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+17)))
	if cZ == 0 {
		H = be
		goto w
	}
	an = be
	goto aF
aG:
	m.StepsLeft = b - 1
	i = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, J, f, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if i == 0 {
		goto aH
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+64))
	bp = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if bp != 0 {
		goto aI
	}
aJ:
	bq = 0
	r = R
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	dm = m.T0[dl].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm != 0 {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, _consts[29]))
	if do != 0 {
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(B)+8))
	m.StepsLeft = b - 1
	s = m.T0[dp].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, _consts[29]))
	if dr != 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if br == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	m.T0[br].(func(*base.Module, int32, int32))(m, i, c+88)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, _consts[29]))
	if dt != 0 {
		goto b
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	switch du - 4 {
	case 0:
		goto l
	default:
		goto N
	case 2:
		goto aL
	}
O:
	bh = *(*int32)(unsafe.Add(a, uint32(J)+256))
	if bh != 0 {
		goto aG
	}
	goto P
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+16)))
	bk = bj + 8
	ao = c3
	goto R
s:
	K = bl
	goto j
T:
	bl = 8535465
	goto s
S:
	K = 8542427
	goto j
U:
	c4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	K = c6 + 16
	goto j
aH:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if da&6 == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = l0 + db
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+9)))
	if dc == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ap)))
	dd = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = dd - 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	if bn != 0 {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	Fn4646(m, de)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
m:
	dg = *(*int32)(unsafe.Add(a, _consts[29]))
	if dg != 0 {
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dh
	bo = 0
	m.StepsLeft = b - 1
	di = Fn527(m, bo, bo, 8464685, c+32)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto c
aI:
	m.StepsLeft = b - 1
	m.T0[bp].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto aJ
n:
	ei = *(*int32)(unsafe.Add(a, uint32(B)+16))
	m.StepsLeft = b - 1
	m.T0[ei].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bT = aD + 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bT
	bq = aC
	r = bT
	goto aK
l:
	if bq&1 != 0 {
		goto aM
	}
	ax = r - 1
	dW = *(*int32)(unsafe.Add(a, _consts[39]))
	bK = *(*int32)(unsafe.Add(a, _consts[40]))
	if 17 <= uint32(dW-bK) {
		goto aN
	}
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	bL = Fn3284(m, dY, ax, 1)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	ay = bL
aO:
	O = ay + r<<4
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if d0 == 10 {
		goto aP
	}
	n = s
aQ:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if d2 != 0 {
		goto aR
	}
	az = ay
aS:
	d5 = *(*int32)(unsafe.Add(a, uint32(az)+28))
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = d5 + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if uint32(bN) <= uint32(ax) {
		goto aT
	}
	bO = ax
aU:
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8+bO*20)+11)))
	if d9&2 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	F = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = 111669149697
	eI = *(*int64)(unsafe.Add(a, uint32(n)))
	eb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = bP
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = eb
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(O+40))) = 778
	*(*int32)(unsafe.Add(a, uint32(O+32))) = F
	ec = *(*int32)(unsafe.Add(a, uint32(g)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	if aB != 0 {
		goto aV
	}
	bR = 12714048
aW:
	ed = *(*int32)(unsafe.Add(a, uint32(bR)))
	ee = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ee
	if aB != 0 {
		goto aX
	}
	bS = 8762000
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ed
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8599415, c+48)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, _consts[29]))
	if eg == 0 {
		aC = bP
		aD = r
		goto n
	}
	goto b
aL:
	e = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < aq {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aq <= 47 {
		goto aZ
	}
a0:
	L = e + 16
	bs = c + 84
	C = 0
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	as = base.B2i32(dw == 45)
	at = int32(*(*int8)(unsafe.Add(a, uint32(L+as))))
	if base.B2i32(at == 48)&base.B2i32(2 <= uint32(ar)) != 0 {
		u = C
		goto d
	}
	bt = ar - as
	bu = 10
	if base.B2i32(bu < bt)|base.B2i32(bt == bu)&base.B2i32(51 <= at) != 0 {
		u = C
		goto d
	}
	t = at - 48
	N = as + 1
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = t
	if ar == N {
		goto a2
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(L+N))))
	bv = (dy - 48) & 255
	if 9 < uint32(bv) {
		u = C
		goto d
	}
	t = t*10 + bv
	N = N + 1
	goto a1
f:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 0
	m.StepsLeft = b - 1
	D = Fn3289(m, g, e, c+108, c+88)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if D == 0 {
		goto a3
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if dB == 10 {
		goto a4
	}
	l = s
a5:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if dD != 0 {
		goto a6
	}
a7:
	au = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bz = au - 1
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if uint32(bA) <= uint32(bz) {
		goto a8
	}
	bB = bz
a9:
	dH = *(*int32)(unsafe.Add(a, uint32(av)+28))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH+bB*20)+11)))
	if dI&2 == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	E = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(E))) = 111669149697
	eG = *(*int64)(unsafe.Add(a, uint32(l)))
	dK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = dK
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	bC = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if aw != 0 {
		goto ba
	}
	bD = 12714048
bb:
	dM = *(*int32)(unsafe.Add(a, uint32(bD)))
	dN = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dN
	if aw != 0 {
		goto bc
	}
	bE = 8762000
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dM
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = au
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8599415, c - -64)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, _consts[29]))
	if dP == 0 {
		goto z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bF&64 != 0 {
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	bG = dQ - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto b
	}
	if bF&128 != 0 {
		goto r
	}
be:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
aZ:
	if aq != 45 {
		goto f
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((dv-58)&255) < 246 {
		goto f
	}
	goto a0
bf:
	if u != 0 {
		goto l
	}
	goto f
d:
	goto bf
a2:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if dx == 45 {
		goto bg
	}
	if t < 0 {
		u = C
		goto d
	}
bh:
	u = 1
	goto d
bg:
	if t-1 < 0 {
		u = C
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0 - t
	goto bh
z:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bH&64 != 0 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = dT - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto o
	}
	if bH&128 != 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
o:
	aC = 1
	aD = au
	goto n
y:
	eH = *(*int64)(unsafe.Add(a, uint32(l)))
	dS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = dS
	*(*int64)(unsafe.Add(a, uint32(D))) = eH
	goto z
a3:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bw&64 != 0 {
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = dA - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto b
	}
	if bw&128 == 0 {
		goto be
	}
	goto r
a4:
	dC = *(*int32)(unsafe.Add(a, uint32(s)))
	l = dC + 8
	goto a5
a6:
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	dE = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = dE + 1
	goto a7
a8:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(av)+5)))
	if dG&64 == 0 {
		goto y
	}
	bB = bA
	goto a9
ba:
	bD = aw + 4
	goto bb
bc:
	bE = 8665129
	goto bd
bi:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto o
aM:
	bJ = 0
	m.StepsLeft = b - 1
	Fn4470(m, bJ, 8527971, bJ)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto b
aN:
	*(*int32)(unsafe.Add(a, _consts[40])) = bK + 16
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = dX
	goto aO
aP:
	d1 = *(*int32)(unsafe.Add(a, uint32(s)))
	n = d1 + 8
	goto aQ
aR:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = d3 + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	az = d4
	goto aS
x:
	eJ = *(*int64)(unsafe.Add(a, uint32(n)))
	eh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(O+40))) = eh
	*(*int64)(unsafe.Add(a, uint32(O+32))) = eJ
	aC = 0
	aD = r
	goto n
aT:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+5)))
	if d7&64 == 0 {
		goto x
	}
	bO = bN
	goto aU
aV:
	bR = aB + 4
	goto aW
aX:
	bS = 8665129
	goto aY
F:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto G
H:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+16)))
	bW = bV + 8
	aE = em
	goto I
q:
	P = bX
	goto g
K:
	bX = 8535465
	goto q
J:
	P = 8542427
	goto g
L:
	en = *(*int32)(unsafe.Add(a, uint32(bW)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	P = ep + 16
	goto g
}
func Fn4399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ct, c, e, cu, D, cv, cw, cx, cy, a2, a3, cz, cA, ab, ac int32
	var cB, a4, ad, a5, E, F, cC, a6, cD, cE, a7, ae, a8, af, ag, cF int32
	var cG, cH, t, u, a9, ba, ah, ai, bb, cI, bc, h, cJ, aj, bd, G int32
	var be, bf, ak, cK, cL, v, bg, bh, cM, cN, al, bi, bj, H, bk, bl int32
	var I, bm, am, bn, l, bo, cO, cP, cQ, cR, an, bp, i, n, bq, J int32
	var ao, br, cS, cT, K, L, cU, cV, ap, cW, bs, aq, ar, as, bt, bu int32
	var bv, at, bw, au, cX, f, cY, bx, cZ, c0, c1, c2, c3, c4, r, by int32
	var c5, c6, c7, av, c8, bz, c9, aw, da, db, dc, dd, ax, de, df, dg int32
	var ay, bA, dh, di, dj, dk, dl, N, bB, bC, bD, dm, dn, O, do, dp int32
	var dq, dr, az, ds, dt, s, j, aA, bE, bF, bG, du, aB, dv, dw, dx int32
	var dy, dz, aC, bH, aD, dA, bI, dB, aE, dC, dD, dE, bJ, bK, w, P int32
	var aF, dF, bL, dG, aG, dH, y, dI, bM, aH, bN, Q, aI, aJ, aK, bO int32
	var dJ, dK, aL, aM, dL, bP, aN, bQ, R, S, dM, bR, dN, dO, bS, aO int32
	var bT, aP, z, dP, dQ, o, p, dR, dS, bU, bV, dT, dU, dV, dW, T int32
	var dX, dY, dZ, d0, d1, bW, d2, bX, d3, q, d4, bY, bZ, d5, d6, b0 int32
	var d7, d8, d9, ea, eb, b1, ec, ed, ee, ef, eg, U, eh, aQ, ei, b2 int32
	var ej, ek, b3, el, aR, b4, em, en, aS, aT, eo, b5, aU, b6, V, W int32
	var ep, b7, eq, er, b8, aV, b9, aW, A, aX, es, ca, et, eu, cb, ev int32
	var ew, ex, ey, ez, eA, cc, eB, cd, eC, eD, ce, eE, B, eF, eG, eH int32
	var aY, eI, eJ, eK, x, eL, eM, eN, eO, eP, eQ, cf, eR, cg, ch, eS int32
	var eT, aZ, eU, a0, eV, g, ci, cj, ck, cl, cm, cn, co, X, cp, eW int32
	var eX, C, eY, eZ, e0, e1, e2, cq, Y, Z, e3, cr, e4, e5, e6, e7 int32
	var e8, a1, e9, fa, fb, fc, k, fd, cs, fe, ff, fg, d int32
	_, _, _, _ = cz, dJ, em, eO
	aa = 0
	ct = m.G0
	c = ct - 112
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 != 3 {
		goto Z
	}
	D = aa
aa:
	if l3 == 0 {
		goto x
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e != cv {
		goto x
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	i = cw
	n = cx
ab:
	if 16 <= i {
		goto ac
	}
	if i < 0 {
		goto ad
	}
	if i == 0 {
		y = n
		goto f
	}
	f = n
y:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(cY)))
	if bx == 0 {
		goto ae
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	da = Fn4400(m, f, l1, bx, l0, l4)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da == 0 {
		goto af
	}
	if l3 == 0 {
		goto d
	}
	di = *(*int32)(unsafe.Add(a, _consts[41]))
	if di != 1720 {
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aw)+240))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+20))
	if dk != 2725 {
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)+252))
	if dl != 0 {
		goto d
	}
	N = 0
	bB = *(*int32)(unsafe.Add(a, _consts[28]))
	if bB == N {
		O = N
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if bC == 0 {
		O = N
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+52))
	if bD == 0 {
		O = N
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dn = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	O = base.B2i32(dm == dn)
m:
	if O != 0 {
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+5)))
	if dq&16 != 0 {
		goto d
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dr | 8
d:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if az == 0 {
		goto e
	}
	if base.B2i32(az == 10)|base.B2i32(5 < uint32(l2))|(base.B2i32(int32(1)<<(uint(l2)%32)&38 == 0)|base.B2i32(az == 8)) != 0 {
		g = l4
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ds
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8577564, c - -64)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	g = l4
c:
	d = g
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return d
Z:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+200))
	D = base.B2i32(cu == 0)
	goto aa
z:
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(eW) < 1073741824 {
		goto A
	}
	if X != 0 {
		goto ag
	}
ah:
	m.StepsLeft = b - 1
	C = Fn4378(m, l0)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if C == 0 {
		goto ai
	}
	if co != 0 {
		goto n
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+19)))
	if e0&64 == 0 {
		goto n
	}
	if l2 == 3 {
		goto aj
	}
	Y = 1
ak:
	m.StepsLeft = b - 1
	Z = Fn4396(m, C, l1)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cr&Y != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | cr
	m.StepsLeft = b - 1
	e4 = Fn4399(m, C, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = e6 & (Y ^ -1)
	k = e4
g:
	if cp == 0 {
		d = k
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	cs = fd - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cs
	if cs == 0 {
		goto al
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ff&-1008 != 0 {
		d = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, l0)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	d = k
	goto b
B:
	cn = ck
	co = cl
	X = cm
	cp = 0
	goto z
C:
	ck = ci
	cl = 1
	cm = cj
	goto B
e:
	d = 12715888
	goto b
h:
	if l2 == 3 {
		goto am
	}
	bV = 1
an:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dT&-1073741824 != 1073741824 {
		goto o
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if dU&64 != 0 {
		goto ao
	}
	T = l0
ap:
	dX = *(*int32)(unsafe.Add(a, uint32(T)+16))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+19)))
	if dY&64 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	dZ = Fn4396(m, T, l1)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if d1&bV == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	bW = Fn4399(m, T, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if bW != 12715888 {
		d = bW
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	g = l4
	goto c
p:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bO == 0 {
		goto aq
	}
	aL = bO
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aM+(dL|aL)<<2)))
	if bP == -1 {
		goto D
	}
	aN = bP + aM
	bQ = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if bQ == l1 {
		aP = aN
		goto E
	}
	R = aN
	S = bQ
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if base.B2i32(S == 0)|base.B2i32(dM != aL) != 0 {
		goto F
	}
	bR = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bR != dN {
		goto F
	}
	m.StepsLeft = b - 1
	dO = Fn10583(m, S+16, l1+16, bR)
	a = m.M
	b = m.StepsLeft
	if dO == 0 {
		aP = R
		goto E
	}
F:
	bS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bS == -1 {
		goto D
	}
	aO = bS + aM
	bT = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if bT != l1 {
		R = aO
		S = bT
		goto as
	}
	aP = aO
E:
	z = aP
at:
	if z == 0 {
		o = aJ
		p = aK
		goto h
	}
	if l3 == 0 {
		d = z
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aI)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dQ - z - 2
	d = z
	goto b
i:
	bM = -1
	aH = 0
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bN == aH {
		o = aH
		p = bM
		goto h
	}
	Q = bN
	aI = l0 + 24
	aJ = aH
	aK = bM
	goto p
q:
	if l3 == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	goto i
f:
	dI = *(*int32)(unsafe.Add(a, _consts[29]))
	if dI != 0 {
		goto e
	}
	o = y
	p = 0
	goto h
G:
	aG = 0
	if D == aG {
		y = aG
		goto f
	}
	m.StepsLeft = b - 1
	Fn4393(m, t, e, l1)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	y = aG
	goto f
r:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if dF != 0 {
		d = w
		goto b
	}
	bL = 1
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	if dG&bL == 0 {
		o = P
		p = aF
		goto h
	}
	ck = w
	cl = bL
	cm = P
	goto B
H:
	w = bJ
	P = 0
	aF = bK
	goto r
I:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if base.B2i32(int32(1)<<(uint(l2)%32)&38 == bE)|(base.B2i32(bF&7296 == bE)|base.B2i32(5 < uint32(l2))) != 0 {
		w = s
		P = j
		aF = aA
		goto r
	}
	if bF&128 == 0 {
		goto au
	}
av:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bH == 8 {
		goto aw
	}
	aE = 12715888
	if base.B2i32(bH == 0)&base.B2i32(l2 == 5) != 0 {
		d = aE
		goto b
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if dC&128 != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn3236(m, j, 8395837)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	d = aE
	goto b
x:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if cy != 0 {
		goto ay
	}
az:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cF != 0 {
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cG == 0 {
		goto q
	}
	if D == 0 {
		y = aa
		goto f
	}
	m.StepsLeft = b - 1
	Fn4390(m)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	y = aa
	goto f
aA:
	t = *(*int32)(unsafe.Add(a, uint32(ag)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u&14 == 0 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[42]))
	if a9 == 0 {
		goto aB
	}
	h = a9
aC:
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if cJ == h {
		goto s
	}
	if u&8 != 0 {
		goto aD
	}
aE:
	if u&4 != 0 {
		goto aF
	}
	cN = *(*int32)(unsafe.Add(a, uint32(t)+32))
	al = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	if h == 0 {
		goto aG
	}
	bi = 1
	if al == h {
		am = bi
		goto J
	}
	bj = al
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if h != H {
		goto aI
	}
	bk = 0
aJ:
	if bk != 0 {
		bj = H
		goto aH
	}
	if H != 0 {
		am = bi
		goto J
	}
	bl = h
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if I != 0 {
		goto aL
	}
	bm = 0
aM:
	if bm != 0 {
		bl = I
		goto aK
	}
	am = base.B2i32(I != 0)
J:
	bn = am
aN:
	if bn == 0 {
		goto G
	}
s:
	l = t
	bo = u
aO:
	if bo&16 != 0 {
		goto aP
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if cQ != 0 {
		goto aQ
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if cR&33554431 != 0 {
		goto aR
	}
	an = 0
aS:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if l3 != 0 {
		goto aT
	}
aU:
	i = bp
	n = an
	goto ab
ay:
	a2 = e + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a3 == 0 {
		goto aV
	}
	ab = a3
aW:
	ac = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ac+(cB|ab)<<2)))
	if a4 == -1 {
		goto K
	}
	ad = a4 + ac
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if a5 == l1 {
		af = ad
		goto L
	}
	E = ad
	F = a5
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if base.B2i32(F == 0)|base.B2i32(cC != ab) != 0 {
		goto M
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a6 != cD {
		goto M
	}
	m.StepsLeft = b - 1
	cE = Fn10583(m, F+16, l1+16, a6)
	a = m.M
	b = m.StepsLeft
	if cE == 0 {
		af = E
		goto L
	}
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if a7 == -1 {
		goto K
	}
	ae = a7 + ac
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if a8 != l1 {
		E = ae
		F = a8
		goto aX
	}
	af = ae
L:
	ag = af
aY:
	if ag != 0 {
		goto aA
	}
	goto az
aV:
	m.StepsLeft = b - 1
	cz = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = cA
	goto aW
K:
	ag = 0
	goto aY
a:
	m.StepsLeft = b
	return 0
aB:
	ba = 12716208
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ba)))
	if ah == 0 {
		goto a0
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if ai != 0 {
		goto a1
	}
a2:
	ba = ah + 32
	goto aZ
a3:
	h = bc
	goto aC
N:
	goto a3
a0:
	bc = 0
	goto N
a1:
	bb = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bb|base.B2i32(cI != 1) != 0 {
		bc = bb
		goto N
	}
	goto a2
aD:
	aj = 0
	if base.B2i32(h == aj)|base.B2i32(h == e) != 0 {
		v = aj
		goto t
	}
	bd = e
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if h != G {
		goto a5
	}
	be = 0
a6:
	if be != 0 {
		bd = G
		goto a4
	}
	if G == 0 {
		v = aj
		goto t
	}
	m.StepsLeft = b - 1
	bf = Fn4503(m, h+88, l1)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		goto O
	}
	ak = *(*int32)(unsafe.Add(a, uint32(bf)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if cK&4 == 0 {
		goto O
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if cL == h {
		v = ak
		goto t
	}
O:
	v = 0
t:
	if v != 0 {
		goto a7
	}
a8:
	if u&1 != 0 {
		goto s
	}
	goto aE
a5:
	be = G
	goto a6
a7:
	bg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bh = 16
	if base.B2i32(bg&bh == 0)|u&bh != 0 {
		l = v
		bo = bg
		goto aO
	}
	goto a8
aF:
	cM = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if cM != e {
		goto q
	}
	goto G
aG:
	bn = 0
	goto aN
aI:
	bk = H
	goto aJ
aL:
	bm = base.B2i32(al != I)
	goto aM
aP:
	if D == 0 {
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cO
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8605631, c+80)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto i
aQ:
	if l3 == 0 {
		f = l
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	f = l
	goto y
aR:
	an = l
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	goto aU
ac:
	bq = l0 + i
	if n != 0 {
		s = bq
		j = n
		aA = i
		goto I
	}
	bJ = bq
	bK = i
	goto H
ad:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J == 0 {
		o = n
		p = i
		goto h
	}
	ao = l0 + 24
	if i == -1 {
		goto a9
	}
	br = -2 - i
	cS = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if uint32(cS*24) <= uint32(br) {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(J)+16))
	K = cT + br
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if L == l1 {
		d = K
		goto b
	}
	if L == 0 {
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, uint32(K)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cU != cV {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ap != cW {
		goto j
	}
	bs = 16
	aq = 0
	if ap == aq {
		au = aq
		goto P
	}
	ar = L + bs
	as = l1 + bs
	bt = ap
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bu == bv {
		goto bb
	}
	au = bu - bv
P:
	if au == 0 {
		d = K
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = -1
	cX = *(*int32)(unsafe.Add(a, uint32(ao)))
	Q = cX
	aI = ao
	aJ = n
	aK = i
	goto p
a9:
	Q = J
	aI = ao
	aJ = n
	aK = -1
	goto p
bb:
	at = 1
	bw = bt - at
	if bw != 0 {
		ar = ar + at
		as = as + at
		bt = bw
		goto ba
	}
	au = aq
	goto P
ae:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if cZ&2 != 0 {
		goto bc
	}
	if l3 != 0 {
		goto bd
	}
be:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	r = l0 + c4
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if by == 0 {
		ci = r
		cj = f
		goto C
	}
	if base.B2i32(int32(1)<<(uint(l2)%32)&38 == 0)|base.B2i32(5 < uint32(l2)) != 0 {
		d = r
		goto b
	}
	if by != 8 {
		goto bf
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(l4))) = av
	if bz&65280 == 0 {
		g = l4
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = c9 + 1
	g = l4
	goto c
bc:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c1
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8620489, c+48)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto e
bd:
	c3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c3 | 2
	goto be
bf:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c6
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8577564, c+32)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	d = r
	goto b
af:
	dc = *(*int32)(unsafe.Add(a, _consts[29]))
	if dc != 0 {
		goto e
	}
	if l3 == 0 {
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, _consts[28]))
	ax = *(*int32)(unsafe.Add(a, uint32(dd)))
	if ax == 0 {
		goto k
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+24)))
	if de != 82 {
		goto k
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+25)))
	if df != 0 {
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dg | 2
k:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = l0 + ay
	dh = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if dh&33554431 == 0 {
		bJ = bA
		bK = ay
		goto H
	}
	s = bA
	j = f
	aA = ay
	goto I
au:
	bG = *(*int32)(unsafe.Add(a, _consts[42]))
	if bG == 0 {
		goto bg
	}
	aB = bG
bh:
	dv = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aB == dv {
		goto bi
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if dw&8 == 0 {
		goto bj
	}
	dx = *(*int32)(unsafe.Add(a, uint32(j)+32))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+20))
	m.StepsLeft = b - 1
	dz = Fn4392(m, dy, aB)
	a = m.M
	b = m.StepsLeft
	aC = dz
Q:
	if aC != 0 {
		w = s
		P = j
		aF = aA
		goto r
	}
	goto av
bg:
	m.StepsLeft = b - 1
	du = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	aB = du
	goto bh
bi:
	aC = 1
	goto Q
bj:
	aC = 0
	goto Q
aw:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	dA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(l4))) = aD
	if bI&65280 == 0 {
		g = l4
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = dB + 1
	g = l4
	goto c
ax:
	m.StepsLeft = b - 1
	Fn3234(m, j)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	d = aE
	goto b
aq:
	m.StepsLeft = b - 1
	dJ = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = dK
	goto ar
D:
	z = 0
	goto at
am:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+212))
	if dS != 0 {
		goto bk
	}
	bU = 1
bl:
	bV = bU
	goto an
bk:
	bU = 8
	goto bl
o:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 != 3 {
		goto R
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bX)+212))
	if d3 == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	q = Fn4396(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	bZ = bY & 8
	if bZ == 0 {
		goto bm
	}
	if bY&1 != 0 {
		goto u
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+200))
	if eA != 0 {
		ce = q
		goto S
	}
u:
	cg = 12715888
	ch = base.B2i32(bZ == 0)
bn:
	cn = cg
	co = 0
	X = o
	cp = ch
	goto z
ao:
	m.StepsLeft = b - 1
	dV = Fn4372(m, l0)
	a = m.M
	b = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	T = dW
	goto ap
v:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	g = a0
	goto c
w:
	m.StepsLeft = b - 1
	Fn4630(m, l0)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	g = aZ
	goto c
bo:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4404(m, eS, l1)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto e
bp:
	if p == 0 {
		goto bo
	}
	cg = cc
	ch = 0
	goto bn
T:
	eF = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = eF | 1
	m.StepsLeft = b - 1
	Fn4403(m, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = eH & -2
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if aY == 0 {
		goto bq
	}
	if base.B2i32(aY == 10)|base.B2i32(5 < uint32(l2))|(base.B2i32(int32(1)<<(uint(l2)%32)&38 == 0)|base.B2i32(aY == 8)) != 0 {
		x = l4
		goto U
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eJ
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8426202, c+16)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	x = l4
U:
	if o != 0 {
		goto br
	}
bs:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = eQ - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cf
	if cf == 0 {
		a0 = x
		goto v
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if eR&-1008 == 0 {
		aZ = x
		goto w
	}
	g = x
	goto c
S:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = eE + 1
	B = ce
	goto T
R:
	cc = 12715888
	eB = *(*int32)(unsafe.Add(a, uint32(bX)+200))
	if eB == 0 {
		ci = cc
		cj = o
		goto C
	}
	m.StepsLeft = b - 1
	cd = Fn4396(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if eD&1 != 0 {
		goto bp
	}
	ce = cd
	goto S
bm:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d5 + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d6 | 8
	b0 = c + 96
	m.StepsLeft = b - 1
	Fn4402(m, l0, l1, b0)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d8 & -9
	m.StepsLeft = b - 1
	d9 = Fn4685(m, b0)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 == 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+96)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if 16 <= p {
		goto bu
	}
	if 0 <= p {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aR == 0 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b4 == 0 {
		goto bv
	}
	aS = b4
bw:
	aT = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aT+(eo|aS)<<2)))
	if b5 == -1 {
		goto V
	}
	aU = b5 + aT
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	if b6 == l1 {
		aW = aU
		goto W
	}
	V = aU
	W = b6
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if base.B2i32(W == 0)|base.B2i32(ep != aS) != 0 {
		goto X
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b7 != eq {
		goto X
	}
	m.StepsLeft = b - 1
	er = Fn10583(m, W+16, l1+16, b7)
	a = m.M
	b = m.StepsLeft
	if er == 0 {
		aW = V
		goto W
	}
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if b8 == -1 {
		goto V
	}
	aV = b8 + aT
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if b9 != l1 {
		V = aV
		W = b9
		goto bx
	}
	aW = aV
W:
	A = aW
by:
	if A == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	es = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(l4))) = aX
	if ca&65280 != 0 {
		goto bz
	}
bA:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = eu - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cb
	if cb == 0 {
		a0 = l4
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ev&-1008 == 0 {
		aZ = l4
		goto w
	}
	g = l4
	goto c
bt:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = eb - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b1
	if b1 == 0 {
		goto bB
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ed&-1008 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4630(m, l0)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
Y:
	m.StepsLeft = b - 1
	Fn4647(m, c+96)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto e
bB:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto Y
l:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+200))
	if ex == 0 {
		goto u
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ey&1 != 0 {
		goto u
	}
	B = q
	goto T
bu:
	U = l0 + p
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if eh == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	ei = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(l4))) = aQ
	if b2&65280 != 0 {
		goto bC
	}
bD:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)))
	b3 = ek - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b3
	if b3 == 0 {
		a0 = l4
		goto v
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if el&-1008 != 0 {
		g = l4
		goto c
	}
	aZ = l4
	goto w
bC:
	ej = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ej + 1
	goto bD
bv:
	m.StepsLeft = b - 1
	em = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	en = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = en
	goto bw
V:
	A = 0
	goto by
bz:
	et = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = et + 1
	goto bA
bq:
	x = 12715888
	goto U
br:
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+200))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	m.StepsLeft = b - 1
	eO = Fn3275(m, o, x, int32(uint32(eN)>>31), 1)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto bs
A:
	a1 = 12715888
	if l2 == 3 {
		k = a1
		goto g
	}
	if X != 0 {
		goto bE
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = fb
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8621279, c)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	k = a1
	goto g
ag:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+12)))
	if eX&4 == 0 {
		goto A
	}
	goto ah
ai:
	k = 12715888
	goto g
n:
	m.StepsLeft = b - 1
	e7 = Fn4399(m, C, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	k = e7
	goto g
aj:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+212))
	if e2 != 0 {
		goto bF
	}
	cq = 1
bG:
	Y = cq
	goto ak
bF:
	cq = 8
	goto bG
bE:
	m.StepsLeft = b - 1
	Fn4405(m, X, l1)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	k = a1
	goto g
al:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	d = k
	goto b
}
func Fn4408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, cj, c, ak, al, g, am, ck, cl, cm, cn, a3, a4, co, cp, an int32
	var ao, cq, a5, ap, a6, K, L, cr, a7, cs, ct, a8, aq, a9, ar, as int32
	var cu, cv, cw, r, s, ba, bb, at, au, bc, cx, bd, h, cy, av, be int32
	var N, bf, bg, aw, cz, cA, t, bh, bi, cB, cC, ax, bj, bk, O, bl int32
	var bm, P, bn, ay, bo, k, bp, bq, br, cD, cE, cF, cG, az, bs, l int32
	var u, bt, e, cH, bu, cI, cJ, cK, cL, cM, bv, cN, cO, bw, cP, aA int32
	var cQ, cR, Q, bx, cS, cT, cU, cV, aB, cW, cX, cY, by, cZ, aC, bz int32
	var c0, aD, c1, c2, c3, c4, c5, aE, c6, c7, bA, c8, aF, c9, da, bB int32
	var db, aG, i, R, n, S, T, dc, dd, de, df, aH, dg, dh, bC, di int32
	var C, D, dj, dk, dl, aI, bD, dm, aJ, dn, do, dp, dq, dr, aK, ds int32
	var bE, bF, bG, bH, p, v, E, U, V, dt, du, bI, dv, bJ, dw, bK int32
	var dx, F, aL, dy, bL, aM, w, x, aN, y, bM, dz, dA, bN, bO, dB int32
	var aO, bP, dC, dD, aP, aQ, dE, bQ, aR, bR, W, X, dF, bS, dG, dH int32
	var bT, aS, bU, aT, Y, dI, bV, dJ, G, z, H, dK, dL, dM, dN, Z int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, A, dZ, d0, d1, d2 int32
	var d3, bW, bX, d4, aU, d5, d6, d7, bY, d8, d9, ea, eb, ec, ed, ee int32
	var ef, aa, ab, eg, bZ, eh, ac, ei, b0, b1, ej, ek, el, em, b2, en int32
	var eo, ep, eq, er, es, et, eu, ad, ae, ev, ew, aV, b3, b4, ex, aW int32
	var b5, ey, ez, eA, b6, eB, o, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, b7, eM, I, j, af, ag, ah, b8, b9, eN, aX, eO, eP, aY, eQ int32
	var eR, eS, ca, eT, aZ, eU, B, eV, eW, eX, f, a0, eY, cb, J, cc int32
	var eZ, a1, e0, e1, cd, ce, cf, e2, a2, cg, e3, ai, e4, e5, ch, e6 int32
	var q, e7, e8, ci, e9, fa, d int32
	var fb, fc, fd, fe int64
	_, _, _ = co, dC, eF
	aj = 0
	cj = m.G0
	c = cj - 80
	m.G0 = c
	ak = l2 + 4
	al = l2 + 8
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(g)+204))
	if l3 == aj {
		goto s
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g != ck {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	l = cl
	u = cm
R:
	if 15 < l {
		goto S
	}
	if l < 0 {
		w = u
		x = l
		goto d
	}
	if l == 0 {
		F = u
		goto e
	}
	e = u
t:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bu = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if bu == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	cO = Fn4401(m, e)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		Q = 1
		goto k
	}
	bw = 0
	cP = *(*int32)(unsafe.Add(a, _consts[28]))
	aA = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	if aA == l0 {
		Q = bw
		goto k
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if cQ&-1073741824 == 1073741824 {
		goto U
	}
V:
	Q = 1
k:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q != 0 {
		goto W
	}
	if bx&512 != 0 {
		goto X
	}
	if l3 == 0 {
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, _consts[28]))
	aB = *(*int32)(unsafe.Add(a, uint32(cV)))
	if aB == 0 {
		goto f
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+24)))
	if cW != 24 {
		goto f
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+25)))
	if cX != 0 {
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cY | 4
f:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cZ&33554431 != 0 {
		aG = by
		goto u
	}
	aC = by
Y:
	bF = l0 + aC
	bG = aC
Z:
	bH = 0
	p = bF
	v = bH
	E = bG
	U = bH
	V = 1
l:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if dt != 0 {
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bJ&1 == 0 {
		G = v
		z = E
		H = U
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(bJ&4 == 0)|base.B2i32(uint32(dw) < 1073741824) != 0 {
		aa = v
		ab = E
		goto m
	}
ab:
	m.StepsLeft = b - 1
	et = Fn4409(m, l0, l1, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	d = et
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
h:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	b8 = *(*int32)(unsafe.Add(a, _consts[28]))
	if b8 == ah {
		aX = ah
		goto v
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if b9 == 0 {
		aX = ah
		goto v
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	aX = int32(uint32(eN) >> 31)
v:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if eO == 0 {
		B = j
		goto w
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if eP == 10 {
		goto ac
	}
	aZ = j
ad:
	eU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eU
	B = aZ
w:
	eV = *(*int32)(unsafe.Add(a, uint32(I)))
	eW = *(*int32)(unsafe.Add(a, uint32(af)))
	eX = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(B))) = eV
	f = B
ae:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a0 == 0 {
		d = f
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a0)))
	cb = eY - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cb
	if cb == 0 {
		goto af
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e9 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if e9&-1008 != 0 {
		d = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, ci)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	d = f
	goto b
x:
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	ev = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ew + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ev
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fd
	aV = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[28]))
	if b3 == aV {
		aW = aV
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	if b4 == 0 {
		aW = aV
		goto y
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	aW = int32(uint32(ex) >> 31)
y:
	b5 = c + 32
	m.StepsLeft = b - 1
	ey = Fn3237(m, ae, b5, aW)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = eA - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b6
	if b6 == 0 {
		goto ag
	}
	if ey == 0 {
		goto ah
	}
	b7 = c + 32
	eM = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = eM & -4
	I = b7
	j = ad
	af = b7 | 4
	ag = c + 40
	goto h
i:
	d = l2
	goto b
z:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto i
m:
	if 16 <= ab {
		goto ai
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	if b1&8192 != 0 {
		goto aj
	}
	if b1&32768 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	ek = Fn4411(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek != 0 {
		goto A
	}
	d = 12715904
	goto b
ak:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741823 < uint32(ef) {
		goto ab
	}
	aa = G
	ab = z
	goto m
al:
	if z != 0 {
		goto am
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4404(m, ed, l1)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	d = 12715904
	goto b
B:
	m.StepsLeft = b - 1
	Fn4630(m, l0)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto i
g:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dK&-1073741824 != 1073741824 {
		goto n
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if dL&64 != 0 {
		goto an
	}
	Z = l0
ao:
	dO = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+19)))
	if dP&64 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	dQ = Fn4396(m, Z, l1)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if dS&2 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	dT = Fn4408(m, Z, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	d = dT
	goto b
d:
	aN = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == aN {
		G = w
		z = x
		H = aN
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 2 <= uint32(bM) {
		goto ap
	}
	aO = y
aq:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bP == 0 {
		goto ar
	}
	aP = bP
as:
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(aQ+(dE|aP)<<2)))
	if bQ == -1 {
		goto C
	}
	aR = bQ + aQ
	bR = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if bR == l1 {
		aT = aR
		goto D
	}
	W = aR
	X = bR
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if base.B2i32(X == 0)|base.B2i32(dF != aP) != 0 {
		goto E
	}
	bS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bS != dG {
		goto E
	}
	m.StepsLeft = b - 1
	dH = Fn10583(m, X+16, l1+16, bS)
	a = m.M
	b = m.StepsLeft
	if dH == 0 {
		aT = W
		goto D
	}
E:
	bT = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if bT == -1 {
		goto C
	}
	aS = bT + aQ
	bU = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if bU != l1 {
		W = aS
		X = bU
		goto at
	}
	aT = aS
D:
	Y = aT
au:
	if Y == 0 {
		G = w
		z = x
		H = aN
		goto g
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if dI == 0 {
		I = l2
		j = Y
		af = ak
		ag = al
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = dJ + 1
	I = l2
	j = Y
	af = ak
	ag = al
	goto h
o:
	bL = -1
	aM = 0
	if l3 == aM {
		w = aM
		x = bL
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	w = aM
	x = bL
	goto d
e:
	aL = 0
	dy = *(*int32)(unsafe.Add(a, _consts[29]))
	if dy == aL {
		G = F
		z = aL
		H = aL
		goto g
	}
	d = 12715904
	goto b
F:
	bK = 0
	if am != 0 {
		F = bK
		goto e
	}
	m.StepsLeft = b - 1
	Fn4393(m, r, g, l1)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	F = bK
	goto e
G:
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if T&7296 != 0 {
		goto av
	}
	bC = S
aw:
	p = n
	v = i
	E = R
	U = bC
	V = 0
	goto l
s:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if cn != 0 {
		goto ax
	}
ay:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cu != 0 {
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cv == 0 {
		goto o
	}
	if am != 0 {
		F = aj
		goto e
	}
	m.StepsLeft = b - 1
	Fn4390(m)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	F = aj
	goto e
az:
	r = *(*int32)(unsafe.Add(a, uint32(as)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s&14 == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, _consts[42]))
	if ba == 0 {
		goto aA
	}
	h = ba
aB:
	cy = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if cy == h {
		goto p
	}
	if s&8 != 0 {
		goto aC
	}
aD:
	if s&4 != 0 {
		goto aE
	}
	cC = *(*int32)(unsafe.Add(a, uint32(r)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(cC)+20))
	if h == 0 {
		goto aF
	}
	bj = 1
	if ax == h {
		ay = bj
		goto H
	}
	bk = ax
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if h != O {
		goto aH
	}
	bl = 0
aI:
	if bl != 0 {
		bk = O
		goto aG
	}
	if O != 0 {
		ay = bj
		goto H
	}
	bm = h
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if P != 0 {
		goto aK
	}
	bn = 0
aL:
	if bn != 0 {
		bm = P
		goto aJ
	}
	ay = base.B2i32(P != 0)
H:
	bo = ay
aM:
	if bo == 0 {
		goto F
	}
p:
	k = r
	bp = s
aN:
	if bp&16 != 0 {
		goto aO
	}
	cF = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if cF != 0 {
		goto aP
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if cG&33554431 != 0 {
		goto aQ
	}
	az = 0
aR:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if l3 != 0 {
		goto aS
	}
aT:
	l = bs
	u = az
	goto R
ax:
	a3 = g + 88
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 0 {
		goto aU
	}
	an = a4
aV:
	ao = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ao+(cq|an)<<2)))
	if a5 == -1 {
		goto I
	}
	ap = a5 + ao
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if a6 == l1 {
		ar = ap
		goto J
	}
	K = ap
	L = a6
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if base.B2i32(L == 0)|base.B2i32(cr != an) != 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a7 != cs {
		goto K
	}
	m.StepsLeft = b - 1
	ct = Fn10583(m, L+16, l1+16, a7)
	a = m.M
	b = m.StepsLeft
	if ct == 0 {
		ar = K
		goto J
	}
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if a8 == -1 {
		goto I
	}
	aq = a8 + ao
	a9 = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if a9 != l1 {
		K = aq
		L = a9
		goto aW
	}
	ar = aq
J:
	as = ar
aX:
	if as != 0 {
		goto az
	}
	goto ay
aU:
	m.StepsLeft = b - 1
	co = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = cp
	goto aV
I:
	as = 0
	goto aX
a:
	m.StepsLeft = b
	return 0
aA:
	bb = 12716208
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(bb)))
	if at == 0 {
		goto aZ
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if au != 0 {
		goto a0
	}
a1:
	bb = at + 32
	goto aY
a2:
	h = bd
	goto aB
L:
	goto a2
aZ:
	bd = 0
	goto L
a0:
	bc = *(*int32)(unsafe.Add(a, uint32(au)+12))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bc|base.B2i32(cx != 1) != 0 {
		bd = bc
		goto L
	}
	goto a1
aC:
	av = 0
	if base.B2i32(h == av)|base.B2i32(h == g) != 0 {
		t = av
		goto q
	}
	be = g
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if h != N {
		goto a4
	}
	bf = 0
a5:
	if bf != 0 {
		be = N
		goto a3
	}
	if N == 0 {
		t = av
		goto q
	}
	m.StepsLeft = b - 1
	bg = Fn4503(m, h+88, l1)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bg)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if cz&4 == 0 {
		goto M
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if cA == h {
		t = aw
		goto q
	}
M:
	t = 0
q:
	if t != 0 {
		goto a6
	}
a7:
	if s&1 != 0 {
		goto p
	}
	goto aD
a4:
	bf = N
	goto a5
a6:
	bh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bi = 16
	if base.B2i32(bh&bi == 0)|s&bi != 0 {
		k = t
		bp = bh
		goto aN
	}
	goto a7
aE:
	cB = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if cB != g {
		goto o
	}
	goto F
aF:
	bo = 0
	goto aM
aH:
	bl = O
	goto aI
aK:
	bn = base.B2i32(ax != P)
	goto aL
aO:
	bq = -1
	br = 0
	if am != 0 {
		w = br
		x = bq
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cD
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8605631, c+16)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	w = br
	x = bq
	goto d
aP:
	if l3 == 0 {
		e = k
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	e = k
	goto t
aQ:
	az = k
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	goto aT
S:
	bt = l0 + l
	if u != 0 {
		i = u
		R = l
		n = bt
		goto G
	}
	bF = bt
	bG = l
	goto Z
u:
	i = e
	R = aG
	n = l0 + aG
	goto G
W:
	if bx&7168 == 0 {
		goto N
	}
	bz = *(*int32)(unsafe.Add(a, _consts[42]))
	if bz == 0 {
		goto a8
	}
	aD = bz
a9:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aD == c1 {
		goto ba
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if c2&8 == 0 {
		goto bb
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	m.StepsLeft = b - 1
	c5 = Fn4392(m, c4, aD)
	a = m.M
	b = m.StepsLeft
	aE = c5
O:
	if aE != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn3236(m, e, 8395848)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	d = 12715904
	goto b
T:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if cI&2 != 0 {
		goto bc
	}
	if l3 != 0 {
		goto bd
	}
be:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cN&33554431 == 0 {
		aC = bv
		goto Y
	}
	aG = bv
	goto u
bc:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8620542, c)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	d = 12715904
	goto b
bd:
	cM = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cM | 4
	goto be
U:
	m.StepsLeft = b - 1
	cR = Fn4373(m, aA)
	a = m.M
	b = m.StepsLeft
	if cR == l0 {
		Q = bw
		goto k
	}
	goto V
X:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	m.StepsLeft = b - 1
	Fn4407(m, cT, l1, 0)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	d = 12715904
	goto b
N:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c7 + bA
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = 0
	m.StepsLeft = b - 1
	Fn3205(m, bu, l0, c8, aF, bA, l2, aF, aF)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = da - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bB
	if bB == 0 {
		goto z
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if db&-1008 == 0 {
		goto B
	}
	goto i
a8:
	m.StepsLeft = b - 1
	c0 = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	aD = c0
	goto a9
ba:
	aE = 1
	goto O
bb:
	aE = 0
	goto O
j:
	if D&128 == 0 {
		goto r
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if dj == 0 {
		goto r
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if dk&2 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3232(m, i)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	d = 12715904
	goto b
bf:
	di = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C = aH
	D = di
	goto j
av:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if dc != 0 {
		C = S
		D = T
		goto j
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if dd&1 != 0 {
		C = S
		D = T
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	df = *(*int32)(unsafe.Add(a, uint32(de)+204))
	if df == 0 {
		C = S
		D = T
		goto j
	}
	m.StepsLeft = b - 1
	aH = Fn4396(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if dh&2 != 0 {
		goto bf
	}
	bC = aH
	goto aw
r:
	aI = 0
	if D&7168 == aI {
		p = n
		v = i
		E = R
		U = C
		V = aI
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, _consts[42]))
	if bD == 0 {
		goto bg
	}
	aJ = bD
bh:
	dn = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aJ == dn {
		goto bi
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if do&8 == 0 {
		goto bj
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+20))
	m.StepsLeft = b - 1
	dr = Fn4392(m, dq, aJ)
	a = m.M
	b = m.StepsLeft
	aK = dr
P:
	if aK != 0 {
		p = n
		v = i
		E = R
		U = C
		V = aI
		goto l
	}
	m.StepsLeft = b - 1
	Fn3236(m, i, 8395848)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bE = 12715904
	if l3 == 0 {
		d = bE
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	d = bE
	goto b
bg:
	m.StepsLeft = b - 1
	dm = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	aJ = dm
	goto bh
bi:
	aK = 1
	goto P
bj:
	aK = 0
	goto P
aa:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if du != 0 {
		goto bk
	}
bl:
	if V != 0 {
		I = l2
		j = p
		af = ak
		ag = al
		goto h
	}
	ad = p
	ae = v
	goto x
bk:
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	dv = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dv + 1
	goto bl
ap:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if dz&64 != 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bM - 1
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bN = dA
bn:
	m.StepsLeft = b - 1
	bO = Fn4533(m, bN)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bO
	aO = bO
	goto aq
bm:
	bN = y
	goto bn
ar:
	m.StepsLeft = b - 1
	dC = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = dD
	goto as
C:
	Y = 0
	goto au
n:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+204))
	if dW == 0 {
		goto ak
	}
	if H == 0 {
		goto bo
	}
	A = H
bp:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if dZ&2 != 0 {
		goto al
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d0 + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d1 | 2
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d2
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fb
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d3&64 != 0 {
		goto bq
	}
	bW = 262
br:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(bX)+204))
	aU = 0
	m.StepsLeft = b - 1
	Fn3205(m, d4, l0, bX, aU, 2, c+48, aU, aU)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d6 & -3
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = d7 - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bY
	if bY == 0 {
		goto z
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d8&-1008 != 0 {
		goto i
	}
	goto B
an:
	m.StepsLeft = b - 1
	dM = Fn4372(m, l0)
	a = m.M
	b = m.StepsLeft
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	Z = dN
	goto ao
bo:
	m.StepsLeft = b - 1
	dX = Fn4396(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	A = dX
	goto bp
bq:
	bW = 6
	goto br
am:
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ea) < 1073741824 {
		aa = G
		ab = z
		goto m
	}
	m.StepsLeft = b - 1
	eb = Fn4409(m, l0, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	d = eb
	goto b
ai:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if eg != 0 {
		goto bs
	}
bt:
	ac = l0 + ab
	if aa != 0 {
		ad = ac
		ae = aa
		goto x
	}
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ei
	*(*int64)(unsafe.Add(a, uint32(ac))) = fc
	d = ac
	goto b
bs:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	eh = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eh + 1
	goto bt
aj:
	m.StepsLeft = b - 1
	Fn4410(m, b0, l1)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	d = 12715904
	goto b
A:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if em != 0 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	eo = Fn4385(m, l0)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eq = Fn4539(m, eo, l1, l2)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	d = eq
	goto b
bu:
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	en = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = en + 1
	goto bv
ag:
	eB = m.G0
	o = eB - 16
	m.G0 = o
	eC = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	m.StepsLeft = b - 1
	eF = Fn4767(m, eE, o+12, o+8, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eD
	eH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = eH
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8455399, o)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	m.G0 = o + 16
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, b5)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	d = 12715904
	goto b
ah:
	m.StepsLeft = b - 1
	Fn4647(m, c+32)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	d = 12715904
	goto b
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	if eQ != 0 {
		goto bw
	}
	ca = aY + 8
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+17)))
	if eT == 0 {
		B = ca
		goto w
	}
	aZ = ca
	goto ad
bw:
	m.StepsLeft = b - 1
	eR = Fn3273(m, j, I, 2, aX, c+28)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	f = eR
	goto ae
af:
	J = *(*int32)(unsafe.Add(a, _consts[28]))
	if J == 0 {
		q = f
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if cc == 0 {
		q = f
		goto c
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if eZ == 1 {
		q = f
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a1 == 0 {
		q = f
		goto c
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+24)))
	if e0 != 24 {
		q = f
		goto c
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+27)))
	if e1 == 0 {
		q = f
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cd&65280 == 0 {
		ai = f
		goto Q
	}
	if cd&255 == 10 {
		goto bx
	}
	a2 = f
by:
	cg = *(*int32)(unsafe.Add(a, uint32(a2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = e3 + 1
	ai = a2
Q:
	fe = *(*int64)(unsafe.Add(a, uint32(ai)))
	e4 = *(*int32)(unsafe.Add(a, uint32(J)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	ch = J + e5
	e6 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = e6
	*(*int64)(unsafe.Add(a, uint32(ch))) = fe
	q = 0
c:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn4646(m, e7)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	d = q
	goto b
bx:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	cf = ce + 8
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+17)))
	if e2 == 0 {
		ai = cf
		goto Q
	}
	a2 = cf
	goto by
}
func Fn4409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, h, n, f, o, d, p, q, r, e, s, i, t, u, v int32
	var w, x, g, j, k, y int32
	l = m.G0
	c = l - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	d = Fn4378(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	k = 12715904
f:
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return k
c:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	if l4 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+19)))
	if r&64 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn4396(m, d, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i&2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i | 2
	m.StepsLeft = b - 1
	t = Fn4408(m, d, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v & -3
	g = t
g:
	if g == c {
		goto h
	}
	j = g
i:
	k = j
	goto f
b:
	m.StepsLeft = b - 1
	w = Fn4408(m, d, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = w
	goto g
h:
	j = l2
	goto i
}
func Fn4636(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cz, c, G, d, e, cA, f, s, cB, bO, cC, cD, cE, bP, bQ, cF int32
	var H, g, h, cG, j, af, cH, cI, cJ, ag, aQ, k, l, aR, aS, bR int32
	var bS, cK, I, cL, bT, cM, cN, aT, aU, t, u, J, K, cO, bU, bV int32
	var cP, cQ, cR, L, aV, cS, cT, bW, cU, cV, cW, aW, cX, aX, cY, cZ int32
	var c0, bX, c1, c2, bY, bZ, c3, c4, c5, ah, aY, n, o, aZ, a0, b0 int32
	var b1, c6, N, c7, b2, c8, c9, a1, a2, v, w, x, da, a3, a4, db int32
	var b3, ai, a5, y, z, dc, O, dd, b4, de, df, a6, a7, a8, a9, aj int32
	var ak, al, b5, b6, dg, A, am, dh, di, ba, dj, P, dk, b7, Q, an int32
	var ao, ap, R, aq, dl, dm, bb, dn, S, do, b8, dp, dq, bc, bd, dr int32
	var T, ds, b9, ca, be, bf, ar, as, U, at, dt, V, du, cb, W, au int32
	var av, aw, ax, ay, dv, X, dw, cc, dx, dy, bg, bh, r, p, bi, cd int32
	var ce, cf, cg, ch, dz, dA, dB, dC, B, bj, bk, C, ci, dD, bl, cj int32
	var dE, dF, bm, bn, bo, bp, Y, Z, dG, dH, aa, dI, bq, br, ck, dJ int32
	var dK, bs, bt, D, az, bu, E, dL, bv, cl, dM, dN, bw, bx, by, bz int32
	var aA, aB, aC, cm, cn, dO, F, aD, dP, dQ, bA, dR, bB, co, aE, ab int32
	var aF, aG, ac, aH, dS, dT, bC, dU, bD, cp, dV, dW, bE, bF, dX, bG int32
	var cq, cr, aI, bH, bI, aJ, ad, aK, dY, bJ, cs, aL, ae, aM, aN, aO int32
	var aP, dZ, bK, ct, d0, d1, bL, bM, i, q, bN, cu, cv, cw, cx, cy int32
	_ = cC
	cz = m.G0
	c = cz - 16
	m.G0 = c
	G = l0
	d = l1
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f = G
	s = cA
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s&-1073741824 != 1073741824 {
		i = d
		q = e
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if cB != 0 {
		goto x
	}
	switch s&15 - 7 {
	case 0:
		aA = f
		aB = d
		aC = e
		goto n
	case 1:
		goto y
	default:
		i = d
		q = e
	case 3:
		goto z
	}
b:
	if q == 0 {
		goto A
	}
	cu = q - 1
	cv = i
	cw = cu
	cx = i + cu<<2 + 8
B:
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if cy != 0 {
		G = cy
		d = cv
		e = cw
		goto f
	}
C:
	m.G0 = c + 16
	m.StepsLeft = b
	return
D:
	ad = bH
	aK = bI
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == 0 {
		i = aI
		q = aJ
		goto b
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ad+9))))
	if dY&2 != 0 {
		goto F
	}
G:
	ad = ad + 16
	aK = aK - 1
	goto E
x:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s & 1073741823
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bO == 0 {
		goto H
	}
	bP = bO
I:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = f
	g = bQ
	h = cF
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j = H
	af = cG
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch af&15 - 7 {
	case 0:
		aj = j
		ak = g
		al = h
		goto o
	case 1:
		goto K
	default:
		r = g
		p = h
	case 3:
		goto L
	}
c:
	if r == 0 {
		goto M
	}
	cd = r - 1
	ce = cd
	cf = p
	cg = p + cd<<2 + 8
N:
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ch != 0 {
		H = ch
		g = ce
		h = cf
		goto g
	}
O:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(dz))) = d
	i = d
	q = e
	goto b
H:
	m.StepsLeft = b - 1
	cC = Fn4635(m, d)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD == 0 {
		cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
		bP = cE
		goto I
	}
a:
	m.StepsLeft = b
	return
P:
	U = be
	at = bf
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 0 {
		r = ar
		p = as
		goto c
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(U+9))))
	if dt&2 != 0 {
		goto R
	}
S:
	U = U + 16
	at = at - 1
	goto Q
h:
	goto P
L:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if dr&2 == 0 {
		r = g
		p = h
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ds + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if uint32(b9) < 1073741824 {
		r = g
		p = h
		goto c
	}
	ca = b9 & 1073741823
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ca
	j = T
	af = ca
	goto J
o:
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if dg&4 != 0 {
		be = b5
		bf = b6
		ar = ak
		as = al
		goto h
	}
	A = b5
	am = b6
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am == 0 {
		r = ak
		p = al
		goto c
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(A+8))))
	if dh == 12 {
		goto U
	}
	ba = A
V:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+9)))
	if dj&2 == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(ba)))
	dk = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = dk + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if uint32(b7) < 1073741824 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = b7 & 1073741823
	Q = A
	an = am
	ao = ak
	ap = al
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = Q + 24
	aq = an - 1
	if aq == 0 {
		H = P
		g = ao
		h = ap
		goto g
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(Q+32))))
	if dl == 12 {
		goto W
	}
	bb = R
X:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+9)))
	if dn&2 == 0 {
		Q = R
		an = aq
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(bb)))
	do = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = do + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(b8) <= 1073741823 {
		Q = R
		an = aq
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = b8 & 1073741823
	if ao == 1022 {
		goto Y
	}
	bc = ao
	bd = ap
Z:
	*(*int32)(unsafe.Add(a, uint32(bd+bc<<2)+8)) = S
	Q = R
	an = aq
	ao = bc + 1
	ap = bd
	goto i
K:
	if af&512 != 0 {
		r = g
		p = h
		goto c
	}
	if af&128 == 0 {
		J = g
		K = h
		goto q
	}
	m.StepsLeft = b - 1
	Fn4603(m, j, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = cI
	aQ = cJ
	k = g
	l = h
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 0 {
		J = k
		K = l
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if aS&512 == 0 {
		t = k
		u = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aS & -65537
	bR = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if bS <= -1073741825 {
		goto ab
	}
	if aS&131072 != 0 {
		t = k
		u = l
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(aR)))
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cL + 1
	bT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if uint32(bT) < 1073741824 {
		t = k
		u = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bT & 1073741823
	if k == 1022 {
		goto ac
	}
	aT = k
	aU = l
ad:
	*(*int32)(unsafe.Add(a, uint32(aU+aT<<2)+8)) = I
	t = aT + 1
	u = aU
d:
	ag = ag + 32
	aQ = aQ - 2
	k = t
	l = u
	goto aa
q:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(cO)+88))
	if bU == 2782 {
		goto ae
	}
	m.StepsLeft = b - 1
	x = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, j, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == 0 {
		be = a3
		bf = a4
		ar = J
		as = K
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = db + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(b3) < 1073741824 {
		be = a3
		bf = a4
		ar = J
		as = K
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b3 & 1073741823
	ai = a3
	a5 = a4
	y = J
	z = K
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a5 == 0 {
		aj = x
		ak = y
		al = z
		goto o
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ai+9))))
	if dc&2 == 0 {
		a8 = y
		a9 = z
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(ai)))
	dd = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = dd + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if uint32(b4) < 1073741824 {
		a8 = y
		a9 = z
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b4 & 1073741823
	if y == 1022 {
		goto ag
	}
	a6 = y
	a7 = z
ah:
	*(*int32)(unsafe.Add(a, uint32(a7+a6<<2)+8)) = O
	a8 = a6 + 1
	a9 = a7
r:
	ai = ai + 16
	a5 = a5 - 1
	y = a8
	z = a9
	goto af
ab:
	if bS&1073740800 != 0 {
		t = k
		u = l
		goto d
	}
	m.StepsLeft = b - 1
	Fn4644(m, bR)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	t = k
	u = l
	goto d
ac:
	m.StepsLeft = b - 1
	cM = Fn4635(m, l)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aT = 0
	aU = cM
	goto ad
ae:
	bV = 12717112
	cP = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[44])) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(j-28)))
	cR = *(*int32)(unsafe.Add(a, uint32(j-32)))
	L = cR
	aV = cQ * 24
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV != 0 {
		goto aj
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bZ
	c3 = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = (c3 - bZ) >> 4
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = c4
	aY = c5
	n = J
	o = K
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 0 {
		r = n
		p = o
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if a0&512 == 0 {
		v = n
		w = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = a0 & -131073
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if b1 <= -1073741825 {
		goto al
	}
	if a0&65536 != 0 {
		v = n
		w = o
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(aZ)))
	c7 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c7 + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if uint32(b2) < 1073741824 {
		v = n
		w = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b2 & 1073741823
	if n == 1022 {
		goto am
	}
	a1 = n
	a2 = o
an:
	*(*int32)(unsafe.Add(a, uint32(a2+a1<<2)+8)) = N
	v = a1 + 1
	w = a2
e:
	ah = ah + 32
	aY = aY - 2
	n = v
	o = w
	goto ak
aj:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(L+8))))
	if cS != 0 {
		goto ao
	}
ap:
	bY = 24
	L = L + bY
	aV = aV - bY
	goto ai
ao:
	cT = *(*int32)(unsafe.Add(a, uint32(L+16)))
	bW = *(*int32)(unsafe.Add(a, _consts[44]))
	cU = *(*int32)(unsafe.Add(a, _consts[45]))
	if bW == cU {
		goto aq
	}
	aW = bW
ar:
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(aW))) = cT << 3
	cX = *(*int32)(unsafe.Add(a, _consts[44]))
	aX = cX + 16
	*(*int32)(unsafe.Add(a, _consts[44])) = aX
	cY = *(*int32)(unsafe.Add(a, _consts[45]))
	if cY == aX {
		goto as
	}
	bX = aX
at:
	*(*int32)(unsafe.Add(a, uint32(bX))) = L
	c1 = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = 13
	c2 = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = c2 + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4643(m, bV)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, _consts[44]))
	aW = cW
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4643(m, bV)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[44]))
	bX = c0
	goto at
al:
	if b1&1073740800 != 0 {
		v = n
		w = o
		goto e
	}
	m.StepsLeft = b - 1
	Fn4644(m, b0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	v = n
	w = o
	goto e
am:
	m.StepsLeft = b - 1
	c8 = Fn4635(m, o)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	a1 = 0
	a2 = c8
	goto an
ag:
	m.StepsLeft = b - 1
	de = Fn4635(m, z)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	a6 = 0
	a7 = de
	goto ah
U:
	di = *(*int32)(unsafe.Add(a, uint32(A)))
	ba = di
	goto V
p:
	A = A + 24
	am = am - 1
	goto T
W:
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	bb = dm
	goto X
Y:
	m.StepsLeft = b - 1
	dp = Fn4635(m, ap)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bc = 0
	bd = dp
	goto Z
au:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cb & 1073741823
	W = U
	au = at
	av = ar
	aw = as
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = W + 16
	ay = au - 1
	if ay == 0 {
		H = V
		g = av
		h = aw
		goto g
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(W+25))))
	if dv&2 == 0 {
		W = ax
		au = ay
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(ax)))
	dw = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = dw + 1
	cc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if uint32(cc) <= 1073741823 {
		W = ax
		au = ay
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cc & 1073741823
	if av == 1022 {
		goto av
	}
	bg = av
	bh = aw
aw:
	*(*int32)(unsafe.Add(a, uint32(bh+bg<<2)+8)) = X
	W = ax
	au = ay
	av = bg + 1
	aw = bh
	goto j
R:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	du = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = du + 1
	cb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if 1073741824 <= uint32(cb) {
		goto au
	}
	goto S
av:
	m.StepsLeft = b - 1
	dx = Fn4635(m, aw)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bg = 0
	bh = dx
	goto aw
M:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if bi == 0 {
		goto O
	}
	ce = 1021
	cf = bi
	cg = bi + 4092
	goto N
k:
	goto D
z:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if dX&2 == 0 {
		i = d
		q = e
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if -1073741825 < cq {
		i = d
		q = e
		goto b
	}
	cr = cq&1073741823 | 1073741824
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = cr
	f = bG
	s = cr
	goto w
n:
	cm = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if dO&4 != 0 {
		aI = aB
		bH = cm
		bI = cn
		aJ = aC
		goto k
	}
	F = cm
	aD = cn
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD == 0 {
		i = aB
		q = aC
		goto b
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(F+8))))
	if dP == 12 {
		goto ay
	}
	bA = F
az:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+9)))
	if dR&2 == 0 {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	co = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if -1073741825 < co {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = co&1073741823 | 1073741824
	aE = aB
	ab = F
	aF = aD
	aG = aC
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = ab + 24
	aH = aF - 1
	if aH == 0 {
		G = bB
		d = aE
		e = aG
		goto f
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ab+32))))
	if dS == 12 {
		goto aA
	}
	bC = ac
aB:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+9)))
	if dU&2 == 0 {
		ab = ac
		aF = aH
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	cp = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if -1073741824 <= cp {
		ab = ac
		aF = aH
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = cp&1073741823 | 1073741824
	if aG == 1022 {
		goto aC
	}
	bE = aE
	bF = aG
aD:
	*(*int32)(unsafe.Add(a, uint32(bE+bF<<2)+8)) = bD
	aE = bE
	ab = ac
	aF = aH
	aG = bF + 1
	goto l
y:
	if s&512 != 0 {
		i = d
		q = e
		goto b
	}
	if s&128 == 0 {
		Y = d
		Z = e
		goto t
	}
	m.StepsLeft = b - 1
	Fn4604(m, f, c+4, c)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	B = d
	bj = dC
	bk = dB
	C = e
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj == 0 {
		Y = B
		Z = C
		goto t
	}
	ci = *(*int32)(unsafe.Add(a, uint32(bk)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+9)))
	if dD&2 == 0 {
		bo = B
		bp = C
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if -1073741825 < cj {
		bo = B
		bp = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = cj&1073741823 | 1073741824
	if C == 1022 {
		goto aF
	}
	bm = B
	bn = C
aG:
	*(*int32)(unsafe.Add(a, uint32(bm+bn<<2)+8)) = bl
	bo = bm
	bp = bn + 1
u:
	B = bo
	bj = bj - 1
	bk = bk + 16
	C = bp
	goto aE
t:
	dG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+88))
	m.StepsLeft = b - 1
	aa = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, f, c+4, c)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa == 0 {
		aI = Y
		bH = bq
		bI = br
		aJ = Z
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if -1073741825 < ck {
		aI = Y
		bH = bq
		bI = br
		aJ = Z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ck&1073741823 | 1073741824
	if Z == 1022 {
		goto aH
	}
	bs = Y
	bt = Z
aI:
	*(*int32)(unsafe.Add(a, uint32(bs+bt<<2)+8)) = aa
	D = bs
	az = bq
	bu = br
	E = bt + 1
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bu == 0 {
		aA = aa
		aB = D
		aC = E
		goto n
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(az+9))))
	if dL&2 == 0 {
		by = D
		bz = E
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	cl = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if -1073741825 < cl {
		by = D
		bz = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = cl&1073741823 | 1073741824
	if E == 1022 {
		goto aK
	}
	bw = D
	bx = E
aL:
	*(*int32)(unsafe.Add(a, uint32(bw+bx<<2)+8)) = bv
	by = bw
	bz = bx + 1
v:
	D = by
	az = az + 16
	bu = bu - 1
	E = bz
	goto aJ
aF:
	m.StepsLeft = b - 1
	dE = Fn4635(m, B)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bm = dE
	bn = 0
	goto aG
aH:
	m.StepsLeft = b - 1
	dJ = Fn4635(m, Y)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bs = dJ
	bt = 0
	goto aI
aK:
	m.StepsLeft = b - 1
	dM = Fn4635(m, D)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bw = dM
	bx = 0
	goto aL
ay:
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	bA = dQ
	goto az
s:
	F = F + 24
	aD = aD - 1
	goto ax
aA:
	dT = *(*int32)(unsafe.Add(a, uint32(ac)))
	bC = dT
	goto aB
aC:
	m.StepsLeft = b - 1
	dV = Fn4635(m, aE)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bE = dV
	bF = 0
	goto aD
aM:
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = cs&1073741823 | 1073741824
	aL = aI
	ae = ad
	aM = aK
	aN = aJ
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = ae + 16
	aP = aM - 1
	if aP == 0 {
		G = bJ
		d = aL
		e = aN
		goto f
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae+25))))
	if dZ&2 == 0 {
		ae = aO
		aM = aP
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aO)))
	ct = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if -1073741824 <= ct {
		ae = aO
		aM = aP
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ct&1073741823 | 1073741824
	if aN == 1022 {
		goto aN
	}
	bL = aL
	bM = aN
aO:
	*(*int32)(unsafe.Add(a, uint32(bL+bM<<2)+8)) = bK
	aL = bL
	ae = aO
	aM = aP
	aN = bM + 1
	goto m
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	cs = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if cs <= -1073741825 {
		goto aM
	}
	goto G
aN:
	m.StepsLeft = b - 1
	d0 = Fn4635(m, aL)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bL = d0
	bM = 0
	goto aO
A:
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if bN == 0 {
		goto C
	}
	cv = bN
	cw = 1021
	cx = bN + 4092
	goto B
}
func Fn4802(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bh, d, ab, bi, t, p, q, ac, D, ad, ae, E, i, bj, c, af int32
	var u, F, ag, G, bk, bl, bm, bn, H, bo, v, bp, ah, I, bq, j int32
	var br, ai, aj, ak, J, K, L, N, bs, bt, al, am, O, bu, an, k int32
	var l, bv, bw, ao, bx, by, bz, ap, bA, bB, bC, bD, aq, bE, bF, ar int32
	var bG, bH, bI, bJ, bK, h, bL, as, at, bM, bN, au, bO, av, bP, bQ int32
	var P, bR, g, bS, aw, ax, bT, bU, Q, R, bV, ay, S, az, w, x int32
	var bW, aA, bX, bY, aB, T, aC, U, aD, aE, V, bZ, f, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, y, ce, cf, cg, ch int32
	var r, ci, cj, ck, cl, cm, cn, aF, aG, co, aH, cp, aI, cq, z, W int32
	var X, aJ, cr, aK, cs, ct, cu, cv, cw, aL, aM, aN, cx, Y, Z, cy int32
	var aO, aP, cz, aQ, cA, cB, A, cC, cD, cE, aR, aS, s, cF, cG, cH int32
	var cI, cJ, B, cK, cL, aT, cM, n, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, C, c2, c3, aU, c4, c5, aV, aW, c6 int32
	var c7, aX, c8, aY, c9, da, db, dc, aZ, dd, a0, de, df, dg, dh, di int32
	var dj, dk, dl, dm, e, dn, a1, a2, do, dp, dq, a3, dr, ds, dt, du int32
	var dv, dw, dx, a4, a5, a6, dy, dz, dA, dB, dC, dD, o, dE, dF, a7 int32
	var dG, dH, dI, dJ, dK, a8, a9, dL, dM, dN, aa, dO, dP, ba, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, bb, d0, bc, d1, d2, d3, bd, d4 int32
	var d5, be, bf, d6, d7, d8, d9, ea, eb int32
	var ec, ed, bg int64
	_, _, _, _, _ = bL, bT, dK, dS, d3
	bh = m.G0
	d = bh - 144
	m.G0 = d
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	ac = *(*int32)(unsafe.Add(a, uint32(q)+4))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 336 <= uint32(ac-D) {
		goto r
	}
	ad = 352
	ae = ac - q
	if uint32(ae) <= uint32(ad) {
		goto s
	}
	E = ae
t:
	m.StepsLeft = b - 1
	i = Fn4978(m, E)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[14])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + E
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 352
	c = i + 16
u:
	af = *(*int32)(unsafe.Add(a, _consts[46]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&4 == 0 {
		goto v
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = an
	k = an
	l = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto d
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bv&64 != 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = bw - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, l)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
d:
	if k == 0 {
		goto e
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if by&64 != 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = bz - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
e:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, _consts[9]))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+104))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aq != 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ar == 0 {
		goto y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	m.StepsLeft = b - 1
	bJ = Fn4807(m, bI, 8553749)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	h = bJ
i:
	bL = 12715796
	as = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(d+112))) = as
	*(*int32)(unsafe.Add(a, _consts[47])) = as + 1
	at = 0
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = h
	m.StepsLeft = b - 1
	bM = Fn4447(m, at, 8399543, d+96)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if au&64 != 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	av = bO - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto f
	}
	if au&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
f:
	bQ = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	P = m.T0[bQ].(func(*base.Module, int32) int32)(m, bM)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn4729(m, P, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[49]))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ax == 0 {
		goto A
	}
	Q = ax
B:
	R = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(R+(bV|Q)<<2)))
	if ay == -1 {
		goto j
	}
	S = ay + R
	az = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if az == g {
		U = S
		goto k
	}
	w = S
	x = az
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if base.B2i32(x == 0)|base.B2i32(bW != Q) != 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aA != bX {
		goto l
	}
	m.StepsLeft = b - 1
	bY = Fn10583(m, x+16, g+16, aA)
	a = m.M
	b = m.StepsLeft
	if bY == 0 {
		U = w
		goto k
	}
l:
	aB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aB == -1 {
		goto j
	}
	T = aB + R
	aC = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aC != g {
		w = T
		x = aC
		goto C
	}
	U = T
k:
	aD = U
D:
	if aD != 0 {
		k = g
		l = P
		goto w
	}
	aE = g
	V = P
E:
	bZ = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	f = m.T0[bZ].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	b1 = 2
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = f
	m.StepsLeft = b - 1
	Fn4771(m, c, 1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if b3&4 == 0 {
		goto F
	}
G:
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if b6&128 != 0 {
		goto H
	}
I:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cc | cd
	y = *(*int32)(unsafe.Add(a, _consts[51]))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if ce&64 == 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = y
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = ch
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r != 0 {
		goto L
	}
M:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if ck&4 != 0 {
		goto N
	}
O:
	if p != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[46])) = c
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aF != 0 {
		goto R
	}
S:
	if t != 0 {
		goto T
	}
U:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if cv&16 != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn4803(m, bi)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[13])) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cU&83 == 16 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[46])) = af
	if l2 != 0 {
		goto Z
	}
aa:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if cX != 0 {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if cY != 0 {
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if cZ != 0 {
		goto c
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if c0&64 != 0 {
		goto c
	}
	if l2 != 0 {
		goto ab
	}
	if p != 0 {
		goto c
	}
ac:
	m.StepsLeft = b - 1
	Fn343(m, c)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn372(m, c)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dm | 8
c:
	m.StepsLeft = b - 1
	e = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 != 0 {
		goto ad
	}
ae:
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+25)) = uint8(dt)
	m.StepsLeft = b - 1
	du = Fn4811(m, d+116)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = du
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if dw&4 != 0 {
		goto af
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)+116))
	o = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto g
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dE&64 != 0 {
		goto g
	}
	dF = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = dF - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, o)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
g:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dI = *(*int32)(unsafe.Add(a, _consts[9]))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+104))
	dK = 12715796
	a8 = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(d+16))) = a8
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dH
	m.StepsLeft = b - 1
	dL = Fn4447(m, a9, 8399568, d)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	aa = m.T0[dN].(func(*base.Module, int32) int32)(m, dL)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = c
	ba = d + 120
	m.StepsLeft = b - 1
	dQ = Fn4536(m, dP, aa, ba)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ == 0 {
		o = aa
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = aa
	m.StepsLeft = b - 1
	dS = Fn4811(m, d+136)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = 144
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(dU)
	if l2 == 0 {
		goto b
	}
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if dV&32 == 0 {
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if dW != 0 {
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if dX != 0 {
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if dY != 0 {
		goto b
	}
	if p == 0 {
		goto ah
	}
ai:
	d3 = 12715476
	bd = *(*int32)(unsafe.Add(a, _consts[9]))
	d4 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = d4 | 65536
	d5 = 145
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(d5)
	be = *(*int32)(unsafe.Add(a, _consts[9]))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+56))
	*(*int32)(unsafe.Add(a, uint32(be)+56)) = bf + 4
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(d6)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
b:
	m.G0 = d + 144
	m.StepsLeft = b
	return
r:
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 336
	c = D
	goto u
s:
	E = ad
	goto t
a:
	m.StepsLeft = b
	return
m:
	bg = *(*int64)(unsafe.Add(a, uint32(d)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = bg
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bg
	m.StepsLeft = b - 1
	d9 = Fn4761(m, d - -64, 0)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d9
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8500530, d+48)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = H
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8688362, d+80)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8579367, 0)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if af != 0 {
		goto aj
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if u&268435456 != 0 {
		G = 8553557
		goto o
	}
	if u&1 != 0 {
		G = 8553746
		goto o
	}
	if u&2 != 0 {
		goto ak
	}
	ag = 8553400
al:
	G = ag
o:
	m.StepsLeft = b - 1
	Fn4738(m, F, G)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bl = Fn4805(m, F)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	H = m.T0[bn].(func(*base.Module, int32) int32)(m, bl)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn4729(m, H, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[52]))
	if ah == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	I = Fn4502(m, ah, F)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if I == 0 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(I)+12))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if j != br {
		goto n
	}
	ai = 16
	aj = v + ai
	ak = I + ai
	if aj == ak {
		goto am
	}
	J = aj
	K = ak
	L = j
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		goto ao
	}
	N = 1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[53]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[53]))))
	if al == am {
		J = J + N
		K = K + N
		L = L - N
		goto an
	}
	O = al - am
q:
	if O != 0 {
		goto n
	}
p:
	m.StepsLeft = b - 1
	Fn4806(m, v, 1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aE = v
	V = H
	goto E
ak:
	ag = 8553175
	goto al
am:
	O = 0
	goto q
ao:
	O = base.B2i32(uint32(j) < uint32(j)) - base.B2i32(uint32(j) < uint32(j))
	goto q
x:
	m.StepsLeft = b - 1
	bE = Fn4807(m, aq, 8553402)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	h = bE
	goto i
y:
	bG = *(*int32)(unsafe.Add(a, _consts[16]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	h = bH
	goto i
z:
	m.StepsLeft = b - 1
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
	goto f
A:
	m.StepsLeft = b - 1
	bT = Fn4485(m, g)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = bU
	goto B
j:
	aD = 0
	goto D
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn4477(m, b4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto G
H:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b7 | 1024
	m.StepsLeft = b - 1
	b8 = Fn4476(m)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b8
	m.StepsLeft = b - 1
	ca = Fn4476(m)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = ca
	goto I
J:
	cf = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = cf + 1
	goto K
L:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if ci&64 == 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = r
	goto M
ap:
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cj + 1
	goto aq
N:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cl | 536870912
	goto O
P:
	m.StepsLeft = b - 1
	cm = Fn4807(m, p, 8553402)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cm
	goto Q
R:
	aG = 0
	m.StepsLeft = b - 1
	Fn4808(m, c+304, aF, aG, 1, aG)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto S
T:
	aH = *(*int32)(unsafe.Add(a, _consts[46]))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	aI = Fn4978(m, cp<<3)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	z = aI
	W = t + 12
	X = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if !(uint32(X) < uint32(aJ)) {
		*(*int32)(unsafe.Add(a, uint32(aH)+288)) = aI
		*(*int32)(unsafe.Add(a, uint32(aH)+272)) = aJ
		goto U
	}
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	aK = Fn4807(m, cr, 8553749)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	m.StepsLeft = b - 1
	ct = Fn4729(m, aK, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = ct
	z = z + 8
	W = W + 4
	X = X + 1
	goto ar
V:
	if ab != 0 {
		goto as
	}
at:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+272))
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = Z
	cy = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if cy != 0 {
		goto au
	}
	aP = Z
av:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+288))
	m.StepsLeft = b - 1
	aQ = Fn4979(m, cz, aP<<3)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = aQ
	cB = *(*int32)(unsafe.Add(a, _consts[54]))
	A = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cC&64 != 0 {
		goto aw
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = cD + 1
	cE = *(*int32)(unsafe.Add(a, uint32(c)+288))
	aR = cE
ax:
	aS = Y << 3
	*(*int32)(unsafe.Add(a, uint32(aR+aS))) = A
	m.StepsLeft = b - 1
	s = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+24)) = uint8(cG)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 7887331704433110645
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	cH = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(cH+aS)+4)) = s
	cI = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if cI != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 12621288
	m.StepsLeft = b - 1
	Fn264(m, c)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto W
as:
	m.StepsLeft = b - 1
	Fn4809(m, d+136, ab)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if aL&29360128 != 0 {
		goto m
	}
	aM = aL & 262143
	if aM != 16 {
		goto aA
	}
	aN = 4
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = aN
	ec = *(*int64)(unsafe.Add(a, uint32(d)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = ec
	m.StepsLeft = b - 1
	Fn156(m, d+72, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto at
aA:
	if aM != 64 {
		goto m
	}
	aN = 6
	goto aB
au:
	aO = Y + 2
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = aO
	aP = aO
	goto av
aw:
	aR = aQ
	goto ax
ay:
	cJ = *(*int32)(unsafe.Add(a, _consts[55]))
	B = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if cK&64 == 0 {
		goto aC
	}
aD:
	aT = Z << 3
	cM = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(aT+cM))) = B
	m.StepsLeft = b - 1
	n = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+26)) = uint8(cO)
	ed = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ed
	cP = int32(*(*uint16)(unsafe.Add(a, _consts[57])))
	*(*uint16)(unsafe.Add(a, uint32(n)+24)) = uint16(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(cQ+aT)+4)) = n
	goto az
aC:
	cL = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = cL + 1
	goto aD
X:
	m.StepsLeft = b - 1
	Fn378(m, c)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto Y
Z:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cW | 512
	goto aa
ab:
	if p != 0 {
		goto aE
	}
	da = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = c
	m.StepsLeft = b - 1
	db = Fn4536(m, da, f, d+120)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db == 0 {
		goto ac
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aZ&64 != 0 {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = dd - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto h
	}
	if aZ&128 != 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn343(m, c)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn372(m, c)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dh | 8
	di = *(*int32)(unsafe.Add(a, uint32(d)+116))
	m.StepsLeft = b - 1
	Fn389(m, c, di)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto b
aE:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	C = Fn3209(m, c1, 0, 128)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+320))
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if c4 == 1 {
		goto aG
	}
	if aU&8192 != 0 {
		goto aH
	}
	aV = 0
aI:
	aW = aV
aJ:
	if aW != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c6 = Fn388(m, c, C, f)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aX&64 != 0 {
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = c8 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto b
	}
	if aX&128 != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto b
aG:
	aW = int32(uint32(aU&16) >> 4)
	goto aJ
aH:
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+320))
	aV = base.B2i32(c5 != c3)
	goto aI
aK:
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
aF:
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	goto h
ad:
	m.StepsLeft = b - 1
	a2 = Fn4729(m, a1, 0)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(dp)
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = a2
	dq = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if dq&64 != 0 {
		goto aL
	}
	a3 = 262
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = a3
	m.StepsLeft = b - 1
	dr = Fn4778(m, d+120)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dr
	goto ae
aL:
	a3 = 6
	goto aM
af:
	dx = 146
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(dx)
	a4 = *(*int32)(unsafe.Add(a, _consts[9]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+56))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(a4)+56)) = a5 + a6
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a5
	m.StepsLeft = b - 1
	Fn10726(m, l0, e, a6)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, _consts[49]))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = c
	m.StepsLeft = b - 1
	dA = Fn4536(m, dy, dz, d+120)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = V
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8522110, d+32)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(dZ)
	bb = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = bb
	d0 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if d0&64 != 0 {
		goto aN
	}
	bc = 262
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = bc
	m.StepsLeft = b - 1
	d1 = Fn4778(m, ba)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d1
	goto ai
aN:
	bc = 6
	goto aO
}
func Fn5051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aZ, ah, a0, cO, cP, cQ, cR, cS, cT, C, cU, a1, ai, cV, cW, a2 int32
	var cX, a3, a4, a5, cY, a6, a7, aj, ak, a8, a9, ba, cZ, c0, bb, c1 int32
	var c2, al, am, b, h, S, l, T, an, c3, bc, c4, c5, c6, c7, ao int32
	var ap, bd, f, D, d, aq, E, be, o, bf, g, U, ar, as, bg, at int32
	var c8, bh, c9, da, bi, db, dc, bj, bk, bl, au, bm, bn, dd, V, av int32
	var de, aw, df, dg, ax, dh, bo, ay, az, aA, bp, di, bq, F, dj, dk int32
	var br, aB, aC, aD, bs, dl, bt, G, bu, bv, dm, dn, bw, do, dp, bx int32
	var dq, dr, aE, W, ds, H, I, J, dt, du, aF, by, X, dv, aG, bz int32
	var bA, bB, bC, dw, bD, aH, bE, bF, bG, dx, s, bH, dy, bI, aI, dz int32
	var dA, dB, dC, dD, dE, bJ, dF, dG, dH, bK, bL, dI, aJ, dJ, bM, dK int32
	var bN, dL, bO, bP, bQ, bR, dM, dN, bS, K, aK, bT, bU, bV, bW, Y int32
	var q, dO, dP, dQ, bX, bY, aL, dR, bZ, dS, b0, dT, b1, b2, b3, b4 int32
	var dU, aM, aN, aO, b5, dV, b6, t, dW, b7, L, dX, N, O, P, Z int32
	var dY, aP, b8, aQ, n, i, aa, b9, dZ, d0, d1, d2, d3, d4, d5, ca int32
	var cb, d6, aR, d7, cc, d8, cd, ce, cf, d9, cg, ch, aS, aT, ci, cj int32
	var ea, ck, eb, cl, ec, cm, ed, ee, ef, eg, aU, eh, cn, ei, ej, co int32
	var ek, el, em, en, eo, cp, ep, eq, er, es, et, eu, aV, cq, ab, ev int32
	var aW, cr, ew, aX, ex, j, k, ey, ac, cs, ct, u, ad, v, ez, eA int32
	var e, Q, ae, R, w, cu, cv, eB, cw, eC, eD, cx, eE, cy, eF, eG int32
	var cz, cA, eH, eI, af, eJ, cB, cC, eK, ag, eL, eM, eN, eO, cD, cE int32
	var cF, cG, cH, cI, eP, cJ, cK, cL, cM, aY, eQ, eR, r, x, y, z int32
	var A, B, cN, p int32
	_ = du
	aZ = -1
	if l0 == 0 {
		p = aZ
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ah == 0 {
		p = aZ
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a0 != 0 {
		p = a0
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	if cO != 0 {
		goto G
	}
	if l1 == 0 {
		goto H
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cT <= 0 {
		al = l2
		am = l1
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if C <= cU+1 {
		goto I
	}
J:
	if l1 == 0 {
		goto K
	}
	m.StepsLeft = c - 1
	a5 = Fn5022(m, l1)
	a = m.M
	c = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(a6+a7<<3))) = a5
	if a5 != 0 {
		aj = a7
		ak = a6
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -5
L:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ba != 0 {
		p = ba
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = cZ + c0<<3
	c1 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	al = c1
	am = c2
t:
	b = l0
	h = l1
	S = al
	l = l3
	T = am
	an = 1
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if T != 0 {
		goto N
	}
	if h != 0 {
		goto w
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if c4 == 2 {
		goto w
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c5 != 0 {
		ao = bc
		goto x
	}
	e = b
	Q = h
	ae = S
	R = l
	w = 0
m:
	if an == 0 {
		goto g
	}
	cu = 1
	cv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cv == 0 {
		af = cu
		goto n
	}
	eB = *(*int32)(unsafe.Add(a, uint32(cv)))
	if eB == 4 {
		af = cu
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if cw != 0 {
		goto O
	}
P:
	if w == 0 {
		goto Q
	}
	m.StepsLeft = c - 1
	cx = Fn5022(m, w)
	a = m.M
	c = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = cx
	if cx != 0 {
		goto y
	}
	cy = -5
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	m.StepsLeft = c
	return cy
c:
	m.StepsLeft = c
	return p
G:
	m.StepsLeft = c - 1
	cP = Fn5052(m, l0, ah, l1, l2)
	a = m.M
	c = m.StepsLeft
	cQ = m.ExcPending
	if cQ == 0 {
		m.StepsLeft = c
		return cP
	}
a:
	m.StepsLeft = c
	return 0
H:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if cS != 2 {
		al = l2
		am = 0
		goto t
	}
	p = 1
	goto c
I:
	if C <= 0 {
		goto R
	}
	if 268435455 < uint32(C) {
		goto v
	}
	a1 = 1
	ai = int32(uint32(C+a1)>>(uint(a1)%32)) + C
S:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cW = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = c - 1
	a2 = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, cV, ai<<3)
	a = m.M
	c = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if a2 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a2
	goto J
R:
	ai = 4
	goto S
u:
	a8 = aj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a8
	a9 = 3
	*(*int32)(unsafe.Add(a, uint32(ak+aj<<(uint(a9)%32))+4)) = l2
	*(*int64)(unsafe.Add(a, uint32(ak+a8<<(uint(a9)%32)))) = 0
	goto L
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(a3+a4<<3))) = 0
	aj = a4
	ak = a3
	goto u
T:
	p = cN
	goto c
d:
	cN = *(*int32)(unsafe.Add(a, uint32(r)))
	if cN == 0 {
		b = r
		h = x
		S = y
		l = z
		T = A
		an = B
		goto M
	}
	goto T
z:
	eQ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(aY)))
	r = cJ
	x = cK
	y = eQ
	z = cL
	A = eR
	B = cM
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	if bd <= ap {
		u = S
		ad = ap
		v = T
		goto o
	}
	f = S
	D = ap
	d = T
	aq = ao
	E = bd
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	be = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	o = be + D*20
	bf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bf < 0 {
		j = f
		k = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	switch U - 1193046 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	if 0 <= U {
		goto X
	}
	if g == 0 {
		goto Y
	}
	if d == 0 {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if d == aE {
		goto Z
	}
	W = 0
	if aE == W {
		s = W
		goto h
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	H = d
	I = aE
	J = ds
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if dt != J {
		goto ab
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	bD = I
	aH = dw
	bE = H + 1
ac:
	bF = bD + 1
	if aH != 0 {
		H = bE
		I = bF
		J = aH
		goto aa
	}
	bG = bF
ad:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	s = base.B2i32(dx == 0)
h:
	if l != 0 {
		goto ae
	}
	bH = 1
af:
	dy = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if dy != 0 {
		goto ag
	}
	bI = s
ah:
	if bI == 0 {
		j = f
		k = d
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 0 <= aI {
		goto ai
	}
aj:
	dE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dE <= 0 {
		n = f
		i = d
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bJ <= 0 {
		n = f
		i = d
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+bf<<2)))
	if D+1 < E {
		goto ak
	}
	bS = bJ
al:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	if bS == K {
		N = f
		O = K
		P = d
		Z = K
		goto p
	}
	aK = K
am:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bU = bT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bW = bV + bU<<3
	Y = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	q = *(*int32)(unsafe.Add(a, uint32(bW)))
	if q == 0 {
		goto an
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dO <= aK {
		goto ao
	}
ap:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if q == aM {
		goto aq
	}
	if q == 0 {
		goto ar
	}
	if aM == 0 {
		goto as
	}
	aN = q
	aO = aM
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if b5 != dV {
		goto au
	}
	b6 = 1
	if b5 != 0 {
		aN = aN + b6
		aO = aO + b6
		goto at
	}
	t = 1
i:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b7 = 1
	L = dW + b7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	if t != b7 {
		N = Y
		O = t
		P = q
		Z = L
		goto p
	}
	dX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if L != dX {
		aK = L
		goto am
	}
	N = Y
	O = 1
	P = q
	Z = L
p:
	dY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.B2i32(Z < dY)|base.B2i32(O <= 0) != 0 {
		e = b
		Q = h
		ae = N
		R = l
		w = P
		goto m
	}
	aP = N
	b8 = O
	aQ = P
av:
	if b8 != 1 {
		j = aP
		k = aQ
		goto b
	}
	n = aP
	i = aQ
e:
	aa = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.B2i32(n == aa)|(base.B2i32(b9 == aa)|base.B2i32(g == aa)) == aa {
		goto aw
	}
ax:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+24))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d5+1 < d4 {
		goto ay
	}
az:
	ck = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 0 <= ck {
		goto aA
	}
aB:
	cm = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(cm) <= 1193045 {
		goto aC
	}
aD:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ef+eg<<2)))
	if aU == 0 {
		goto aE
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eh != 4 {
		aV = aU
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cn != 0 {
		goto aF
	}
aG:
	if i == 0 {
		goto aH
	}
	m.StepsLeft = c - 1
	co = Fn5022(m, i)
	a = m.M
	c = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co
	if co != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -5
	el = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = n
	ad = el
	v = i
o:
	if ad != 0 {
		e = b
		Q = h
		ae = u
		R = l
		w = v
		goto m
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+24))
	if eA != 0 {
		r = b
		x = h
		y = u
		z = l
		A = v
		B = an
		goto d
	}
	e = b
	Q = h
	ae = u
	R = l
	w = v
	goto m
N:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ao = c3
	goto x
w:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	p = base.B2i32(c7 == 2)
	goto c
aI:
	u = j
	ad = ac
	v = k
	goto o
b:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = ey + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	cs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+24))
	if ac < ct {
		f = j
		D = ac
		d = k
		aq = cs
		E = ct
		goto U
	}
	goto aI
A:
	j = f
	k = 0
	goto b
W:
	if h|d == 0 {
		goto aJ
	}
	if d == 0 {
		goto A
	}
	if E <= 0 {
		j = f
		k = d
		goto b
	}
	bl = 0
	au = bl
	bm = aq
	bn = bl
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	V = dd + au
	av = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if base.B2i32(av < 0)|base.B2i32(V == o) != 0 {
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aw = *(*int32)(unsafe.Add(a, uint32(de+av<<2)))
	df = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+24))
	ax = dg + av<<3
	dh = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if dh <= aw {
		goto C
	}
	bo = *(*int32)(unsafe.Add(a, uint32(V)))
	if bo == 0 {
		goto C
	}
	ay = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if d == ay {
		goto aL
	}
	if d == 0 {
		goto aM
	}
	if ay == 0 {
		goto aN
	}
	az = d
	aA = ay
aO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bp != di {
		goto aP
	}
	bq = 1
	if bp != 0 {
		az = az + bq
		aA = aA + bq
		goto aO
	}
	F = 1
k:
	if F != 0 {
		j = f
		k = d
		goto b
	}
C:
	dj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if aw < dj {
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if dk <= aw {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(V)))
	if br == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(br)+20))
	if d == aB {
		goto aQ
	}
	if d == 0 {
		goto aR
	}
	if aB == 0 {
		goto aS
	}
	aC = d
	aD = aB
aT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if bs != dl {
		goto aU
	}
	bt = 1
	if bs != 0 {
		aC = aC + bt
		aD = aD + bt
		goto aT
	}
	G = 1
l:
	if G != 0 {
		n = f
		i = d
		goto e
	}
j:
	bu = bn + 1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(bv)+24))
	if bu < dm {
		au = au + 20
		bm = bv
		bn = bu
		goto aK
	}
	j = f
	k = d
	goto b
V:
	if E <= 0 {
		n = f
		i = d
		goto e
	}
	ar = D
	as = be + 8
	bg = E
aV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ar == 0 {
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at < 0 {
		goto D
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bh = *(*int32)(unsafe.Add(a, uint32(c8+at<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+24))
	bi = da + at<<3
	db = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bh < db {
		j = f
		k = d
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if dc < bh {
		j = f
		k = d
		goto b
	}
D:
	bj = 1
	bk = bg - bj
	if bk != 0 {
		ar = ar - bj
		as = as + 20
		bg = bk
		goto aV
	}
	n = f
	i = d
	goto e
aJ:
	n = f
	i = 0
	goto e
aL:
	F = 1
	goto k
aM:
	F = 0
	goto k
aN:
	F = 0
	goto k
aP:
	F = 0
	goto k
aQ:
	G = 1
	goto l
aR:
	G = 0
	goto l
aS:
	G = 0
	goto l
aU:
	G = 0
	goto l
X:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bw = *(*int32)(unsafe.Add(a, uint32(dn+U<<2)))
	do = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+24))
	bx = dp + U<<3
	dq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if bw < dq {
		j = f
		k = d
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	aP = f
	b8 = base.B2i32(bw <= dr)
	aQ = d
	goto av
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = -4
	u = f
	ad = D
	v = d
	goto o
Z:
	s = 1
	goto h
ab:
	du = base.B2i32(J == 42)
	if J == 42 {
		goto aW
	}
	aF = H
aX:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if by == 0 {
		s = W
		goto h
	}
	if J == 42 {
		goto aY
	}
	X = I
aZ:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if dv != 42 {
		s = W
		goto h
	}
	aG = aF
	bz = by
a0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bA = 124
	if bz&255 == bA {
		bD = X
		aH = bA
		bE = aG
		goto ac
	}
	bB = aG + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if bC != 0 {
		aG = bB
		bz = bC
		goto a0
	}
	bG = X + 1
	goto ad
aW:
	aF = I
	goto aX
aY:
	X = H
	goto aZ
ae:
	bH = s
	goto af
ag:
	bI = base.B2i32(bH == 0)
	goto ah
ai:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+aI<<2)))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+aI<<3)+4))
	if dD <= dA {
		j = f
		k = d
		goto b
	}
	goto aj
ak:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < bK {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bL <= bK+1 {
		goto a1
	}
a2:
	m.StepsLeft = c - 1
	bN = Fn5022(m, d)
	a = m.M
	c = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bQ = bO + bP<<3
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bN
	if bN == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = f
	bR = bP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	*(*int64)(unsafe.Add(a, uint32(bO+bR<<3))) = 0
r:
	m.StepsLeft = c - 1
	Fn5053(m, b)
	a = m.M
	c = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bS = dN
	goto al
a1:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bL <= 0 {
		goto a4
	}
	aJ = 2
a5:
	dJ = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = c - 1
	bM = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, dI, aJ<<3)
	a = m.M
	c = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if bM == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	goto a2
a4:
	aJ = 4
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(b))) = -5
	goto r
a3:
	*(*int32)(unsafe.Add(a, uint32(b))) = -5
	goto r
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bT
	N = Y
	O = 1
	P = 0
	Z = aK
	goto p
ao:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dH
	bX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < bX {
		goto s
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bY <= bX+1 {
		goto a7
	}
a8:
	m.StepsLeft = c - 1
	b0 = Fn5022(m, q)
	a = m.M
	c = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b3 = b1 + b2<<3
	*(*int32)(unsafe.Add(a, uint32(b3))) = b0
	if b0 == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = Y
	b4 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	*(*int64)(unsafe.Add(a, uint32(b1+b4<<3))) = 0
s:
	m.StepsLeft = c - 1
	Fn5053(m, b)
	a = m.M
	c = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dP
	goto ap
a7:
	if bY <= 0 {
		goto ba
	}
	aL = 2
bb:
	dR = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = c - 1
	bZ = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, bV, aL<<3)
	a = m.M
	c = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if bZ == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	goto a8
ba:
	aL = 4
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(b))) = -5
	goto s
a9:
	*(*int32)(unsafe.Add(a, uint32(b))) = -5
	goto s
aq:
	t = 1
	goto i
ar:
	t = 0
	goto i
as:
	t = 0
	goto i
au:
	t = 0
	goto i
aw:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	m.StepsLeft = c - 1
	m.T0[b9].(func(*base.Module, int32, int32, int32, int32))(m, dZ, d0, d1, n)
	a = m.M
	c = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto ax
ay:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < ca {
		goto E
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cb <= ca+1 {
		goto bd
	}
be:
	if i == 0 {
		goto bf
	}
	m.StepsLeft = c - 1
	cf = Fn5022(m, i)
	a = m.M
	c = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cg+ch<<3))) = cf
	if cf != 0 {
		aS = cg
		aT = ch
		goto F
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b))) = -5
E:
	m.StepsLeft = c - 1
	Fn5053(m, b)
	a = m.M
	c = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto az
F:
	ci = aT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ci
	cj = 3
	*(*int32)(unsafe.Add(a, uint32(aS+aT<<(uint(cj)%32))+4)) = n
	*(*int64)(unsafe.Add(a, uint32(aS+ci<<(uint(cj)%32)))) = 0
	goto E
bd:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cb <= 0 {
		goto bh
	}
	aR = 2
bi:
	d7 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = c - 1
	cc = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, d6, aR<<3)
	a = m.M
	c = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if cc == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	goto be
bh:
	aR = 4
	goto bi
bf:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cd+ce<<3))) = 0
	aS = cd
	aT = ce
	goto F
aA:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cl = eb + ck<<2
	ec = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ec + 1
	goto aB
aC:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(ed+cm<<2))) = 0
	goto aD
q:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	ab = 1
	ev = *(*int32)(unsafe.Add(a, uint32(o)))
	if ev == cq {
		r = b
		x = h
		y = n
		z = l
		A = i
		B = ab
		goto d
	}
	aW = 0
	cr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cr == aW {
		goto bj
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX = ew + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	ex = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ex <= aX {
		r = b
		x = h
		y = aW
		z = l
		A = 0
		B = ab
		goto d
	}
	cJ = b
	cK = h
	cL = l
	cM = ab
	aY = cr + aX<<3
	goto z
aE:
	aV = 0
	goto q
aF:
	ei = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = c - 1
	m.T0[ei].(func(*base.Module, int32))(m, cn)
	a = m.M
	c = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto aG
B:
	em = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = em
	en = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+20))
	cp = eo << 2
	if cp != 0 {
		goto bk
	}
bl:
	er = *(*int32)(unsafe.Add(a, uint32(b)+8))
	es = *(*int32)(unsafe.Add(a, uint32(er)+8))
	et = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(es+et<<2)))
	aV = eu
	goto q
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto B
bk:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	base.MemoryCopy(m, ep, eq, cp)
	goto bl
bj:
	r = b
	x = h
	y = aW
	z = l
	A = 0
	B = ab
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if eJ != 0 {
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if cB <= 0 {
		goto bm
	}
	cC = cB - 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cC
	eK = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ag = eK + cC<<4
	eL = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(eO)+20))
	if cD <= 0 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cE == 0 {
		goto bn
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if cF == 0 {
		goto f
	}
	cG = cD << 2
	if cG == 0 {
		goto f
	}
	base.MemoryCopy(m, cF, cE, cG)
f:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if cH == 0 {
		r = e
		x = Q
		y = ae
		z = R
		A = w
		B = af
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if cI != 0 {
		p = cI
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cJ = e
	cK = Q
	cL = R
	cM = af
	aY = cH + eP<<3
	goto z
g:
	af = 0
	goto n
O:
	eC = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = c - 1
	m.T0[eC].(func(*base.Module, int32))(m, cw)
	a = m.M
	c = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto P
y:
	eF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(eG)+20))
	if cz == 0 {
		goto g
	}
	cA = cz << 2
	if cA == 0 {
		goto g
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)+84))
	eI = *(*int32)(unsafe.Add(a, uint32(e)+44))
	base.MemoryCopy(m, eH, eI, cA)
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 0
	goto y
bm:
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto f
bn:
	*(*int32)(unsafe.Add(a, uint32(e))) = -4
	goto f
}
func Fn5437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, P, e, Q, x, y, j, R, k, S, c, T, z, U, A, V int32
	var W, B, l, X, Y, Z, aa, n, C, o, f, p, D, ab, E, ac int32
	var ad, F, ae, q, r, s, t, G, af, H, g, ag, I, ah, J, ai int32
	var u, aj, i, K, ak, v, al, L, N, am, O, an, w, ao, ap, aq int32
	var ar, as, at, h int32
	d = 0
	P = m.G0
	e = P - 16
	m.G0 = e
	if l2 == d {
		h = d
		goto d
	}
	if l1 != 0 {
		goto j
	}
	if l0 != 0 {
		k = l0
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if x != 0 {
		j = x
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if y != 0 {
		j = y
		goto g
	}
	k = 0
h:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	c = Fn5411(m, k, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if c == 0 {
		h = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	if l1 == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if z == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = e + 12
	m.StepsLeft = b - 1
	V = Fn5438(m, l1, U, A)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V < 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	r = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if q == r {
		goto l
	}
	if q == 0 {
		goto m
	}
	if r == 0 {
		goto n
	}
	s = q
	t = r
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if G != af {
		goto p
	}
	H = 1
	if G != 0 {
		s = s + H
		t = t + H
		goto o
	}
	g = 1
e:
	if g != 0 {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.StepsLeft = b - 1
	I = Fn5439(m, l1, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	if I == 0 {
		goto b
	}
f:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if J != 0 {
		goto r
	}
s:
	if l1 == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if al == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if N == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if am == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	O = Fn5351(m, L, N, l2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn5441(m, l2)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ap = Fn5346(m, c, w)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ap < 0 {
		goto b
	}
c:
	h = c
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
g:
	R = *(*int32)(unsafe.Add(a, uint32(j)+32))
	k = R
	goto h
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Q != 1 {
		h = d
		goto d
	}
	j = l1
	goto g
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn5399(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	h = d
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	goto f
k:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	Z = Fn5438(m, X, Y, A)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n == 0 {
		goto f
	}
	o = 0
	p = l1
	C = o
	f = p
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if D != 0 {
		o = f
		p = D
		C = o
		f = p
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f == ab {
		goto u
	}
	E = f
v:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	F = Fn5389(m, E, ac, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = F
	if F != 0 {
		goto f
	}
	goto b
u:
	E = C
	goto v
l:
	g = 1
	goto e
m:
	g = 0
	goto e
n:
	g = 0
	goto e
p:
	g = 0
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	goto f
r:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	u = Fn5440(m, J, ai, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	if u == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	i = u
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if K != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	ak = *(*int32)(unsafe.Add(a, uint32(i)+24))
	v = ak
y:
	if v != 0 {
		i = v
		goto w
	}
	goto s
x:
	v = K
	goto y
}
func Fn5440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, d, e, j, g, x, F, c, k, G, H, I, J, o, s int32
	var y, z, p, A, B, K, f, q, r, C, D, l, n, t, u, E int32
	var L, N, v, O, w int32
	_ = I
	h = 0
	if l0 == h {
		goto h
	}
	i = l0
	d = h
	e = h
	j = h
	g = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+24))
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if F == 14 {
		goto j
	}
	m.StepsLeft = b - 1
	B = Fn5442(m, i, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if B == 0 {
		goto k
	}
	f = B
	q = d
	r = j
d:
	if e == 0 {
		goto l
	}
	if f == g {
		l = q
		n = e
		t = r
		u = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = f
	C = e
	D = g
m:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = D
	l = q
	n = C
	t = r
	u = f
e:
	if x != 0 {
		i = x
		d = l
		e = n
		j = t
		g = u
		goto i
	}
	E = 0
	if base.B2i32(l1 == E)|base.B2i32(l == E) != 0 {
		w = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = l
	m.StepsLeft = b
	return n
h:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return w
c:
	v = 0
	if j == v {
		w = v
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = 0
	w = v
	goto b
k:
	m.StepsLeft = b - 1
	Fn5400(m, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5394(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
j:
	if l1 == 0 {
		l = d
		n = e
		t = j
		u = g
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if c|d == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = z
	p = z
f:
	if p == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = o
g:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	f = c
	q = d
	r = 1
	goto d
n:
	m.StepsLeft = b - 1
	k = Fn5443(m, i)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if k == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	I = Fn5423(m, k, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+20)) = l2
		f = k
		q = k
		r = j
		goto d
	}
a:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	Fn5400(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
o:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if y == 0 {
		p = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = s
	p = s
	goto f
p:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if A == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = o
	goto g
l:
	C = f
	D = 0
	goto m
}
func Fn5442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ao, h, ap, aq, ar, as, at, au, av, aw, ax, ay, c, az, j int32
	var i, K, aA, aB, aC, aD, u, aE, e, L, N, O, P, aF, aG, v int32
	var Q, R, S, T, aH, aI, o, U, aJ, V, aK, aL, W, aM, aN, aO int32
	var aP, w, x, X, aQ, aR, aS, aT, aU, aV, aW, y, Y, Z, aX, aa int32
	var p, q, z, k, aY, A, ab, aZ, r, ac, a0, B, a1, C, ad, ae int32
	var af, a2, ag, ah, ai, a3, D, a4, E, F, aj, a5, f, l, s, t int32
	var a6, ak, G, H, al, a7, am, I, J, an, a8, a9, ba, bb, bc, bd int32
	var d int32
	var g int64
	n = 0
	ao = m.G0
	h = ao - 16
	m.G0 = h
	if l0 == n {
		d = n
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch ap - 1 {
	case 0, 2, 3, 4, 6, 7, 10, 18, 19:
		goto q
	case 1:
		goto r
	default:
		d = n
	case 8, 12:
		goto s
	case 13:
		goto t
	case 17:
		goto u
	}
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return d
q:
	ay = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	c = m.T0[ay].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if c == 0 {
		d = n
		goto c
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 10465352 {
		goto v
	}
	if i == 10465357 {
		goto w
	}
	if i == 10465367 {
		goto x
	}
	if i == 0 {
		e = j
		goto d
	}
	if l1 == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if K == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aA = Fn5506(m, K, i, -1)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	u = aA
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	if u == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = aE
d:
	if e != 1 {
		goto z
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(aG)
i:
	if l3 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = v - 1
	if Q != 18 {
		goto A
	}
	R = 0
B:
	if R != 0 {
		o = v
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if S == 0 {
		o = v
		goto j
	}
	m.StepsLeft = b - 1
	T = Fn5436(m, S)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = T
	if T == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = aI
j:
	if o != 1 {
		B = o
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if U != 0 {
		goto C
	}
D:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Z == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aX != 1 {
		goto g
	}
	aa = 0
	p = aa
	q = aa
	z = Z
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	k = Fn5437(m, 0, c, z)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if k == 0 {
		goto F
	}
	if q != 0 {
		goto G
	}
	r = k
H:
	ac = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if ac != 0 {
		p = r
		q = k
		z = ac
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if r == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = a0
k:
	if B != 5 {
		goto l
	}
	if l1 != 0 {
		goto I
	}
J:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l1 == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ad == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	if ae == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	af = Fn5112(m, ae, C)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		D = af
		goto n
	}
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if a2 == 1 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ag == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	if ah == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ai = Fn5112(m, ah, C)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		D = ai
		goto n
	}
f:
	m.StepsLeft = b - 1
	a3 = Fn5176(m, C)
	a = m.M
	b = m.StepsLeft
	D = a3
n:
	E = D
K:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
e:
	a9 = *(*int32)(unsafe.Add(a, _consts[61]))
	if a9 == 0 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, _consts[62]))
	if ba == 0 {
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	m.T0[bb].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
o:
	d = c
	goto c
s:
	m.StepsLeft = b - 1
	aw = Fn5444(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = aw
	goto c
t:
	m.StepsLeft = b - 1
	au = Fn5443(m, l0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = au
	goto c
u:
	m.StepsLeft = b - 1
	as = Fn5436(m, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = as
	goto c
r:
	m.StepsLeft = b - 1
	aq = Fn5437(m, l1, l2, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		d = aq
		goto c
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn5395(m, c)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	d = 0
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10465352
	e = j
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10465357
	e = j
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10465367
	e = j
	goto d
h:
	m.StepsLeft = b - 1
	aC = Fn5022(m, i)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	u = aC
	goto y
z:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = 0
	if int32(1)<<(uint(e)%32)&1572896 != 0 {
		goto L
	}
	O = N
M:
	if base.B2i32(L == N)|O != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	P = Fn5022(m, L)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P
	if P != 0 {
		goto i
	}
	goto b
L:
	O = base.B2i32(uint32(e) <= 20)
	goto M
g:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto b
A:
	R = Q
	goto B
l:
	if l3 == 2 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aj = Fn5442(m, F, l1, c, 2)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if aj == 0 {
		goto b
	}
	f = aj
	l = c
	s = F
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if f != t {
		goto O
	}
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if a6 != 5 {
		goto Q
	}
R:
	G = l
	H = s
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if al != 0 {
		goto T
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	am = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if am != l0 {
		G = a7
		H = am
		goto S
	}
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = h + 12
	m.StepsLeft = b - 1
	aK = Fn5438(m, c, aJ, V)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if W == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = W
V:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Y != 1 {
		B = Y
		goto k
	}
	goto D
U:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	m.StepsLeft = b - 1
	aO = Fn5438(m, l0, aN, V)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO < 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if w != 0 {
		goto W
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	aV = Fn5439(m, c, aU)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	y = aV
X:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	if y == 0 {
		goto b
	}
	goto V
W:
	x = c
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if X != 0 {
		x = X
		goto Y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	aS = Fn5389(m, x, aQ, aR)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	y = aS
	goto X
F:
	if p == 0 {
		goto g
	}
	A = p
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A)+24))
	m.StepsLeft = b - 1
	Fn5399(m, A)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if ab != 0 {
		A = ab
		goto Z
	}
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = k
	r = p
	goto H
aa:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = a4
	goto K
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if a1 == l1 {
		goto aa
	}
	goto J
O:
	if t == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = t
ac:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
	goto P
ab:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	goto ac
p:
	m.StepsLeft = b - 1
	an = Fn5442(m, I, l1, J, 2)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if an != 0 {
		f = an
		l = J
		s = I
		goto N
	}
	goto b
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ak != 0 {
		I = ak
		J = f
		goto p
	}
	goto R
T:
	I = al
	J = G
	goto p
}
func Fn5443(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a5, a6, a7, c, a8, U, V, a9, W, X, ba, Y, Z, bb, aa, ab int32
	var bc, ac, ad, bd, ae, af, r, d, be, bf, j, o, h, ag, ah, ai int32
	var aj, ak, al, am, s, an, t, ao, ap, u, aq, ar, as, at, v, w int32
	var x, y, au, av, z, aw, ax, ay, e, A, az, bg, aA, bh, bi, bj int32
	var bk, bl, aB, B, C, aC, bm, k, l, p, i, aD, aE, aF, aG, aH int32
	var aI, aJ, D, aK, E, aL, aM, F, aN, aO, aP, aQ, G, H, I, J int32
	var aR, aS, K, aT, aU, aV, f, L, aW, bn, aX, bo, bp, bq, br, bs int32
	var aY, N, O, aZ, bt, n, bu, bv, bw, P, a0, bx, Q, by, bz, R int32
	var a1, bA, S, q, a2, T, a3, bB, g, a4, bC int32
	if l0 == 0 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	c = Fn5393(m, 0, a5, a6, a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if c != 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if U != 0 {
		goto s
	}
t:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if W != 0 {
		goto u
	}
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if Y != 0 {
		goto w
	}
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aa != 0 {
		goto y
	}
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ac != 0 {
		goto A
	}
B:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ae == 0 {
		goto C
	}
	af = ae
	r = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = af
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch be - 8 {
	case 0:
		goto F
	default:
	case 7:
		goto G
	case 8:
		goto H
	case 9:
		goto I
	}
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a2 != 0 {
		d = a2
		goto E
	}
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	Fn5394(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	V = Fn5180(m, U)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = V
	if V == 0 {
		goto b
	}
	goto t
u:
	m.StepsLeft = b - 1
	X = Fn5118(m, W, 2891, 2890)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X
	if X == 0 {
		goto b
	}
	goto v
w:
	m.StepsLeft = b - 1
	Z = Fn5118(m, Y, 2887, 2886)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Z
	if Z == 0 {
		goto b
	}
	goto x
y:
	m.StepsLeft = b - 1
	ab = Fn5118(m, aa, 2889, 2888)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ab
	if ab == 0 {
		goto b
	}
	goto z
A:
	m.StepsLeft = b - 1
	ad = Fn5180(m, ac)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ad
	if ad == 0 {
		goto b
	}
	goto B
C:
	m.StepsLeft = b
	return c
J:
	m.StepsLeft = b
	return c
i:
	if r == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = g
L:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a4 != 0 {
		af = a4
		r = g
		goto D
	}
	goto J
F:
	T = 0
	m.StepsLeft = b - 1
	a3 = Fn5442(m, d, T, T, T)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if a3 == 0 {
		goto b
	}
	g = a3
	goto i
f:
	if q != 0 {
		g = q
		goto i
	}
	goto e
G:
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+48))
	R = 0
	if c == R {
		S = R
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a1 == 0 {
		S = R
		goto j
	}
	m.StepsLeft = b - 1
	bA = Fn5114(m, a1, by, bz)
	a = m.M
	b = m.StepsLeft
	S = bA
j:
	q = S
	goto f
H:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+56))
	P = 0
	if c == P {
		Q = P
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if a0 == 0 {
		Q = P
		goto k
	}
	m.StepsLeft = b - 1
	bx = Fn5113(m, a0, bv, bw, bu)
	a = m.M
	b = m.StepsLeft
	Q = bx
k:
	q = Q
	goto f
I:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+48))
	switch bf - 1 {
	case 0, 1, 2:
		goto M
	case 3, 4:
	default:
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = 0
	if base.B2i32(l == i)|base.B2i32(p == i) != 0 {
		n = i
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aD == 0 {
		n = i
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aF = base.I32_rotl(aE, int32(15))
	aG = aE ^ 15104
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aH != 0 {
		goto N
	}
	F = aG
	aN = aF
O:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = F * 81
	aQ = 7
	G = 5
	H = base.I32_rotl(aP+base.I32_rotl(aN+F*9, aQ)*G, aQ) * G
	I = H ^ aP + base.I32_rotl(H, int32(14))
	J = I ^ H + base.I32_rotl(I, int32(26))
	aR = J ^ I + base.I32_rotl(J, G)
	aS = aR ^ J + base.I32_rotl(aR, int32(24))
	K = aD - 1
	aT = aS & K
	aU = aO + aT*20
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		n = i
		goto c
	}
	f = aU
	L = 0
	aW = aV
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW != aS|-2147483648 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if base.B2i32(bn == 0)|base.B2i32(aX != p) != 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bo != 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bp == 0 {
		goto m
	}
l:
	m.StepsLeft = b - 1
	bq = Fn10589(m, aX, p)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if br != 0 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bs == 0 {
		goto m
	}
g:
	aY = L + (aT + 1)
	if aY&K != 0 {
		goto Q
	}
	N = aO
R:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		n = i
		goto c
	}
	aZ = L + 1
	if uint32(aZ) <= uint32((aY-O)&K) {
		f = N
		L = aZ
		aW = O
		goto P
	}
	n = i
c:
	q = n
	goto f
M:
	j = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if j == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = 0
	if base.B2i32(j == h)|base.B2i32(o == h) != 0 {
		k = h
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ag == 0 {
		k = h
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ai = base.I32_rotl(ah, int32(15))
	aj = ah ^ 15104
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ak != 0 {
		goto S
	}
	u = aj
	aq = ai
T:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	as = u * 81
	at = 7
	v = 5
	w = base.I32_rotl(as+base.I32_rotl(aq+u*9, at)*v, at) * v
	x = w ^ as + base.I32_rotl(w, int32(14))
	y = x ^ w + base.I32_rotl(x, int32(26))
	au = y ^ x + base.I32_rotl(y, v)
	av = au ^ y + base.I32_rotl(au, int32(24))
	z = ag - 1
	aw = av & z
	ax = ar + aw*20
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay == 0 {
		k = h
		goto d
	}
	e = ax
	A = 0
	az = ay
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az != av|-2147483648 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(bg == 0)|base.B2i32(aA != o) != 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bh != 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bi == 0 {
		goto o
	}
n:
	m.StepsLeft = b - 1
	bj = Fn10589(m, aA, o)
	a = m.M
	b = m.StepsLeft
	if bj != 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bk != 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bl == 0 {
		goto o
	}
h:
	aB = A + (aw + 1)
	if aB&z != 0 {
		goto V
	}
	B = ar
W:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		k = h
		goto d
	}
	aC = A + 1
	if uint32(aC) <= uint32((aB-C)&z) {
		e = B
		A = aC
		az = C
		goto U
	}
	k = h
d:
	q = k
	goto f
S:
	al = ak
	am = aj
	s = o + 1
	an = ai
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = (am + al&255) * 9
	ao = base.I32_rotl(t+an, int32(7)) * 5
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ap != 0 {
		al = ap
		am = t
		s = s + 1
		an = ao
		goto X
	}
	u = t
	aq = ao
	goto T
Y:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = bm
	goto d
o:
	goto Y
V:
	B = e + 20
	goto W
N:
	aI = aH
	aJ = aG
	D = p + 1
	aK = aF
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = (aJ + aI&255) * 9
	aL = base.I32_rotl(E+aK, int32(7)) * 5
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aM != 0 {
		aI = aM
		aJ = E
		D = D + 1
		aK = aL
		goto Z
	}
	F = E
	aN = aL
	goto O
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = bt
	goto c
m:
	goto aa
Q:
	N = f + 20
	goto R
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	goto L
}
func Fn5444(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, w, c, x, i, j, y, z, A, B, C, D, E, F, k, G int32
	var l, H, n, o, I, p, q, J, K, r, e, L, N, O, s, t int32
	var P, u, f, Q, d, v, R, g, S int32
	var T int64
	_ = N
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return 0
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	c = m.T0[w].(func(*base.Module, int32) int32)(m, 96)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	base.MemoryFill(m, c, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9
	if h != 0 {
		goto g
	}
	i = 8679787
h:
	m.StepsLeft = b - 1
	j = Fn5022(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	if j == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c
	B = *(*int32)(unsafe.Add(a, _consts[61]))
	if B == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[62]))
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 0 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n != 0 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if p != 0 {
		goto n
	}
o:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = K
	T = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = T
	if l1 == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r != 0 {
		goto q
	}
r:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if s != 0 {
		goto s
	}
t:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	f = Fn5440(m, u, c, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	d = f
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if v != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g = R
x:
	if g != 0 {
		d = g
		goto v
	}
	m.StepsLeft = b
	return c
c:
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	i = h
	goto h
i:
	z = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn5402(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
j:
	G = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	l = m.T0[G].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	if l == 0 {
		goto b
	}
	goto k
l:
	m.StepsLeft = b - 1
	o = Fn5022(m, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o
	if o == 0 {
		goto b
	}
	goto m
n:
	m.StepsLeft = b - 1
	q = Fn5022(m, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = q
	if q == 0 {
		goto b
	}
	goto o
p:
	m.StepsLeft = b
	return c
q:
	m.StepsLeft = b - 1
	e = Fn5443(m, r)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	N = Fn5423(m, e, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	t = Fn5436(m, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	if t == 0 {
		goto b
	}
	goto t
u:
	m.StepsLeft = b
	return c
w:
	g = v
	goto x
}
func Fn5487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, cj, s, ck, aW, aX, aY, d, aw, cl, B, cm, C, cn, D, co int32
	var E, cp, F, cq, G, cr, H, cs, I, ct, J, cu, aZ, a0, e, a1 int32
	var cv, K, cw, a2, cx, aa, ab, ac, ax, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, a3, a4, cM, cN, cO, cP, cQ, cR, cS int32
	var ad, a5, f, g, l, cT, c, ay, az, j, a6, cU, p, cV, cW, ae int32
	var a7, L, a8, t, u, a9, ba, cX, aA, bb, aB, bc, bd, cY, cZ, c0 int32
	var af, c1, aC, ag, aD, c2, c3, h, i, c4, be, aE, bf, c5, c6, c7 int32
	var c8, bg, bh, bi, aF, c9, da, db, dc, bj, dd, de, df, dg, bk, dh int32
	var di, dj, dk, bl, dl, dm, dn, do, bm, dp, dq, dr, ds, bn, dt, du int32
	var dv, dw, dx, bo, dy, N, ah, q, O, ai, dz, bp, n, bq, P, aj int32
	var dA, br, aG, aH, bs, bt, ak, dB, aI, v, al, dC, bu, w, Q, x int32
	var bv, bw, dD, dE, bx, by, bz, bA, bB, bC, aJ, dF, am, bD, dG, R int32
	var bE, aK, S, dH, dI, bF, dJ, dK, bG, dL, dM, bH, dN, dO, aL, bI int32
	var an, bJ, dP, dQ, bK, bL, aM, bM, dR, dS, bN, dT, dU, dV, dW, dX int32
	var bO, dY, T, ao, r, U, ap, dZ, bP, o, bQ, V, aq, d0, bR, aN int32
	var aO, bS, bT, ar, d1, aP, y, as, d2, bU, z, W, A, bV, bW, d3 int32
	var d4, bX, bY, bZ, b0, b1, b2, aQ, d5, at, b3, d6, X, b4, aR, Y int32
	var d7, d8, b5, d9, ea, b6, eb, ec, b7, ed, ee, aS, b8, au, b9, ef int32
	var eg, ca, cb, aT, cc, eh, ei, aU, cd, ce, cf, cg, ch, ej, ek, Z int32
	var aV, ci, el, em, en, eo, k int32
	av = 0
	cj = m.G0
	s = cj - 32
	m.G0 = s
	if l6 == av {
		k = av
		goto c
	}
	if l7 == 1 {
		goto F
	}
G:
	aW = 12717824
	if 23 < uint32(l5) {
		d = aW
		aw = 0
		goto q
	}
	aX = 0
	if int32(1)<<(uint(l5)%32)&8388922 == aX {
		d = aW
		aw = aX
		goto q
	}
	if l3 != 0 {
		goto H
	}
	aY = 12717824
I:
	d = aY
	aw = l3
q:
	if l4 == 0 {
		goto J
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if cl == 1 {
		e = l4
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if B == 0 {
		e = l4
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if cm == 1 {
		goto K
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if C == 0 {
		e = B
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if cn == 1 {
		goto L
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if D == 0 {
		e = C
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if co == 1 {
		goto M
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if E == 0 {
		e = D
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cp == 1 {
		goto N
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if F == 0 {
		e = E
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cq == 1 {
		goto O
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if G == 0 {
		e = F
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if cr == 1 {
		goto P
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if H == 0 {
		e = G
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if cs == 1 {
		goto Q
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if I == 0 {
		e = H
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ct == 1 {
		goto R
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if J == 0 {
		e = I
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if cu == 1 {
		goto S
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aZ != 0 {
		goto T
	}
	a0 = J
U:
	e = a0
b:
	if l8 != 0 {
		K = l8
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if a1 == 0 {
		goto V
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	K = cv
r:
	if l9 != 0 {
		aa = e
		ab = K
		ac = l9
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cw == 1 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	cx = Fn5450(m, e, 0)
	a = m.M
	b = m.StepsLeft
	aa = e
	ab = K
	ac = cx
i:
	ax = -1
	m.StepsLeft = b - 1
	cy = Fn5488(m, d, aw, aa, l5, l6, l7, ab, ac, l10, l11, l12, l13, l14, l15, l16)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		k = ax
		goto c
	}
	if d != 12717824 {
		goto Y
	}
Z:
	if l0 != 0 {
		goto aa
	}
	cP = *(*int32)(unsafe.Add(a, _consts[64]))
	if cP != 0 {
		goto ab
	}
	ad = 0
	if l1 == ad {
		k = ad
		goto c
	}
	a5 = 0
	if base.B2i32(base.B2i32(l1 == 2859)|base.B2i32(l1 == 2860)|(base.B2i32(l1 == 2852)|base.B2i32(l1 == 2901)) == a5)&base.B2i32(l1 != 2851) == a5 {
		goto ac
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = en
	m.StepsLeft = b - 1
	m.T0[l1].(func(*base.Module, int32, int32, int32))(m, l2, 8461360, s)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	k = ad
c:
	m.G0 = s + 32
	m.StepsLeft = b
	return k
F:
	ck = *(*int32)(unsafe.Add(a, _consts[65]))
	if ck == 0 {
		k = av
		goto c
	}
	goto G
H:
	aY = l3 + 384
	goto I
J:
	aa = 0
	ab = l8
	ac = l9
	goto i
K:
	e = B
	goto b
L:
	e = C
	goto b
M:
	e = D
	goto b
N:
	e = E
	goto b
O:
	e = F
	goto b
P:
	e = G
	goto b
Q:
	e = H
	goto b
R:
	e = I
	goto b
S:
	e = J
	goto b
T:
	a0 = aZ
	goto U
V:
	K = 0
	goto r
W:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+56)))
	if uint32((a2-1)&65535) < 65534 {
		aa = e
		ab = K
		ac = a2
		goto i
	}
	goto X
a:
	m.StepsLeft = b
	return 0
Y:
	if d == 0 {
		k = ax
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a3
	if a3 != 0 {
		goto ad
	}
	a4 = 0
ae:
	m.StepsLeft = b - 1
	cM = Fn5489(m, 12717824, cL, cK, cJ, cI, cH, cG, cF, cE, cD, cC, cB, cA, a4, s+16)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM < 0 {
		k = ax
		goto c
	}
	goto Z
ad:
	a4 = 8461360
	goto ae
aa:
	m.StepsLeft = b - 1
	m.T0[l0].(func(*base.Module, int32, int32))(m, l2, d)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	k = 0
	goto c
ab:
	cQ = *(*int32)(unsafe.Add(a, _consts[66]))
	cR = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[cR].(func(*base.Module, int32, int32))(m, cQ, d)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	k = 0
	goto c
ac:
	f = *(*int32)(unsafe.Add(a, _consts[67]))
	g = *(*int32)(unsafe.Add(a, _consts[68]))
	l = 0
	cT = m.G0
	c = cT - 496
	m.G0 = c
	if base.B2i32(d == l)|base.B2i32(f == l) != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ay == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+48))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 23 < uint32(j) {
		p = 0
		goto s
	}
	a6 = 0
	if int32(1)<<(uint(j)%32)&8388922 == a6 {
		p = a6
		goto s
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	p = cU
s:
	if az == 0 {
		ae = l
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if base.B2i32(j == 17)|base.B2i32(cV != 1) != 0 {
		ae = l
		goto t
	}
	cW = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ae = cW
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p == 0 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if u == 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if a9 == 0 {
		goto af
	}
	aB = u
	bc = l
	bd = a9
ag:
	cY = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = cY
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = bd
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8723555, c+304)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	h = aB
	i = bc
e:
	if ae != 0 {
		goto ah
	}
ai:
	be = 1
	aE = j - be
	bf = 0
	if base.B2i32(29 < uint32(aE))|base.B2i32(int32(base.Ui32(int32(1048558845))>>(uint(aE)%32))&be == bf) == bf {
		goto aj
	}
ak:
	if uint32(a7) <= 3 {
		goto al
	}
am:
	if t != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 8596189
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8736387, c+192)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
v:
	if p == 0 {
		goto f
	}
	if h == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if bj != 0 {
		goto ao
	}
	if ay != 81 {
		goto g
	}
ap:
	de = *(*int32)(unsafe.Add(a, uint32(h)+16))
	df = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(df) <= uint32(de) {
		goto g
	}
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8664819, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(dh) <= uint32(bk) {
		goto h
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = di
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8615645, c+176)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bl = dk + 1
	dl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(dl) <= uint32(bl) {
		goto h
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = dm
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8615645, c+160)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bm = do + 2
	dp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(dp) <= uint32(bm) {
		goto h
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dq
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8615645, c+144)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bn = ds + 3
	dt = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(dt) <= uint32(bn) {
		goto h
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = du
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8615645, c+128)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8761975, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
g:
	dx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if dx == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = 80
	bo = c + 488
	dy = m.G0
	N = dy - 16
	m.G0 = N
	ah = *(*int32)(unsafe.Add(a, uint32(bo)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(q) <= uint32(O) {
		n = q
		goto w
	}
	ai = q
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	switch dz - 10 {
	case 0, 3:
		goto ar
	default:
		n = ai
	}
w:
	bq = 0
	if base.B2i32(ah <= bq)|base.B2i32(uint32(n) <= uint32(O)) == bq {
		goto as
	}
	aI = n
	v = n
x:
	if uint32(q) <= uint32(v) {
		w = v
		goto k
	}
	al = v
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	if -65 < dC {
		w = al
		goto k
	}
	bu = al + 1
	if bu != q {
		al = bu
		goto at
	}
	w = v + (q - aI)
k:
	Q = w
	x = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if int32(1)<<(uint(bv)%32)&9217 != 0 {
		goto av
	}
	bw = 0
aw:
	if bw != 0 {
		goto l
	}
	dD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = dD - Q
	m.StepsLeft = b - 1
	dE = Fn5039(m, Q, N+12)
	a = m.M
	b = m.StepsLeft
	if dE < 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	by = bx + x
	if ah < by {
		goto l
	}
	Q = Q + bx
	x = by
	goto au
d:
	m.G0 = c + 496
	k = ad
	goto c
y:
	if base.B2i32(L == 0)|base.B2i32(j != 1) != 0 {
		h = ag
		i = aD
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = c2
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8723595, c+288)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	h = ag
	i = aD
	goto e
u:
	if a8 != 0 {
		goto ax
	}
	af = 0
	if L == af {
		aC = af
		goto m
	}
	if j&-4 == 16 {
		goto z
	}
	switch j - 1 {
	case 0, 3:
		goto z
	default:
		h = af
		i = l
		goto e
	}
af:
	ba = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if ba < 2 {
		ag = u
		aD = l
		goto y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(p)+48))
	aA = *(*int32)(unsafe.Add(a, uint32(cX+ba<<2-8)))
	bb = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bb == 0 {
		ag = aA
		aD = u
		goto y
	}
	aB = aA
	bc = u
	bd = bb
	goto ag
m:
	h = aC
	i = l
	goto e
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = a8
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8723555, c+272)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aC = 0
	goto m
z:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = L
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8723595, c+256)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aC = af
	goto m
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = ae
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8723377, c+240)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto ai
aj:
	c5 = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[69])))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, c5, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto ak
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[70])))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, c7, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto am
an:
	if t == 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	bg = Fn10596(m, t)
	a = m.M
	b = m.StepsLeft
	bh = 0
	if bh < bg {
		goto az
	}
	bi = bh
aA:
	aF = bi
aB:
	if aF <= 0 {
		goto A
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+t-1))))
	if c9 == 10 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = t
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8736387, c+224)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto v
A:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = t
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8461360, c+208)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto v
ay:
	aF = 0
	goto aB
az:
	bi = bg
	goto aA
f:
	if j != 12 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aU == 0 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if 99 < cd {
		goto d
	}
	if aU == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	ce = Fn10596(m, aU)
	a = m.M
	b = m.StepsLeft
	cf = 0
	if cf < ce {
		goto aD
	}
	cg = cf
aE:
	ch = cg
aF:
	if ch <= cd {
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ej
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8736387, c+16)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if Z <= 0 {
		goto aG
	}
	if Z == 0 {
		aV = Z
		goto B
	}
	base.MemoryFill(m, c+320, int32(32), Z)
	aV = Z
B:
	ci = c + 320
	el = 94
	*(*uint16)(unsafe.Add(a, uint32(aV+ci))) = uint16(el)
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8736387, c)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto d
j:
	if i == 0 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bN != 0 {
		goto aH
	}
	if L == 0 {
		goto n
	}
	if j&-4 == 16 {
		goto C
	}
	switch j - 1 {
	case 0, 3:
		goto C
	default:
	}
n:
	dX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if dX == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = 80
	bO = c + 488
	dY = m.G0
	T = dY - 16
	m.G0 = T
	ao = *(*int32)(unsafe.Add(a, uint32(bO)))
	r = *(*int32)(unsafe.Add(a, uint32(i)+16))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(r) <= uint32(U) {
		o = r
		goto D
	}
	ap = r
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	switch dZ - 10 {
	case 0, 3:
		goto aJ
	default:
		o = ap
	}
D:
	bQ = 0
	if base.B2i32(ao <= bQ)|base.B2i32(uint32(o) <= uint32(U)) == bQ {
		goto aK
	}
	aP = o
	y = o
E:
	if uint32(r) <= uint32(y) {
		z = y
		goto o
	}
	as = y
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	if -65 < d2 {
		z = as
		goto o
	}
	bU = as + 1
	if bU != r {
		as = bU
		goto aL
	}
	z = y + (r - aP)
o:
	W = z
	A = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if int32(1)<<(uint(bV)%32)&9217 != 0 {
		goto aN
	}
	bW = 0
aO:
	if bW != 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = d3 - W
	m.StepsLeft = b - 1
	d4 = Fn5039(m, W, T+12)
	a = m.M
	b = m.StepsLeft
	if d4 < 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(T)+12))
	bY = bX + A
	if ao < bY {
		goto p
	}
	W = W + bX
	A = bY
	goto aM
ao:
	if ay != 81 {
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if dd == 0 {
		goto ap
	}
	goto g
aP:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if aJ != 0 {
		goto aQ
	}
aR:
	am = 0
	bD = c + 320
	*(*uint8)(unsafe.Add(a, uint32(aJ+bD))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bD
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8736387, c+112)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if 0 < R {
		goto aS
	}
	aM = am
aT:
	bM = c + 320
	dR = 94
	*(*uint16)(unsafe.Add(a, uint32(bM+aM))) = uint16(dR)
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bM
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8736387, c+96)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto j
aU:
	n = O
	goto w
ar:
	bp = ai - 1
	if uint32(O) < uint32(bp) {
		ai = bp
		goto aq
	}
	goto aU
as:
	P = n
	aj = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	switch dA - 10 {
	case 0, 3:
		goto aW
	default:
	}
	br = 1
	aG = P - br
	aH = aj + br
	if base.B2i32(uint32(O) < uint32(aG))&base.B2i32(aH < ah) != 0 {
		P = aG
		aj = aH
		goto aV
	}
	bt = n - aH
	ak = aG
aX:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	switch dB - 10 {
	case 0, 3:
		goto aY
	default:
		aI = bt
		v = ak
		goto x
	}
aW:
	bs = n - aj
	if aj == 0 {
		aI = bs
		v = P
		goto x
	}
	bt = bs
	ak = P
	goto aX
aY:
	w = ak + 1
	goto k
aZ:
	*(*int32)(unsafe.Add(a, uint32(bo))) = x
	*(*int32)(unsafe.Add(a, uint32(c+492))) = w
	bz = q - w
	bA = ah - 1
	if x < bA {
		goto a0
	}
	bB = bA
a1:
	if bz < x {
		goto a2
	}
	bC = bB
a3:
	*(*int32)(unsafe.Add(a, uint32(c+484))) = bC
	m.G0 = N + 16
	goto aP
l:
	goto aZ
av:
	bw = base.B2i32(uint32(bv) <= 13)
	goto aw
a0:
	bB = x
	goto a1
a2:
	bC = bz
	goto a3
aQ:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+492))
	base.MemoryCopy(m, c+320, dF, aJ)
	goto aR
aS:
	bE = R & 3
	if 4 <= uint32(R) {
		goto a4
	}
	bI = am
a5:
	an = c + 320 + bI
	bJ = bE
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if dP != 9 {
		goto a7
	}
a8:
	bK = 1
	bL = bJ - bK
	if bL != 0 {
		an = an + bK
		bJ = bL
		goto a6
	}
a9:
	aM = R
	goto aT
a4:
	aK = am
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = c + 320 + aK
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dH != 9 {
		goto bb
	}
bc:
	bF = S + 1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if dJ != 9 {
		goto bd
	}
be:
	bG = S + 2
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if dL != 9 {
		goto bf
	}
bg:
	bH = S + 3
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if dN != 9 {
		goto bh
	}
bi:
	aL = aK + 4
	if R&2147483644 != aL {
		aK = aL
		goto ba
	}
	if bE == 0 {
		goto a9
	}
	bI = aL
	goto a5
bb:
	dI = 32
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(dI)
	goto bc
bd:
	dK = 32
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(dK)
	goto be
bf:
	dM = 32
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(dM)
	goto bg
bh:
	dO = 32
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(dO)
	goto bi
a7:
	dQ = 32
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(dQ)
	goto a8
aH:
	dT = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dT
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bN
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8761507, c+80)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto n
C:
	dV = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dV
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8761516, c - -64)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto n
bj:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if aQ != 0 {
		goto bk
	}
bl:
	at = 0
	b3 = c + 320
	*(*uint8)(unsafe.Add(a, uint32(aQ+b3))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b3
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8736387, c+48)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if 0 < X {
		goto bm
	}
	aT = at
bn:
	cc = c + 320
	eh = 94
	*(*uint16)(unsafe.Add(a, uint32(cc+aT))) = uint16(eh)
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cc
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, g, 8736387, c+32)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto f
bo:
	o = U
	goto D
aJ:
	bP = ap - 1
	if uint32(U) < uint32(bP) {
		ap = bP
		goto aI
	}
	goto bo
aK:
	V = o
	aq = 0
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	switch d0 - 10 {
	case 0, 3:
		goto bq
	default:
	}
	bR = 1
	aN = V - bR
	aO = aq + bR
	if base.B2i32(uint32(U) < uint32(aN))&base.B2i32(aO < ao) != 0 {
		V = aN
		aq = aO
		goto bp
	}
	bT = o - aO
	ar = aN
br:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	switch d1 - 10 {
	case 0, 3:
		goto bs
	default:
		aP = bT
		y = ar
		goto E
	}
bq:
	bS = o - aq
	if aq == 0 {
		aP = bS
		y = V
		goto E
	}
	bT = bS
	ar = V
	goto br
bs:
	z = ar + 1
	goto o
bt:
	*(*int32)(unsafe.Add(a, uint32(bO))) = A
	*(*int32)(unsafe.Add(a, uint32(c+492))) = z
	bZ = r - z
	b0 = ao - 1
	if A < b0 {
		goto bu
	}
	b1 = b0
bv:
	if bZ < A {
		goto bw
	}
	b2 = b1
bx:
	*(*int32)(unsafe.Add(a, uint32(c+484))) = b2
	m.G0 = T + 16
	goto bj
p:
	goto bt
aN:
	bW = base.B2i32(uint32(bV) <= 13)
	goto aO
bu:
	b1 = A
	goto bv
bw:
	b2 = bZ
	goto bx
bk:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+492))
	base.MemoryCopy(m, c+320, d5, aQ)
	goto bl
bm:
	b4 = X & 3
	if 4 <= uint32(X) {
		goto by
	}
	b8 = at
bz:
	au = c + 320 + b8
	b9 = b4
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if ef != 9 {
		goto bB
	}
bC:
	ca = 1
	cb = b9 - ca
	if cb != 0 {
		au = au + ca
		b9 = cb
		goto bA
	}
bD:
	aT = X
	goto bn
by:
	aR = at
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = c + 320 + aR
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if d7 != 9 {
		goto bF
	}
bG:
	b5 = Y + 1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if d9 != 9 {
		goto bH
	}
bI:
	b6 = Y + 2
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if eb != 9 {
		goto bJ
	}
bK:
	b7 = Y + 3
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if ed != 9 {
		goto bL
	}
bM:
	aS = aR + 4
	if X&2147483644 != aS {
		aR = aS
		goto bE
	}
	if b4 == 0 {
		goto bD
	}
	b8 = aS
	goto bz
bF:
	d8 = 32
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(d8)
	goto bG
bH:
	ea = 32
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(ea)
	goto bI
bJ:
	ec = 32
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(ec)
	goto bK
bL:
	ee = 32
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(ee)
	goto bM
bB:
	eg = 32
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(eg)
	goto bC
aC:
	ch = 0
	goto aF
aD:
	cg = ce
	goto aE
aG:
	aV = 0
	goto B
}
func Fn5875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cA, h, cB, ab, c, s, l, aU, aV, J, cC, cD, cE, cF, ac, K int32
	var ad, aW, cG, aX, aY, cH, aZ, a0, a1, L, t, a2, cI, a3, ae, cJ int32
	var cK, a4, a5, cL, cM, a6, a7, cN, cO, a8, a9, cP, ba, cQ, i, bb int32
	var bc, cR, cS, af, bd, cT, be, bf, o, cU, ag, B, cV, cW, cX, cY int32
	var cZ, c0, c1, f, g, N, ah, c2, ai, bg, c3, aj, bh, bi, c4, c5 int32
	var bj, ak, bk, al, c6, c7, bl, C, c8, bm, am, an, O, ao, bn, P int32
	var c9, ap, da, bo, db, dc, bp, bq, dd, Q, de, p, D, aq, ar, br int32
	var as, df, dg, bs, R, dh, di, dj, dk, dl, dm, dn, at, E, bt, au int32
	var u, do, bu, dp, dq, dr, av, bv, aw, v, ds, bw, dt, du, dv, d int32
	var F, dw, bx, by, ax, w, dx, dy, ay, S, az, bz, dz, bA, bB, dA int32
	var bC, bD, bE, T, x, bF, dB, bG, aA, dC, dD, bH, bI, dE, dF, bJ int32
	var bK, dG, dH, bL, bM, dI, bN, bO, dJ, dK, dL, dM, aB, bP, q, aC int32
	var dN, bQ, bR, U, dO, dP, bS, dQ, dR, bT, r, G, aD, bU, dS, bV int32
	var bW, dT, bX, bY, dU, V, dV, bZ, dW, b0, b1, dX, b2, H, b3, dY int32
	var b4, aE, dZ, d0, aF, d1, d2, aG, b5, W, d3, j, k, b6, aH, b7 int32
	var X, y, b8, aI, Y, z, aJ, Z, b9, d4, aK, I, d5, aL, ca, d6 int32
	var cb, d7, aM, d8, cc, cd, d9, ea, eb, ec, ce, ed, ee, ef, cf, cg int32
	var eg, eh, aN, aO, ch, ei, ej, ci, ek, cj, el, aa, em, ck, en, eo int32
	var ep, eq, cl, cm, n, er, es, cn, aP, co, et, cp, cq, eu, aQ, aR int32
	var A, cr, ev, cs, aS, ew, ex, ct, cu, ey, ez, cv, cw, eA, eB, cx int32
	var cy, eC, cz, aT, e int32
	_ = c2
	cA = m.G0
	h = cA - 16
	m.G0 = h
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l4 != 0 {
		goto v
	}
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 0 < ab {
		goto x
	}
	b7 = ab
y:
	X = 0
	if base.B2i32(l4 == X)|base.B2i32(b7 == X) != 0 {
		e = X
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if y <= 0 {
		e = X
		goto c
	}
	b8 = 0
	aI = b8 - y
	Y = b8
	z = y
	aJ = y << 2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = z - 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b9 <= 0 {
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	aK = *(*int32)(unsafe.Add(a, uint32(d4+Z<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	aL = d5
	ca = b9
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	cb = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if I != d7 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(cb)+56))
	if aM != d8 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if aM == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	d9 = Fn5022(m, 8389038)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eb = Fn5036(m, d9, aM)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ce = Fn5036(m, eb, 8388869)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if I == 0 {
		cg = ce
		goto j
	}
	m.StepsLeft = b - 1
	ee = Fn5036(m, ce, I)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	aN = ee
C:
	aO = aN
	ch = aN
D:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	m.StepsLeft = b - 1
	Fn5832(m, h+12, l0, cc)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	ci = Fn5036(m, ej, 8487555)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ci
	m.StepsLeft = b - 1
	cj = Fn5036(m, ci, 8756649)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cj
	aa = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 1, 3086, cc, aa, cj, ch, aa, aa, aa)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ck != 0 {
		goto E
	}
F:
	if aO != 0 {
		goto G
	}
H:
	cl = -1
	cm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cm == 0 {
		e = cl
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if n < z {
		e = cl
		goto c
	}
	if n == 1 {
		goto I
	}
	if n != z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = Z
g:
	aT = 1
	if aT < z {
		aI = aI + aT
		Y = Y + aT
		z = Z
		aJ = aJ - 4
		goto z
	}
	e = 0
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return e
v:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	goto w
x:
	c = 0
	s = ab
	l = base.B2i32(cB != 0)
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)))
	aV = c << 2
	J = *(*int32)(unsafe.Add(a, uint32(aU+aV)))
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	switch cC - 2000 {
	case 0:
		goto L
	case 1:
		goto M
	default:
		j = c
		k = l
	}
d:
	b6 = j + 1
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b6 < aH {
		c = b6
		s = aH
		l = k
		goto K
	}
	b7 = aH
	goto y
h:
	b2 = c - 1
	H = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if b3 < H {
		goto N
	}
	if H <= 0 {
		goto O
	}
	if 536870911 < uint32(H) {
		goto k
	}
	b4 = 1
	aE = int32(uint32(H+b4)>>(uint(b4)%32)) + H
P:
	dZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	d0 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	aF = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, dZ, aE<<2)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if aF == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l4))) = aF
	d2 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aG = d2
	b5 = aF
Q:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(b5+aG<<2))) = J
	j = b2
	k = l
	goto d
b:
	F = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if F == 0 {
		goto R
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	by = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if by != 0 {
		goto S
	}
	ax = bx
T:
	if ax == 0 {
		goto U
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if w <= c {
		e = -1
		goto c
	}
	if w == 1 {
		goto V
	}
	ay = w - 1
	if ay == c {
		goto W
	}
	if ay <= c {
		goto l
	}
	S = (w + (c ^ -1)) & 3
	if S != 0 {
		goto X
	}
	bD = c
Y:
	if uint32(w-c-2) < 3 {
		goto l
	}
	bE = 2
	T = S << (uint(bE) % 32)
	x = c << (uint(bE) % 32)
	bF = bD ^ -1 + w
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l3)))
	bG = dB + T + x
	aA = 4
	dC = *(*int32)(unsafe.Add(a, uint32(bG+aA)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(l3)))
	bH = dD + T + x
	bI = 8
	dE = *(*int32)(unsafe.Add(a, uint32(bH+bI)))
	*(*int32)(unsafe.Add(a, uint32(bH+aA))) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(l3)))
	bJ = dF + T + x
	bK = 12
	dG = *(*int32)(unsafe.Add(a, uint32(bJ+bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ+bI))) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(l3)))
	bL = dH + T + x
	bM = 16
	dI = *(*int32)(unsafe.Add(a, uint32(bL+bM)))
	*(*int32)(unsafe.Add(a, uint32(bL+bK))) = dI
	bN = bF - aA
	if bN != 0 {
		x = x + bM
		bF = bN
		goto Z
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ay
	j = c - 1
	k = d
	goto d
m:
	bt = E
	au = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	if u == 0 {
		goto ab
	}
	do = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if do != 0 {
		bt = u
		au = u
		goto aa
	}
	if au != 0 {
		goto ac
	}
	bu = E
ad:
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = dp
	dq = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[dq].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
ab:
	av = 1
	if at == 0 {
		d = av
		goto b
	}
	bv = E
	aw = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(bv)))
	if v == 0 {
		d = av
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ds != at {
		bv = v
		aw = v
		goto ae
	}
	if aw != 0 {
		goto af
	}
	bw = E
ag:
	dt = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = dt
	du = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[du].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	d = av
	goto b
ah:
	dl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	dm = Fn5958(m, l0, f, g)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm == -1 {
		e = -1
		goto c
	}
	at = dl
	E = bo
	goto m
ai:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c
	goto h
L:
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if cQ != 16 {
		j = c
		k = l
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if i == 0 {
		goto aj
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if bb&1 != 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if bc == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = bb | 1
	m.StepsLeft = b - 1
	cR = Fn5875(m, l0, i, i+40, bc, 0)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == -1 {
		e = -1
		goto c
	}
n:
	af = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if af == 0 {
		d = l
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bd == 0 {
		goto ak
	}
	if l == 0 {
		goto al
	}
	f = bd
	g = af
am:
	N = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+28))
	c2 = base.B2i32(N != ah)
	if N != ah {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bg = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if base.B2i32(ai == bg) == base.B2i32(c3 != bg) {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bh = 0
	bi = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if base.B2i32(aj == bh) == base.B2i32(bi != bh) {
		goto f
	}
	if aj != 0 {
		goto an
	}
ao:
	bj = 1
	if ai == 0 {
		d = bj
		goto b
	}
	ak = ai
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = g + 32
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(bk)))
	if al == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if c6 != c7 {
		bk = al
		goto aq
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bl != 0 {
		ak = bl
		goto ap
	}
	d = bj
	goto b
M:
	if l4 == 0 {
		goto ar
	}
	if s == 1 {
		goto as
	}
	ac = s - 1
	if ac == c {
		goto ai
	}
	if ac <= c {
		goto p
	}
	K = (s + (c ^ -1)) & 3
	if K != 0 {
		goto at
	}
	a0 = c
au:
	if uint32(s-c-2) < 3 {
		goto p
	}
	a1 = 2
	L = K << (uint(a1) % 32)
	t = c << (uint(a1) % 32)
	a2 = a0 ^ -1 + s
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l3)))
	a3 = cI + L + t
	ae = 4
	cJ = *(*int32)(unsafe.Add(a, uint32(a3+ae)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l3)))
	a4 = cK + L + t
	a5 = 8
	cL = *(*int32)(unsafe.Add(a, uint32(a4+a5)))
	*(*int32)(unsafe.Add(a, uint32(a4+ae))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l3)))
	a6 = cM + L + t
	a7 = 12
	cN = *(*int32)(unsafe.Add(a, uint32(a6+a7)))
	*(*int32)(unsafe.Add(a, uint32(a6+a5))) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(l3)))
	a8 = cO + L + t
	a9 = 16
	cP = *(*int32)(unsafe.Add(a, uint32(a8+a9)))
	*(*int32)(unsafe.Add(a, uint32(a8+a7))) = cP
	ba = a2 - ae
	if ba != 0 {
		t = t + a9
		a2 = ba
		goto av
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ac
	goto h
ar:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8446352, 8572319)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD == 0 {
		e = -1
		goto c
	}
a:
	m.StepsLeft = b
	return 0
as:
	cE = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[cE].(func(*base.Module, int32))(m, aU)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto h
at:
	ad = aV
	aW = K
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l3)))
	aX = cG + ad
	aY = 4
	cH = *(*int32)(unsafe.Add(a, uint32(aX+aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cH
	aZ = aW - 1
	if aZ != 0 {
		ad = ad + aY
		aW = aZ
		goto aw
	}
	a0 = c + K
	goto au
aj:
	e = -1
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	d = l
	goto b
al:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	be = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch bf - 2 {
	case 0, 19, 20, 21, 22:
		goto ax
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		ag = be
		goto q
	case 2, 3, 12:
		o = 36
		goto e
	case 4, 5, 6:
		goto ay
	case 13:
		goto az
	case 14:
		goto aA
	case 15, 23:
		goto aB
	case 24:
		goto aC
	default:
	}
	if bf != 2000 {
		ag = be
		goto q
	}
aC:
	o = 20
e:
	cU = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	ag = cU
q:
	m.StepsLeft = b - 1
	B = Fn5943(m, l0, cT, 21, ag)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if B == 0 {
		goto aD
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	cX = Fn5958(m, l0, B, cW)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == -1 {
		e = -1
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+24))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	f = B
	g = c1
	goto am
aA:
	o = 32
	goto e
ay:
	o = 16
	goto e
aB:
	o = 24
	goto e
ax:
	o = 12
	goto e
az:
	o = 52
	goto e
aD:
	e = -1
	goto c
aE:
	m.StepsLeft = b - 1
	dj = Fn5958(m, l0, f, g)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == -1 {
		e = -1
		goto c
	}
	d = 1
	goto b
f:
	C = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if C != 0 {
		goto aF
	}
aG:
	bm = f + 32
	am = *(*int32)(unsafe.Add(a, uint32(f)+32))
	an = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if an == 0 {
		goto aH
	}
	if am != 0 {
		bp = an
		bq = bm
		goto r
	}
	O = 1
	if C == 0 {
		d = O
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bn = 0
	P = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if base.B2i32(ao == bn)|base.B2i32(ao == P)|base.B2i32(P == bn) != 0 {
		goto aI
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	ap = 0
	m.StepsLeft = b - 1
	Fn5839(m, l0, c9, 1793, 2, ap, ap, ap, 8755418, h)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	d = O
	goto b
o:
	if N == 0 {
		goto f
	}
	if N != ah {
		goto aE
	}
	goto f
an:
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if c4 != c5 {
		goto f
	}
	goto ao
aI:
	if ao|base.B2i32(P == 0) != 0 {
		d = O
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = P
	d = O
	goto b
aH:
	Q = 1
	if am == 0 {
		d = Q
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if de == 0 {
		d = Q
		goto b
	}
	D = am
	ar = 0
	p = D
	aq = ar
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = g + 32
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(br)))
	if as == 0 {
		goto aK
	}
	df = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if df != dg {
		br = as
		goto aJ
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if bs != 0 {
		D = bs
		ar = p
		p = D
		aq = ar
		goto s
	}
	d = Q
	goto b
r:
	dd = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	at = dd
	E = bq
	goto m
aL:
	bo = f + 32
	db = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if db == 0 {
		goto ah
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bp = dc
	bq = bo
	goto r
aF:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if c8 != 0 {
		goto aL
	}
	goto aG
aM:
	d = Q
	goto b
aK:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if aq == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = R
aO:
	dh = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[dh].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if R != 0 {
		D = R
		p = D
		goto s
	}
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(bm))) = R
	goto aO
ac:
	bu = au
	goto ad
af:
	bw = aw
	goto ag
W:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c
	j = c - 1
	k = d
	goto d
S:
	bO = 2
	dJ = *(*int32)(unsafe.Add(a, uint32(F)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(bx+c<<(uint(bO)%32)))) = dK
	if by < bO {
		j = c
		k = d
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aB = dL
	bP = c
	q = dM
	aC = 1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(F)))
	bQ = *(*int32)(unsafe.Add(a, uint32(dN+aC<<2)))
	if aB < q {
		goto aQ
	}
	if q <= 0 {
		goto aR
	}
	if 536870911 < uint32(q) {
		goto t
	}
	bR = 1
	U = int32(uint32(q+bR)>>(uint(bR)%32)) + q
aS:
	dO = *(*int32)(unsafe.Add(a, uint32(l3)))
	dP = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	bS = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, dO, U<<2)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if bS == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l3))) = bS
	dR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bT = U
	r = dR
aT:
	G = bP + 1
	if r <= G {
		goto aU
	}
	aD = r << 2
	bU = r
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l3)))
	bV = dS + aD
	bW = 4
	dT = *(*int32)(unsafe.Add(a, uint32(bV-bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = dT
	bX = bU - 1
	if G < bX {
		aD = aD - bW
		bU = bX
		goto aV
	}
	bY = r + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bY
	dU = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(dU+G<<2))) = bQ
	b0 = bY
aW:
	b1 = aC + 1
	dX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if b1 < dX {
		aB = b0
		bP = G
		q = bT
		aC = b1
		goto aP
	}
	j = G
	k = d
	goto d
R:
	dw = *(*int32)(unsafe.Add(a, uint32(l3)))
	ax = dw
	goto T
U:
	e = -1
	goto c
V:
	dx = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[dx].(func(*base.Module, int32))(m, ax)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	j = c - 1
	k = d
	goto d
X:
	az = c << 2
	bz = S
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l3)))
	bA = dz + az
	bB = 4
	dA = *(*int32)(unsafe.Add(a, uint32(bA+bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = dA
	bC = bz - 1
	if bC != 0 {
		az = az + bB
		bz = bC
		goto aX
	}
	bD = c + S
	goto Y
aU:
	bZ = r + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bZ
	dW = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(dW+r<<2))) = bQ
	b0 = bZ
	goto aW
t:
	V = 0
	m.StepsLeft = b - 1
	Fn5484(m, V, V, V, 16, V)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	e = -1
	goto c
aQ:
	bT = q
	r = aB
	goto aT
aR:
	U = 20
	goto aS
k:
	W = 0
	m.StepsLeft = b - 1
	Fn5484(m, W, W, W, 16, W)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	j = b2
	k = l
	goto d
N:
	dY = *(*int32)(unsafe.Add(a, uint32(l4)))
	aG = b3
	b5 = dY
	goto Q
O:
	aE = 2
	goto P
aY:
	m.StepsLeft = b - 1
	eg = Fn5036(m, cg, 8695286)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	aN = eg
	goto C
j:
	goto aY
i:
	cf = ca - 1
	if cf != 0 {
		aL = aL + 4
		ca = cf
		goto A
	}
	goto g
B:
	cd = 0
	if I != 0 {
		aO = cd
		ch = I
		goto D
	}
	cg = cd
	goto j
E:
	en = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[en].(func(*base.Module, int32))(m, ck)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto F
G:
	ep = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[ep].(func(*base.Module, int32))(m, aO)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto H
I:
	er = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[er].(func(*base.Module, int32))(m, cm)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	goto g
J:
	if (n+(Y-y))&3 != 0 {
		goto aZ
	}
	aR = Z
a0:
	if uint32(y-(Y+n)) <= 4294967292 {
		goto a1
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = n - 1
	goto g
aZ:
	cn = 0
	aP = aJ
	co = cn
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = *(*int32)(unsafe.Add(a, uint32(l4)))
	cp = et + aP
	cq = 4
	eu = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp-cq))) = eu
	aQ = co - 1
	if cn-(aI+n)&3 != aQ {
		aP = aP + cq
		co = aQ
		goto a2
	}
	aR = aQ ^ -1 + z
	goto a0
a1:
	A = aR << 2
	cr = aR ^ -1 + n
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l4)))
	cs = ev + A
	aS = 4
	ew = *(*int32)(unsafe.Add(a, uint32(cs+aS)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(l4)))
	ct = ex + A
	cu = 8
	ey = *(*int32)(unsafe.Add(a, uint32(ct+cu)))
	*(*int32)(unsafe.Add(a, uint32(ct+aS))) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(l4)))
	cv = ez + A
	cw = 12
	eA = *(*int32)(unsafe.Add(a, uint32(cv+cw)))
	*(*int32)(unsafe.Add(a, uint32(cv+cu))) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(l4)))
	cx = eB + A
	cy = 16
	eC = *(*int32)(unsafe.Add(a, uint32(cx+cy)))
	*(*int32)(unsafe.Add(a, uint32(cx+cw))) = eC
	cz = cr - aS
	if cz != 0 {
		A = A + cy
		cr = cz
		goto a3
	}
	goto u
	goto u
}
func Fn6066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, x, h, bN, aD, R, bO, bP, bQ, bR, S, T, bS, bT, aE, Y int32
	var aF, aG, aH, Z, aI, E, aJ, bU, aK, bV, bW, aL, aa, aM, aN, U int32
	var bX, bY, aO, c, f, u, F, aP, aQ, ab, bZ, b0, y, b1, G, ac int32
	var b2, b3, b4, ad, b5, aR, b6, aS, aT, ae, b7, af, b8, b9, aU, aV int32
	var ca, j, cb, aW, cc, cd, ce, aX, cf, cg, aY, aZ, ag, ch, ah, ci int32
	var cj, ck, a0, a1, cl, a2, a3, k, l, cm, a4, cn, co, cp, a5, cq int32
	var cr, a6, a7, ai, cs, aj, ct, cu, a8, a9, cv, ba, cw, bb, cx, cy int32
	var H, bc, cz, cA, cB, bd, cC, cD, be, bf, ak, cE, al, cF, cG, bg int32
	var bh, cH, z, e, cI, cJ, cK, bi, cL, I, cM, bj, cN, cO, cP, bk int32
	var cQ, cR, bl, bm, am, cS, an, cT, cU, bn, bo, cV, bp, cW, cX, J int32
	var ao, cY, cZ, c0, ap, c1, c2, bq, br, aq, c3, ar, c4, c5, bs, bt int32
	var g, K, c6, as, at, au, L, c7, c8, c9, da, av, V, bu, db, dc int32
	var N, bv, dd, de, df, bw, dg, dh, bx, by, aw, di, ax, dj, dk, bz int32
	var bA, dl, n, ay, dm, dn, do, A, dp, dq, dr, O, ds, bB, W, dt int32
	var p, du, P, dv, dw, dx, dy, bC, bD, az, dz, bE, dA, dB, aA, dC int32
	var dD, bF, dE, dF, dG, dH, dI, dJ, X, q, bG, bH, bI, v, w, B int32
	var C, D, r, s, dK, i, o, dL, Q, dM, dN, dO, dP, dQ, dR, bJ int32
	var bK, aB, dS, aC, dT, dU, bL, bM, dV, d int32
	_ = c6
	t = 0
	x = m.G0
	h = x + -64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = l2
	if l2 == t {
		d = t
		goto b
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if bN&8 != 0 {
		goto w
	}
	aD = 20
x:
	if aD <= l6 {
		goto y
	}
	if l3 == 0 {
		goto g
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+72)))
	if bP&8 != 0 {
		goto z
	}
	if l7 == 0 {
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	T = *(*int32)(unsafe.Add(a, uint32(S)+64))
	if T != 0 {
		goto A
	}
B:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	aE = *(*int32)(unsafe.Add(a, uint32(S)+36))
	if T != 0 {
		goto C
	}
	Y = l0 + 468
D:
	aF = -1
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	aH = bR + aG
	if uint32(aH) < uint32(aG) {
		goto E
	}
	Z = aH
F:
	aI = Z + 20
	if uint32(aI) < uint32(Z) {
		goto G
	}
	E = aI
H:
	*(*int32)(unsafe.Add(a, uint32(Y))) = E
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if base.B2i32(aJ == 0)|base.B2i32(uint32(E) < 1000001) != 0 {
		goto g
	}
	if E != -1 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 8755024
	U = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 114, 3, U, U, U, U, 8461360, x+-32)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d = t
b:
	m.G0 = h - -64
	m.StepsLeft = b
	return d
w:
	aD = 40
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 8596652
	R = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 114, 3, R, R, R, R, 8461360, x+-16)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO == 0 {
		d = t
		goto b
	}
a:
	m.StepsLeft = b
	return 0
g:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < bY {
		d = t
		goto b
	}
	aO = l6 + 1
	c = 0
	f = t
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+60))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if F != 38 {
		goto L
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if cx == 35 {
		goto M
	}
	if c <= 0 {
		n = c
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(dc-N) < uint32(c) {
		goto N
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c) < uint32(de-N) {
		goto O
	}
	if uint32(N^2147483647) <= uint32(c) {
		goto P
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = 240
	by = (c + N) << 1
	if uint32(by) <= uint32(bx) {
		goto Q
	}
	aw = by
R:
	di = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	ax = m.T0[di].(func(*base.Module, int32, int32) int32)(m, dh, aw)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if ax == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = dk
	bA = ax
T:
	if c != 0 {
		goto U
	}
V:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dl + c
W:
	n = 0
h:
	m.StepsLeft = b - 1
	ay = Fn6075(m, l0, x+-4)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if ay == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	A = Fn6076(m, l0, ay, 1)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[dq].(func(*base.Module, int32))(m, ay)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if A == 0 {
		goto Y
	}
	O = *(*int32)(unsafe.Add(a, uint32(A)+40))
	ds = *(*int32)(unsafe.Add(a, uint32(A)+48))
	if ds == 6 {
		goto Z
	}
	if O == 0 {
		goto aa
	}
	if l3 == 0 {
		goto ab
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	*(*int32)(unsafe.Add(a, uint32(l3)+72)) = dG | 8
	m.StepsLeft = b - 1
	dH = Fn6066(m, l0, l1, O, A, l4, l5, aO, l7)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	*(*int32)(unsafe.Add(a, uint32(l3)+72)) = dJ & -9
	r = n
	s = dH | f
e:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if dK < 2 {
		c = r
		f = s
		goto K
	}
	i = r
	o = s
n:
	if i <= 0 {
		d = o
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(dL-Q) < uint32(i) {
		goto ac
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)+60))
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(i) < uint32(dO-Q) {
		goto ad
	}
	if uint32(Q^2147483647) <= uint32(i) {
		goto ae
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = 240
	bK = (Q + i) << 1
	if uint32(bK) <= uint32(bJ) {
		goto af
	}
	aB = bK
ag:
	dS = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	aC = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, dR, aB)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if aC == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = dU
	bM = aC
ai:
	if i != 0 {
		goto aj
	}
ak:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dV + i
	d = o
	goto b
z:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 89, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	d = t
	goto b
A:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(T)+72)))
	if bS&2 != 0 {
		goto g
	}
	goto B
C:
	Y = T + 76
	goto D
E:
	Z = aF
	goto F
G:
	E = aF
	goto H
I:
	bU = base.I32_div_u_s(E, aJ)
	aK = -1
	bV = *(*int32)(unsafe.Add(a, uint32(S)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aL = aE + (bV - bW)
	if uint32(aL) < uint32(aE) {
		goto al
	}
	aa = aL
am:
	aM = aa + bT
	if uint32(aM) < uint32(aa) {
		goto an
	}
	aN = aM
ao:
	if uint32(bU) <= uint32(aN) {
		goto g
	}
	goto J
al:
	aa = aK
	goto am
an:
	aN = aK
	goto ao
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = C
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = u + 1
	r = B
	s = D
	goto e
o:
	B = 0
	C = y
	D = 1
	goto f
d:
	B = v
	C = w
	D = f
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	v = k
	w = bI
	goto d
L:
	if F == 0 {
		i = c
		o = f
		goto n
	}
	aP = 0
	if base.B2i32(l3 == aP)|base.B2i32(F != 60) == aP {
		goto ap
	}
	if uint32(F) <= 32 {
		goto aq
	}
	v = c + 1
	w = 0
	goto d
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	ab = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 38, 3, aQ, ab, ab, ab, 8731342, h)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	i = c
	o = f
	goto n
aq:
	if l4 == 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if b0 == 0 {
		goto q
	}
	y = 1
	if c <= 0 {
		B = c
		C = y
		D = y
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(b1-G) < uint32(c) {
		goto ar
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c) < uint32(b3-G) {
		goto as
	}
	if uint32(c) < uint32(G^2147483647) {
		goto at
	}
	ad = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if b5 == ad {
		aR = ad
		goto r
	}
	B = ad
	C = y
	D = 1
	goto f
q:
	if F != 32 {
		goto au
	}
	bb = 1
	v = c + bb
	w = bb
	goto d
s:
	if c != 0 {
		goto av
	}
aw:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ca + c
	goto o
at:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = 240
	aT = (c + G) << 1
	if uint32(aT) <= uint32(aS) {
		goto ax
	}
	ae = aT
ay:
	b7 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	af = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, b6, ae)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if af == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = b9
	aV = af
	goto s
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	B = aR
	C = y
	D = 1
	goto f
ar:
	ac = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if b2 == ac {
		aR = ac
		goto r
	}
	B = ac
	C = y
	D = 1
	goto f
as:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = G
	aV = b4
	goto s
ax:
	ae = aS
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto o
av:
	base.MemoryCopy(m, aU+aV, u-c, c)
	goto aw
au:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c <= 0 {
		k = c
		l = j
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(cb-j) < uint32(c) {
		goto aA
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c) < uint32(cd-j) {
		goto aB
	}
	if uint32(j^2147483647) <= uint32(c) {
		goto aC
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = 240
	aZ = (c + j) << 1
	if uint32(aZ) <= uint32(aY) {
		goto aD
	}
	ag = aZ
aE:
	ch = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	ah = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, cg, ag)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ah == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = ck
	a1 = ah
aG:
	if c != 0 {
		goto aH
	}
aI:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = cl + c
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a2
	a3 = a2
aJ:
	k = 0
	l = a3
i:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l == cm {
		goto aK
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(co-l) {
		goto aL
	}
	if l&-2 == 2147483646 {
		goto aM
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = 240
	a7 = l<<1 + 2
	if uint32(a7) <= uint32(a6) {
		goto aN
	}
	ai = a7
aO:
	cs = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	aj = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, cr, ai)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if aj == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = cu
	a9 = aj
aQ:
	cv = 32
	*(*uint8)(unsafe.Add(a, uint32(a8+a9))) = uint8(cv)
	ba = 1
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cw + ba
	v = k
	w = ba
	goto d
aA:
	aW = 0
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cc != 0 {
		k = aW
		l = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	k = aW
	l = j
	goto i
aB:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = j
	a1 = ce
	goto aG
aC:
	aX = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cf != 0 {
		k = aX
		l = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	k = aX
	l = j
	goto i
aD:
	ag = aY
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = cj
	goto aJ
aH:
	base.MemoryCopy(m, a0+a1, u-c, c)
	goto aI
aK:
	a4 = 1
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cn != 0 {
		v = k
		w = a4
		goto d
	}
	bI = a4
	goto p
aL:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = l
	a9 = cp
	goto aQ
aM:
	a5 = 1
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cq == 0 {
		bI = a5
		goto p
	}
	v = k
	w = a5
	goto d
aN:
	ai = a6
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	v = k
	w = 1
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(l5))) = bG
	r = z
	s = bH
	goto e
c:
	bG = q
	bH = f
	goto t
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	q = X
	goto c
M:
	if c <= 0 {
		z = c
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cy-H) < uint32(c) {
		goto aR
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c) < uint32(cA-H) {
		goto aS
	}
	if uint32(H^2147483647) <= uint32(c) {
		goto aT
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = 240
	bf = (c + H) << 1
	if uint32(bf) <= uint32(be) {
		goto aU
	}
	ak = bf
aV:
	cE = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	al = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, cD, ak)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if al == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = cG
	bh = al
aX:
	if c != 0 {
		goto aY
	}
aZ:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cH + c
a0:
	z = 0
j:
	m.StepsLeft = b - 1
	e = Fn6074(m, l0, x+-4)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if e != 32 {
		goto a1
	}
	if l4 != 0 {
		goto a2
	}
a3:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if I == cM {
		goto a4
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(cO-I) {
		goto a5
	}
	if I&-2 == 2147483646 {
		goto a6
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = 240
	bm = I<<1 + 2
	if uint32(bm) <= uint32(bl) {
		goto a7
	}
	am = bm
a8:
	cS = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	an = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, cR, am)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if an == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = an
	bo = cU
ba:
	cV = 32
	*(*uint8)(unsafe.Add(a, uint32(bn+bo))) = uint8(cV)
	bp = 1
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cW + bp
	q = bp
	goto c
aR:
	bc = 0
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cz != 0 {
		z = bc
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	z = bc
	goto j
aS:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = H
	bh = cB
	goto aX
aT:
	bd = 0
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cC != 0 {
		z = bd
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	z = bd
	goto j
aU:
	ak = be
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto a0
aY:
	base.MemoryCopy(m, bg+bh, u-c, c)
	goto aZ
bb:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cX-J) <= 3 {
		goto bc
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 5 <= uint32(cZ-J) {
		goto bd
	}
	if 2147483643 <= J {
		goto be
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = 240
	br = J<<1 + 8
	if uint32(br) <= uint32(bq) {
		goto bf
	}
	aq = br
bg:
	c3 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	ar = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, c2, aq)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if ar == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = c5
	bt = ar
bi:
	g = bs + bt
	if uint32(e) <= 127 {
		goto bj
	}
	K = 0
	if base.B2i32(g == K)|base.B2i32(e < K) != 0 {
		av = K
		goto u
	}
	if 128 <= uint32(e) {
		goto bk
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	av = 1
u:
	V = av
m:
	bu = V
bl:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bu + db
bm:
	q = 0
	goto c
a1:
	if e != 0 {
		goto bb
	}
	if l3 != 0 {
		cJ = *(*int32)(unsafe.Add(a, uint32(l3)+40))
		cK = 0
		*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(cK)
		d = f
		goto b
	}
	d = f
	goto b
a2:
	bi = 1
	cL = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cL != 0 {
		bG = bi
		bH = bi
		goto t
	}
	goto a3
a4:
	bj = 1
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cN != 0 {
		q = bj
		goto c
	}
	X = bj
	goto l
a5:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = cP
	bo = I
	goto ba
a6:
	bk = 1
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cQ == 0 {
		X = bk
		goto l
	}
	q = bk
	goto c
a7:
	am = bl
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	q = 1
	goto c
bc:
	ao = 0
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cY == ao {
		X = ao
		goto l
	}
	q = ao
	goto c
bd:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = J
	bt = c0
	goto bi
be:
	ap = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c1 == ap {
		X = ap
		goto l
	}
	q = ap
	goto c
bf:
	aq = bq
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto bm
bj:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	bu = 1
	goto bl
bk:
	c6 = base.B2i32(uint32(e) < 2048)
	if uint32(e) < 2048 {
		goto bn
	}
	if uint32(e) < 65536 {
		goto bo
	}
	if 1114111 < uint32(e) {
		av = 0
		goto u
	}
	as = 240
	at = 18
	au = 1
	L = 12
v:
	c7 = as | int32(uint32(e)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(c7)
	c8 = int32(uint32(e)>>(uint(L)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(c8)
	if uint32(e) < 2048 {
		goto bp
	}
	c9 = int32(uint32(e)>>(uint(L-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(c9)
	if au == 0 {
		goto bq
	}
	da = int32(uint32(e)>>(uint(L-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(da)
	V = g + 4 - g
	goto m
bn:
	as = 192
	at = 6
	au = K
	L = 0
	goto v
bo:
	as = 224
	at = 12
	au = K
	L = 6
	goto v
bp:
	V = g + 2 - g
	goto m
bq:
	V = g + 3 - g
	goto m
N:
	bv = 0
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dd != 0 {
		n = bv
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	n = bv
	goto h
O:
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = N
	bA = df
	goto T
P:
	bw = 0
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dg != 0 {
		n = bw
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	n = bw
	goto h
Q:
	aw = bx
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto W
U:
	base.MemoryCopy(m, bz+bA, u-c, c)
	goto V
X:
	if l3 != 0 {
		dn = *(*int32)(unsafe.Add(a, uint32(l3)+40))
		do = 0
		*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(do)
		d = f
		goto b
	}
	d = f
	goto b
Y:
	r = n
	s = f
	goto e
Z:
	if O == 0 {
		goto br
	}
	p = *(*int32)(unsafe.Add(a, uint32(A)+44))
	du = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(du-P) < uint32(p) {
		goto bs
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(dw-P) <= uint32(p) {
		goto bt
	}
	aA = P
bu:
	if p != 0 {
		goto bv
	}
	bF = aA
bw:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bF + p
k:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	r = n
	s = f
	goto e
br:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8728629
	bB = 1
	W = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, bB, bB, 3, W, W, W, W, 8461360, x+-48)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	d = f
	goto b
bs:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dv != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	goto k
bt:
	if uint32(P^2147483647) <= uint32(p) {
		goto bx
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = 240
	bD = (P + p) << 1
	if uint32(bD) <= uint32(bC) {
		goto by
	}
	az = bD
bz:
	dz = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	bE = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, dy, az)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if bE == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l1))) = bE
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = dB
	goto bu
bx:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dx != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	goto k
by:
	az = bC
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto k
bv:
	if p != 0 {
		goto bB
	}
bC:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = dD
	goto bw
bB:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, dC+aA, O, p)
	goto bC
aa:
	r = n
	s = f
	goto e
ab:
	m.StepsLeft = b - 1
	dE = Fn6066(m, l0, l1, O, A, l4, l5, aO, l7)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	r = n
	s = dE | f
	goto e
ac:
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dM != 0 {
		d = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	d = o
	goto b
ad:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = Q
	bM = dP
	goto ai
ae:
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dQ != 0 {
		d = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	d = o
	goto b
af:
	aB = bJ
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	d = o
	goto b
aj:
	base.MemoryCopy(m, bL+bM, dN-i, i)
	goto ak
}
func Fn6213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var Y, b7, i, aT, aU, A, aV, I, Z, n, c, aa, aW, b8, b9, ca int32
	var K, cb, cc, ab, aX, p, x, aY, aZ, cd, a0, L, ce, cf, ac, cg int32
	var ch, ci, cj, ck, cl, B, ad, ae, af, cm, cn, co, cp, cq, cr, cs int32
	var ct, a1, cu, cv, cw, cx, cy, cz, y, h, j, a2, a3, cA, cB, a4 int32
	var ag, ah, ai, aj, cC, a5, ak, cD, a6, cE, a7, cF, a8, cG, al, N int32
	var am, O, cH, cI, a9, cJ, an, ao, P, cK, cL, ba, bb, bc, ap, bd int32
	var cM, cN, J, cO, cP, cQ, cR, cS, cT, cU, cV, aq, ar, cW, cX, cY int32
	var as, at, au, cZ, c0, c1, av, be, aw, ax, c2, c3, bf, c4, c5, c6 int32
	var ay, bg, az, aA, c7, c8, bh, c9, da, db, aB, bi, dc, aC, z, aD int32
	var bj, aE, bk, dd, b, aF, r, de, bl, aG, bm, df, bn, aH, bo, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, bp, aI, ds, dt, v int32
	var w, C, du, bq, dv, dw, dx, dy, dz, dA, dB, dC, dD, br, dE, dF int32
	var dG, aJ, bs, dH, dI, dJ, Q, R, S, bt, dK, dL, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, f, bD, bE, s, dM, dN, T, dO, dP, bF, dQ int32
	var dR, aK, bG, dS, bH, dT, bI, bJ, dU, D, E, bK, t, dV, dW, U int32
	var dX, dY, bL, dZ, d0, aL, bM, d1, bN, d2, bO, bP, d3, F, g, bQ int32
	var u, d4, d5, V, d6, d7, bR, d8, d9, aM, bS, ea, bT, eb, bU, k int32
	var ec, ed, o, aN, ee, bV, ef, eg, eh, ei, ej, ek, el, aO, em, en int32
	var eo, ep, bW, aP, bX, eq, er, es, bY, et, bZ, b0, W, aQ, eu, aR int32
	var ev, b1, ew, b2, G, H, b3, ex, ey, X, aS, b4, b5, ez, eA, l int32
	var b6, q, eB, d int32
	Y = 0
	b7 = m.G0
	i = b7 - 32
	m.G0 = i
	aT = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aT - 1
	if aT < 2 {
		d = Y
		goto a
	}
	aU = 12
	A = l4 + aU
	aV = 8
	I = l4 + aV
	Z = i | aV
	n = l0
	c = Y
	aa = Y
h:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch aW - 118 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
		p = n
		x = aW
	}
M:
	aY = x - 133
	if 19 < uint32(aY) {
		goto r
	}
	aZ = int32(1) << (uint(aY) % 32)
	if aZ&21 == 0 {
		goto N
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[71]))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	ad = ck + (p + cl<<8)
	af = p + cj
	B = ad
	ae = af
O:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cm != 120 {
		goto P
	}
	m.StepsLeft = e - 1
	cn = Fn6213(m, ae, l1, l2, l3, l4, l5, l6)
	a = m.M
	e = m.StepsLeft
	if cn == 0 {
		d = c
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	ad = co + (B + cp<<8)
	af = B + 3
	B = ad
	ae = af
	goto O
a:
	m.G0 = i + 32
	m.StepsLeft = e
	return d
Q:
	d = 1
	goto a
L:
	K = n
R:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	ab = cb + (K + cc<<8)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aX == 120 {
		K = ab
		goto R
	}
	p = ab
	x = aX
	goto M
K:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	n = b9 + (n + ca<<8)
	goto h
J:
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	n = n + b8
	goto h
r:
	switch x - 121 {
	case 0, 3:
		goto S
	case 1, 2:
		goto s
	default:
	}
	if x != 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	d = base.B2i32(cq != 0)
	goto a
N:
	if aZ&786432 == 0 {
		goto r
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	a0 = cd - 133
	if base.B2i32(4 < uint32(a0))|base.B2i32(int32(1)<<(uint(a0)%32)&21 == 0) != 0 {
		d = c
		goto a
	}
	L = p + 1
T:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	ac = ce + (L + cf<<8)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cg == 120 {
		L = ac
		goto T
	}
	m.StepsLeft = e - 1
	ch = Fn6213(m, ac+3, l1, l2, l3, l4, l5, l6)
	a = m.M
	e = m.StepsLeft
	if ch == 0 {
		d = c
		goto a
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[71]))))
	n = p + ci
	goto h
P:
	n = ae
	aa = 1
	goto h
s:
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = e - 1
	y = Fn6212(m, p, l1, l2, cz, i)
	a = m.M
	e = m.StepsLeft
	if y == 0 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h == 29 {
		aC = I
		z = Z
		aD = i
		bj = i | aU
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 29 {
		aC = Z
		z = I
		aD = l4
		bj = A
		goto t
	}
	a2 = 110
	a3 = base.B2i32(h == a2)
	if a3|base.B2i32(j == a2) != 0 {
		goto u
	}
	if l1 != 0 {
		goto v
	}
	if h == 111 {
		goto u
	}
	if j != 111 {
		goto v
	}
u:
	if a3|base.B2i32(l1 == 0)&base.B2i32(h == 111) != 0 {
		goto U
	}
	cB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if l4 == i {
		goto V
	}
	a4 = l5
W:
	ag = I
	ah = h
	ai = y - cB
	aj = a4
X:
	switch ah - 6 {
	case 0:
		goto Y
	case 1:
		a6 = c
		goto w
	case 2:
		goto Z
	case 3:
		a7 = c
		goto x
	case 4:
		goto aa
	case 5:
		a8 = c
		goto y
	default:
	}
	switch ah - 110 {
	case 0, 1:
		goto ab
	case 2:
		goto ac
	default:
		d = c
		goto a
	}
S:
	cr = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if cr == 0 {
		d = c
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	a1 = p - (cs | ct<<8)
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	switch cu - 127 {
	case 0, 1, 6:
		goto ad
	case 2, 3:
		goto ae
	case 4, 5:
		d = c
		goto a
	case 7:
		goto af
	default:
	case 10, 11, 15, 16:
		goto ag
	}
z:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[71]))))
	n = p + cy
	goto h
ag:
	cx = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	if cx != 0 {
		d = c
		goto a
	}
	goto z
ae:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+3)))
	d = base.B2i32(aa == 0) & base.B2i32(cw != 126)
	goto a
ad:
	d = base.B2i32(aa == 0)
	goto a
af:
	cv = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(cv-29) < 2 {
		goto z
	}
	d = c
	goto a
f:
	eB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if eB != 0 {
		n = y
		c = q
		goto h
	}
	goto Q
t:
	if i == aD {
		goto ah
	}
	aE = l5
ai:
	bk = z + 4
	dd = *(*int32)(unsafe.Add(a, uint32(aC)))
	b = dd
	aF = aC
aj:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	r = *(*int32)(unsafe.Add(a, uint32(aD)))
	switch r - 6 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	case 5:
		goto ap
	case 6, 7, 8, 16, 20, 21, 22, 24:
		d = c
		goto a
	case 9, 10:
		goto aq
	case 11, 15:
		goto ar
	case 12:
		goto as
	case 13:
		goto at
	case 14:
		goto au
	case 17, 19:
		goto av
	case 18:
		goto b
	case 23:
		goto aw
	case 25:
		goto ax
	default:
	}
	switch r - 110 {
	case 0:
		goto ay
	case 1:
		goto az
	case 2:
		goto aA
	default:
		d = c
		goto a
	}
v:
	if uint32(h-15) <= 1 {
		goto aB
	}
	bi = 6
	if base.B2i32(16 < uint32(h-bi))|base.B2i32(20 < uint32(j-bi)) != 0 {
		d = c
		goto a
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(h*21+j)+uint32(_consts[73]))))
	if dc == 0 {
		d = c
		goto a
	}
	q = c
	goto f
U:
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	ag = Z
	ah = j
	ai = l5 - cA
	aj = y
	goto X
V:
	a4 = y
	goto W
A:
	q = bb
	goto f
m:
	ao = 0
	P = ao
aC:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(P+an))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(P+ai))))
	if cK&cL != 0 {
		d = ao
		goto a
	}
	ba = P + 1
	if ba != 32 {
		P = ba
		goto aC
	}
	bb = ao
	goto A
ab:
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	an = aj - cJ
	goto m
n:
	if al == 0 {
		an = N
		goto m
	}
	am = 0
	O = am
aD:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(O+ai))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(O+N))))
	if cH&(cI^-1) != 0 {
		d = am
		goto a
	}
	a9 = O + 1
	if a9 != 32 {
		O = a9
		goto aD
	}
	bb = am
	goto A
y:
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	al = a8
	N = cG + 160
	goto n
aa:
	a8 = 1
	goto y
x:
	cF = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	al = a7
	N = cF
	goto n
Z:
	a7 = 1
	goto x
w:
	cE = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	al = a6
	N = cE - -64
	goto n
Y:
	a6 = 1
	goto w
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	a5 = aj - cC
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+2)))
	if ak&4 != 0 {
		d = c
		goto a
	}
	if ak&2 != 0 {
		an = a5 + 3
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cD != 0 {
		n = y
		goto h
	}
	d = (ak ^ -1) & 1
	goto a
aB:
	if j == 24 {
		q = c
		goto f
	}
	if 1 < uint32(j-15) {
		d = c
		goto a
	}
	bc = 16
	ap = base.B2i32(j == bc)
	bd = base.B2i32(h == bc)
	cM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(I)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(cM+cN*14)+uint32(_consts[74]))))
	switch J - 1 {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
		goto aH
	case 4:
		goto aI
	case 5, 6, 7:
		goto aJ
	case 8, 9, 10:
		goto aK
	case 11, 12, 13:
		goto aL
	case 14, 15, 16:
	default:
		d = c
		goto a
	}
	if h != 16 {
		d = c
		goto a
	}
	bg = 0
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	aA = J<<2 + 10591698
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aA-60))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(az+c7*30)+uint32(_consts[75]))))
	if c8 == bg {
		aB = bg
		goto B
	}
	bh = 0
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aA-59))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9*30+az)+uint32(_consts[75]))))
	if da == bh {
		aB = bh
		goto B
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aA-57))))
	aB = base.B2i32(az != db) | base.B2i32(j != 16)
B:
	if aB != ap {
		d = c
		goto a
	}
	q = c
	goto f
aL:
	if j != 16 {
		d = c
		goto a
	}
	be = 0
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = J<<2 + 10591698
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax-48))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+c2*30)+uint32(_consts[75]))))
	if c3 == be {
		ay = be
		goto C
	}
	bf = 0
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax-47))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4*30+aw)+uint32(_consts[75]))))
	if c5 == bf {
		ay = bf
		goto C
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ax-45))))
	ay = base.B2i32(aw != c6) | base.B2i32(h != 16)
C:
	if ay != bd {
		d = c
		goto a
	}
	q = c
	goto f
aK:
	if h != 16 {
		d = c
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	au = J<<2 + 10591698
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(au-36))))
	if at == cZ {
		av = 0
		goto D
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(au-35))))
	if at == c0 {
		av = 0
		goto D
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(au-34))))
	av = base.B2i32(at != c1) | base.B2i32(j != 16)
D:
	if av != ap {
		d = c
		goto a
	}
	q = c
	goto f
aJ:
	if j != 16 {
		d = c
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = J<<2 + 10591698
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ar-24))))
	if aq == cW {
		as = 0
		goto E
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ar-23))))
	if aq == cX {
		as = 0
		goto E
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ar-22))))
	as = base.B2i32(aq != cY) | base.B2i32(h != 16)
E:
	if as != bd {
		d = c
		goto a
	}
	q = c
	goto f
aI:
	if h != 16 {
		d = c
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cT+cU*30)+uint32(_consts[75]))))
	if cV != base.B2i32(h == j) {
		d = c
		goto a
	}
	q = c
	goto f
aH:
	if j != 16 {
		d = c
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+cR*30)+uint32(_consts[75]))))
	if cS != base.B2i32(h == j) {
		d = c
		goto a
	}
	q = c
	goto f
aG:
	if h == j {
		d = c
		goto a
	}
	q = c
	goto f
aF:
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	cP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if base.B2i32(h == j)^base.B2i32(cO == cP) == 0 {
		d = c
		goto a
	}
	q = c
	goto f
aE:
	if base.B2i32(ap == 0)|base.B2i32(h != 16) != 0 {
		d = c
		goto a
	}
	q = c
	goto f
ah:
	aE = y
	goto ai
aM:
	q = c
	goto f
b:
	b6 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if b6 != -1 {
		b = b6
		aF = aF + 4
		goto aj
	}
	goto aM
e:
	if l == 0 {
		d = c
		goto a
	}
	goto b
aN:
	b4 = b - 8232
	if int32(1)<<(uint(b4)%32)&131 != 0 {
		goto aO
	}
	b5 = 0
aP:
	if base.B2i32(b == 133)|base.B2i32(b == 160)|b5|(base.B2i32(b == 5760)|base.B2i32(b == 6158)|(base.B2i32(b == 8287)|base.B2i32(b == 12288))) != 0 {
		l = w
		goto e
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[76]))))
	eA = *(*int32)(unsafe.Add(a, uint32(ez<<2)+uint32(_consts[77])))
	l = base.B2i32(r == 15) ^ base.B2i32(eA != 6)
	goto e
aA:
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = aE - dJ + 2
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	S = R & 1
	if 255 < uint32(b) {
		goto o
	}
	bt = R & 2
	if R&4 == 0 {
		goto aQ
	}
	if bt == 0 {
		goto o
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(b)>>3))+1)))
	if int32(uint32(dL)>>(uint(b&7)%32))&1 == 0 {
		goto o
	}
	aS = base.B2i32(S == 0)
F:
	if aS != 0 {
		d = c
		goto a
	}
	goto b
G:
	dH = *(*int32)(unsafe.Add(a, uint32(z)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aE-dH+int32(uint32(b)>>3)))))
	if int32(uint32(dI)>>(uint(b&7)%32))&1 == 0 {
		goto b
	}
	d = c
	goto a
ay:
	if 255 < uint32(b) {
		goto b
	}
	goto G
az:
	if uint32(b) <= 255 {
		goto G
	}
	d = c
	goto a
aq:
	bp = base.I32_div_s(b, int32(128))
	aI = 1
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<(uint(aI)%32))+uint32(_consts[78]))))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<8+10513408+(b-bp<<7)<<(uint(aI)%32)))))
	v = dt * 12
	w = base.B2i32(r == 15)
	C = *(*int32)(unsafe.Add(a, uint32(bj)))
	du = *(*int32)(unsafe.Add(a, uint32(z)))
	switch du - aI {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	case 4:
		goto aV
	case 5:
		goto aW
	case 6, 7:
		goto aX
	case 8:
		goto aY
	case 9:
		goto aZ
	default:
		d = c
		goto a
	}
av:
	if base.B2i32(uint32(b-10) < 4)|base.B2i32(uint32(b-8232) < 2) != 0 {
		d = c
		goto a
	}
	if b != 133 {
		goto b
	}
	d = c
	goto a
au:
	if base.B2i32(uint32(b-10) < 4)|base.B2i32(uint32(b-8232) < 2)|base.B2i32(b == 133) != 0 {
		goto b
	}
	d = c
	goto a
ar:
	if base.B2i32(uint32(b-10) < 4)|base.B2i32(uint32(b-8232) < 2) != 0 {
		d = c
		goto a
	}
	if b != 133 {
		goto b
	}
	d = c
	goto a
as:
	if base.B2i32(b == 9)|base.B2i32(uint32(b+-8192) < 11)|(base.B2i32(b == 32)|base.B2i32(b == 160))|(base.B2i32(b == 5760)|base.B2i32(b == 6158)|(base.B2i32(b == 8239)|base.B2i32(b == 8287)))|base.B2i32(b == 12288) != 0 {
		goto b
	}
	d = c
	goto a
at:
	if base.B2i32(b == 9)|base.B2i32(uint32(b+-8192) < 11)|(base.B2i32(b == 32)|base.B2i32(b == 160))|(base.B2i32(b == 5760)|base.B2i32(b == 6158)|(base.B2i32(b == 8239)|base.B2i32(b == 8287))) != 0 {
		d = c
		goto a
	}
	if b != 12288 {
		goto b
	}
	d = c
	goto a
ao:
	if 255 < uint32(b) {
		d = c
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq+b))))
	if dr&16 != 0 {
		goto b
	}
	d = c
	goto a
ap:
	if 254 < uint32(b) {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do+b))))
	if dp&16 == 0 {
		goto b
	}
	d = c
	goto a
am:
	if 255 < uint32(b) {
		d = c
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm+b))))
	if dn&1 != 0 {
		goto b
	}
	d = c
	goto a
an:
	if 255 < uint32(b) {
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk+b))))
	if dl&1 == 0 {
		goto b
	}
	d = c
	goto a
ak:
	if 255 < uint32(b) {
		d = c
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di+b))))
	if dj&8 != 0 {
		goto b
	}
	d = c
	goto a
al:
	if 255 < uint32(b) {
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg+b))))
	if dh&8 == 0 {
		goto b
	}
	d = c
	goto a
ax:
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	bn = df
	aH = bk
a0:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if b != bn {
		goto a1
	}
	if b != -1 {
		goto b
	}
	d = c
	goto a
aw:
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	bl = de
	aG = bk
a2:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if b == bl {
		d = c
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bm != -1 {
		bl = bm
		aG = aG + 4
		goto a2
	}
	goto b
a1:
	bo = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bo != -1 {
		bn = bo
		aH = aH + 4
		goto a0
	}
	d = c
	goto a
aZ:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[79]))))
	aJ = dG<<2 + 10475984
a3:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(b) < uint32(bs) {
		goto a4
	}
	if b != bs {
		aJ = aJ + 4
		goto a3
	}
	l = w
	goto e
aY:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[76]))))
	dF = *(*int32)(unsafe.Add(a, uint32(dE<<2)+uint32(_consts[77])))
	switch dF - 1 {
	case 0, 2:
		l = w
		goto e
	default:
	}
	l = base.B2i32(r == 15) ^ base.B2i32(b != 95)
	goto e
aX:
	if uint32(b+-8192) < 11 {
		l = w
		goto e
	}
	br = b - 9
	if base.B2i32(23 < uint32(br))|base.B2i32(int32(1)<<(uint(br)%32)&8388639 == 0) != 0 {
		goto aN
	}
	l = w
	goto e
aW:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[76]))))
	dD = *(*int32)(unsafe.Add(a, uint32(dC<<2)+uint32(_consts[77])))
	l = base.B2i32(r == 15) ^ base.B2i32(dD&-3 != 1)
	goto e
aV:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[80]))))
	if C == dz {
		l = w
		goto e
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(v)+uint32(_consts[81]))))
	dB = *(*int32)(unsafe.Add(a, uint32(dA&1023<<2+10476720+int32(uint32(C)>>3)&536870908)))
	l = (int32(uint32(dB)>>(uint(C)%32)) ^ base.B2i32(r == 15) ^ -1) & 1
	goto e
aU:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[80]))))
	l = base.B2i32(r == 15) ^ base.B2i32(C != dy)
	goto e
aT:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[76]))))
	l = base.B2i32(r == 15) ^ base.B2i32(C != dx)
	goto e
aS:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[76]))))
	dw = *(*int32)(unsafe.Add(a, uint32(dv<<2)+uint32(_consts[77])))
	l = base.B2i32(r == 15) ^ base.B2i32(C != dw)
	goto e
aR:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[76]))))
	switch bq - 5 {
	case 0, 4:
		l = w
		goto e
	default:
	}
	l = base.B2i32(r == 15) ^ base.B2i32(bq != 8)
	goto e
a4:
	l = w ^ 1
	goto e
l:
	aS = X
	goto F
o:
	bu = base.B2i32(uint32(b-8298) < 4294967292)
	bv = 10
	bw = 6
	bx = base.I32_div_s(b, int32(128))
	by = 1
	if R&2 != 0 {
		goto a5
	}
	bz = by
a6:
	bA = b - 9
	bB = b - 8232
	bC = base.B2i32(b == 6158)
	f = Q + bz
p:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bD {
	case 0:
		X = S
		goto l
	case 1:
		goto a7
	case 2:
		goto a8
	default:
	}
	k = base.B2i32(bD == 3)
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<(uint(by)%32))+uint32(_consts[78]))))
	ed = int32(*(*uint16)(unsafe.Add(a, uint32((b-bx<<7)<<1+10513408+ec<<8))))
	o = ed * 12
	aN = 0
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch ee {
	case 0:
		goto g
	case 1:
		goto a9
	case 2:
		goto ba
	case 3:
		goto bb
	case 4:
		goto bc
	case 5:
		goto bd
	case 6:
		goto be
	case 7, 8:
		goto bf
	case 9:
		goto bg
	default:
		X = aN
		goto l
	case 11:
		goto bh
	case 12:
		goto bi
	case 13:
		goto bj
	case 14:
		goto bk
	case 15:
		goto bl
	case 16:
		goto bm
	case 17:
		goto bn
	}
aQ:
	if bt == 0 {
		X = S
		goto l
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(b)>>3))+1)))
	aS = int32(uint32(dK)>>(uint(b&7)%32)) & 1
	goto F
a5:
	bz = 33
	goto a6
d:
	f = f + 3
	goto p
c:
	X = base.B2i32(S == 0)
	goto l
g:
	if k == 0 {
		goto d
	}
	goto c
H:
	if int32(1)<<(uint(bB)%32)&131 != 0 {
		goto bo
	}
	b3 = 0
bp:
	if base.B2i32(b == 133)|base.B2i32(b == 160)|b3|(bC|base.B2i32(b == 5760)|(base.B2i32(b == 12288)|base.B2i32(base.B2i32(b != 8287) == 0))) != 0 {
		goto g
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[76]))))
	ey = *(*int32)(unsafe.Add(a, uint32(ex<<2)+uint32(_consts[77])))
	if k^base.B2i32(ey != 6) == 0 {
		goto d
	}
	goto c
bq:
	if int32(1)<<(uint(bA)%32)&8388639 != 0 {
		goto g
	}
	goto H
i:
	if base.B2i32(uint32(b) < uint32(F))|base.B2i32(uint32(H) < uint32(b)) != 0 {
		f = G
		goto p
	}
	goto c
br:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	b2 = 6
	G = g + b2
	H = ew&63 | (u<<30&1073741824 | V<<24 | bU<<18 | bT<<12 | bS<<(uint(b2)%32))
	goto i
a8:
	bK = f + 2
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32(t) < 192 {
		F = t
		g = bK
		goto j
	}
	if t&32 == 0 {
		goto bs
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	U = dW & 63
	if t&16 == 0 {
		goto bt
	}
	if t&8 == 0 {
		goto bu
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	aL = 63
	bM = d0 & aL
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bN = d1 & aL
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	bO = d2 & aL
	if t&4 == 0 {
		goto bv
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	F = d3&63 | (t<<30&1073741824 | U<<24 | bO<<18 | bN<<12 | bM<<6)
	g = f + 7
j:
	bQ = g + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(u) < 192 {
		G = bQ
		H = u
		goto i
	}
	if u&32 == 0 {
		goto bw
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	V = d5 & 63
	if u&16 == 0 {
		goto bx
	}
	if u&8 == 0 {
		goto by
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	aM = 63
	bS = d9 & aM
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	bT = ea & aM
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bU = eb & aM
	if u&4 != 0 {
		goto br
	}
	G = g + 5
	H = u<<24&50331648 | V<<18 | bU<<12 | bT<<6 | bS
	goto i
a7:
	bE = f + 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32(s) < 192 {
		D = s
		E = bE
		goto k
	}
	if s&32 == 0 {
		goto bz
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	T = dN & 63
	if s&16 == 0 {
		goto bA
	}
	if s&8 == 0 {
		goto bB
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	aK = 63
	bG = dR & aK
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bH = dS & aK
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	bI = dT & aK
	if s&4 == 0 {
		goto bC
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	D = dU&63 | (s<<30&1073741824 | T<<24 | bI<<18 | bH<<12 | bG<<6)
	E = f + 7
k:
	if b != D {
		f = E
		goto p
	}
	goto c
bz:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	D = s<<6&1984 | dM&63
	E = f + 3
	goto k
bA:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	D = dO&63 | (s<<12&61440 | T<<6)
	E = f + 4
	goto k
bB:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bF = 63
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	D = dP&bF | (s<<18&1835008 | T<<12 | dQ&bF<<6)
	E = f + 5
	goto k
bC:
	bJ = 6
	D = s<<24&50331648 | T<<18 | bI<<12 | bH<<(uint(bJ)%32) | bG
	E = f + bJ
	goto k
bs:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	F = t<<6&1984 | dV&63
	g = f + 3
	goto j
bt:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	F = dX&63 | (t<<12&61440 | U<<6)
	g = f + 4
	goto j
bu:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bL = 63
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	F = dY&bL | (t<<18&1835008 | U<<12 | dZ&bL<<6)
	g = f + 5
	goto j
bv:
	bP = 6
	F = t<<24&50331648 | U<<18 | bO<<12 | bN<<(uint(bP)%32) | bM
	g = f + bP
	goto j
bw:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	G = g + 2
	H = u<<6&1984 | d4&63
	goto i
bx:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	G = g + 3
	H = d6&63 | (u<<12&61440 | V<<6)
	goto i
by:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	bR = 63
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	G = g + 4
	H = d7&bR | (u<<18&1835008 | V<<12 | d8&bR<<6)
	goto i
bD:
	if k^base.B2i32(bV != 8) != 0 {
		goto c
	}
	goto d
bn:
	if base.B2i32(uint32(b-48) < uint32(bv))|base.B2i32(uint32(b&-33-65) < uint32(bw))|base.B2i32(uint32(b-65296) < uint32(bv))|base.B2i32(uint32(b-65313) < uint32(bw)) != 0 {
		goto g
	}
	if k^base.B2i32(uint32(b-65351) < 4294967290) == 0 {
		goto d
	}
	goto c
bm:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[76]))))
	b1 = *(*int32)(unsafe.Add(a, uint32(ev<<2)+uint32(_consts[77])))
	if base.B2i32(b1 != 4)&(base.B2i32(127 < uint32(b))|base.B2i32(b1 != 5))^k == 0 {
		goto d
	}
	goto c
bl:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[76]))))
	if 253 < uint32((aQ-29)&255) {
		aR = 0
		goto I
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[77])))
	if eu != 0 {
		aR = 1
		goto I
	}
	aR = base.B2i32(aQ == 1) & (bu & base.B2i32(b != 1564))
I:
	if aR != k {
		goto d
	}
	goto c
bk:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[76]))))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ<<2)+uint32(_consts[77])))
	if b0 == 6 {
		W = aN
		goto q
	}
	if b0 == 0 {
		goto bE
	}
	W = 1
q:
	if W != k {
		goto d
	}
	goto c
bj:
	es = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[82]))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	et = *(*int32)(unsafe.Add(a, uint32(es&4095<<2+10477488+int32(uint32(bY)>>3)&28)))
	if (k^int32(uint32(et)>>(uint(bY)%32)))&1 != 0 {
		goto d
	}
	goto c
bi:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))))
	if k^base.B2i32(eq != int32(uint32(er)>>11)) == 0 {
		goto d
	}
	goto c
bh:
	if base.B2i32(159 < uint32(b)) == 0 {
		goto bF
	}
	if k^base.B2i32(b&-2048 == 55296) == 0 {
		goto d
	}
	goto c
bg:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[76]))))
	bX = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[77])))
	if base.B2i32(bX == 1)|base.B2i32(aP == 12)|base.B2i32(bX == 3) != 0 {
		goto g
	}
	if k^base.B2i32(aP != 16) == 0 {
		goto d
	}
	goto c
bf:
	if uint32(b+-8192) < 11 {
		goto g
	}
	if base.B2i32(23 < uint32(bA)) == 0 {
		goto bq
	}
	goto H
be:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[76]))))
	bW = *(*int32)(unsafe.Add(a, uint32(ep<<2)+uint32(_consts[77])))
	if bW == 1 {
		goto g
	}
	if k^base.B2i32(bW != 3) == 0 {
		goto d
	}
	goto c
bd:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[80]))))
	if aO == em {
		goto g
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))))
	eo = *(*int32)(unsafe.Add(a, uint32(en&1023<<2+10476720+int32(uint32(aO)>>3)&28)))
	if (k^int32(uint32(eo)>>(uint(aO)%32)))&1 != 0 {
		goto d
	}
	goto c
bc:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[80]))))
	if k^base.B2i32(ek != el) == 0 {
		goto d
	}
	goto c
bb:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[76]))))
	if k^base.B2i32(ei != ej) == 0 {
		goto d
	}
	goto c
ba:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[76]))))
	eg = *(*int32)(unsafe.Add(a, uint32(ef<<2)+uint32(_consts[77])))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if k^base.B2i32(eg != eh) == 0 {
		goto d
	}
	goto c
a9:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[76]))))
	switch bV - 5 {
	case 0, 4:
		goto g
	default:
		goto bD
	}
bF:
	if base.B2i32(b == 36)|base.B2i32(b == 64) != 0 {
		goto g
	}
	if k^base.B2i32(b != 96) == 0 {
		goto d
	}
	goto c
bE:
	if bC|(base.B2i32(b == 1564)|base.B2i32(bZ != 1)) != 0 {
		W = aN
		goto q
	}
	W = bu
	goto q
bo:
	b3 = base.B2i32(uint32(bB) <= 7)
	goto bp
aO:
	b5 = base.B2i32(uint32(b4) <= 7)
	goto aP
}
func Fn7408(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bP, d, bQ, bR, bS, bT, bU, aU, an, bV, bW, bX, bY, bZ, ao int32
	var ap, b0, aq, b1, ar, b2, as, b3, r, at, N, b4, b5, aV, b6, aW int32
	var b7, b8, b9, O, ca, i, cb, P, cc, cd, Q, ce, R, cf, cg, ch int32
	var ci, cj, aX, au, s, t, aY, B, aZ, a0, j, ck, cl, cm, a1, cn int32
	var av, a2, co, k, c, cp, cq, a3, cr, cs, ct, u, aw, cu, v, cv int32
	var w, cw, x, cx, y, a4, S, T, a5, a6, C, a7, D, a8, a9, p int32
	var cy, cz, f, ba, bb, U, cA, bc, V, cB, cC, bd, cD, be, cE, E int32
	var cF, bf, cG, cH, cI, cJ, l, cK, cL, ax, bg, bh, W, cM, bi, ay int32
	var bj, cN, cO, bk, cP, bl, cQ, az, z, cR, bm, cS, cT, X, g, n int32
	var bn, cU, bo, cV, aA, cW, cX, h, cY, cZ, bp, c0, c1, bq, q, br int32
	var c2, bs, c3, c4, bt, c5, c6, c7, c8, c9, da, db, dc, dd, aB, de int32
	var df, bu, F, dg, dh, di, dj, dk, bv, dl, dm, dn, bw, do, bx, dp int32
	var dq, dr, ds, dt, du, dv, aC, dw, by, dx, bz, G, dy, dz, dA, dB int32
	var dC, dD, dE, aD, dF, bA, dG, bB, H, dH, dI, dJ, Y, bC, Z, bD int32
	var bE, aE, A, dK, dL, dM, dN, dO, dP, dQ, aF, dR, bF, dS, bG, I int32
	var dT, dU, dV, bH, dW, dX, dY, dZ, d0, aG, d1, bI, d2, bJ, J, d3 int32
	var d4, d5, bK, d6, d7, d8, d9, bL, ea, eb, aH, ec, ed, ee, ef, eg int32
	var aI, eh, bM, ei, bN, K, ej, ek, el, e, em, en, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, am, aS, aT, eo, ep, eq, bO, o int32
	_, _, _, _, _, _, _, _, _, _ = bZ, b0, b1, b2, b3, ct, cu, cv, cw, cx
	L = 0
	bP = m.G0
	d = bP - 4192
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = L
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84]))) = L
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85]))) = L
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 4180
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 4184
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 4188
	m.StepsLeft = b - 1
	bR = Fn709(m, bQ, 8508345, d+16)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == -1 {
		o = d
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	if bT == 0 {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = aU - 16
	bV = *(*int32)(unsafe.Add(a, uint32(an)))
	if bV == 0 {
		goto B
	}
	bZ = 12717888
	ao = *(*int32)(unsafe.Add(a, _consts[86]))
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = ap
	b0 = 12717876
	aq = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = ap
	b1 = 12717892
	ar = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = ap
	b2 = 12717896
	as = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = 0
	b3 = 12717884
	r = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = 1
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	if l2 == 1 {
		goto C
	}
	O = 0
	if base.B2i32(N == O)|base.B2i32(at <= O) == O {
		goto D
	}
	aX = O
E:
	au = aX
i:
	s = au
F:
	t = s
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto j
	}
	aY = 3024
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s
	B = *(*int32)(unsafe.Add(a, uint32(t)+92))
	if B == 0 {
		goto j
	}
	aZ = 3024
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = s
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+88))
	if a0 != 0 {
		t = a0
		goto G
	}
j:
	m.StepsLeft = b - 1
	j = Fn5833(m, s)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5814(m, s)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = ao
	*(*int32)(unsafe.Add(a, _consts[87])) = aq
	*(*int32)(unsafe.Add(a, _consts[88])) = ar
	*(*int32)(unsafe.Add(a, _consts[89])) = as
	*(*int32)(unsafe.Add(a, _consts[90])) = r
	if r == 0 {
		goto H
	}
I:
	if j == 0 {
		goto J
	}
	av = 0
	if an == av {
		k = av
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(an)))
	if a2 == 0 {
		k = av
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(a2)))
	k = co
k:
	m.StepsLeft = b - 1
	c = Fn5881(m, j)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if c == 0 {
		goto K
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	ct = 12717888
	u = *(*int32)(unsafe.Add(a, _consts[86]))
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = aw
	cu = 12717876
	v = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = aw
	cv = 12717892
	w = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = aw
	cw = 12717896
	x = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = 0
	cx = 12717884
	y = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = 1
	a4 = cs & 1
	if c == 0 {
		goto d
	}
	S = 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(uint32(a4) >> (uint(S) % 32))
	if T&1|T&2|T&4 != 0 {
		goto d
	}
	if S != 29 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a4
d:
	if c == 0 {
		goto e
	}
	a5 = 3024
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if a6 == 0 {
		goto e
	}
	C = a6
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 3024
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	D = *(*int32)(unsafe.Add(a, uint32(C)+92))
	if D == 0 {
		goto e
	}
	a8 = 3024
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+88))
	if a9 != 0 {
		C = a9
		goto N
	}
e:
	p = d + 32
	m.StepsLeft = b - 1
	Fn7405(m, p, k)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = m.G0
	f = cz - 16
	m.G0 = f
	ba = 0
	if base.B2i32(c == ba)|base.B2i32(k == ba) != 0 {
		aJ = l1
		aK = d
		aL = c
		aM = f
		aN = j
		aO = u
		aP = v
		aQ = w
		aR = x
		am = y
		aS = p
		aT = -1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	if k == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bb == 0 {
		goto m
	}
	U = bb
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if cA == 1 {
		goto P
	}
	bc = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if bc != 0 {
		U = bc
		goto O
	}
m:
	V = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = V
	if V == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = V
	cJ = m.G0
	l = cJ - 16
	m.G0 = l
	m.StepsLeft = b - 1
	cK = Fn5884(m, c)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK < 0 {
		goto S
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ax != 0 {
		goto T
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if d7 != 0 {
		goto U
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if d9 == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bL == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ea = Fn6112(m, bL)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	aH = ea
V:
	m.StepsLeft = b - 1
	Fn5890(m, c)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if aH == 0 {
		goto o
	}
	aa = l1
	ab = d
	ac = aH
	ad = c
	ae = f
	af = j
	ag = u
	ah = v
	ai = w
	aj = x
	ak = y
	al = p
f:
	m.G0 = l + 16
	aJ = aa
	aK = ab
	aL = ad
	aM = ae
	aN = af
	aO = ag
	aP = ah
	aQ = ai
	aR = aj
	am = ak
	aS = al
	aT = ac
l:
	m.G0 = aM + 16
	m.StepsLeft = b - 1
	Fn7406(m, aS)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5809(m, aN)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5815(m, aL)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = aO
	*(*int32)(unsafe.Add(a, _consts[87])) = aP
	*(*int32)(unsafe.Add(a, _consts[88])) = aQ
	*(*int32)(unsafe.Add(a, _consts[89])) = aR
	*(*int32)(unsafe.Add(a, _consts[90])) = am
	if am == 0 {
		goto W
	}
X:
	if aT != 0 {
		goto Y
	}
	bO = 3
Z:
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bO
	o = aK
c:
	m.G0 = o + 4192
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
A:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	o = d
	goto c
B:
	bW = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, d)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	o = d
	goto c
C:
	m.StepsLeft = b - 1
	b4 = Fn10596(m, N)
	a = m.M
	b = m.StepsLeft
	if b4 != at {
		goto aa
	}
	m.StepsLeft = b - 1
	aV = Fn7390(m, N, d+80)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if aV == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	b8 = Fn5813(m, aV)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	s = b8
	goto F
aa:
	*(*int32)(unsafe.Add(a, _consts[86])) = ao
	*(*int32)(unsafe.Add(a, _consts[87])) = aq
	*(*int32)(unsafe.Add(a, _consts[88])) = ar
	*(*int32)(unsafe.Add(a, _consts[89])) = as
	*(*int32)(unsafe.Add(a, _consts[90])) = r
	if r == 0 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8447528, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	o = d
	goto c
ac:
	*(*int32)(unsafe.Add(a, _consts[91])) = 1
	goto ad
ab:
	*(*int32)(unsafe.Add(a, _consts[86])) = ao
	*(*int32)(unsafe.Add(a, _consts[87])) = aq
	*(*int32)(unsafe.Add(a, _consts[88])) = ar
	*(*int32)(unsafe.Add(a, _consts[89])) = as
	*(*int32)(unsafe.Add(a, _consts[90])) = r
	if r == 0 {
		goto ae
	}
af:
	aW = 0
	m.StepsLeft = b - 1
	Fn10345(m, aW, 2, 8565816, aW)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	o = d
	goto c
ae:
	*(*int32)(unsafe.Add(a, _consts[91])) = 1
	goto af
D:
	ca = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	i = m.T0[ca].(func(*base.Module, int32) int32)(m, 140)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if i == 0 {
		goto ag
	}
	base.MemoryFill(m, i+4, int32(0), int32(136))
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	cd = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	Q = m.T0[cd].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if Q == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(Q))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = Q
	m.StepsLeft = b - 1
	ci = Fn5499(m)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = ci
	aX = i
	goto E
ag:
	P = 0
	m.StepsLeft = b - 1
	Fn5484(m, P, P, P, 16, P)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	au = 0
	goto i
ah:
	R = 0
	m.StepsLeft = b - 1
	Fn5484(m, R, R, R, 16, R)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = 0
	cg = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[cg].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	au = 0
	goto i
H:
	*(*int32)(unsafe.Add(a, _consts[91])) = 1
	goto I
J:
	cm = *(*int32)(unsafe.Add(a, _consts[29]))
	if cm == 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	o = d
	goto c
ai:
	a1 = 0
	m.StepsLeft = b - 1
	Fn10345(m, a1, 2, 8611853, a1)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto aj
K:
	m.StepsLeft = b - 1
	Fn5809(m, j)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	a3 = 0
	m.StepsLeft = b - 1
	Fn4470(m, a3, 8403731, a3)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	o = d
	goto c
M:
	if T&8 != 0 {
		goto d
	}
	S = S + 4
	goto L
P:
	V = U
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	m.StepsLeft = b - 1
	Fn5832(m, f+12, c, k)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	bd = Fn5036(m, cC, 8417905)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bd
	m.StepsLeft = b - 1
	be = Fn5036(m, bd, 8756649)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = be
	E = 0
	m.StepsLeft = b - 1
	Fn5823(m, c, 2, 1872, k, E, be, E, E, E, E)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bf != 0 {
		goto ak
	}
al:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aJ = l1
	aK = d
	aL = c
	aM = f
	aN = j
	aO = u
	aP = v
	aQ = w
	aR = x
	am = y
	aS = p
	aT = cI
	goto l
ak:
	cG = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[cG].(func(*base.Module, int32))(m, bf)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto al
S:
	aa = l1
	ab = d
	ac = -1
	ad = c
	ae = f
	af = j
	ag = u
	ah = v
	ai = w
	aj = x
	ak = y
	al = p
	goto f
o:
	en = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aa = l1
	ab = d
	ac = en
	ad = c
	ae = f
	af = j
	ag = u
	ah = v
	ai = w
	aj = x
	ak = y
	al = p
	goto f
b:
	m.StepsLeft = b - 1
	Fn5890(m, c)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	aa = l1
	ab = d
	ac = e
	ad = c
	ae = f
	af = j
	ag = u
	ah = v
	ai = w
	aj = x
	ak = y
	al = p
	goto f
n:
	m.StepsLeft = b - 1
	ed = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ef = Fn5036(m, ed, 8540914)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aI = Fn5036(m, ef, 8756649)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bM = -1
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ei - 1 {
	case 0:
		goto am
	case 1:
		bN = 1818
		goto p
	default:
	}
an:
	if aI == 0 {
		e = bM
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[ek].(func(*base.Module, int32))(m, aI)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	e = bM
	goto b
T:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if bg != 0 {
		X = bg
		goto q
	}
	if ax == 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if bh == 0 {
		goto r
	}
	W = bh
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if cM == 1 {
		goto ap
	}
	bi = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if bi != 0 {
		W = bi
		goto ao
	}
r:
	ay = 0
aq:
	if ay != 0 {
		X = ay
		goto q
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bj
	m.StepsLeft = b - 1
	Fn5832(m, l+12, c, bj)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	bk = Fn5036(m, cO, 8417905)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bk
	m.StepsLeft = b - 1
	bl = Fn5036(m, bk, 8756649)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bl
	az = 1
	z = 0
	m.StepsLeft = b - 1
	Fn5823(m, c, 2, az, z, z, bl, z, z, z, z)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bm == 0 {
		e = az
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[cS].(func(*base.Module, int32))(m, bm)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	e = az
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = -1
	g = X
	n = L
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if bn != -1 {
		goto ar
	}
as:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch bo - 1 {
	case 0:
		goto at
	default:
		Z = n
	case 2, 3:
		goto au
	case 4, 5:
		goto av
	}
g:
	bD = Z
	bE = 0
aw:
	aE = bE
	A = g
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == 0 {
		goto ax
	}
	bK = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if bK != 0 {
		g = bK
		n = bD
		goto s
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	aE = 0
	A = d6
	goto t
ap:
	ay = W
	goto aq
h:
	bC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bC != 0 {
		g = bC
		n = Y
		goto s
	}
	Z = Y
	goto g
ay:
	bD = n
	bE = 1
	goto aw
ar:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if bn <= cU {
		goto ay
	}
	goto as
av:
	m.StepsLeft = b - 1
	dB = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dD = Fn5036(m, dB, 8684094)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aD = Fn5036(m, dD, 8756649)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bA = -1
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	switch dG - 1 {
	case 0:
		goto az
	case 1:
		bB = 1818
		goto u
	default:
	}
aA:
	if aD == 0 {
		e = bA
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[dI].(func(*base.Module, int32))(m, aD)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	e = bA
	goto b
au:
	if n == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if bx&32 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = bx & -33
v:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+40))
	m.StepsLeft = b - 1
	dq = Fn5888(m, c, bo, dp, -1, 1)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if 0 <= dq {
		Y = n
		goto h
	}
	m.StepsLeft = b - 1
	ds = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	du = Fn5036(m, ds, 8697718)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aC = Fn5036(m, du, 8756649)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	by = -1
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	switch dx - 1 {
	case 0:
		goto aB
	case 1:
		bz = 1818
		goto w
	default:
	}
aC:
	if aC == 0 {
		e = by
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[dz].(func(*base.Module, int32))(m, aC)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	e = by
	goto b
at:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cV + 1
	aA = -1
	m.StepsLeft = b - 1
	cW = Fn5885(m, c)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == -1 {
		e = aA
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(g)+56)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cZ
	bp = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if bp != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = c1 | 32
	bq = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if bq != 0 {
		goto aF
	}
aG:
	m.StepsLeft = b - 1
	dl = Fn5887(m, c)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	switch dl + 1 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
		Z = h
		goto g
	}
aD:
	c0 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c0
	goto aE
aF:
	q = bq
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if br != 0 {
		goto aK
	}
	bs = 0
aL:
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	bt = Fn5407(m, c3, c4, 1)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	c8 = Fn5886(m, c, q, c6, c7, bs, bt)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == -1 {
		goto aM
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if bv != 0 {
		q = bv
		goto aJ
	}
	goto aG
aK:
	c2 = *(*int32)(unsafe.Add(a, uint32(br)+8))
	bs = c2
	goto aL
aM:
	m.StepsLeft = b - 1
	da = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dc = Fn5036(m, da, 8700822)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aB = Fn5036(m, dc, 8756649)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	switch df - 1 {
	case 0:
		goto aN
	case 1:
		bu = 1818
		goto x
	default:
	}
aO:
	if aB != 0 {
		goto aP
	}
aQ:
	dj = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[dj].(func(*base.Module, int32))(m, bt)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	e = aA
	goto b
x:
	F = 0
	m.StepsLeft = b - 1
	Fn5823(m, c, 2, bu, F, F, aB, 8514646, F, F, F)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto aO
aN:
	bu = 3069
	goto x
aP:
	dh = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[dh].(func(*base.Module, int32))(m, aB)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto aQ
aI:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if bw == -1 {
		Y = h
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if bw <= do {
		Z = h
		goto g
	}
	Y = h
	goto h
aH:
	m.StepsLeft = b - 1
	Fn5820(m, c, 8514646, 8700153)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	e = aA
	goto b
w:
	G = 0
	m.StepsLeft = b - 1
	Fn5823(m, c, 2, bz, G, G, aC, 8514663, G, G, G)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto aC
aB:
	bz = 3069
	goto w
u:
	H = 0
	m.StepsLeft = b - 1
	Fn5823(m, c, 2, bB, H, H, aD, 8514663, H, H, H)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto aA
az:
	bB = 3069
	goto u
ax:
	dK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if dK == 1 {
		goto aR
	}
aS:
	aE = 1
	goto t
aR:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if dM != A {
		goto aT
	}
	m.StepsLeft = b - 1
	bH = Fn5889(m, c)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if bH < 0 {
		goto aU
	}
	if X == A {
		aH = bH
		goto V
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	dN = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dP = Fn5036(m, dN, 8520460)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aF = Fn5036(m, dP, 8756649)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bF = -1
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	switch dS - 1 {
	case 0:
		goto aV
	case 1:
		bG = 1818
		goto y
	default:
	}
aW:
	if aF == 0 {
		e = bF
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[dU].(func(*base.Module, int32))(m, aF)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	e = bF
	goto b
y:
	I = 0
	m.StepsLeft = b - 1
	Fn5823(m, c, 2, bG, I, I, aF, 8514663, I, I, I)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto aW
aV:
	bG = 3069
	goto y
aU:
	m.StepsLeft = b - 1
	dX = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dZ = Fn5036(m, dX, 8700080)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn5036(m, dZ, 8756649)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bI = -1
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	switch d2 - 1 {
	case 0:
		goto aX
	case 1:
		bJ = 1818
		goto z
	default:
	}
aY:
	if aG == 0 {
		e = bI
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[d4].(func(*base.Module, int32))(m, aG)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	e = bI
	goto b
z:
	J = 0
	m.StepsLeft = b - 1
	Fn5823(m, c, 2, bJ, J, J, aG, 8514663, J, J, J)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto aY
aX:
	bJ = 3069
	goto z
U:
	m.StepsLeft = b - 1
	Fn5890(m, c)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto o
p:
	K = 0
	m.StepsLeft = b - 1
	Fn5823(m, c, 2, bN, K, K, aI, 8409820, K, K, K)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto an
am:
	bN = 3069
	goto p
W:
	*(*int32)(unsafe.Add(a, _consts[91])) = 1
	goto X
Y:
	bO = 2
	goto Z
}
func Fn8234(m *base.Module, l0 int32) {
	n := m.StepsLeft
	a := m.M
	var aw, e, F, o, G, H, I, J, K, L, N, O, P, Q, c, b int32
	var R, f, d, S, g, T, h, U, V, W, X int32
	var ax, ay, az, aA, aB, aC, aD, aE, Y, af, Z, ag, aa, ah, ab, ai int64
	var ac, aj, ad, ak, ae, al, am, aF, an, p, q, r, s, t, u, v int64
	var w, x, y, z, A, B, C, D, E, i, j, k, aG, aH, aI, aJ int64
	var aK, aL, aM, l, aN, ao, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, ap, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, aq, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, ar, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, as, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, at, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, au, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, av, cD, cE int64
	var cF, cG, cH, cI, cJ, cK int64
	aw = m.G0
	e = aw - 128
	m.G0 = e
	F = 0
	for {
		n--
		if n < 0 {
			n = base.StepsOut(m, n)
		}
		if F != 64 {
			o = l0 + F
			ax = int64(*(*uint8)(unsafe.Add(a, uint32(o+105))))
			ay = int64(*(*uint8)(unsafe.Add(a, uint32(o+104))))
			az = int64(*(*uint8)(unsafe.Add(a, uint32(o+106))))
			aA = int64(*(*uint8)(unsafe.Add(a, uint32(o+107))))
			aB = int64(*(*uint8)(unsafe.Add(a, uint32(o+108))))
			aC = int64(*(*uint8)(unsafe.Add(a, uint32(o+109))))
			aD = int64(*(*uint8)(unsafe.Add(a, uint32(o+110))))
			aE = int64(*(*uint8)(unsafe.Add(a, uint32(o+111))))
			*(*int64)(unsafe.Add(a, uint32(e - -64 + F))) = ax<<48 | ay<<56 | az<<40 | aA<<32 | aB<<24 | aC<<16 | aD<<8 ^ aE
			F = F + 8
			continue
		}
		break
		break
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int64)(unsafe.Add(a, uint32(e)+120))
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	ag = *(*int64)(unsafe.Add(a, uint32(e)+112))
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	ah = *(*int64)(unsafe.Add(a, uint32(e)+104))
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ai = *(*int64)(unsafe.Add(a, uint32(e)+96))
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aj = *(*int64)(unsafe.Add(a, uint32(e)+88))
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int64)(unsafe.Add(a, uint32(e)+80))
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	al = *(*int64)(unsafe.Add(a, uint32(e)+64))
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(e)+72))
	an = am ^ aF
	G = 8
	p = Y ^ af
	q = Z ^ ag
	r = aa ^ ah
	s = ab ^ ai
	t = ac ^ aj
	u = ad ^ ak
	v = ae ^ al
	w = an
	x = am
	y = ae
	z = ad
	A = ac
	B = ab
	C = aa
	D = Z
	E = Y
	for {
		n--
		if n < 0 {
			n = base.StepsOut(m, n)
		}
		if G != 88 {
			H = base.I32_wrap_i64(A)
			I = base.I32_wrap_i64(z)
			J = base.I32_wrap_i64(x)
			K = base.I32_wrap_i64(y)
			i = 48
			j = 40
			k = 32
			L = base.I32_wrap_i64(t)
			N = base.I32_wrap_i64(u)
			O = base.I32_wrap_i64(w)
			P = base.I32_wrap_i64(v)
			Q = base.I32_wrap_i64(B)
			c = 255
			b = 3
			aG = *(*int64)(unsafe.Add(a, uint32(Q&c<<(uint(b)%32))+uint32(_consts[92])))
			R = base.I32_wrap_i64(C)
			f = 5
			d = 2040
			aH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(f)%32))&d)+uint32(_consts[93])))
			S = base.I32_wrap_i64(D)
			g = 13
			aI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(g)%32))&d)+uint32(_consts[94])))
			T = base.I32_wrap_i64(E)
			h = 21
			aJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(h)%32))&d)+uint32(_consts[95])))
			aK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			aL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[97])))
			aM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[98])))
			l = 56
			aN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[99])))
			ao = aG ^ (aH ^ (aI ^ (aJ ^ (aK ^ (aL ^ (aM ^ aN))))))
			U = base.I32_wrap_i64(s)
			aO = *(*int64)(unsafe.Add(a, uint32(U&c<<(uint(b)%32))+uint32(_consts[92])))
			V = base.I32_wrap_i64(r)
			aP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(f)%32))&d)+uint32(_consts[93])))
			W = base.I32_wrap_i64(q)
			aQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(g)%32))&d)+uint32(_consts[94])))
			X = base.I32_wrap_i64(p)
			aR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(h)%32))&d)+uint32(_consts[95])))
			aS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			aT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[97])))
			aU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[99])))
			aV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[98])))
			aW = *(*int64)(unsafe.Add(a, uint32(H&c<<(uint(b)%32))+uint32(_consts[92])))
			aX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(f)%32))&d)+uint32(_consts[93])))
			aY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(g)%32))&d)+uint32(_consts[94])))
			aZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(h)%32))&d)+uint32(_consts[95])))
			a0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			a1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[97])))
			a2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[98])))
			a3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[99])))
			ap = aW ^ (aX ^ (aY ^ (aZ ^ (a0 ^ (a1 ^ (a2 ^ a3))))))
			a4 = *(*int64)(unsafe.Add(a, uint32(L&c<<(uint(b)%32))+uint32(_consts[92])))
			a5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(f)%32))&d)+uint32(_consts[93])))
			a6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(g)%32))&d)+uint32(_consts[94])))
			a7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(h)%32))&d)+uint32(_consts[95])))
			a8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			a9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[97])))
			ba = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[99])))
			bb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[98])))
			bc = *(*int64)(unsafe.Add(a, uint32(I&c<<(uint(b)%32))+uint32(_consts[92])))
			bd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(f)%32))&d)+uint32(_consts[93])))
			be = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(g)%32))&d)+uint32(_consts[94])))
			bf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(h)%32))&d)+uint32(_consts[95])))
			bg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			bh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[97])))
			bi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[98])))
			bj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[99])))
			aq = bc ^ (bd ^ (be ^ (bf ^ (bg ^ (bh ^ (bi ^ bj))))))
			bk = *(*int64)(unsafe.Add(a, uint32(N&c<<(uint(b)%32))+uint32(_consts[92])))
			bl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(f)%32))&d)+uint32(_consts[93])))
			bm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(g)%32))&d)+uint32(_consts[94])))
			bn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(h)%32))&d)+uint32(_consts[95])))
			bo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			bp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[97])))
			bq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[99])))
			br = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[98])))
			bs = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[100])))
			bt = *(*int64)(unsafe.Add(a, uint32(J&c<<(uint(b)%32))+uint32(_consts[92])))
			bu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(f)%32))&d)+uint32(_consts[93])))
			bv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(g)%32))&d)+uint32(_consts[94])))
			bw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(h)%32))&d)+uint32(_consts[95])))
			bx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			by = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[97])))
			bz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[98])))
			bA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[99])))
			ar = bs ^ (bt ^ (bu ^ (bv ^ (bw ^ (bx ^ (by ^ (bz ^ bA)))))))
			bB = *(*int64)(unsafe.Add(a, uint32(O&c<<(uint(b)%32))+uint32(_consts[92])))
			bC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(f)%32))&d)+uint32(_consts[93])))
			bD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(g)%32))&d)+uint32(_consts[94])))
			bE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(h)%32))&d)+uint32(_consts[95])))
			bF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			bG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[97])))
			bH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[99])))
			bI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[98])))
			bJ = *(*int64)(unsafe.Add(a, uint32(R&c<<(uint(b)%32))+uint32(_consts[92])))
			bK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(f)%32))&d)+uint32(_consts[93])))
			bL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(g)%32))&d)+uint32(_consts[94])))
			bM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(h)%32))&d)+uint32(_consts[95])))
			bN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			bO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[97])))
			bP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[98])))
			bQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[99])))
			as = bJ ^ (bK ^ (bL ^ (bM ^ (bN ^ (bO ^ (bP ^ bQ))))))
			bR = *(*int64)(unsafe.Add(a, uint32(V&c<<(uint(b)%32))+uint32(_consts[92])))
			bS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(f)%32))&d)+uint32(_consts[93])))
			bT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(g)%32))&d)+uint32(_consts[94])))
			bU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(h)%32))&d)+uint32(_consts[95])))
			bV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			bW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[97])))
			bX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[99])))
			bY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[98])))
			bZ = *(*int64)(unsafe.Add(a, uint32(S&c<<(uint(b)%32))+uint32(_consts[92])))
			b0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(f)%32))&d)+uint32(_consts[93])))
			b1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(g)%32))&d)+uint32(_consts[94])))
			b2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(h)%32))&d)+uint32(_consts[95])))
			b3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			b4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[97])))
			b5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[98])))
			b6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[99])))
			at = bZ ^ (b0 ^ (b1 ^ (b2 ^ (b3 ^ (b4 ^ (b5 ^ b6))))))
			b7 = *(*int64)(unsafe.Add(a, uint32(W&c<<(uint(b)%32))+uint32(_consts[92])))
			b8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(f)%32))&d)+uint32(_consts[93])))
			b9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(g)%32))&d)+uint32(_consts[94])))
			ca = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(h)%32))&d)+uint32(_consts[95])))
			cb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			cc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[97])))
			cd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[99])))
			ce = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[98])))
			cf = *(*int64)(unsafe.Add(a, uint32(T&c<<(uint(b)%32))+uint32(_consts[92])))
			cg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(f)%32))&d)+uint32(_consts[93])))
			ch = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(g)%32))&d)+uint32(_consts[94])))
			ci = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(h)%32))&d)+uint32(_consts[95])))
			cj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			ck = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[97])))
			cl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[98])))
			cm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[99])))
			au = cf ^ (cg ^ (ch ^ (ci ^ (cj ^ (ck ^ (cl ^ cm))))))
			cn = *(*int64)(unsafe.Add(a, uint32(X&c<<(uint(b)%32))+uint32(_consts[92])))
			co = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(f)%32))&d)+uint32(_consts[93])))
			cp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(g)%32))&d)+uint32(_consts[94])))
			cq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(h)%32))&d)+uint32(_consts[95])))
			cr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			cs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[97])))
			ct = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[99])))
			cu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[98])))
			cv = *(*int64)(unsafe.Add(a, uint32(K&c<<(uint(b)%32))+uint32(_consts[92])))
			cw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(f)%32))&d)+uint32(_consts[93])))
			cx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(g)%32))&d)+uint32(_consts[94])))
			cy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(h)%32))&d)+uint32(_consts[95])))
			cz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			cA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[97])))
			cB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[98])))
			cC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[99])))
			av = cv ^ (cw ^ (cx ^ (cy ^ (cz ^ (cA ^ (cB ^ cC))))))
			cD = *(*int64)(unsafe.Add(a, uint32(P&c<<(uint(b)%32))+uint32(_consts[92])))
			cE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(f)%32))&d)+uint32(_consts[93])))
			cF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(g)%32))&d)+uint32(_consts[94])))
			cG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(h)%32))&d)+uint32(_consts[95])))
			cH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			cI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[97])))
			cJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[99])))
			cK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[98])))
			G = G + 8
			p = av ^ (cD ^ (cE ^ (cF ^ (cG ^ (cH ^ (cI ^ (cJ ^ cK)))))))
			q = au ^ (cn ^ (co ^ (cp ^ (cq ^ (cr ^ (cs ^ (ct ^ cu)))))))
			r = at ^ (b7 ^ (b8 ^ (b9 ^ (ca ^ (cb ^ (cc ^ (cd ^ ce)))))))
			s = as ^ (bR ^ (bS ^ (bT ^ (bU ^ (bV ^ (bW ^ (bX ^ bY)))))))
			t = ao ^ (aO ^ (aP ^ (aQ ^ (aR ^ (aS ^ (aT ^ (aU ^ aV)))))))
			u = ap ^ (a4 ^ (a5 ^ (a6 ^ (a7 ^ (a8 ^ (a9 ^ (ba ^ bb)))))))
			v = ar ^ (bB ^ (bC ^ (bD ^ (bE ^ (bF ^ (bG ^ (bH ^ bI)))))))
			w = aq ^ (bk ^ (bl ^ (bm ^ (bn ^ (bo ^ (bp ^ (bq ^ br)))))))
			x = aq
			y = ar
			z = ap
			A = ao
			B = as
			C = at
			D = au
			E = av
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w ^ an
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = p ^ af ^ Y
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = q ^ ag ^ Z
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = r ^ ah ^ aa
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s ^ ai ^ ab
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = t ^ aj ^ ac
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u ^ ak ^ ad
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v ^ al ^ ae
	base.MemoryFill(m, e, int32(0), int32(64))
	m.G0 = e + 128
	m.StepsLeft = n
	return
}
func Fn8786(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c3, g, c4, D, bi, bj, c5, f, bk, bl, c6, bm, E, c7, bn, bo int32
	var c8, bp, bq, br, bs, c9, bt, c, bu, bv, bw, F, G, H, I, da int32
	var db, bx, by, J, dc, dd, bz, de, df, bA, dg, dh, bB, di, dj, dk int32
	var bC, i, dl, bD, dm, dn, bE, j, do, dp, dq, dr, bF, ds, bG, dt int32
	var du, bH, dv, bI, dw, dx, bJ, dy, bK, dz, dA, dB, dC, bL, dD, dE int32
	var bM, dF, bN, dG, bO, dH, dI, dJ, K, L, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, N, bP, bQ, O, P, Q, R, dY int32
	var dZ, bR, bS, S, d0, T, bT, bU, U, V, W, X, d1, d2, bV, bW int32
	var Y, bX, bY, k, l, d3, bZ, d4, d5, b0, n, o, d6, b1, d7, d8 int32
	var Z, b2, b3, aa, ab, ac, ad, d9, ea, b4, b5, ae, eb, af, b6, b7 int32
	var ag, ah, ai, aj, ec, ed, b8, b9, ak, ee, ca, p, ef, cb, eg, eh int32
	var cc, q, ei, ej, cd, r, s, ek, ce, el, em, en, al, cf, cg, am int32
	var an, ao, ap, eo, ep, ch, ci, aq, eq, ar, cj, ck, as, at, au, av int32
	var er, es, cl, cm, aw, et, cn, eu, ax, t, u, ev, co, ew, ex, cp int32
	var ey, ay, v, w, ez, cq, eA, eB, az, cr, cs, aA, aB, aC, aD, eC int32
	var eD, ct, cu, aE, eE, aF, cv, cw, aG, aH, aI, aJ, eF, eG, cx, cy int32
	var aK, eH, eI, cz, eJ, aL, x, y, eK, cA, eL, eM, aM, cB, cC, aN int32
	var aO, aP, aQ, eN, eO, cD, cE, aR, eP, aS, cF, cG, aT, aU, aV, aW int32
	var eQ, eR, cH, cI, aX, eS, cJ, eT, aY, z, A, eU, cK, eV, eW, d int32
	var eX, eY, eZ, e0, cL, e1, e2, e3, aZ, cM, cN, a0, a1, a2, a3, e4 int32
	var e5, cO, cP, a4, e6, a5, cQ, cR, a6, a7, a8, a9, e7, e8, cS, cT int32
	var ba, e9, cU, fa, fb, fc, bb, bc, fd, fe, ff, B, fg, fh, C, fi int32
	var fj, h, fk, fl, fm, fn, fo, fp, cV, cW, cX, cY, bd, be, bf, bg int32
	var fq, fr, cZ, c0, bh, fs, e, ft, fu, fv, fw, c1, fx, fy, c2, fz int32
	c3 = m.G0
	g = c3 - 16
	m.G0 = g
	c4 = *(*int32)(unsafe.Add(a, _consts[101]))
	D = -52
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = D + 4
	if bi == 0 {
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[102])))
	c5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if c5 != c4 {
		D = bi
		goto B
	}
	f = bj
D:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(bk) {
		goto E
	}
	if bk == 0 {
		goto c
	}
	E = l0 + 48
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if c7 == 6 {
		goto F
	}
	bn = 1
	m.StepsLeft = b - 1
	bo = Fn689(m, E, bn)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if bo != 0 {
		c = bo
		goto e
	}
	bp = 9
	bq = E
	br = bn
	bs = 4
G:
	m.StepsLeft = b - 1
	Fn672(m, bp, br, 0, bs, bq)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
C:
	f = 0
	goto D
f:
	if N == 17 {
		goto H
	}
	T = N
I:
	if T != 10 {
		Z = T
		goto g
	}
	bT = c + 16
	bU = 8404253
	if bT == bU {
		goto J
	}
	U = bT
	V = bU
	W = 10
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		goto L
	}
	X = 1
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[53]))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[53]))))
	if bV == bW {
		U = U + X
		V = V + X
		W = W - X
		goto K
	}
	Y = bV - bW
h:
	if Y != 0 {
		goto M
	}
	bX = *(*int32)(unsafe.Add(a, _consts[103]))
	if bX == 0 {
		goto N
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	m.StepsLeft = b - 1
	k = Fn10596(m, bY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l = Fn4978(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	bZ = l + 16
	if k != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(k+bZ))) = uint8(d4)
	goto b
Q:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = dX
	goto f
c:
	m.StepsLeft = b - 1
	dc = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = dc
	bz = *(*int32)(unsafe.Add(a, _consts[104]))
	if bz != 0 {
		goto R
	}
S:
	bA = *(*int32)(unsafe.Add(a, _consts[103]))
	if bA != 0 {
		goto T
	}
U:
	bB = *(*int32)(unsafe.Add(a, _consts[105]))
	if bB != 0 {
		goto V
	}
W:
	dk = m.G0
	bC = 16
	i = dk - bC
	m.G0 = i
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(dl)
	m.StepsLeft = b - 1
	bD = Fn323(m, 8449238, 35, i+15)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, _consts[15]))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	m.G0 = i + bC
	if bD != 0 {
		goto X
	}
	bE = dm
Y:
	if dn != 0 {
		goto Z
	}
	j = 0
aa:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if do&64 == 0 {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	Fn725(m, l1, 8449247, 26, j)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	bF = Fn8656(m, dr)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		goto ad
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bG = ds
ae:
	m.StepsLeft = b - 1
	Fn726(m, l1, 8421889, 12, bG)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	bH = Fn8656(m, du)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		goto af
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	bI = dv
ag:
	m.StepsLeft = b - 1
	Fn726(m, l1, 8528404, 20, bI)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	bJ = Fn8656(m, dx)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		goto ah
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	bK = dy
ai:
	m.StepsLeft = b - 1
	Fn726(m, l1, 8528257, 18, bK)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8440494, 13, dA)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if dC != 0 {
		goto aj
	}
	bL = 8531845
ak:
	m.StepsLeft = b - 1
	Fn726(m, l1, 8491682, 20, bL)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	bM = Fn8673(m, dE)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		goto al
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	bN = dF
am:
	m.StepsLeft = b - 1
	Fn726(m, l1, 8561059, 8, bN)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[108]))
	if bO != 0 {
		goto an
	}
ao:
	dO = *(*int32)(unsafe.Add(a, _consts[109]))
	switch dO {
	case 0:
		goto ap
	default:
	case 2:
		goto aq
	case 3:
		goto ar
	}
	dS = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8470155, 20, dS)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
d:
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if dU == 1 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn726(m, l1, 8489195, 16, 8531845)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto b
e:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bu != 3 {
		N = bu
		goto f
	}
	bv = c + 16
	bw = 8510893
	if bv == bw {
		goto at
	}
	F = bv
	G = bw
	H = 3
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto av
	}
	I = 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[53]))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[53]))))
	if bx == by {
		F = F + I
		G = G + I
		H = H - I
		goto au
	}
	J = bx - by
i:
	if J != 0 {
		goto Q
	}
	goto c
F:
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if bt == 0 {
		goto c
	}
	c = bt
	goto e
E:
	bl = 1
	m.StepsLeft = b - 1
	Fn671(m, 0, bl)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 == 0 {
		bm = 0
		bp = bl
		bq = bm
		br = 0
		bs = bm
		goto G
	}
a:
	m.StepsLeft = b
	return
at:
	J = 0
	goto i
av:
	J = 0
	goto i
R:
	de = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	m.StepsLeft = b - 1
	Fn726(m, l1, 8528481, 17, de)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto S
T:
	dg = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	m.StepsLeft = b - 1
	Fn726(m, l1, 8404253, 10, dg)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto U
V:
	di = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	m.StepsLeft = b - 1
	Fn726(m, l1, 8404171, 11, di)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto W
X:
	bE = bD
	goto Y
Z:
	j = bE
	goto aa
ab:
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dp + 1
	goto ac
ad:
	bG = 8762000
	goto ae
af:
	bI = 8762000
	goto ag
ah:
	bK = 8762000
	goto ai
aj:
	bL = 8503291
	goto ak
al:
	bN = 8762000
	goto am
an:
	dH = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	dI = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = dI
	K = bO
	L = dH
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn728(m, l1, 8473583, 12, g)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto ao
ax:
	dK = *(*int32)(unsafe.Add(a, uint32(L)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	m.StepsLeft = b - 1
	Fn735(m, g, dL)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	K = K - 1
	L = L + 4
	goto aw
ar:
	m.StepsLeft = b - 1
	Fn726(m, l1, 8470155, 20, 8390699)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto d
aq:
	m.StepsLeft = b - 1
	Fn726(m, l1, 8470155, 20, 8523269)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto d
ap:
	m.StepsLeft = b - 1
	Fn726(m, l1, 8470155, 20, 8550114)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto d
as:
	m.StepsLeft = b - 1
	Fn726(m, l1, 8489195, 16, 8503291)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto b
g:
	if Z == 11 {
		goto ay
	}
	af = Z
az:
	if af != 26 {
		al = af
		goto j
	}
	b6 = c + 16
	b7 = 8449247
	if b6 == b7 {
		goto aA
	}
	ag = b6
	ah = b7
	ai = 26
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 0 {
		goto aC
	}
	aj = 1
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[53]))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+uint32(_consts[53]))))
	if b8 == b9 {
		ag = ag + aj
		ah = ah + aj
		ai = ai - aj
		goto aB
	}
	ak = b8 - b9
k:
	if ak != 0 {
		goto aD
	}
	ee = m.G0
	ca = 16
	p = ee - ca
	m.G0 = p
	ef = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(ef)
	m.StepsLeft = b - 1
	cb = Fn323(m, 8449238, 35, p+15)
	a = m.M
	b = m.StepsLeft
	eg = *(*int32)(unsafe.Add(a, _consts[15]))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+15)))
	m.G0 = p + ca
	if cb != 0 {
		goto aE
	}
	cc = eg
aF:
	if eh != 0 {
		goto aG
	}
	q = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if ei&64 == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
M:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = d8
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
aJ:
	d5 = *(*int32)(unsafe.Add(a, _consts[104]))
	b0 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	m.StepsLeft = b - 1
	n = Fn10596(m, b0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o = Fn4978(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	b1 = o + 16
	if n != 0 {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(n+b1))) = uint8(d7)
	goto b
H:
	bP = c + 16
	bQ = 8528481
	if bP == bQ {
		goto aM
	}
	O = bP
	P = bQ
	Q = 17
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		goto aO
	}
	R = 1
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[53]))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+uint32(_consts[53]))))
	if bR == bS {
		O = O + R
		P = P + R
		Q = Q - R
		goto aN
	}
	S = bR - bS
l:
	if S == 0 {
		goto aJ
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = d0
	goto I
aM:
	S = 0
	goto l
aO:
	S = 0
	goto l
J:
	Y = 0
	goto h
L:
	Y = 0
	goto h
O:
	base.MemoryCopy(m, bZ, bY, k)
	goto P
aK:
	base.MemoryCopy(m, b1, b0, n)
	goto aL
j:
	if al == 12 {
		goto aP
	}
	ar = al
aQ:
	if ar != 20 {
		az = ar
		goto m
	}
	cj = c + 16
	ck = 8528404
	if cj == ck {
		goto aR
	}
	as = cj
	at = ck
	au = 20
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == 0 {
		goto aT
	}
	av = 1
	er = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(es)+uint32(_consts[53]))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(er)+uint32(_consts[53]))))
	if cl == cm {
		as = as + av
		at = at + av
		au = au - av
		goto aS
	}
	aw = cl - cm
n:
	if aw != 0 {
		goto aU
	}
	et = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	cn = Fn8656(m, et)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		goto aV
	}
	eu = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ax = eu
aW:
	m.StepsLeft = b - 1
	t = Fn10596(m, ax)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn4978(m, t&-8+24)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	co = u + 16
	if t != 0 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	ew = 0
	*(*uint8)(unsafe.Add(a, uint32(t+co))) = uint8(ew)
	goto b
aD:
	en = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = en
	goto j
aI:
	em = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = em + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto b
aZ:
	ej = *(*int32)(unsafe.Add(a, _consts[105]))
	cd = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	m.StepsLeft = b - 1
	r = Fn10596(m, cd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn4978(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	ce = s + 16
	if r != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	el = 0
	*(*uint8)(unsafe.Add(a, uint32(r+ce))) = uint8(el)
	goto b
ay:
	b2 = c + 16
	b3 = 8404171
	if b2 == b3 {
		goto a2
	}
	aa = b2
	ab = b3
	ac = 11
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		goto a4
	}
	ad = 1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+uint32(_consts[53]))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[53]))))
	if b4 == b5 {
		aa = aa + ad
		ab = ab + ad
		ac = ac - ad
		goto a3
	}
	ae = b4 - b5
o:
	if ae == 0 {
		goto aZ
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = eb
	goto az
a2:
	ae = 0
	goto o
a4:
	ae = 0
	goto o
aA:
	ak = 0
	goto k
aC:
	ak = 0
	goto k
aE:
	cc = cb
	goto aF
aG:
	q = cc
	goto aH
a0:
	base.MemoryCopy(m, ce, cd, r)
	goto a1
m:
	if az == 18 {
		goto a5
	}
	aF = az
a6:
	if aF != 13 {
		aM = aF
		goto p
	}
	cv = c + 16
	cw = 8440494
	if cv == cw {
		goto a7
	}
	aG = cv
	aH = cw
	aI = 13
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI == 0 {
		goto a9
	}
	aJ = 1
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+uint32(_consts[53]))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+uint32(_consts[53]))))
	if cx == cy {
		aG = aG + aJ
		aH = aH + aJ
		aI = aI - aJ
		goto a8
	}
	aK = cx - cy
q:
	if aK != 0 {
		goto ba
	}
	eH = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = eH
	goto b
aU:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = eB
	goto m
bb:
	ex = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	cp = Fn8656(m, ex)
	a = m.M
	b = m.StepsLeft
	if cp == 0 {
		goto bc
	}
	ey = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	ay = ey
bd:
	m.StepsLeft = b - 1
	v = Fn10596(m, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	w = Fn4978(m, v&-8+24)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	cq = w + 16
	if v != 0 {
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	eA = 0
	*(*uint8)(unsafe.Add(a, uint32(v+cq))) = uint8(eA)
	goto b
aP:
	cf = c + 16
	cg = 8421889
	if cf == cg {
		goto bg
	}
	am = cf
	an = cg
	ao = 12
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 0 {
		goto bi
	}
	ap = 1
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+uint32(_consts[53]))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[53]))))
	if ch == ci {
		am = am + ap
		an = an + ap
		ao = ao - ap
		goto bh
	}
	aq = ch - ci
r:
	if aq == 0 {
		goto bb
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = eq
	goto aQ
bg:
	aq = 0
	goto r
bi:
	aq = 0
	goto r
aR:
	aw = 0
	goto n
aT:
	aw = 0
	goto n
aV:
	ax = 8762000
	goto aW
aX:
	base.MemoryCopy(m, co, ax, t)
	goto aY
bc:
	ay = 8762000
	goto bd
be:
	base.MemoryCopy(m, cq, ay, v)
	goto bf
p:
	if aM == 20 {
		goto bj
	}
	aS = aM
bk:
	if aS != 8 {
		aZ = aS
		goto s
	}
	cF = c + 16
	cG = 8561059
	if cF == cG {
		goto bl
	}
	aT = cF
	aU = cG
	aV = 8
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV == 0 {
		goto bn
	}
	aW = 1
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+uint32(_consts[53]))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+uint32(_consts[53]))))
	if cH == cI {
		aT = aT + aW
		aU = aU + aW
		aV = aV - aW
		goto bm
	}
	aX = cH - cI
t:
	if aX != 0 {
		goto bo
	}
	eS = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	cJ = Fn8673(m, eS)
	a = m.M
	b = m.StepsLeft
	if cJ == 0 {
		goto bp
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	aY = eT
bq:
	m.StepsLeft = b - 1
	z = Fn10596(m, aY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	A = Fn4978(m, z&-8+24)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	cK = A + 16
	if z != 0 {
		goto br
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(z+cK))) = uint8(eV)
	goto b
ba:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = eM
	goto p
bt:
	eI = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	cz = Fn8656(m, eI)
	a = m.M
	b = m.StepsLeft
	if cz == 0 {
		goto bu
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	aL = eJ
bv:
	m.StepsLeft = b - 1
	x = Fn10596(m, aL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y = Fn4978(m, x&-8+24)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	cA = y + 16
	if x != 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	eL = 0
	*(*uint8)(unsafe.Add(a, uint32(x+cA))) = uint8(eL)
	goto b
a5:
	cr = c + 16
	cs = 8528257
	if cr == cs {
		goto by
	}
	aA = cr
	aB = cs
	aC = 18
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC == 0 {
		goto bA
	}
	aD = 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[53]))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+uint32(_consts[53]))))
	if ct == cu {
		aA = aA + aD
		aB = aB + aD
		aC = aC - aD
		goto bz
	}
	aE = ct - cu
u:
	if aE == 0 {
		goto bt
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = eE
	goto a6
by:
	aE = 0
	goto u
bA:
	aE = 0
	goto u
a7:
	aK = 0
	goto q
a9:
	aK = 0
	goto q
bu:
	aL = 8762000
	goto bv
bw:
	base.MemoryCopy(m, cA, aL, x)
	goto bx
s:
	if aZ == 12 {
		goto bB
	}
	a5 = aZ
bC:
	if a5 != 20 {
		cV = a5
		goto v
	}
	cQ = c + 16
	cR = 8470155
	if cQ == cR {
		goto bD
	}
	a6 = cQ
	a7 = cR
	a8 = 20
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 == 0 {
		goto bF
	}
	a9 = 1
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+uint32(_consts[53]))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+uint32(_consts[53]))))
	if cS == cT {
		a6 = a6 + a9
		a7 = a7 + a9
		a8 = a8 - a9
		goto bE
	}
	ba = cS - cT
w:
	if ba != 0 {
		goto bG
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[109]))
	switch e9 {
	case 0:
		goto bH
	default:
	case 2:
		goto bI
	case 3:
		goto bJ
	}
	fo = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = fo
	goto b
bo:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = e3
	goto s
bK:
	eW = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	m.StepsLeft = b - 1
	d = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	if eW == 1 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 3
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(e0)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	cL = d + 16
	e1 = int32(*(*uint16)(unsafe.Add(a, _consts[113])))
	*(*uint16)(unsafe.Add(a, uint32(cL))) = uint16(e1)
	e2 = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	*(*uint8)(unsafe.Add(a, uint32(cL)+2)) = uint8(e2)
	goto b
bj:
	cB = c + 16
	cC = 8491682
	if cB == cC {
		goto bM
	}
	aN = cB
	aO = cC
	aP = 20
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 0 {
		goto bO
	}
	aQ = 1
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[53]))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+uint32(_consts[53]))))
	if cD == cE {
		aN = aN + aQ
		aO = aO + aQ
		aP = aP - aQ
		goto bN
	}
	aR = cD - cE
x:
	if aR == 0 {
		goto bK
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = eP
	goto bk
bM:
	aR = 0
	goto x
bO:
	aR = 0
	goto x
bl:
	aX = 0
	goto t
bn:
	aX = 0
	goto t
bp:
	aY = 8762000
	goto bq
br:
	base.MemoryCopy(m, cK, aY, z)
	goto bs
bL:
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(eY)
	eZ = 28239
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(eZ)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
v:
	if cV != 16 {
		goto y
	}
	cW = 16
	cX = c + cW
	cY = 8489195
	if cX == cY {
		goto bP
	}
	bd = cX
	be = cY
	bf = cW
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf == 0 {
		goto bR
	}
	bg = 1
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+uint32(_consts[53]))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+uint32(_consts[53]))))
	if cZ == c0 {
		bd = bd + bg
		be = be + bg
		bf = bf - bg
		goto bQ
	}
	bh = cZ - c0
z:
	if bh != 0 {
		goto y
	}
	fs = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	m.StepsLeft = b - 1
	e = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	if fs == 1 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 3
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(fw)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	c1 = e + 16
	fx = int32(*(*uint16)(unsafe.Add(a, _consts[113])))
	*(*uint16)(unsafe.Add(a, uint32(c1))) = uint16(fx)
	fy = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	*(*uint8)(unsafe.Add(a, uint32(c1)+2)) = uint8(fy)
	goto b
bG:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cV = fp
	goto v
bJ:
	m.StepsLeft = b - 1
	h = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	fl = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+22)) = uint8(fl)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	fm = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = fm
	fn = int32(*(*uint16)(unsafe.Add(a, _consts[116])))
	*(*uint16)(unsafe.Add(a, uint32(h)+20)) = uint16(fn)
	goto b
bI:
	m.StepsLeft = b - 1
	C = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+20)) = uint8(fj)
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 1735290732
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	goto b
bH:
	m.StepsLeft = b - 1
	B = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+20)) = uint8(fh)
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 1701736302
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto b
bT:
	cU = *(*int32)(unsafe.Add(a, _consts[108]))
	if cU == 0 {
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	fb = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = fb
	bb = cU
	bc = fa
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bb == 0 {
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	m.StepsLeft = b - 1
	Fn735(m, l1, fe)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	bb = bb - 1
	bc = bc + 4
	goto bU
bB:
	cM = c + 16
	cN = 8473583
	if cM == cN {
		goto bV
	}
	a0 = cM
	a1 = cN
	a2 = 12
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 == 0 {
		goto bX
	}
	a3 = 1
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+uint32(_consts[53]))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+uint32(_consts[53]))))
	if cO == cP {
		a0 = a0 + a3
		a1 = a1 + a3
		a2 = a2 - a3
		goto bW
	}
	a4 = cO - cP
A:
	if a4 == 0 {
		goto bT
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = e6
	goto bC
bV:
	a4 = 0
	goto A
bX:
	a4 = 0
	goto A
bD:
	ba = 0
	goto w
bF:
	ba = 0
	goto w
y:
	c2 = 0
	m.StepsLeft = b - 1
	Fn10345(m, c2, 2, 8548402, c2)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
bP:
	bh = 0
	goto z
bR:
	bh = 0
	goto z
bS:
	fu = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(fu)
	fv = 28239
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(fv)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto b
}
func Fn9428(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, do, c, by, dp, dq, dr, ds, dt, du, dv, dw, dx, bz, dy, dz int32
	var dA, dB, dC, d, dD, ac, bA, ad, ae, af, B, bB, ag, ah, ai, bC int32
	var aj, ak, al, C, bD, am, an, ao, bE, ap, aq, ar, D, bF, as, at int32
	var au, bG, av, aw, ax, E, bH, ay, az, aA, bI, aB, aC, aD, F, bJ int32
	var aE, aF, aG, bK, aH, aI, aJ, G, bL, aK, aL, aM, bM, aN, aO, aP int32
	var H, bN, aQ, aR, bO, bP, aS, aT, dE, dF, bQ, I, e, h, aU, bR int32
	var bS, dG, aV, i, J, bT, bU, aW, K, aX, aY, bV, bW, aZ, bX, bY int32
	var bZ, b0, b1, b2, dH, b3, b4, a0, L, a1, a2, b5, b6, a3, b7, b8 int32
	var b9, ca, cb, cc, dI, a4, dJ, dK, dL, cd, ce, cf, a5, N, a6, a7 int32
	var cg, ch, a8, ci, cj, ck, cl, cm, cn, dM, dN, co, p, dO, dP, dQ int32
	var a9, dR, cp, n, ba, dS, cq, q, O, dT, cr, cs, dU, dV, ct, cu int32
	var cv, cw, cx, dW, dX, dY, j, dZ, cy, d0, r, d1, d2, d3, d4, d5 int32
	var d6, cz, d7, cA, cB, d8, d9, ea, cC, eb, cD, ec, P, cE, bb, ed int32
	var cF, cG, ee, cH, ef, eg, t, k, Q, R, bc, eh, u, ei, cI, ej int32
	var ek, el, em, cJ, cK, en, cL, eo, ep, eq, er, cM, es, et, cN, eu int32
	var cO, ev, ew, ex, ey, cP, ez, S, eA, eB, eC, bd, eD, cQ, eE, cR int32
	var eF, eG, v, o, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, cS, eR int32
	var eS, cT, cU, cV, eT, cW, cX, eU, be, cY, bf, bg, l, w, T, U int32
	var eV, eW, cZ, eX, eY, eZ, c0, c1, e0, x, e1, c2, e2, c3, y, s int32
	var bh, g, e3, V, W, e4, c4, c5, e5, e6, e7, c6, c7, e8, bi, c8 int32
	var c9, e9, bj, da, fa, X, fb, db, bk, fc, fd, fe, ff, bl, fg, fh int32
	var fi, dc, fj, dd, de, fk, df, dg, fl, fm, z, A, fn, fo, Y, fp int32
	var dh, di, fq, dj, bm, Z, fr, bn, bo, fs, ft, fu, dk, bp, bq, br int32
	var bs, fv, fw, dl, fx, fy, fz, fA, fB, fC, bt, fD, fE, bu, fF, fG int32
	var dm, dn, bv, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, bw, fS int32
	var fT, aa, ab, fU, fV, fW, fX, fY, fZ int32
	var bx int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dz, d3, es, eH, eJ, eL, eN, eR, fd, fh, ft, fB, fM, fO
	f = 0
	do = m.G0
	c = do - 272
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = f
	by = c + 208
	base.MemoryFill(m, by, f, int32(48))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = f
	dp = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	dq = Fn10596(m, dp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = f
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+112))) = c + 256
	*(*int32)(unsafe.Add(a, uint32(c+116))) = by
	*(*int32)(unsafe.Add(a, uint32(c+120))) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c + 180
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = c + 164
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c + 176
	m.StepsLeft = b - 1
	ds = Fn709(m, dr, 8718589, c+96)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9559(m)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+160))
	m.StepsLeft = b - 1
	dw = Fn9565(m, dv, c+184)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw != 0 {
		goto D
	}
	d = *(*int32)(unsafe.Add(a, _consts[118]))
	if d == 0 {
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, _consts[119]))
	if dD == 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if base.B2i32(ac == 0)|base.B2i32(ac != bA) != 0 {
		ag = ac
		ah = bA
		goto m
	}
	ad = d + 1
	ae = 8618647
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if B == 0 {
		ag = B
		ah = af
		goto m
	}
	bB = 1
	if B == af {
		ad = ad + bB
		ae = ae + bB
		goto E
	}
	ag = B
	ah = af
m:
	if ag-ah == 0 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if base.B2i32(ai == 0)|base.B2i32(ai != bC) != 0 {
		am = ai
		an = bC
		goto n
	}
	aj = d + 1
	ak = 8616614
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if C == 0 {
		am = C
		an = al
		goto n
	}
	bD = 1
	if C == al {
		aj = aj + bD
		ak = ak + bD
		goto F
	}
	am = C
	an = al
n:
	if am-an == 0 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if base.B2i32(ao == 0)|base.B2i32(ao != bE) != 0 {
		as = ao
		at = bE
		goto o
	}
	ap = d + 1
	aq = 8641449
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if D == 0 {
		as = D
		at = ar
		goto o
	}
	bF = 1
	if D == ar {
		ap = ap + bF
		aq = aq + bF
		goto G
	}
	as = D
	at = ar
o:
	if as-at == 0 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if base.B2i32(au == 0)|base.B2i32(au != bG) != 0 {
		ay = au
		az = bG
		goto p
	}
	av = d + 1
	aw = 8646712
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if E == 0 {
		ay = E
		az = ax
		goto p
	}
	bH = 1
	if E == ax {
		av = av + bH
		aw = aw + bH
		goto H
	}
	ay = E
	az = ax
p:
	if ay-az == 0 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if base.B2i32(aA == 0)|base.B2i32(aA != bI) != 0 {
		aE = aA
		aF = bI
		goto q
	}
	aB = d + 1
	aC = 8626823
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if F == 0 {
		aE = F
		aF = aD
		goto q
	}
	bJ = 1
	if F == aD {
		aB = aB + bJ
		aC = aC + bJ
		goto I
	}
	aE = F
	aF = aD
q:
	if aE-aF == 0 {
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if base.B2i32(aG == 0)|base.B2i32(aG != bK) != 0 {
		aK = aG
		aL = bK
		goto r
	}
	aH = d + 1
	aI = 8638607
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if G == 0 {
		aK = G
		aL = aJ
		goto r
	}
	bL = 1
	if G == aJ {
		aH = aH + bL
		aI = aI + bL
		goto J
	}
	aK = G
	aL = aJ
r:
	if aK-aL == 0 {
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if base.B2i32(aM == 0)|base.B2i32(aM != bM) != 0 {
		aQ = aM
		aR = bM
		goto s
	}
	aN = d + 1
	aO = 8616491
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if H == 0 {
		aQ = H
		aR = aP
		goto s
	}
	bN = 1
	if H == aP {
		aN = aN + bN
		aO = aO + bN
		goto K
	}
	aQ = H
	aR = aP
s:
	if aQ-aR != 0 {
		goto b
	}
c:
	bO = *(*int32)(unsafe.Add(a, _consts[127]))
	if bO != 0 {
		goto L
	}
	bP = 12716208
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(bP)))
	if aS == 0 {
		goto N
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if aT != 0 {
		goto O
	}
P:
	bP = aS + 32
	goto M
b:
	m.G0 = c + 272
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
D:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if bz == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bz
	dy = *(*int32)(unsafe.Add(a, _consts[128]))
	m.StepsLeft = b - 1
	dz = Fn527(m, dy, 0, 8461360, c+80)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn4930(m, dB)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
t:
	if I == 0 {
		goto b
	}
	e = I + 16
	h = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aU = h
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU == 0 {
		goto R
	}
	bR = aU - 1
	bS = bR + e
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if dG != 47 {
		aU = bR
		goto Q
	}
	aV = bS
S:
	if aV != 0 {
		goto T
	}
	i = e
U:
	switch dq - 3 {
	case 0:
		goto V
	default:
	case 5:
		goto W
	case 6:
		goto X
	}
d:
	P = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = P
	m.StepsLeft = b - 1
	cE = Fn10604(m, P, i)
	a = m.M
	b = m.StepsLeft
	if cE == 0 {
		goto b
	}
	bb = e - i + h + cE
	m.StepsLeft = b - 1
	ed = Fn10596(m, P)
	a = m.M
	b = m.StepsLeft
	cF = ed + (P - bb)
	m.StepsLeft = b - 1
	cG = Fn4988(m, bb, cF)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	ef = Fn4988(m, cH, bb-cH)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	t = cG
	k = cF
	Q = ef
	R = f
	bc = 1
u:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if eh == 0 {
		v = t
		o = k
		goto f
	}
	m.StepsLeft = b - 1
	u = Fn4978(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	cI = u + 16
	if k != 0 {
		goto Y
	}
Z:
	ej = 0
	*(*uint8)(unsafe.Add(a, uint32(cI+k))) = uint8(ej)
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = u
	m.StepsLeft = b - 1
	Fn4930(m, t)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = c + 144
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = c + 128
	m.StepsLeft = b - 1
	el = Fn3203(m, c+208, c+188)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+153)))
	if el == -1 {
		goto aa
	}
	if cJ == 0 {
		goto v
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+144))
	eu = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = eu - 1
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	if cO != 0 {
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+144))
	m.StepsLeft = b - 1
	Fn4930(m, ev)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
v:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(c)+136)))
	switch ex - 2 {
	case 0, 1:
		goto ab
	default:
	case 4:
		goto ac
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+128)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[128]))
	cS = 0
	m.StepsLeft = b - 1
	eR = Fn527(m, eQ, cS, 8542374, cS)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
i:
	cT = 0
	aa = cT
	ab = cT
j:
	if bc == 0 {
		goto ad
	}
w:
	m.StepsLeft = b - 1
	Fn4930(m, Q)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, ab)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, _consts[29]))
	if aa|fY != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn530(m)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto b
L:
	bQ = bO
ae:
	I = bQ
	goto t
af:
	dF = *(*int32)(unsafe.Add(a, uint32(aT)+104))
	bQ = dF
	goto ae
N:
	I = 0
	goto t
O:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if dE != 1 {
		goto af
	}
	goto P
R:
	aV = 0
	goto S
T:
	i = aV + 1
	goto U
g:
	dN = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if dN != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	j = Fn1370(m, 8643102, 11)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	cy = Fn10604(m, j, i)
	a = m.M
	b = m.StepsLeft
	if cy == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	r = Fn1370(m, 8632889, 9)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = r
	if r != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	d5 = Fn4987(m, j)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = d5
	m.StepsLeft = b - 1
	cz = Fn4988(m, 8762000, 0)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cz
	cA = cz
	cB = f
aj:
	m.StepsLeft = b - 1
	d8 = Fn4988(m, j, e+h-(j+i)+cy)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	t = cA
	k = cB
	Q = d8
	R = 1
	bc = f
	goto u
X:
	cd = *(*int32)(unsafe.Add(a, _consts[117]))
	ce = 8595696
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if cf == 0 {
		goto ak
	}
	a5 = cd + 1
	N = ce
	a6 = 8
	a7 = cf
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = 0
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(a6 == cg)|(base.B2i32(a7 != ch)|base.B2i32(ch == cg)) != 0 {
		ck = N
		cl = a7
		goto am
	}
	a8 = 1
	ci = N + a8
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cj != 0 {
		a5 = a5 + a8
		N = ci
		a6 = a6 - a8
		a7 = cj
		goto al
	}
	ck = ci
	cl = 0
am:
	cm = ck
	cn = cl
an:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if cn-dM != 0 {
		goto d
	}
	goto g
V:
	a4 = *(*int32)(unsafe.Add(a, _consts[117]))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if dJ != 99 {
		goto d
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+1)))
	if dK != 103 {
		goto d
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+2)))
	if dL == 105 {
		goto g
	}
	goto d
W:
	J = *(*int32)(unsafe.Add(a, _consts[117]))
	bT = 8517555
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bU == 0 {
		goto ao
	}
	aW = J + 1
	K = bT
	aX = 7
	aY = bU
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = 0
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if base.B2i32(aX == bV)|(base.B2i32(aY != bW)|base.B2i32(bW == bV)) != 0 {
		bZ = K
		b0 = aY
		goto aq
	}
	aZ = 1
	bX = K + aZ
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if bY != 0 {
		aW = aW + aZ
		K = bX
		aX = aX - aZ
		aY = bY
		goto ap
	}
	bZ = bX
	b0 = 0
aq:
	b1 = bZ
	b2 = b0
ar:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if b2-dH == 0 {
		goto g
	}
	b3 = 8517546
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if b4 == 0 {
		goto as
	}
	a0 = J + 1
	L = b3
	a1 = 7
	a2 = b4
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = 0
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if base.B2i32(a1 == b5)|(base.B2i32(a2 != b6)|base.B2i32(b6 == b5)) != 0 {
		b9 = L
		ca = a2
		goto au
	}
	a3 = 1
	b7 = L + a3
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if b8 != 0 {
		a0 = a0 + a3
		L = b7
		a1 = a1 - a3
		a2 = b8
		goto at
	}
	b9 = b7
	ca = 0
au:
	cb = b9
	cc = ca
av:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if cc-dI != 0 {
		goto d
	}
	goto g
ao:
	b1 = bT
	b2 = 0
	goto ar
as:
	cb = b3
	cc = 0
	goto av
ak:
	cm = ce
	cn = 0
	goto an
aw:
	cD = 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cD
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = -4294967295
	m.StepsLeft = b - 1
	Fn4466(m, cD, 8688021, c - -64)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = q
	cC = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cC
	m.StepsLeft = b - 1
	Fn4466(m, cC, 8688021, c+48)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	co = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	p = Fn4501(m, co, 8643102, 11)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto b
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if dO != 6 {
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	dQ = Fn10604(m, dP+16, i)
	a = m.M
	b = m.StepsLeft
	if dQ == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	a9 = Fn4501(m, co, 8632889, 9)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		goto x
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+8)))
	if dR != 6 {
		goto x
	}
	cp = *(*int32)(unsafe.Add(a, uint32(a9)))
	n = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	m.StepsLeft = b - 1
	ba = Fn4988(m, cp+16, n)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = ba
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	bx = base.I64_extend_i32_u(q) + base.I64_extend_i32_u(n)
	if 4294967296 <= uint64(bx) {
		goto ax
	}
	if bx == 4294967295 {
		goto aw
	}
	m.StepsLeft = b - 1
	O = Fn4978(m, base.I32_wrap_i64(bx)+1)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if q != 0 {
		goto ay
	}
az:
	if n != 0 {
		goto aA
	}
aB:
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(O+q+n))) = uint8(cr)
	ct = ba
	cu = O
	cv = n
	cw = cr
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = cu
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	dW = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	m.StepsLeft = b - 1
	dX = Fn4988(m, cx+16, dW)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	t = ct
	k = cv
	Q = dX
	R = 1
	bc = cw
	goto u
x:
	m.StepsLeft = b - 1
	cs = Fn4988(m, 8762000, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cs
	dV = *(*int32)(unsafe.Add(a, uint32(p)))
	ct = cs
	cu = dV + 16
	cv = f
	cw = 1
	goto aC
ay:
	base.MemoryCopy(m, O, cq+16, q)
	goto az
aA:
	base.MemoryCopy(m, O+q, ba, n)
	goto aB
ah:
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = r
	m.StepsLeft = b - 1
	d2 = Fn10596(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	m.StepsLeft = b - 1
	d3 = Fn4445(m, c+172, 0, 8454672, c+32)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cA = r
	cB = d2
	goto aj
k:
	m.StepsLeft = b - 1
	Fn4930(m, bm)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if bn != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 8480199
	bp = 10
	bq = 0
y:
	br = 0
	m.StepsLeft = b - 1
	bs = Fn9375(m, e, h, br, br, br)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if bs != 0 {
		goto aE
	}
aF:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+176))
	m.StepsLeft = b - 1
	Fn9429(m, bs, e, fz)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
aG:
	bw = 0
	if bq == bw {
		aa = bw
		ab = Z
		goto j
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn4930(m, fS)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	aa = bw
	ab = Z
	goto j
aH:
	m.StepsLeft = b - 1
	cU = Fn4501(m, 12724104, e, h)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		goto aI
	}
	cX = cU
aJ:
	eU = *(*int32)(unsafe.Add(a, uint32(cX)))
	be = eU
z:
	cY = 1
	bf = v + cY
	bg = 0
	l = bg
	w = o - cY
	T = bg
	U = bg
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eV = Fn4501(m, be+36, bf, w)
	a = m.M
	b = m.StepsLeft
	if eV != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	e0 = Fn10596(m, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	x = Fn10584(m, bf, 47, e0+1)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto aM
	}
	if x != 0 {
		dh = w
		di = T
		goto A
	}
	if T != 0 {
		goto aN
	}
aO:
	c2 = 0
	y = c2
	s = o
	bh = c2
B:
	g = *(*int32)(unsafe.Add(a, uint32(c)+168))
	switch s {
	case 0:
		bm = g
		Z = y
		goto k
	case 1:
		goto aP
	default:
	}
aQ:
	V = 0
	m.StepsLeft = b - 1
	W = Fn9375(m, e, h, V, V, V)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if W != 0 {
		goto aR
	}
aS:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	m.StepsLeft = b - 1
	Fn9429(m, W, e, e6)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	Y = V
l:
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	aa = Y
	ab = y
	goto j
ab:
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 1730871820314
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 8594472
	m.StepsLeft = b - 1
	eH = Fn1360(m, 0, c+260)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eJ = Fn1364(m)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eL = Fn1306(m, 8721789, 80)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eN = Fn1306(m, 8649013, 35)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto i
f:
	if o != 0 {
		goto aH
	}
	bm = v
	Z = 0
	goto k
Y:
	base.MemoryCopy(m, cI, t, k)
	goto Z
aa:
	if cJ == 0 {
		goto C
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+144))
	en = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = en - 1
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	if cL != 0 {
		goto C
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+144))
	m.StepsLeft = b - 1
	Fn4930(m, eo)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
C:
	eq = *(*int32)(unsafe.Add(a, _consts[29]))
	if eq != 0 {
		goto i
	}
	er = *(*int32)(unsafe.Add(a, _consts[128]))
	cM = 0
	m.StepsLeft = b - 1
	es = Fn527(m, er, cM, 8515410, cM)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto i
ac:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+232))
	cP = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	m.StepsLeft = b - 1
	S = Fn4988(m, cP+16, ez)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = S
	eB = *(*int32)(unsafe.Add(a, uint32(c)+232))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bd = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+137)))
	if eD == 0 {
		v = S
		o = bd
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	eE = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = eE - 1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	if cR != 0 {
		v = S
		o = bd
		goto f
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4930(m, eF)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	v = S
	o = bd
	goto f
aI:
	cV = 0
	eT = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	if eT != 1 {
		be = cV
		goto z
	}
	m.StepsLeft = b - 1
	cW = Fn4501(m, 12724424, e, h)
	a = m.M
	b = m.StepsLeft
	if cW == 0 {
		be = cV
		goto z
	}
	cX = cW
	goto aJ
A:
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(fq)
	m.StepsLeft = b - 1
	dj = Fn10596(m, x+1)
	a = m.M
	b = m.StepsLeft
	l = x
	w = dh + (dj ^ -1)
	T = di
	U = dj
	goto aK
aL:
	if l == 0 {
		goto aT
	}
	eW = 47
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(eW)
	cZ = U + 1
	m.StepsLeft = b - 1
	eX = Fn4988(m, l, cZ)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	eZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(eZ)
	c0 = eX
	c1 = cZ
aU:
	y = c0
	s = w + 1
	bh = c1
	goto B
aT:
	c0 = 0
	c1 = U
	goto aU
aN:
	e2 = 47
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(e2)
	c3 = 0
	y = c3
	s = o
	bh = c3
	goto B
aM:
	e1 = 47
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(e1)
	if x == 0 {
		goto aO
	}
	dh = w + U + 1
	di = l
	goto A
aP:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if e3 == 47 {
		bm = g
		Z = y
		goto k
	}
	goto aQ
aV:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if c6 == 0 {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(c7)+24))
	if e8 == 0 {
		goto h
	}
	bi = s
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi == 0 {
		goto aX
	}
	c8 = bi - 1
	c9 = c8 + g
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if e9 != 46 {
		bi = c8
		goto aW
	}
	bj = c9
aY:
	if bj == 0 {
		goto h
	}
	da = bj + 1
	m.StepsLeft = b - 1
	fa = Fn10596(m, da)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	X = Fn4501(m, c7, da, fa)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto h
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	switch fb - 4 {
	case 0:
		goto aZ
	default:
	case 2:
		goto a0
	}
	bl = 0
	fg = *(*int32)(unsafe.Add(a, _consts[128]))
	m.StepsLeft = b - 1
	fh = Fn527(m, fg, bl, 8578447, bl)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	Y = bl
	goto l
aR:
	c4 = 0
	m.StepsLeft = b - 1
	c5 = Fn9379(m, W, g, s, c4, c4)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if c5 != 0 {
		goto aV
	}
	goto aS
e:
	m.StepsLeft = b - 1
	fn = Fn9430(m, W, c5, A, z, g, s, e, Q, bh)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	Y = fn
	goto l
h:
	dc = 2
	m.StepsLeft = b - 1
	fj = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dd = Fn10584(m, g, 46, fj+1)
	a = m.M
	b = m.StepsLeft
	if dd == 0 {
		z = dc
		A = 8496572
		goto e
	}
	de = dd + 1
	m.StepsLeft = b - 1
	fk = Fn10596(m, de)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	df = Fn4501(m, 12724336, de, fk)
	a = m.M
	b = m.StepsLeft
	if df == 0 {
		z = dc
		A = 8507473
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	fl = int32(*(*int8)(unsafe.Add(a, uint32(dg)+8)))
	fm = *(*int32)(unsafe.Add(a, uint32(dg)))
	z = fl
	A = fm
	goto e
aX:
	bj = 0
	goto aY
a0:
	ff = *(*int32)(unsafe.Add(a, uint32(X)))
	z = 2
	A = ff + 16
	goto e
aZ:
	db = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(db) < 2 {
		z = db
		A = 8762000
		goto e
	}
	bk = 0
	fc = *(*int32)(unsafe.Add(a, _consts[128]))
	m.StepsLeft = b - 1
	fd = Fn527(m, fc, bk, 8578351, bk)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	Y = bk
	goto l
aD:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bo
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if fs == 47 {
		bp = bn
		bq = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bo
	m.StepsLeft = b - 1
	ft = Fn4445(m, c+168, 0, 8454954, c+16)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	dk = 1
	bp = bn + dk
	bq = dk
	goto y
a1:
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 1292785156126
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8394199
	m.StepsLeft = b - 1
	fB = Fn1360(m, 0, c+144)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	bt = 0
	if R == bt {
		goto a2
	}
	dm = bt
	dn = bt
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	fH = Fn10596(m, bv)
	a = m.M
	b = m.StepsLeft
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(fH+bv-1))))
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fJ + base.B2i32(fI == 47)
	m.StepsLeft = b - 1
	fK = Fn4445(m, c+144, 4096, 8454662, c)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = fK
	if R == 0 {
		goto a4
	}
a5:
	m.StepsLeft = b - 1
	fM = Fn1360(m, 0, c+144)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fO = Fn1364(m)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	m.StepsLeft = b - 1
	Fn4930(m, fQ)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto aG
aE:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+168))
	dl = 0
	m.StepsLeft = b - 1
	fx = Fn9379(m, bs, fw, bp, dl, dl)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if fx != 0 {
		goto a1
	}
	goto aF
a2:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	fE = Fn10604(m, fD, i)
	a = m.M
	b = m.StepsLeft
	bu = fE + (e - i) + h
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	fG = 0
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(fG)
	dm = bu
	dn = fF
	goto a3
a4:
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(dn)
	goto a5
ad:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	Fn4930(m, fU)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn9526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bT, c, aK, d, bU, bV, aL, bW, F, aM, bX, bY, bZ, b0, b1 int32
	var e, b2, b3, b4, aN, b5, G, aO, b6, b7, b8, b9, ca, cb, C, D int32
	var H, cc, aP, I, J, K, aQ, aR, aS, L, aT, N, cd, ce, cf, O int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, aU, aV, P, Q, R, S int32
	var cq, cr, aW, aX, T, cs, ct, cu, aY, cv, aZ, a0, U, V, W, X int32
	var cw, cx, a1, a2, Y, cy, cz, cA, k, a3, cB, E, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, a4, a5, cN, Z, h, a6, cO, cP, cQ int32
	var aa, ab, ac, cR, a7, ad, ae, af, a8, a9, ba, ag, bb, ah, s, cS int32
	var bc, bd, cT, cU, cV, cW, cX, cY, ai, cZ, c0, t, be, c1, u, v int32
	var c2, bf, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int32
	var bg, dh, di, dj, dk, dl, bh, dm, bi, dn, do, dp, bj, aj, dq, dr int32
	var f, ds, l, ak, j, dt, w, du, bk, n, bl, bm, dv, al, am, an int32
	var bn, bo, bp, ao, bq, ap, br, dw, dx, i, dy, dz, dA, x, bs, dB int32
	var bt, dC, dD, dE, dF, dG, bu, dH, bv, dI, bw, bx, o, by, dJ, bz int32
	var dK, bA, y, aq, ar, dL, p, as, at, dM, au, av, aw, bB, bC, bD int32
	var ax, bE, ay, dN, dO, z, dP, dQ, dR, bF, dS, bG, dT, bH, bI, az int32
	var dU, bJ, dV, bK, A, aA, aB, dW, q, aC, aD, dX, aE, aF, aG, bL int32
	var bM, bN, aH, bO, aI, dY, dZ, B, d0, d1, d2, bP, d3, bQ, d4, bR int32
	var bS, aJ, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, g int32
	_, _ = de, d7
	r = 0
	bT = m.G0
	c = bT - 336
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = r
	aK = l3 | 2
	m.StepsLeft = b - 1
	d = Fn9521(m, l0, l4, l1, 8607238, aK)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if d == 0 {
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	F = 0
	m.StepsLeft = b - 1
	aM = Fn9375(m, aL+16, bW, F, F, F)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if bY != 1 {
		goto h
	}
	if aM != 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, l3, 2, 1, 37, 8394444, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	g = r
b:
	m.G0 = c + 336
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, l3, 2, 1, 61, 8712928, c)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	g = r
	goto b
h:
	m.StepsLeft = b - 1
	e = Fn9521(m, l0, l4, l2, 8607238, aK)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if e == 0 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	G = 0
	m.StepsLeft = b - 1
	aO = Fn9375(m, aN+16, b5, G, G, G)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if b7 != 1 {
		goto i
	}
	if aO != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, e)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, l3, 2, 1, 37, 8394444, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	g = r
	goto b
z:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+236)))
	if bZ&128 != 0 {
		goto h
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, l3, 2, 1, 61, 8712928, c+16)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	g = r
	goto b
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C == D {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if H == cc {
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, e)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = l1
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, l3, 2, 1, 25, 8534870, c+192)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	g = 0
	goto b
C:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+236)))
	if b8&128 != 0 {
		goto i
	}
	goto D
j:
	if C == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cg != 0 {
		goto G
	}
k:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, e)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, l3, 2, 1, 61, 8713030, c+32)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	g = 0
	goto b
E:
	aP = 16
	I = 0
	if H == I {
		N = I
		goto l
	}
	J = C + aP
	K = D + aP
	aQ = H
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aR == aS {
		goto I
	}
	N = aR - aS
l:
	if N == 0 {
		goto j
	}
	goto F
I:
	L = 1
	aT = aQ - L
	if aT != 0 {
		J = J + L
		K = K + L
		aQ = aT
		goto H
	}
	N = I
	goto l
G:
	if D == 0 {
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if ck == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cl != 0 {
		goto J
	}
m:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, e)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, l3, 2, 1, 61, 8713030, c+48)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	g = 0
	goto b
J:
	cp = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if cp == 4 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, e)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l1
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, l3, 2, 1, 44, 8712861, c+176)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	g = 0
	goto b
M:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	cv = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if cv == 4 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, e)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l1
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, l3, 2, 1, 44, 8712861, c+160)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	g = 0
	goto b
K:
	aU = O + 16
	aV = 8476768
	if aU == aV {
		goto P
	}
	P = aU
	Q = aV
	R = 4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 0 {
		goto R
	}
	S = 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[53]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[53]))))
	if aW == aX {
		P = P + S
		Q = Q + S
		R = R - S
		goto Q
	}
	T = aW - aX
n:
	if T == 0 {
		goto M
	}
	goto L
P:
	T = 0
	goto n
R:
	T = 0
	goto n
S:
	k = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	m.StepsLeft = b - 1
	E = Fn9375(m, a3+16, cB, k, k, c+316)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = E
	if E == 0 {
		goto T
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+237)))
	if cJ&1 != 0 {
		goto U
	}
	a4 = E
V:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	m.StepsLeft = b - 1
	Z = Fn4501(m, a4+36, a5+17, cN-1)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto W
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+312))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	m.StepsLeft = b - 1
	di = Fn4501(m, dg+80, bg+17, dh-1)
	a = m.M
	b = m.StepsLeft
	if di != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, e)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l1
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, l3, 2, 1, 16, 8405625, c+128)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	g = k
	goto b
N:
	aZ = aY + 16
	a0 = 8476768
	if aZ == a0 {
		goto X
	}
	U = aZ
	V = a0
	W = 4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		goto Z
	}
	X = 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[53]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+uint32(_consts[53]))))
	if a1 == a2 {
		U = U + X
		V = V + X
		W = W - X
		goto Y
	}
	Y = a1 - a2
p:
	if Y == 0 {
		goto S
	}
	goto O
X:
	Y = 0
	goto p
Z:
	Y = 0
	goto p
T:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, e)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l2
	cF = *(*int32)(unsafe.Add(a, uint32(c)+316))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cF
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, l3, 2, 1, 25, 8460361, c - -64)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	Fn4930(m, cH)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	g = k
	goto b
aa:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, e)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l1
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, l3, 2, 1, 25, 8558941, c+144)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	g = k
	goto b
d:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, e)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	g = 1
	goto b
q:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+312))
	m.StepsLeft = b - 1
	d7 = Fn9547(m, d6, c+316)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+316))
	if d9 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, e)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l2
	ec = *(*int32)(unsafe.Add(a, uint32(c)+316))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ec
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, l3, 2, 1, 25, 8460361, c+96)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	Fn4930(m, ee)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	g = 0
	goto b
o:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+312))
	dn = *(*int32)(unsafe.Add(a, uint32(bi)+56))
	do = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+12))
	bj = 1
	aj = dp - bj
	dq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	f = dr - bj
	ds = *(*int32)(unsafe.Add(a, uint32(bi)+52))
	l = ds
	ak = dn * 24
	j = base.B2i32(Z != 0)
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak != 0 {
		goto ac
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+312))
	m.StepsLeft = b - 1
	Fn4519(m, dJ+36)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(c)+312))
	dK = *(*int32)(unsafe.Add(a, uint32(bz)+100))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+96))
	y = bA + 20
	aq = bA
	ar = dK * 24
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar != 0 {
		goto ae
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+312))
	m.StepsLeft = b - 1
	Fn4519(m, dU+80)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+312))
	dV = *(*int32)(unsafe.Add(a, uint32(bJ)+144))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+140))
	A = bK + 20
	aA = bK
	aB = dV * 24
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB != 0 {
		goto ag
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+312))
	m.StepsLeft = b - 1
	Fn4519(m, d5+124)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto d
	}
	goto q
ah:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(t)+106)))
	dm = bh | 2
	*(*uint16)(unsafe.Add(a, uint32(t)+106)) = uint16(dm)
	if bh&8 == 0 {
		goto q
	}
	goto o
U:
	m.StepsLeft = b - 1
	cK = Fn9380(m, c+312)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == -1 {
		goto aa
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+312))
	a4 = cM
	goto V
W:
	h = *(*int32)(unsafe.Add(a, uint32(Z)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+106)))
	if a6&4 != 0 {
		goto ai
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aa == ab {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if ac == cR {
		goto aj
	}
ak:
	base.MemoryCopy(m, c+200, h, int32(112))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = s
	cS = a6 | 4
	*(*uint16)(unsafe.Add(a, uint32(h)+106)) = uint16(cS)
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = s
	bc = *(*int32)(unsafe.Add(a, uint32(c)+312))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+40)))
	if cU&128 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	cX = Fn4961(m)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ai = cX
am:
	base.MemoryCopy(m, ai, c+200, int32(112))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = ai
	m.StepsLeft = b - 1
	cZ = Fn4544(m, bc+36, bd+17, cT-1, c+320)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(cZ)))
	be = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	u = c1 - 1
	m.StepsLeft = b - 1
	v = Fn4978(m, u&-8+24)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	bf = v + 16
	if u != 0 {
		goto an
	}
ao:
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(u+bf))) = uint8(c3)
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = v
	m.StepsLeft = b - 1
	c4 = Fn9388(m, h, t, c+316)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 != -1 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, e)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l2
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+316))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c8
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, l3, 2, 1, 25, 8460361, c+80)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	Fn4930(m, da)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+312))
	dd = *(*int32)(unsafe.Add(a, uint32(t)+48))
	m.StepsLeft = b - 1
	de = Fn4559(m, dc+36, dd)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	g = 0
	goto b
ai:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, e)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l1
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, l3, 2, 1, 16, 8581463, c+112)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	g = k
	goto b
aj:
	a7 = 16
	ad = 0
	if ac == ad {
		ah = ad
		goto r
	}
	ae = aa + a7
	af = ab + a7
	a8 = ac
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if a9 == ba {
		goto aq
	}
	ah = a9 - ba
r:
	if ah == 0 {
		goto d
	}
	goto ak
aq:
	ag = 1
	bb = a8 - ag
	if bb != 0 {
		ae = ae + ag
		af = af + ag
		a8 = bb
		goto ap
	}
	ah = ad
	goto r
al:
	m.StepsLeft = b - 1
	cV = Fn4928(m, 112)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ai = cV
	goto am
an:
	base.MemoryCopy(m, bf, be+17, u)
	goto ao
ac:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if dt == 0 {
		o = j
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(w)+106)))
	if du&4 != 0 {
		o = j
		goto c
	}
	bk = l + 20
	n = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(bl) <= uint32(f) {
		o = j
		goto c
	}
	bm = n + 16
	dv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = 0
	if f == al {
		ap = al
		goto s
	}
	am = bm
	an = dv + 17
	bn = f
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bo == bp {
		goto as
	}
	ap = bo - bp
s:
	if ap != 0 {
		o = j
		goto c
	}
	br = f + bm
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if dw != 47 {
		o = j
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	i = Fn4498(m, dx+17, aj, br, bl-f)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(w)+106)))
	dA = dz | 2
	*(*uint16)(unsafe.Add(a, uint32(w)+106)) = uint16(dA)
	x = *(*int32)(unsafe.Add(a, uint32(w)+48))
	bs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if bs&64 != 0 {
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, uint32(x)))
	bt = dB - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = bt
	if bt != 0 {
		goto g
	}
	if bs&128 != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn4930(m, x)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
g:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if dD&64 == 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = i
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if dF&64 != 0 {
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	bu = dG - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
t:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bv == 0 {
		goto aw
	}
	bx = bv
ax:
	*(*int32)(unsafe.Add(a, uint32(bk))) = i
	*(*int32)(unsafe.Add(a, uint32(l+16))) = bx
	o = 1
c:
	by = 24
	l = l + by
	ak = ak - by
	j = o
	goto ab
as:
	ao = 1
	bq = bn - ao
	if bq != 0 {
		am = am + ao
		an = an + ao
		bn = bq
		goto ar
	}
	ap = al
	goto s
at:
	m.StepsLeft = b - 1
	Fn10608(m, x)
	a = m.M
	b = m.StepsLeft
	goto g
au:
	dE = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dE + 1
	goto av
aw:
	dI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	bw = Fn4486(m, i+16, dI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bw
	bx = bw
	goto ax
ae:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if dL == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(y)))
	as = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if uint32(as) < uint32(f) {
		goto e
	}
	at = p + 16
	dM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	au = 0
	if f == au {
		ay = au
		goto u
	}
	av = at
	aw = dM + 17
	bB = f
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bC == bD {
		goto az
	}
	ay = bC - bD
u:
	if ay != 0 {
		goto e
	}
	if f != as {
		goto aA
	}
aB:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	z = Fn4498(m, dO+17, aj, f+at, as-f)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if dQ&64 != 0 {
		goto v
	}
	dR = *(*int32)(unsafe.Add(a, uint32(p)))
	bF = dR - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
v:
	bG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if bG == 0 {
		goto aC
	}
	bI = bG
aD:
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	*(*int32)(unsafe.Add(a, uint32(y-4))) = bI
e:
	az = 24
	y = y + az
	aq = aq + az
	ar = ar - az
	goto ad
az:
	ax = 1
	bE = bB - ax
	if bE != 0 {
		av = av + ax
		aw = aw + ax
		bB = bE
		goto ay
	}
	ay = au
	goto u
aA:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(f+at))))
	if dN != 47 {
		goto e
	}
	goto aB
aC:
	dT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	bH = Fn4486(m, z+16, dT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bH
	bI = bH
	goto aD
ag:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if dW == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(A)))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(aC) < uint32(f) {
		goto f
	}
	aD = q + 16
	dX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = 0
	if f == aE {
		aI = aE
		goto w
	}
	aF = aD
	aG = dX + 17
	bL = f
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bM == bN {
		goto aF
	}
	aI = bM - bN
w:
	if aI != 0 {
		goto f
	}
	if f != aC {
		goto aG
	}
aH:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	B = Fn4498(m, dZ+17, aj, f+aD, aC-f)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if d1&64 != 0 {
		goto x
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(q)))
	bP = d2 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4930(m, q)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if bQ == 0 {
		goto aI
	}
	bS = bQ
aJ:
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	*(*int32)(unsafe.Add(a, uint32(A-4))) = bS
f:
	aJ = 24
	A = A + aJ
	aA = aA + aJ
	aB = aB - aJ
	goto af
aF:
	aH = 1
	bO = bL - aH
	if bO != 0 {
		aF = aF + aH
		aG = aG + aH
		bL = bO
		goto aE
	}
	aI = aE
	goto w
aG:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(f+aD))))
	if dY != 47 {
		goto f
	}
	goto aH
aI:
	d4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	bR = Fn4486(m, B+16, d4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bR
	bS = bR
	goto aJ
}
func Fn9724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var du, c, dv, g, o, aW, p, dw, q, dx, dy, aX, dz, aY, aZ, a0 int32
	var a1, dA, dB, h, r, a2, s, dC, t, dD, dE, a3, dF, a4, a5, a6 int32
	var dG, a7, i, u, a8, v, dH, w, dI, dJ, a9, dK, ba, bb, bc, bd int32
	var dL, x, dM, y, dN, z, dO, dP, dQ, A, be, dR, dS, dT, bf, B int32
	var bg, C, dU, D, dV, dW, bh, dX, bi, bj, bk, bl, dY, dZ, d0, E int32
	var F, bm, G, d1, H, d2, d3, bn, d4, bo, bp, bq, br, d5, d6, d7 int32
	var d8, bs, bt, I, bu, J, d9, K, ea, eb, bv, ec, bw, bx, by, bz int32
	var ed, ee, L, bA, N, ef, O, eg, eh, bB, ei, bC, bD, bE, P, bF int32
	var Q, ej, R, ek, el, bG, em, bH, bI, bJ, bK, en, S, eo, ep, bL int32
	var T, bM, U, eq, V, er, es, bN, et, bO, bP, bQ, bR, W, bS, X int32
	var eu, Y, ev, ew, bT, ex, bU, bV, bW, bX, bY, ey, bZ, Z, b0, aa int32
	var ez, ab, eA, eB, b1, eC, b2, b3, b4, b5, eD, eE, eF, eG, ac, ad int32
	var b6, ae, eH, af, eI, eJ, b7, eK, b8, b9, ca, cb, eL, eM, eN, cc int32
	var ag, cd, ah, eO, ai, eP, eQ, ce, eR, cf, cg, ch, eS, eT, d, eU int32
	var j, aj, ci, ak, eV, al, eW, eX, cj, eY, ck, cl, cm, cn, eZ, am int32
	var e0, an, e1, ao, e2, e3, e4, ap, co, e5, e6, cp, e7, cq, e8, aq int32
	var e9, ar, fa, as, fb, fc, fd, at, cr, fe, ff, fg, fh, fi, cs, k int32
	var au, ct, av, fj, aw, fk, fl, cu, fm, cv, cw, cx, fn, l, ax, cy int32
	var ay, fo, az, fp, fq, cz, fr, cA, cB, cC, cD, fs, cE, cF, ft, fu int32
	var aA, fv, fw, fx, fy, aB, n, fz, aC, cG, aD, fA, aE, fB, fC, cH int32
	var fD, cI, cJ, cK, cL, fE, fF, fG, fH, fI, aF, cM, aG, fJ, aH, fK int32
	var fL, cN, fM, cO, cP, cQ, fN, fO, fP, cR, e, fQ, cS, aI, fR, aJ int32
	var fS, fT, cT, fU, cU, cV, cW, cX, fV, cY, aK, fW, aL, fX, fY, cZ int32
	var fZ, c0, c1, c2, c3, f0, f1, c4, f2, f3, c5, f, f4, c6, aM, f5 int32
	var aN, f6, f7, c7, f8, c8, c9, da, db, f9, dc, aO, ga, aP, gb, gc int32
	var dd, gd, de, df, dg, dh, ge, gf, di, gg, aQ, dj, aR, gh, aS, gi int32
	var gj, dk, gk, dl, dm, dn, gl, gm, aT, do, aU, gn, aV, gp, gq, dp int32
	var gr, dq, dr, ds, dt, gs, gt, gu int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dx, dD, dI, dO, dV, d2, ea, eg, ek, er, ev, eA, eI, eP, eW, e2
	_, _, _, _, _, _, _, _, _, _, _, _ = fb, fh, fk, fp, fB, fK, fS, fX, f6, gb, gi, gp
	du = m.G0
	c = du - 32
	m.G0 = c
	if l1 == 0 {
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dB != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	m.StepsLeft = b - 1
	Fn5014(m, l0, 8722207, c+16)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bf&64 != 0 {
		goto j
	}
	E = bf
k:
	if E&32 != 0 {
		goto l
	}
	bs = E
m:
	bt = 7
	switch bs&bt - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	case 3:
		goto p
	}
q:
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = ep & 7168
	if bL != 2048 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == 0 {
		goto s
	}
	bS = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = bS + 15
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(X) < uint32(eu) {
		bU = X
		bV = W
		bW = bS
		goto t
	}
	Y = X
u:
	m.StepsLeft = b - 1
	ev = Fn5011(m, l0, Y, 0)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	ex = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = Y
	bV = bT
	bW = ex
t:
	bX = bV + bW
	gz = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(bX)+23)) = gz
	gA = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(bX)+16)) = gA
	bY = bU
v:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = bY
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bZ&16 != 0 {
		goto x
	}
	ac = bZ
y:
	if ac&128 != 0 {
		goto z
	}
	cc = ac
A:
	if cc&512 != 0 {
		goto B
	}
C:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if eT&33554431 == 0 {
		goto b
	}
	gC = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gC
	m.StepsLeft = b - 1
	d = Fn4765(m, c+8)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj != 0 {
		goto D
	}
	al = j
E:
	m.StepsLeft = b - 1
	eW = Fn5011(m, l0, al, 0)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	eY = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ck = eY
	cl = al
	cm = cj
F:
	if j != 0 {
		goto G
	}
H:
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eZ)+12)) = cl
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am == 0 {
		goto I
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = e0 + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(an) < uint32(e1) {
		ap = an
		co = am
		goto J
	}
	ao = an
K:
	m.StepsLeft = b - 1
	e2 = Fn5011(m, l0, ao, 0)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = ao
	co = e4
J:
	e5 = 32
	*(*uint8)(unsafe.Add(a, uint32(ap+co+15))) = uint8(e5)
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e6)+12)) = ap
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cp&64 != 0 {
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = e7 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto b
	}
	if cp&128 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq == 0 {
		goto M
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = e9 + 1
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ar) < uint32(fa) {
		at = ar
		cr = aq
		goto N
	}
	as = ar
O:
	m.StepsLeft = b - 1
	fb = Fn5011(m, l0, as, 0)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = as
	cr = fd
N:
	fe = 36
	*(*uint8)(unsafe.Add(a, uint32(at+cr+15))) = uint8(fe)
	ff = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ff)+12)) = at
	if l2 == 0 {
		goto P
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ax != 0 {
		goto Q
	}
	az = l
R:
	m.StepsLeft = b - 1
	fp = Fn5011(m, l0, az, 0)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	fr = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cA = az
	cB = cz
	cC = fr
S:
	if l != 0 {
		goto T
	}
U:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fs)+12)) = cA
V:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cF&16 != 0 {
		goto W
	}
	if cF&512 != 0 {
		aB = 0
		goto d
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cE)+32))
	fy = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = fx + (fy-32)&-16
d:
	n = aB
X:
	if n == 0 {
		goto e
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if fz == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aC == 0 {
		goto Y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = cG + 3
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aD) < uint32(fA) {
		cI = aC
		cJ = aD
		cK = cG
		goto Z
	}
	aE = aD
aa:
	m.StepsLeft = b - 1
	fB = Fn5011(m, l0, aE, 0)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	fD = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	cI = cH
	cJ = aE
	cK = fD
Z:
	cL = cI + cK
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	*(*uint8)(unsafe.Add(a, uint32(cL)+18)) = uint8(fE)
	fF = int32(*(*uint16)(unsafe.Add(a, _consts[134])))
	*(*uint16)(unsafe.Add(a, uint32(cL)+16)) = uint16(fF)
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fG)+12)) = cJ
	m.StepsLeft = b - 1
	Fn9632(m, l0, n)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
e:
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if fI != 0 {
		goto ab
	}
f:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aT == 0 {
		goto ac
	}
	do = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aU = do + 3
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aU) < uint32(gn) {
		dq = aU
		dr = aT
		ds = do
		goto ad
	}
	aV = aU
ae:
	m.StepsLeft = b - 1
	gp = Fn5011(m, l0, aV, 0)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	gr = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	dq = aV
	dr = dp
	ds = gr
ad:
	dt = dr + ds
	gs = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	*(*uint8)(unsafe.Add(a, uint32(dt)+18)) = uint8(gs)
	gt = int32(*(*uint16)(unsafe.Add(a, _consts[136])))
	*(*uint16)(unsafe.Add(a, uint32(dt)+16)) = uint16(gt)
	gu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gu)+12)) = dq
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn5014(m, l0, 8708052, c)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto af
	}
	q = g
ag:
	m.StepsLeft = b - 1
	dx = Fn5011(m, l0, q, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	dz = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = q
	aZ = aX
	a0 = dz
ah:
	if g != 0 {
		goto ai
	}
aj:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = aY
	goto f
a:
	m.StepsLeft = b
	return
af:
	aW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = aW + g
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(dw) {
		aY = p
		aZ = o
		a0 = aW
		goto ah
	}
	q = p
	goto ag
ai:
	a1 = 16
	base.MemoryCopy(m, aZ+a0+a1, l2+a1, g)
	goto aj
h:
	m.StepsLeft = b - 1
	h = Fn10596(m, l3)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto ak
	}
	t = h
al:
	m.StepsLeft = b - 1
	dD = Fn5011(m, l0, t, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dF = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = dF
	a5 = t
	a6 = a3
am:
	if h != 0 {
		goto an
	}
ao:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = a5
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		goto ap
	}
	w = i
aq:
	m.StepsLeft = b - 1
	dI = Fn5011(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dK = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = dK
	bb = w
	bc = a9
ar:
	if i != 0 {
		goto as
	}
at:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = bb
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto au
	}
	dM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = dM + 1
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(dN) {
		A = y
		be = x
		goto av
	}
	z = y
aw:
	m.StepsLeft = b - 1
	dO = Fn5011(m, l0, z, 0)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = z
	be = dQ
av:
	dR = 10
	*(*uint8)(unsafe.Add(a, uint32(A+be+15))) = uint8(dR)
	dS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = A
	goto i
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = a2 + h
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(dC) {
		a4 = a2
		a5 = s
		a6 = r
		goto am
	}
	t = s
	goto al
an:
	base.MemoryCopy(m, a4+a6+16, l3, h)
	goto ao
ap:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = a8 + i
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(dH) {
		ba = a8
		bb = v
		bc = u
		goto ar
	}
	w = v
	goto aq
as:
	bd = 16
	base.MemoryCopy(m, ba+bc+bd, a7+bd, i)
	goto at
au:
	z = 1
	goto aw
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto ax
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bg + 9
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) < uint32(dU) {
		bi = B
		bj = C
		bk = bg
		goto ay
	}
	D = C
az:
	m.StepsLeft = b - 1
	dV = Fn5011(m, l0, D, 0)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	dX = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = bh
	bj = D
	bk = dX
ay:
	bl = bi + bk
	dY = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	*(*uint8)(unsafe.Add(a, uint32(bl)+24)) = uint8(dY)
	gv = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(bl)+16)) = gv
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dZ)+12)) = bj
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = d0
	goto k
ax:
	D = 9
	goto az
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == 0 {
		goto aA
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = bm + 6
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(G) < uint32(d1) {
		bo = F
		bp = G
		bq = bm
		goto aB
	}
	H = G
aC:
	m.StepsLeft = b - 1
	d2 = Fn5011(m, l0, H, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = bn
	bp = H
	bq = d4
aB:
	br = bo + bq
	d5 = int32(*(*uint16)(unsafe.Add(a, _consts[139])))
	*(*uint16)(unsafe.Add(a, uint32(br)+20)) = uint16(d5)
	d6 = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d7)+12)) = bp
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = d8
	goto m
aA:
	H = 6
	goto aC
c:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eo)+12)) = S
	goto q
o:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		goto aD
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = bF + 10
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Q) < uint32(ej) {
		bH = P
		bI = Q
		bJ = bF
		goto aE
	}
	R = Q
aF:
	m.StepsLeft = b - 1
	ek = Fn5011(m, l0, R, 0)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	em = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = bG
	bI = R
	bJ = em
aE:
	bK = bH + bJ
	en = int32(*(*uint16)(unsafe.Add(a, _consts[141])))
	*(*uint16)(unsafe.Add(a, uint32(bK)+24)) = uint16(en)
	gw = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(bK)+16)) = gw
	S = bI
	goto c
p:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 0 {
		goto aG
	}
	bA = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = bA + 8
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) < uint32(ef) {
		bC = L
		bD = N
		bE = bA
		goto aH
	}
	O = N
aI:
	m.StepsLeft = b - 1
	eg = Fn5011(m, l0, O, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	ei = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bC = bB
	bD = O
	bE = ei
aH:
	*(*int64)(unsafe.Add(a, uint32(bC+bE)+16)) = 2334399943808742000
	S = bD
	goto c
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I != 0 {
		goto aJ
	}
	K = bt
aK:
	m.StepsLeft = b - 1
	ea = Fn5011(m, l0, K, 0)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	ec = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = bv
	bx = K
	by = ec
aL:
	bz = bw + by
	ed = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(bz)+19)) = ed
	ee = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = ee
	S = bx
	goto c
aJ:
	bu = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = bu + 7
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) < uint32(d9) {
		bw = I
		bx = J
		by = bu
		goto aL
	}
	K = J
	goto aK
aG:
	O = 8
	goto aI
aD:
	R = 10
	goto aF
r:
	if bL != 4096 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == 0 {
		goto aM
	}
	bM = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = bM + 13
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) < uint32(eq) {
		bO = U
		bP = T
		bQ = bM
		goto aN
	}
	V = U
aO:
	m.StepsLeft = b - 1
	er = Fn5011(m, l0, V, 0)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	et = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	bO = V
	bP = bN
	bQ = et
aN:
	bR = bP + bQ
	gx = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(bR)+21)) = gx
	gy = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(bR)+16)) = gy
	bY = bO
	goto v
aM:
	V = 13
	goto aO
s:
	Y = 15
	goto u
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z == 0 {
		goto aP
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = b0 + 7
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) < uint32(ez) {
		b2 = Z
		b3 = aa
		b4 = b0
		goto aQ
	}
	ab = aa
aR:
	m.StepsLeft = b - 1
	eA = Fn5011(m, l0, ab, 0)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eC = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = b1
	b3 = ab
	b4 = eC
aQ:
	b5 = b2 + b4
	eD = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(b5)+19)) = eD
	eE = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b5)+16)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eF)+12)) = b3
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = eG
	goto y
aP:
	ab = 7
	goto aR
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == 0 {
		goto aS
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = b6 + 9
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(eH) {
		b8 = ad
		b9 = ae
		ca = b6
		goto aT
	}
	af = ae
aU:
	m.StepsLeft = b - 1
	eI = Fn5011(m, l0, af, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eK = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b8 = b7
	b9 = af
	ca = eK
aT:
	cb = b8 + ca
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	*(*uint8)(unsafe.Add(a, uint32(cb)+24)) = uint8(eL)
	gB = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(cb)+16)) = gB
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = b9
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = eN
	goto A
aS:
	af = 9
	goto aU
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag == 0 {
		goto aV
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = cd + 8
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ah) < uint32(eO) {
		cf = ag
		cg = ah
		ch = cd
		goto aW
	}
	ai = ah
aX:
	m.StepsLeft = b - 1
	eP = Fn5011(m, l0, ai, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	eR = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cf = ce
	cg = ai
	ch = eR
aW:
	*(*int64)(unsafe.Add(a, uint32(cf+ch)+16)) = 2336349463791167862
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = cg
	goto C
aV:
	ai = 8
	goto aX
D:
	ci = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = ci + j
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ak) < uint32(eV) {
		ck = ci
		cl = ak
		cm = aj
		goto F
	}
	al = ak
	goto E
G:
	cn = 16
	base.MemoryCopy(m, ck+cm+cn, d+cn, j)
	goto H
I:
	ao = 1
	goto K
L:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
M:
	as = 1
	goto O
P:
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	fh = Fn4767(m, fg, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	k = Fn10596(m, cs)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au != 0 {
		goto aY
	}
	aw = k
aZ:
	m.StepsLeft = b - 1
	fk = Fn5011(m, l0, aw, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	fm = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cv = aw
	cw = cu
	cx = fm
a0:
	if k != 0 {
		goto a1
	}
a2:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fn)+12)) = cv
	goto V
aY:
	ct = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = ct + k
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(av) < uint32(fj) {
		cv = av
		cw = au
		cx = ct
		goto a0
	}
	aw = av
	goto aZ
a1:
	base.MemoryCopy(m, cw+cx+16, cs, k)
	goto a2
Q:
	cy = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = cy + l
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ay) < uint32(fo) {
		cA = ay
		cB = ax
		cC = cy
		goto S
	}
	az = ay
	goto R
T:
	cD = 16
	base.MemoryCopy(m, cB+cC+cD, l2+cD, l)
	goto U
W:
	ft = *(*int32)(unsafe.Add(a, uint32(cE)+36))
	fu = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = ft + fu<<4
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if fv != 12 {
		aB = aA
		goto d
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aA)))
	n = fw
	goto X
Y:
	aE = 3
	goto aa
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aF == 0 {
		goto a3
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = cM + 2
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aG) < uint32(fJ) {
		cO = aF
		cP = aG
		cQ = cM
		goto a4
	}
	aH = aG
a5:
	m.StepsLeft = b - 1
	fK = Fn5011(m, l0, aH, 0)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	fM = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	cO = cN
	cP = aH
	cQ = fM
a4:
	fN = 31520
	*(*uint16)(unsafe.Add(a, uint32(cO+cQ)+16)) = uint16(fN)
	fO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fO)+12)) = cP
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cR = *(*int32)(unsafe.Add(a, uint32(fP)))
	if cR != 0 {
		goto a6
	}
a7:
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c5 = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	if c5 != 0 {
		goto a8
	}
a9:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aQ == 0 {
		goto ba
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aR = dj + 2
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aR) < uint32(gh) {
		dl = aQ
		dm = aR
		dn = dj
		goto bb
	}
	aS = aR
bc:
	m.StepsLeft = b - 1
	gi = Fn5011(m, l0, aS, 0)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	gk = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	dl = dk
	dm = aS
	dn = gk
bb:
	gl = 32032
	*(*uint16)(unsafe.Add(a, uint32(dl+dn)+16)) = uint16(gl)
	gm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gm)+12)) = dm
	goto f
a3:
	aH = 2
	goto a5
a6:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+4)))
	if fQ&32 != 0 {
		goto bd
	}
	if e == 0 {
		goto be
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = cY + 5
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aK) < uint32(fW) {
		c0 = e
		c1 = aK
		c2 = cY
		goto bf
	}
	aL = aK
bg:
	m.StepsLeft = b - 1
	fX = Fn5011(m, l0, aL, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	fZ = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	c0 = cZ
	c1 = aL
	c2 = fZ
bf:
	c3 = c0 + c2
	f0 = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	*(*uint8)(unsafe.Add(a, uint32(c3)+20)) = uint8(f0)
	f1 = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(c3)+16)) = f1
	c4 = c1
bh:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f2)+12)) = c4
	goto a7
bd:
	if e == 0 {
		goto bi
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = cS + 11
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aI) < uint32(fR) {
		cU = e
		cV = aI
		cW = cS
		goto bj
	}
	aJ = aI
bk:
	m.StepsLeft = b - 1
	fS = Fn5011(m, l0, aJ, 0)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)))
	fU = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	cU = cT
	cV = aJ
	cW = fU
bj:
	cX = cU + cW
	fV = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(cX)+23)) = fV
	gD = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(cX)+16)) = gD
	c4 = cV
	goto bh
bi:
	aJ = 11
	goto bk
be:
	aL = 5
	goto bg
a8:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+4)))
	if f4&32 != 0 {
		goto bl
	}
	if f == 0 {
		goto bm
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = dc + 5
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aO) < uint32(ga) {
		de = f
		df = aO
		dg = dc
		goto bn
	}
	aP = aO
bo:
	m.StepsLeft = b - 1
	gb = Fn5011(m, l0, aP, 0)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	gd = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	de = dd
	df = aP
	dg = gd
bn:
	dh = de + dg
	ge = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	*(*uint8)(unsafe.Add(a, uint32(dh)+20)) = uint8(ge)
	gf = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(dh)+16)) = gf
	di = df
bp:
	gg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gg)+12)) = di
	goto a9
bl:
	if f == 0 {
		goto bq
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = c6 + 11
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aM) < uint32(f5) {
		c8 = f
		c9 = aM
		da = c6
		goto br
	}
	aN = aM
bs:
	m.StepsLeft = b - 1
	f6 = Fn5011(m, l0, aN, 0)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f8 = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	c8 = c7
	c9 = aN
	da = f8
br:
	db = c8 + da
	f9 = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, uint32(db)+23)) = f9
	gE = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(db)+16)) = gE
	di = c9
	goto bp
bq:
	aN = 11
	goto bs
bm:
	aP = 5
	goto bo
ba:
	aS = 2
	goto bc
ac:
	aV = 3
	goto ae
}
