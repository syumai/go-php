package p33

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p27"
	"math"
	"unsafe"
)

func Fn357(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bo = 8398526
y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ds
	if aq != 0 {
		goto z
	}
	bp = 8398539
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8791156, c+16)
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
	Fn4559(m, l0+44, dE+br, 0)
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
	Fn4501(m, 64, 8792937, c - -64)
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
	Fn4501(m, 64, 8791576, c+48)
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
	bq = 8447362
H:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bq
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8791916, c+32)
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
	Fn4501(m, 64, 8791756, c+80)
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
	Fn4966(m, h)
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
	cg = Fn5014(m, aU)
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
	cv = Fn4511(m)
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
	Fn4559(m, l0+88, cF+a3, 0)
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
	bQ = Fn5014(m, ay)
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
	bH = Fn5014(m, av)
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
	Fn4966(m, H)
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
	bF = Fn4964(m, av)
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
	Fn18598(m, H)
	a = m.M
	b = m.StepsLeft
	goto an
Z:
	m.StepsLeft = b - 1
	bO = Fn4964(m, ay)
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
	b7 = Fn5014(m, aL)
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
	Fn4966(m, R)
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
	b5 = Fn4964(m, aL)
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
	Fn18598(m, R)
	a = m.M
	b = m.StepsLeft
	goto av
L:
	m.StepsLeft = b - 1
	ce = Fn4964(m, aU)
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
	Fn345(m, l0, aa, cT)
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
	Fn358(m, cK, cL, l0)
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
	Fn4559(m, ab, cV+a6, 0)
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
	c3 = Fn18572(m, E+16, e+16, ba)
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
	q = *(*int32)(unsafe.Add(a, _consts[0]))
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
	g = Fn5014(m, ai)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[0])) = g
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
	bh = Fn4964(m, 40)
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
		dm = Fn4521(m, e+16, dl)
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
	c4 = Fn359(m, l0, p, e)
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
	bo = 8398649
	goto y
z:
	bp = 8398658
	goto A
G:
	bq = 8707150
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
	Fn360(m, dJ, dK, l0, 0, bs)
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
	Fn4501(m, 1, 8918962, c)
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
	Fn361(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn707(m, 8723005)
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
	Fn707(m, 8624345)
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
	Fn18820(m, 8465367)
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
	Fn707(m, 8475075)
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
	H = Fn3227(m)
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
	aG = 8421422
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
	aI = 8515951
ad:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aI
	m.StepsLeft = b - 1
	Fn4508(m, 8583184, n)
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
	Fn4966(m, H)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	t = Q
	goto d
W:
	aG = 8427317
	goto X
Y:
	aH = 8398188
	goto Z
aa:
	ai = G
	goto ab
ac:
	aI = 8993003
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn18598(m, H)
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
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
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
	dK = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn679(m, d, 8515931, n+32)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)+76))
	m.StepsLeft = b - 1
	Fn4966(m, dP)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn678(m, d, p, I)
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
	Fn4966(m, v)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto k
aJ:
	m.StepsLeft = b - 1
	Fn676(m, d, v, I)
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
	b6 = 8993003
aO:
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = b6
	m.StepsLeft = b - 1
	dI = Fn4480(m, n+76, 0, 8584462, n - -64)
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
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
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
	cv = Fn4568(m, S)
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
	dD = Fn697(m, c, j, d)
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
	b1 = Fn690(m, c, d)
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
	dA = Fn701(m, c, j, d)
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
	Fn709(m, av)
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
	di = *(*int32)(unsafe.Add(a, _consts[2]))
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
	cT = Fn18585(m, an+16)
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
	cP = Fn18585(m, a7)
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
	a2 = Fn690(m, c, d)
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
	aB = Fn700(m, c, d)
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
	a5 = Fn690(m, c, d)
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
	al = Fn690(m, c, d)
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
	bi = Fn694(m, c, d)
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
	c3 = Fn4568(m, bs)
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
	B = Fn3245(m, dq)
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
	dg = Fn690(m, c, d)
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
		bM = 8599186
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
	dn = Fn668(m, as)
	a = m.M
	b = m.StepsLeft
	ae = dn
o:
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = ae
	if e&1 != 0 {
		goto bY
	}
	bN = 8993003
bZ:
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = bN
	m.StepsLeft = b - 1
	do = Fn4480(m, n+76, 0, 8581235, n+48)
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
	bM = 8641412
	goto G
bV:
	ae = 8654103
	goto o
bX:
	dk = *(*int32)(unsafe.Add(a, uint32(bL)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	ae = dm + 16
	goto o
bY:
	bN = 8599119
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
	bY = Fn708(m, c, j, av, n+76)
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
	b6 = 8599119
	goto aO
aP:
	b7 = 31
	goto aQ
aL:
	b9 = 17
	goto aM
aI:
	m.StepsLeft = b - 1
	Fn675(m, d, v)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto f
aH:
	m.StepsLeft = b - 1
	Fn674(m, d, v)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto f
aK:
	m.StepsLeft = b - 1
	Fn677(m, d, v, I)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1107(m *base.Module, l0 int32, l1 int32) int32 {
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
	bl = *(*int32)(unsafe.Add(a, _consts[3]))
	if bl != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	bm = Fn4992(m)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = bm
	m.StepsLeft = b - 1
	Fn4539(m, bm, 4, 375, 0)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, _consts[3]))
	bn = dv
C:
	m.StepsLeft = b - 1
	dw = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bo = Fn4536(m, bn, l0, dw)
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
	fe = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	ff = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = A
	m.StepsLeft = b - 1
	fg = Fn4578(m, fe, l0, ff, r+16)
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
	Fn951(m, c)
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
	Fn4966(m, C)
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
	bs = Fn991(m, l0, dA)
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
	c = Fn948(m, l0)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = f
	af = 8805536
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
	am = 8879138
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
	ap = 8876290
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
	as = 8869084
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
	C = Fn5014(m, b6<<3)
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
	aA = Fn5014(m, b8)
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
	D = Fn5014(m, cc*6)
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
	cf = Fn5022(m, ce, cd*20+40)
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
	Fn4966(m, D)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	aJ = Fn5014(m, d3)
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
	T = Fn5014(m, base.I32_wrap_i64(c9))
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
	Y = Fn5022(m, 1, W+2)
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
	k = Fn5022(m, 1, 48)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	d = i + 12
	m.StepsLeft = b - 1
	cr = Fn939(m, d)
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
	df = Fn942(m, d)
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
	dg = Fn942(m, d)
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
	di = Fn942(m, d)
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
	cu = Fn939(m, d)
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
	dm = Fn942(m, d)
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
	dn = Fn942(m, d)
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
	dp = Fn942(m, d)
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
	cC = Fn941(m, cB)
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
	cE = Fn941(m, cB)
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
	Fn938(m, k)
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
	eO = Fn18578(m, eI, eM+eN)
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
	Fn4966(m, T)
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
	Fn4966(m, cq)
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
	E = Fn5014(m, base.I32_wrap_i64(cY)*12)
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
	cl = Fn5014(m, cj<<4)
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
	Fn4966(m, E)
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
	Q = Fn5014(m, base.I32_wrap_i64(c6))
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
	Fn4966(m, Q)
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
	cM = Fn4987(m)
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
	e1 = Fn18578(m, cH, eZ+e0)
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
	eS = Fn950(m, c, eQ, 0, eR)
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
	e5 = Fn950(m, c, e3, 1, e4)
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
	ba = Fn5014(m, Z+1)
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
func Fn2874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, cB, c, aq, cC, ar, l, n, r, j, S, cD, a9, T, as, U int32
	var cE, ba, V, at, W, cF, au, X, av, Y, cG, bb, bc, w, x, J int32
	var cH, Z, aw, cI, bd, be, bf, bg, ax, bh, ay, C, D, aa, bi, cJ int32
	var bj, bk, E, cK, cL, cM, az, bl, bm, bn, bo, cN, aA, aB, bp, K int32
	var cO, cP, cQ, p, s, y, F, t, ab, bq, cR, aC, aD, aE, aF, br int32
	var bs, bt, bu, bv, bw, bx, by, cS, aG, L, bz, aH, bA, bB, cT, bC int32
	var bD, cU, bE, cV, bF, cW, cX, cY, aI, bG, cZ, c0, u, G, ac, c1 int32
	var bH, bI, bJ, bK, bL, c2, N, aJ, bM, aK, bN, bO, c3, bP, bQ, c4 int32
	var bR, c5, bS, bT, c6, c7, aL, aM, aN, aO, aP, aQ, aR, aS, ad, z int32
	var O, f, k, aT, v, o, q, aU, c8, bU, bV, c9, e, da, g, P int32
	var bW, bX, ae, A, bY, db, d, dc, dd, de, df, bZ, dg, H, aV, dh int32
	var b0, di, dj, dk, b1, dl, dm, dn, do, dp, Q, dq, b2, af, ag, b3 int32
	var b4, dr, ah, b5, aW, b6, b7, ds, dt, du, dv, dw, b8, b9, ai, aj int32
	var ca, cb, dx, aX, cc, cd, ak, dy, dz, dA, dB, al, ce, cf, dC, R int32
	var cg, aY, dD, aZ, ch, a0, ci, dE, I, a1, dF, cj, dG, dH, ck, dI int32
	var dJ, dK, dL, cl, dM, cm, dN, cn, co, dO, dP, cp, cq, cr, dQ, dR int32
	var cs, dS, dT, am, dU, a2, a3, an, a4, a5, a6, ct, dV, dW, dX, dY int32
	var dZ, cu, d0, d1, d2, d3, d4, cv, d5, d6, d7, d8, d9, cw, ea, eb int32
	var ec, ed, ee, cx, ef, eg, eh, ei, ej, cy, ek, a7, el, em, h, i int32
	var cz, en, ao, ap, eo, ep, eq, cA int32
	var er, es, B float64
	_ = dF
	a8 = 0
	cB = m.G0
	c = cB - 656
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = a8
	m.StepsLeft = b - 1
	aq = Fn5003(m)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 1030792151040
	*(*int64)(unsafe.Add(a, uint32(aq))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aq
	ar = c + 144 | 1
	l = l1
	n = -1
	r = a8
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto v
	}
w:
	if n < 0 {
		goto x
	}
	if l4 != -1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	m.StepsLeft = b - 1
	Fn4509(m, 8583132, c)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
c:
	ep = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn4966(m, ep)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cA = 0
z:
	m.G0 = c + 656
	m.StepsLeft = b
	return cA
a:
	m.StepsLeft = b
	return 0
e:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+128))
	l = eo
	n = ao
	r = ap
	goto u
b:
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = h + cz
	en = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = en - cz
	ao = n
	ap = i
	goto e
g:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+132))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if c8 == 108 {
		goto A
	}
	e = aU
B:
	da = base.B2i32(O == -1)
	g = ad + da
	if O == -1 {
		goto C
	}
	P = O
D:
	if l3 <= P {
		goto E
	}
	bX = 0
	ae = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	A = ae & 255
	bY = 2
	if base.B2i32(v == bX)|base.B2i32(z != -1)|base.B2i32(uint32(A-71) < uint32(bY))|base.B2i32(uint32(A-103) < uint32(bY)) == bX {
		goto F
	}
	d = l2 + P<<4
	switch A - 98 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3, 4, 5, 6:
		goto l
	case 7, 8, 9, 10, 11, 12, 14, 15, 16, 18, 20, 21:
		a7 = ae
		goto h
	case 13:
		goto J
	case 17:
		goto K
	case 19:
		goto L
	case 22:
		goto M
	default:
	}
	if uint32(A-69) < 4 {
		goto l
	}
	if A == 37 {
		goto N
	}
	if A == 88 {
		goto O
	}
	if A != 0 {
		a7 = ae
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if dc != 0 {
		a7 = 0
		goto h
	}
	m.StepsLeft = b - 1
	Fn4509(m, 8625983, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto c
i:
	ad = aL
	z = aM
	O = aN
	f = aO
	k = aP
	aT = aQ
	v = 0
	o = aR
	q = aS
	goto g
j:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+132))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c1 != 46 {
		goto P
	}
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ac + bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bI - bH
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if bJ == 42 {
		goto Q
	}
	bS = 0
	if 9 < uint32((bJ-48)&255) {
		goto R
	}
	m.StepsLeft = b - 1
	bT = Fn2872(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if 0 <= bT {
		ad = u
		z = bT
		O = K
		f = y
		k = F
		aT = bS
		v = 1
		o = G
		q = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 2147483647
	m.StepsLeft = b - 1
	Fn4509(m, 8759496, c+96)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto c
S:
	m.StepsLeft = b - 1
	Fn4509(m, 8530999, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto c
x:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bG
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+bG)+16)) = uint8(cZ)
	cA = aI
	goto z
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3 + l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4 + n + 1
	m.StepsLeft = b - 1
	Fn4508(m, 8583276, c+16)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto c
T:
	if E == j {
		goto U
	}
	m.StepsLeft = b - 1
	Fn2875(m, c+120, c+124, j, E-j)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	az = E
	bl = l + j - E
V:
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bl - bm
	bn = az + bm
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	if bo == 37 {
		goto W
	}
	aA = 32
	if uint32((bo|aA-97)&255) < 26 {
		goto X
	}
	m.StepsLeft = b - 1
	K = Fn2871(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if K == -2 {
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	p = cQ
	s = cP
	y = aA
	F = 1
	t = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch ab - 39 {
	case 0:
		goto Z
	case 1, 2, 5, 7, 8:
		goto m
	case 3:
		goto aa
	case 4:
		goto ab
	case 6:
		br = p
		bs = 0
		bt = s
		bu = y
		bv = t
		goto ac
	case 9:
		goto ad
	default:
	}
	if ab != 32 {
		goto m
	}
ad:
	aC = p
	aD = s
	aE = ab
	aF = t
n:
	br = aC
	bs = F
	bt = aD
	bu = aE
	bv = aF
ac:
	bw = 1
	p = br + bw
	s = bt - bw
	y = bu
	F = bs
	t = bv
	goto Y
v:
	j = *(*int32)(unsafe.Add(a, uint32(c)+132))
	S = 0
	if base.B2i32(j&3 == S)|base.B2i32(l == S) == S {
		goto ae
	}
	w = j
	x = l
	J = base.B2i32(l != S)
f:
	if J == 0 {
		goto o
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if base.B2i32(37 == cH)|base.B2i32(uint32(x) < 4) == 0 {
		goto af
	}
	bh = w
	ay = x
ag:
	if ay == 0 {
		goto o
	}
	C = bh
	D = ay
d:
	aa = C
	bi = D
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if 37 == cJ {
		goto ai
	}
	bj = 1
	bk = bi - bj
	if bk != 0 {
		aa = aa + bj
		bi = bk
		goto ah
	}
o:
	E = 0
aj:
	if E != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn2875(m, c+120, c+124, j, l)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto w
ae:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cD == 37 {
		goto ak
	}
	a9 = 1
	T = l - a9
	as = 0
	U = j + a9
	if base.B2i32(U&3 == as)|base.B2i32(T == as) != 0 {
		w = U
		x = T
		J = base.B2i32(T != as)
		goto f
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cE == 37 {
		C = U
		D = T
		goto d
	}
	ba = 2
	V = l - ba
	at = 0
	W = j + ba
	if base.B2i32(W&3 == at)|base.B2i32(V == at) != 0 {
		w = W
		x = V
		J = base.B2i32(V != at)
		goto f
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cF == 37 {
		C = W
		D = V
		goto d
	}
	au = 3
	X = l - au
	av = 0
	Y = j + au
	if base.B2i32(Y&au == av)|base.B2i32(X == av) != 0 {
		w = Y
		x = X
		J = base.B2i32(X != av)
		goto f
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cG == 37 {
		C = Y
		D = X
		goto d
	}
	bb = 4
	bc = l - bb
	w = j + bb
	x = bc
	J = base.B2i32(bc != 0)
	goto f
ak:
	C = j
	D = l
	goto d
af:
	Z = w
	aw = x
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	bd = cI ^ 623191333
	be = -2139062144
	if (16843008-bd|bd)&be != be {
		C = Z
		D = aw
		goto d
	}
	bf = 4
	bg = Z + bf
	ax = aw - bf
	if 3 < uint32(ax) {
		Z = bg
		aw = ax
		goto al
	}
	bh = bg
	ay = ax
	goto ag
ai:
	E = aa
	goto aj
U:
	az = j
	bl = l
	goto V
W:
	m.StepsLeft = b - 1
	Fn2876(m, c+120, c+124, 37)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	h = bn
	i = r
	goto b
X:
	aB = 0
	bp = 1
	aL = r
	aM = aB
	aN = -1
	aO = aA
	aP = bp
	aQ = bp
	aR = aB
	aS = aB
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = p
	if 9 < uint32((ab-48)&255) {
		goto am
	}
	m.StepsLeft = b - 1
	bF = Fn2872(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if 0 <= bF {
		u = r
		G = bF
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 2147483647
	m.StepsLeft = b - 1
	Fn4509(m, 8759531, c - -64)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto c
aa:
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = s - bx
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = p + bx
	m.StepsLeft = b - 1
	by = Fn2871(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	switch by + 2 {
	case 0:
		goto c
	case 1:
		goto an
	default:
		aG = r
		L = by
	}
ao:
	if l3 <= L {
		goto ap
	}
	aH = l2 + L<<4
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+8)))
	if bA == 10 {
		goto aq
	}
	bC = aH
	bD = bA
ar:
	if bD&255 != 4 {
		goto as
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 0 <= bE {
		u = aG
		G = bE
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 2147483647
	m.StepsLeft = b - 1
	Fn4509(m, 8759531, c+112)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto c
ab:
	aC = p
	aD = s
	aE = y
	aF = 1
	goto n
Z:
	if uint32(s) < 2 {
		goto S
	}
	bq = 1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aC = p + bq
	aD = s - bq
	aE = cR
	aF = t
	goto n
an:
	aG = r + 1
	L = r
	goto ao
ap:
	if L < n {
		goto at
	}
	bz = L
au:
	ao = bz
	ap = aG
	goto e
at:
	bz = n
	goto au
aq:
	bB = *(*int32)(unsafe.Add(a, uint32(aH)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+16)))
	bC = bB + 8
	bD = cT
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4509(m, 8535951, 0)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto c
am:
	u = r
	G = 0
	goto j
P:
	aL = u
	aM = 0
	aN = K
	aO = y
	aP = F
	aQ = 1
	aR = G
	aS = t
	goto i
Q:
	bK = 2
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bI - bK
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ac + bK
	m.StepsLeft = b - 1
	bL = Fn2871(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	switch bL + 2 {
	case 0:
		goto c
	case 1:
		goto av
	default:
		N = bL
		aJ = u
	}
aw:
	if l3 <= N {
		goto ax
	}
	aK = l2 + N<<4
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+8)))
	if bN == 10 {
		goto ay
	}
	bP = aK
	bQ = bN
az:
	if bQ&255 != 4 {
		goto aA
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if -2 < bR {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 2147483647
	m.StepsLeft = b - 1
	Fn4509(m, 8759379, c+80)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto c
av:
	N = u
	aJ = u + 1
	goto aw
ax:
	if N < n {
		goto aC
	}
	bM = N
aD:
	ao = bM
	ap = aJ
	goto e
aC:
	bM = n
	goto aD
ay:
	bO = *(*int32)(unsafe.Add(a, uint32(aK)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+16)))
	bP = bO + 8
	bQ = c3
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4509(m, 8535922, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto c
aB:
	ad = aJ
	z = bR
	O = K
	f = y
	k = F
	aT = 0
	v = 1
	o = G
	q = t
	goto g
R:
	aL = u
	aM = 0
	aN = K
	aO = y
	aP = F
	aQ = bS
	aR = G
	aS = t
	goto i
A:
	bU = 1
	bV = aU + bU
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bV
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = c9 - bU
	e = bV
	goto B
C:
	P = ad
	goto D
E:
	if P < n {
		goto aE
	}
	bW = P
aF:
	ao = bW
	ap = g
	goto e
aE:
	bW = n
	goto aF
F:
	m.StepsLeft = b - 1
	Fn4509(m, 8816313, 0)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto c
N:
	m.StepsLeft = b - 1
	Fn2876(m, c+120, c+124, 37)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	h = e
	i = g
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a7
	m.StepsLeft = b - 1
	Fn4509(m, 8940104, c+32)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto c
G:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if eg == 4 {
		goto aG
	}
	m.StepsLeft = b - 1
	ei = Fn4695(m, d, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	cy = ei
aH:
	m.StepsLeft = b - 1
	Fn2878(m, c+120, c+124, cy, o, base.I32_extend8_s(f), k, 1, 10571760, v)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	h = e
	i = g
	goto b
O:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if eb == 4 {
		goto aI
	}
	m.StepsLeft = b - 1
	ed = Fn4695(m, d, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cx = ed
aJ:
	m.StepsLeft = b - 1
	Fn2878(m, c+120, c+124, cx, o, base.I32_extend8_s(f), k, 4, 10571792, v)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	h = e
	i = g
	goto b
M:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if d6 == 4 {
		goto aK
	}
	m.StepsLeft = b - 1
	d8 = Fn4695(m, d, 0)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cw = d8
aL:
	m.StepsLeft = b - 1
	Fn2878(m, c+120, c+124, cw, o, base.I32_extend8_s(f), k, 4, 10571760, v)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	h = e
	i = g
	goto b
J:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if d1 == 4 {
		goto aM
	}
	m.StepsLeft = b - 1
	d3 = Fn4695(m, d, 0)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cv = d3
aN:
	m.StepsLeft = b - 1
	Fn2878(m, c+120, c+124, cv, o, base.I32_extend8_s(f), k, 3, 10571760, v)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	h = e
	i = g
	goto b
H:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dW == 4 {
		goto aO
	}
	m.StepsLeft = b - 1
	dY = Fn4695(m, d, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	cu = dY
aP:
	m.StepsLeft = b - 1
	Fn2876(m, c+120, c+124, base.I32_extend8_s(cu))
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	h = e
	i = g
	goto b
l:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dz == 5 {
		goto aQ
	}
	m.StepsLeft = b - 1
	es = Fn4706(m, d)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	al = dB
	B = es
aR:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ce
	*(*uint8)(unsafe.Add(a, uint32(c)+139)) = uint8(ce)
	if aT != 0 {
		R = 6
		goto p
	}
	if z < 54 {
		goto aS
	}
	cf = 53
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = z
	m.StepsLeft = b - 1
	Fn18325(m, 0, 8, 8467891, c+48)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	R = cf
p:
	if base.F64_ne(B, B) != 0 {
		goto aT
	}
	if base.F64_eq(base.F64_abs(B), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aU
	}
	I = al & 255
	switch I - 69 {
	case 0, 1:
		goto q
	case 2, 3:
		goto r
	default:
	}
	a1 = 0
	switch I - 101 {
	case 0, 1:
		goto q
	case 2, 3:
		goto r
	default:
		a4 = a1
		a5 = a1
		a6 = a1
	}
s:
	ct = 0
	m.StepsLeft = b - 1
	Fn2877(m, c+120, c+124, a4, o, ct, base.I32_extend8_s(f), k, a5, a6, ct, q)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	h = e
	i = g
	goto b
L:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dt == 4 {
		goto aV
	}
	m.StepsLeft = b - 1
	dv = Fn4695(m, d, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	b8 = dv
aW:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+643)) = uint8(b9)
	ai = b8
	aj = b9
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = 10
	cb = base.I32_div_u_s(ai, ca)
	dx = cb*246 + ai + 48
	*(*uint8)(unsafe.Add(a, uint32(c+aj+642))) = uint8(dx)
	aX = aj - 1
	if uint32(ai) < uint32(ca) {
		goto aY
	}
	if aj != -498 {
		ai = cb
		aj = aX
		goto aX
	}
aY:
	if k != 0 {
		goto aZ
	}
	cc = 32
a0:
	if f&255 == 48 {
		goto a1
	}
	cd = f
a2:
	ak = 0
	m.StepsLeft = b - 1
	Fn2877(m, c+120, c+124, c+aX+643, o, 0, base.I32_extend8_s(cd), k, ak-aX, ak, ak, ak)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	h = e
	i = g
	goto b
I:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dm == 4 {
		goto a3
	}
	m.StepsLeft = b - 1
	do = Fn4695(m, d, 0)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Q = do
a4:
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+643)) = uint8(dq)
	b2 = Q >> 31
	af = Q ^ b2 - b2
	ag = 498
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = 10
	b4 = base.I32_div_u_s(af, b3)
	dr = b4*246 + af + 48
	*(*uint8)(unsafe.Add(a, uint32(c+144+ag))) = uint8(dr)
	ah = ag - 1
	if uint32(af) < uint32(b3) {
		goto a6
	}
	if 2 < uint32(ag+1) {
		af = b4
		ag = ah
		goto a5
	}
a6:
	if Q < 0 {
		goto a7
	}
	if q == 0 {
		goto a8
	}
	b5 = 43
a9:
	*(*uint8)(unsafe.Add(a, uint32(c+144+ah))) = uint8(b5)
	aW = ah
ba:
	if k != 0 {
		goto bb
	}
	b6 = 32
bc:
	if f&255 == 48 {
		goto bd
	}
	b7 = f
be:
	m.StepsLeft = b - 1
	Fn2877(m, c+120, c+124, c+144+aW, o, 0, base.I32_extend8_s(b7), k, 499-aW, int32(uint32(Q)>>31), 0, q)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	h = e
	i = g
	goto b
K:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if de == 6 {
		goto bf
	}
	m.StepsLeft = b - 1
	bZ = Fn4707(m, d)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	H = bZ
	aV = bZ
bg:
	dh = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	b0 = 0
	m.StepsLeft = b - 1
	Fn2877(m, c+120, c+124, aV+16, o, z, base.I32_extend8_s(f), k, dh, b0, v, b0)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if H == 0 {
		h = e
		i = g
		goto b
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if dj&64 != 0 {
		h = e
		i = g
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(H)))
	b1 = dk - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = b1
	if b1 != 0 {
		h = e
		i = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, H)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	h = e
	i = g
	goto b
bf:
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	H = 0
	aV = df
	goto bg
a3:
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = dn
	goto a4
a7:
	b5 = 45
	goto a9
a8:
	aW = ah + 1
	goto ba
bb:
	b6 = f
	goto bc
bd:
	b7 = b6
	goto be
aV:
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	b8 = du
	goto aW
aZ:
	cc = f
	goto a0
a1:
	cd = cc
	goto a2
aQ:
	er = *(*float64)(unsafe.Add(a, uint32(d)))
	al = ae
	B = er
	goto aR
aS:
	R = z
	goto p
aT:
	cg = 3
	aY = 0
	m.StepsLeft = b - 1
	Fn2877(m, c+120, c+124, 8806638, cg, aY, base.I32_extend8_s(f), k, cg, aY, aY, q)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	h = e
	i = g
	goto b
aU:
	aZ = base.F64_lt(B, float64(0))
	if aZ != 0 {
		goto bh
	}
	ch = 8818618
bi:
	if aZ != 0 {
		goto bj
	}
	a0 = 3
bk:
	ci = 0
	m.StepsLeft = b - 1
	Fn2877(m, c+120, c+124, ch, a0, ci, base.I32_extend8_s(f), k, a0, aZ, ci, q)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	h = e
	i = g
	goto b
bh:
	ch = 8818617
	goto bi
bj:
	a0 = 4
	goto bk
k:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = an
	a4 = a2
	a5 = an
	a6 = a3
	goto s
r:
	cn = 1
	if uint32(R) <= uint32(cn) {
		goto bl
	}
	co = R
bm:
	if al&223 == 71 {
		goto bn
	}
	cp = 46
bo:
	if uint32(I) < 73 {
		goto bp
	}
	cq = 101
bq:
	m.StepsLeft = b - 1
	cr = Fn311(m, B, co, base.I32_extend8_s(cp), cq, ar)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+139)) = uint8(dR)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if cs == 45 {
		goto br
	}
	if q == 0 {
		am = cr
		goto t
	}
	dT = 43
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(dT)
	am = c + 144
t:
	m.StepsLeft = b - 1
	dU = Fn18585(m, am)
	a = m.M
	b = m.StepsLeft
	a2 = am
	a3 = base.B2i32(cs == 45)
	an = dU
	goto k
q:
	dF = base.B2i32(I == 102)
	if I == 102 {
		goto bs
	}
	cj = al
bt:
	if I == 102 {
		goto bu
	}
	ck = 46
bv:
	m.StepsLeft = b - 1
	dI = Fn880(m, base.I32_extend8_s(cj), B, 0, R, base.I32_extend8_s(ck), c+139, ar, c+140)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+139)))
	if dK == 1 {
		goto bw
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if q == 0 {
		goto bx
	}
	dN = 43
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(dN)
	a2 = c + 144
	a3 = 0
	an = cm + 1
	goto k
bs:
	cj = 70
	goto bt
bu:
	dG = *(*int32)(unsafe.Add(a, _consts[4]))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	ck = dH
	goto bv
bw:
	dL = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(dL)
	cl = 1
	dM = *(*int32)(unsafe.Add(a, uint32(c)+140))
	a2 = c + 144
	a3 = cl
	an = dM + cl
	goto k
bx:
	a4 = dI
	a5 = cm
	a6 = 0
	goto s
bl:
	co = cn
	goto bm
bn:
	dO = *(*int32)(unsafe.Add(a, _consts[4]))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	cp = dP
	goto bo
bp:
	cq = 69
	goto bq
br:
	dS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+139)) = uint8(dS)
	am = ar
	goto t
aO:
	dX = *(*int32)(unsafe.Add(a, uint32(d)))
	cu = dX
	goto aP
aM:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	cv = d2
	goto aN
aK:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	cw = d7
	goto aL
aI:
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	cx = ec
	goto aJ
aG:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	cy = eh
	goto aH
}
func Fn7610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aG, d, b, k, aH, L, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, N, aU, s, aV, aW, aX, aY, aZ, a0, a1, a2, O, a3, f int32
	var a4, P, Q, a5, R, w, x, a6, S, y, T, U, V, z, W, t int32
	var X, a7, Y, Z, A, aa, a8, ab, B, a9, C, ba, o, bb, bc, bd int32
	var ac, be, ad, ae, bf, bg, bh, bi, af, bj, bk, bl, ag, bm, bn, bo int32
	var D, bp, bq, br, bs, h, bt, ah, p, E, bu, bv, bw, l, bx, ai int32
	var u, by, bz, bA, aj, ak, bB, al, bC, am, i, bD, an, ao, ap, q int32
	var F, bE, bF, bG, g, r, bH, bI, aq, G, bJ, ar, bK, bL, H, v int32
	var bM, bN, bO, bP, bQ, as, j, bR, at, I, J, bS, bT, bU, n, bV int32
	var au, bW, av, bX, bY, bZ, b0, aw, b1, ax, ay, b2, az, b3, b4, b5 int32
	var aA, b6, b7, b8, aB, aC, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, aD, cn, co, cp, aE, aF, cq, e int32
	var K, cr, cs int64
	aG = m.G0
	d = aG - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = 1
	switch l0 - k {
	case 0:
		goto d
	default:
		e = k
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 14:
		goto y
	}
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return e
y:
	if b == 0 {
		e = k
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+140))
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.StepsLeft = c - 1
	Fn11740(m, co, 8993003, 0)
	a = m.M
	c = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	if aD == aE {
		e = k
		goto b
	}
	m.StepsLeft = c - 1
	aF = Fn6295(m, aD)
	a = m.M
	c = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aF
	e = base.B2i32(aF != 0)
	goto b
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aB == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if aC == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	b9 = m.T0[aC].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		goto c
	}
	e = 0
	goto b
x:
	s = b + 104
	m.StepsLeft = c - 1
	aV = Fn8573(m, 13260788, 8889492)
	a = m.M
	c = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aX&1048832 != 256 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aY
	cr = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(s))) = cs
	O = 1
z:
	if O == 0 {
		goto A
	}
B:
	m.StepsLeft = c - 1
	f = Fn7451(m, b, 770, d+8)
	a = m.M
	c = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	if f != 0 {
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bh == -1 {
		goto f
	}
D:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi | 128
f:
	m.StepsLeft = c - 1
	af = Fn7451(m, b, 90, d+8)
	a = m.M
	c = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	if af != 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bk == -1 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl | 128
g:
	m.StepsLeft = c - 1
	ag = Fn7451(m, b, 88, d+8)
	a = m.M
	c = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	if ag != 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bn == -1 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo | 128
h:
	m.StepsLeft = c - 1
	D = Fn7451(m, b, 140, d+8)
	a = m.M
	c = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	if D == 0 {
		goto E
	}
F:
	if D == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if br != 0 {
		goto i
	}
G:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs | 128
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h == 0 {
		goto H
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = bt
I:
	if ah <= 0 {
		goto j
	}
	p = 0
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = 0
	if base.B2i32(h == E)|base.B2i32(p < E) != 0 {
		l = E
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if bu <= p {
		l = 0
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+p<<2)))
	l = bw
k:
	if l == 0 {
		goto K
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = bx
L:
	m.StepsLeft = c - 1
	u = Fn6568(m, ai)
	a = m.M
	c = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if u == 857 {
		goto M
	}
N:
	if l == 0 {
		goto O
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = base.B2i32(0 < bA)
P:
	ak = 0
	if base.B2i32(aj == ak)|base.B2i32(u == 90)|(base.B2i32(u == 140)|base.B2i32(u == 770)) == ak {
		goto Q
	}
	al = p + 1
	if h == 0 {
		goto R
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	am = bC
S:
	if al < am {
		p = al
		goto J
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i == 0 {
		goto T
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	an = bD
U:
	if an <= 0 {
		goto l
	}
	ao = 0
	ap = ao
	q = ao
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	F = 0
	if base.B2i32(i == F)|base.B2i32(q < F) != 0 {
		g = F
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if bE <= q {
		g = 0
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+q<<2)))
	g = bG
m:
	m.StepsLeft = c - 1
	r = Fn7456(m, g, 771, d+12)
	a = m.M
	c = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if r == 0 {
		goto W
	}
X:
	if r != 0 {
		goto Y
	}
	H = ap
Z:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	m.StepsLeft = c - 1
	v = Fn7456(m, g, 141, d+12)
	a = m.M
	c = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if v == 0 {
		goto aa
	}
ab:
	if v != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = -1
ad:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	j = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if j == as {
		goto ae
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	at = bR
af:
	if at <= 0 {
		goto n
	}
ag:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = 0
	if base.B2i32(j == J)|base.B2i32(I < J) != 0 {
		n = J
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	if bS <= I {
		n = 0
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+I<<2)))
	n = bU
o:
	if n == 0 {
		goto ah
	}
	bV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	au = base.B2i32(0 < bV)
ai:
	if au == 0 {
		goto p
	}
	if n == 0 {
		goto aj
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	av = bW
ak:
	m.StepsLeft = c - 1
	bX = Fn6568(m, av)
	a = m.M
	c = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 771 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bZ | 512
n:
	ay = q + 1
	if i == 0 {
		goto al
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	az = b2
am:
	if ay < az {
		ap = H
		q = ay
		goto V
	}
l:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aA = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if aA == 0 {
		goto q
	}
	m.StepsLeft = c - 1
	b6 = m.T0[aA].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		goto q
	}
	e = 0
	goto b
d:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 32895
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = K
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	e = k
	goto b
w:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	L = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if L == 0 {
		goto an
	}
	m.StepsLeft = c - 1
	aI = m.T0[L].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = 0
		goto b
	}
an:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	Fn7423(m, aK)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	m.StepsLeft = c - 1
	Fn7789(m, aM)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m.StepsLeft = c - 1
	Fn6418(m, aO)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m.StepsLeft = c - 1
	Fn6418(m, aQ)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	m.StepsLeft = c - 1
	Fn6264(m, aS, 3547)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		goto d
	}
a:
	m.StepsLeft = c
	return 0
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.StepsLeft = c - 1
	a1 = Fn7842(m, 13238600, 13260788, b, s, 0, aZ, a0)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	O = a1
	goto z
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3 | 1048576
	goto B
C:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Q = P | 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a5 <= 0 {
		goto ao
	}
	R = P | 5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	w = R
	x = 1
ap:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < a6 {
		goto aq
	}
	y = w
	T = x
ar:
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	V = base.B2i32(0 < U)
	if 0 < U {
		goto as
	}
	z = y
at:
	W = T + V
	if 1 < uint32(W) {
		goto au
	}
	t = z
av:
	X = 0
	if base.B2i32(V == X)&base.B2i32(uint32(W) < 2) == X {
		goto aw
	}
ax:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 0 < a7 {
		goto ay
	}
	Z = t
az:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A != 0 {
		goto aA
	}
aB:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		ae = 1
		goto aC
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if bb == 1 {
		goto aD
	}
	ad = 1
aE:
	ae = ad
aC:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bf != 1 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if bg != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 3
r:
	if ae == 0 {
		goto D
	}
	goto f
ao:
	w = Q
	x = 0
	goto ap
aq:
	S = w | 8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	y = S
	T = x + 1
	goto ar
as:
	z = y | 16
	goto at
au:
	t = z | 2
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto ax
ay:
	Y = t | 32
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	Z = Y
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z | 64
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	if aa <= 0 {
		goto aF
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	if aa == 1 {
		C = B
		goto s
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	C = a9<<8 | B
s:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C & 32895
	goto aB
aF:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	C = a8
	goto s
aD:
	bc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = c - 1
	Fn6858(m, bc)
	a = m.M
	c = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	ac = Fn7793(m, o, ba)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ac
	ad = base.B2i32(ac != 0)
	goto aE
E:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bq != -1 {
		goto G
	}
	goto F
H:
	ah = -1
	goto I
K:
	ai = 0
	goto L
M:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz | 4096
	goto N
O:
	aj = 0
	goto P
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB | 512
	goto j
R:
	am = -1
	goto S
T:
	an = -1
	goto U
t:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4 | 128
	goto l
aG:
	m.StepsLeft = c - 1
	Fn8474(m, r)
	a = m.M
	c = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	e = 0
	goto b
W:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bI != -1 {
		goto t
	}
	goto X
u:
	goto aG
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq == 0 {
		goto aH
	}
	ar = aq
aI:
	m.StepsLeft = c - 1
	bK = Fn6261(m, ar, r)
	a = m.M
	c = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		goto u
	}
	H = r
	goto Z
aH:
	m.StepsLeft = c - 1
	G = Fn6253(m, 0)
	a = m.M
	c = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	if G == 0 {
		goto u
	}
	ar = G
	goto aI
aa:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bN != -1 {
		goto t
	}
	goto ab
ac:
	m.StepsLeft = c - 1
	bO = Fn6630(m, v)
	a = m.M
	c = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bO
	m.StepsLeft = c - 1
	Fn6418(m, v)
	a = m.M
	c = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ad
ae:
	at = -1
	goto af
p:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw
	if j == 0 {
		goto aJ
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = b1
aK:
	if aw < ax {
		goto ag
	}
	goto n
ah:
	au = 0
	goto ai
aj:
	av = 0
	goto ak
aJ:
	ax = -1
	goto aK
al:
	az = -1
	goto am
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8 | 256
	e = 1
	goto b
c:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	Fn7423(m, cb)
	a = m.M
	c = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	m.StepsLeft = c - 1
	Fn7789(m, cd)
	a = m.M
	c = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m.StepsLeft = c - 1
	Fn6418(m, cf)
	a = m.M
	c = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m.StepsLeft = c - 1
	Fn6418(m, ch)
	a = m.M
	c = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	m.StepsLeft = c - 1
	Fn6264(m, cj, 3547)
	a = m.M
	c = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.StepsLeft = c - 1
	Fn11740(m, cl, 8993003, 0)
	a = m.M
	c = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	e = k
	goto b
}
func Fn7668(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ek, el, em, en, eo, p, bN, bO, aJ, O, ep, h, aK, bP, eq int32
	var q, bQ, bR, bS, bT, aa, aL, er, es, et, aw, eu, ev, ew, ex, bU int32
	var bV, P, Q, bW, bX, ab, aM, ey, ez, eA, ax, bY, eB, bZ, eC, eD int32
	var b0, aN, b1, aO, aP, b2, b3, aQ, aR, b4, ac, aS, s, eE, ay, eF int32
	var eG, eH, eI, aT, eJ, eK, eL, x, K, aU, aV, aW, eM, eN, eO, L int32
	var aX, eP, aY, eQ, b5, eR, eS, aZ, b6, eT, b7, a0, a1, b8, b9, a2 int32
	var eU, ca, a3, a4, cb, cc, cd, N, a5, ce, eV, cf, cg, E, f, g int32
	var ch, eW, F, ci, G, eX, t, eY, R, eZ, cj, e0, ck, ad, a6, a7 int32
	var e1, e2, e3, ae, cl, e4, cm, cn, af, co, a8, a9, e5, e6, e7, az int32
	var aA, ag, e8, e9, cp, fa, cq, cr, ba, fb, cs, fc, fd, fe, ct, cu int32
	var ah, bb, bc, ff, fg, fh, aB, bd, fi, cv, fj, fk, fl, cw, cx, cy int32
	var cz, fm, cA, aC, fn, fo, be, cB, cC, fp, cD, cE, fq, fr, cF, cG int32
	var fs, cH, ft, cI, fu, cJ, ai, bf, bg, fv, fw, fx, u, fy, cK, fz int32
	var fA, cL, fB, fC, S, fD, fE, fF, fG, fH, fI, fJ, y, fK, cM, fL int32
	var cN, aj, bh, fM, fN, fO, T, cO, cP, fP, cQ, ak, bi, bj, fQ, fR int32
	var fS, al, fT, fU, cR, bk, fV, cS, fW, fX, fY, cT, cU, cV, cW, fZ int32
	var cX, cY, cZ, f0, c0, f1, U, f2, f3, f4, f5, f6, f7, c1, f8, c2 int32
	var c3, c4, f9, c5, c6, ga, gb, gc, gd, v, ge, bl, bm, z, bn, gf int32
	var gg, gh, am, gi, gj, c7, gk, gl, c8, bo, gm, c9, da, gn, db, dc int32
	var dd, an, w, gp, bp, bq, A, br, gq, gr, gs, ao, gt, de, gu, gv int32
	var df, bs, gw, dg, dh, gx, di, dj, dk, aD, dl, aE, gy, bt, gz, gA int32
	var gB, gC, dm, dn, do, dp, H, dq, d, dr, e, o, ds, I, dt, ap int32
	var bu, du, bv, gD, dv, dw, gE, gF, gG, gH, gI, J, gJ, gK, V, dx int32
	var dy, dz, gL, dA, aq, bw, bx, gM, gN, gO, ar, gP, dB, by, gQ, dC int32
	var gR, gS, gT, gU, gV, gW, gX, dD, dE, gY, dF, dG, gZ, dH, dI, W int32
	var g0, bz, g1, dJ, g2, g3, aF, g4, dK, as, bA, g5, g6, g7, bB, g8 int32
	var g9, dL, ha, dM, hb, dN, at, bC, hc, hd, he, aG, hf, X, bD, hg int32
	var bE, hh, hi, hj, aH, dO, hk, hl, au, hm, hn, ho, hp, dP, hq, hr int32
	var Y, dQ, bF, hs, bG, dR, ht, hu, dS, hv, hw, bH, dT, hx, hy, dU int32
	var hz, dV, hA, hB, r, hC, hD, dW, hE, bI, hF, dX, dY, dZ, d0, d1 int32
	var hG, i, j, k, l, hH, d2, d3, d4, d5, hI, c, B, C, D, hJ int32
	var bJ, d6, d7, hK, d8, Z, d9, bK, bL, hL, hM, hN, aI, hO, ea, eb int32
	var hP, hQ, hR, bM, ec, ed, hS, ee, hT, hU, hV, hW, hX, ef, hY, hZ int32
	var h0, av, eg, eh, h1, h2, ei, h3, h4, h5, ej, h6 int32
	_ = eu
	n = 0
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ek != 0 {
		av = 1
		goto e
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if el == 0 {
		goto i
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	en = Fn6261(m, em, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en != 0 {
		goto i
	}
	eg = l0
	eh = 524303
U:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8406227)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	ei = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, eh, ei, ei)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eg)+96)) = 17
	m.StepsLeft = b
	return -1
j:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8406227)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	ej = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 786691, ej, ej)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return av
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+40))
	aJ = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	O = 0
	ep = m.G0
	h = ep - 16
	m.G0 = h
	aK = l0 + 84
	*(*int32)(unsafe.Add(a, uint32(aK))) = O
	bP = l0 + 88
	*(*int32)(unsafe.Add(a, uint32(bP))) = O
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	if p == O {
		goto V
	}
	eq = *(*int32)(unsafe.Add(a, uint32(p)))
	q = eq
W:
	if q <= 0 {
		c = l0
		B = O
		C = h
		D = n
		goto d
	}
	if q != 1 {
		goto X
	}
	ce = n
Y:
	m.StepsLeft = b - 1
	Fn7637(m, ce)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	dY = l0
	dZ = h
	d0 = n
Z:
	c = dY
	B = 1
	C = dZ
	D = d0
d:
	m.G0 = C + 16
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if hJ != 0 {
		goto aa
	}
ab:
	switch B + 2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		eg = c
		eh = 524299
		goto U
	case 3:
		goto ae
	default:
		goto j
	}
a:
	m.StepsLeft = b
	return 0
V:
	q = -1
	goto W
k:
	m.StepsLeft = b - 1
	Fn7637(m, d3)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	c = d2
	B = -2
	C = d4
	D = d5
	goto d
b:
	m.StepsLeft = b - 1
	Fn7637(m, j)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	c = i
	B = 0
	C = k
	D = l
	goto d
l:
	m.StepsLeft = b - 1
	Fn7627(m, d1)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	i = E
	j = g
	k = F
	l = G
	goto b
c:
	if o+12 == J {
		goto af
	}
ag:
	if r != 0 {
		i = H
		j = d
		k = o
		l = I
		goto b
	}
	if ds != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(dt))) = d
	dY = H
	dZ = o
	d0 = I
	goto Z
m:
	r = 0
	goto c
aj:
	hB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = hB | 2
	goto m
ak:
	m.StepsLeft = b - 1
	Fn7627(m, aT)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	i = l0
	j = s
	k = h
	l = n
	goto b
n:
	cf = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if cg < 2 {
		goto al
	}
	E = l0
	f = cf
	g = N
	ch = 1
	eW = bO
	F = h
	ci = a5
	G = n
	eX = aK
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = f + 16
	eY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	R = Fn7635(m, eY)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if cj == 0 {
		goto an
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = e0
ao:
	if 0 < ck {
		goto ap
	}
aq:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	if ft&2 != 0 {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cI == 0 {
		goto ar
	}
	fu = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = fu
as:
	if 0 < cJ {
		goto at
	}
au:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c6 == 0 {
		goto o
	}
	ga = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	gb = Fn7626(m, t, ga, c6, g, 0)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if gb == 0 {
		i = E
		j = g
		k = F
		l = G
		goto b
	}
o:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	if gd&4 == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if v == 0 {
		goto av
	}
	ge = *(*int32)(unsafe.Add(a, uint32(v)))
	bl = ge
aw:
	if bl <= 0 {
		goto p
	}
	bm = bl + 1
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = bm - 2
	bn = 0
	if base.B2i32(v == bn)|base.B2i32(z < bn) != 0 {
		am = bn
		goto q
	}
	gf = *(*int32)(unsafe.Add(a, uint32(v)))
	if gf <= z {
		am = 0
		goto q
	}
	gg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+z<<2)))
	am = gh
q:
	gi = *(*int32)(unsafe.Add(a, uint32(am)))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if gj&3 != 0 {
		goto ay
	}
az:
	dc = 1
	dd = bm - dc
	if uint32(dc) < uint32(dd) {
		bm = dd
		goto ax
	}
p:
	an = t
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(an-12)))
	if w == 0 {
		goto aA
	}
	gp = *(*int32)(unsafe.Add(a, uint32(w)))
	bp = gp
aB:
	if 0 < bp {
		goto aC
	}
aD:
	aD = an - 16
	dl = an - 8
	aE = *(*int32)(unsafe.Add(a, uint32(dl)))
	if aE != 0 {
		goto aE
	}
aF:
	gB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aD != gB {
		an = aD
		goto r
	}
	m.StepsLeft = b - 1
	Fn7637(m, g)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	if ci != 0 {
		goto aG
	}
	dm = 1
aH:
	c = E
	B = dm
	C = F
	D = G
	goto d
aI:
	*(*int32)(unsafe.Add(a, uint32(bP))) = 1
	if ac&2 != 0 {
		d2 = l0
		d3 = N
		d4 = h
		d5 = n
		goto k
	}
	goto n
X:
	if aJ&1024 != 0 {
		goto aJ
	}
	bQ = q
aK:
	if aJ&512 != 0 {
		goto aL
	}
	bR = q
aM:
	if aJ&256 != 0 {
		goto aN
	}
	bS = q
aO:
	bT = q - 1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = bT - 1
	aL = 0
	if base.B2i32(p == aL)|base.B2i32(aa < aL) != 0 {
		aw = aL
		goto s
	}
	er = *(*int32)(unsafe.Add(a, uint32(p)))
	if er <= aa {
		aw = 0
		goto s
	}
	es = *(*int32)(unsafe.Add(a, uint32(p)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es+aa<<2)))
	aw = et
s:
	m.StepsLeft = b - 1
	eu = Fn7916(m, aw, -1, 0)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ew = Fn7635(m, aw)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew == 0 {
		c = l0
		B = O
		C = h
		D = n
		goto d
	}
	if 0 < aa {
		bT = aa
		goto aP
	}
	bU = 1
	bV = q - bU
	P = bU
	Q = bS
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = 0
	if P&2 != 0 {
		goto aR
	}
	bX = bW
aS:
	if bX == 0 {
		goto aT
	}
	aR = P
	b4 = Q
aU:
	if b4 != 0 {
		goto aV
	}
	ac = aR | 4
aW:
	if ac&1 != 0 {
		goto aX
	}
	N = 0
aY:
	a5 = ac & 4
	if a5 != 0 {
		goto aI
	}
	if ac&2 == 0 {
		goto n
	}
	ce = N
	goto Y
aJ:
	bQ = 0
	goto aK
aL:
	bR = 0
	goto aM
aN:
	bS = 0
	goto aO
aR:
	bX = base.B2i32(Q <= bW)
	goto aS
aT:
	ab = bV - 1
	aM = 0
	if base.B2i32(p == aM)|base.B2i32(ab < aM) != 0 {
		ax = aM
		goto t
	}
	ey = *(*int32)(unsafe.Add(a, uint32(p)))
	if ey <= ab {
		ax = 0
		goto t
	}
	ez = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez+ab<<2)))
	ax = eA
t:
	m.StepsLeft = b - 1
	bY = Fn7923(m, ax)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if bY&2048 != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	bZ = Fn7635(m, ax)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if P&1 != 0 {
		goto a0
	}
	aN = P
a1:
	if 0 < Q {
		goto a2
	}
	aQ = Q
a3:
	if 0 < ab {
		bV = ab
		P = aN
		Q = aQ
		goto aQ
	}
	aR = aN
	b4 = aQ
	goto aU
aZ:
	c = l0
	B = -1
	C = h
	D = n
	goto d
a0:
	eD = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if eD != 0 {
		goto a4
	}
	b0 = 2
a5:
	aN = b0
	goto a1
a4:
	b0 = P
	goto a5
a2:
	b1 = 1
	aO = Q + int32(uint32(bY)>>5)&b1 - b1
	aP = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	if aP < aO {
		goto a6
	}
	b2 = aO
a7:
	if aP < 0 {
		goto a8
	}
	b3 = b2
a9:
	aQ = b3
	goto a3
a6:
	b2 = aP
	goto a7
a8:
	b3 = aO
	goto a9
aV:
	ac = aR
	goto aW
aX:
	aS = 0
	m.StepsLeft = b - 1
	s = Fn11737(m, 32, 8993003, aS)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if s == 0 {
		c = l0
		B = aS
		C = h
		D = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1000
	m.StepsLeft = b - 1
	ay = Fn11737(m, q<<4, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ay
	if ay == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	m.StepsLeft = b - 1
	eH = Fn6558(m, 746)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn7628(m, 0, eH, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if aT == 0 {
		i = l0
		j = s
		k = h
		l = n
		goto b
	}
	m.StepsLeft = b - 1
	eK = Fn7626(m, ay, aT, 0, s, 1)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if eK == 0 {
		goto ak
	}
	x = ay + 28
	K = q - 2
	aU = bQ
	aV = bR
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = 0
	if base.B2i32(p == aW)|base.B2i32(K < aW) != 0 {
		L = aW
		goto u
	}
	eM = *(*int32)(unsafe.Add(a, uint32(p)))
	if eM <= K {
		L = 0
		goto u
	}
	eN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(eN+K<<2)))
	L = eO
u:
	m.StepsLeft = b - 1
	aX = Fn7923(m, L)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aY = Fn7635(m, L)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(L)+112))
	*(*int32)(unsafe.Add(a, uint32(L)+112)) = b5 + 1
	if base.B2i32(0 < b5) == 0 {
		i = l0
		j = s
		k = h
		l = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x-12))) = L
	eR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if eR == 0 {
		goto bc
	}
bd:
	if aV == 0 {
		goto be
	}
	b7 = 1
	a0 = aV + int32(uint32(aX)>>5)&b7 - b7
	a1 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if a1 < a0 {
		goto bf
	}
	b8 = a0
bg:
	if a1 < 0 {
		goto bh
	}
	b9 = b8
bi:
	a2 = b9
v:
	if aU == 0 {
		goto bj
	}
	ca = 1
	a3 = aU + int32(uint32(aX)>>5)&ca - ca
	a4 = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	if a4 < a3 {
		goto bk
	}
	cb = a3
bl:
	if a4 < 0 {
		goto bm
	}
	cc = cb
bn:
	cd = cc
bo:
	if 0 < K {
		x = x + 16
		K = K - 1
		aU = cd
		aV = a2
		goto bb
	}
	N = s
	goto aY
ba:
	m.StepsLeft = b - 1
	Fn11740(m, s, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	c = l0
	B = aS
	C = h
	D = n
	goto d
bc:
	eS = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = eS | 512
	goto bd
be:
	aZ = 0
	if aX&32 != 0 {
		goto bp
	}
	b6 = aZ
bq:
	if b6 != 0 {
		a2 = aZ
		goto v
	}
	eT = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = eT | 512
	a2 = aZ
	goto v
bp:
	b6 = K
	goto bq
bf:
	b8 = a1
	goto bg
bh:
	b9 = a0
	goto bi
bj:
	eU = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = eU | 1024
	cd = 0
	goto bo
bk:
	cb = a4
	goto bl
bm:
	cc = a3
	goto bn
w:
	ap = d + 20
	bu = *(*int32)(unsafe.Add(a, uint32(dq+dr<<4-8)))
	if bu == 0 {
		J = ap
		goto x
	}
	du = *(*int32)(unsafe.Add(a, uint32(ap)))
	if du == 0 {
		goto br
	}
	dv = du
bs:
	dw = o + 12
	m.StepsLeft = b - 1
	gE = Fn6258(m, dv, bu)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if 0 <= gE {
		J = dw
		goto x
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	gH = Fn6261(m, gG, bu)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	if gH == 0 {
		i = H
		j = d
		k = o
		l = I
		goto b
	}
	J = dw
x:
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if gJ < 2 {
		goto y
	}
	gK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = gK
	dx = 1
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if dy == 0 {
		goto y
	}
	dz = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if dz == 0 {
		goto bu
	}
	gL = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = gL
bv:
	if 0 < dA {
		goto bw
	}
bx:
	dG = dx + 1
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dG < gZ {
		V = V + 16
		dx = dG
		goto bt
	}
y:
	dH = o + 12
	if dH == J {
		goto by
	}
	dI = ap
bz:
	W = *(*int32)(unsafe.Add(a, uint32(dI)))
	m.StepsLeft = b - 1
	Fn6268(m, W)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	bz = 0
	if e == bz {
		goto bA
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(e)))
	dJ = g1
bB:
	if dJ <= 0 {
		r = bz
		goto c
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(g2+g3<<4-8)))
	if e == 0 {
		goto bC
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(e)))
	dK = g4
bD:
	if 0 < dK {
		goto bE
	}
bF:
	if e == 0 {
		goto bG
	}
	hb = *(*int32)(unsafe.Add(a, uint32(e)))
	dN = hb
bH:
	if dN <= 0 {
		r = bz
		goto c
	}
	at = 0
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = 0
	if base.B2i32(e == bC)|base.B2i32(at < bC) != 0 {
		aG = bC
		goto z
	}
	hc = *(*int32)(unsafe.Add(a, uint32(e)))
	if hc <= at {
		aG = 0
		goto z
	}
	hd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	he = *(*int32)(unsafe.Add(a, uint32(hd+at<<2)))
	aG = he
z:
	hf = m.G0
	X = hf - 32
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = X + 16
	m.StepsLeft = b - 1
	bD = Fn6258(m, W, X+4)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	bE = 0
	if base.B2i32(W == bE)|base.B2i32(bD < bE) != 0 {
		aH = bE
		goto A
	}
	hh = *(*int32)(unsafe.Add(a, uint32(W)))
	if hh <= bD {
		aH = 0
		goto A
	}
	hi = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(hi+bD<<2)))
	aH = hj
A:
	m.G0 = X + 32
	if aH != 0 {
		Y = aH
		goto B
	}
	if aF == 0 {
		goto C
	}
	dO = 1
	hk = *(*int32)(unsafe.Add(a, uint32(aF)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	m.StepsLeft = b - 1
	au = Fn7628(m, 0, aG, hl&16)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	if au == 0 {
		r = dO
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 12
	hn = *(*int32)(unsafe.Add(a, uint32(aF)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+8))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m.StepsLeft = b - 1
	dP = Fn7626(m, 0, au, hp, d, 1)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	if dP != 0 {
		Y = dP
		goto B
	}
	m.StepsLeft = b - 1
	Fn7627(m, au)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	r = dO
	goto c
al:
	H = l0
	dq = cf
	d = N
	dr = cg
	e = bO
	o = h
	ds = a5
	I = n
	dt = aK
	goto w
bJ:
	H = E
	dq = dn
	d = g
	dr = dp
	e = eW
	o = F
	ds = ci
	I = G
	dt = eX
	goto w
an:
	ck = -1
	goto ao
ap:
	ad = 0
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a7 = 0
	if base.B2i32(a6 == a7)|base.B2i32(ad < a7) != 0 {
		ae = a7
		goto D
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if e1 <= ad {
		ae = 0
		goto D
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2+ad<<2)))
	ae = e3
D:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cl == 0 {
		goto bL
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = e4
bM:
	if 0 < cm {
		goto bN
	}
bO:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cE == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	fq = Fn7626(m, t, ae, cE, g, 0)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if fq == 0 {
		i = E
		j = g
		k = F
		l = G
		goto b
	}
E:
	cF = ad + 1
	cG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if cG == 0 {
		goto bP
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = fs
bQ:
	if cF < cH {
		ad = cF
		goto bK
	}
	goto aq
bL:
	cm = -1
	goto bM
bN:
	cn = 0
	af = cn
	co = cn
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = 0
	if base.B2i32(a8 == a9)|base.B2i32(af < a9) != 0 {
		az = a9
		goto F
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if e5 <= af {
		az = 0
		goto F
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+af<<2)))
	az = e7
F:
	aA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(az)))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if e8&4 != 0 {
		goto G
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if e9&3 == 0 {
		goto G
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cp == 0 {
		goto bS
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = fa
bT:
	if 0 < cq {
		goto bU
	}
	aC = 0
g:
	if aC != 0 {
		goto bV
	}
	be = co
bW:
	cB = af + 1
	cC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cC == 0 {
		goto bX
	}
	fp = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = fp
bY:
	if cB < cD {
		af = cB
		co = be
		goto bR
	}
	if be != 0 {
		goto E
	}
	goto bO
bU:
	ah = 0
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	bc = 0
	if base.B2i32(bb == bc)|base.B2i32(ah < bc) != 0 {
		aB = bc
		goto H
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bb)))
	if ff <= ah {
		aB = 0
		goto H
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(fg+ah<<2)))
	aB = fh
H:
	bd = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	cv = bd - fi
	if cv != 0 {
		goto b0
	}
	if bd == 0 {
		goto b1
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	m.StepsLeft = b - 1
	fl = Fn18572(m, fj, fk, bd)
	a = m.M
	b = m.StepsLeft
	cw = fl
b2:
	cx = cw
b3:
	if cx == 0 {
		goto b4
	}
	cy = ah + 1
	cz = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cz == 0 {
		goto b5
	}
	fm = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = fm
b6:
	if cy < cA {
		ah = cy
		goto bZ
	}
	aC = 0
	goto g
G:
	cr = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	cs = ba - fb
	if cs != 0 {
		goto b7
	}
	if ba == 0 {
		goto b8
	}
	fc = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	m.StepsLeft = b - 1
	fe = Fn18572(m, fc, fd, ba)
	a = m.M
	b = m.StepsLeft
	ct = fe
b9:
	cu = ct
ca:
	aC = base.B2i32(cu == 0)
	goto g
bS:
	cq = -1
	goto bT
b7:
	ct = cs
	goto b9
b8:
	cu = 0
	goto ca
b4:
	aC = 1
	goto g
b0:
	cw = cv
	goto b2
b1:
	cx = 0
	goto b3
b5:
	cA = -1
	goto b6
bV:
	m.StepsLeft = b - 1
	fn = Fn7626(m, t, ae, az, g, 0)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if fn == 0 {
		i = E
		j = g
		k = F
		l = G
		goto b
	}
	be = 1
	goto bW
bX:
	cD = -1
	goto bY
bP:
	cH = -1
	goto bQ
ar:
	cJ = -1
	goto as
at:
	ai = 0
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = 0
	if base.B2i32(bf == bg)|base.B2i32(ai < bg) != 0 {
		u = bg
		goto I
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if fv <= ai {
		u = 0
		goto I
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(fw+ai<<2)))
	u = fx
I:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if fy&4 == 0 {
		goto cc
	}
cd:
	fA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if fA != 0 {
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	fB = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.StepsLeft = b - 1
	S = Fn7628(m, 0, fB, fC&16)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if S == 0 {
		i = E
		j = g
		k = F
		l = G
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(R)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = fG | 4
	m.StepsLeft = b - 1
	fH = Fn7626(m, t, S, u, g, 1)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if fH == 0 {
		d1 = S
		goto l
	}
f:
	c3 = ai + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if c4 == 0 {
		goto ce
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = f9
cf:
	if c3 < c5 {
		ai = c3
		goto cb
	}
	goto au
cg:
	fJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	y = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	if y == 0 {
		goto ch
	}
	fK = *(*int32)(unsafe.Add(a, uint32(y)))
	cM = fK
ci:
	if fJ == cM {
		goto f
	}
	if y == 0 {
		goto cj
	}
	fL = *(*int32)(unsafe.Add(a, uint32(y)))
	cN = fL
ck:
	if cN <= 0 {
		goto f
	}
	aj = 0
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 0
	if base.B2i32(y == bh)|base.B2i32(aj < bh) != 0 {
		T = bh
		goto J
	}
	fM = *(*int32)(unsafe.Add(a, uint32(y)))
	if fM <= aj {
		T = 0
		goto J
	}
	fN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(fN+aj<<2)))
	T = fO
J:
	cO = 0
	cP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cP == cO {
		goto cm
	}
	fP = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = fP
cn:
	if 0 < cQ {
		goto co
	}
cp:
	cY = 0
cq:
	if cY == 0 {
		goto cr
	}
cs:
	c1 = aj + 1
	if y == 0 {
		goto ct
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(y)))
	c2 = f8
cu:
	if c1 < c2 {
		aj = c1
		goto cl
	}
	goto f
cc:
	cK = *(*int32)(unsafe.Add(a, uint32(u)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if fz&1 != 0 {
		goto cg
	}
	goto cd
ch:
	cM = -1
	goto ci
cj:
	cN = -1
	goto ck
cm:
	cQ = -1
	goto cn
co:
	ak = cO
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bj = 0
	if base.B2i32(bi == bj)|base.B2i32(ak < bj) != 0 {
		al = bj
		goto K
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if fQ <= ak {
		al = 0
		goto K
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(fR+ak<<2)))
	al = fS
K:
	fT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if u == fT {
		goto cw
	}
cx:
	cV = ak + 1
	cW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cW == 0 {
		goto cy
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = fZ
cz:
	if cV < cX {
		ak = cV
		goto cv
	}
	goto cp
cw:
	fU = *(*int32)(unsafe.Add(a, uint32(al)))
	cR = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cS = bk - fV
	if cS != 0 {
		goto cA
	}
	if bk == 0 {
		goto cB
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(T)+16))
	m.StepsLeft = b - 1
	fY = Fn18572(m, fW, fX, bk)
	a = m.M
	b = m.StepsLeft
	cT = fY
cC:
	cU = cT
cD:
	if cU == 0 {
		cY = al
		goto cq
	}
	goto cx
cA:
	cT = cS
	goto cC
cB:
	cU = 0
	goto cD
cy:
	cX = -1
	goto cz
cr:
	cZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if T != 0 {
		goto cE
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c0 = f0
cF:
	f1 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	m.StepsLeft = b - 1
	U = Fn7628(m, 0, c0, f1&16)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if U == 0 {
		i = E
		j = g
		k = F
		l = G
		goto b
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(R)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = f5 | 4
	m.StepsLeft = b - 1
	f6 = Fn7626(m, t, U, u, g, 1)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if f6 == 0 {
		d1 = U
		goto l
	}
	goto cs
cE:
	c0 = T
	goto cF
ct:
	c2 = -1
	goto cu
ce:
	c5 = -1
	goto cf
av:
	bl = -1
	goto aw
ay:
	c7 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = gk - 1
	m.StepsLeft = b - 1
	Fn11740(m, am, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	c8 = 0
	if base.B2i32(v == c8)|base.B2i32(z < c8) != 0 {
		goto L
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if bo <= z {
		goto L
	}
	gm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c9 = gm + z<<2
	if bo-1 != z {
		goto cG
	}
	db = z
cH:
	*(*int32)(unsafe.Add(a, uint32(v))) = db
L:
	goto az
cG:
	da = (bo + (z ^ -1)) << 2
	if da != 0 {
		goto cI
	}
cJ:
	gn = *(*int32)(unsafe.Add(a, uint32(v)))
	db = gn - 1
	goto cH
cI:
	base.MemoryCopy(m, c9, c9+4, da)
	goto cJ
cK:
	do = ch + 1
	dp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if do < dp {
		f = t
		ch = do
		goto am
	}
	goto bJ
aA:
	bp = -1
	goto aB
aC:
	bq = bp + 1
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = bq - 2
	br = 0
	if base.B2i32(w == br)|base.B2i32(A < br) != 0 {
		ao = br
		goto M
	}
	gq = *(*int32)(unsafe.Add(a, uint32(w)))
	if gq <= A {
		ao = 0
		goto M
	}
	gr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+A<<2)))
	ao = gs
M:
	gt = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if gt == 0 {
		goto cM
	}
cN:
	dj = 1
	dk = bq - dj
	if uint32(dj) < uint32(dk) {
		bq = dk
		goto cL
	}
	goto aD
cM:
	de = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(de)+8))
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = gu - 1
	m.StepsLeft = b - 1
	Fn11740(m, ao, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	df = 0
	if base.B2i32(w == df)|base.B2i32(A < df) != 0 {
		goto N
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if bs <= A {
		goto N
	}
	gw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dg = gw + A<<2
	if bs-1 != A {
		goto cO
	}
	di = A
cP:
	*(*int32)(unsafe.Add(a, uint32(w))) = di
N:
	goto cN
cO:
	dh = (bs + (A ^ -1)) << 2
	if dh != 0 {
		goto cQ
	}
cR:
	gx = *(*int32)(unsafe.Add(a, uint32(w)))
	di = gx - 1
	goto cP
cQ:
	base.MemoryCopy(m, dg, dg+4, dh)
	goto cR
cS:
	dn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dn != aD {
		an = aD
		goto r
	}
	goto cK
aE:
	gy = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if gy != 0 {
		goto cS
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bt != 0 {
		goto cT
	}
cU:
	m.StepsLeft = b - 1
	Fn11740(m, aE, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	goto aF
cT:
	gz = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = gz - 1
	goto cU
aG:
	dm = -2
	goto aH
br:
	m.StepsLeft = b - 1
	bv = Fn6253(m, 3558)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bv
	if bv == 0 {
		i = H
		j = d
		k = o
		l = I
		goto b
	}
	dv = bv
	goto bs
bu:
	dA = -1
	goto bv
bw:
	aq = 0
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(V)+20))
	bx = 0
	if base.B2i32(bw == bx)|base.B2i32(aq < bx) != 0 {
		ar = bx
		goto O
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bw)))
	if gM <= aq {
		ar = 0
		goto O
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(gN+aq<<2)))
	ar = gO
O:
	gP = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if gP != dy {
		goto h
	}
	dB = *(*int32)(unsafe.Add(a, uint32(J)))
	if dB == 0 {
		goto cW
	}
	dC = dB
cX:
	m.StepsLeft = b - 1
	gR = Fn6258(m, dC, ar)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	if 0 <= gR {
		goto h
	}
	gT = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	gU = Fn6261(m, gT, ar)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if gU != 0 {
		goto h
	}
cY:
	if J != o+12 {
		i = H
		j = d
		k = o
		l = I
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	Fn6249(m, gW)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	i = H
	j = d
	k = o
	l = I
	goto b
h:
	dD = aq + 1
	dE = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if dE == 0 {
		goto cZ
	}
	gY = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = gY
c0:
	if dD < dF {
		aq = dD
		goto cV
	}
	goto bx
cW:
	m.StepsLeft = b - 1
	by = Fn6253(m, 3558)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	if by == 0 {
		goto cY
	}
	dC = by
	goto cX
cZ:
	dF = -1
	goto c0
by:
	dI = dH
	goto bz
bA:
	dJ = -1
	goto bB
bC:
	dK = -1
	goto bD
bE:
	as = 0
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = 0
	if base.B2i32(e == bA)|base.B2i32(as < bA) != 0 {
		bB = bA
		goto P
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if g5 <= as {
		bB = 0
		goto P
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+as<<2)))
	bB = g7
P:
	m.StepsLeft = b - 1
	g8 = Fn6568(m, bB)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if g8 == 746 {
		goto aj
	}
	dL = as + 1
	if e == 0 {
		goto c2
	}
	ha = *(*int32)(unsafe.Add(a, uint32(e)))
	dM = ha
c3:
	if dL < dM {
		as = dL
		goto c1
	}
	goto bF
c2:
	dM = -1
	goto c3
bG:
	dN = -1
	goto bH
C:
	dU = at + 1
	if e == 0 {
		goto c4
	}
	hz = *(*int32)(unsafe.Add(a, uint32(e)))
	dV = hz
c5:
	if dU < dV {
		at = dU
		goto bI
	}
	goto m
B:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dQ != 0 {
		dS = dQ
		goto Q
	}
	m.StepsLeft = b - 1
	bF = Fn6253(m, 0)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bF
	if bF != 0 {
		dS = bF
		goto Q
	}
	bG = 1
	dR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dR == 0 {
		r = bG
		goto c
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if ht&8 == 0 {
		r = bG
		goto c
	}
	m.StepsLeft = b - 1
	Fn11740(m, Y, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	r = bG
	goto c
Q:
	m.StepsLeft = b - 1
	hv = Fn6261(m, dS, Y)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if hv != 0 {
		goto C
	}
	bH = 1
	dT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dT == 0 {
		r = bH
		goto c
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if hx&8 == 0 {
		r = bH
		goto c
	}
	m.StepsLeft = b - 1
	Fn11740(m, Y, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	r = bH
	goto c
c4:
	dV = -1
	goto c5
af:
	m.StepsLeft = b - 1
	Fn6249(m, W)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	goto ag
ah:
	if d != 0 {
		goto c6
	}
	bI = 0
c7:
	if bI == 0 {
		goto c8
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bI)))
	dX = hF
c9:
	if dX <= 0 {
		d2 = H
		d3 = d
		d4 = o
		d5 = I
		goto k
	}
	goto ai
c6:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if hD&2 != 0 {
		goto da
	}
	dW = 24
db:
	hE = *(*int32)(unsafe.Add(a, uint32(d+dW)))
	bI = hE
	goto c7
da:
	dW = 20
	goto db
c8:
	dX = -1
	goto c9
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bJ == 0 {
		goto R
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if d6 == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d6 - 1
R:
	goto ab
ae:
	hW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(hW)+21)))
	if hX&8 != 0 {
		goto dc
	}
S:
	av = 1
	goto e
ac:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 43
	hT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	hU = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, 0, c)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	m.StepsLeft = b
	return hU
ad:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if d7 == 0 {
		goto dd
	}
	hK = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = hK
de:
	if 0 < d8 {
		goto df
	}
dg:
	goto j
dd:
	d8 = -1
	goto de
df:
	Z = 0
	d9 = D
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bL = 0
	if base.B2i32(bK == bL)|base.B2i32(Z < bL) != 0 {
		aI = bL
		goto T
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if hL <= Z {
		aI = 0
		goto T
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(hM+Z<<2)))
	aI = hN
T:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+133)))
	ea = hO & 8
	if ea != 0 {
		goto di
	}
dj:
	if ea != 0 {
		goto dk
	}
	bM = d9
dl:
	ec = Z + 1
	ed = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if ed == 0 {
		goto dm
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = hS
dn:
	if ec < ee {
		Z = ec
		d9 = bM
		goto dh
	}
	if bM != 0 {
		av = 1
		goto e
	}
	goto dg
di:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 42
	eb = 0
	hP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	hQ = m.T0[hP].(func(*base.Module, int32, int32) int32)(m, eb, c)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	if hQ == 0 {
		av = eb
		goto e
	}
	goto dj
dk:
	bM = 1
	goto dl
dm:
	ee = -1
	goto dn
dc:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ef
	hY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	hZ = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, 2, c)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	if hZ == 0 {
		av = ef
		goto e
	}
	goto S
	goto S
}
func Fn7865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, hW, Z, ds, dt, hX, hY, du, hZ, h0, bn, bo, bp, h1, dv, h2 int32
	var bq, an, dw, dx, dy, br, dz, dA, bs, bt, dB, dC, bu, bv, dD, bw int32
	var bx, dE, by, bz, dF, dG, dH, dI, dJ, dK, dL, dM, h3, bA, dN, dO int32
	var bB, dP, bC, bD, dQ, bE, bF, dR, bG, bH, dS, dT, bI, dU, dV, h4 int32
	var dW, h5, dX, h6, dY, h7, dZ, h8, d0, h9, d1, ia, d2, ib, d3, ic int32
	var d4, id, d5, ie, d6, ig, d7, ih, d8, ii, d9, ij, ea, ik, eb, il int32
	var ec, im, in, ed, ee, io, ip, iq, ef, ir, c, is, ao, it, iu, iv int32
	var B, C, iw, ix, eg, iy, iz, iA, eh, iB, iC, ei, iD, iE, ap, iF int32
	var K, iG, H, iH, iI, iJ, ej, ek, iK, bJ, iL, el, iM, em, en, bK int32
	var iN, eo, iO, iP, iQ, iR, iS, iT, iU, ep, iV, iW, iX, eq, iY, er int32
	var iZ, i0, i1, i2, v, i3, i4, i5, i6, i7, i8, i9, es, ja, et, bL int32
	var jb, aq, bM, ar, bN, eu, bO, ev, jc, jd, bP, bQ, ew, bR, je, jf int32
	var bS, jg, jh, ex, ey, bT, aa, ab, ez, eA, bU, as, ji, at, eB, au int32
	var eC, eD, jj, eE, jk, eF, eG, av, bV, eH, jl, jm, D, jn, w, jo int32
	var eI, jp, eJ, bW, jq, aw, bX, ax, bY, eK, bZ, eL, jr, js, b0, b1 int32
	var eM, b2, jt, ju, b3, jv, jw, eN, eO, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, eP, eQ, b4, ay, jI, az, eR, aA, eS, eT, jJ, eU int32
	var jK, eV, eW, aB, b5, eX, jL, eY, b6, jM, aC, b7, aD, b8, eZ, b9 int32
	var e0, jN, jO, ca, cb, e1, cc, jP, jQ, cd, jR, jS, e2, e3, jT, jU int32
	var e4, jV, e5, jW, e6, ce, jX, aE, cf, aF, cg, e7, ch, e8, jY, jZ int32
	var ci, cj, e9, ck, j0, j1, cl, j2, j3, fa, fb, cm, aG, cn, co, j4 int32
	var fc, j5, cp, j6, fd, j7, fe, j8, j9, ff, ka, fg, kb, kc, kd, fh int32
	var ke, kf, fi, fj, cq, kg, fk, kh, fl, ki, r, kj, t, k, p, kk int32
	var f, kl, km, e, kn, ko, L, kp, I, kq, x, kr, fm, N, ac, fn int32
	var O, P, fo, cr, cs, ct, cu, fp, fq, fr, ks, kt, fs, ku, ft, cv int32
	var kv, cw, kw, kx, fu, ky, E, fv, cx, kz, cy, kA, F, fw, cz, kB int32
	var cA, kC, aH, kD, fx, kE, fy, y, kF, cB, kG, fz, kH, fA, kI, fB int32
	var kJ, kK, kL, kM, kN, kO, kP, kQ, kR, aI, kS, kT, fC, s, fD, kU int32
	var kV, kW, fE, z, o, fF, cC, fG, cD, cE, kX, kY, kZ, aJ, cF, aK int32
	var q, k0, cG, cH, cI, cJ, cK, fH, n, fI, cL, k1, k2, Q, ad, aL int32
	var fJ, ae, cM, cN, k3, k4, k5, cO, cP, af, fK, fL, cQ, aM, k6, aN int32
	var fM, aO, fN, fO, k7, fP, k8, fQ, fR, aP, cR, fS, aQ, k9, la, lb int32
	var lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr int32
	var ls, lt, lu, lv, lw, lx, cS, ly, fT, lz, fU, lA, lB, lC, lD, fV int32
	var lE, lF, aR, lG, lH, fW, lI, fX, fY, lJ, aS, fZ, cT, lK, lL, lM int32
	var lN, lO, lP, lQ, lR, lS, lT, lU, cU, lV, lW, f0, lX, lY, f1, f2 int32
	var f3, f4, f5, l, f6, f7, f8, ag, ah, f9, ga, cV, aT, lZ, aU, gb int32
	var aV, gc, gd, l5, ge, l6, gf, gg, aW, cW, l7, l8, R, cX, gh, gi int32
	var l9, gj, ma, gk, cY, mb, mc, md, me, mf, mg, mh, mi, mj, mk, gl int32
	var gm, ai, cZ, ml, mm, mn, aj, mo, mp, mq, mr, ms, mt, mu, gn, mv int32
	var mw, mx, my, mz, mA, mB, J, c0, gp, gq, mC, gr, mD, gs, c1, mE int32
	var S, c2, gt, gu, mF, gv, mG, gw, c3, mH, T, c4, gx, gy, mI, gz int32
	var mJ, gA, c5, U, c6, gB, gC, mK, gD, mL, gE, c7, V, c8, gF, gG int32
	var mM, gH, mN, gI, c9, gJ, gK, ak, da, mO, mP, mQ, al, W, db, gL int32
	var gM, mR, gN, mS, gO, aX, mT, mU, mV, mW, X, dc, gP, gQ, mX, gR int32
	var mY, gS, aY, mZ, m0, m1, m2, gT, Y, dd, gU, gV, m3, gW, m4, gX int32
	var aZ, m5, m6, m7, m8, gY, gZ, m9, g, d, h, i, j, na, nb, nc int32
	var nd, g0, ne, g1, nf, g2, g3, ng, g4, de, nh, a0, df, a1, dg, g5 int32
	var dh, g6, ni, nj, di, dj, g7, dk, nk, nl, dl, nm, nn, g8, g9, no int32
	var np, ha, nq, hb, nr, A int32
	var hc, dm, dn, a2, hd, he, a3, hf, hg, a4, hh, hi, a5, hj, hk, a6 int64
	var hl, hm, a7, hn, ho, a8, hp, hq, a9, hr, hs, ba, ht, hu, bb, hv int64
	var hw, bc, hx, hy, bd, hz, hA, be, hB, hC, bf, hD, hE, bg, hF, hG int64
	var bh, hH, hI, bi, hJ, hK, do, hL, G, dp, am, hM, hN, hO, bj, dq int64
	var hP, hQ, hR, bk, hS, bl, hT, hU, bm, hV, dr, ns, nt int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik
	_, _, _, _, _, _, _, _ = il, im, in, kS, ld, ll, mU, ns
	u = 0
	hW = m.G0
	Z = hW - 32
	m.G0 = Z
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+56))
	if dt != 0 {
		goto av
	}
	du = *(*int32)(unsafe.Add(a, uint32(ds)+52))
	if du != 0 {
		goto aw
	}
	if base.B2i32(l2 != 2)|base.B2i32(l1 < 2048) == 0 {
		goto ax
	}
	if l1 <= 511 {
		goto ay
	}
	if l3 != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	ff = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, ff, 8586552)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	fg = 0
	m.StepsLeft = b - 1
	Fn11734(m, 4, 101, fg, fg)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	A = ff
c:
	m.G0 = Z + 32
	m.StepsLeft = b
	return A
av:
	m.StepsLeft = b - 1
	hX = m.T0[dt].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY == 0 {
		A = hX
		goto c
	}
a:
	m.StepsLeft = b
	return 0
aw:
	if l2 != 2 {
		A = 0
		goto c
	}
	m.StepsLeft = b - 1
	hZ = m.T0[du].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	A = hZ
	goto c
o:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	ha = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, ha, 8586552)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	hb = 0
	m.StepsLeft = b - 1
	Fn11734(m, 4, 178, hb, hb)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	A = ha
	goto c
aA:
	m.StepsLeft = b - 1
	r = Fn6253(m, 0)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if r == 0 {
		goto aB
	}
	t = -1
	k = 1
	m.StepsLeft = b - 1
	p = Fn6253(m, 0)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if p == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	f = Fn6253(m, 0)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if f == 0 {
		goto p
	}
	km = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	e = Fn6427(m, km)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if e == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn6432(m, e)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn6434(m, e)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn6434(m, e)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn6434(m, e)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if x == 0 {
		g = t
		d = e
		h = r
		i = f
		j = k
		goto b
	}
	fm = l2 & 3
	N = base.I32_div_u_s(l1, l2)
	ac = l1 - N*l2
	fn = 0
	if 4 <= uint32(l2) {
		goto aD
	}
	cs = fn
aE:
	ct = cs
	cu = Z + cs<<2
	fp = fm
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = N + base.B2i32(ct < ac)
	fq = 1
	fr = fp - fq
	if fr != 0 {
		ct = ct + fq
		cu = cu + 4
		fp = fr
		goto aF
	}
aG:
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ks + 1
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if kt == 0 {
		goto aH
	}
aI:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ft != 0 {
		cw = ft
		goto q
	}
	m.StepsLeft = b - 1
	cv = Fn6253(m, 9)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cv
	if cv != 0 {
		cw = cv
		goto q
	}
	g = t
	d = e
	h = r
	i = f
	j = k
b:
	m.StepsLeft = b - 1
	Fn6249(m, h)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6249(m, p)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6249(m, i)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	if j != 0 {
		goto aJ
	}
	g2 = g
aK:
	if d != 0 {
		goto aL
	}
r:
	m.StepsLeft = b - 1
	Fn6431(m, d)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	A = g2
	goto c
s:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	fk = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, fk, 8586552)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	fl = 0
	m.StepsLeft = b - 1
	Fn11734(m, 4, 165, fl, fl)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	A = fk
	goto c
t:
	if l1 < 1024 {
		goto aM
	}
	if uint32(l1) < 4096 {
		goto aN
	}
	if uint32(l1) < 8192 {
		goto aO
	}
	fj = 5
aP:
	cq = fj
u:
	if l2 <= cq {
		goto aA
	}
	goto s
az:
	m.StepsLeft = b - 1
	ke = Fn6529(m, l3)
	a = m.M
	b = m.StepsLeft
	if ke == 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	kf = Fn6515(m, l3, 13188376)
	a = m.M
	b = m.StepsLeft
	fi = base.B2i32(0 < kf)
aR:
	if fi == 0 {
		goto o
	}
	if l2 < 2 {
		goto s
	}
	goto t
aS:
	m.StepsLeft = b - 1
	kc = Fn6529(m, l3)
	a = m.M
	b = m.StepsLeft
	if kc == 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	kd = Fn6515(m, l3, 13188376)
	a = m.M
	b = m.StepsLeft
	fh = base.B2i32(0 < kd)
aU:
	if fh != 0 {
		goto t
	}
	goto o
ax:
	if l3 != 0 {
		goto aV
	}
aW:
	if l1 <= 6143 {
		goto aX
	}
	if l1 <= 8191 {
		goto aY
	}
	if l1 == 8192 {
		goto d
	}
	if l1 != 15360 {
		goto g
	}
d:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ee = Fn11546(m, ed, 5)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	if ee != 0 {
		goto aZ
	}
	ef = 0
a0:
	if ef == 0 {
		cp = u
		goto v
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn6427(m, ir)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	if c == 0 {
		cp = u
		goto v
	}
	if l3 != 0 {
		B = l3
		goto h
	}
	m.StepsLeft = b - 1
	ao = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	if ao == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	iu = Fn6505(m, ao, 65537)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	if iu != 0 {
		B = ao
		goto h
	}
	cn = ao
	co = u
w:
	m.StepsLeft = b - 1
	Fn6498(m, cn)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	fc = co
a2:
	m.StepsLeft = b - 1
	Fn6431(m, c)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	cp = fc
v:
	A = cp
	goto c
aV:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bp = bo - 1
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if h1&4 != 0 {
		goto a3
	}
	if bo == 0 {
		goto a4
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	bA = *(*int32)(unsafe.Add(a, uint32(h3+bp<<2)))
	dN = 0
	dO = 16
	bB = int32(uint32(bA) >> (uint(dO) % 32))
	if bB != 0 {
		goto a5
	}
	dP = dN
a6:
	if bB != 0 {
		goto a7
	}
	bC = bA
a8:
	bD = int32(uint32(bC) >> 8)
	if bD != 0 {
		goto a9
	}
	dQ = 0
ba:
	if bD != 0 {
		goto bb
	}
	bE = bC
bc:
	bF = int32(uint32(bE) >> 4)
	if bF != 0 {
		goto bd
	}
	dR = 0
be:
	if bF != 0 {
		goto bf
	}
	bG = bE
bg:
	bH = int32(uint32(bG) >> 2)
	if bH != 0 {
		goto bh
	}
	dS = 0
bi:
	if bH != 0 {
		goto bj
	}
	dT = bG
bk:
	bI = bp<<5 | base.B2i32(bA != dN) | dP | dQ | dR | dS + base.B2i32(1 < uint32(dT))
x:
	if bI < 17 {
		goto aS
	}
	goto aW
a3:
	dv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 0 < dv {
		goto bl
	}
	dL = bn
bm:
	if bo != 0 {
		goto bn
	}
	dM = 0
bo:
	bI = dM
	goto x
bl:
	h2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	bq = h2
	an = bp
	dw = bn
	dx = dv
	dy = bn
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an != 0 {
		goto bq
	}
	br = -1
br:
	dz = 0
	dA = 16
	bs = *(*int32)(unsafe.Add(a, uint32(bq)))
	bt = int32(uint32(bs) >> (uint(dA) % 32))
	if bt != 0 {
		goto bs
	}
	dB = dz
bt:
	dC = 0
	if bt != 0 {
		goto bu
	}
	bu = bs
bv:
	bv = int32(uint32(bu) >> 8)
	if bv != 0 {
		goto bw
	}
	dD = dC
bx:
	if bv != 0 {
		goto by
	}
	bw = bu
bz:
	bx = int32(uint32(bw) >> 4)
	if bx != 0 {
		goto bA
	}
	dE = 0
bB:
	if bx != 0 {
		goto bC
	}
	by = bw
bD:
	bz = int32(uint32(by) >> 2)
	if bz != 0 {
		goto bE
	}
	dF = 0
bF:
	if bz != 0 {
		goto bG
	}
	dG = by
bH:
	if an != 0 {
		goto bI
	}
	dH = dB | base.B2i32(bs != dC) | dD | dE | dF + base.B2i32(1 < uint32(dG))
bJ:
	dI = (br^-1)&32 + dw + dH
	dJ = 1
	dK = dx - dJ
	if dK != 0 {
		bq = bq + 4
		an = an - dJ
		dw = dI
		dx = dK
		dy = br
		goto bp
	}
	dL = dI
	goto bm
bq:
	br = dy
	goto br
bs:
	dB = dA
	goto bt
bu:
	bu = bt
	goto bv
bw:
	dD = 8
	goto bx
by:
	bw = bv
	goto bz
bA:
	dE = 4
	goto bB
bC:
	by = bx
	goto bD
bE:
	dF = 2
	goto bF
bG:
	dG = bz
	goto bH
bI:
	dH = dz
	goto bJ
bn:
	dM = dL
	goto bo
a4:
	bI = 0
	goto x
a5:
	dP = dO
	goto a6
a7:
	bC = bB
	goto a8
a9:
	dQ = 8
	goto ba
bb:
	bE = bD
	goto bc
bd:
	dR = 4
	goto be
bf:
	bG = bF
	goto bg
bh:
	dS = 2
	goto bi
bj:
	dT = bH
	goto bk
g:
	if 687736 < l1 {
		goto d
	}
	if l1 < 8 {
		goto d
	}
	hc = base.I64_extend_i32_u(l1) * 181704
	dm = hc
	dU = 0
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = dU + 262144
	dn = int64(uint64(dm) >> 1)
	if 1048575 < uint64(dm) {
		dm = dn
		dU = dV
		goto bK
	}
	a2 = dn * dn
	h4 = base.B2i32(137438953471 < uint64(a2))
	if 137438953471 < uint64(a2) {
		goto bL
	}
	dW = 0
bM:
	if 137438953471 < uint64(a2) {
		goto bN
	}
	hd = 18
bO:
	he = int64(uint64(a2) >> (uint(hd) % 64))
	a3 = he * he
	h5 = base.B2i32(137438953471 < uint64(a3))
	if 137438953471 < uint64(a3) {
		goto bP
	}
	dX = 0
bQ:
	if 137438953471 < uint64(a3) {
		goto bR
	}
	hf = 18
bS:
	hg = int64(uint64(a3) >> (uint(hf) % 64))
	a4 = hg * hg
	h6 = base.B2i32(137438953471 < uint64(a4))
	if 137438953471 < uint64(a4) {
		goto bT
	}
	dY = 0
bU:
	if 137438953471 < uint64(a4) {
		goto bV
	}
	hh = 18
bW:
	hi = int64(uint64(a4) >> (uint(hh) % 64))
	a5 = hi * hi
	h7 = base.B2i32(137438953471 < uint64(a5))
	if 137438953471 < uint64(a5) {
		goto bX
	}
	dZ = 0
bY:
	if 137438953471 < uint64(a5) {
		goto bZ
	}
	hj = 18
b0:
	hk = int64(uint64(a5) >> (uint(hj) % 64))
	a6 = hk * hk
	h8 = base.B2i32(137438953471 < uint64(a6))
	if 137438953471 < uint64(a6) {
		goto b1
	}
	d0 = 0
b2:
	if 137438953471 < uint64(a6) {
		goto b3
	}
	hl = 18
b4:
	hm = int64(uint64(a6) >> (uint(hl) % 64))
	a7 = hm * hm
	h9 = base.B2i32(137438953471 < uint64(a7))
	if 137438953471 < uint64(a7) {
		goto b5
	}
	d1 = 0
b6:
	if 137438953471 < uint64(a7) {
		goto b7
	}
	hn = 18
b8:
	ho = int64(uint64(a7) >> (uint(hn) % 64))
	a8 = ho * ho
	ia = base.B2i32(137438953471 < uint64(a8))
	if 137438953471 < uint64(a8) {
		goto b9
	}
	d2 = 0
ca:
	if 137438953471 < uint64(a8) {
		goto cb
	}
	hp = 18
cc:
	hq = int64(uint64(a8) >> (uint(hp) % 64))
	a9 = hq * hq
	ib = base.B2i32(137438953471 < uint64(a9))
	if 137438953471 < uint64(a9) {
		goto cd
	}
	d3 = 0
ce:
	if 137438953471 < uint64(a9) {
		goto cf
	}
	hr = 18
cg:
	hs = int64(uint64(a9) >> (uint(hr) % 64))
	ba = hs * hs
	ic = base.B2i32(137438953471 < uint64(ba))
	if 137438953471 < uint64(ba) {
		goto ch
	}
	d4 = 0
ci:
	if 137438953471 < uint64(ba) {
		goto cj
	}
	ht = 18
ck:
	hu = int64(uint64(ba) >> (uint(ht) % 64))
	bb = hu * hu
	id = base.B2i32(137438953471 < uint64(bb))
	if 137438953471 < uint64(bb) {
		goto cl
	}
	d5 = 0
cm:
	if 137438953471 < uint64(bb) {
		goto cn
	}
	hv = 18
co:
	hw = int64(uint64(bb) >> (uint(hv) % 64))
	bc = hw * hw
	ie = base.B2i32(137438953471 < uint64(bc))
	if 137438953471 < uint64(bc) {
		goto cp
	}
	d6 = 0
cq:
	if 137438953471 < uint64(bc) {
		goto cr
	}
	hx = 18
cs:
	hy = int64(uint64(bc) >> (uint(hx) % 64))
	bd = hy * hy
	ig = base.B2i32(137438953471 < uint64(bd))
	if 137438953471 < uint64(bd) {
		goto ct
	}
	d7 = 0
cu:
	if 137438953471 < uint64(bd) {
		goto cv
	}
	hz = 18
cw:
	hA = int64(uint64(bd) >> (uint(hz) % 64))
	be = hA * hA
	ih = base.B2i32(137438953471 < uint64(be))
	if 137438953471 < uint64(be) {
		goto cx
	}
	d8 = 0
cy:
	if 137438953471 < uint64(be) {
		goto cz
	}
	hB = 18
cA:
	hC = int64(uint64(be) >> (uint(hB) % 64))
	bf = hC * hC
	ii = base.B2i32(137438953471 < uint64(bf))
	if 137438953471 < uint64(bf) {
		goto cB
	}
	d9 = 0
cC:
	if 137438953471 < uint64(bf) {
		goto cD
	}
	hD = 18
cE:
	hE = int64(uint64(bf) >> (uint(hD) % 64))
	bg = hE * hE
	ij = base.B2i32(137438953471 < uint64(bg))
	if 137438953471 < uint64(bg) {
		goto cF
	}
	ea = 0
cG:
	if 137438953471 < uint64(bg) {
		goto cH
	}
	hF = 18
cI:
	hG = int64(uint64(bg) >> (uint(hF) % 64))
	bh = hG * hG
	ik = base.B2i32(137438953471 < uint64(bh))
	if 137438953471 < uint64(bh) {
		goto cJ
	}
	eb = 0
cK:
	if 137438953471 < uint64(bh) {
		goto cL
	}
	hH = 18
cM:
	hI = int64(uint64(bh) >> (uint(hH) % 64))
	bi = hI * hI
	il = base.B2i32(137438953471 < uint64(bi))
	if 137438953471 < uint64(bi) {
		goto cN
	}
	ec = 0
cO:
	if 137438953471 < uint64(bi) {
		goto cP
	}
	hJ = 18
cQ:
	hK = int64(uint64(bi) >> (uint(hJ) % 64))
	do = 18
	hL = base.I64_div_u_s(base.I64_extend_i32_u(dV|(dW|dX|dY|dZ|d0|d1)+d2+d3+d4+d5+d6+d7+d8+d9+ea+eb+ec+base.B2i32(137438953471 < uint64(hK*hK)))<<(uint(do)%64), int64(378193))
	G = 63
	dp = 0
	am = int64(uint64(int64(uint64(hL*hc)>>(uint(do)%64))*hL) >> (uint(do) % 64))
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = 1
	hN = dp << (uint(hM) % 64)
	hO = hN | hM
	bj = dp * hO * 6
	im = base.B2i32(uint64(bj) < uint64(int64(uint64(am)>>(uint(G)%64))))
	if uint64(bj) < uint64(int64(uint64(am)>>(uint(G)%64))) {
		goto cS
	}
	dq = hN
cT:
	hP = 1
	hQ = dq << (uint(hP) % 64)
	hR = hQ | hP
	bk = dq * hR * 6
	hS = -1
	bl = G - 3
	hT = 0
	if uint64(bj) < uint64(int64(uint64(am)>>(uint(G)%64))) {
		goto cU
	}
	hU = hT
cV:
	bm = hU + am
	in = base.B2i32(uint64(bk) < uint64(int64(uint64(bm)>>(uint(bl)%64))))
	if uint64(bk) < uint64(int64(uint64(bm)>>(uint(bl)%64))) {
		goto cW
	}
	hV = hT
cX:
	if uint64(bk) < uint64(int64(uint64(bm)>>(uint(bl)%64))) {
		goto cY
	}
	dr = hQ
cZ:
	if 5 < G {
		G = G - 6
		dp = dr
		am = hV + bm
		goto cR
	}
	ns = base.I64_div_u_s(int64(uint64(dr*2064801792)>>18)-1229455, int64(181704))
	goto d
aX:
	if l1 == 2048 {
		goto d
	}
	if l1 == 3072 {
		goto d
	}
	if l1 != 4096 {
		goto g
	}
	goto d
aY:
	if l1 == 6144 {
		goto d
	}
	if l1 != 7680 {
		goto g
	}
	goto d
bL:
	dW = 131072
	goto bM
bN:
	hd = 19
	goto bO
bP:
	dX = 65536
	goto bQ
bR:
	hf = 19
	goto bS
bT:
	dY = 32768
	goto bU
bV:
	hh = 19
	goto bW
bX:
	dZ = 16384
	goto bY
bZ:
	hj = 19
	goto b0
b1:
	d0 = 8192
	goto b2
b3:
	hl = 19
	goto b4
b5:
	d1 = 4096
	goto b6
b7:
	hn = 19
	goto b8
b9:
	d2 = 2048
	goto ca
cb:
	hp = 19
	goto cc
cd:
	d3 = 1024
	goto ce
cf:
	hr = 19
	goto cg
ch:
	d4 = 512
	goto ci
cj:
	ht = 19
	goto ck
cl:
	d5 = 256
	goto cm
cn:
	hv = 19
	goto co
cp:
	d6 = 128
	goto cq
cr:
	hx = 19
	goto cs
ct:
	d7 = 64
	goto cu
cv:
	hz = 19
	goto cw
cx:
	d8 = 32
	goto cy
cz:
	hB = 19
	goto cA
cB:
	d9 = 16
	goto cC
cD:
	hD = 19
	goto cE
cF:
	ea = 8
	goto cG
cH:
	hF = 19
	goto cI
cJ:
	eb = 4
	goto cK
cL:
	hH = 19
	goto cM
cN:
	ec = 2
	goto cO
cP:
	hJ = 19
	goto cQ
cS:
	dq = hO
	goto cT
cU:
	hU = (bj ^ hS) << (uint(G) % 64)
	goto cV
cW:
	hV = (bk ^ hS) << (uint(bl) % 64)
	goto cX
cY:
	dr = hR
	goto cZ
aZ:
	m.StepsLeft = b - 1
	ip = Fn8518(m, ed, ee)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	ef = ip
	goto a0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 0
	if l1 <= 2047 {
		goto c0
	}
	m.StepsLeft = b - 1
	iz = Fn6529(m, B)
	a = m.M
	b = m.StepsLeft
	if iz == 0 {
		goto c1
	}
	m.StepsLeft = b - 1
	iA = Fn6515(m, B, 13188376)
	a = m.M
	b = m.StepsLeft
	eh = base.B2i32(0 < iA)
c2:
	if eh == 0 {
		goto c3
	}
	m.StepsLeft = b - 1
	Fn6432(m, c)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ap = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	if base.B2i32(ap == 0)|base.B2i32(K == 0)|base.B2i32(H == 0) != 0 {
		v = C
		goto e
	}
	iI = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = iI | 4
	iJ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = iJ | 4
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ej == 0 {
		goto c4
	}
	bJ = ej
c5:
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if iL == 0 {
		goto c6
	}
	if bJ != 0 {
		bK = bJ
		goto y
	}
	v = C
e:
	m.StepsLeft = b - 1
	Fn6503(m, K)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6503(m, H)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6503(m, ap)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	if v == 0 {
		goto c7
	}
c8:
	if c != 0 {
		goto c9
	}
z:
	bT = v
A:
	if bT == 0 {
		aG = u
		goto B
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ab != 0 {
		goto da
	}
	ez = 0
db:
	if ez == 0 {
		goto dc
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if bU != 0 {
		goto dd
	}
	as = 1
de:
	ji = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if bU != ji {
		av = as
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if eB < at {
		av = as
		goto i
	}
	if eB <= at {
		goto df
	}
dg:
	if bU != 0 {
		goto dh
	}
	eG = -1
di:
	av = eG
i:
	bV = av
C:
	if bV < 0 {
		goto dj
	}
dk:
	m.StepsLeft = b - 1
	eH = Fn7860(m, l0, l1, B, c)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	if eH < 0 {
		aG = u
		goto B
	}
	if eH == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn6432(m, c)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if w == 0 {
		goto dl
	}
	jx = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = jx | 4
	m.StepsLeft = b - 1
	jy = Fn6505(m, w, 2)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	if jy == 0 {
		goto f
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	jC = Fn6913(m, D, w, jA, jB, c)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	if jC == 0 {
		goto f
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	jG = Fn6913(m, D, D, jE, jF, c)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	if jG == 0 {
		goto f
	}
	if D != 0 {
		goto dm
	}
	eP = 0
dn:
	if eP == 0 {
		goto do
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if b4 != 0 {
		goto dp
	}
	ay = 1
dq:
	jI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if b4 != jI {
		aB = ay
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if eR < az {
		aB = ay
		goto j
	}
	if eR <= az {
		goto dr
	}
ds:
	if b4 != 0 {
		goto dt
	}
	eW = -1
du:
	aB = eW
j:
	b5 = aB
D:
	if b5 != 0 {
		goto f
	}
	if c != 0 {
		goto dv
	}
E:
	cm = 1
F:
	aG = cm
B:
	if l3 != 0 {
		fc = aG
		goto a2
	}
	cn = B
	co = aG
	goto w
a1:
	cn = 0
	co = u
	goto w
c0:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8495925)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	eg = 0
	m.StepsLeft = b - 1
	Fn11734(m, 4, 120, eg, eg)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	bT = 0
	goto A
c1:
	eh = 0
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8495925)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	ei = 0
	m.StepsLeft = b - 1
	Fn11734(m, 4, 178, ei, ei)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	bT = 0
	goto A
c4:
	m.StepsLeft = b - 1
	ek = Fn6253(m, 9)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ek
	bJ = ek
	goto c5
y:
	iN = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = iN | 4
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	iO = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	*(*int32)(unsafe.Add(a, uint32(eo)+16)) = iO | 4
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	iQ = Fn7856(m, iP, K, l1, B, c, l4)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	if iQ == 0 {
		v = C
		goto e
	}
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	iT = Fn7856(m, iS, H, l1, B, c, l4)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	if iT == 0 {
		v = C
		goto e
	}
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ep = Fn7859(m, ap, K, H, l1)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	if ep < 0 {
		v = C
		goto e
	}
	if ep == 0 {
		goto G
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	eq = Fn7859(m, ap, iW, iX, l1)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if eq < 0 {
		v = C
		goto e
	}
	if eq == 0 {
		goto G
	}
	er = 1
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = iZ + er
	v = er
	goto e
c6:
	m.StepsLeft = b - 1
	el = Fn6253(m, 9)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = el
	em = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	en = 0
	if base.B2i32(em == en)|base.B2i32(el == en) != 0 {
		v = C
		goto e
	}
	bK = em
	goto y
dx:
	v = C
	goto e
G:
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	i1 = Fn7856(m, i0, H, l1, B, c, l4)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	if i1 != 0 {
		goto dw
	}
	goto dx
c7:
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn6496(m, i6)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn6496(m, i8)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto c8
c9:
	es = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if es != 0 {
		goto dy
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+24))
	et = ja - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = et
	bL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(jb+et<<2)))
	if uint32(bL) <= uint32(aq) {
		goto H
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = bL - aq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bM - ar
	bN = 1
	eu = (bM - bN) & 15
	if ar&bN == 0 {
		bP = ar
		bQ = eu
		goto I
	}
	bO = 1
	ev = ar - bO
	if bM&15 != bO {
		bP = ev
		bQ = eu - bO
		goto I
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jd
	bP = ev
	bQ = 15
I:
	if bL == aq+bN {
		goto H
	}
	ew = bP
	bR = bQ
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bR == 0 {
		goto dA
	}
	bS = bR - 1
dB:
	if bS != 0 {
		goto dC
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jh
	ex = 15
dD:
	ey = ew - 2
	if ey != 0 {
		ew = ey
		bR = ex
		goto dz
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aq
	goto z
dy:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = es - 1
	goto z
dA:
	je = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jf
	bS = 15
	goto dB
dC:
	ex = bS - 1
	goto dD
da:
	ez = aa
	goto db
dc:
	if aa != 0 {
		goto dE
	}
	eA = base.B2i32(ab != 0)
dF:
	bV = eA
	goto C
dE:
	eA = -1
	goto dF
dd:
	as = -1
	goto de
df:
	au = at<<2 - 4
	eC = at + 1
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = eC - 1
	if eD <= 0 {
		goto dH
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aa)))
	eE = *(*int32)(unsafe.Add(a, uint32(jj+au)))
	jk = *(*int32)(unsafe.Add(a, uint32(ab)))
	eF = *(*int32)(unsafe.Add(a, uint32(jk+au)))
	if uint32(eF) < uint32(eE) {
		av = as
		goto i
	}
	if uint32(eF) <= uint32(eE) {
		au = au - 4
		eC = eD
		goto dG
	}
	goto dg
dH:
	bV = 0
	goto C
dh:
	eG = 1
	goto di
dj:
	nt = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_rotl(nt, int64(32))
	goto dk
dl:
	if c != 0 {
		goto dI
	}
J:
	cm = 0
	goto F
dI:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eI != 0 {
		goto dJ
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eJ = jp - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eJ
	bW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(jq+eJ<<2)))
	if uint32(bW) <= uint32(aw) {
		goto K
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = bW - aw
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bX - ax
	bY = 1
	eK = (bX - bY) & 15
	if ax&bY == 0 {
		b0 = ax
		b1 = eK
		goto L
	}
	bZ = 1
	eL = ax - bZ
	if bX&15 != bZ {
		b0 = eL
		b1 = eK - bZ
		goto L
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	js = *(*int32)(unsafe.Add(a, uint32(jr)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = js
	b0 = eL
	b1 = 15
L:
	if bW == aw+bY {
		goto K
	}
	eM = b0
	b2 = b1
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b2 == 0 {
		goto dL
	}
	b3 = b2 - 1
dM:
	if b3 != 0 {
		goto dN
	}
	jv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jw
	eN = 15
dO:
	eO = eM - 2
	if eO != 0 {
		eM = eO
		b2 = eN
		goto dK
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	goto J
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eI - 1
	goto J
dL:
	jt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ju
	b3 = 15
	goto dM
dN:
	eN = b3 - 1
	goto dO
f:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8426088)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	e4 = 0
	m.StepsLeft = b - 1
	Fn11734(m, 4, 177, e4, e4)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if c != 0 {
		goto dP
	}
M:
	cm = 0
	goto F
dm:
	eP = w
	goto dn
do:
	if w != 0 {
		goto dQ
	}
	eQ = base.B2i32(D != 0)
dR:
	b5 = eQ
	goto D
dQ:
	eQ = -1
	goto dR
dp:
	ay = -1
	goto dq
dr:
	aA = az<<2 - 4
	eS = az + 1
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = eS - 1
	if eT <= 0 {
		goto dT
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(w)))
	eU = *(*int32)(unsafe.Add(a, uint32(jJ+aA)))
	jK = *(*int32)(unsafe.Add(a, uint32(D)))
	eV = *(*int32)(unsafe.Add(a, uint32(jK+aA)))
	if uint32(eV) < uint32(eU) {
		aB = ay
		goto j
	}
	if uint32(eV) <= uint32(eU) {
		aA = aA - 4
		eS = eT
		goto dS
	}
	goto ds
dT:
	b5 = 0
	goto D
dt:
	eW = 1
	goto du
dv:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eX != 0 {
		goto dU
	}
	jL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eY = jL - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eY
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(jM+eY<<2)))
	if uint32(b6) <= uint32(aC) {
		goto N
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = b6 - aC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b7 - aD
	b8 = 1
	eZ = (b7 - b8) & 15
	if aD&b8 == 0 {
		ca = aD
		cb = eZ
		goto O
	}
	b9 = 1
	e0 = aD - b9
	if b7&15 != b9 {
		ca = e0
		cb = eZ - b9
		goto O
	}
	jN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jO
	ca = e0
	cb = 15
O:
	if b6 == aC+b8 {
		goto N
	}
	e1 = ca
	cc = cb
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cc == 0 {
		goto dW
	}
	cd = cc - 1
dX:
	if cd != 0 {
		goto dY
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jS
	e2 = 15
dZ:
	e3 = e1 - 2
	if e3 != 0 {
		e1 = e3
		cc = e2
		goto dV
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aC
	goto E
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eX - 1
	goto E
dW:
	jP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jQ
	cd = 15
	goto dX
dY:
	e2 = cd - 1
	goto dZ
dP:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e5 != 0 {
		goto d0
	}
	jW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e6 = jW - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e6
	ce = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(jX+e6<<2)))
	if uint32(ce) <= uint32(aE) {
		goto P
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = ce - aE
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cf - aF
	cg = 1
	e7 = (cf - cg) & 15
	if aF&cg == 0 {
		ci = aF
		cj = e7
		goto Q
	}
	ch = 1
	e8 = aF - ch
	if cf&15 != ch {
		ci = e8
		cj = e7 - ch
		goto Q
	}
	jY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jZ
	ci = e8
	cj = 15
Q:
	if ce == aE+cg {
		goto P
	}
	e9 = ci
	ck = cj
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ck == 0 {
		goto d2
	}
	cl = ck - 1
d3:
	if cl != 0 {
		goto d4
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j3
	fa = 15
d5:
	fb = e9 - 2
	if fb != 0 {
		e9 = fb
		ck = fa
		goto d1
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	goto M
d0:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e5 - 1
	goto M
d2:
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j1
	cl = 15
	goto d3
d4:
	fa = cl - 1
	goto d5
ay:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	fd = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, fd, 8586552)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	fe = 0
	m.StepsLeft = b - 1
	Fn11734(m, 4, 120, fe, fe)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	A = fd
	goto c
aT:
	fh = 0
	goto aU
aQ:
	fi = 0
	goto aR
aM:
	cq = 2
	goto u
aN:
	cq = 3
	goto u
aO:
	fj = 4
	goto aP
aB:
	A = 0
	goto c
p:
	g = t
	d = u
	h = r
	i = 0
	j = k
	goto b
aC:
	g = t
	d = 0
	h = r
	i = f
	j = k
	goto b
aD:
	O = fn
	P = Z
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = N + base.B2i32(O < ac)
	*(*int32)(unsafe.Add(a, uint32(P+12))) = N + base.B2i32(O+3 < ac)
	*(*int32)(unsafe.Add(a, uint32(P+8))) = N + base.B2i32(O+2 < ac)
	fo = 4
	*(*int32)(unsafe.Add(a, uint32(P+fo))) = N + base.B2i32(O+1 < ac)
	cr = O + fo
	if cr != l2&-4 {
		O = cr
		P = P + 16
		goto d6
	}
	if fm == 0 {
		goto aG
	}
	cs = cr
	goto aE
aH:
	m.StepsLeft = b - 1
	fs = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fs
	if fs == 0 {
		g = t
		d = e
		h = r
		i = f
		j = k
		goto b
	}
	goto aI
q:
	kw = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	*(*int32)(unsafe.Add(a, uint32(cw)+16)) = kw | 4
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kx != 0 {
		goto d7
	}
	m.StepsLeft = b - 1
	fu = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fu
	if fu == 0 {
		g = t
		d = e
		h = r
		i = f
		j = k
		goto b
	}
d7:
	E = l0 + 32
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if fv != 0 {
		cy = fv
		goto R
	}
	m.StepsLeft = b - 1
	cx = Fn6253(m, 9)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cx
	if cx != 0 {
		cy = cx
		goto R
	}
	g = t
	d = e
	h = r
	i = f
	j = k
	goto b
R:
	kA = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	*(*int32)(unsafe.Add(a, uint32(cy)+16)) = kA | 4
	F = l0 + 36
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if fw != 0 {
		cA = fw
		goto S
	}
	m.StepsLeft = b - 1
	cz = Fn6253(m, 9)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cz
	if cz != 0 {
		cA = cz
		goto S
	}
	g = t
	d = e
	h = r
	i = f
	j = k
	goto b
S:
	kC = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = kC | 4
	if l2 != 2 {
		goto d8
	}
	s = u
	fD = u
d9:
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	kV = Fn6501(m, kU, l3)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if kV == 0 {
		g = t
		d = e
		h = r
		i = f
		j = k
		goto b
	}
	fE = 0
	z = fE
	o = r
	fF = fE
	cC = fD
	fG = u
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch z {
	case 0:
		cF = E
		aK = cC
		goto T
	case 1:
		goto eb
	default:
	}
	cD = z - 2
	cE = 0
	if base.B2i32(s == cE)|base.B2i32(cD < cE) != 0 {
		aJ = cE
		goto U
	}
	kX = *(*int32)(unsafe.Add(a, uint32(s)))
	if kX <= cD {
		aJ = 0
		goto U
	}
	kY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY+cD<<2)))
	aJ = kZ
U:
	cF = aJ
	aK = aJ
T:
	q = *(*int32)(unsafe.Add(a, uint32(cF)))
	k0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = k0 | 4
	cG = *(*int32)(unsafe.Add(a, uint32(Z+z<<2)))
	cH = cG + fG
	cI = 0
	cJ = fF
	cK = cI
	fH = cI
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = -1
	fI = cK + cG
	cL = 0
	m.StepsLeft = b - 1
	k1 = Fn7241(m, q, fI, cL, cL, cL, l4, e)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if k1 == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	Q = cJ
	ad = cK
	aL = fH
	fJ = fI
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z <= cI {
		goto V
	}
	ae = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ae {
	case 0:
		cP = E
		goto X
	case 1:
		goto ee
	default:
	}
	cM = ae - 2
	cN = 0
	if base.B2i32(s == cN)|base.B2i32(cM < cN) != 0 {
		cO = cN
		goto Y
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if k3 <= cM {
		cO = 0
		goto Y
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4+cM<<2)))
	cO = k5
Y:
	cP = cO
X:
	af = *(*int32)(unsafe.Add(a, uint32(cP)))
	if af != 0 {
		goto ef
	}
	fK = 0
eg:
	if fK == 0 {
		goto eh
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if cQ != 0 {
		goto ei
	}
	aM = 1
ej:
	k6 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if cQ != k6 {
		aP = aM
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if fM < aN {
		aP = aM
		goto k
	}
	if fM <= aN {
		goto ek
	}
el:
	if cQ != 0 {
		goto em
	}
	fR = -1
en:
	aP = fR
k:
	cR = aP
Z:
	if cR != 0 {
		goto eo
	}
	aQ = 0
	m.StepsLeft = b - 1
	k9 = Fn7241(m, q, fJ, aQ, aQ, aQ, l4, e)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	if k9 != 0 {
		ae = aQ
		goto W
	}
	g = n
	d = e
	h = o
	i = f
	j = k
	goto b
d8:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	m.StepsLeft = b - 1
	aH = Fn6251(m, l2-2)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if aH == 0 {
		g = t
		d = e
		h = r
		i = f
		j = k
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if fx != 0 {
		goto ep
	}
eq:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aH
	fy = l2 - 2
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	y = Fn11737(m, 20, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if y != 0 {
		goto es
	}
et:
	aI = 0
eu:
	if aI == 0 {
		g = t
		d = e
		h = r
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	kS = Fn6261(m, aH, aI)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	fC = fy - 1
	if fC != 0 {
		fy = fC
		goto er
	}
	s = aH
	fD = aI
	goto d9
ep:
	m.StepsLeft = b - 1
	Fn6264(m, fx, 3727)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto eq
es:
	m.StepsLeft = b - 1
	cB = Fn6253(m, 9)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	fz = Fn6253(m, 9)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = fz
	if fz == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	fA = Fn6253(m, 9)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fA
	if fA == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	fB = Fn6253(m, 9)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fB
	if fB != 0 {
		aI = y
		goto eu
	}
l:
	m.StepsLeft = b - 1
	Fn6498(m, cB)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	kL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	Fn6498(m, kL)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	kN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.StepsLeft = b - 1
	Fn6498(m, kN)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	kP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = b - 1
	Fn6498(m, kP)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, y, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	goto et
aa:
	m.StepsLeft = b - 1
	Fn6496(m, gZ)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	g = n
	d = e
	h = o
	i = f
	j = k
	goto b
ev:
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	if ah != 0 {
		goto ew
	}
	f9 = 0
ex:
	if f9 == 0 {
		goto ey
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cV != 0 {
		goto ez
	}
	aT = 1
eA:
	lZ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if cV != lZ {
		aW = aT
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if gb < aU {
		aW = aT
		goto m
	}
	if gb <= aU {
		goto eB
	}
eC:
	if cV != 0 {
		goto eD
	}
	gg = -1
eE:
	aW = gg
m:
	cW = aW
ab:
	if 0 <= cW {
		goto ac
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(E)))
	l8 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = l8
	*(*int32)(unsafe.Add(a, uint32(F))) = l7
	R = 0
	if base.B2i32(l == R)|0 != 0 {
		cY = R
		goto ad
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if cX <= R {
		cY = R
		goto ad
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gi = gh + 0
	l9 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if cX-1 != R {
		goto eF
	}
	gk = R
eG:
	*(*int32)(unsafe.Add(a, uint32(l))) = gk
	cY = l9
ad:
	m.StepsLeft = b - 1
	mb = Fn6255(m, l, cY, 1)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	if mb != 0 {
		goto ac
	}
	g = n
	d = e
	h = l
	i = f
	j = k
	goto b
eb:
	cF = F
	aK = cC
	goto T
ae:
	f8 = f5 + 1
	if f8 < l2 {
		z = f8
		o = l
		fF = f6
		cC = aK
		fG = f7
		goto ea
	}
	goto ev
af:
	f5 = f2
	l = f3
	f6 = f1
	f7 = f4
	goto ae
eH:
	if 2 <= z {
		goto eI
	}
eJ:
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	lR = Fn6501(m, lQ, I)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	if lR == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	lT = Fn7240(m, l4, 3, z)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	if lT == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	cU = Fn6500(m, q)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	if cU == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	if o == 0 {
		goto eK
	}
	lW = *(*int32)(unsafe.Add(a, uint32(o)))
	f0 = lW
eL:
	m.StepsLeft = b - 1
	lX = Fn6255(m, o, cU, f0)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if lX == 0 {
		gZ = cU
		goto aa
	}
	f1 = Q
	f2 = z
	f3 = o
	f4 = cH
	goto af
eM:
	g = n
	d = e
	h = o
	i = f
	j = k
	goto b
V:
	m.StepsLeft = b - 1
	lb = Fn6464(m, x, q, 13188376)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	if lb == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	ld = Fn6310(m)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	lf = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = lf | 4
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	lh = Fn6481(m, I, x, lg, e)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if lh == 0 {
		goto eN
	}
	switch z {
	case 0:
		goto eO
	case 1:
		goto eP
	default:
	}
	lt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	lu = Fn6452(m, I, lt, q, e)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	if lu != 0 {
		goto ag
	}
	g = n
	d = e
	h = o
	i = f
	j = k
	goto b
ee:
	cP = F
	goto X
ef:
	fK = q
	goto eg
eh:
	if q != 0 {
		goto eQ
	}
	fL = base.B2i32(af != 0)
eR:
	cR = fL
	goto Z
eQ:
	fL = -1
	goto eR
ei:
	aM = -1
	goto ej
ek:
	aO = aN<<2 - 4
	fN = aN + 1
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = fN - 1
	if fO <= 0 {
		goto eT
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(q)))
	fP = *(*int32)(unsafe.Add(a, uint32(k7+aO)))
	k8 = *(*int32)(unsafe.Add(a, uint32(af)))
	fQ = *(*int32)(unsafe.Add(a, uint32(k8+aO)))
	if uint32(fQ) < uint32(fP) {
		aP = aM
		goto k
	}
	if uint32(fQ) <= uint32(fP) {
		aO = aO - 4
		fN = fO
		goto eS
	}
	goto el
eT:
	cR = 0
	goto Z
em:
	fR = 1
	goto en
eo:
	fS = ae + 1
	if fS == z {
		goto V
	}
	ae = fS
	goto W
eN:
	m.StepsLeft = b - 1
	lj = Fn11726(m)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if lj != 25165932 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	ll = Fn6311(m)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ln = Fn7240(m, l4, 2, Q)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	if ln != 0 {
		cJ = Q + 1
		cK = ad
		fH = aL
		goto ec
	}
	g = n
	d = e
	h = o
	i = f
	j = k
	goto b
ag:
	m.StepsLeft = b - 1
	lC = Fn6458(m, x, I, cH-4)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	if lC == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	fV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if 1 < fV {
		goto eU
	}
	if fV != 1 {
		goto eV
	}
	lE = *(*int32)(unsafe.Add(a, uint32(x)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	aR = lF
ah:
	if 4294967288 < uint32(aR-16) {
		goto eH
	}
	m.StepsLeft = b - 1
	lG = Fn7240(m, l4, 2, Q)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	if lG == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	fW = Q + 1
	if base.B2i32(l2 < 5) == 0 {
		goto eW
	}
	if aL != 4 {
		aS = ad
		goto n
	}
	m.StepsLeft = b - 1
	Fn6264(m, o, 3728)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	fX = 0
	m.StepsLeft = b - 1
	fY = Fn6253(m, fX)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	if fY != 0 {
		f1 = fW
		f2 = -1
		f3 = fY
		f4 = fX
		goto af
	}
	g = n
	d = e
	h = 0
	i = f
	j = k
	goto b
eO:
	m.StepsLeft = b - 1
	lw = Fn7240(m, l4, 3, 0)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	if lw == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	cS = Fn6500(m, q)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if cS == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	fT = 0
	if o == fT {
		goto eX
	}
	lz = *(*int32)(unsafe.Add(a, uint32(o)))
	fU = lz
eY:
	m.StepsLeft = b - 1
	lA = Fn6255(m, o, cS, fU)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if lA != 0 {
		f5 = fT
		l = o
		f6 = cJ
		f7 = cH
		goto ae
	}
	gZ = cS
	goto aa
eP:
	lp = *(*int32)(unsafe.Add(a, uint32(E)))
	lq = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	lr = Fn6452(m, I, lp, lq, e)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	if lr == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	goto ag
eX:
	fU = -1
	goto eY
eU:
	aR = -1
	goto ah
eV:
	aR = 0
	goto ah
n:
	fZ = aS + cG
	cT = 0
	m.StepsLeft = b - 1
	lK = Fn7241(m, q, fZ, cT, cT, cT, l4, e)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	if lK != 0 {
		Q = fW
		ad = aS
		aL = aL + 1
		fJ = fZ
		goto ed
	}
	goto eM
eZ:
	aS = ad - 1
	goto n
eW:
	if 8 < uint32(aR) {
		goto eZ
	}
	aS = ad + 1
	goto n
eI:
	lM = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	lO = Fn6501(m, lM, lN)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	if lO == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	goto eJ
eK:
	f0 = -1
	goto eL
ac:
	md = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	me = Fn6464(m, I, md, 13188376)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	if me == 0 {
		g = n
		d = e
		h = l
		i = f
		j = k
		goto b
	}
	mg = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	mh = Fn6464(m, x, mg, 13188376)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	if mh == 0 {
		g = n
		d = e
		h = l
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	mj = Fn6452(m, L, I, x, e)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	if mj == 0 {
		g = n
		d = e
		h = l
		i = f
		j = k
		goto b
	}
	if l2 == 2 {
		goto ai
	}
	gl = 3
	if l2 <= gl {
		goto e0
	}
	gm = l2
e1:
	ai = 0
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = 0
	if base.B2i32(s == cZ)|base.B2i32(ai < cZ) != 0 {
		aj = cZ
		goto aj
	}
	ml = *(*int32)(unsafe.Add(a, uint32(s)))
	if ml <= ai {
		aj = 0
		goto aj
	}
	mm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(mm+ai<<2)))
	aj = mn
aj:
	mo = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.StepsLeft = b - 1
	mq = Fn6464(m, mo, mp, 13188376)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	if mq == 0 {
		g = n
		d = e
		h = l
		i = f
		j = k
		goto b
	}
	ms = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	m.StepsLeft = b - 1
	mt = Fn6452(m, L, L, ms, e)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	if mt != 0 {
		goto e3
	}
	g = n
	d = e
	h = l
	i = f
	j = k
	goto b
ew:
	f9 = ag
	goto ex
ey:
	if ag != 0 {
		goto e4
	}
	ga = base.B2i32(ah != 0)
e5:
	cW = ga
	goto ab
e4:
	ga = -1
	goto e5
ez:
	aT = -1
	goto eA
eB:
	aV = aU<<2 - 4
	gc = aU + 1
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = gc - 1
	if gd <= 0 {
		goto e7
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ge = *(*int32)(unsafe.Add(a, uint32(l5+aV)))
	l6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	gf = *(*int32)(unsafe.Add(a, uint32(l6+aV)))
	if uint32(gf) < uint32(ge) {
		aW = aT
		goto m
	}
	if uint32(gf) <= uint32(ge) {
		aV = aV - 4
		gc = gd
		goto e6
	}
	goto eC
e7:
	cW = 0
	goto ab
eD:
	gg = 1
	goto eE
eF:
	gj = (cX + -1) << 2
	if gj != 0 {
		goto e8
	}
e9:
	ma = *(*int32)(unsafe.Add(a, uint32(l)))
	gk = ma - 1
	goto eG
e8:
	base.MemoryCopy(m, gi, gh+4, gj)
	goto e9
ai:
	mv = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = mv | 4
	mw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	mx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	my = Fn6481(m, mw, mx, L, e)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	if my == 0 {
		g = n
		d = e
		h = l
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	mA = Fn7866(m, l0, l, p, f)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	if mA == 0 {
		g = n
		d = e
		h = l
		i = f
		j = k
		goto b
	}
	J = 0
	if base.B2i32(l == J)|0 != 0 {
		c1 = J
		goto ak
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c0 <= J {
		c1 = J
		goto ak
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gq = gp + 0
	mC = *(*int32)(unsafe.Add(a, uint32(gq)))
	if c0-1 != J {
		goto fa
	}
	gs = J
fb:
	*(*int32)(unsafe.Add(a, uint32(l))) = gs
	c1 = mC
ak:
	m.StepsLeft = b - 1
	Fn6496(m, c1)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	S = 0
	if base.B2i32(l == S)|0 != 0 {
		c3 = S
		goto al
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c2 <= S {
		c3 = S
		goto al
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gu = gt + 0
	mF = *(*int32)(unsafe.Add(a, uint32(gu)))
	if c2-1 != S {
		goto fc
	}
	gw = S
fd:
	*(*int32)(unsafe.Add(a, uint32(l))) = gw
	c3 = mF
al:
	m.StepsLeft = b - 1
	Fn6496(m, c3)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	T = 0
	if base.B2i32(p == T)|0 != 0 {
		c5 = T
		goto am
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c4 <= T {
		c5 = T
		goto am
	}
	gx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gy = gx + 0
	mI = *(*int32)(unsafe.Add(a, uint32(gy)))
	if c4-1 != T {
		goto fe
	}
	gA = T
ff:
	*(*int32)(unsafe.Add(a, uint32(p))) = gA
	c5 = mI
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c5
	U = 0
	if base.B2i32(p == U)|0 != 0 {
		c7 = U
		goto an
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c6 <= U {
		c7 = U
		goto an
	}
	gB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gC = gB + 0
	mK = *(*int32)(unsafe.Add(a, uint32(gC)))
	if c6-1 != U {
		goto fg
	}
	gE = U
fh:
	*(*int32)(unsafe.Add(a, uint32(p))) = gE
	c7 = mK
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c7
	V = 0
	if base.B2i32(f == V)|0 != 0 {
		c9 = V
		goto ao
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c8 <= V {
		c9 = V
		goto ao
	}
	gF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gG = gF + 0
	mM = *(*int32)(unsafe.Add(a, uint32(gG)))
	if c8-1 != V {
		goto fi
	}
	gI = V
fj:
	*(*int32)(unsafe.Add(a, uint32(f))) = gI
	c9 = mM
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c9
	if l2 == 2 {
		goto fk
	}
	gJ = 3
	if l2 <= gJ {
		goto fl
	}
	gK = l2
fm:
	ak = 0
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = 0
	if base.B2i32(s == da)|base.B2i32(ak < da) != 0 {
		al = da
		goto ap
	}
	mO = *(*int32)(unsafe.Add(a, uint32(s)))
	if mO <= ak {
		al = 0
		goto ap
	}
	mP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP+ak<<2)))
	al = mQ
ap:
	W = 0
	if base.B2i32(l == W)|0 != 0 {
		aX = W
		goto aq
	}
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if db <= W {
		aX = W
		goto aq
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gM = gL + 0
	mR = *(*int32)(unsafe.Add(a, uint32(gM)))
	if db-1 != W {
		goto fo
	}
	gO = W
fp:
	*(*int32)(unsafe.Add(a, uint32(l))) = gO
	aX = mR
aq:
	mT = *(*int32)(unsafe.Add(a, uint32(al)))
	m.StepsLeft = b - 1
	mU = Fn6501(m, mT, aX)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6496(m, aX)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	X = 0
	if base.B2i32(p == X)|0 != 0 {
		aY = X
		goto ar
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if dc <= X {
		aY = X
		goto ar
	}
	gP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gQ = gP + 0
	mX = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if dc-1 != X {
		goto fq
	}
	gS = X
fr:
	*(*int32)(unsafe.Add(a, uint32(p))) = gS
	aY = mX
ar:
	mZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.StepsLeft = b - 1
	m0 = Fn6501(m, mZ, aY)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6496(m, aY)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	gT = 1
	if m0 == 0 {
		g = n
		d = e
		h = l
		i = f
		j = gT
		goto b
	}
	Y = 0
	if base.B2i32(f == Y)|0 != 0 {
		aZ = Y
		goto as
	}
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	if dd <= Y {
		aZ = Y
		goto as
	}
	gU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gV = gU + 0
	m3 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if dd-1 != Y {
		goto fs
	}
	gX = Y
ft:
	*(*int32)(unsafe.Add(a, uint32(f))) = gX
	aZ = m3
as:
	m5 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	m.StepsLeft = b - 1
	m6 = Fn6501(m, m5, aZ)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6496(m, aZ)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	if m6 == 0 {
		g = n
		d = e
		h = l
		i = f
		j = gT
		goto b
	}
	gY = ak + 1
	if gK-2 != gY {
		ak = gY
		goto fn
	}
	g = 1
	d = e
	h = l
	i = f
	j = 0
	goto b
e0:
	gm = gl
	goto e1
e3:
	gn = ai + 1
	if gm-2 == gn {
		goto ai
	}
	ai = gn
	goto e2
fa:
	gr = (c0 + -1) << 2
	if gr != 0 {
		goto fu
	}
fv:
	mD = *(*int32)(unsafe.Add(a, uint32(l)))
	gs = mD - 1
	goto fb
fu:
	base.MemoryCopy(m, gq, gp+4, gr)
	goto fv
fc:
	gv = (c2 + -1) << 2
	if gv != 0 {
		goto fw
	}
fx:
	mG = *(*int32)(unsafe.Add(a, uint32(l)))
	gw = mG - 1
	goto fd
fw:
	base.MemoryCopy(m, gu, gt+4, gv)
	goto fx
fe:
	gz = (c4 + -1) << 2
	if gz != 0 {
		goto fy
	}
fz:
	mJ = *(*int32)(unsafe.Add(a, uint32(p)))
	gA = mJ - 1
	goto ff
fy:
	base.MemoryCopy(m, gy, gx+4, gz)
	goto fz
fg:
	gD = (c6 + -1) << 2
	if gD != 0 {
		goto fA
	}
fB:
	mL = *(*int32)(unsafe.Add(a, uint32(p)))
	gE = mL - 1
	goto fh
fA:
	base.MemoryCopy(m, gC, gB+4, gD)
	goto fB
fi:
	gH = (c8 + -1) << 2
	if gH != 0 {
		goto fC
	}
fD:
	mN = *(*int32)(unsafe.Add(a, uint32(f)))
	gI = mN - 1
	goto fj
fC:
	base.MemoryCopy(m, gG, gF+4, gH)
	goto fD
fk:
	g = 1
	d = e
	h = l
	i = f
	j = J
	goto b
fl:
	gK = gJ
	goto fm
fo:
	gN = (db + -1) << 2
	if gN != 0 {
		goto fE
	}
fF:
	mS = *(*int32)(unsafe.Add(a, uint32(l)))
	gO = mS - 1
	goto fp
fE:
	base.MemoryCopy(m, gM, gL+4, gN)
	goto fF
fq:
	gR = (dc + -1) << 2
	if gR != 0 {
		goto fG
	}
fH:
	mY = *(*int32)(unsafe.Add(a, uint32(p)))
	gS = mY - 1
	goto fr
fG:
	base.MemoryCopy(m, gQ, gP+4, gR)
	goto fH
fs:
	gW = (dd + -1) << 2
	if gW != 0 {
		goto fI
	}
fJ:
	m4 = *(*int32)(unsafe.Add(a, uint32(f)))
	gX = m4 - 1
	goto ft
fI:
	base.MemoryCopy(m, gV, gU+4, gW)
	goto fJ
aJ:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	g0 = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, g0, 8586552)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	g1 = 0
	m.StepsLeft = b - 1
	Fn11734(m, 4, 524291, g1, g1)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	g2 = g0
	goto aK
aL:
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if g3 != 0 {
		goto fK
	}
	ng = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g4 = ng - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g4
	de = *(*int32)(unsafe.Add(a, uint32(d)+32))
	nh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(nh+g4<<2)))
	if uint32(de) <= uint32(a0) {
		goto at
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = de - a0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = df - a1
	dg = 1
	g5 = (df - dg) & 15
	if a1&dg == 0 {
		di = a1
		dj = g5
		goto au
	}
	dh = 1
	g6 = a1 - dh
	if df&15 != dh {
		di = g6
		dj = g5 - dh
		goto au
	}
	ni = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = nj
	di = g6
	dj = 15
au:
	if de == a0+dg {
		goto at
	}
	g7 = di
	dk = dj
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dk == 0 {
		goto fM
	}
	dl = dk - 1
fN:
	if dl != 0 {
		goto fO
	}
	nm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = nn
	g8 = 15
fP:
	g9 = g7 - 2
	if g9 != 0 {
		g7 = g9
		dk = g8
		goto fL
	}
at:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a0
	goto r
fK:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = g3 - 1
	goto r
fM:
	nk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = nl
	dl = 15
	goto fN
fO:
	g8 = dl - 1
	goto fP
}
func Fn8152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dV, c, bD, dW, i, dX, bE, dY, dZ, d0, bF, d1, bG, d2, d3, d4 int32
	var d5, q, v, d6, d7, d8, d9, ea, eb, ec, ed, bH, ee, ef, ah, L int32
	var eg, eh, w, ai, aj, ak, ei, bI, ej, al, N, bJ, bK, bL, am, bM int32
	var bN, an, ao, bO, bP, ap, aq, bQ, ar, as, bR, at, au, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, ek, av, b0, b1, aw, b2, ax, ay, b3, az, aA int32
	var b4, aB, aC, b5, b6, aD, b7, aE, aF, el, em, b8, b9, en, ca, eo int32
	var ep, aG, D, eq, er, es, et, eu, cb, ev, ew, ex, aH, O, ey, ez int32
	var aI, E, eA, aJ, cc, cd, eB, ce, eC, aK, eD, eE, eF, F, eG, aL int32
	var G, eH, eI, eJ, eK, aM, H, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var cf, aN, eU, eV, eW, eX, eY, x, eZ, aO, aP, r, cg, e0, ch, ci int32
	var cj, I, ck, cl, cm, P, aQ, aR, aS, e1, cn, co, cp, e2, e3, e4 int32
	var cq, e5, J, aT, e6, e7, e8, e9, fa, cr, cs, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ct, ft, fu int32
	var fv, fw, fx, cu, cv, cw, fy, fz, cx, fA, cy, fB, fC, fD, cz, fE int32
	var fF, fG, cA, cB, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, cC, fZ, f0, f1, f2, f3, y, f4, Q, f5 int32
	var K, g, f6, cD, z, f7, h, cE, f8, f9, cF, ga, cG, aU, A, cH int32
	var cI, cJ, aV, cK, gb, cL, cM, j, gc, gd, ge, gf, gg, cN, aW, cO int32
	var gh, gi, gj, cP, gk, gl, gm, aX, cQ, gn, cR, gp, gq, gr, s, aY int32
	var aZ, a0, gs, cS, gt, a1, R, cT, cU, cV, a2, cW, cX, a3, a4, cY int32
	var cZ, a5, a6, c0, a7, a8, c1, a9, ba, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, gu, bb, da, db, bc, dc, bd, be, dd, bf, bg, de, bh, bi, df int32
	var dg, B, dh, gv, bj, bk, gw, gx, di, gy, gz, gA, dj, gB, dk, gC int32
	var e, dl, dm, f, gD, gE, dn, do, gF, gG, gH, dp, S, dq, gI, gJ int32
	var dr, ds, dt, du, dv, t, dw, gK, T, gL, dx, gM, gN, dy, gO, gP int32
	var dz, gQ, gR, dA, dB, dC, dD, dE, bl, bm, U, V, bn, dF, bo, bp int32
	var W, X, bq, dG, Y, br, Z, aa, bs, dH, bt, dI, l, o, n, C int32
	var gS, bu, ab, ac, bv, dJ, bw, dK, dL, bx, ad, by, ae, dM, dN, dO int32
	var bz, bA, af, dP, bB, dQ, dR, bC, p, u, dS, gT, gU, gV, gW, gX int32
	var k, gY, gZ, g0, g1, dT, g2, g3, g4, ag, g5, g6, g7, g8, g9, dU int32
	var ha, hb, d int32
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int64
	_ = gF
	dV = m.G0
	c = dV - 128
	m.G0 = c
	m.StepsLeft = b - 1
	bD = Fn8153(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if bD <= 0 {
		d = bD
		goto b
	}
	i = 1
	switch l0 {
	case 0, 8:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	case 4:
		goto y
	case 5:
		d = i
		goto b
	case 7:
		aT = i
		goto l
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bE = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, bE, 8488292)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	m.StepsLeft = b - 1
	Fn11734(m, 6, 786689, 8778193, c)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d = bE
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
i:
	f4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Q = Fn8414(m, f4)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	f6 = Fn18585(m, g)
	a = m.M
	b = m.StepsLeft
	cD = c + 108
	z = 0
	f7 = m.G0
	h = f7 - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	if base.B2i32(K == z)|base.B2i32(Q == z) != 0 {
		ag = z
		goto j
	}
	cE = 1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if f8 != 104 {
		aU = z
		A = cE
		goto m
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if f9 != 101 {
		aU = z
		A = cE
		goto m
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	ga = base.B2i32(cF != 120)
	if cF != 120 {
		goto z
	}
	cG = 3
A:
	aU = cG
	A = ga
m:
	cH = aU + y
	cI = 0
	if base.B2i32(Q == cI)|base.B2i32(cH == cI) != 0 {
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cJ == 0 {
		goto n
	}
	aV = Q
	cK = cJ
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gb = Fn18578(m, cH, cK)
	a = m.M
	b = m.StepsLeft
	if gb == 0 {
		goto C
	}
	cL = aV + 20
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if cM != 0 {
		aV = cL
		cK = cM
		goto B
	}
n:
	j = 0
D:
	if cD != 0 {
		goto E
	}
F:
	if j == 0 {
		goto c
	}
	gc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch gc - 1 {
	case 0, 1:
		goto G
	default:
		e = 0
	case 3:
		goto H
	case 4:
		goto I
	}
f:
	dl = 1
	if uint32(e) <= uint32(dl) {
		goto J
	}
	dm = e
K:
	m.StepsLeft = b - 1
	f = Fn11737(m, dm, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	if e == 0 {
		goto L
	}
	gE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch gE - 1 {
	case 0, 1:
		goto M
	default:
		k = e
	case 3:
		goto N
	case 4:
		goto O
	}
d:
	hq = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(K))) = hq
	gY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn6498(m, gY)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	ag = 1
j:
	m.G0 = h + 16
	if ag == 0 {
		goto P
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ha = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = hb
	d = 1
	goto b
Q:
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f3 == 7 {
		goto R
	}
S:
	d = aT
	goto b
T:
	switch l0 {
	case 0, 8:
		goto U
	default:
		d = J
		goto b
	}
l:
	e6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch e6 - 1 {
	case 0:
		goto Q
	case 1:
		goto V
	default:
		d = aT
		goto b
	}
v:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if l0 != 7 {
		goto T
	}
	aT = J
	goto l
y:
	eT = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aN
	eU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if eU != 2 {
		goto W
	}
	if l1 == 0 {
		y = cf
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = x
	eZ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if eZ == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 7890280
	aO = l2 + 40
	aP = 50
	r = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = aO + r
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if e0 == 0 {
		goto Z
	}
	ch = r + 1
	if aP != ch {
		r = ch
		goto Y
	}
	cn = 0
	co = x
	cp = aP
aa:
	m.StepsLeft = b - 1
	e2 = Fn18585(m, co)
	a = m.M
	b = m.StepsLeft
	if 3 < uint32(e2+(cn+cp)) {
		y = aO
		goto i
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8488292)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cq = 0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 786691, cq, cq)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	d = -1
	goto b
x:
	eP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if eP != 1 {
		d = i
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if eQ&-4 != 4 {
		d = i
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = eS
	d = i
	goto b
w:
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bF == 0 {
		goto ab
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d5 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if v&49648 != 0 {
		goto ac
	}
ad:
	if v&2048 != 0 {
		goto ae
	}
af:
	if v&1536 != 0 {
		goto ag
	}
ah:
	if v&12288 != 0 {
		goto ai
	}
aj:
	if v&6 != 0 {
		goto ak
	}
al:
	if v&8 == 0 {
		goto k
	}
	eb = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if eb != 0 {
		goto k
	}
g:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8488292)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bH = 0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 147, bH, bH)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	d = -2
	goto b
ab:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bG = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, bG, 8488292)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d3
	m.StepsLeft = b - 1
	Fn11734(m, 6, 524556, 8778193, c+16)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d = bG
	goto b
k:
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	switch ef - 1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
		d = i
		goto b
	case 3:
		goto ao
	case 4:
		goto ap
	case 5:
		goto aq
	case 6:
		goto ar
	}
ac:
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if d6 == 0 {
		goto g
	}
	goto ad
ae:
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if d7 == 0 {
		goto g
	}
	goto af
ag:
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if d8 == 0 {
		goto g
	}
	goto ah
ai:
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if d9 == 0 {
		goto g
	}
	goto aj
ak:
	ea = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if ea == 0 {
		goto g
	}
	goto al
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	H = c + 108
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eM = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eN = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = eN
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = eM
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(H))) = eL
	eO = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = eO
	ho = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(aM))) = hp
	d = i
	goto b
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	G = c + 108
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eI = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eJ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = eJ
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(G))) = eH
	eK = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = eK
	hm = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(aL))) = hn
	d = i
	goto b
aq:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eE = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	F = c + 108
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = eF
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = eE
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(F))) = eD
	eG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = eG
	hk = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(aK))) = hl
	d = i
	goto b
ao:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	E = c + 108
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cd = 0
	if base.B2i32(aJ == cd)|cc == cd {
		goto as
	}
	ce = cc
at:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(E))) = eA
	eC = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = eC
	hi = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(aI))) = hj
	d = i
	goto b
an:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if w != 0 {
		goto au
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	O = c + 108
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = l2 + 20
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(O))) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = ez
	hg = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(aH))) = hh
	d = i
	goto b
am:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = c + 108
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = l2 + 20
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = eh
	hc = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(ah))) = hd
	d = i
	goto b
au:
	if bF == 2 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cb = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, cb, 8488292)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ew
	m.StepsLeft = b - 1
	Fn11734(m, 6, 524556, 8600259, c+32)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	d = cb
	goto b
av:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ak = aj - 1
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if ei&4 != 0 {
		goto aw
	}
	if aj == 0 {
		goto ax
	}
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	av = *(*int32)(unsafe.Add(a, uint32(ek+ak<<2)))
	b0 = 0
	b1 = 16
	aw = int32(uint32(av) >> (uint(b1) % 32))
	if aw != 0 {
		goto ay
	}
	b2 = b0
az:
	if aw != 0 {
		goto aA
	}
	ax = av
aB:
	ay = int32(uint32(ax) >> 8)
	if ay != 0 {
		goto aC
	}
	b3 = 0
aD:
	if ay != 0 {
		goto aE
	}
	az = ax
aF:
	aA = int32(uint32(az) >> 4)
	if aA != 0 {
		goto aG
	}
	b4 = 0
aH:
	if aA != 0 {
		goto aI
	}
	aB = az
aJ:
	aC = int32(uint32(aB) >> 2)
	if aC != 0 {
		goto aK
	}
	b5 = 0
aL:
	if aC != 0 {
		goto aM
	}
	b6 = aB
aN:
	aD = ak<<5 | base.B2i32(av != b0) | b2 | b3 | b4 | b5 + base.B2i32(1 < uint32(b6))
o:
	b7 = base.I32_div_s(aD+7, int32(8))
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = b7
	aE = 0
	m.StepsLeft = b - 1
	aF = Fn11736(m, b7, 8993003, aE)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = aF
	if aF == 0 {
		d = aE
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	if b8 < 0 {
		goto aO
	}
	b9 = 1
	m.StepsLeft = b - 1
	en = Fn6509(m, em, aF, b8, b9, b9)
	a = m.M
	b = m.StepsLeft
	ca = en
aP:
	if ca < 0 {
		goto aQ
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	D = c + 108
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	er = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	es = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = es
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(D))) = eq
	et = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = et
	he = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(aG))) = hf
	d = 1
	goto b
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 0 < bI {
		goto aR
	}
	bY = ai
aS:
	if aj != 0 {
		goto aT
	}
	bZ = 0
aU:
	aD = bZ
	goto o
aR:
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	al = ej
	N = ak
	bJ = ai
	bK = bI
	bL = ai
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != 0 {
		goto aW
	}
	am = -1
aX:
	bM = 0
	bN = 16
	an = *(*int32)(unsafe.Add(a, uint32(al)))
	ao = int32(uint32(an) >> (uint(bN) % 32))
	if ao != 0 {
		goto aY
	}
	bO = bM
aZ:
	bP = 0
	if ao != 0 {
		goto a0
	}
	ap = an
a1:
	aq = int32(uint32(ap) >> 8)
	if aq != 0 {
		goto a2
	}
	bQ = bP
a3:
	if aq != 0 {
		goto a4
	}
	ar = ap
a5:
	as = int32(uint32(ar) >> 4)
	if as != 0 {
		goto a6
	}
	bR = 0
a7:
	if as != 0 {
		goto a8
	}
	at = ar
a9:
	au = int32(uint32(at) >> 2)
	if au != 0 {
		goto ba
	}
	bS = 0
bb:
	if au != 0 {
		goto bc
	}
	bT = at
bd:
	if N != 0 {
		goto be
	}
	bU = bO | base.B2i32(an != bP) | bQ | bR | bS + base.B2i32(1 < uint32(bT))
bf:
	bV = (am^-1)&32 + bJ + bU
	bW = 1
	bX = bK - bW
	if bX != 0 {
		al = al + 4
		N = N - bW
		bJ = bV
		bK = bX
		bL = am
		goto aV
	}
	bY = bV
	goto aS
aW:
	am = bL
	goto aX
aY:
	bO = bN
	goto aZ
a0:
	ap = ao
	goto a1
a2:
	bQ = 8
	goto a3
a4:
	ar = aq
	goto a5
a6:
	bR = 4
	goto a7
a8:
	at = as
	goto a9
ba:
	bS = 2
	goto bb
bc:
	bT = au
	goto bd
be:
	bU = bM
	goto bf
aT:
	bZ = bY
	goto aU
ax:
	aD = 0
	goto o
ay:
	b2 = b1
	goto az
aA:
	ax = aw
	goto aB
aC:
	b3 = 8
	goto aD
aE:
	az = ay
	goto aF
aG:
	b4 = 4
	goto aH
aI:
	aB = aA
	goto aJ
aK:
	b5 = 2
	goto aL
aM:
	b6 = aC
	goto aN
aO:
	ca = -1
	goto aP
aQ:
	eo = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	m.StepsLeft = b - 1
	Fn11740(m, eo, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = 0
	d = aE
	goto b
as:
	m.StepsLeft = b - 1
	eB = Fn18585(m, aJ)
	a = m.M
	b = m.StepsLeft
	ce = eB
	goto at
W:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8488292)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eX
	m.StepsLeft = b - 1
	Fn11734(m, 6, 147, 8721760, c - -64)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	d = aN
	goto b
X:
	y = x
	goto i
Z:
	if r == 49 {
		goto bg
	}
	ci = aO + r
	cj = r ^ -1 + aP
	I = 0
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = I + ci
	cl = x + I
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if cm == 0 {
		goto bi
	}
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(cm)
	P = I + 1
	if cj != P {
		I = P
		goto bh
	}
	aQ = cj
	aR = x + P
	aS = P + ci
p:
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(e1)
	cn = aQ
	co = aR
	cp = r
	goto aa
bg:
	aQ = 0
	aR = x
	aS = cg
	goto p
bi:
	aQ = I
	aR = cl
	aS = ck
	goto p
V:
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	switch e7 - 1 {
	case 0:
		goto bj
	case 1:
		goto bk
	default:
	case 3:
		goto bl
	case 4:
		goto bm
	case 6:
		goto bn
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ct = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, ct, 8488292)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fv
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fu
	m.StepsLeft = b - 1
	Fn11734(m, 6, 524556, 8759061, c+80)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	d = ct
	goto b
bn:
	fo = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fp = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	fq = Fn6731(m, fo, fp, l2+28, 7)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	d = fq
	goto b
bm:
	fk = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fl = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	m.StepsLeft = b - 1
	fm = Fn6724(m, fk, l2+24, fl, l2+20)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	d = fm
	goto b
bl:
	ff = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fg = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	fh = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	m.StepsLeft = b - 1
	fi = Fn6722(m, ff, fg, fh)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	d = fi
	goto b
bk:
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if cs != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	fd = Fn6709(m, cr, l2+20)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if fd != 0 {
		goto q
	}
	d = 0
	goto b
bj:
	e8 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	e9 = Fn6704(m, e8, l2+20)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	d = e9
	goto b
q:
	d = 1
	goto b
bo:
	m.StepsLeft = b - 1
	fb = Fn6719(m, cr, cs)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if fb != 0 {
		goto q
	}
	d = 0
	goto b
U:
	fx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if fx != 1 {
		d = J
		goto b
	}
	if l0 != 0 {
		goto bp
	}
	cu = 28
bq:
	cv = *(*int32)(unsafe.Add(a, uint32(l2+cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if cw != 0 {
		goto br
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if fy == 0 {
		goto bs
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	cz = fD
bt:
	switch cz - 1 {
	case 0:
		goto bu
	case 1:
		goto bv
	default:
	case 3:
		goto bw
	case 4:
		goto bx
	case 6:
		goto by
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cC = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, cC, 8488292)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = f0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 524556, 8759115, c+96)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	d = cC
	goto b
bp:
	cu = 20
	goto bq
by:
	fT = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fU = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	m.StepsLeft = b - 1
	fW = Fn6733(m, fT, fV, cv)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	d = fW
	goto b
bx:
	fP = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fQ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	fR = Fn6727(m, fP, fQ, cv)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	d = fR
	goto b
bw:
	fL = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fM = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	fN = Fn6725(m, fL, fM)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	d = fN
	goto b
bv:
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if cB != 0 {
		goto bz
	}
	m.StepsLeft = b - 1
	fJ = Fn6712(m, cA, J)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	d = fJ
	goto b
bu:
	fE = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	fF = Fn6706(m, fE, J)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	d = fF
	goto b
br:
	cz = cw
	goto bt
bs:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cx = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, cx, 8488292)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cy = 0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 786691, cy, cy)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	d = cx
	goto b
bz:
	m.StepsLeft = b - 1
	fH = Fn6720(m, cA, cB)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	d = fH
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 96
	goto S
z:
	cG = 0
	goto A
C:
	j = aV
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(cD))) = base.B2i32(j != 0)
	goto F
c:
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn6498(m, g3)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	ag = 0
	goto j
bA:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8419958)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	dT = 0
	m.StepsLeft = b - 1
	Fn11734(m, 15, 103, dT, dT)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	goto c
bB:
	m.StepsLeft = b - 1
	gC = Fn18585(m, g)
	a = m.M
	b = m.StepsLeft
	e = gC + 1
	goto f
I:
	if A != 0 {
		e = f6
		goto f
	}
	m.StepsLeft = b - 1
	dk = Fn18585(m, g)
	a = m.M
	b = m.StepsLeft
	if dk&1 != 0 {
		goto bA
	}
	e = int32(uint32(dk) >> 1)
	goto f
H:
	if A != 0 {
		goto bB
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8419958)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	dj = 0
	m.StepsLeft = b - 1
	Fn11734(m, 15, 524550, dj, dj)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto c
G:
	if A == 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	gf = Fn6554(m, h+8, g)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	cN = gf
bD:
	if cN == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aW == 0 {
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cO == 2 {
		goto bE
	}
	aX = aW
	cQ = cO
bF:
	if cQ != 1 {
		s = aX
		goto r
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if base.B2i32(gn != 0) == 0 {
		s = cR
		goto r
	}
	m.StepsLeft = b - 1
	gp = Fn6477(m, cR, 1)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if gp == 0 {
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	s = gr
r:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a0 = aZ - 1
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if gs&4 != 0 {
		goto bG
	}
	if aZ == 0 {
		goto bH
	}
	gu = *(*int32)(unsafe.Add(a, uint32(s)))
	bb = *(*int32)(unsafe.Add(a, uint32(gu+a0<<2)))
	da = 0
	db = 16
	bc = int32(uint32(bb) >> (uint(db) % 32))
	if bc != 0 {
		goto bI
	}
	dc = da
bJ:
	if bc != 0 {
		goto bK
	}
	bd = bb
bL:
	be = int32(uint32(bd) >> 8)
	if be != 0 {
		goto bM
	}
	dd = 0
bN:
	if be != 0 {
		goto bO
	}
	bf = bd
bP:
	bg = int32(uint32(bf) >> 4)
	if bg != 0 {
		goto bQ
	}
	de = 0
bR:
	if bg != 0 {
		goto bS
	}
	bh = bf
bT:
	bi = int32(uint32(bh) >> 2)
	if bi != 0 {
		goto bU
	}
	df = 0
bV:
	if bi != 0 {
		goto bW
	}
	dg = bh
bX:
	B = a0<<5 | base.B2i32(bb != da) | dc | dd | de | df + base.B2i32(1 < uint32(dg))
s:
	if B&7 != 0 {
		goto bY
	}
	dh = B + 8
bZ:
	gv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if gv == 1 {
		goto b0
	}
	bj = B
b1:
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bk == 0 {
		goto b2
	}
	if uint32(bj) <= uint32(bk<<3) {
		e = bk
		goto f
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8419958)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	di = 0
	m.StepsLeft = b - 1
	Fn11734(m, 15, 116, di, di)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto c
bC:
	m.StepsLeft = b - 1
	gd = Fn6552(m, h+8, g)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	cN = gd
	goto bD
bE:
	gh = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if gh == 0 {
		gl = *(*int32)(unsafe.Add(a, uint32(h)+8))
		gm = *(*int32)(unsafe.Add(a, uint32(j)+4))
		aX = gl
		cQ = gm
		goto bF
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8419958)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cP = 0
	m.StepsLeft = b - 1
	Fn11734(m, 15, 122, cP, cP)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	goto c
bG:
	cS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 0 < cS {
		goto b3
	}
	c8 = aY
b4:
	if aZ != 0 {
		goto b5
	}
	c9 = 0
b6:
	B = c9
	goto s
b3:
	gt = *(*int32)(unsafe.Add(a, uint32(s)))
	a1 = gt
	R = a0
	cT = aY
	cU = cS
	cV = aY
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R != 0 {
		goto b8
	}
	a2 = -1
b9:
	cW = 0
	cX = 16
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a4 = int32(uint32(a3) >> (uint(cX) % 32))
	if a4 != 0 {
		goto ca
	}
	cY = cW
cb:
	cZ = 0
	if a4 != 0 {
		goto cc
	}
	a5 = a3
cd:
	a6 = int32(uint32(a5) >> 8)
	if a6 != 0 {
		goto ce
	}
	c0 = cZ
cf:
	if a6 != 0 {
		goto cg
	}
	a7 = a5
ch:
	a8 = int32(uint32(a7) >> 4)
	if a8 != 0 {
		goto ci
	}
	c1 = 0
cj:
	if a8 != 0 {
		goto ck
	}
	a9 = a7
cl:
	ba = int32(uint32(a9) >> 2)
	if ba != 0 {
		goto cm
	}
	c2 = 0
cn:
	if ba != 0 {
		goto co
	}
	c3 = a9
cp:
	if R != 0 {
		goto cq
	}
	c4 = cY | base.B2i32(a3 != cZ) | c0 | c1 | c2 + base.B2i32(1 < uint32(c3))
cr:
	c5 = (a2^-1)&32 + cT + c4
	c6 = 1
	c7 = cU - c6
	if c7 != 0 {
		a1 = a1 + 4
		R = R - c6
		cT = c5
		cU = c7
		cV = a2
		goto b7
	}
	c8 = c5
	goto b4
b8:
	a2 = cV
	goto b9
ca:
	cY = cX
	goto cb
cc:
	a5 = a4
	goto cd
ce:
	c0 = 8
	goto cf
cg:
	a7 = a6
	goto ch
ci:
	c1 = 4
	goto cj
ck:
	a9 = a8
	goto cl
cm:
	c2 = 2
	goto cn
co:
	c3 = ba
	goto cp
cq:
	c4 = cW
	goto cr
b5:
	c9 = c8
	goto b6
bH:
	B = 0
	goto s
bI:
	dc = db
	goto bJ
bK:
	bd = bc
	goto bL
bM:
	dd = 8
	goto bN
bO:
	bf = be
	goto bP
bQ:
	de = 4
	goto bR
bS:
	bh = bg
	goto bT
bU:
	df = 2
	goto bV
bW:
	dg = bi
	goto bX
bY:
	dh = B
	goto bZ
b0:
	bj = dh
	goto b1
b2:
	e = int32(uint32(bj+7) >> 3)
	goto f
J:
	dm = dl
	goto K
L:
	k = 0
	goto d
O:
	if A == 0 {
		goto cs
	}
	if e == 0 {
		k = e
		goto d
	}
	base.MemoryCopy(m, f, g, e)
	k = e
	goto d
N:
	if (f^g)&3 != 0 {
		goto ct
	}
	dC = 0
	dD = base.B2i32(e != dC)
	if g&3 == dC {
		goto cu
	}
	if e == 0 {
		goto cv
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(dE)
	if dE == 0 {
		goto cw
	}
	bl = 1
	bm = f + bl
	U = e - bl
	V = 0
	bn = g + bl
	if base.B2i32(bn&3 == V)|base.B2i32(U == V) == V {
		goto cx
	}
	l = U
	o = bn
	n = bm
	C = base.B2i32(U != V)
h:
	if C == 0 {
		bC = n
		goto t
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if gS == 0 {
		goto cy
	}
	if uint32(l) < 4 {
		ad = l
		by = o
		ae = n
		goto u
	}
	bu = l
	ab = o
	ac = n
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	dJ = -2139062144
	if (16843008-bv|bv)&dJ != dJ {
		dM = bu
		dN = ab
		dO = ac
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bv
	bw = 4
	dK = ac + bw
	dL = ab + bw
	bx = bu - bw
	if 3 < uint32(bx) {
		bu = bx
		ab = dL
		ac = dK
		goto cz
	}
	ad = bx
	by = dL
	ae = dK
u:
	if ad == 0 {
		bC = ae
		goto t
	}
	dM = ad
	dN = by
	dO = ae
cA:
	bz = dM
	bA = dN
	af = dO
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(dP)
	if dP == 0 {
		goto cC
	}
	bB = 1
	dQ = af + bB
	dR = bz - bB
	if dR != 0 {
		bz = dR
		bA = bA + bB
		af = dQ
		goto cB
	}
	bC = dQ
t:
	p = 0
	u = bC
e:
	if p != 0 {
		goto cD
	}
cE:
	k = e - 1
	goto d
M:
	dn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e < 0 {
		goto cF
	}
	do = 1
	m.StepsLeft = b - 1
	gF = Fn6509(m, dn, f, e, do, do)
	a = m.M
	b = m.StepsLeft
cF:
	gG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if gG != 1 {
		k = e
		goto d
	}
	gH = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	if base.B2i32(gH != 0) == 0 {
		k = e
		goto d
	}
	dp = e & 3
	if dp != 0 {
		goto cG
	}
	du = f
	dv = e
cH:
	if uint32(e) < 4 {
		k = e
		goto d
	}
	t = du
	dw = dv
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	T = -1
	gL = gK ^ T
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(gL)
	dx = t + 1
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	gN = gM ^ T
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(gN)
	dy = t + 2
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	gP = gO ^ T
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(gP)
	dz = t + 3
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	gR = gQ ^ T
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(gR)
	dA = 4
	dB = dw - dA
	if dB != 0 {
		t = t + dA
		dw = dB
		goto cI
	}
	k = e
	goto d
cG:
	S = f
	dq = dp
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	gJ = gI ^ -1
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(gJ)
	dr = 1
	ds = S + dr
	dt = dq - dr
	if dt != 0 {
		S = ds
		dq = dt
		goto cJ
	}
	du = ds
	dv = e & -4
	goto cH
ct:
	ad = e
	by = g
	ae = f
	goto u
cu:
	l = e
	o = g
	n = f
	C = dD
	goto h
cv:
	l = e
	o = g
	n = f
	C = dD
	goto h
cw:
	p = e
	u = f
	goto e
cx:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(dF)
	if dF == 0 {
		p = U
		u = bm
		goto e
	}
	bo = 2
	bp = f + bo
	W = e - bo
	X = 0
	bq = g + bo
	if base.B2i32(bq&3 == X)|base.B2i32(W == X) != X {
		l = W
		o = bq
		n = bp
		C = base.B2i32(W != X)
		goto h
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(dG)
	if dG == 0 {
		p = W
		u = bp
		goto e
	}
	Y = 3
	br = f + Y
	Z = e - Y
	aa = 0
	bs = g + Y
	if base.B2i32(bs&Y == aa)|base.B2i32(Z == aa) != aa {
		l = Z
		o = bs
		n = br
		C = base.B2i32(Z != aa)
		goto h
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(dH)
	if dH == 0 {
		p = Z
		u = br
		goto e
	}
	bt = 4
	dI = e - bt
	l = dI
	o = g + bt
	n = f + bt
	C = base.B2i32(dI != 0)
	goto h
cy:
	p = l
	u = n
	goto e
cC:
	p = bz
	u = af
	goto e
cD:
	base.MemoryFill(m, u, int32(0), p)
	goto cE
cs:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dS
	m.StepsLeft = b - 1
	gT = Fn6302(m, f, e, h+12, g)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	if gT != 0 {
		k = e
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn6498(m, gV)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, f, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	ag = dS
	goto j
P:
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if g5 != 0 {
		d = aN
		goto b
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8488292)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eT
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g8
	m.StepsLeft = b - 1
	Fn11734(m, 6, 147, 8504730, c+48)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	d = -2
	goto b
}
func Fn9197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, by, bz, L, aA, N, aB, an, bA, I, x, O, r, bB, Q, R int32
	var s, bC, S, bD, T, bE, U, bF, aC, bG, aD, aE, ao, bH, y, bI int32
	var V, bJ, bK, bL, bM, aF, aG, bN, aH, aI, ap, bO, z, bP, W, bQ int32
	var bR, bS, bT, aJ, aK, aq, bU, aL, aM, ar, bV, A, bW, X, bX, bY int32
	var bZ, b0, aN, as, aO, aP, aQ, aR, aS, aT, at, au, av, b1, aU, aV int32
	var Y, aW, aX, aY, aZ, a0, a1, Z, a2, a3, a4, aw, d, e, ax, f int32
	var c, g, h, i, j, k, l, b2, aa, B, b, b3, C, b4, D, b5 int32
	var E, F, b6, a5, b7, ab, b8, b9, ca, cb, a6, a7, cc, ac, cd, ce int32
	var cf, cg, a8, a9, J, K, ba, ch, ad, ci, cj, ck, cl, bb, bc, bd int32
	var be, bf, bg, bh, n, bi, bj, bk, bl, o, p, q, cm, ae, cn, co int32
	var cp, cq, bm, cr, af, cs, ct, cu, cv, bn, cw, ag, cx, cy, cz, cA int32
	var bo, bp, bq, br, cB, ah, cC, cD, cE, cF, bs, bt, ay, bu, bv, t int32
	var bw, u, ai, bx, v, w, G, H, aj, ak, al, am, P int32
	_ = b1
	az = 0
	by = base.I32_div_s(l1+256, int32(32))
	if base.B2i32(l0 == az)|base.B2i32(l2 == az) != 0 {
		P = -1
		goto a
	}
	if base.B2i32(l1 == 128)|base.B2i32(l1 == 256) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+272)) = by
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	L = 16
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	N = 24
	aB = bz<<(uint(L)%32) | aA<<(uint(N)%32)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	I = 8
	x = aB | (an | bA<<(uint(I)%32))
	O = 2
	r = int32(uint32(l1-128) >> (uint(O) % 32))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	Q = x ^ bB
	R = 14
	s = 1020
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(R)%32))&s)+uint32(_consts[7])))
	S = 22
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(S)%32))&s)+uint32(_consts[8])))
	T = 6
	bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(T)%32))&s)+uint32(_consts[9])))
	U = 255
	bF = *(*int32)(unsafe.Add(a, uint32(Q&U<<(uint(O)%32))+uint32(_consts[10])))
	aC = bC ^ bD ^ bE ^ bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aE = bG<<(uint(L)%32) | aD<<(uint(N)%32)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	y = aE | (ao | bH<<(uint(I)%32))
	bI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[11])))
	V = y ^ bI
	bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(R)%32))&s)+uint32(_consts[7])))
	bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(S)%32))&s)+uint32(_consts[8])))
	bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(T)%32))&s)+uint32(_consts[9])))
	bM = *(*int32)(unsafe.Add(a, uint32(V&U<<(uint(O)%32))+uint32(_consts[10])))
	aF = bJ ^ bK ^ bL ^ bM
	aG = aC ^ aF
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aI = bN<<(uint(L)%32) | aH<<(uint(N)%32)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	z = aI | (ap | bO<<(uint(I)%32))
	bP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	W = z ^ bP
	bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(R)%32))&s)+uint32(_consts[7])))
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(S)%32))&s)+uint32(_consts[8])))
	bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(T)%32))&s)+uint32(_consts[9])))
	bT = *(*int32)(unsafe.Add(a, uint32(W&U<<(uint(O)%32))+uint32(_consts[10])))
	aJ = bQ ^ bR ^ bS ^ bT
	aK = aG ^ aJ
	aq = 16711935
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	aM = bU<<(uint(L)%32) | aL<<(uint(N)%32)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	A = aM | (ar | bV<<(uint(I)%32))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	X = A ^ bW
	bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(R)%32))&s)+uint32(_consts[7])))
	bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(S)%32))&s)+uint32(_consts[8])))
	bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(T)%32))&s)+uint32(_consts[9])))
	b0 = *(*int32)(unsafe.Add(a, uint32(X&U<<(uint(O)%32))+uint32(_consts[10])))
	aN = bX ^ bY ^ bZ ^ b0 ^ aF
	as = aN ^ aJ
	aO = base.I32_rotl(aG^as, L)
	aP = aK<<(uint(I)%32)&-16711936 | int32(uint32(aK)>>(uint(I)%32))&aq ^ aO
	aQ = aP ^ as
	aR = aC ^ aN
	aS = base.I32_rotr(aR&aq, I) | base.I32_rotr(aR, N)&aq
	aT = aO ^ aS
	at = aQ ^ aT
	au = aS ^ aP
	av = 0
	b1 = base.B2i32(uint32(l1) < 129)
	if uint32(l1) < 129 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = 16711935
	aW = 8
	aX = 24
	aY = base.I32_rotr(aV&Y, aW) | base.I32_rotr(aV, aX)&Y
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a0 = base.I32_rotr(aZ&Y, aW) | base.I32_rotr(aZ, aX)&Y
	if uint32(l1) < 193 {
		aw = a0
		d = au
		e = at
		ax = aY
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Z = 16711935
	a2 = 8
	a3 = 24
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aw = a0
	d = au ^ (base.I32_rotr(a1&Z, a2) | base.I32_rotr(a1, a3)&Z)
	e = base.I32_rotr(a4&Z, a2) | base.I32_rotr(a4, a3)&Z ^ at
	ax = aY
b:
	f = 31
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+200)) = e<<(uint(f)%32) | int32(uint32(d)>>(uint(c)%32)) ^ y
	g = 29
	h = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+132)) = e<<(uint(g)%32) | int32(uint32(d)>>(uint(h)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(l2)+76)) = e<<(uint(c)%32) | int32(uint32(d)>>(uint(f)%32)) ^ x
	i = 13
	j = 19
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = e<<(uint(i)%32) | int32(uint32(d)>>(uint(j)%32)) ^ x
	k = aw ^ aQ
	*(*int32)(unsafe.Add(a, uint32(l2)+204)) = d<<(uint(f)%32) | int32(uint32(k)>>(uint(c)%32)) ^ x
	*(*int32)(unsafe.Add(a, uint32(l2)+136)) = d<<(uint(g)%32) | int32(uint32(k)>>(uint(h)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = d<<(uint(c)%32) | int32(uint32(k)>>(uint(f)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(l2))) = d<<(uint(i)%32) | int32(uint32(k)>>(uint(j)%32)) ^ z
	l = ax ^ as ^ aT
	*(*int32)(unsafe.Add(a, uint32(l2)+196)) = l<<(uint(f)%32) | int32(uint32(e)>>(uint(c)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(l2)+192)) = k<<(uint(f)%32) | int32(uint32(l)>>(uint(c)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(l2)+140)) = k<<(uint(g)%32) | int32(uint32(l)>>(uint(h)%32)) ^ x
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = l<<(uint(g)%32) | int32(uint32(e)>>(uint(h)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(l2)+72)) = l<<(uint(c)%32) | int32(uint32(e)>>(uint(f)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = k<<(uint(c)%32) | int32(uint32(l)>>(uint(f)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l<<(uint(i)%32) | int32(uint32(e)>>(uint(j)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k<<(uint(i)%32) | int32(uint32(l)>>(uint(j)%32)) ^ A
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	aa = b2 ^ d
	B = 14
	b = 1020
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(B)%32))&b)+uint32(_consts[10])))
	C = 22
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(C)%32))&b)+uint32(_consts[9])))
	D = 6
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(D)%32))&b)+uint32(_consts[8])))
	E = 255
	F = 2
	b6 = *(*int32)(unsafe.Add(a, uint32(aa&E<<(uint(F)%32))+uint32(_consts[7])))
	a5 = b3 ^ b4 ^ b5 ^ b6
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	ab = b7 ^ e
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(B)%32))&b)+uint32(_consts[10])))
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(C)%32))&b)+uint32(_consts[9])))
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(D)%32))&b)+uint32(_consts[8])))
	cb = *(*int32)(unsafe.Add(a, uint32(ab&E<<(uint(F)%32))+uint32(_consts[7])))
	a6 = b8 ^ b9 ^ ca ^ cb
	a7 = a5 ^ a6
	cc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	ac = cc ^ k
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(B)%32))&b)+uint32(_consts[10])))
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(C)%32))&b)+uint32(_consts[9])))
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(D)%32))&b)+uint32(_consts[8])))
	cg = *(*int32)(unsafe.Add(a, uint32(ac&E<<(uint(F)%32))+uint32(_consts[7])))
	a8 = cd ^ ce ^ cf ^ cg
	a9 = a7 ^ a8
	J = 16711935
	K = 8
	ba = 24
	ch = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	ad = ch ^ l
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(B)%32))&b)+uint32(_consts[10])))
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(C)%32))&b)+uint32(_consts[9])))
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(D)%32))&b)+uint32(_consts[8])))
	cl = *(*int32)(unsafe.Add(a, uint32(ad&E<<(uint(F)%32))+uint32(_consts[7])))
	bb = ci ^ cj ^ ck ^ cl ^ a6
	bc = a8 ^ bb
	bd = a7 ^ bc
	be = base.I32_rotr(a9&J, K) | base.I32_rotr(a9, ba)&J ^ bd
	bf = 16
	bg = base.I32_rotl(bc, bf)
	bh = be ^ bg
	n = bh ^ z
	bi = a5 ^ bb
	bj = -16711936
	bk = bi<<(uint(K)%32)&bj | int32(uint32(bi)>>(uint(K)%32))&J
	bl = bk ^ bd
	o = bl ^ (bg ^ A)
	*(*int32)(unsafe.Add(a, uint32(l2)+156)) = n<<(uint(g)%32) | int32(uint32(o)>>(uint(h)%32)) ^ d
	p = be ^ x ^ bk
	*(*int32)(unsafe.Add(a, uint32(l2)+152)) = p<<(uint(g)%32) | int32(uint32(n)>>(uint(h)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = n<<(uint(c)%32) | int32(uint32(o)>>(uint(f)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(l2)+80)) = p<<(uint(c)%32) | int32(uint32(n)>>(uint(f)%32)) ^ k
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = n<<(uint(i)%32) | int32(uint32(o)>>(uint(j)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = p<<(uint(i)%32) | int32(uint32(n)>>(uint(j)%32)) ^ k
	q = y ^ bh ^ bl
	*(*int32)(unsafe.Add(a, uint32(l2)+148)) = q<<(uint(g)%32) | int32(uint32(p)>>(uint(h)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(l2)+144)) = o<<(uint(g)%32) | int32(uint32(q)>>(uint(h)%32)) ^ k
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = q<<(uint(c)%32) | int32(uint32(p)>>(uint(f)%32)) ^ d
	*(*int32)(unsafe.Add(a, uint32(l2)+88)) = o<<(uint(c)%32) | int32(uint32(q)>>(uint(f)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = q<<(uint(i)%32) | int32(uint32(p)>>(uint(j)%32)) ^ d
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = o<<(uint(i)%32) | int32(uint32(q)>>(uint(j)%32)) ^ e
	cm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	ae = p ^ cm
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(B)%32))&b)+uint32(_consts[7])))
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(C)%32))&b)+uint32(_consts[8])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(D)%32))&b)+uint32(_consts[9])))
	cq = *(*int32)(unsafe.Add(a, uint32(ae&E<<(uint(F)%32))+uint32(_consts[10])))
	bm = cn ^ co ^ cp ^ cq
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	af = q ^ cr
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(B)%32))&b)+uint32(_consts[7])))
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(C)%32))&b)+uint32(_consts[8])))
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(D)%32))&b)+uint32(_consts[9])))
	cv = *(*int32)(unsafe.Add(a, uint32(af&E<<(uint(F)%32))+uint32(_consts[10])))
	bn = cs ^ ct ^ cu ^ cv
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20])))
	ag = o ^ cw
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(B)%32))&b)+uint32(_consts[7])))
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(C)%32))&b)+uint32(_consts[8])))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(D)%32))&b)+uint32(_consts[9])))
	cA = *(*int32)(unsafe.Add(a, uint32(ag&E<<(uint(F)%32))+uint32(_consts[10])))
	bo = bn ^ (cx ^ cy ^ cz ^ cA)
	bp = bm ^ bo
	bq = base.I32_rotr(bp&J, K) | base.I32_rotr(bp, ba)&J
	br = bm ^ bn
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	ah = n ^ cB
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(B)%32))&b)+uint32(_consts[7])))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(C)%32))&b)+uint32(_consts[8])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(D)%32))&b)+uint32(_consts[9])))
	cF = *(*int32)(unsafe.Add(a, uint32(ah&E<<(uint(F)%32))+uint32(_consts[10])))
	bs = cC ^ cD ^ cE ^ cF
	bt = br ^ bs
	ay = bo ^ bs
	bu = base.I32_rotl(br^ay, bf)
	bv = bt<<(uint(K)%32)&bj | int32(uint32(bt)>>(uint(K)%32))&J ^ bu
	t = bq ^ d ^ bv
	*(*int32)(unsafe.Add(a, uint32(l2)+188)) = t ^ (ap<<(uint(g)%32) | int32(uint32(A)>>(uint(h)%32)))
	bw = bu ^ bq
	u = bw ^ (l ^ ay)
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = u ^ (ao<<(uint(g)%32) | int32(uint32(x)>>(uint(h)%32)))
	ai = 7
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = t ^ (y<<(uint(c)%32) | int32(uint32(aA)>>(uint(ai)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+116)) = u ^ (z<<(uint(c)%32) | int32(uint32(aL)>>(uint(ai)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = t ^ (y<<(uint(i)%32) | int32(uint32(aB)>>(uint(j)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = u ^ (z<<(uint(i)%32) | int32(uint32(aM)>>(uint(j)%32)))
	bx = ay ^ bv
	v = bx ^ (e ^ bw)
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = v ^ (an<<(uint(g)%32) | int32(uint32(z)>>(uint(h)%32)))
	w = k ^ bx
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = w ^ (ar<<(uint(g)%32) | int32(uint32(y)>>(uint(h)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+120)) = v ^ (A<<(uint(c)%32) | int32(uint32(aD)>>(uint(ai)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = w ^ (x<<(uint(c)%32) | int32(uint32(aH)>>(uint(ai)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = v ^ (A<<(uint(i)%32) | int32(uint32(aE)>>(uint(j)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = w ^ (x<<(uint(i)%32) | int32(uint32(aI)>>(uint(j)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+172)) = w<<(uint(g)%32) | int32(uint32(u)>>(uint(h)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(l2)+168)) = t<<(uint(g)%32) | int32(uint32(w)>>(uint(h)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = v<<(uint(g)%32) | int32(uint32(t)>>(uint(h)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = u<<(uint(g)%32) | int32(uint32(v)>>(uint(h)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(l2)+108)) = v<<(uint(c)%32) | int32(uint32(t)>>(uint(f)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(l2)+104)) = u<<(uint(c)%32) | int32(uint32(v)>>(uint(f)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = w<<(uint(c)%32) | int32(uint32(u)>>(uint(f)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = t<<(uint(c)%32) | int32(uint32(w)>>(uint(f)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = v<<(uint(i)%32) | int32(uint32(t)>>(uint(j)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = u<<(uint(i)%32) | int32(uint32(v)>>(uint(j)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = w<<(uint(i)%32) | int32(uint32(u)>>(uint(j)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = t<<(uint(i)%32) | int32(uint32(w)>>(uint(j)%32)) ^ n
	if uint32(l1) < 129 {
		P = av
		goto a
	}
	G = 31
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+236)) = t<<(uint(G)%32) | int32(uint32(w)>>(uint(H)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(l2)+232)) = v<<(uint(G)%32) | int32(uint32(t)>>(uint(H)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(l2)+228)) = u<<(uint(G)%32) | int32(uint32(v)>>(uint(H)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(l2)+224)) = w<<(uint(G)%32) | int32(uint32(u)>>(uint(H)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(l2)+220)) = p<<(uint(G)%32) | int32(uint32(n)>>(uint(H)%32)) ^ d
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = q<<(uint(G)%32) | int32(uint32(p)>>(uint(H)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(l2)+212)) = o<<(uint(G)%32) | int32(uint32(q)>>(uint(H)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(l2)+208)) = n<<(uint(G)%32) | int32(uint32(o)>>(uint(H)%32)) ^ k
	if uint32(l1) < 193 {
		P = av
		goto a
	}
	aj = 19
	ak = 13
	*(*int32)(unsafe.Add(a, uint32(l2)+268)) = d<<(uint(aj)%32) | int32(uint32(k)>>(uint(ak)%32)) ^ x
	*(*int32)(unsafe.Add(a, uint32(l2)+264)) = e<<(uint(aj)%32) | int32(uint32(d)>>(uint(ak)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(l2)+260)) = l<<(uint(aj)%32) | int32(uint32(e)>>(uint(ak)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(l2)+256)) = k<<(uint(aj)%32) | int32(uint32(l)>>(uint(ak)%32)) ^ z
	al = 31
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+252)) = t ^ (an<<(uint(al)%32) | int32(uint32(z)>>(uint(am)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+248)) = v ^ (ao<<(uint(al)%32) | int32(uint32(x)>>(uint(am)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+244)) = u ^ (ar<<(uint(al)%32) | int32(uint32(y)>>(uint(am)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = w ^ (ap<<(uint(al)%32) | int32(uint32(A)>>(uint(am)%32)))
	P = av
a:
	return P
c:
	if l1 != 192 {
		P = -2
		goto a
	}
	goto d
e:
	aU = 0
	aw = aU
	d = au
	e = at
	ax = aU
	goto b
}
func Fn9791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, tV, aU, tW, tX, tY, tZ, t0, lv, t1, t2, t3, t4, t5, t6, t7 int32
	var lw, t8, t9, ua, ub, uc, ud, ue, uf, lx, ug, uh, ly, bK, lz, ui int32
	var lA, lB, lC, uj, uk, lD, ul, um, aV, un, lE, uo, up, lF, uq, ur int32
	var us, ut, uu, uv, uw, ux, uy, lG, lH, uz, uA, uB, aW, uC, lI, lJ int32
	var bL, uD, n, lK, lL, uE, uF, uG, uH, uI, bM, uJ, lM, uK, uL, uM int32
	var uN, uO, uP, uQ, uR, uS, J, uT, uU, uV, uW, aJ, uX, uY, uZ, u0 int32
	var u1, u2, u3, u4, lN, u5, u6, u7, u8, u9, va, lO, vb, vc, vd, ve int32
	var vf, vg, vh, vi, vj, vk, lP, vl, vm, vn, vo, vp, vq, lQ, vr, vs int32
	var vt, vu, vv, vw, vx, vy, vz, vA, lR, vB, vC, vD, vE, vF, vG, vH int32
	var vI, lS, aX, bN, vJ, vK, vL, vM, aY, aZ, lT, lU, a0, lV, lW, lX int32
	var lY, vN, vO, vP, vQ, a1, a2, a3, lZ, l4, vR, vS, vT, a4, vU, I int32
	var l5, vV, vW, vX, bO, l6, l7, bP, bQ, l8, l9, bR, ma, mb, mc, md int32
	var me, bS, mf, aO, vY, Z, a5, bT, mg, a6, mh, a7, mi, mj, mk, ml int32
	var mm, mn, mo, bU, mp, K, mq, mr, ms, mt, mu, mv, mw, mx, my, mz int32
	var mA, mB, mC, mD, mE, mF, bV, L, mG, mH, mI, mJ, mK, mL, mM, mN int32
	var mO, mP, mQ, mR, mS, mT, mU, mV, mW, a8, a9, bW, mX, ba, mY, mZ int32
	var m0, m1, m2, m3, m4, vZ, aa, m5, bb, bX, m6, bc, m7, bd, m8, m9 int32
	var na, nb, nc, nd, ne, bY, nf, N, ng, nh, ni, nj, nk, nl, nm, nn int32
	var no, np, nq, nr, ns, nt, nu, nv, bZ, O, nw, nx, ny, nz, nA, nB int32
	var nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, be, bf, b0, nN, bg int32
	var nO, nP, nQ, nR, nS, nT, nU, aM, bh, bi, nV, v0, nW, nX, ab, bj int32
	var nY, b1, nZ, n0, aP, v1, bk, v2, n1, b2, n2, aQ, v3, ac, bl, b3 int32
	var n3, bm, n4, bn, n5, n6, n7, n8, n9, oa, ob, b4, oc, P, od, oe int32
	var of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os, b5, Q int32
	var ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI int32
	var oJ, bo, bp, b6, oK, bq, oL, oM, oN, oO, oP, oQ, oR, v4, ad, oS int32
	var br, b7, oT, bs, oU, bt, oV, oW, oX, oY, oZ, o0, o1, b8, o2, R int32
	var o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi int32
	var b9, S, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw int32
	var px, py, pz, bu, bv, ca, pA, bw, pB, pC, pD, pE, pF, pG, pH, v5 int32
	var pI, v6, v7, pJ, pK, pL, aN, cb, cc, cd, v8, v9, X, pM, bx, ce int32
	var pN, by, pO, bz, pP, pQ, pR, pS, pT, pU, pV, bA, bB, pW, pX, bC int32
	var pY, pZ, p0, p1, p2, p3, p4, cf, p5, T, p6, p7, p8, p9, qa, qb int32
	var qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, cg, U, qm, qn, qo, qp int32
	var qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, bD, bE, ch int32
	var qD, bF, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, wa, aR, ci, qO int32
	var cj, wb, qP, qQ, wc, wd, we, wf, ae, ck, qR, qS, qT, qU, cl, qV int32
	var bG, qW, aS, bH, qX, qY, qZ, q0, q1, q2, q3, q4, cm, q5, wg, wh int32
	var wi, wj, wk, wl, q6, q7, wm, wn, wo, V int32
	var wp, wq, wr, ws, wt, wu, wv, ww, aK, q8, Y, cn, q9, ra, rb, aL int64
	var wx, wy, co, rc, wz, wA, wB, wC, wD, wE, wF, wG, cp, rd, c, o int64
	var p, cq, wH, af, cr, re, cs, ag, ct, cu, ah, cv, cw, rf, cx, wI int64
	var cy, rg, cz, cA, cB, cC, cD, cE, cF, rh, cG, wJ, cH, ri, cI, cJ int64
	var cK, cL, cM, cN, rj, cO, wK, cP, rk, cQ, cR, cS, cT, cU, cV, cW int64
	var rl, cX, rm, cY, cZ, c0, c1, c2, c3, c4, rn, c5, ro, c6, c7, c8 int64
	var c9, da, db, rp, dc, rq, dd, de, df, dg, dh, rr, di, rs, dj, rt int64
	var d, q, r, dk, wL, ai, dl, ru, dm, aj, dn, do, ak, dp, dq, rv int64
	var dr, wM, ds, rw, dt, du, dv, dw, dx, dy, dz, rx, dA, wN, dB, ry int64
	var dC, dD, dE, dF, dG, dH, rz, dI, wO, dJ, rA, dK, dL, dM, dN, dO int64
	var dP, dQ, rB, dR, rC, dS, dT, dU, dV, dW, dX, dY, rD, dZ, rE, d0 int64
	var d1, d2, d3, d4, d5, rF, d6, rG, d7, d8, d9, ea, eb, rH, ec, rI int64
	var wP, wQ, wR, wS, wT, wU, wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4 int64
	var ed, rJ, e, s, t, ee, w5, al, ef, rK, eg, am, eh, ei, an, ej int64
	var ek, rL, el, w6, em, rM, en, eo, ep, eq, er, es, et, rN, eu, w7 int64
	var ev, rO, ew, ex, ey, ez, eA, eB, rP, eC, w8, eD, rQ, eE, eF, eG int64
	var eH, eI, eJ, eK, rR, eL, rS, eM, eN, eO, eP, eQ, eR, eS, rT, eT int64
	var rU, eU, eV, eW, eX, eY, eZ, rV, e0, rW, e1, e2, e3, e4, e5, rX int64
	var e6, rY, e7, rZ, f, u, v, e8, w9, ao, e9, r0, fa, ap, fb, fc int64
	var aq, fd, fe, r1, ff, xa, fg, r2, fh, fi, fj, fk, fl, fm, fn, r3 int64
	var fo, xb, fp, r4, fq, fr, fs, ft, fu, fv, r5, fw, xc, fx, r6, fy int64
	var fz, fA, fB, fC, fD, fE, r7, fF, r8, fG, fH, fI, fJ, fK, fL, fM int64
	var r9, fN, sa, fO, fP, fQ, fR, fS, fT, sb, fU, sc, fV, fW, fX, fY int64
	var fZ, sd, f0, se, xd, xe, xf, xg, xh, xi, xj, xk, f1, bI, sf, xl int64
	var xm, xn, xo, xp, xq, xr, xs, f2, sg, g, w, x, f3, xt, ar, f4 int64
	var sh, f5, as, f6, f7, at, f8, f9, si, ga, xu, gb, sj, gc, gd, ge int64
	var gf, gg, gh, gi, sk, gj, xv, gk, sl, gl, gm, gn, gp, gq, gr, sm int64
	var gs, xw, gt, sn, gu, gv, gw, gx, gy, gz, gA, so, gB, sp, gC, gD int64
	var gE, gF, gG, gH, gI, sq, gJ, sr, gK, gL, gM, gN, gO, gP, ss, gQ int64
	var st, gR, gS, gT, gU, gV, su, gW, sv, gX, sw, h, y, z, gY, xx int64
	var au, gZ, sx, g0, av, g1, g2, aw, g3, g4, sy, g5, xy, g6, sz, g7 int64
	var g8, g9, ha, hb, hc, hd, sA, he, xz, hf, sB, hg, hh, hi, hj, hk int64
	var hl, sC, hm, xA, hn, sD, ho, hp, hq, hr, hs, ht, hu, sE, hv, sF int64
	var hw, hx, hy, hz, hA, hB, hC, sG, hD, sH, hE, hF, hG, hH, hI, hJ int64
	var sI, hK, sJ, hL, hM, hN, hO, hP, sK, hQ, sL, xB, xC, xD, xE, xF int64
	var xG, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, hR, sM, i, A, B int64
	var hS, xR, ax, hT, sN, hU, ay, hV, hW, az, hX, hY, sO, hZ, xS, h0 int64
	var sP, h1, h2, h3, h4, h5, h6, h7, sQ, h8, xT, h9, sR, ia, ib, ic int64
	var id, ie, ig, sS, ih, xU, ii, sT, ij, ik, il, im, in, io, ip, sU int64
	var iq, sV, ir, is, it, iu, iv, iw, ix, sW, iy, sX, iz, iA, iB, iC int64
	var iD, iE, sY, iF, sZ, iG, iH, iI, iJ, iK, s0, iL, s1, iM, s2, j int64
	var C, D, iN, xV, aA, iO, s3, iP, aB, iQ, iR, aC, iS, iT, s4, iU int64
	var xW, iV, s5, iW, iX, iY, iZ, i0, i1, i2, s6, i3, xX, i4, s7, i5 int64
	var i6, i7, i8, i9, ja, s8, jb, xY, jc, s9, jd, je, jf, jg, jh, ji int64
	var jj, ta, jk, tb, jl, jm, jn, jo, jp, jq, jr, tc, js, td, jt, ju int64
	var jv, jw, jx, jy, te, jz, tf, jA, jB, jC, jD, jE, tg, jF, th, xZ int64
	var x0, x1, x2, x3, x4, x5, x6, ti, tj, tk, bJ, aT, tl, tm, x7, x8 int64
	var x9, ya, yb, yc, yd, ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, jG int64
	var tn, k, E, F, jH, yo, aD, jI, to, jJ, aE, jK, jL, aF, jM, jN int64
	var tp, jO, yp, jP, tq, jQ, jR, jS, jT, jU, jV, jW, tr, jX, yq, jY int64
	var ts, jZ, j0, j1, j2, j3, j4, tt, j5, yr, j6, tu, j7, j8, j9, ka int64
	var kb, kc, kd, tv, ke, tw, kf, kg, kh, ki, kj, kk, kl, tx, km, ty int64
	var kn, ko, kp, kq, kr, ks, tz, kt, tA, ku, kv, kw, kx, ky, tB, kz int64
	var tC, kA, tD, l, G, H, kB, ys, aG, kC, tE, kD, aH, kE, kF, aI int64
	var kG, kH, tF, kI, yt, kJ, tG, kK, kL, kM, kN, kO, kP, kQ, tH, kR int64
	var yu, kS, tI, kT, kU, kV, kW, kX, kY, tJ, kZ, yv, k0, tK, k1, k2 int64
	var k3, k4, k5, k6, k7, tL, k8, tM, k9, la, lb, lc, ld, le, lf, tN int64
	var lg, tO, lh, li, lj, lk, ll, lm, tP, ln, tQ, lo, lp, lq, lr, ls int64
	var tR, lt, tS, yw, yx, yy, yz, yA, yB, yC, yD, tT, lu, tU, yE, yF int64
	var yG, yH, yI, yJ, yK, yL, yM int64
	_ = vE
	W = 0
	tV = m.G0
	aU = tV - 16
	m.G0 = aU
	m.StepsLeft = b - 1
	tW = Fn9792(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	if tW == 0 {
		V = W
		goto c
	}
	tY = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if tY != 0 {
		goto g
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	t0 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	lv = Fn8645(m, tZ, 8764727, t0)
	a = m.M
	b = m.StepsLeft
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = lv
	if lv != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8640370)
	a = m.M
	b = m.StepsLeft
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11734(m, 57, 150, 8764714, 0)
	a = m.M
	b = m.StepsLeft
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	V = W
c:
	m.G0 = aU + 16
	m.StepsLeft = b
	return V
a:
	m.StepsLeft = b
	return 0
g:
	t5 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if t5 != 0 {
		goto h
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	t7 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	lw = Fn8447(m, t6, 8881229, t7)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = lw
	if lw != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8640370)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11734(m, 57, 129, 8881216, 0)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	V = W
	goto c
h:
	uc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uc != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8640370)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	lx = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 131, lx, lx)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	V = W
	goto c
s:
	uh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uh != l2 {
		goto t
	}
u:
	uq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if 3 <= uint32(uq) {
		goto v
	}
	uu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 2 <= uint32(uu) {
		goto w
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(lG) < uint32(lH<<3) {
		goto x
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aW
	uC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = uC
	lI = 2
	lJ = lH << (uint(lI) % 32)
	bL = base.I32_div_u_s(lG, lJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = bL * lJ
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bL << (uint(lI) % 32)
	uD = m.G0
	n = uD - 1104
	m.G0 = n
	if l0 == aW {
		a4 = aW
		goto e
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if 4194303 < uint32(lK) {
		a4 = aW
		goto e
	}
	lL = lK << 10
	uE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uE != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	uH = Fn11737(m, lL, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	bM = uH
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bM
	if bM == 0 {
		goto A
	}
	uM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	uO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	uP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	uQ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	uR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	J = Fn8429(m)
	a = m.M
	b = m.StepsLeft
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	uU = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	uV = Fn8436(m, J, uU, 0)
	a = m.M
	b = m.StepsLeft
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	if uV != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uS
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 0
	aJ = n + 80
	m.StepsLeft = b - 1
	uX = Fn8437(m, J, aJ, 4)
	a = m.M
	b = m.StepsLeft
	uY = m.ExcPending
	if uY != 0 {
		goto a
	}
	if uX != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uR
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 1
	m.StepsLeft = b - 1
	uZ = Fn8437(m, J, aJ, 4)
	a = m.M
	b = m.StepsLeft
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	if uZ != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uQ
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 2
	m.StepsLeft = b - 1
	u1 = Fn8437(m, J, aJ, 4)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	if u1 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uP
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 3
	m.StepsLeft = b - 1
	u3 = Fn8437(m, J, aJ, 4)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	if u3 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uO
	lN = 4
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = lN
	m.StepsLeft = b - 1
	u5 = Fn8437(m, J, aJ, lN)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	if u5 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uN
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 5
	m.StepsLeft = b - 1
	u7 = Fn8437(m, J, aJ, 4)
	a = m.M
	b = m.StepsLeft
	u8 = m.ExcPending
	if u8 != 0 {
		goto a
	}
	if u7 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uM
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 6
	m.StepsLeft = b - 1
	u9 = Fn8437(m, J, aJ, 4)
	a = m.M
	b = m.StepsLeft
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	if u9 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 7
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lO == 0 {
		goto i
	}
	vb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	vc = Fn8437(m, J, lO, vb)
	a = m.M
	b = m.StepsLeft
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	if vc != 1 {
		goto b
	}
	ve = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ve == 0 {
		goto i
	}
	vf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn6408(m, vf, vg)
	a = m.M
	b = m.StepsLeft
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
i:
	vi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = vi
	m.StepsLeft = b - 1
	vj = Fn8437(m, J, n+80, 4)
	a = m.M
	b = m.StepsLeft
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	if vj != 1 {
		goto b
	}
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if lP != 0 {
		goto B
	}
C:
	vo = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = vo
	m.StepsLeft = b - 1
	vp = Fn8437(m, J, n+80, 4)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	if vp != 1 {
		goto b
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if lQ == 0 {
		goto j
	}
	vr = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	vs = Fn8437(m, J, lQ, vr)
	a = m.M
	b = m.StepsLeft
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	if vs != 1 {
		goto b
	}
	vu = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if vu == 0 {
		goto j
	}
	vv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	vw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn6408(m, vv, vw)
	a = m.M
	b = m.StepsLeft
	vx = m.ExcPending
	if vx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
j:
	vy = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = vy
	m.StepsLeft = b - 1
	vz = Fn8437(m, J, n+80, 4)
	a = m.M
	b = m.StepsLeft
	vA = m.ExcPending
	if vA != 0 {
		goto a
	}
	if vz != 1 {
		goto b
	}
	lR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if lR != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 64
	m.StepsLeft = b - 1
	vE = Fn8439(m, J, n, n+76)
	a = m.M
	b = m.StepsLeft
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn8430(m, J)
	a = m.M
	b = m.StepsLeft
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6408(m, n - -64, 8)
	a = m.M
	b = m.StepsLeft
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	vI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if vI != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn6408(m, n+80, 1024)
	a = m.M
	b = m.StepsLeft
	vS = m.ExcPending
	if vS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6408(m, n, 72)
	a = m.M
	b = m.StepsLeft
	vT = m.ExcPending
	if vT != 0 {
		goto a
	}
	a4 = 1
e:
	m.G0 = n + 1104
	if a4 == 0 {
		V = W
		goto c
	}
	vU = m.G0
	I = vU - 3072
	m.G0 = I
	l5 = 1
	vV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if vV != l5 {
		goto H
	}
	vW = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if vW == 0 {
		cj = l5
		goto k
	}
	vX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bO = vX
	aK = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q8 = 0
	l6 = base.B2i32(aK != q8)
	l7 = bO
	bP = bO
	bQ = 0
	Y = q8
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l7 == 0 {
		goto K
	}
	cn = 0
	q9 = 1
	ra = (Y | aK) & 4294967295
	rb = Y + q9
	l8 = base.I32_wrap_i64(Y)
	l9 = bP
	bR = 0
	aL = cn
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ma = 1024
	base.MemoryFill(m, I+ma, int32(0), ma)
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	mc = mb - 1
	switch mc {
	case 0:
		goto l
	case 1:
		goto M
	default:
	}
m:
	co = 0
	if ra != co {
		aM = 0
		f1 = co
		goto n
	}
	me = 2
	if 1 < uint32(mc) {
		aM = me
		f1 = co
		goto n
	}
	rc = 1
	*(*int64)(unsafe.Add(a, uint32(I)+1072)) = rc
	bS = 1024
	mf = 2048
	aO = I + mf
	vY = m.G0
	Z = vY - mf
	m.G0 = Z
	base.MemoryCopy(m, Z+bS, I+bS, bS)
	a5 = -1024
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = 1024
	mg = Z + bT
	a6 = mg + a5
	mh = a6 + bT
	wz = *(*int64)(unsafe.Add(a, uint32(mh)))
	a7 = I + a5
	wA = *(*int64)(unsafe.Add(a, uint32(a7+bT)))
	*(*int64)(unsafe.Add(a, uint32(mh))) = wz ^ wA
	mi = 1032
	mj = a6 + mi
	wB = *(*int64)(unsafe.Add(a, uint32(mj)))
	wC = *(*int64)(unsafe.Add(a, uint32(a7+mi)))
	*(*int64)(unsafe.Add(a, uint32(mj))) = wB ^ wC
	mk = 1040
	ml = a6 + mk
	wD = *(*int64)(unsafe.Add(a, uint32(ml)))
	wE = *(*int64)(unsafe.Add(a, uint32(a7+mk)))
	*(*int64)(unsafe.Add(a, uint32(ml))) = wD ^ wE
	mm = 1048
	mn = a6 + mm
	wF = *(*int64)(unsafe.Add(a, uint32(mn)))
	wG = *(*int64)(unsafe.Add(a, uint32(a7+mm)))
	*(*int64)(unsafe.Add(a, uint32(mn))) = wF ^ wG
	mo = a5 + 32
	if mo != 0 {
		a5 = mo
		goto N
	}
	base.MemoryCopy(m, Z, mg, int32(1024))
	bU = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mp = 1024
	K = Z + mp + bU
	mq = K + 56
	cp = *(*int64)(unsafe.Add(a, uint32(mq)))
	mr = K + 24
	rd = *(*int64)(unsafe.Add(a, uint32(mr)))
	c = 1
	o = 8589934590
	p = 4294967295
	cq = cp + rd + rd<<(uint(c)%64)&o*(cp&p)
	ms = K + 120
	wH = *(*int64)(unsafe.Add(a, uint32(ms)))
	af = 32
	cr = base.I64_rotl(cq^wH, af)
	mt = K + 88
	re = *(*int64)(unsafe.Add(a, uint32(mt)))
	cs = cr + re + re<<(uint(c)%64)&o*(cr&p)
	ag = 40
	ct = base.I64_rotl(cs^cp, ag)
	cu = ct + cq + cq<<(uint(c)%64)&o*(ct&p)
	ah = 48
	cv = base.I64_rotl(cu^cr, ah)
	mu = K + 40
	cw = *(*int64)(unsafe.Add(a, uint32(mu)))
	mv = K + 8
	rf = *(*int64)(unsafe.Add(a, uint32(mv)))
	cx = cw + rf + rf<<(uint(c)%64)&o*(cw&p)
	mw = K + 104
	wI = *(*int64)(unsafe.Add(a, uint32(mw)))
	cy = base.I64_rotl(cx^wI, af)
	mx = K + 72
	rg = *(*int64)(unsafe.Add(a, uint32(mx)))
	cz = cy + rg + rg<<(uint(c)%64)&o*(cy&p)
	cA = base.I64_rotl(cz^cw, ag)
	cB = cA + cx + cx<<(uint(c)%64)&o*(cA&p)
	cC = base.I64_rotl(cB^cy, ah)
	cD = cC + cz + cz<<(uint(c)%64)&o*(cC&p)
	cE = base.I64_rotl(cD^cA, c)
	my = K + 32
	cF = *(*int64)(unsafe.Add(a, uint32(my)))
	rh = *(*int64)(unsafe.Add(a, uint32(K)))
	cG = cF + rh + rh<<(uint(c)%64)&o*(cF&p)
	mz = K + 96
	wJ = *(*int64)(unsafe.Add(a, uint32(mz)))
	cH = base.I64_rotl(cG^wJ, af)
	mA = K - -64
	ri = *(*int64)(unsafe.Add(a, uint32(mA)))
	cI = cH + ri + ri<<(uint(c)%64)&o*(cH&p)
	cJ = base.I64_rotl(cI^cF, ag)
	cK = cJ + cG + cG<<(uint(c)%64)&o*(cJ&p)
	cL = cE + cK + cK<<(uint(c)%64)&o*(cE&p)
	cM = base.I64_rotl(cv^cL, af)
	mB = K + 48
	cN = *(*int64)(unsafe.Add(a, uint32(mB)))
	mC = K + 16
	rj = *(*int64)(unsafe.Add(a, uint32(mC)))
	cO = cN + rj + rj<<(uint(c)%64)&o*(cN&p)
	mD = K + 112
	wK = *(*int64)(unsafe.Add(a, uint32(mD)))
	cP = base.I64_rotl(cO^wK, af)
	mE = K + 80
	rk = *(*int64)(unsafe.Add(a, uint32(mE)))
	cQ = cP + rk + rk<<(uint(c)%64)&o*(cP&p)
	cR = base.I64_rotl(cQ^cN, ag)
	cS = cR + cO + cO<<(uint(c)%64)&o*(cR&p)
	cT = base.I64_rotl(cS^cP, ah)
	cU = cT + cQ + cQ<<(uint(c)%64)&o*(cT&p)
	cV = cM + cU + cU<<(uint(c)%64)&o*(cM&p)
	cW = base.I64_rotl(cV^cE, ag)
	rl = cW + cL + cL<<(uint(c)%64)&o*(cW&p)
	*(*int64)(unsafe.Add(a, uint32(K))) = rl
	cX = base.I64_rotl(rl^cM, ah)
	*(*int64)(unsafe.Add(a, uint32(ms))) = cX
	rm = cX + cV + cV<<(uint(c)%64)&o*(cX&p)
	*(*int64)(unsafe.Add(a, uint32(mE))) = rm
	*(*int64)(unsafe.Add(a, uint32(mu))) = base.I64_rotl(cW^rm, c)
	cY = cv + cs + cs<<(uint(c)%64)&o*(cv&p)
	cZ = base.I64_rotl(cU^cR, c)
	c0 = cZ + cB + cB<<(uint(c)%64)&o*(cZ&p)
	c1 = base.I64_rotl(cK^cH, ah)
	c2 = base.I64_rotl(c0^c1, af)
	c3 = cY + c2 + c2<<(uint(c)%64)&o*(cY&p)
	c4 = base.I64_rotl(c3^cZ, ag)
	rn = c4 + c0 + c0<<(uint(c)%64)&o*(c4&p)
	c5 = base.I64_rotl(rn^c2, ah)
	*(*int64)(unsafe.Add(a, uint32(mz))) = c5
	*(*int64)(unsafe.Add(a, uint32(mv))) = rn
	ro = c5 + c3 + c3<<(uint(c)%64)&o*(c5&p)
	*(*int64)(unsafe.Add(a, uint32(mt))) = ro
	*(*int64)(unsafe.Add(a, uint32(mB))) = base.I64_rotl(ro^c4, c)
	c6 = base.I64_rotl(cY^ct, c)
	c7 = c6 + cS + cS<<(uint(c)%64)&o*(c6&p)
	c8 = base.I64_rotl(c7^cC, af)
	c9 = c1 + cI + cI<<(uint(c)%64)&o*(c1&p)
	da = c8 + c9 + c9<<(uint(c)%64)&o*(c8&p)
	db = base.I64_rotl(da^c6, ag)
	rp = db + c7 + c7<<(uint(c)%64)&o*(db&p)
	dc = base.I64_rotl(rp^c8, ah)
	*(*int64)(unsafe.Add(a, uint32(mw))) = dc
	*(*int64)(unsafe.Add(a, uint32(mC))) = rp
	rq = dc + da + da<<(uint(c)%64)&o*(dc&p)
	*(*int64)(unsafe.Add(a, uint32(mA))) = rq
	*(*int64)(unsafe.Add(a, uint32(mq))) = base.I64_rotl(rq^db, c)
	dd = base.I64_rotl(c9^cJ, c)
	de = cu + dd + dd<<(uint(c)%64)&o*(cu&p)
	df = base.I64_rotl(de^cT, af)
	dg = df + cD + cD<<(uint(c)%64)&o*(df&p)
	dh = base.I64_rotl(dg^dd, ag)
	rr = dh + de + de<<(uint(c)%64)&o*(dh&p)
	di = base.I64_rotl(rr^df, ah)
	*(*int64)(unsafe.Add(a, uint32(mD))) = di
	*(*int64)(unsafe.Add(a, uint32(mr))) = rr
	rs = dg + di + dg<<(uint(c)%64)&o*(di&p)
	*(*int64)(unsafe.Add(a, uint32(mx))) = rs
	*(*int64)(unsafe.Add(a, uint32(my))) = base.I64_rotl(dh^rs, c)
	mF = bU + 128
	if mF != mp {
		bU = mF
		goto O
	}
	bV = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = Z + 1024 + bV
	mG = L + 392
	dj = *(*int64)(unsafe.Add(a, uint32(mG)))
	mH = L + 136
	rt = *(*int64)(unsafe.Add(a, uint32(mH)))
	d = 1
	q = 8589934590
	r = 4294967295
	dk = dj + rt + rt<<(uint(d)%64)&q*(dj&r)
	mI = L + 904
	wL = *(*int64)(unsafe.Add(a, uint32(mI)))
	ai = 32
	dl = base.I64_rotl(dk^wL, ai)
	mJ = L + 648
	ru = *(*int64)(unsafe.Add(a, uint32(mJ)))
	dm = dl + ru + ru<<(uint(d)%64)&q*(dl&r)
	aj = 40
	dn = base.I64_rotl(dm^dj, aj)
	do = dn + dk + dk<<(uint(d)%64)&q*(dn&r)
	ak = 48
	dp = base.I64_rotl(do^dl, ak)
	mK = L + 264
	dq = *(*int64)(unsafe.Add(a, uint32(mK)))
	mL = L + 8
	rv = *(*int64)(unsafe.Add(a, uint32(mL)))
	dr = dq + rv + rv<<(uint(d)%64)&q*(dq&r)
	mM = L + 776
	wM = *(*int64)(unsafe.Add(a, uint32(mM)))
	ds = base.I64_rotl(dr^wM, ai)
	mN = L + 520
	rw = *(*int64)(unsafe.Add(a, uint32(mN)))
	dt = ds + rw + rw<<(uint(d)%64)&q*(ds&r)
	du = base.I64_rotl(dt^dq, aj)
	dv = du + dr + dr<<(uint(d)%64)&q*(du&r)
	dw = base.I64_rotl(dv^ds, ak)
	dx = dw + dt + dt<<(uint(d)%64)&q*(dw&r)
	dy = base.I64_rotl(dx^du, d)
	mO = L + 256
	dz = *(*int64)(unsafe.Add(a, uint32(mO)))
	rx = *(*int64)(unsafe.Add(a, uint32(L)))
	dA = dz + rx + rx<<(uint(d)%64)&q*(dz&r)
	mP = L + 768
	wN = *(*int64)(unsafe.Add(a, uint32(mP)))
	dB = base.I64_rotl(dA^wN, ai)
	mQ = L + 512
	ry = *(*int64)(unsafe.Add(a, uint32(mQ)))
	dC = dB + ry + ry<<(uint(d)%64)&q*(dB&r)
	dD = base.I64_rotl(dC^dz, aj)
	dE = dD + dA + dA<<(uint(d)%64)&q*(dD&r)
	dF = dy + dE + dE<<(uint(d)%64)&q*(dy&r)
	dG = base.I64_rotl(dp^dF, ai)
	mR = L + 384
	dH = *(*int64)(unsafe.Add(a, uint32(mR)))
	mS = 128
	mT = L + mS
	rz = *(*int64)(unsafe.Add(a, uint32(mT)))
	dI = dH + rz + rz<<(uint(d)%64)&q*(dH&r)
	mU = L + 896
	wO = *(*int64)(unsafe.Add(a, uint32(mU)))
	dJ = base.I64_rotl(dI^wO, ai)
	mV = L + 640
	rA = *(*int64)(unsafe.Add(a, uint32(mV)))
	dK = dJ + rA + rA<<(uint(d)%64)&q*(dJ&r)
	dL = base.I64_rotl(dK^dH, aj)
	dM = dL + dI + dI<<(uint(d)%64)&q*(dL&r)
	dN = base.I64_rotl(dM^dJ, ak)
	dO = dN + dK + dK<<(uint(d)%64)&q*(dN&r)
	dP = dG + dO + dO<<(uint(d)%64)&q*(dG&r)
	dQ = base.I64_rotl(dP^dy, aj)
	rB = dQ + dF + dF<<(uint(d)%64)&q*(dQ&r)
	*(*int64)(unsafe.Add(a, uint32(L))) = rB
	dR = base.I64_rotl(rB^dG, ak)
	*(*int64)(unsafe.Add(a, uint32(mI))) = dR
	rC = dR + dP + dP<<(uint(d)%64)&q*(dR&r)
	*(*int64)(unsafe.Add(a, uint32(mV))) = rC
	*(*int64)(unsafe.Add(a, uint32(mK))) = base.I64_rotl(dQ^rC, d)
	dS = dp + dm + dm<<(uint(d)%64)&q*(dp&r)
	dT = base.I64_rotl(dO^dL, d)
	dU = dT + dv + dv<<(uint(d)%64)&q*(dT&r)
	dV = base.I64_rotl(dE^dB, ak)
	dW = base.I64_rotl(dU^dV, ai)
	dX = dS + dW + dW<<(uint(d)%64)&q*(dS&r)
	dY = base.I64_rotl(dX^dT, aj)
	rD = dY + dU + dU<<(uint(d)%64)&q*(dY&r)
	dZ = base.I64_rotl(rD^dW, ak)
	*(*int64)(unsafe.Add(a, uint32(mP))) = dZ
	*(*int64)(unsafe.Add(a, uint32(mL))) = rD
	rE = dZ + dX + dX<<(uint(d)%64)&q*(dZ&r)
	*(*int64)(unsafe.Add(a, uint32(mJ))) = rE
	*(*int64)(unsafe.Add(a, uint32(mR))) = base.I64_rotl(rE^dY, d)
	d0 = base.I64_rotl(dS^dn, d)
	d1 = d0 + dM + dM<<(uint(d)%64)&q*(d0&r)
	d2 = base.I64_rotl(d1^dw, ai)
	d3 = dV + dC + dC<<(uint(d)%64)&q*(dV&r)
	d4 = d2 + d3 + d3<<(uint(d)%64)&q*(d2&r)
	d5 = base.I64_rotl(d4^d0, aj)
	rF = d5 + d1 + d1<<(uint(d)%64)&q*(d5&r)
	d6 = base.I64_rotl(rF^d2, ak)
	*(*int64)(unsafe.Add(a, uint32(mM))) = d6
	*(*int64)(unsafe.Add(a, uint32(mT))) = rF
	rG = d6 + d4 + d4<<(uint(d)%64)&q*(d6&r)
	*(*int64)(unsafe.Add(a, uint32(mQ))) = rG
	*(*int64)(unsafe.Add(a, uint32(mG))) = base.I64_rotl(rG^d5, d)
	d7 = base.I64_rotl(d3^dD, d)
	d8 = do + d7 + d7<<(uint(d)%64)&q*(do&r)
	d9 = base.I64_rotl(d8^dN, ai)
	ea = d9 + dx + dx<<(uint(d)%64)&q*(d9&r)
	eb = base.I64_rotl(ea^d7, aj)
	rH = eb + d8 + d8<<(uint(d)%64)&q*(eb&r)
	ec = base.I64_rotl(rH^d9, ak)
	*(*int64)(unsafe.Add(a, uint32(mU))) = ec
	*(*int64)(unsafe.Add(a, uint32(mH))) = rH
	rI = ea + ec + ea<<(uint(d)%64)&q*(ec&r)
	*(*int64)(unsafe.Add(a, uint32(mN))) = rI
	*(*int64)(unsafe.Add(a, uint32(mO))) = base.I64_rotl(eb^rI, d)
	mW = bV + 16
	if mW != mS {
		bV = mW
		goto P
	}
	base.MemoryCopy(m, aO, Z, int32(1024))
	a8 = -1024
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = a8 + aO
	bW = 1024
	mX = a9 + bW
	wP = *(*int64)(unsafe.Add(a, uint32(mX)))
	ba = Z + bW + a8
	wQ = *(*int64)(unsafe.Add(a, uint32(ba+bW)))
	*(*int64)(unsafe.Add(a, uint32(mX))) = wP ^ wQ
	mY = 1032
	mZ = a9 + mY
	wR = *(*int64)(unsafe.Add(a, uint32(mZ)))
	wS = *(*int64)(unsafe.Add(a, uint32(ba+mY)))
	*(*int64)(unsafe.Add(a, uint32(mZ))) = wR ^ wS
	m0 = 1040
	m1 = a9 + m0
	wT = *(*int64)(unsafe.Add(a, uint32(m1)))
	wU = *(*int64)(unsafe.Add(a, uint32(ba+m0)))
	*(*int64)(unsafe.Add(a, uint32(m1))) = wT ^ wU
	m2 = 1048
	m3 = a9 + m2
	wV = *(*int64)(unsafe.Add(a, uint32(m3)))
	wW = *(*int64)(unsafe.Add(a, uint32(ba+m2)))
	*(*int64)(unsafe.Add(a, uint32(m3))) = wV ^ wW
	m4 = a8 + 32
	if m4 != 0 {
		a8 = m4
		goto Q
	}
	m.G0 = Z + 2048
	vZ = m.G0
	aa = vZ - 2048
	m.G0 = aa
	m5 = 1024
	base.MemoryCopy(m, aa+m5, aO, m5)
	bb = -1024
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = 1024
	m6 = aa + bX
	bc = m6 + bb
	m7 = bc + bX
	wX = *(*int64)(unsafe.Add(a, uint32(m7)))
	bd = I + bb
	wY = *(*int64)(unsafe.Add(a, uint32(bd+bX)))
	*(*int64)(unsafe.Add(a, uint32(m7))) = wX ^ wY
	m8 = 1032
	m9 = bc + m8
	wZ = *(*int64)(unsafe.Add(a, uint32(m9)))
	w0 = *(*int64)(unsafe.Add(a, uint32(bd+m8)))
	*(*int64)(unsafe.Add(a, uint32(m9))) = wZ ^ w0
	na = 1040
	nb = bc + na
	w1 = *(*int64)(unsafe.Add(a, uint32(nb)))
	w2 = *(*int64)(unsafe.Add(a, uint32(bd+na)))
	*(*int64)(unsafe.Add(a, uint32(nb))) = w1 ^ w2
	nc = 1048
	nd = bc + nc
	w3 = *(*int64)(unsafe.Add(a, uint32(nd)))
	w4 = *(*int64)(unsafe.Add(a, uint32(bd+nc)))
	*(*int64)(unsafe.Add(a, uint32(nd))) = w3 ^ w4
	ne = bb + 32
	if ne != 0 {
		bb = ne
		goto R
	}
	base.MemoryCopy(m, aa, m6, int32(1024))
	bY = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nf = 1024
	N = aa + nf + bY
	ng = N + 56
	ed = *(*int64)(unsafe.Add(a, uint32(ng)))
	nh = N + 24
	rJ = *(*int64)(unsafe.Add(a, uint32(nh)))
	e = 1
	s = 8589934590
	t = 4294967295
	ee = ed + rJ + rJ<<(uint(e)%64)&s*(ed&t)
	ni = N + 120
	w5 = *(*int64)(unsafe.Add(a, uint32(ni)))
	al = 32
	ef = base.I64_rotl(ee^w5, al)
	nj = N + 88
	rK = *(*int64)(unsafe.Add(a, uint32(nj)))
	eg = ef + rK + rK<<(uint(e)%64)&s*(ef&t)
	am = 40
	eh = base.I64_rotl(eg^ed, am)
	ei = eh + ee + ee<<(uint(e)%64)&s*(eh&t)
	an = 48
	ej = base.I64_rotl(ei^ef, an)
	nk = N + 40
	ek = *(*int64)(unsafe.Add(a, uint32(nk)))
	nl = N + 8
	rL = *(*int64)(unsafe.Add(a, uint32(nl)))
	el = ek + rL + rL<<(uint(e)%64)&s*(ek&t)
	nm = N + 104
	w6 = *(*int64)(unsafe.Add(a, uint32(nm)))
	em = base.I64_rotl(el^w6, al)
	nn = N + 72
	rM = *(*int64)(unsafe.Add(a, uint32(nn)))
	en = em + rM + rM<<(uint(e)%64)&s*(em&t)
	eo = base.I64_rotl(en^ek, am)
	ep = eo + el + el<<(uint(e)%64)&s*(eo&t)
	eq = base.I64_rotl(ep^em, an)
	er = eq + en + en<<(uint(e)%64)&s*(eq&t)
	es = base.I64_rotl(er^eo, e)
	no = N + 32
	et = *(*int64)(unsafe.Add(a, uint32(no)))
	rN = *(*int64)(unsafe.Add(a, uint32(N)))
	eu = et + rN + rN<<(uint(e)%64)&s*(et&t)
	np = N + 96
	w7 = *(*int64)(unsafe.Add(a, uint32(np)))
	ev = base.I64_rotl(eu^w7, al)
	nq = N - -64
	rO = *(*int64)(unsafe.Add(a, uint32(nq)))
	ew = ev + rO + rO<<(uint(e)%64)&s*(ev&t)
	ex = base.I64_rotl(ew^et, am)
	ey = ex + eu + eu<<(uint(e)%64)&s*(ex&t)
	ez = es + ey + ey<<(uint(e)%64)&s*(es&t)
	eA = base.I64_rotl(ej^ez, al)
	nr = N + 48
	eB = *(*int64)(unsafe.Add(a, uint32(nr)))
	ns = N + 16
	rP = *(*int64)(unsafe.Add(a, uint32(ns)))
	eC = eB + rP + rP<<(uint(e)%64)&s*(eB&t)
	nt = N + 112
	w8 = *(*int64)(unsafe.Add(a, uint32(nt)))
	eD = base.I64_rotl(eC^w8, al)
	nu = N + 80
	rQ = *(*int64)(unsafe.Add(a, uint32(nu)))
	eE = eD + rQ + rQ<<(uint(e)%64)&s*(eD&t)
	eF = base.I64_rotl(eE^eB, am)
	eG = eF + eC + eC<<(uint(e)%64)&s*(eF&t)
	eH = base.I64_rotl(eG^eD, an)
	eI = eH + eE + eE<<(uint(e)%64)&s*(eH&t)
	eJ = eA + eI + eI<<(uint(e)%64)&s*(eA&t)
	eK = base.I64_rotl(eJ^es, am)
	rR = eK + ez + ez<<(uint(e)%64)&s*(eK&t)
	*(*int64)(unsafe.Add(a, uint32(N))) = rR
	eL = base.I64_rotl(rR^eA, an)
	*(*int64)(unsafe.Add(a, uint32(ni))) = eL
	rS = eL + eJ + eJ<<(uint(e)%64)&s*(eL&t)
	*(*int64)(unsafe.Add(a, uint32(nu))) = rS
	*(*int64)(unsafe.Add(a, uint32(nk))) = base.I64_rotl(eK^rS, e)
	eM = ej + eg + eg<<(uint(e)%64)&s*(ej&t)
	eN = base.I64_rotl(eI^eF, e)
	eO = eN + ep + ep<<(uint(e)%64)&s*(eN&t)
	eP = base.I64_rotl(ey^ev, an)
	eQ = base.I64_rotl(eO^eP, al)
	eR = eM + eQ + eQ<<(uint(e)%64)&s*(eM&t)
	eS = base.I64_rotl(eR^eN, am)
	rT = eS + eO + eO<<(uint(e)%64)&s*(eS&t)
	eT = base.I64_rotl(rT^eQ, an)
	*(*int64)(unsafe.Add(a, uint32(np))) = eT
	*(*int64)(unsafe.Add(a, uint32(nl))) = rT
	rU = eT + eR + eR<<(uint(e)%64)&s*(eT&t)
	*(*int64)(unsafe.Add(a, uint32(nj))) = rU
	*(*int64)(unsafe.Add(a, uint32(nr))) = base.I64_rotl(rU^eS, e)
	eU = base.I64_rotl(eM^eh, e)
	eV = eU + eG + eG<<(uint(e)%64)&s*(eU&t)
	eW = base.I64_rotl(eV^eq, al)
	eX = eP + ew + ew<<(uint(e)%64)&s*(eP&t)
	eY = eW + eX + eX<<(uint(e)%64)&s*(eW&t)
	eZ = base.I64_rotl(eY^eU, am)
	rV = eZ + eV + eV<<(uint(e)%64)&s*(eZ&t)
	e0 = base.I64_rotl(rV^eW, an)
	*(*int64)(unsafe.Add(a, uint32(nm))) = e0
	*(*int64)(unsafe.Add(a, uint32(ns))) = rV
	rW = e0 + eY + eY<<(uint(e)%64)&s*(e0&t)
	*(*int64)(unsafe.Add(a, uint32(nq))) = rW
	*(*int64)(unsafe.Add(a, uint32(ng))) = base.I64_rotl(rW^eZ, e)
	e1 = base.I64_rotl(eX^ex, e)
	e2 = ei + e1 + e1<<(uint(e)%64)&s*(ei&t)
	e3 = base.I64_rotl(e2^eH, al)
	e4 = e3 + er + er<<(uint(e)%64)&s*(e3&t)
	e5 = base.I64_rotl(e4^e1, am)
	rX = e5 + e2 + e2<<(uint(e)%64)&s*(e5&t)
	e6 = base.I64_rotl(rX^e3, an)
	*(*int64)(unsafe.Add(a, uint32(nt))) = e6
	*(*int64)(unsafe.Add(a, uint32(nh))) = rX
	rY = e4 + e6 + e4<<(uint(e)%64)&s*(e6&t)
	*(*int64)(unsafe.Add(a, uint32(nn))) = rY
	*(*int64)(unsafe.Add(a, uint32(no))) = base.I64_rotl(e5^rY, e)
	nv = bY + 128
	if nv != nf {
		bY = nv
		goto S
	}
	bZ = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = aa + 1024 + bZ
	nw = O + 392
	e7 = *(*int64)(unsafe.Add(a, uint32(nw)))
	nx = O + 136
	rZ = *(*int64)(unsafe.Add(a, uint32(nx)))
	f = 1
	u = 8589934590
	v = 4294967295
	e8 = e7 + rZ + rZ<<(uint(f)%64)&u*(e7&v)
	ny = O + 904
	w9 = *(*int64)(unsafe.Add(a, uint32(ny)))
	ao = 32
	e9 = base.I64_rotl(e8^w9, ao)
	nz = O + 648
	r0 = *(*int64)(unsafe.Add(a, uint32(nz)))
	fa = e9 + r0 + r0<<(uint(f)%64)&u*(e9&v)
	ap = 40
	fb = base.I64_rotl(fa^e7, ap)
	fc = fb + e8 + e8<<(uint(f)%64)&u*(fb&v)
	aq = 48
	fd = base.I64_rotl(fc^e9, aq)
	nA = O + 264
	fe = *(*int64)(unsafe.Add(a, uint32(nA)))
	nB = O + 8
	r1 = *(*int64)(unsafe.Add(a, uint32(nB)))
	ff = fe + r1 + r1<<(uint(f)%64)&u*(fe&v)
	nC = O + 776
	xa = *(*int64)(unsafe.Add(a, uint32(nC)))
	fg = base.I64_rotl(ff^xa, ao)
	nD = O + 520
	r2 = *(*int64)(unsafe.Add(a, uint32(nD)))
	fh = fg + r2 + r2<<(uint(f)%64)&u*(fg&v)
	fi = base.I64_rotl(fh^fe, ap)
	fj = fi + ff + ff<<(uint(f)%64)&u*(fi&v)
	fk = base.I64_rotl(fj^fg, aq)
	fl = fk + fh + fh<<(uint(f)%64)&u*(fk&v)
	fm = base.I64_rotl(fl^fi, f)
	nE = O + 256
	fn = *(*int64)(unsafe.Add(a, uint32(nE)))
	r3 = *(*int64)(unsafe.Add(a, uint32(O)))
	fo = fn + r3 + r3<<(uint(f)%64)&u*(fn&v)
	nF = O + 768
	xb = *(*int64)(unsafe.Add(a, uint32(nF)))
	fp = base.I64_rotl(fo^xb, ao)
	nG = O + 512
	r4 = *(*int64)(unsafe.Add(a, uint32(nG)))
	fq = fp + r4 + r4<<(uint(f)%64)&u*(fp&v)
	fr = base.I64_rotl(fq^fn, ap)
	fs = fr + fo + fo<<(uint(f)%64)&u*(fr&v)
	ft = fm + fs + fs<<(uint(f)%64)&u*(fm&v)
	fu = base.I64_rotl(fd^ft, ao)
	nH = O + 384
	fv = *(*int64)(unsafe.Add(a, uint32(nH)))
	nI = 128
	nJ = O + nI
	r5 = *(*int64)(unsafe.Add(a, uint32(nJ)))
	fw = fv + r5 + r5<<(uint(f)%64)&u*(fv&v)
	nK = O + 896
	xc = *(*int64)(unsafe.Add(a, uint32(nK)))
	fx = base.I64_rotl(fw^xc, ao)
	nL = O + 640
	r6 = *(*int64)(unsafe.Add(a, uint32(nL)))
	fy = fx + r6 + r6<<(uint(f)%64)&u*(fx&v)
	fz = base.I64_rotl(fy^fv, ap)
	fA = fz + fw + fw<<(uint(f)%64)&u*(fz&v)
	fB = base.I64_rotl(fA^fx, aq)
	fC = fB + fy + fy<<(uint(f)%64)&u*(fB&v)
	fD = fu + fC + fC<<(uint(f)%64)&u*(fu&v)
	fE = base.I64_rotl(fD^fm, ap)
	r7 = fE + ft + ft<<(uint(f)%64)&u*(fE&v)
	*(*int64)(unsafe.Add(a, uint32(O))) = r7
	fF = base.I64_rotl(r7^fu, aq)
	*(*int64)(unsafe.Add(a, uint32(ny))) = fF
	r8 = fF + fD + fD<<(uint(f)%64)&u*(fF&v)
	*(*int64)(unsafe.Add(a, uint32(nL))) = r8
	*(*int64)(unsafe.Add(a, uint32(nA))) = base.I64_rotl(fE^r8, f)
	fG = fd + fa + fa<<(uint(f)%64)&u*(fd&v)
	fH = base.I64_rotl(fC^fz, f)
	fI = fH + fj + fj<<(uint(f)%64)&u*(fH&v)
	fJ = base.I64_rotl(fs^fp, aq)
	fK = base.I64_rotl(fI^fJ, ao)
	fL = fG + fK + fK<<(uint(f)%64)&u*(fG&v)
	fM = base.I64_rotl(fL^fH, ap)
	r9 = fM + fI + fI<<(uint(f)%64)&u*(fM&v)
	fN = base.I64_rotl(r9^fK, aq)
	*(*int64)(unsafe.Add(a, uint32(nF))) = fN
	*(*int64)(unsafe.Add(a, uint32(nB))) = r9
	sa = fN + fL + fL<<(uint(f)%64)&u*(fN&v)
	*(*int64)(unsafe.Add(a, uint32(nz))) = sa
	*(*int64)(unsafe.Add(a, uint32(nH))) = base.I64_rotl(sa^fM, f)
	fO = base.I64_rotl(fG^fb, f)
	fP = fO + fA + fA<<(uint(f)%64)&u*(fO&v)
	fQ = base.I64_rotl(fP^fk, ao)
	fR = fJ + fq + fq<<(uint(f)%64)&u*(fJ&v)
	fS = fQ + fR + fR<<(uint(f)%64)&u*(fQ&v)
	fT = base.I64_rotl(fS^fO, ap)
	sb = fT + fP + fP<<(uint(f)%64)&u*(fT&v)
	fU = base.I64_rotl(sb^fQ, aq)
	*(*int64)(unsafe.Add(a, uint32(nC))) = fU
	*(*int64)(unsafe.Add(a, uint32(nJ))) = sb
	sc = fU + fS + fS<<(uint(f)%64)&u*(fU&v)
	*(*int64)(unsafe.Add(a, uint32(nG))) = sc
	*(*int64)(unsafe.Add(a, uint32(nw))) = base.I64_rotl(sc^fT, f)
	fV = base.I64_rotl(fR^fr, f)
	fW = fc + fV + fV<<(uint(f)%64)&u*(fc&v)
	fX = base.I64_rotl(fW^fB, ao)
	fY = fX + fl + fl<<(uint(f)%64)&u*(fX&v)
	fZ = base.I64_rotl(fY^fV, ap)
	sd = fZ + fW + fW<<(uint(f)%64)&u*(fZ&v)
	f0 = base.I64_rotl(sd^fX, aq)
	*(*int64)(unsafe.Add(a, uint32(nK))) = f0
	*(*int64)(unsafe.Add(a, uint32(nx))) = sd
	se = fY + f0 + fY<<(uint(f)%64)&u*(f0&v)
	*(*int64)(unsafe.Add(a, uint32(nD))) = se
	*(*int64)(unsafe.Add(a, uint32(nE))) = base.I64_rotl(fZ^se, f)
	nM = bZ + 16
	if nM != nI {
		bZ = nM
		goto T
	}
	base.MemoryCopy(m, aO, aa, int32(1024))
	be = -1024
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = be + aO
	b0 = 1024
	nN = bf + b0
	xd = *(*int64)(unsafe.Add(a, uint32(nN)))
	bg = aa + b0 + be
	xe = *(*int64)(unsafe.Add(a, uint32(bg+b0)))
	*(*int64)(unsafe.Add(a, uint32(nN))) = xd ^ xe
	nO = 1032
	nP = bf + nO
	xf = *(*int64)(unsafe.Add(a, uint32(nP)))
	xg = *(*int64)(unsafe.Add(a, uint32(bg+nO)))
	*(*int64)(unsafe.Add(a, uint32(nP))) = xf ^ xg
	nQ = 1040
	nR = bf + nQ
	xh = *(*int64)(unsafe.Add(a, uint32(nR)))
	xi = *(*int64)(unsafe.Add(a, uint32(bg+nQ)))
	*(*int64)(unsafe.Add(a, uint32(nR))) = xh ^ xi
	nS = 1048
	nT = bf + nS
	xj = *(*int64)(unsafe.Add(a, uint32(nT)))
	xk = *(*int64)(unsafe.Add(a, uint32(bg+nS)))
	*(*int64)(unsafe.Add(a, uint32(nT))) = xj ^ xk
	nU = be + 32
	if nU != 0 {
		be = nU
		goto U
	}
	m.G0 = aa + 2048
	aM = me
	f1 = rc
n:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(aM) < uint32(bh) {
		goto V
	}
	aR = l9
W:
	tT = aL + 1
	if uint64(tT) < uint64(base.I64_extend_i32_u(aR)) {
		l9 = aR
		bR = bR + 1
		aL = tT
		goto L
	}
	ci = aR
	lu = rb
	qO = aR
X:
	if lu != 4 {
		l7 = qO
		bP = ci
		bQ = bQ + 1
		Y = lu
		goto J
	}
	tU = aK + 1
	yE = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+72)))
	if uint64(tU) < uint64(yE) {
		bO = ci
		aK = tU
		goto I
	}
	cj = 1
k:
	m.G0 = I + 3072
	if cj == 0 {
		goto Y
	}
	wf = m.G0
	ae = wf - 2048
	m.G0 = ae
	if l0 == 0 {
		goto f
	}
	ck = 1024
	qR = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	qS = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	qT = qS << 10
	base.MemoryCopy(m, ae+ck, qR+qT-ck, ck)
	qU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if 2 <= uint32(qU) {
		goto Z
	}
aa:
	cm = 1024
	q5 = ae + cm
	base.MemoryCopy(m, ae, q5, cm)
	wg = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	wh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn9797(m, wg, l1, wh, ae, cm)
	a = m.M
	b = m.StepsLeft
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6408(m, q5, 1024)
	a = m.M
	b = m.StepsLeft
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6408(m, ae, 1024)
	a = m.M
	b = m.StepsLeft
	wk = m.ExcPending
	if wk != 0 {
		goto a
	}
	wl = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	q6 = wl << 10
	q7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	wm = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if wm != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn11742(m, q7, q6, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
f:
	m.G0 = ae + 2048
	V = 1
	goto c
q:
	ud = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ud != 0 {
		goto s
	}
	goto r
t:
	if base.B2i32(l3 == 0)|0 != 0 {
		goto o
	}
	ly = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ly == 0 {
		goto o
	}
	bK = l3
	lz = ly
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ui = Fn18578(m, 8637126, lz)
	a = m.M
	b = m.StepsLeft
	if ui == 0 {
		goto ad
	}
	lA = bK + 20
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	if lB != 0 {
		bK = lA
		lz = lB
		goto ac
	}
o:
	lC = 0
ae:
	if lC != 0 {
		goto af
	}
	um = m.G0
	aV = um - 16
	m.G0 = aV
	if uint32(l2) <= 3 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	lF = 1
ah:
	m.G0 = aV + 16
	if lF == 0 {
		V = W
		goto c
	}
	goto u
ad:
	lC = bK
	goto ae
af:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8640370)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	lD = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 106, lD, lD)
	a = m.M
	b = m.StepsLeft
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	V = W
	goto c
ag:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	lE = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, lE, 8612842)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 4
	m.StepsLeft = b - 1
	Fn11734(m, 57, 217, 8417834, aV)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	lF = lE
	goto ah
v:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8640370)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11734(m, 57, 125, 8665731, 0)
	a = m.M
	b = m.StepsLeft
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	V = W
	goto c
w:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8640370)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	ux = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ux
	m.StepsLeft = b - 1
	Fn11734(m, 57, 234, 8399207, aU)
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	V = W
	goto c
x:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8640370)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11734(m, 57, 235, 8495548, 0)
	a = m.M
	b = m.StepsLeft
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	V = W
	goto c
y:
	m.StepsLeft = b - 1
	uF = Fn6424(m, lL, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	bM = uF
	goto z
A:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	lM = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, lM, 8637243)
	a = m.M
	b = m.StepsLeft
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11734(m, 57, 235, 8395220, 0)
	a = m.M
	b = m.StepsLeft
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	a4 = lM
	goto e
B:
	vl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	vm = Fn8437(m, J, lP, vl)
	a = m.M
	b = m.StepsLeft
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	if vm != 1 {
		goto b
	}
	goto C
D:
	vB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	vC = Fn8437(m, J, lR, vB)
	a = m.M
	b = m.StepsLeft
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	if vC != 1 {
		goto b
	}
	goto E
F:
	lS = 0
	aX = lS
	bN = lS
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = 0
	vJ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn9797(m, vJ, n+80, 1024, n, 72)
	a = m.M
	b = m.StepsLeft
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	vL = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	vM = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aY = -1024
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY + (vL + vM*aX)
	lT = 1024
	lU = n + 80
	a0 = lU + aY
	wp = *(*int64)(unsafe.Add(a, uint32(a0+lT)))
	*(*int64)(unsafe.Add(a, uint32(aZ+lT))) = wp
	lV = 1032
	wq = *(*int64)(unsafe.Add(a, uint32(a0+lV)))
	*(*int64)(unsafe.Add(a, uint32(aZ+lV))) = wq
	lW = 1040
	wr = *(*int64)(unsafe.Add(a, uint32(a0+lW)))
	*(*int64)(unsafe.Add(a, uint32(aZ+lW))) = wr
	lX = 1048
	ws = *(*int64)(unsafe.Add(a, uint32(a0+lX)))
	*(*int64)(unsafe.Add(a, uint32(aZ+lX))) = ws
	lY = aY + 32
	if lY != 0 {
		aY = lY
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = 1
	vN = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn9797(m, vN, lU, 1024, n, 72)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	vP = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	vQ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a1 = -1024
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = a1 + (vP + vQ*aX)
	a3 = n + 80 + a1
	wt = *(*int64)(unsafe.Add(a, uint32(a3+1024)))
	*(*int64)(unsafe.Add(a, uint32(a2+2048))) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(a3+1032)))
	*(*int64)(unsafe.Add(a, uint32(a2+2056))) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(a3+1040)))
	*(*int64)(unsafe.Add(a, uint32(a2+2064))) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(a3+1048)))
	*(*int64)(unsafe.Add(a, uint32(a2+2072))) = ww
	lZ = a1 + 32
	if lZ != 0 {
		a1 = lZ
		goto ak
	}
	l4 = bN + 1
	vR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(l4) < uint32(vR) {
		aX = aX + 1024
		bN = l4
		goto ai
	}
	goto G
H:
	cj = 0
	goto k
K:
	ci = bP
	lu = Y + 1
	qO = 0
	goto X
l:
	md = 0
	base.MemoryFill(m, I, md, int32(1024))
	base.MemoryFill(m, I+1072, md, int32(976))
	*(*int64)(unsafe.Add(a, uint32(I)+1040)) = Y
	*(*int64)(unsafe.Add(a, uint32(I)+1032)) = aL
	*(*int64)(unsafe.Add(a, uint32(I)+1024)) = aK
	*(*int64)(unsafe.Add(a, uint32(I)+1064)) = base.I64_extend_i32_u(mb)
	wx = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+76)))
	*(*int64)(unsafe.Add(a, uint32(I)+1048)) = wx
	wy = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+72)))
	*(*int64)(unsafe.Add(a, uint32(I)+1056)) = wy
	goto m
M:
	if base.B2i32(aK != cn)|base.B2i32(uint64(q9) < uint64(Y)) != 0 {
		goto m
	}
	goto l
V:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	nV = bh*l8 + aM + bi*base.I32_wrap_i64(aL)
	v0 = base.I32_rem_u_s(nV, bi)
	if v0 != 0 {
		goto al
	}
	nW = bi - 1
am:
	nX = bh*bQ + bi*bR
	ab = aM
	bj = bh
	nY = nW + nV
	b1 = (nX + aM) << 10
	bI = f1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = ab + nX
	n0 = 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	v1 = base.I32_rem_u_s(nZ, aP)
	if v1 == n0 {
		goto ao
	}
	bk = nY
ap:
	v2 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	switch v2 - 1 {
	case 0:
		goto p
	case 1:
		goto aq
	default:
	}
ar:
	v5 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	tj = bI
	pI = v5 + bk<<10
as:
	tk = *(*int64)(unsafe.Add(a, uint32(pI)))
	v6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v7 = base.I32_rem_u_s(base.I32_wrap_i64(int64(uint64(tk)>>32)), v6)
	if ra == 0 {
		goto at
	}
	bJ = base.I64_extend_i32_u(v7)
au:
	if l6 == 0 {
		goto av
	}
	if aL == bJ {
		goto aw
	}
	pK = aP - base.B2i32(ab == 0)
ax:
	pL = pK - bj
	if Y == 3 {
		aN = pL
		aT = 0
		goto d
	}
	aN = pL
	aT = base.I64_extend_i32_u(bj * base.I32_wrap_i64(rb))
d:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cc = 10
	tl = tk & 4294967295
	tm = 32
	x7 = base.I64_rem_u_s(aT+base.I64_extend_i32_u(aN-1)-int64(uint64(base.I64_extend_i32_u(aN)*int64(uint64(tl*tl)>>(uint(tm)%64)))>>(uint(tm)%64)), base.I64_extend_i32_u(aP))
	cd = cb + b1
	v8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v9 = m.G0
	X = v9 - 2048
	m.G0 = X
	pM = 1024
	base.MemoryCopy(m, X+pM, cb+aP*base.I32_wrap_i64(bJ)<<(uint(cc)%32)+base.I32_wrap_i64(x7)<<(uint(cc)%32), pM)
	bx = -1024
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = 1024
	pN = X + ce
	by = pN + bx
	pO = by + ce
	x8 = *(*int64)(unsafe.Add(a, uint32(pO)))
	bz = cb + bk<<(uint(cc)%32) + bx
	x9 = *(*int64)(unsafe.Add(a, uint32(bz+ce)))
	*(*int64)(unsafe.Add(a, uint32(pO))) = x8 ^ x9
	pP = 1032
	pQ = by + pP
	ya = *(*int64)(unsafe.Add(a, uint32(pQ)))
	yb = *(*int64)(unsafe.Add(a, uint32(bz+pP)))
	*(*int64)(unsafe.Add(a, uint32(pQ))) = ya ^ yb
	pR = 1040
	pS = by + pR
	yc = *(*int64)(unsafe.Add(a, uint32(pS)))
	yd = *(*int64)(unsafe.Add(a, uint32(bz+pR)))
	*(*int64)(unsafe.Add(a, uint32(pS))) = yc ^ yd
	pT = 1048
	pU = by + pT
	ye = *(*int64)(unsafe.Add(a, uint32(pU)))
	yf = *(*int64)(unsafe.Add(a, uint32(bz+pT)))
	*(*int64)(unsafe.Add(a, uint32(pU))) = ye ^ yf
	pV = bx + 32
	if pV != 0 {
		bx = pV
		goto ay
	}
	base.MemoryCopy(m, X, pN, int32(1024))
	if base.B2i32(v8 != 16)&l6 != 0 {
		goto az
	}
aA:
	cf = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p5 = 1024
	T = X + p5 + cf
	p6 = T + 56
	jG = *(*int64)(unsafe.Add(a, uint32(p6)))
	p7 = T + 24
	tn = *(*int64)(unsafe.Add(a, uint32(p7)))
	k = 1
	E = 8589934590
	F = 4294967295
	jH = jG + tn + tn<<(uint(k)%64)&E*(jG&F)
	p8 = T + 120
	yo = *(*int64)(unsafe.Add(a, uint32(p8)))
	aD = 32
	jI = base.I64_rotl(jH^yo, aD)
	p9 = T + 88
	to = *(*int64)(unsafe.Add(a, uint32(p9)))
	jJ = jI + to + to<<(uint(k)%64)&E*(jI&F)
	aE = 40
	jK = base.I64_rotl(jJ^jG, aE)
	jL = jK + jH + jH<<(uint(k)%64)&E*(jK&F)
	aF = 48
	jM = base.I64_rotl(jL^jI, aF)
	qa = T + 40
	jN = *(*int64)(unsafe.Add(a, uint32(qa)))
	qb = T + 8
	tp = *(*int64)(unsafe.Add(a, uint32(qb)))
	jO = jN + tp + tp<<(uint(k)%64)&E*(jN&F)
	qc = T + 104
	yp = *(*int64)(unsafe.Add(a, uint32(qc)))
	jP = base.I64_rotl(jO^yp, aD)
	qd = T + 72
	tq = *(*int64)(unsafe.Add(a, uint32(qd)))
	jQ = jP + tq + tq<<(uint(k)%64)&E*(jP&F)
	jR = base.I64_rotl(jQ^jN, aE)
	jS = jR + jO + jO<<(uint(k)%64)&E*(jR&F)
	jT = base.I64_rotl(jS^jP, aF)
	jU = jT + jQ + jQ<<(uint(k)%64)&E*(jT&F)
	jV = base.I64_rotl(jU^jR, k)
	qe = T + 32
	jW = *(*int64)(unsafe.Add(a, uint32(qe)))
	tr = *(*int64)(unsafe.Add(a, uint32(T)))
	jX = jW + tr + tr<<(uint(k)%64)&E*(jW&F)
	qf = T + 96
	yq = *(*int64)(unsafe.Add(a, uint32(qf)))
	jY = base.I64_rotl(jX^yq, aD)
	qg = T - -64
	ts = *(*int64)(unsafe.Add(a, uint32(qg)))
	jZ = jY + ts + ts<<(uint(k)%64)&E*(jY&F)
	j0 = base.I64_rotl(jZ^jW, aE)
	j1 = j0 + jX + jX<<(uint(k)%64)&E*(j0&F)
	j2 = jV + j1 + j1<<(uint(k)%64)&E*(jV&F)
	j3 = base.I64_rotl(jM^j2, aD)
	qh = T + 48
	j4 = *(*int64)(unsafe.Add(a, uint32(qh)))
	qi = T + 16
	tt = *(*int64)(unsafe.Add(a, uint32(qi)))
	j5 = j4 + tt + tt<<(uint(k)%64)&E*(j4&F)
	qj = T + 112
	yr = *(*int64)(unsafe.Add(a, uint32(qj)))
	j6 = base.I64_rotl(j5^yr, aD)
	qk = T + 80
	tu = *(*int64)(unsafe.Add(a, uint32(qk)))
	j7 = j6 + tu + tu<<(uint(k)%64)&E*(j6&F)
	j8 = base.I64_rotl(j7^j4, aE)
	j9 = j8 + j5 + j5<<(uint(k)%64)&E*(j8&F)
	ka = base.I64_rotl(j9^j6, aF)
	kb = ka + j7 + j7<<(uint(k)%64)&E*(ka&F)
	kc = j3 + kb + kb<<(uint(k)%64)&E*(j3&F)
	kd = base.I64_rotl(kc^jV, aE)
	tv = kd + j2 + j2<<(uint(k)%64)&E*(kd&F)
	*(*int64)(unsafe.Add(a, uint32(T))) = tv
	ke = base.I64_rotl(tv^j3, aF)
	*(*int64)(unsafe.Add(a, uint32(p8))) = ke
	tw = ke + kc + kc<<(uint(k)%64)&E*(ke&F)
	*(*int64)(unsafe.Add(a, uint32(qk))) = tw
	*(*int64)(unsafe.Add(a, uint32(qa))) = base.I64_rotl(kd^tw, k)
	kf = jM + jJ + jJ<<(uint(k)%64)&E*(jM&F)
	kg = base.I64_rotl(kb^j8, k)
	kh = kg + jS + jS<<(uint(k)%64)&E*(kg&F)
	ki = base.I64_rotl(j1^jY, aF)
	kj = base.I64_rotl(kh^ki, aD)
	kk = kf + kj + kj<<(uint(k)%64)&E*(kf&F)
	kl = base.I64_rotl(kk^kg, aE)
	tx = kl + kh + kh<<(uint(k)%64)&E*(kl&F)
	km = base.I64_rotl(tx^kj, aF)
	*(*int64)(unsafe.Add(a, uint32(qf))) = km
	*(*int64)(unsafe.Add(a, uint32(qb))) = tx
	ty = km + kk + kk<<(uint(k)%64)&E*(km&F)
	*(*int64)(unsafe.Add(a, uint32(p9))) = ty
	*(*int64)(unsafe.Add(a, uint32(qh))) = base.I64_rotl(ty^kl, k)
	kn = base.I64_rotl(kf^jK, k)
	ko = kn + j9 + j9<<(uint(k)%64)&E*(kn&F)
	kp = base.I64_rotl(ko^jT, aD)
	kq = ki + jZ + jZ<<(uint(k)%64)&E*(ki&F)
	kr = kp + kq + kq<<(uint(k)%64)&E*(kp&F)
	ks = base.I64_rotl(kr^kn, aE)
	tz = ks + ko + ko<<(uint(k)%64)&E*(ks&F)
	kt = base.I64_rotl(tz^kp, aF)
	*(*int64)(unsafe.Add(a, uint32(qc))) = kt
	*(*int64)(unsafe.Add(a, uint32(qi))) = tz
	tA = kt + kr + kr<<(uint(k)%64)&E*(kt&F)
	*(*int64)(unsafe.Add(a, uint32(qg))) = tA
	*(*int64)(unsafe.Add(a, uint32(p6))) = base.I64_rotl(tA^ks, k)
	ku = base.I64_rotl(kq^j0, k)
	kv = jL + ku + ku<<(uint(k)%64)&E*(jL&F)
	kw = base.I64_rotl(kv^ka, aD)
	kx = kw + jU + jU<<(uint(k)%64)&E*(kw&F)
	ky = base.I64_rotl(kx^ku, aE)
	tB = ky + kv + kv<<(uint(k)%64)&E*(ky&F)
	kz = base.I64_rotl(tB^kw, aF)
	*(*int64)(unsafe.Add(a, uint32(qj))) = kz
	*(*int64)(unsafe.Add(a, uint32(p7))) = tB
	tC = kx + kz + kx<<(uint(k)%64)&E*(kz&F)
	*(*int64)(unsafe.Add(a, uint32(qd))) = tC
	*(*int64)(unsafe.Add(a, uint32(qe))) = base.I64_rotl(ky^tC, k)
	ql = cf + 128
	if ql != p5 {
		cf = ql
		goto aB
	}
	cg = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = X + 1024 + cg
	qm = U + 392
	kA = *(*int64)(unsafe.Add(a, uint32(qm)))
	qn = U + 136
	tD = *(*int64)(unsafe.Add(a, uint32(qn)))
	l = 1
	G = 8589934590
	H = 4294967295
	kB = kA + tD + tD<<(uint(l)%64)&G*(kA&H)
	qo = U + 904
	ys = *(*int64)(unsafe.Add(a, uint32(qo)))
	aG = 32
	kC = base.I64_rotl(kB^ys, aG)
	qp = U + 648
	tE = *(*int64)(unsafe.Add(a, uint32(qp)))
	kD = kC + tE + tE<<(uint(l)%64)&G*(kC&H)
	aH = 40
	kE = base.I64_rotl(kD^kA, aH)
	kF = kE + kB + kB<<(uint(l)%64)&G*(kE&H)
	aI = 48
	kG = base.I64_rotl(kF^kC, aI)
	qq = U + 264
	kH = *(*int64)(unsafe.Add(a, uint32(qq)))
	qr = U + 8
	tF = *(*int64)(unsafe.Add(a, uint32(qr)))
	kI = kH + tF + tF<<(uint(l)%64)&G*(kH&H)
	qs = U + 776
	yt = *(*int64)(unsafe.Add(a, uint32(qs)))
	kJ = base.I64_rotl(kI^yt, aG)
	qt = U + 520
	tG = *(*int64)(unsafe.Add(a, uint32(qt)))
	kK = kJ + tG + tG<<(uint(l)%64)&G*(kJ&H)
	kL = base.I64_rotl(kK^kH, aH)
	kM = kL + kI + kI<<(uint(l)%64)&G*(kL&H)
	kN = base.I64_rotl(kM^kJ, aI)
	kO = kN + kK + kK<<(uint(l)%64)&G*(kN&H)
	kP = base.I64_rotl(kO^kL, l)
	qu = U + 256
	kQ = *(*int64)(unsafe.Add(a, uint32(qu)))
	tH = *(*int64)(unsafe.Add(a, uint32(U)))
	kR = kQ + tH + tH<<(uint(l)%64)&G*(kQ&H)
	qv = U + 768
	yu = *(*int64)(unsafe.Add(a, uint32(qv)))
	kS = base.I64_rotl(kR^yu, aG)
	qw = U + 512
	tI = *(*int64)(unsafe.Add(a, uint32(qw)))
	kT = kS + tI + tI<<(uint(l)%64)&G*(kS&H)
	kU = base.I64_rotl(kT^kQ, aH)
	kV = kU + kR + kR<<(uint(l)%64)&G*(kU&H)
	kW = kP + kV + kV<<(uint(l)%64)&G*(kP&H)
	kX = base.I64_rotl(kG^kW, aG)
	qx = U + 384
	kY = *(*int64)(unsafe.Add(a, uint32(qx)))
	qy = 128
	qz = U + qy
	tJ = *(*int64)(unsafe.Add(a, uint32(qz)))
	kZ = kY + tJ + tJ<<(uint(l)%64)&G*(kY&H)
	qA = U + 896
	yv = *(*int64)(unsafe.Add(a, uint32(qA)))
	k0 = base.I64_rotl(kZ^yv, aG)
	qB = U + 640
	tK = *(*int64)(unsafe.Add(a, uint32(qB)))
	k1 = k0 + tK + tK<<(uint(l)%64)&G*(k0&H)
	k2 = base.I64_rotl(k1^kY, aH)
	k3 = k2 + kZ + kZ<<(uint(l)%64)&G*(k2&H)
	k4 = base.I64_rotl(k3^k0, aI)
	k5 = k4 + k1 + k1<<(uint(l)%64)&G*(k4&H)
	k6 = kX + k5 + k5<<(uint(l)%64)&G*(kX&H)
	k7 = base.I64_rotl(k6^kP, aH)
	tL = k7 + kW + kW<<(uint(l)%64)&G*(k7&H)
	*(*int64)(unsafe.Add(a, uint32(U))) = tL
	k8 = base.I64_rotl(tL^kX, aI)
	*(*int64)(unsafe.Add(a, uint32(qo))) = k8
	tM = k8 + k6 + k6<<(uint(l)%64)&G*(k8&H)
	*(*int64)(unsafe.Add(a, uint32(qB))) = tM
	*(*int64)(unsafe.Add(a, uint32(qq))) = base.I64_rotl(k7^tM, l)
	k9 = kG + kD + kD<<(uint(l)%64)&G*(kG&H)
	la = base.I64_rotl(k5^k2, l)
	lb = la + kM + kM<<(uint(l)%64)&G*(la&H)
	lc = base.I64_rotl(kV^kS, aI)
	ld = base.I64_rotl(lb^lc, aG)
	le = k9 + ld + ld<<(uint(l)%64)&G*(k9&H)
	lf = base.I64_rotl(le^la, aH)
	tN = lf + lb + lb<<(uint(l)%64)&G*(lf&H)
	lg = base.I64_rotl(tN^ld, aI)
	*(*int64)(unsafe.Add(a, uint32(qv))) = lg
	*(*int64)(unsafe.Add(a, uint32(qr))) = tN
	tO = lg + le + le<<(uint(l)%64)&G*(lg&H)
	*(*int64)(unsafe.Add(a, uint32(qp))) = tO
	*(*int64)(unsafe.Add(a, uint32(qx))) = base.I64_rotl(tO^lf, l)
	lh = base.I64_rotl(k9^kE, l)
	li = lh + k3 + k3<<(uint(l)%64)&G*(lh&H)
	lj = base.I64_rotl(li^kN, aG)
	lk = lc + kT + kT<<(uint(l)%64)&G*(lc&H)
	ll = lj + lk + lk<<(uint(l)%64)&G*(lj&H)
	lm = base.I64_rotl(ll^lh, aH)
	tP = lm + li + li<<(uint(l)%64)&G*(lm&H)
	ln = base.I64_rotl(tP^lj, aI)
	*(*int64)(unsafe.Add(a, uint32(qs))) = ln
	*(*int64)(unsafe.Add(a, uint32(qz))) = tP
	tQ = ln + ll + ll<<(uint(l)%64)&G*(ln&H)
	*(*int64)(unsafe.Add(a, uint32(qw))) = tQ
	*(*int64)(unsafe.Add(a, uint32(qm))) = base.I64_rotl(tQ^lm, l)
	lo = base.I64_rotl(lk^kU, l)
	lp = kF + lo + lo<<(uint(l)%64)&G*(kF&H)
	lq = base.I64_rotl(lp^k4, aG)
	lr = lq + kO + kO<<(uint(l)%64)&G*(lq&H)
	ls = base.I64_rotl(lr^lo, aH)
	tR = ls + lp + lp<<(uint(l)%64)&G*(ls&H)
	lt = base.I64_rotl(tR^lq, aI)
	*(*int64)(unsafe.Add(a, uint32(qA))) = lt
	*(*int64)(unsafe.Add(a, uint32(qn))) = tR
	tS = lr + lt + lr<<(uint(l)%64)&G*(lt&H)
	*(*int64)(unsafe.Add(a, uint32(qt))) = tS
	*(*int64)(unsafe.Add(a, uint32(qu))) = base.I64_rotl(ls^tS, l)
	qC = cg + 16
	if qC != qy {
		cg = qC
		goto aC
	}
	base.MemoryCopy(m, cd, X, int32(1024))
	bD = -1024
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = bD + cd
	ch = 1024
	qD = bE + ch
	yw = *(*int64)(unsafe.Add(a, uint32(qD)))
	bF = X + ch + bD
	yx = *(*int64)(unsafe.Add(a, uint32(bF+ch)))
	*(*int64)(unsafe.Add(a, uint32(qD))) = yw ^ yx
	qE = 1032
	qF = bE + qE
	yy = *(*int64)(unsafe.Add(a, uint32(qF)))
	yz = *(*int64)(unsafe.Add(a, uint32(bF+qE)))
	*(*int64)(unsafe.Add(a, uint32(qF))) = yy ^ yz
	qG = 1040
	qH = bE + qG
	yA = *(*int64)(unsafe.Add(a, uint32(qH)))
	yB = *(*int64)(unsafe.Add(a, uint32(bF+qG)))
	*(*int64)(unsafe.Add(a, uint32(qH))) = yA ^ yB
	qI = 1048
	qJ = bE + qI
	yC = *(*int64)(unsafe.Add(a, uint32(qJ)))
	yD = *(*int64)(unsafe.Add(a, uint32(bF+qI)))
	*(*int64)(unsafe.Add(a, uint32(qJ))) = yC ^ yD
	qK = bD + 32
	if qK != 0 {
		bD = qK
		goto aD
	}
	m.G0 = X + 2048
	qL = 1
	qM = ab + qL
	qN = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(qM) < uint32(qN) {
		ab = qM
		bj = qN
		nY = bk + qL
		b1 = b1 + 1024
		bI = tj
		goto an
	}
	wa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aR = wa
	goto W
al:
	nW = -1
	goto am
ao:
	bk = nZ - n0
	goto ap
p:
	n1 = ab & 127
	if n1 == 0 {
		goto aE
	}
	ti = bI
aF:
	tj = ti
	pI = I + 2048 + n1<<3
	goto as
aq:
	if base.B2i32(aK == cn)&base.B2i32(uint64(Y) < 2) == 0 {
		goto ar
	}
	goto p
aE:
	sf = bI + 1
	*(*int64)(unsafe.Add(a, uint32(I)+1072)) = sf
	b2 = 1024
	n2 = 2048
	aQ = I + n2
	v3 = m.G0
	ac = v3 - n2
	m.G0 = ac
	base.MemoryCopy(m, ac+b2, I+b2, b2)
	bl = -1024
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = 1024
	n3 = ac + b3
	bm = n3 + bl
	n4 = bm + b3
	xl = *(*int64)(unsafe.Add(a, uint32(n4)))
	bn = I + bl
	xm = *(*int64)(unsafe.Add(a, uint32(bn+b3)))
	*(*int64)(unsafe.Add(a, uint32(n4))) = xl ^ xm
	n5 = 1032
	n6 = bm + n5
	xn = *(*int64)(unsafe.Add(a, uint32(n6)))
	xo = *(*int64)(unsafe.Add(a, uint32(bn+n5)))
	*(*int64)(unsafe.Add(a, uint32(n6))) = xn ^ xo
	n7 = 1040
	n8 = bm + n7
	xp = *(*int64)(unsafe.Add(a, uint32(n8)))
	xq = *(*int64)(unsafe.Add(a, uint32(bn+n7)))
	*(*int64)(unsafe.Add(a, uint32(n8))) = xp ^ xq
	n9 = 1048
	oa = bm + n9
	xr = *(*int64)(unsafe.Add(a, uint32(oa)))
	xs = *(*int64)(unsafe.Add(a, uint32(bn+n9)))
	*(*int64)(unsafe.Add(a, uint32(oa))) = xr ^ xs
	ob = bl + 32
	if ob != 0 {
		bl = ob
		goto aG
	}
	base.MemoryCopy(m, ac, n3, int32(1024))
	b4 = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = 1024
	P = ac + oc + b4
	od = P + 56
	f2 = *(*int64)(unsafe.Add(a, uint32(od)))
	oe = P + 24
	sg = *(*int64)(unsafe.Add(a, uint32(oe)))
	g = 1
	w = 8589934590
	x = 4294967295
	f3 = f2 + sg + sg<<(uint(g)%64)&w*(f2&x)
	of = P + 120
	xt = *(*int64)(unsafe.Add(a, uint32(of)))
	ar = 32
	f4 = base.I64_rotl(f3^xt, ar)
	og = P + 88
	sh = *(*int64)(unsafe.Add(a, uint32(og)))
	f5 = f4 + sh + sh<<(uint(g)%64)&w*(f4&x)
	as = 40
	f6 = base.I64_rotl(f5^f2, as)
	f7 = f6 + f3 + f3<<(uint(g)%64)&w*(f6&x)
	at = 48
	f8 = base.I64_rotl(f7^f4, at)
	oh = P + 40
	f9 = *(*int64)(unsafe.Add(a, uint32(oh)))
	oi = P + 8
	si = *(*int64)(unsafe.Add(a, uint32(oi)))
	ga = f9 + si + si<<(uint(g)%64)&w*(f9&x)
	oj = P + 104
	xu = *(*int64)(unsafe.Add(a, uint32(oj)))
	gb = base.I64_rotl(ga^xu, ar)
	ok = P + 72
	sj = *(*int64)(unsafe.Add(a, uint32(ok)))
	gc = gb + sj + sj<<(uint(g)%64)&w*(gb&x)
	gd = base.I64_rotl(gc^f9, as)
	ge = gd + ga + ga<<(uint(g)%64)&w*(gd&x)
	gf = base.I64_rotl(ge^gb, at)
	gg = gf + gc + gc<<(uint(g)%64)&w*(gf&x)
	gh = base.I64_rotl(gg^gd, g)
	ol = P + 32
	gi = *(*int64)(unsafe.Add(a, uint32(ol)))
	sk = *(*int64)(unsafe.Add(a, uint32(P)))
	gj = gi + sk + sk<<(uint(g)%64)&w*(gi&x)
	om = P + 96
	xv = *(*int64)(unsafe.Add(a, uint32(om)))
	gk = base.I64_rotl(gj^xv, ar)
	on = P - -64
	sl = *(*int64)(unsafe.Add(a, uint32(on)))
	gl = gk + sl + sl<<(uint(g)%64)&w*(gk&x)
	gm = base.I64_rotl(gl^gi, as)
	gn = gm + gj + gj<<(uint(g)%64)&w*(gm&x)
	gp = gh + gn + gn<<(uint(g)%64)&w*(gh&x)
	gq = base.I64_rotl(f8^gp, ar)
	oo = P + 48
	gr = *(*int64)(unsafe.Add(a, uint32(oo)))
	op = P + 16
	sm = *(*int64)(unsafe.Add(a, uint32(op)))
	gs = gr + sm + sm<<(uint(g)%64)&w*(gr&x)
	oq = P + 112
	xw = *(*int64)(unsafe.Add(a, uint32(oq)))
	gt = base.I64_rotl(gs^xw, ar)
	or = P + 80
	sn = *(*int64)(unsafe.Add(a, uint32(or)))
	gu = gt + sn + sn<<(uint(g)%64)&w*(gt&x)
	gv = base.I64_rotl(gu^gr, as)
	gw = gv + gs + gs<<(uint(g)%64)&w*(gv&x)
	gx = base.I64_rotl(gw^gt, at)
	gy = gx + gu + gu<<(uint(g)%64)&w*(gx&x)
	gz = gq + gy + gy<<(uint(g)%64)&w*(gq&x)
	gA = base.I64_rotl(gz^gh, as)
	so = gA + gp + gp<<(uint(g)%64)&w*(gA&x)
	*(*int64)(unsafe.Add(a, uint32(P))) = so
	gB = base.I64_rotl(so^gq, at)
	*(*int64)(unsafe.Add(a, uint32(of))) = gB
	sp = gB + gz + gz<<(uint(g)%64)&w*(gB&x)
	*(*int64)(unsafe.Add(a, uint32(or))) = sp
	*(*int64)(unsafe.Add(a, uint32(oh))) = base.I64_rotl(gA^sp, g)
	gC = f8 + f5 + f5<<(uint(g)%64)&w*(f8&x)
	gD = base.I64_rotl(gy^gv, g)
	gE = gD + ge + ge<<(uint(g)%64)&w*(gD&x)
	gF = base.I64_rotl(gn^gk, at)
	gG = base.I64_rotl(gE^gF, ar)
	gH = gC + gG + gG<<(uint(g)%64)&w*(gC&x)
	gI = base.I64_rotl(gH^gD, as)
	sq = gI + gE + gE<<(uint(g)%64)&w*(gI&x)
	gJ = base.I64_rotl(sq^gG, at)
	*(*int64)(unsafe.Add(a, uint32(om))) = gJ
	*(*int64)(unsafe.Add(a, uint32(oi))) = sq
	sr = gJ + gH + gH<<(uint(g)%64)&w*(gJ&x)
	*(*int64)(unsafe.Add(a, uint32(og))) = sr
	*(*int64)(unsafe.Add(a, uint32(oo))) = base.I64_rotl(sr^gI, g)
	gK = base.I64_rotl(gC^f6, g)
	gL = gK + gw + gw<<(uint(g)%64)&w*(gK&x)
	gM = base.I64_rotl(gL^gf, ar)
	gN = gF + gl + gl<<(uint(g)%64)&w*(gF&x)
	gO = gM + gN + gN<<(uint(g)%64)&w*(gM&x)
	gP = base.I64_rotl(gO^gK, as)
	ss = gP + gL + gL<<(uint(g)%64)&w*(gP&x)
	gQ = base.I64_rotl(ss^gM, at)
	*(*int64)(unsafe.Add(a, uint32(oj))) = gQ
	*(*int64)(unsafe.Add(a, uint32(op))) = ss
	st = gQ + gO + gO<<(uint(g)%64)&w*(gQ&x)
	*(*int64)(unsafe.Add(a, uint32(on))) = st
	*(*int64)(unsafe.Add(a, uint32(od))) = base.I64_rotl(st^gP, g)
	gR = base.I64_rotl(gN^gm, g)
	gS = f7 + gR + gR<<(uint(g)%64)&w*(f7&x)
	gT = base.I64_rotl(gS^gx, ar)
	gU = gT + gg + gg<<(uint(g)%64)&w*(gT&x)
	gV = base.I64_rotl(gU^gR, as)
	su = gV + gS + gS<<(uint(g)%64)&w*(gV&x)
	gW = base.I64_rotl(su^gT, at)
	*(*int64)(unsafe.Add(a, uint32(oq))) = gW
	*(*int64)(unsafe.Add(a, uint32(oe))) = su
	sv = gU + gW + gU<<(uint(g)%64)&w*(gW&x)
	*(*int64)(unsafe.Add(a, uint32(ok))) = sv
	*(*int64)(unsafe.Add(a, uint32(ol))) = base.I64_rotl(gV^sv, g)
	os = b4 + 128
	if os != oc {
		b4 = os
		goto aH
	}
	b5 = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = ac + 1024 + b5
	ot = Q + 392
	gX = *(*int64)(unsafe.Add(a, uint32(ot)))
	ou = Q + 136
	sw = *(*int64)(unsafe.Add(a, uint32(ou)))
	h = 1
	y = 8589934590
	z = 4294967295
	gY = gX + sw + sw<<(uint(h)%64)&y*(gX&z)
	ov = Q + 904
	xx = *(*int64)(unsafe.Add(a, uint32(ov)))
	au = 32
	gZ = base.I64_rotl(gY^xx, au)
	ow = Q + 648
	sx = *(*int64)(unsafe.Add(a, uint32(ow)))
	g0 = gZ + sx + sx<<(uint(h)%64)&y*(gZ&z)
	av = 40
	g1 = base.I64_rotl(g0^gX, av)
	g2 = g1 + gY + gY<<(uint(h)%64)&y*(g1&z)
	aw = 48
	g3 = base.I64_rotl(g2^gZ, aw)
	ox = Q + 264
	g4 = *(*int64)(unsafe.Add(a, uint32(ox)))
	oy = Q + 8
	sy = *(*int64)(unsafe.Add(a, uint32(oy)))
	g5 = g4 + sy + sy<<(uint(h)%64)&y*(g4&z)
	oz = Q + 776
	xy = *(*int64)(unsafe.Add(a, uint32(oz)))
	g6 = base.I64_rotl(g5^xy, au)
	oA = Q + 520
	sz = *(*int64)(unsafe.Add(a, uint32(oA)))
	g7 = g6 + sz + sz<<(uint(h)%64)&y*(g6&z)
	g8 = base.I64_rotl(g7^g4, av)
	g9 = g8 + g5 + g5<<(uint(h)%64)&y*(g8&z)
	ha = base.I64_rotl(g9^g6, aw)
	hb = ha + g7 + g7<<(uint(h)%64)&y*(ha&z)
	hc = base.I64_rotl(hb^g8, h)
	oB = Q + 256
	hd = *(*int64)(unsafe.Add(a, uint32(oB)))
	sA = *(*int64)(unsafe.Add(a, uint32(Q)))
	he = hd + sA + sA<<(uint(h)%64)&y*(hd&z)
	oC = Q + 768
	xz = *(*int64)(unsafe.Add(a, uint32(oC)))
	hf = base.I64_rotl(he^xz, au)
	oD = Q + 512
	sB = *(*int64)(unsafe.Add(a, uint32(oD)))
	hg = hf + sB + sB<<(uint(h)%64)&y*(hf&z)
	hh = base.I64_rotl(hg^hd, av)
	hi = hh + he + he<<(uint(h)%64)&y*(hh&z)
	hj = hc + hi + hi<<(uint(h)%64)&y*(hc&z)
	hk = base.I64_rotl(g3^hj, au)
	oE = Q + 384
	hl = *(*int64)(unsafe.Add(a, uint32(oE)))
	oF = 128
	oG = Q + oF
	sC = *(*int64)(unsafe.Add(a, uint32(oG)))
	hm = hl + sC + sC<<(uint(h)%64)&y*(hl&z)
	oH = Q + 896
	xA = *(*int64)(unsafe.Add(a, uint32(oH)))
	hn = base.I64_rotl(hm^xA, au)
	oI = Q + 640
	sD = *(*int64)(unsafe.Add(a, uint32(oI)))
	ho = hn + sD + sD<<(uint(h)%64)&y*(hn&z)
	hp = base.I64_rotl(ho^hl, av)
	hq = hp + hm + hm<<(uint(h)%64)&y*(hp&z)
	hr = base.I64_rotl(hq^hn, aw)
	hs = hr + ho + ho<<(uint(h)%64)&y*(hr&z)
	ht = hk + hs + hs<<(uint(h)%64)&y*(hk&z)
	hu = base.I64_rotl(ht^hc, av)
	sE = hu + hj + hj<<(uint(h)%64)&y*(hu&z)
	*(*int64)(unsafe.Add(a, uint32(Q))) = sE
	hv = base.I64_rotl(sE^hk, aw)
	*(*int64)(unsafe.Add(a, uint32(ov))) = hv
	sF = hv + ht + ht<<(uint(h)%64)&y*(hv&z)
	*(*int64)(unsafe.Add(a, uint32(oI))) = sF
	*(*int64)(unsafe.Add(a, uint32(ox))) = base.I64_rotl(hu^sF, h)
	hw = g3 + g0 + g0<<(uint(h)%64)&y*(g3&z)
	hx = base.I64_rotl(hs^hp, h)
	hy = hx + g9 + g9<<(uint(h)%64)&y*(hx&z)
	hz = base.I64_rotl(hi^hf, aw)
	hA = base.I64_rotl(hy^hz, au)
	hB = hw + hA + hA<<(uint(h)%64)&y*(hw&z)
	hC = base.I64_rotl(hB^hx, av)
	sG = hC + hy + hy<<(uint(h)%64)&y*(hC&z)
	hD = base.I64_rotl(sG^hA, aw)
	*(*int64)(unsafe.Add(a, uint32(oC))) = hD
	*(*int64)(unsafe.Add(a, uint32(oy))) = sG
	sH = hD + hB + hB<<(uint(h)%64)&y*(hD&z)
	*(*int64)(unsafe.Add(a, uint32(ow))) = sH
	*(*int64)(unsafe.Add(a, uint32(oE))) = base.I64_rotl(sH^hC, h)
	hE = base.I64_rotl(hw^g1, h)
	hF = hE + hq + hq<<(uint(h)%64)&y*(hE&z)
	hG = base.I64_rotl(hF^ha, au)
	hH = hz + hg + hg<<(uint(h)%64)&y*(hz&z)
	hI = hG + hH + hH<<(uint(h)%64)&y*(hG&z)
	hJ = base.I64_rotl(hI^hE, av)
	sI = hJ + hF + hF<<(uint(h)%64)&y*(hJ&z)
	hK = base.I64_rotl(sI^hG, aw)
	*(*int64)(unsafe.Add(a, uint32(oz))) = hK
	*(*int64)(unsafe.Add(a, uint32(oG))) = sI
	sJ = hK + hI + hI<<(uint(h)%64)&y*(hK&z)
	*(*int64)(unsafe.Add(a, uint32(oD))) = sJ
	*(*int64)(unsafe.Add(a, uint32(ot))) = base.I64_rotl(sJ^hJ, h)
	hL = base.I64_rotl(hH^hh, h)
	hM = g2 + hL + hL<<(uint(h)%64)&y*(g2&z)
	hN = base.I64_rotl(hM^hr, au)
	hO = hN + hb + hb<<(uint(h)%64)&y*(hN&z)
	hP = base.I64_rotl(hO^hL, av)
	sK = hP + hM + hM<<(uint(h)%64)&y*(hP&z)
	hQ = base.I64_rotl(sK^hN, aw)
	*(*int64)(unsafe.Add(a, uint32(oH))) = hQ
	*(*int64)(unsafe.Add(a, uint32(ou))) = sK
	sL = hO + hQ + hO<<(uint(h)%64)&y*(hQ&z)
	*(*int64)(unsafe.Add(a, uint32(oA))) = sL
	*(*int64)(unsafe.Add(a, uint32(oB))) = base.I64_rotl(hP^sL, h)
	oJ = b5 + 16
	if oJ != oF {
		b5 = oJ
		goto aI
	}
	base.MemoryCopy(m, aQ, ac, int32(1024))
	bo = -1024
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = bo + aQ
	b6 = 1024
	oK = bp + b6
	xB = *(*int64)(unsafe.Add(a, uint32(oK)))
	bq = ac + b6 + bo
	xC = *(*int64)(unsafe.Add(a, uint32(bq+b6)))
	*(*int64)(unsafe.Add(a, uint32(oK))) = xB ^ xC
	oL = 1032
	oM = bp + oL
	xD = *(*int64)(unsafe.Add(a, uint32(oM)))
	xE = *(*int64)(unsafe.Add(a, uint32(bq+oL)))
	*(*int64)(unsafe.Add(a, uint32(oM))) = xD ^ xE
	oN = 1040
	oO = bp + oN
	xF = *(*int64)(unsafe.Add(a, uint32(oO)))
	xG = *(*int64)(unsafe.Add(a, uint32(bq+oN)))
	*(*int64)(unsafe.Add(a, uint32(oO))) = xF ^ xG
	oP = 1048
	oQ = bp + oP
	xH = *(*int64)(unsafe.Add(a, uint32(oQ)))
	xI = *(*int64)(unsafe.Add(a, uint32(bq+oP)))
	*(*int64)(unsafe.Add(a, uint32(oQ))) = xH ^ xI
	oR = bo + 32
	if oR != 0 {
		bo = oR
		goto aJ
	}
	m.G0 = ac + 2048
	v4 = m.G0
	ad = v4 - 2048
	m.G0 = ad
	oS = 1024
	base.MemoryCopy(m, ad+oS, aQ, oS)
	br = -1024
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = 1024
	oT = ad + b7
	bs = oT + br
	oU = bs + b7
	xJ = *(*int64)(unsafe.Add(a, uint32(oU)))
	bt = I + br
	xK = *(*int64)(unsafe.Add(a, uint32(bt+b7)))
	*(*int64)(unsafe.Add(a, uint32(oU))) = xJ ^ xK
	oV = 1032
	oW = bs + oV
	xL = *(*int64)(unsafe.Add(a, uint32(oW)))
	xM = *(*int64)(unsafe.Add(a, uint32(bt+oV)))
	*(*int64)(unsafe.Add(a, uint32(oW))) = xL ^ xM
	oX = 1040
	oY = bs + oX
	xN = *(*int64)(unsafe.Add(a, uint32(oY)))
	xO = *(*int64)(unsafe.Add(a, uint32(bt+oX)))
	*(*int64)(unsafe.Add(a, uint32(oY))) = xN ^ xO
	oZ = 1048
	o0 = bs + oZ
	xP = *(*int64)(unsafe.Add(a, uint32(o0)))
	xQ = *(*int64)(unsafe.Add(a, uint32(bt+oZ)))
	*(*int64)(unsafe.Add(a, uint32(o0))) = xP ^ xQ
	o1 = br + 32
	if o1 != 0 {
		br = o1
		goto aK
	}
	base.MemoryCopy(m, ad, oT, int32(1024))
	b8 = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o2 = 1024
	R = ad + o2 + b8
	o3 = R + 56
	hR = *(*int64)(unsafe.Add(a, uint32(o3)))
	o4 = R + 24
	sM = *(*int64)(unsafe.Add(a, uint32(o4)))
	i = 1
	A = 8589934590
	B = 4294967295
	hS = hR + sM + sM<<(uint(i)%64)&A*(hR&B)
	o5 = R + 120
	xR = *(*int64)(unsafe.Add(a, uint32(o5)))
	ax = 32
	hT = base.I64_rotl(hS^xR, ax)
	o6 = R + 88
	sN = *(*int64)(unsafe.Add(a, uint32(o6)))
	hU = hT + sN + sN<<(uint(i)%64)&A*(hT&B)
	ay = 40
	hV = base.I64_rotl(hU^hR, ay)
	hW = hV + hS + hS<<(uint(i)%64)&A*(hV&B)
	az = 48
	hX = base.I64_rotl(hW^hT, az)
	o7 = R + 40
	hY = *(*int64)(unsafe.Add(a, uint32(o7)))
	o8 = R + 8
	sO = *(*int64)(unsafe.Add(a, uint32(o8)))
	hZ = hY + sO + sO<<(uint(i)%64)&A*(hY&B)
	o9 = R + 104
	xS = *(*int64)(unsafe.Add(a, uint32(o9)))
	h0 = base.I64_rotl(hZ^xS, ax)
	pa = R + 72
	sP = *(*int64)(unsafe.Add(a, uint32(pa)))
	h1 = h0 + sP + sP<<(uint(i)%64)&A*(h0&B)
	h2 = base.I64_rotl(h1^hY, ay)
	h3 = h2 + hZ + hZ<<(uint(i)%64)&A*(h2&B)
	h4 = base.I64_rotl(h3^h0, az)
	h5 = h4 + h1 + h1<<(uint(i)%64)&A*(h4&B)
	h6 = base.I64_rotl(h5^h2, i)
	pb = R + 32
	h7 = *(*int64)(unsafe.Add(a, uint32(pb)))
	sQ = *(*int64)(unsafe.Add(a, uint32(R)))
	h8 = h7 + sQ + sQ<<(uint(i)%64)&A*(h7&B)
	pc = R + 96
	xT = *(*int64)(unsafe.Add(a, uint32(pc)))
	h9 = base.I64_rotl(h8^xT, ax)
	pd = R - -64
	sR = *(*int64)(unsafe.Add(a, uint32(pd)))
	ia = h9 + sR + sR<<(uint(i)%64)&A*(h9&B)
	ib = base.I64_rotl(ia^h7, ay)
	ic = ib + h8 + h8<<(uint(i)%64)&A*(ib&B)
	id = h6 + ic + ic<<(uint(i)%64)&A*(h6&B)
	ie = base.I64_rotl(hX^id, ax)
	pe = R + 48
	ig = *(*int64)(unsafe.Add(a, uint32(pe)))
	pf = R + 16
	sS = *(*int64)(unsafe.Add(a, uint32(pf)))
	ih = ig + sS + sS<<(uint(i)%64)&A*(ig&B)
	pg = R + 112
	xU = *(*int64)(unsafe.Add(a, uint32(pg)))
	ii = base.I64_rotl(ih^xU, ax)
	ph = R + 80
	sT = *(*int64)(unsafe.Add(a, uint32(ph)))
	ij = ii + sT + sT<<(uint(i)%64)&A*(ii&B)
	ik = base.I64_rotl(ij^ig, ay)
	il = ik + ih + ih<<(uint(i)%64)&A*(ik&B)
	im = base.I64_rotl(il^ii, az)
	in = im + ij + ij<<(uint(i)%64)&A*(im&B)
	io = ie + in + in<<(uint(i)%64)&A*(ie&B)
	ip = base.I64_rotl(io^h6, ay)
	sU = ip + id + id<<(uint(i)%64)&A*(ip&B)
	*(*int64)(unsafe.Add(a, uint32(R))) = sU
	iq = base.I64_rotl(sU^ie, az)
	*(*int64)(unsafe.Add(a, uint32(o5))) = iq
	sV = iq + io + io<<(uint(i)%64)&A*(iq&B)
	*(*int64)(unsafe.Add(a, uint32(ph))) = sV
	*(*int64)(unsafe.Add(a, uint32(o7))) = base.I64_rotl(ip^sV, i)
	ir = hX + hU + hU<<(uint(i)%64)&A*(hX&B)
	is = base.I64_rotl(in^ik, i)
	it = is + h3 + h3<<(uint(i)%64)&A*(is&B)
	iu = base.I64_rotl(ic^h9, az)
	iv = base.I64_rotl(it^iu, ax)
	iw = ir + iv + iv<<(uint(i)%64)&A*(ir&B)
	ix = base.I64_rotl(iw^is, ay)
	sW = ix + it + it<<(uint(i)%64)&A*(ix&B)
	iy = base.I64_rotl(sW^iv, az)
	*(*int64)(unsafe.Add(a, uint32(pc))) = iy
	*(*int64)(unsafe.Add(a, uint32(o8))) = sW
	sX = iy + iw + iw<<(uint(i)%64)&A*(iy&B)
	*(*int64)(unsafe.Add(a, uint32(o6))) = sX
	*(*int64)(unsafe.Add(a, uint32(pe))) = base.I64_rotl(sX^ix, i)
	iz = base.I64_rotl(ir^hV, i)
	iA = iz + il + il<<(uint(i)%64)&A*(iz&B)
	iB = base.I64_rotl(iA^h4, ax)
	iC = iu + ia + ia<<(uint(i)%64)&A*(iu&B)
	iD = iB + iC + iC<<(uint(i)%64)&A*(iB&B)
	iE = base.I64_rotl(iD^iz, ay)
	sY = iE + iA + iA<<(uint(i)%64)&A*(iE&B)
	iF = base.I64_rotl(sY^iB, az)
	*(*int64)(unsafe.Add(a, uint32(o9))) = iF
	*(*int64)(unsafe.Add(a, uint32(pf))) = sY
	sZ = iF + iD + iD<<(uint(i)%64)&A*(iF&B)
	*(*int64)(unsafe.Add(a, uint32(pd))) = sZ
	*(*int64)(unsafe.Add(a, uint32(o3))) = base.I64_rotl(sZ^iE, i)
	iG = base.I64_rotl(iC^ib, i)
	iH = hW + iG + iG<<(uint(i)%64)&A*(hW&B)
	iI = base.I64_rotl(iH^im, ax)
	iJ = iI + h5 + h5<<(uint(i)%64)&A*(iI&B)
	iK = base.I64_rotl(iJ^iG, ay)
	s0 = iK + iH + iH<<(uint(i)%64)&A*(iK&B)
	iL = base.I64_rotl(s0^iI, az)
	*(*int64)(unsafe.Add(a, uint32(pg))) = iL
	*(*int64)(unsafe.Add(a, uint32(o4))) = s0
	s1 = iJ + iL + iJ<<(uint(i)%64)&A*(iL&B)
	*(*int64)(unsafe.Add(a, uint32(pa))) = s1
	*(*int64)(unsafe.Add(a, uint32(pb))) = base.I64_rotl(iK^s1, i)
	pi = b8 + 128
	if pi != o2 {
		b8 = pi
		goto aL
	}
	b9 = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = ad + 1024 + b9
	pj = S + 392
	iM = *(*int64)(unsafe.Add(a, uint32(pj)))
	pk = S + 136
	s2 = *(*int64)(unsafe.Add(a, uint32(pk)))
	j = 1
	C = 8589934590
	D = 4294967295
	iN = iM + s2 + s2<<(uint(j)%64)&C*(iM&D)
	pl = S + 904
	xV = *(*int64)(unsafe.Add(a, uint32(pl)))
	aA = 32
	iO = base.I64_rotl(iN^xV, aA)
	pm = S + 648
	s3 = *(*int64)(unsafe.Add(a, uint32(pm)))
	iP = iO + s3 + s3<<(uint(j)%64)&C*(iO&D)
	aB = 40
	iQ = base.I64_rotl(iP^iM, aB)
	iR = iQ + iN + iN<<(uint(j)%64)&C*(iQ&D)
	aC = 48
	iS = base.I64_rotl(iR^iO, aC)
	pn = S + 264
	iT = *(*int64)(unsafe.Add(a, uint32(pn)))
	po = S + 8
	s4 = *(*int64)(unsafe.Add(a, uint32(po)))
	iU = iT + s4 + s4<<(uint(j)%64)&C*(iT&D)
	pp = S + 776
	xW = *(*int64)(unsafe.Add(a, uint32(pp)))
	iV = base.I64_rotl(iU^xW, aA)
	pq = S + 520
	s5 = *(*int64)(unsafe.Add(a, uint32(pq)))
	iW = iV + s5 + s5<<(uint(j)%64)&C*(iV&D)
	iX = base.I64_rotl(iW^iT, aB)
	iY = iX + iU + iU<<(uint(j)%64)&C*(iX&D)
	iZ = base.I64_rotl(iY^iV, aC)
	i0 = iZ + iW + iW<<(uint(j)%64)&C*(iZ&D)
	i1 = base.I64_rotl(i0^iX, j)
	pr = S + 256
	i2 = *(*int64)(unsafe.Add(a, uint32(pr)))
	s6 = *(*int64)(unsafe.Add(a, uint32(S)))
	i3 = i2 + s6 + s6<<(uint(j)%64)&C*(i2&D)
	ps = S + 768
	xX = *(*int64)(unsafe.Add(a, uint32(ps)))
	i4 = base.I64_rotl(i3^xX, aA)
	pt = S + 512
	s7 = *(*int64)(unsafe.Add(a, uint32(pt)))
	i5 = i4 + s7 + s7<<(uint(j)%64)&C*(i4&D)
	i6 = base.I64_rotl(i5^i2, aB)
	i7 = i6 + i3 + i3<<(uint(j)%64)&C*(i6&D)
	i8 = i1 + i7 + i7<<(uint(j)%64)&C*(i1&D)
	i9 = base.I64_rotl(iS^i8, aA)
	pu = S + 384
	ja = *(*int64)(unsafe.Add(a, uint32(pu)))
	pv = 128
	pw = S + pv
	s8 = *(*int64)(unsafe.Add(a, uint32(pw)))
	jb = ja + s8 + s8<<(uint(j)%64)&C*(ja&D)
	px = S + 896
	xY = *(*int64)(unsafe.Add(a, uint32(px)))
	jc = base.I64_rotl(jb^xY, aA)
	py = S + 640
	s9 = *(*int64)(unsafe.Add(a, uint32(py)))
	jd = jc + s9 + s9<<(uint(j)%64)&C*(jc&D)
	je = base.I64_rotl(jd^ja, aB)
	jf = je + jb + jb<<(uint(j)%64)&C*(je&D)
	jg = base.I64_rotl(jf^jc, aC)
	jh = jg + jd + jd<<(uint(j)%64)&C*(jg&D)
	ji = i9 + jh + jh<<(uint(j)%64)&C*(i9&D)
	jj = base.I64_rotl(ji^i1, aB)
	ta = jj + i8 + i8<<(uint(j)%64)&C*(jj&D)
	*(*int64)(unsafe.Add(a, uint32(S))) = ta
	jk = base.I64_rotl(ta^i9, aC)
	*(*int64)(unsafe.Add(a, uint32(pl))) = jk
	tb = jk + ji + ji<<(uint(j)%64)&C*(jk&D)
	*(*int64)(unsafe.Add(a, uint32(py))) = tb
	*(*int64)(unsafe.Add(a, uint32(pn))) = base.I64_rotl(jj^tb, j)
	jl = iS + iP + iP<<(uint(j)%64)&C*(iS&D)
	jm = base.I64_rotl(jh^je, j)
	jn = jm + iY + iY<<(uint(j)%64)&C*(jm&D)
	jo = base.I64_rotl(i7^i4, aC)
	jp = base.I64_rotl(jn^jo, aA)
	jq = jl + jp + jp<<(uint(j)%64)&C*(jl&D)
	jr = base.I64_rotl(jq^jm, aB)
	tc = jr + jn + jn<<(uint(j)%64)&C*(jr&D)
	js = base.I64_rotl(tc^jp, aC)
	*(*int64)(unsafe.Add(a, uint32(ps))) = js
	*(*int64)(unsafe.Add(a, uint32(po))) = tc
	td = js + jq + jq<<(uint(j)%64)&C*(js&D)
	*(*int64)(unsafe.Add(a, uint32(pm))) = td
	*(*int64)(unsafe.Add(a, uint32(pu))) = base.I64_rotl(td^jr, j)
	jt = base.I64_rotl(jl^iQ, j)
	ju = jt + jf + jf<<(uint(j)%64)&C*(jt&D)
	jv = base.I64_rotl(ju^iZ, aA)
	jw = jo + i5 + i5<<(uint(j)%64)&C*(jo&D)
	jx = jv + jw + jw<<(uint(j)%64)&C*(jv&D)
	jy = base.I64_rotl(jx^jt, aB)
	te = jy + ju + ju<<(uint(j)%64)&C*(jy&D)
	jz = base.I64_rotl(te^jv, aC)
	*(*int64)(unsafe.Add(a, uint32(pp))) = jz
	*(*int64)(unsafe.Add(a, uint32(pw))) = te
	tf = jz + jx + jx<<(uint(j)%64)&C*(jz&D)
	*(*int64)(unsafe.Add(a, uint32(pt))) = tf
	*(*int64)(unsafe.Add(a, uint32(pj))) = base.I64_rotl(tf^jy, j)
	jA = base.I64_rotl(jw^i6, j)
	jB = iR + jA + jA<<(uint(j)%64)&C*(iR&D)
	jC = base.I64_rotl(jB^jg, aA)
	jD = jC + i0 + i0<<(uint(j)%64)&C*(jC&D)
	jE = base.I64_rotl(jD^jA, aB)
	tg = jE + jB + jB<<(uint(j)%64)&C*(jE&D)
	jF = base.I64_rotl(tg^jC, aC)
	*(*int64)(unsafe.Add(a, uint32(px))) = jF
	*(*int64)(unsafe.Add(a, uint32(pk))) = tg
	th = jD + jF + jD<<(uint(j)%64)&C*(jF&D)
	*(*int64)(unsafe.Add(a, uint32(pq))) = th
	*(*int64)(unsafe.Add(a, uint32(pr))) = base.I64_rotl(jE^th, j)
	pz = b9 + 16
	if pz != pv {
		b9 = pz
		goto aM
	}
	base.MemoryCopy(m, aQ, ad, int32(1024))
	bu = -1024
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = bu + aQ
	ca = 1024
	pA = bv + ca
	xZ = *(*int64)(unsafe.Add(a, uint32(pA)))
	bw = ad + ca + bu
	x0 = *(*int64)(unsafe.Add(a, uint32(bw+ca)))
	*(*int64)(unsafe.Add(a, uint32(pA))) = xZ ^ x0
	pB = 1032
	pC = bv + pB
	x1 = *(*int64)(unsafe.Add(a, uint32(pC)))
	x2 = *(*int64)(unsafe.Add(a, uint32(bw+pB)))
	*(*int64)(unsafe.Add(a, uint32(pC))) = x1 ^ x2
	pD = 1040
	pE = bv + pD
	x3 = *(*int64)(unsafe.Add(a, uint32(pE)))
	x4 = *(*int64)(unsafe.Add(a, uint32(bw+pD)))
	*(*int64)(unsafe.Add(a, uint32(pE))) = x3 ^ x4
	pF = 1048
	pG = bv + pF
	x5 = *(*int64)(unsafe.Add(a, uint32(pG)))
	x6 = *(*int64)(unsafe.Add(a, uint32(bw+pF)))
	*(*int64)(unsafe.Add(a, uint32(pG))) = x5 ^ x6
	pH = bu + 32
	if pH != 0 {
		bu = pH
		goto aN
	}
	m.G0 = ad + 2048
	ti = sf
	goto aF
at:
	bJ = aL
	goto au
av:
	if Y == 0 {
		goto aO
	}
	pJ = bj * l8
	if aL == bJ {
		goto aP
	}
	aN = pJ - base.B2i32(ab == 0)
	aT = 0
	goto d
aO:
	aN = ab - 1
	aT = 0
	goto d
aP:
	aN = ab + pJ - 1
	aT = 0
	goto d
aw:
	pK = ab + aP - 1
	goto ax
az:
	bA = -1024
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = bA + X
	pW = 1024
	pX = bB + pW
	yg = *(*int64)(unsafe.Add(a, uint32(pX)))
	bC = bA + cd
	yh = *(*int64)(unsafe.Add(a, uint32(bC+pW)))
	*(*int64)(unsafe.Add(a, uint32(pX))) = yg ^ yh
	pY = 1032
	pZ = bB + pY
	yi = *(*int64)(unsafe.Add(a, uint32(pZ)))
	yj = *(*int64)(unsafe.Add(a, uint32(bC+pY)))
	*(*int64)(unsafe.Add(a, uint32(pZ))) = yi ^ yj
	p0 = 1040
	p1 = bB + p0
	yk = *(*int64)(unsafe.Add(a, uint32(p1)))
	yl = *(*int64)(unsafe.Add(a, uint32(bC+p0)))
	*(*int64)(unsafe.Add(a, uint32(p1))) = yk ^ yl
	p2 = 1048
	p3 = bB + p2
	ym = *(*int64)(unsafe.Add(a, uint32(p3)))
	yn = *(*int64)(unsafe.Add(a, uint32(bC+p2)))
	*(*int64)(unsafe.Add(a, uint32(p3))) = ym ^ yn
	p4 = bA + 32
	if p4 != 0 {
		bA = p4
		goto aQ
	}
	goto aA
Y:
	wb = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	qP = wb << 10
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	wc = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if wc != 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn11742(m, qQ, qP, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	V = W
	goto c
aR:
	m.StepsLeft = b - 1
	Fn6426(m, qQ, qP, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	wd = m.ExcPending
	if wd != 0 {
		goto a
	}
	V = W
	goto c
Z:
	cl = qS<<11 + qR - 1024
	qV = 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qW = 1024
	aS = ae + qW + bG
	yF = *(*int64)(unsafe.Add(a, uint32(aS)))
	bH = bG + cl
	yG = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = yF ^ yG
	qX = 8
	qY = aS + qX
	yH = *(*int64)(unsafe.Add(a, uint32(qY)))
	yI = *(*int64)(unsafe.Add(a, uint32(bH+qX)))
	*(*int64)(unsafe.Add(a, uint32(qY))) = yH ^ yI
	qZ = 16
	q0 = aS + qZ
	yJ = *(*int64)(unsafe.Add(a, uint32(q0)))
	yK = *(*int64)(unsafe.Add(a, uint32(bH+qZ)))
	*(*int64)(unsafe.Add(a, uint32(q0))) = yJ ^ yK
	q1 = 24
	q2 = aS + q1
	yL = *(*int64)(unsafe.Add(a, uint32(q2)))
	yM = *(*int64)(unsafe.Add(a, uint32(bH+q1)))
	*(*int64)(unsafe.Add(a, uint32(q2))) = yL ^ yM
	q3 = bG + 32
	if q3 != qW {
		bG = q3
		goto aT
	}
	q4 = qV + 1
	if q4 != qU {
		cl = cl + qT
		qV = q4
		goto aS
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn6426(m, q7, q6, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn10633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, dA, l, dB, dC, dD, dE, dF, dG, dH, dI, i, f, dJ, dK, dL int32
	var d, bl, bm, dM, dN, C, X, g, D, K, dO, bn, dP, dQ, dR, dS int32
	var bo, dT, bp, dU, dV, dW, Y, bq, dX, dY, Z, L, dZ, d0, s, d1 int32
	var d2, t, c, ap, br, bs, bt, aq, d3, d4, d5, d6, ar, bu, d7, d8 int32
	var p, bv, d9, ea, eb, ec, ed, ee, ef, eg, as, u, bw, bx, aa, by int32
	var E, at, au, ab, bz, F, bA, bB, G, bC, bD, bE, bF, bG, av, bH int32
	var bI, bJ, bK, H, bL, bM, bN, bO, bP, aw, bQ, bR, bS, ax, eh, ei int32
	var ej, bT, ek, el, ay, bU, bV, bW, az, em, en, eo, ep, aA, aB, eq int32
	var n, er, aC, aD, v, bX, bY, aE, aF, aG, ac, bZ, aH, b0, b1, b2 int32
	var es, b3, b4, aI, b5, aJ, b6, b7, b8, b9, ad, aK, ca, N, cb, ae int32
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, aL, aM int32
	var aN, aO, eH, eI, eJ, eK, aP, cc, cd, ce, I, eL, aQ, cf, cg, ch int32
	var aR, eM, eN, eO, eP, aS, ci, cj, ck, eQ, eR, eS, h, cl, aT, aU int32
	var cm, cn, aV, eT, eU, co, O, af, j, eV, eW, eX, aW, cp, cq, cr int32
	var aX, eY, eZ, e0, e1, aY, aZ, cs, ct, cu, e2, P, cv, cw, cx, cy int32
	var cz, ag, e3, e4, e5, e6, e7, e8, e9, e, a0, fa, Q, w, ah, cA int32
	var fb, fc, cB, cC, cD, o, J, cE, cF, cG, ai, fd, x, fe, cH, cI int32
	var ff, cJ, fg, cK, fh, fi, cL, fj, fk, cM, cN, cO, cP, cQ, aj, cR int32
	var a1, a2, cS, fl, fm, cT, ak, a3, cU, a4, al, fn, fo, fp, fq, a5 int32
	var a6, cV, cW, cX, a7, fr, cY, cZ, am, a8, a9, ba, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, R, fB, c0, fC, fD, fE, c1, fF, fG, fH, c2 int32
	var c3, bb, c4, fI, fJ, fK, fL, bc, bd, fM, fN, fO, fP, fQ, be, c5 int32
	var S, T, c6, c7, c8, bf, fR, fS, fT, fU, bg, c9, da, db, fV, fW int32
	var dc, dd, de, U, fX, q, fY, fZ, f0, f1, df, f2, y, r, z, A int32
	var f3, f4, V, an, B, ao, f5, bh, bi int32
	var dg, dh, f6, f7, di, f8, dj, f9, bj, dk, dl, ga, dm, dn, do, dp int64
	var dq, dr, gb, gc, ds, gd, dt, ge, bk, du, dv, gf, dw, dx, dy, W int64
	var dz int64
	k = 0
	dg = 0
	dA = m.G0
	l = dA - 32
	m.G0 = l
	if l1 == k {
		i = k
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if dB != 0 {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if dC != 0 {
		i = k
		goto g
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+144))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	m.StepsLeft = b - 1
	dH = Fn8517(m, dG, l, dF, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH <= 0 {
		bh = k
		bi = l
		goto j
	}
	i = l
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	dL = m.G0
	d = dL - 1232
	m.G0 = d
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bl
	if l1 == bl {
		goto t
	}
	m.StepsLeft = b - 1
	bm = Fn10628(m, l4, l5, l0+8, dJ, dK, d+16, d+12)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if bm == 0 {
		goto u
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = bm
	X = dN
v:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+144))
	K = *(*int32)(unsafe.Add(a, uint32(D)+48))
	if l1 == 0 {
		goto k
	}
	if uint32(l3) < uint32(K) {
		goto w
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if dR == 0 {
		goto x
	}
	dV = *(*int32)(unsafe.Add(a, uint32(D)+32))
	dW = *(*int32)(unsafe.Add(a, uint32(D)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+148))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+152))
	m.StepsLeft = b - 1
	dX = Fn6692(m, d+1132, l1, K)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX == 0 {
		y = 0
		r = d
		z = l
		A = i
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if Z < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1164)) = Z
	L = d + 1168
	*(*int32)(unsafe.Add(a, uint32(d)+1160)) = L
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+144))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	s = d + 1040
	d1 = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	m.StepsLeft = b - 1
	m.T0[d1].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	t = 1
	c = d + 1132
	ap = 0
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if br == ap {
		goto z
	}
	aq = br
A:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if d3&1 != 0 {
		goto B
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = aq + d6
l:
	bu = ar
C:
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+144))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	p = g + d0<<1
	if i != 0 {
		goto D
	}
	bv = p
E:
	d9 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	m.StepsLeft = b - 1
	ea = m.T0[d9].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, g+d8, bv, C, X, c)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea == 0 {
		q = t
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(g)+144))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.StepsLeft = b - 1
	ef = m.T0[ee].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, f, bu, p, g+ed*3, C, X, L, 49)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ef == 0 {
		q = t
		goto b
	}
	as = int32(uint32(dV*dW+7) >> 3)
	if uint32(Z) < uint32(as) {
		q = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1164)) = Z - as
	*(*int32)(unsafe.Add(a, uint32(d)+1160)) = as + L
	u = d + 1160
	bw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+24))
	by = bx - aa + 7
	E = int32(uint32(by) >> 3)
	if uint32(bw) < uint32(E) {
		ax = k
		goto m
	}
	at = bw - E
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = at
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = au + E
	*(*int32)(unsafe.Add(a, uint32(u))) = ab
	bz = aa + 7
	F = int32(uint32(bz) >> 3)
	if uint32(at) < uint32(F) {
		ax = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = at - F
	*(*int32)(unsafe.Add(a, uint32(u))) = F + ab
	if E != 0 {
		goto F
	}
	do = 0
G:
	*(*int64)(unsafe.Add(a, uint32(d+1080))) = do
	if F != 0 {
		goto H
	}
	bS = 0
I:
	*(*int32)(unsafe.Add(a, uint32(d+1076))) = bS
	ax = 1
m:
	if ax == 0 {
		q = t
		goto b
	}
	dy = *(*int64)(unsafe.Add(a, uint32(d)+1080))
	eh = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.StepsLeft = b - 1
	m.T0[eh].(func(*base.Module, int32, int64))(m, s, dy)
	a = m.M
	b = m.StepsLeft
	ei = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	m.StepsLeft = b - 1
	m.T0[ei].(func(*base.Module, int32, int32))(m, s, 3)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+1076))
	ek = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	m.StepsLeft = b - 1
	m.T0[ek].(func(*base.Module, int32, int32))(m, s, bT)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	ay = 0
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bU == ay {
		goto J
	}
	az = bU
K:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if em&1 != 0 {
		goto L
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = az + ep
n:
	aB = aA
M:
	eq = m.G0
	n = eq - 208
	m.G0 = n
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(er)+144))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	if aD == 0 {
		I = 1
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	bX = -1
	bY = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = L
	aF = 0
	aG = n + 32
	ac = k
	bZ = k
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ac) < uint32(v) {
		goto O
	}
	b5 = aE
	aJ = aF
	b6 = ac
P:
	b7 = b6 - v
	*(*int32)(unsafe.Add(a, uint32(aG))) = int32(uint32(aJ)>>(uint(b7)%32)) & int32(int64(bX<<(uint(v)%32))^int64(bX))
	b8 = bZ + 1
	if b8 != aD {
		aE = b5
		aF = aJ
		aG = aG + 4
		ac = b7
		bZ = b8
		goto N
	}
	b9 = 0
	ad = b9
	aK = b9
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n+32+aK<<2)))
	N = n + 176
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(cb)+148))
	et = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	m.StepsLeft = b - 1
	m.T0[et].(func(*base.Module, int32, int32))(m, N, s)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	m.StepsLeft = b - 1
	m.T0[ev].(func(*base.Module, int32, int32))(m, N, 6)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	m.StepsLeft = b - 1
	m.T0[ex].(func(*base.Module, int32, int32))(m, N, s)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	m.StepsLeft = b - 1
	m.T0[ez].(func(*base.Module, int32, int32))(m, N, ad+ca)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(cb)+152))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	m.StepsLeft = b - 1
	eD = m.T0[eC].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, p, g, N, n, 32)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	eF = Fn6699(m, c, n, bY)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF == 0 {
		goto S
	}
	if v != 0 {
		goto T
	}
U:
	cd = 1
	ce = aK + cd
	if ce != aD {
		ad = int32(int64(ad) + int64(int32(1)<<(uint(v)%32)))
		aK = ce
		goto Q
	}
	I = cd
c:
	m.StepsLeft = b - 1
	Fn6408(m, n, 32)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	m.G0 = n + 208
	if I == 0 {
		q = t
		goto b
	}
	aQ = 0
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cf == aQ {
		goto V
	}
	aR = cf
W:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if eM&1 != 0 {
		goto X
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = aR + eP
o:
	ci = aS
Y:
	cj = ci - aB
	if cj < 0 {
		q = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1164)) = cj
	*(*int32)(unsafe.Add(a, uint32(d)+1160)) = aB
	ck = d + 1088
	m.StepsLeft = b - 1
	eQ = Fn10627(m, f, u, L, p, s, ck)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if eQ == 0 {
		q = t
		goto b
	}
	eS = m.G0
	h = eS - 80
	m.G0 = h
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(cl)+144))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(cl)+148))
	eT = *(*int32)(unsafe.Add(a, uint32(aV)+36))
	m.StepsLeft = b - 1
	m.T0[eT].(func(*base.Module, int32))(m, h+48)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if cn != 0 {
		goto Z
	}
aa:
	if aU == 0 {
		goto ab
	}
	co = -1
	O = bT
	af = k
	W = dy
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = h + 48
	eV = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.StepsLeft = b - 1
	m.T0[eV].(func(*base.Module, int32, int32))(m, j, af)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	m.StepsLeft = b - 1
	m.T0[eX].(func(*base.Module, int32, int64))(m, j, W)
	a = m.M
	b = m.StepsLeft
	aW = 0
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cp == aW {
		goto ad
	}
	aX = cp
ae:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if eY&1 != 0 {
		goto af
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = aX + e1
p:
	aZ = aY
ag:
	cs = 16
	ct = h + cs
	cu = 0
	e2 = m.G0
	P = e2 - 48
	m.G0 = P
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+144))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	cz = P + cs
	ag = *(*int32)(unsafe.Add(a, uint32(cv)+148))
	e3 = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	m.StepsLeft = b - 1
	m.T0[e3].(func(*base.Module, int32, int32))(m, cz, j)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	m.StepsLeft = b - 1
	m.T0[e5].(func(*base.Module, int32, int32))(m, j, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	m.StepsLeft = b - 1
	m.T0[e7].(func(*base.Module, int32, int32))(m, j, O)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = m.G0
	e = e9 - 144
	m.G0 = e
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	fa = *(*int32)(unsafe.Add(a, uint32(a0)+144))
	Q = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	w = Q << 1
	ah = *(*int32)(unsafe.Add(a, uint32(a0)+148))
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(a0)+152))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	cB = 0
	if Q == cB {
		am = cB
		goto h
	}
	cC = Q & 3
	cD = e - -64
	if 4 <= uint32(Q) {
		goto ah
	}
	cP = cD
	cQ = ct
ai:
	aj = cP
	cR = cC
	a1 = cQ
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	fl = cS & 15
	*(*uint8)(unsafe.Add(a, uint32(aj+a2))) = uint8(fl)
	fm = int32(uint32(cS) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(fm)
	cT = cR - a2
	if cT != 0 {
		aj = aj + 2
		cR = cT
		a1 = a1 + a2
		goto aj
	}
ak:
	ak = 0
	if w == ak {
		am = ak
		goto h
	}
	a3 = 0
	if 4 <= uint32(w) {
		goto al
	}
	cV = ak
	cW = a3
am:
	cX = cV
	a7 = a3
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(e - -64 + cW + a7))))
	cY = cX + fr
	cZ = a7 + 1
	if cZ != 2 {
		cX = cY
		a7 = cZ
		goto an
	}
	am = cY
h:
	a8 = e - -64 + w
	a9 = 15
	ba = w*a9 - am
	fs = ba & a9
	*(*uint8)(unsafe.Add(a, uint32(a8)+2)) = uint8(fs)
	ft = int32(uint32(ba&240) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(a8)+1)) = uint8(ft)
	fu = int32(uint32(ba)>>8) & a9
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(fu)
	fv = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	m.StepsLeft = b - 1
	m.T0[fv].(func(*base.Module, int32, int32))(m, e, j)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	m.StepsLeft = b - 1
	m.T0[fx].(func(*base.Module, int32, int32))(m, e, 5)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	m.StepsLeft = b - 1
	m.T0[fz].(func(*base.Module, int32, int32))(m, e, j)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	R = cu
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[cA].(func(*base.Module, int32, int32))(m, e, R)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	c0 = 32
	m.StepsLeft = b - 1
	fC = m.T0[fc].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, p, g, e, e+c0, c0)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if fC == 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	m.T0[cA].(func(*base.Module, int32, int32))(m, j, R)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	c1 = 0
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(e - -64 + R))))
	m.StepsLeft = b - 1
	fG = Fn10204(m, f, e+32, c1, fF, p, j, c)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if fG == 0 {
		bb = c1
		goto q
	}
	c2 = 1
	c3 = R + c2
	if w+3 != c3 {
		R = c3
		goto ao
	}
	bb = c2
q:
	c4 = 32
	m.StepsLeft = b - 1
	Fn6408(m, e+c4, c4)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6408(m, e - -64, 67)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.G0 = e + 144
	if bb == 0 {
		S = cu
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	m.StepsLeft = b - 1
	m.T0[fK].(func(*base.Module, int32, int32))(m, j, cz)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if cx == 0 {
		goto aq
	}
	bc = O
	bd = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	fM = Fn6687(m, c, cy, P+12)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM == 0 {
		goto as
	}
	fO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m.StepsLeft = b - 1
	fP = Fn10205(m, f, g, bc^1, bd, p, j, fO, cy)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if fP == 0 {
		goto at
	}
	be = 1
	c5 = bd + be
	if cx != c5 {
		bc = int32(uint32(bc) >> (uint(be) % 32))
		bd = c5
		goto ar
	}
	S = be
e:
	m.G0 = P + 48
	if S == 0 {
		goto au
	}
	if uint32(af) < uint32(aU-1) {
		goto av
	}
	dc = O
	dz = W
aw:
	dd = 1
	de = af + dd
	if aU != de {
		O = dc
		af = de
		W = dz
		goto ac
	}
	U = dd
f:
	m.StepsLeft = b - 1
	Fn6408(m, h+16, 32)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	m.G0 = h + 80
	q = base.B2i32(U == 0)
b:
	m.StepsLeft = b - 1
	fY = Fn6696(m, d+1132)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6408(m, d+1168, 49)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6408(m, d+1088, 32)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if q != 0 {
		goto ax
	}
	df = fY
ay:
	if df != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn6408(m, l1, K)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	y = 0
	r = d
	z = l
	A = i
d:
	if l4 == C {
		V = y
		an = r
		B = z
		ao = A
		goto i
	}
	if r+16 != C {
		goto az
	}
	m.StepsLeft = b - 1
	Fn6408(m, r+16, 1024)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	V = y
	an = r
	B = z
	ao = A
i:
	m.G0 = an + 1232
	if B != ao {
		bh = V
		bi = B
		goto j
	}
	m.StepsLeft = b - 1
	Fn6408(m, B, 32)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	bh = V
	bi = B
j:
	m.G0 = bi + 32
	m.StepsLeft = b
	return bh
s:
	i = l0 + 268
	goto g
a:
	m.StepsLeft = b
	return 0
t:
	C = d + 16
	X = k
	goto v
u:
	V = 0
	an = d
	B = l
	ao = i
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	y = 1
	r = d
	z = l
	A = i
	goto d
w:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bn = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, bn, 8603539)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	m.StepsLeft = b - 1
	Fn11734(m, 57, 179, 8416152, d)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	y = bn
	r = d
	z = l
	A = i
	goto d
x:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bo = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, bo, 8603539)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bp = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 128, bp, bp)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	y = bo
	r = d
	z = l
	A = i
	goto d
y:
	q = 1
	goto b
z:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if bs == 0 {
		ar = ap
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		ar = ap
		goto l
	}
	aq = bt
	goto A
B:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = aq + d4 - d5
	goto C
D:
	bv = i
	goto E
F:
	bA = E & 3
	if 32 <= uint32(by) {
		goto aA
	}
	bF = au
	dk = dg
aB:
	bG = bA
	av = bF
	dl = dk
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(av))))
	dm = ga | dl<<8
	bH = 1
	bI = bG - bH
	if bI != 0 {
		bG = bI
		av = av + bH
		dl = dm
		goto aC
	}
	dn = dm
aD:
	do = dn & int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(aa-bx - -64))%64))
	goto G
aA:
	bB = E & 536870908
	G = au
	dh = dg
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = int64(*(*uint8)(unsafe.Add(a, uint32(G+3))))
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	di = 16
	f8 = int64(*(*uint8)(unsafe.Add(a, uint32(G))))
	dj = 8
	f9 = int64(*(*uint8)(unsafe.Add(a, uint32(G+2))))
	bj = f6 | ((f7|(dh<<(uint(di)%64)|f8<<(uint(dj)%64)))<<(uint(di)%64) | f9<<(uint(dj)%64))
	bC = 4
	bD = G + bC
	bE = bB - bC
	if bE != 0 {
		bB = bE
		G = bD
		dh = bj
		goto aE
	}
	if bA == 0 {
		dn = bj
		goto aD
	}
	bF = bD
	dk = bj
	goto aB
H:
	dp = -1
	bJ = F & 3
	dq = 0
	if 32 <= uint32(bz) {
		goto aF
	}
	bO = ab
	du = dq
aG:
	bP = bJ
	aw = bO
	dv = du
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(aw))))
	dw = gf | dv<<8
	bQ = 1
	bR = bP - bQ
	if bR != 0 {
		bP = bR
		aw = aw + bQ
		dv = dw
		goto aH
	}
	dx = dw
aI:
	bS = base.I32_wrap_i64(dx & (dp<<(uint(base.I64_extend_i32_u(aa))%64) ^ dp))
	goto I
aF:
	bK = F & 536870908
	H = ab
	dr = dq
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(H+3))))
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	ds = 16
	gd = int64(*(*uint8)(unsafe.Add(a, uint32(H))))
	dt = 8
	ge = int64(*(*uint8)(unsafe.Add(a, uint32(H+2))))
	bk = gb | ((gc|(dr<<(uint(ds)%64)|gd<<(uint(dt)%64)))<<(uint(ds)%64) | ge<<(uint(dt)%64))
	bL = 4
	bM = H + bL
	bN = bK - bL
	if bN != 0 {
		bK = bN
		H = bM
		dr = bk
		goto aJ
	}
	if bJ == 0 {
		dx = bk
		goto aI
	}
	bO = bM
	du = bk
	goto aG
J:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if bV == 0 {
		aA = ay
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if bW == 0 {
		aA = ay
		goto n
	}
	az = bW
	goto K
L:
	en = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = az + en - eo
	goto M
O:
	aH = aE
	b0 = aF
	b1 = ac
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = aH + 1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	b3 = 8
	b4 = es | b0<<(uint(b3)%32)
	aI = b1 + b3
	if uint32(aI) < uint32(v) {
		aH = b2
		b0 = b4
		b1 = aI
		goto aK
	}
	b5 = b2
	aJ = b4
	b6 = aI
	goto P
R:
	I = 0
	goto c
S:
	I = 0
	goto c
T:
	aL = 0
	aM = aL
	aN = ad
	aO = ca
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eH = Fn10626(m, f, g, p, s, aO^1+aN, aM, n)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH == 0 {
		I = aL
		goto c
	}
	m.StepsLeft = b - 1
	eJ = Fn6699(m, c, n, bY)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ == 0 {
		I = aL
		goto c
	}
	aP = 1
	cc = aM + aP
	if v != cc {
		aM = cc
		aN = int32(uint32(aN) >> (uint(aP) % 32))
		aO = int32(uint32(aO) >> (uint(aP) % 32))
		goto aL
	}
	goto U
V:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg == 0 {
		aS = aQ
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if ch == 0 {
		aS = aQ
		goto o
	}
	aR = ch
	goto W
X:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ci = aR + eN - eO
	goto Y
Z:
	base.MemoryCopy(m, h+16, ck, cn)
	goto aa
ab:
	U = 1
	goto f
ad:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if cq == 0 {
		aY = aW
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr == 0 {
		aY = aW
		goto p
	}
	aX = cr
	goto ae
af:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = aX + eZ - e0
	goto ag
ah:
	o = cD
	J = ct
	cE = Q & -4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ai = 15
	fd = cG & ai
	*(*uint8)(unsafe.Add(a, uint32(o+cF))) = uint8(fd)
	x = 4
	fe = int32(uint32(cG) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(fe)
	cH = 3
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(J+cF))))
	ff = cI & ai
	*(*uint8)(unsafe.Add(a, uint32(o+cH))) = uint8(ff)
	cJ = 2
	fg = int32(uint32(cI) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o+cJ))) = uint8(fg)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(J+cJ))))
	fh = cK & ai
	*(*uint8)(unsafe.Add(a, uint32(o+5))) = uint8(fh)
	fi = int32(uint32(cK) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o+x))) = uint8(fi)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(J+cH))))
	fj = cL & ai
	*(*uint8)(unsafe.Add(a, uint32(o+7))) = uint8(fj)
	fk = int32(uint32(cL) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o+6))) = uint8(fk)
	cM = J + x
	cN = o + 8
	cO = cE - x
	if cO != 0 {
		o = cN
		J = cM
		cE = cO
		goto aM
	}
	if cC == 0 {
		goto ak
	}
	cP = cN
	cQ = cM
	goto ai
al:
	cU = ak
	a4 = a3
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = e - -64 + a4
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(al+1))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(al+2))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(al+3))))
	a5 = cU + fn + fo + fp + fq
	a6 = a4 + 4
	if w&-4 != a6 {
		cU = a5
		a4 = a6
		goto aN
	}
	if w&2 == 0 {
		am = a5
		goto h
	}
	cV = a5
	cW = a6
	goto am
ap:
	bb = 0
	goto q
aq:
	S = 1
	goto e
as:
	S = 0
	goto e
at:
	S = 0
	goto e
au:
	U = 0
	goto f
av:
	T = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c6 == T {
		goto aO
	}
	bf = c6
aP:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if fR&1 != 0 {
		goto aQ
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = bf + fU
r:
	c9 = bg
aR:
	da = c9 - aZ
	if da < 0 {
		U = T
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aZ
	db = h + 16
	m.StepsLeft = b - 1
	fV = Fn10206(m, f, O, h+8, db, p, h+48, db)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if fV == 0 {
		U = T
		goto f
	}
	dc = base.I32_wrap_i64(W) & int32(int64(co<<(uint(cm)%32))^int64(co))
	dz = int64(uint64(W) >> (uint(base.I64_extend_i32_u(cm)) % 64))
	goto aw
aO:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c7 == 0 {
		bg = T
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if c8 == 0 {
		bg = T
		goto r
	}
	bf = c8
	goto aP
aQ:
	fS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c9 = bf + fS - fT
	goto aR
ax:
	df = 0
	goto ay
az:
	m.StepsLeft = b - 1
	Fn11742(m, C, X, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	V = y
	an = r
	B = z
	ao = A
	goto i
}
func Fn11293(m *base.Module, l0 int32, l1 int32, l2 int32) {
	g := m.StepsLeft
	a := m.M
	var J, bO, c, ao, K, ap, l, L, E, bP, aq, bQ, bR, bS, N, O int32
	var P, Q, ar, bT, as, at, au, av, aw, F, ax, G, ay, H, az, aA int32
	var aB, aC, bU, bV, bW, bX, bY, bZ, b0, b1, R, b2, b3, b4, aD, f int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, d, b5, b6, b7, b8 int32
	var o, h, b, S, b9, i, T, ca, e, U, cb, j, aP, aQ, p, aR int32
	var aS, aT, aU, aV, aW, cc, V, cd, q, aX, ce, aY, aZ, a0, a1, cf int32
	var a2, cg, ch, ci, cj, ck, r, cl, cm, a3, cn, W, a4, co, cp, cq int32
	var cr, cs, ct, cu, cv, s, a5, cw, a6, cx, X, cy, a7, t, a8, cz int32
	var a9, cA, cB, ba, cC, bb, cD, cE, cF, u, Y, cG, Z, cH, cI, bc int32
	var aa, bd, ab, cJ, cK, cL, cM, cN, cO, cP, v, be, cQ, cR, cS, bf int32
	var cT, ac, cU, ad, bg, cV, cW, cX, cY, cZ, c0, c1, c2, w, ae, c3 int32
	var bh, c4, af, c5, ag, bi, x, bj, c6, ah, c7, bk, c8, bl, c9, bm int32
	var y, bn, da, ai, db, dc, bo, bp, bq, dd, de, br, df, bs, dg, dh int32
	var di, dj, dk, dl, z, dm, dn, bt, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, A, bu, dx, bv, dy, aj, dz, bw, B, ak, dA, bx, dB, by, bz int32
	var C, bA, bB, dC, bC, bD, bE, bF, dD, dE, al, dF, dG, dH, dI, dJ int32
	var D, bG, dK, dL, bH, bI, dM, bJ, bK, dN, dO, dP, bL, dQ, n, am int32
	var I, dR, dS, dT, bM, an, dU, bN int32
	var k int64
	J = 0
	bO = m.G0
	c = bO - 192
	m.G0 = c
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = k
	if J < l1 {
		goto a
	}
	au = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+188))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+180))
	F = 16
	ax = *(*int32)(unsafe.Add(a, uint32(c)+176))
	G = 24
	ay = *(*int32)(unsafe.Add(a, uint32(c)+184))
	H = 8
	az = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+164))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+160))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+168))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+152))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	R = 2
	b2 = *(*int32)(unsafe.Add(a, uint32(az<<(uint(R)%32))+uint32(_consts[22])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aB<<(uint(R)%32))+uint32(_consts[23])))
	b4 = *(*int32)(unsafe.Add(a, uint32(av<<(uint(R)%32))+uint32(_consts[22])))
	aD = az | (aA<<(uint(F)%32) | aB<<(uint(G)%32) | aC<<(uint(H)%32))
	f = c
	aE = av | (aw<<(uint(F)%32) | ax<<(uint(G)%32) | ay<<(uint(H)%32))
	aF = bU | (bV<<(uint(F)%32) | bW<<(uint(G)%32) | bX<<(uint(H)%32))
	aG = bY | (bZ<<(uint(F)%32) | b0<<(uint(G)%32) | b1<<(uint(H)%32))
	aH = ax
	aI = aw
	aJ = b3
	aK = b2
	aL = b4
	aM = aA
	aN = aC
	aO = ay
c:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	d = 2
	b5 = *(*int32)(unsafe.Add(a, uint32(aN<<(uint(d)%32))+uint32(_consts[24])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aO<<(uint(d)%32))+uint32(_consts[24])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aH<<(uint(d)%32))+uint32(_consts[23])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aI<<(uint(d)%32))+uint32(_consts[25])))
	o = b6 ^ (b7 ^ (b8 ^ aG ^ aL)) ^ aJ
	h = 22
	b = 1020
	S = int32(uint32(o)>>(uint(h)%32)) & b
	b9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[25])))
	i = 6
	T = int32(uint32(o)>>(uint(i)%32)) & b
	ca = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[22])))
	e = 255
	U = o & e << (uint(d) % 32)
	cb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[24])))
	j = 14
	aP = int32(uint32(o)>>(uint(j)%32)) & b
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[23])))
	p = b5 ^ (aD ^ b9 ^ ca ^ cb) ^ aQ
	aR = int32(uint32(p)>>(uint(i)%32)) & b
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[22])))
	aT = int32(uint32(p)>>(uint(h)%32)) & b
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[24])))
	aV = int32(uint32(p)>>(uint(j)%32)) & b
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[23])))
	cc = *(*int32)(unsafe.Add(a, uint32(aM<<(uint(d)%32))+uint32(_consts[25])))
	V = p & e << (uint(d) % 32)
	cd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[25])))
	q = aU ^ (aW ^ (aS ^ (cc ^ (aE ^ cd))))
	aX = q & e << (uint(d) % 32)
	ce = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[22])))
	aY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(i)%32))&b)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = aS ^ ce ^ aW ^ aU ^ aY
	aZ = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[24])))
	a0 = int32(uint32(q)>>(uint(j)%32)) & b
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[22])))
	cf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[25])))
	a2 = int32(uint32(q)>>(uint(h)%32)) & b
	cg = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[25])))
	ch = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ ^ (a1 ^ (cf ^ (cg ^ ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[24])))
	cj = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[24])))
	ck = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[23])))
	r = a1 ^ (aY ^ (cj ^ (aF ^ ck) ^ aK))
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(i)%32))&b)+uint32(_consts[25])))
	cm = *(*int32)(unsafe.Add(a, uint32(r&e<<(uint(d)%32))+uint32(_consts[22])))
	a3 = int32(uint32(r)>>(uint(h)%32)) & b
	cn = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aQ ^ (ci ^ (cl ^ cm) ^ cn)
	W = 8
	a4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[24])))
	co = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[23])))
	cp = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[23])))
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(j)%32))&b)+uint32(_consts[22])))
	cr = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(f+W))) = a4 ^ (co ^ (cp ^ (cq ^ cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[23])))
	ct = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[23])))
	cu = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[25])))
	cv = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[22])))
	s = aZ ^ (cs ^ (ct ^ (cu ^ cv)) ^ q)
	a5 = int32(uint32(s)>>(uint(h)%32)) & b
	cw = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[25])))
	a6 = int32(uint32(s)>>(uint(j)%32)) & b
	cx = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[23])))
	X = s & e << (uint(d) % 32)
	cy = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[24])))
	a7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(i)%32))&b)+uint32(_consts[22])))
	t = a4 ^ (o ^ (cw ^ cx ^ cy)) ^ a7
	a8 = int32(uint32(t)>>(uint(h)%32)) & b
	cz = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[22])))
	a9 = int32(uint32(t)>>(uint(j)%32)) & b
	cA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[25])))
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(i)%32))&b)+uint32(_consts[22])))
	ba = t & e << (uint(d) % 32)
	cC = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[25])))
	bb = cB ^ cC
	cD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[25])))
	cE = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[23])))
	cF = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[24])))
	u = bb ^ (cD ^ (cE ^ cF) ^ p)
	Y = int32(uint32(u)>>(uint(i)%32)) & b
	cG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[23])))
	Z = u & e << (uint(d) % 32)
	cH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[24])))
	cI = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(f+28))) = cz ^ cA ^ cG ^ cH ^ cI
	bc = 24
	aa = int32(uint32(u)>>(uint(h)%32)) & b
	bd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[23])))
	ab = int32(uint32(u)>>(uint(j)%32)) & b
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[24])))
	cK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(f+bc))) = bd ^ (cJ ^ cK ^ bb)
	cL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[22])))
	cM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[24])))
	cN = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[23])))
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[25])))
	cP = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[22])))
	v = cL ^ (cM ^ (cN ^ (cO ^ cP))) ^ r
	be = int32(uint32(v)>>(uint(i)%32)) & b
	cQ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[23])))
	cR = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[22])))
	cS = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[25])))
	bf = v & e << (uint(d) % 32)
	cT = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[24])))
	ac = int32(uint32(v)>>(uint(j)%32)) & b
	cU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = cQ ^ (cR ^ cS) ^ cT ^ cU
	ad = 16
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(h)%32))&b)+uint32(_consts[23])))
	cV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[25])))
	cW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[25])))
	cX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(f+ad))) = bg ^ (a7 ^ (cV ^ (cW ^ cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[25])))
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[24])))
	c0 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[24])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[25])))
	c2 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[22])))
	w = bd ^ (bg ^ (c0 ^ (c1 ^ c2) ^ s))
	ae = int32(uint32(w)>>(uint(h)%32)) & b
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[25])))
	bh = int32(uint32(w)>>(uint(j)%32)) & b
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[23])))
	af = w & e << (uint(d) % 32)
	c5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[24])))
	ag = int32(uint32(w)>>(uint(i)%32)) & b
	bi = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[22])))
	x = u ^ (cZ ^ (c3 ^ c4 ^ c5)) ^ bi
	bj = int32(uint32(x)>>(uint(j)%32)) & b
	c6 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[23])))
	ah = int32(uint32(x)>>(uint(h)%32)) & b
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[24])))
	bk = int32(uint32(x)>>(uint(i)%32)) & b
	c8 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[22])))
	bl = x & e << (uint(d) % 32)
	c9 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[25])))
	bm = c8 ^ c9
	y = v ^ (cY ^ (c6 ^ c7)) ^ bm
	bn = int32(uint32(y)>>(uint(h)%32)) & b
	da = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[23])))
	ai = int32(uint32(y)>>(uint(j)%32)) & b
	db = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[24])))
	dc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(f+40))) = da ^ db ^ dc ^ bm
	bo = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[24])))
	bp = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[25])))
	bq = y & e << (uint(d) % 32)
	dd = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[24])))
	de = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[22])))
	br = int32(uint32(y)>>(uint(i)%32)) & b
	df = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(f+44))) = bo ^ (bp ^ (dd ^ (de ^ df)))
	bs = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[25])))
	dg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[22])))
	dh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[22])))
	di = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[24])))
	dj = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[23])))
	dk = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[25])))
	dl = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[22])))
	z = dh ^ (di ^ (dj ^ (dk ^ dl))) ^ t
	dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(i)%32))&b)+uint32(_consts[23])))
	dn = *(*int32)(unsafe.Add(a, uint32(z&e<<(uint(d)%32))+uint32(_consts[24])))
	bt = int32(uint32(z)>>(uint(h)%32)) & b
	do = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(f+36))) = bs ^ (dg ^ dm ^ dn ^ do)
	dp = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[25])))
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(j)%32))&b)+uint32(_consts[24])))
	dr = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[25])))
	ds = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(f+32))) = bi ^ (dp ^ (dq ^ (dr ^ ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[24])))
	du = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[23])))
	dv = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[22])))
	dw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[23])))
	A = bo ^ (bp ^ (du ^ (dv ^ dw))) ^ y
	bu = int32(uint32(A)>>(uint(h)%32)) & b
	dx = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[25])))
	bv = int32(uint32(A)>>(uint(i)%32)) & b
	dy = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[22])))
	aj = A & e << (uint(d) % 32)
	dz = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24])))
	bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(j)%32))&b)+uint32(_consts[23])))
	B = dt ^ (dx ^ dy ^ dz) ^ w ^ bw
	ak = B & e << (uint(d) % 32)
	dA = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[25])))
	bx = int32(uint32(B)>>(uint(i)%32)) & b
	dB = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[22])))
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(j)%32))&b)+uint32(_consts[23])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(h)%32))&b)+uint32(_consts[24])))
	C = bs ^ (x ^ (dA ^ dB ^ by ^ bz))
	bA = C & e << (uint(d) % 32)
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[22])))
	dC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[22])))
	bC = int32(uint32(C)>>(uint(W)%32)) & e
	bD = *(*int32)(unsafe.Add(a, uint32(bC<<(uint(d)%32))+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(f+52))) = bB ^ dC ^ by ^ bz ^ bD
	bE = int32(uint32(C)>>(uint(ad)%32)) & e
	bF = *(*int32)(unsafe.Add(a, uint32(bE<<(uint(d)%32))+uint32(_consts[22])))
	dD = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[25])))
	dE = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[24])))
	al = int32(uint32(C)>>(uint(h)%32)) & b
	dF = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[25])))
	dG = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = bF ^ (dD ^ (dE ^ (dF ^ dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[22])))
	dI = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[23])))
	dJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[24])))
	D = bF ^ (bD ^ (dH ^ (dI ^ dJ) ^ z))
	bG = int32(uint32(D)>>(uint(W)%32)) & e
	dK = *(*int32)(unsafe.Add(a, uint32(bG<<(uint(d)%32))+uint32(_consts[25])))
	dL = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[24])))
	bH = int32(uint32(D)>>(uint(ad)%32)) & e
	bI = bH << (uint(d) % 32)
	dM = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[24])))
	bJ = *(*int32)(unsafe.Add(a, uint32(D&e<<(uint(d)%32))+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(f+60))) = bw ^ (dK ^ dL ^ dM ^ bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[23])))
	dN = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[24])))
	dO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[23])))
	dP = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[22])))
	bL = int32(uint32(D) >> (uint(bc) % 32))
	dQ = *(*int32)(unsafe.Add(a, uint32(bL<<(uint(d)%32))+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(f+56))) = bK ^ (dN ^ (dO ^ (dP ^ dQ)))
	if f == c {
		aD = C
		f = f - -64
		aE = D
		aF = B
		aG = A
		aH = bL
		aI = bH
		aJ = bK
		aK = bB
		aL = bJ
		aM = bE
		aN = bC
		aO = bG
		goto c
	}
	n = c
	am = -128
d:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	I = l0 + am
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(I+128))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(n+4)))
	*(*int32)(unsafe.Add(a, uint32(I+136))) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	bM = 31
	an = 16
	*(*int32)(unsafe.Add(a, uint32(I+132))) = dT&bM ^ an
	dU = *(*int32)(unsafe.Add(a, uint32(n+68)))
	*(*int32)(unsafe.Add(a, uint32(I+140))) = dU&bM ^ an
	bN = am + an
	if bN != 0 {
		n = n + 8
		am = bN
		goto d
	}
	m.G0 = c + 192
	m.StepsLeft = g
	return
a:
	ao = 16
	if ao <= l1 {
		goto e
	}
	K = l1
f:
	ap = K & 3
	if 4 <= l1 {
		goto g
	}
	O = J
h:
	P = c + 128 + O<<2
	Q = l2 + O
	ar = ap
i:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	as = 1
	at = ar - as
	if at != 0 {
		P = P + 4
		Q = Q + as
		ar = at
		goto i
	}
j:
	au = base.B2i32(uint32(l1) < 11)
	goto b
e:
	K = ao
	goto f
g:
	l = c + 128
	L = J
k:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	E = l2 + L
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	aq = 4
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	*(*int32)(unsafe.Add(a, uint32(l+aq))) = bQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = bS
	N = L + aq
	if K&28 != N {
		l = l + 16
		L = N
		goto k
	}
	if ap == 0 {
		goto j
	}
	O = N
	goto h
}
func Fn12043(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, cJ, c, cK, cL, cM, be, cN, cO, cP, ah, bf, bg, cQ, bh, bi int32
	var cR, ai, bj, cS, r, cT, cU, cV, bk, cW, d, cX, cY, bl, cZ, e int32
	var s, c0, c1, bm, c2, c3, u, c4, c5, c6, bn, c7, c8, bo, c9, v int32
	var da, db, bp, dc, dd, de, df, bq, j, dg, aj, dh, di, n, br, ak int32
	var dj, dk, H, bs, dl, bt, al, dm, dn, am, do, dp, T, an, dq, dr int32
	var ds, dt, bu, du, dv, dw, w, dx, bv, ao, dy, dz, dA, I, ap, bw int32
	var aq, bx, ar, by, as, at, au, U, bz, av, aw, bA, V, dB, J, ax int32
	var dC, bB, W, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, bC, bD int32
	var bE, bF, bG, dO, dP, dQ, bH, dR, dS, dT, ay, dU, dV, o, bI, az int32
	var x, dW, bJ, aA, dX, dY, dZ, y, d0, d1, d2, d3, d4, d5, bK, d6 int32
	var aB, d7, d8, bL, d9, ea, X, aC, eb, ec, ed, ee, aD, ef, eg, eh int32
	var ei, ej, aE, bM, bN, aF, ek, el, em, en, K, bO, eo, bP, ep, aG int32
	var eq, er, L, es, et, bQ, eu, f, ev, ew, ex, bR, ey, ez, eA, bS int32
	var aH, eB, eC, bT, aI, eD, bU, eE, bV, eF, bW, eG, eH, eI, Y, eJ int32
	var eK, eL, bX, eM, z, aJ, aK, eN, eO, eP, bY, eQ, Z, eR, p, bZ int32
	var eS, b0, g, eT, h, aL, eU, b1, eV, l, eW, b2, eX, A, eY, b3 int32
	var eZ, e0, b4, e1, N, aa, e2, e3, e4, O, e5, P, B, b5, e6, aM int32
	var b6, b7, C, aN, e7, e8, e9, aO, aP, b8, aQ, fa, b9, fb, fc, fd int32
	var ca, cb, t, Q, ab, aR, fe, aS, ff, cc, fg, cd, aT, fh, D, ce int32
	var fi, aU, cf, cg, E, aV, fj, fk, fl, aW, aX, ch, aY, fm, ci, fn int32
	var fo, fp, cj, ck, fq, fr, cl, fs, cm, ft, aZ, fu, a0, a1, cn, co int32
	var fv, cp, fw, q, fx, fy, cq, fz, fA, cr, cs, fB, fC, ct, fD, ac int32
	var a2, fE, a3, fF, cu, fG, cv, a4, ad, fH, fI, fJ, fK, cw, cx, fL int32
	var fM, ae, fN, fO, a5, a6, a7, a8, af, a9, fP, ba, cy, cz, F, cA int32
	var cB, cC, fQ, fR, fS, fT, k, ag, i, cD, fU, fV, fW, fX, cE, fY int32
	var fZ, f0, f1, f2, f3, cF, f4, f5, f6, f7, f8, cG, f9, bb, cH, ga int32
	var gb, gc, R, gd, ge, gf, gg, gh, bc, bd, gi, gj, G, gk, cI int32
	var gl, gm int64
	_, _, _ = cT, f5, ge
	S = 0
	cJ = m.G0
	c = cJ - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = S
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 92
	m.StepsLeft = b - 1
	cL = Fn710(m, cK, 8944841, c+16)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != -1 {
		goto I
	}
	cI = c
J:
	m.G0 = cI + 160
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	be = c + 100
	base.MemoryFill(m, be, int32(0), int32(60))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+96))
	m.StepsLeft = b - 1
	cO = Fn11800(m, be, cN)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		G = c
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if bf == 10 {
		goto K
	}
	bh = ah
	bi = bf
L:
	if bi&255 == 1 {
		goto M
	}
	ai = 0
	m.StepsLeft = b - 1
	bj = Fn11815(m, bh, ai, ai, ai, 2)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = bj
	r = bj
N:
	if r != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	cT = Fn11818(m, c+100)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if cV != 0 {
		goto l
	}
	bk = 0
	m.StepsLeft = b - 1
	Fn18325(m, bk, 2, 8403910, bk)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	G = c
h:
	m.StepsLeft = b - 1
	Fn11802(m, G+100)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cI = G
	goto J
K:
	bg = *(*int32)(unsafe.Add(a, uint32(ah)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+16)))
	bh = bg + 8
	bi = cQ
	goto L
M:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+152))
	r = cR
	goto N
l:
	m.StepsLeft = b - 1
	d = Fn6587(m, 13233932)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if d != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn12019(m)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	G = c
	goto h
O:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cZ = m.G0
	e = cZ - 288
	m.G0 = e
	s = c + 100
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	m.StepsLeft = b - 1
	bm = Fn6802(m, c0, c1, 8672325)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if bm == 0 {
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	u = Fn6801(m, c3, bm)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	m.StepsLeft = b - 1
	bn = Fn11797(m, c5, c6, 8492620)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if bn != 0 {
		goto P
	}
	v = S
Q:
	if d == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	dd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	de = Fn6624(m, dd, 0)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bq = de
S:
	if bq == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	j = Fn6587(m, 13225512)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(cY)))
	dh = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	di = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	n = di
	br = S
	ak = dh
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 0 {
		goto U
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if dj&4 != 0 {
		goto V
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n)+20))
	H = dk
	bs = n + 24
W:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	bt = 0
	if base.B2i32(dl == bt)|base.B2i32(H == bt) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	al = Fn6569(m, H+16)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if al != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = H
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8674177, e - -64)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
i:
	n = bs
	br = H
	ak = ak - 1
	goto T
b:
	m.G0 = e + 288
	if z != 0 {
		bc = d
		bd = c
		goto m
	}
	aJ = c + 52
	aK = 0
	m.StepsLeft = b - 1
	Fn7768(m, aJ, aK, aK, d, aK)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	Fn7769(m, aJ, eO)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if bY == 0 {
		k = d
		ag = l1
		i = c
		cD = r
		goto n
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Z = 0
	eR = m.G0
	p = eR - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Z
	m.StepsLeft = b - 1
	bZ = Fn7770(m, eQ, aJ, bY, p+12)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	b0 = 0
	g = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if base.B2i32(d == Z)|base.B2i32(bZ == b0)|base.B2i32(g == b0) != 0 {
		goto Y
	}
	eT = m.G0
	h = eT - 16
	m.G0 = h
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aL
	if g == aL {
		goto Z
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g)))
	b1 = eU
aa:
	if b1 <= 0 {
		a5 = d
		a6 = l1
		a7 = 1
		a8 = c
		af = p
		a9 = r
		goto o
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	l = Fn7432(m, eV, 172, -1)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if l != -1 {
		goto ab
	}
	a0 = Z
ac:
	a1 = 0
	if a0 != 0 {
		goto ad
	}
	cn = g
ae:
	m.StepsLeft = b - 1
	co = Fn6582(m, cn, h+12, 13232748)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if co <= 0 {
		ae = a1
		goto j
	}
	cp = d + 24
	fw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fw != 0 {
		goto af
	}
ag:
	fI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	fJ = Fn7468(m, cp, 172, 16, fI, co)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if fJ != 0 {
		goto ah
	}
	cx = a1
ai:
	fL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn11740(m, fL, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	ae = cx
j:
	fN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn6264(m, fN, 3455)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	a5 = d
	a6 = l1
	a7 = ae
	a8 = c
	af = p
	a9 = r
o:
	m.G0 = h + 16
	fP = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ba = a5
	cy = a6
	cz = a7
	F = a8
	cA = af
	cB = a9
	cC = fP
aj:
	m.StepsLeft = b - 1
	Fn6264(m, cC, 3455)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	m.G0 = cA + 16
	if cz != 0 {
		k = ba
		ag = cy
		i = F
		cD = cB
		goto n
	}
	m.StepsLeft = b - 1
	Fn12019(m)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(F)+132))
	*(*int32)(unsafe.Add(a, uint32(F))) = fS
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8508672, F)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	bc = ba
	bd = F
m:
	m.StepsLeft = b - 1
	Fn7460(m, bc)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	G = bd
	goto h
p:
	Y = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if d == Y {
		bX = Y
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	m.StepsLeft = b - 1
	eK = Fn7407(m, d+20, eJ)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	bX = eK
ak:
	if bX != 0 {
		z = Y
		goto b
	}
	m.StepsLeft = b - 1
	Fn12019(m)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	z = Y
	goto b
e:
	z = -1
	goto b
d:
	m.StepsLeft = b - 1
	Fn12019(m)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto e
P:
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	bo = Fn6801(m, c8, bn)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if bo == 0 {
		goto d
	}
	v = bo
	goto Q
R:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8574574)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bp = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 524550, bp, bp)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bq = 0
	goto S
al:
	m.StepsLeft = b - 1
	Fn6858(m, j)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if bl == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(bl)))
	dU = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	o = dV
	bI = 0
	az = dU
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == 0 {
		goto an
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if em&4 != 0 {
		goto ao
	}
	en = *(*int32)(unsafe.Add(a, uint32(o)+20))
	K = en
	bO = o + 24
ap:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if eo == 0 {
		goto c
	}
	if K == 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	aG = Fn6569(m, K+16)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if aG != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8673794, e+32)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
c:
	o = bO
	bI = K
	az = az - 1
	goto am
f:
	m.StepsLeft = b - 1
	Fn6858(m, j)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto e
U:
	w = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto at
	}
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = dx
au:
	if bv <= w {
		goto av
	}
	ao = 0
	if base.B2i32(u == ao)|base.B2i32(w < ao) != 0 {
		I = ao
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	if dy <= w {
		I = 0
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+w<<2)))
	I = dA
q:
	ap = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.StepsLeft = b - 1
	bw = Fn18585(m, ap)
	a = m.M
	b = m.StepsLeft
	if uint32(bw) < 9 {
		goto k
	}
	aq = bw - 8
	bx = ap + aq
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if base.B2i32(ar == 0)|base.B2i32(ar != by) != 0 {
		av = ar
		aw = by
		goto r
	}
	as = 8444234
	at = bx + 1
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if U == 0 {
		av = U
		aw = au
		goto r
	}
	bz = 1
	if U == au {
		as = as + bz
		at = at + bz
		goto aw
	}
	av = U
	aw = au
r:
	if av-aw != 0 {
		goto k
	}
	bA = 200
	if uint32(bA) <= uint32(aq) {
		goto ax
	}
	V = aq
ay:
	if V != 0 {
		goto az
	}
aA:
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(e+80+V))) = uint8(dB)
	J = e + 80 | 1
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J-1))))
	switch ax - 44 {
	case 0, 2:
		goto aC
	case 1:
		goto s
	default:
	}
	if ax == 0 {
		goto aD
	}
	if ax != 58 {
		goto s
	}
aC:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dC != 0 {
		goto aE
	}
	bB = e + 80
aF:
	W = bB
aG:
	m.StepsLeft = b - 1
	dD = Fn6569(m, W)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dF = Fn6831(m, j, dD, -1)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if 0 <= dF {
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(I)+8))
	m.StepsLeft = b - 1
	dI = Fn6835(m, j, W, 4096, dH, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI == 0 {
		goto aH
	}
	if j == 0 {
		goto aI
	}
	dN = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	bC = Fn6265(m, dN)
	a = m.M
	b = m.StepsLeft
	bD = 0
	if bD < bC {
		goto aJ
	}
	bE = bD
aK:
	bF = bE
aL:
	if bF == 0 {
		goto aM
	}
k:
	w = w + 1
	goto as
V:
	H = br
	bs = n + 16
	goto W
X:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if dn == 7 {
		goto aN
	}
	m.StepsLeft = b - 1
	du = Fn11812(m, n, j, al)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != -1 {
		goto i
	}
	goto f
aN:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	do = *(*int32)(unsafe.Add(a, uint32(am)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(am)+16))
	T = dp
	an = do
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 0 {
		goto i
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if dr != 0 {
		goto aP
	}
aQ:
	if dq&4 != 0 {
		goto aR
	}
	bu = 24
aS:
	T = T + bu
	an = an - 1
	goto aO
aP:
	m.StepsLeft = b - 1
	ds = Fn11812(m, T, j, al)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds == -1 {
		goto f
	}
	goto aQ
aR:
	bu = 16
	goto aS
av:
	if d != 0 {
		goto aT
	}
	bH = 0
aU:
	if bH != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn12019(m)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto f
aM:
	bG = 0
	m.StepsLeft = b - 1
	Fn18325(m, bG, 2, 8677624, bG)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto f
at:
	bv = -1
	goto au
ax:
	V = bA
	goto ay
az:
	base.MemoryCopy(m, e+80, ap, V)
	goto aA
aD:
	W = e + 80
	goto aG
s:
	J = J + 1
	goto aB
aE:
	bB = J
	goto aF
aH:
	m.StepsLeft = b - 1
	Fn12019(m)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8911560, e)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto f
aI:
	bF = 0
	goto aL
aJ:
	bE = bC
	goto aK
aT:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	m.StepsLeft = b - 1
	dP = Fn6860(m, d+16, j)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bH = dP
	goto aU
an:
	x = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto aW
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	bJ = dW
aX:
	if bJ <= x {
		goto p
	}
	aA = 0
	if base.B2i32(v == aA)|base.B2i32(x < aA) != 0 {
		y = aA
		goto t
	}
	dX = *(*int32)(unsafe.Add(a, uint32(v)))
	if dX <= x {
		y = 0
		goto t
	}
	dY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+x<<2)))
	y = dZ
t:
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	d1 = Fn6569(m, d0)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	d4 = Fn7432(m, d3, d1, -1)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if 0 <= d4 {
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aB = 0
	if d == aB {
		goto aY
	}
	ea = m.G0
	X = ea - 16
	m.G0 = X
	m.StepsLeft = b - 1
	aC = Fn6562(m, bK, 0)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if aC == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	aD = Fn7466(m, aC, 4096, d6, -1)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6548(m, aC)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if aD == 0 {
		aE = aB
		goto v
	}
	m.StepsLeft = b - 1
	eh = Fn7465(m, d+24, aD)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6882(m, aD)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	aE = eh
v:
	m.G0 = X + 16
	bM = 0
	if aE == bM {
		aF = bM
		goto w
	}
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bN
	aF = bN
w:
	if aF != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn12019(m)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(y)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gl
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8911090, e+16)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto e
aW:
	bJ = -1
	goto aX
u:
	x = x + 1
	goto aV
aY:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8417880)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bL = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 786690, bL, bL)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aF = 0
	goto w
aZ:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8417936)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	m.StepsLeft = b - 1
	Fn11734(m, 11, 119, 8504848, X)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	aE = aB
	goto v
ao:
	K = bI
	bO = o + 16
	goto ap
aq:
	bP = 0
	m.StepsLeft = b - 1
	Fn18325(m, bP, 2, 8724982, bP)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto c
ar:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if er == 6 {
		goto a0
	}
	m.StepsLeft = b - 1
	bQ = Fn4704(m, o)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if bQ == 0 {
		goto e
	}
	f = bQ
x:
	ev = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	ez = Fn7468(m, d+24, aG, 4096, f+16, ev)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez == 0 {
		aH = 0
		goto y
	}
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bS
	aH = bS
y:
	if aH == 0 {
		goto a2
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bV&64 != 0 {
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	bW = eF - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto c
	}
	if bV&128 != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn4966(m, f)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto c
a0:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if es&64 != 0 {
		f = L
		goto x
	}
	et = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = et + 1
	f = L
	goto x
a1:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8826582)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bR = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 786690, bR, bR)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	aH = 0
	goto y
a2:
	m.StepsLeft = b - 1
	Fn12019(m)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = f
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8911595, e+48)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bT&64 != 0 {
		goto e
	}
	aI = -1
	eD = *(*int32)(unsafe.Add(a, uint32(f)))
	bU = eD - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU != 0 {
		z = aI
		goto b
	}
	if bT&128 != 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn4966(m, f)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	z = aI
	goto b
a4:
	m.StepsLeft = b - 1
	Fn18598(m, f)
	a = m.M
	b = m.StepsLeft
	z = aI
	goto b
a3:
	m.StepsLeft = b - 1
	Fn18598(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 3
	fU = *(*int32)(unsafe.Add(a, uint32(i)+152))
	fV = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if k == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+36))
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+52))
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+56))
	m.StepsLeft = b - 1
	f2 = Fn7813(m, 13233784, k+28, 0, fZ, k, fU, fV, f0, f1)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	cF = f2
a6:
	if cF != 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn12019(m)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	cG = 0
	m.StepsLeft = b - 1
	Fn18325(m, cG, 2, 8425806, cG)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	bb = k
a8:
	if cD == 0 {
		goto a9
	}
ba:
	if bb == 0 {
		G = i
		goto h
	}
	bc = bb
	bd = i
	goto m
Y:
	ba = d
	cy = l1
	cz = bZ
	F = c
	cA = p
	cB = r
	cC = g
	goto aj
Z:
	b1 = -1
	goto aa
ab:
	m.StepsLeft = b - 1
	b2 = Fn7473(m, d, 172)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b2
	if b2 == 0 {
		goto bb
	}
	A = h + 8
	if A != 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8481865)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	b4 = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 786690, b4, b4)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	aZ = 0
z:
	if aZ == 0 {
		goto bd
	}
	fu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a0 = fu
	goto ac
bb:
	a5 = d
	a6 = l1
	a7 = 0
	a8 = c
	af = p
	a9 = r
	goto o
A:
	ft = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = ft
	goto z
be:
	N = Z
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 0
	if base.B2i32(g == aa)|base.B2i32(N < aa) != 0 {
		O = aa
		goto B
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if e2 <= N {
		O = 0
		goto B
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+N<<2)))
	O = e4
B:
	if O != 0 {
		goto bg
	}
	P = aa
bh:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto g
	}
	b5 = 0
	if B == b5 {
		goto bi
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(B)))
	aM = e6
bj:
	b6 = 0
	if b6 < aM {
		goto bk
	}
	b7 = b6
bl:
	C = b5
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == b7 {
		goto g
	}
	aN = 0
	if base.B2i32(B == aN)|base.B2i32(C < aN) != 0 {
		aO = aN
		goto C
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if e7 <= C {
		aO = 0
		goto C
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+C<<2)))
	aO = e9
C:
	aP = C + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(P)+12))
	b9 = aQ - fa
	if b9 != 0 {
		goto bn
	}
	if aQ == 0 {
		goto bo
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(P)+16))
	m.StepsLeft = b - 1
	fd = Fn18572(m, fb, fc, aQ)
	a = m.M
	b = m.StepsLeft
	ca = fd
bp:
	cb = ca
bq:
	if cb != 0 {
		C = aP
		goto bm
	}
	if aP == 0 {
		goto g
	}
	t = aP - 1
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	ab = 0
	if base.B2i32(Q == ab)|base.B2i32(t < ab) != 0 {
		aT = ab
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aR <= t {
		aT = ab
		goto D
	}
	fe = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aS = fe + t<<2
	ff = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aR-1 != t {
		goto bs
	}
	cd = t
bt:
	*(*int32)(unsafe.Add(a, uint32(Q))) = cd
	aT = ff
D:
	m.StepsLeft = b - 1
	Fn7431(m, aT)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(A)))
	if D == 0 {
		goto g
	}
	ce = 0
	if D == ce {
		goto bu
	}
	fi = *(*int32)(unsafe.Add(a, uint32(D)))
	aU = fi
bv:
	cf = 0
	if cf < aU {
		goto bw
	}
	cg = cf
bx:
	E = ce
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == cg {
		goto g
	}
	aV = 0
	if base.B2i32(D == aV)|base.B2i32(E < aV) != 0 {
		aW = aV
		goto E
	}
	fj = *(*int32)(unsafe.Add(a, uint32(D)))
	if fj <= E {
		aW = 0
		goto E
	}
	fk = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(fk+E<<2)))
	aW = fl
E:
	aX = E + 1
	ch = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ci = aY - fm
	if ci != 0 {
		goto bz
	}
	if aY == 0 {
		goto bA
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(P)+16))
	m.StepsLeft = b - 1
	fp = Fn18572(m, fn, fo, aY)
	a = m.M
	b = m.StepsLeft
	cj = fp
bB:
	ck = cj
bC:
	if ck != 0 {
		E = aX
		goto by
	}
	if aX != 0 {
		t = aX - 1
		goto br
	}
g:
	m.StepsLeft = b - 1
	fq = Fn7436(m, A, O)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if fq != 0 {
		goto bD
	}
	aZ = 0
	goto z
bc:
	if g == 0 {
		goto bE
	}
	eY = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = eY
bF:
	if b3 <= 0 {
		goto A
	}
	goto be
bE:
	b3 = -1
	goto bF
bg:
	e5 = *(*int32)(unsafe.Add(a, uint32(O)))
	P = e5
	goto bh
bi:
	aM = -1
	goto bj
bk:
	b7 = aM
	goto bl
bn:
	ca = b9
	goto bp
bo:
	cb = 0
	goto bq
bs:
	cc = (aR + (t ^ -1)) << 2
	if cc != 0 {
		goto bG
	}
bH:
	fg = *(*int32)(unsafe.Add(a, uint32(Q)))
	cd = fg - 1
	goto bt
bG:
	base.MemoryCopy(m, aS, aS+4, cc)
	goto bH
bu:
	aU = -1
	goto bv
bw:
	cg = aU
	goto bx
bz:
	cj = ci
	goto bB
bA:
	ck = 0
	goto bC
bD:
	cl = N + 1
	if g == 0 {
		goto bI
	}
	fs = *(*int32)(unsafe.Add(a, uint32(g)))
	cm = fs
bJ:
	if cm <= cl {
		goto A
	}
	N = cl
	goto bf
bI:
	cm = -1
	goto bJ
bd:
	ae = 0
	goto j
ad:
	cn = a0
	goto ae
af:
	q = *(*int32)(unsafe.Add(a, uint32(cp)))
	if q == 0 {
		goto bK
	}
	if q == 0 {
		goto bL
	}
	fA = *(*int32)(unsafe.Add(a, uint32(q)))
	cr = fA
bM:
	cs = 0
	if base.B2i32(l < cr)&base.B2i32(cs <= l) == cs {
		goto bN
	}
	ac = 0
	if base.B2i32(q == ac)|base.B2i32(l < ac) != 0 {
		a4 = ac
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a2 <= l {
		a4 = ac
		goto F
	}
	fE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a3 = fE + l<<2
	fF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a2-1 != l {
		goto bO
	}
	cv = l
bP:
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	a4 = fF
F:
	ad = a4
G:
	if ad == 0 {
		ae = a1
		goto j
	}
	m.StepsLeft = b - 1
	Fn6882(m, ad)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto ag
bK:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8516136)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	cq = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 786690, cq, cq)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	ad = 0
	goto G
bL:
	cr = -1
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8516136)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	ct = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 524550, ct, ct)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	ad = 0
	goto G
bO:
	cu = (a2 + (l ^ -1)) << 2
	if cu != 0 {
		goto bQ
	}
bR:
	fG = *(*int32)(unsafe.Add(a, uint32(q)))
	cv = fG - 1
	goto bP
bQ:
	base.MemoryCopy(m, a3, a3+4, cu)
	goto bR
ah:
	cw = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cw
	cx = cw
	goto ai
a5:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8579188)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	cE = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 786690, cE, cE)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cF = 0
	goto a6
a7:
	f4 = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	f5 = Fn719(m, ag, f4)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(f7-8))) = k
	bb = 0
	goto a8
a9:
	cH = i + 32
	ga = *(*int32)(unsafe.Add(a, uint32(i)+152))
	m.StepsLeft = b - 1
	Fn11994(m, cH, ga, 1)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(i)+84))
	R = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if gd != 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn4683(m, R+8)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(i)+36))
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = gm
	gh = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = gh
H:
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = 0
	goto ba
bS:
	m.StepsLeft = b - 1
	ge = Fn776(m, R, cH)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto H
	goto H
}
func Fn12062(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, bR, c, ax, N, bS, O, bT, ay, az, bU, aA, bV, P, aB, aC int32
	var bW, aD, aE, Q, bX, aF, aG, bY, Y, Z, aa, aH, bZ, R, aI, b0 int32
	var aJ, aK, aL, ab, aM, ac, ad, b1, b2, aN, b3, b4, ae, b5, b6, aO int32
	var b7, b8, S, b9, ca, aP, cb, cc, cd, s, ce, g, cf, e, cg, aQ int32
	var ch, af, ci, cj, ck, T, ag, cl, ah, cm, cn, aR, co, aS, cp, cq int32
	var cr, aT, ai, cs, ct, aU, cu, aV, cv, cw, aW, cx, cy, cz, cA, cB int32
	var t, aj, cC, C, cD, aX, aY, j, cE, cF, ak, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, aZ, cS, cT, cU, a0, a1, cV, cW, a2 int32
	var cX, cY, cZ, a3, c0, a4, c1, a5, a6, k, c2, c3, al, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, a7, dg, dh, di, a8, a9, dj int32
	var dk, ba, dl, dm, dn, bb, do, bc, dp, bd, l, be, dq, bf, J, am int32
	var dr, ds, dt, h, v, du, bg, dv, dw, bh, dx, bi, dy, dz, bj, d int32
	var dA, dB, bk, dC, bl, dD, n, dE, dF, dG, bm, dH, dI, dJ, o, dK int32
	var bn, an, bo, dL, dM, dN, dO, dP, dQ, bp, dR, U, bq, br, dS, dT int32
	var bs, dU, dV, bt, ao, dW, dX, dY, dZ, d0, d1, w, x, d2, y, d3 int32
	var d4, d5, d6, d7, ap, d8, d9, ea, eb, bu, ec, ed, bv, ee, ef, D int32
	var V, eg, aq, eh, ar, E, ei, ej, ek, el, em, en, eo, W, ep, eq int32
	var er, K, es, et, eu, ev, ew, bw, p, ex, ey, ez, eA, bx, eB, eC int32
	var eD, by, eE, f, eF, bz, bA, eG, bB, eH, eI, eJ, as, eK, eL, bC int32
	var eM, eN, q, eO, eP, at, eQ, eR, z, au, bD, eS, eT, X, bE, bF int32
	var bG, eU, L, eV, eW, r, av, eX, eY, eZ, e0, bH, bI, e1, bJ, e2 int32
	var bK, bL, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg int32
	var bM, fh, fi, fj, fk, bN, fl, fm, fn, aw, fo, bO, u, A, B, fp int32
	var fq, fr, fs, ft, fu, bP, bQ, F, G, H, I, fv int32
	_, _, _ = e3, fp, fr
	i = 0
	bR = m.G0
	c = bR - 48
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = i
	ax = 1
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = ax
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 5
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = i
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N&-4 != 4 {
		goto H
	}
	O = l0 + 48
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bT != 6 {
		goto I
	}
	aA = *(*int32)(unsafe.Add(b, uint32(O)))
	if aA != 0 {
		P = aA
		goto r
	}
	bV = *(*int32)(unsafe.Add(b, 12))
	aD = 0
	aE = bV
J:
	Q = l0 - -64
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bX == 6 {
		goto K
	}
	aF = 2
	m.StepsLeft = a - 1
	aG = Fn690(m, Q, aF)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if aG != 0 {
		R = aG
		goto s
	}
	Y = aF
	Z = Q
	aa = 16
t:
	F = Y
	G = Z
	H = 9
	I = aa
g:
	m.StepsLeft = a - 1
	Fn673(m, H, F, 0, I, G)
	b = m.M
	a = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
L:
	m.G0 = c + 48
	m.StepsLeft = a
	return
H:
	m.StepsLeft = a - 1
	Fn672(m, 4, 7)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS == 0 {
		F = i
		G = i
		H = ax
		I = i
		goto g
	}
a:
	m.StepsLeft = a
	return
u:
	aL = l0 + 96
	ab = 9
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if aM == 7 {
		goto M
	}
	if aM != 1 {
		goto N
	}
	ac = 0
O:
	if N == 4 {
		goto f
	}
	ad = l0 + 112
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	if b1 == 4 {
		goto P
	}
	aN = 5
	m.StepsLeft = a - 1
	b3 = Fn697(m, ad, c+44, aN)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		bP = aN
		bQ = ad
		goto v
	}
Q:
	if uint32(N) < 6 {
		goto f
	}
	ae = l0 + 128
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+136)))
	if b5 == 4 {
		goto R
	}
	aO = 6
	m.StepsLeft = a - 1
	b7 = Fn697(m, ae, c+40, aO)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		bP = aO
		bQ = ae
		goto v
	}
S:
	if N != 7 {
		goto f
	}
	S = l0 + 144
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+152)))
	switch b9 - 4 {
	case 0:
		goto T
	default:
	case 2:
		goto U
	}
	aP = 7
	m.StepsLeft = a - 1
	cb = Fn704(m, S, c+32, c+36, aP)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		goto f
	}
	F = aP
	G = S
	H = ab
	I = 28
	goto g
s:
	aI = *(*int32)(unsafe.Add(b, uint32(R)+12))
	m.StepsLeft = a - 1
	b0 = Fn18585(m, R+16)
	b = m.M
	a = m.StepsLeft
	if aI == b0 {
		aJ = aI
		aK = R
		goto u
	}
	F = 2
	G = Q
	H = 9
	I = 16
	goto g
K:
	aH = *(*int32)(unsafe.Add(b, uint32(Q)))
	if aH != 0 {
		R = aH
		goto s
	}
	bZ = *(*int32)(unsafe.Add(b, 12))
	aJ = bZ
	aK = 0
	goto u
r:
	aB = 16
	aC = *(*int32)(unsafe.Add(b, uint32(P)+12))
	m.StepsLeft = a - 1
	bW = Fn18585(m, P+aB)
	b = m.M
	a = m.StepsLeft
	if aC == bW {
		aD = P
		aE = aC
		goto J
	}
	Y = 1
	Z = O
	aa = aB
	goto t
I:
	ay = 1
	m.StepsLeft = a - 1
	az = Fn690(m, O, ay)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if az != 0 {
		P = az
		goto r
	}
	Y = ay
	Z = O
	aa = 16
	goto t
M:
	ac = aL
	goto O
N:
	F = 4
	G = aL
	H = ab
	I = 7
	goto g
v:
	F = bP
	G = bQ
	H = ab
	I = 0
	goto g
f:
	m.StepsLeft = a - 1
	s = Fn11819(m, aD+16, aE, 1, 8542940)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if s == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	g = Fn11819(m, aK+16, aJ, 2, 8414968)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if g == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	e = Fn6253(m, 0)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if e == 0 {
		goto V
	}
	aQ = l0 + 80
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if ch == 7 {
		goto W
	}
	aT = 0
	m.StepsLeft = a - 1
	ai = Fn11806(m, aQ, c+31, 3, aT, aT)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if ai == 0 {
		u = e
		A = g
		B = i
		goto d
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(c)+31)))
	if ct == 0 {
		goto X
	}
	aV = ai
Y:
	m.StepsLeft = a - 1
	cv = Fn6261(m, e, aV)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv <= 0 {
		aw = i
		goto k
	}
Z:
	aW = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if aW != 0 {
		goto aa
	}
	cz = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	cA = Fn11970(m, cz)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	t = cA
ab:
	if t == 0 {
		goto ac
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if t == 0 {
		goto ad
	}
	cD = *(*int32)(unsafe.Add(b, uint32(t)+16))
	aX = cD
ae:
	if aX&2097152 != 0 {
		goto af
	}
	a6 = 0
	m.StepsLeft = a - 1
	k = Fn11944(m, a6, a6)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if k == 0 {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if c3 == 0 {
		goto ag
	}
	c5 = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	c6 = Fn6568(m, c5)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 23 {
		goto x
	}
	a8 = 8737288
	a9 = 107
ah:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, a8)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	ba = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, a9, ba, ba)
	b = m.M
	a = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
l:
	m.StepsLeft = a - 1
	Fn11940(m, k)
	b = m.M
	a = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bb = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, bb, 8411668)
	b = m.M
	a = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bc = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 524334, bc, bc)
	b = m.M
	a = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bd = bb
ai:
	l = bd
aj:
	be = 524334
	if l == 0 {
		as = be
		goto y
	}
	if e == 0 {
		goto ak
	}
	dq = *(*int32)(unsafe.Add(b, uint32(e)))
	bf = dq
al:
	if bf <= 0 {
		goto z
	}
	J = 0
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = 0
	if base.B2i32(e == am)|base.B2i32(J < am) != 0 {
		h = am
		goto A
	}
	dr = *(*int32)(unsafe.Add(b, uint32(e)))
	if dr <= J {
		h = 0
		goto A
	}
	ds = *(*int32)(unsafe.Add(b, uint32(e)+4))
	dt = *(*int32)(unsafe.Add(b, uint32(ds+J<<2)))
	h = dt
A:
	if l != 0 {
		goto an
	}
	v = 0
ao:
	du = *(*int32)(unsafe.Add(b, uint32(l)))
	m.StepsLeft = a - 1
	bg = Fn6568(m, du)
	b = m.M
	a = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if base.B2i32(bg == 23)|base.B2i32(bg == 1059) == 0 {
		goto ap
	}
	dz = *(*int32)(unsafe.Add(b, uint32(l)+4))
	bj = *(*int32)(unsafe.Add(b, uint32(dz)+8))
	if bj == 0 {
		goto aq
	}
	m.StepsLeft = a - 1
	d = Fn6587(m, 13448304)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if d == 0 {
		goto ar
	}
	m.StepsLeft = a - 1
	n = Fn8464(m, h)
	b = m.M
	a = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if n == 0 {
		goto as
	}
	m.StepsLeft = a - 1
	dI = Fn11928(m, n)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	switch dI {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8442652)
	b = m.M
	a = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	by = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 125, by, by)
	b = m.M
	a = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	f = d
b:
	m.StepsLeft = a - 1
	Fn6639(m, f, 13448304)
	b = m.M
	a = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bz = 0
av:
	if bz != 0 {
		goto aw
	}
	as = 137
y:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8410815)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	bC = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, as, bC, bC)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11940(m, l)
	b = m.M
	a = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	q = 0
ax:
	if q == 0 {
		aw = t
		goto k
	}
	eO = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if ac == 0 {
		goto m
	}
	eP = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if eP != 1 {
		goto m
	}
	at = *(*int32)(unsafe.Add(b, uint32(ac)))
	eQ = *(*int32)(unsafe.Add(b, uint32(at)+20))
	eR = *(*int32)(unsafe.Add(b, uint32(at)+16))
	z = eR
	au = eQ
	bD = 0
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if au == 0 {
		goto m
	}
	eS = int32(*(*uint8)(unsafe.Add(b, uint32(at)+8)))
	if eS&4 != 0 {
		goto az
	}
	eT = *(*int32)(unsafe.Add(b, uint32(z)+20))
	X = eT
	bE = z + 24
aA:
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(z)+8)))
	if bF != 6 {
		goto aB
	}
	L = *(*int32)(unsafe.Add(b, uint32(z)))
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(L)+4)))
	if eV&64 != 0 {
		r = L
		goto B
	}
	eW = *(*int32)(unsafe.Add(b, uint32(L)))
	*(*int32)(unsafe.Add(b, uint32(L))) = eW + 1
	r = L
B:
	if X != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = r + 16
	m.StepsLeft = a - 1
	eZ = Fn6342(m, g, 8965463, c)
	b = m.M
	a = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	bH = eZ
aD:
	bI = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if bI&64 != 0 {
		goto n
	}
	e1 = *(*int32)(unsafe.Add(b, uint32(r)))
	bJ = e1 - 1
	*(*int32)(unsafe.Add(b, uint32(r))) = bJ
	if bJ != 0 {
		goto n
	}
	if bI&128 != 0 {
		goto aE
	}
	m.StepsLeft = a - 1
	Fn4966(m, r)
	b = m.M
	a = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
n:
	if bH < 0 {
		goto e
	}
aF:
	z = bE
	au = au - 1
	bD = X
	goto ay
P:
	b2 = *(*int32)(unsafe.Add(b, uint32(ad)))
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = b2
	goto Q
R:
	b6 = *(*int32)(unsafe.Add(b, uint32(ae)))
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = b6
	goto S
U:
	cd = *(*int32)(unsafe.Add(b, uint32(S)))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = cd
	goto f
T:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 0
	ca = *(*int32)(unsafe.Add(b, uint32(S)))
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = ca
	goto f
d:
	m.StepsLeft = a - 1
	fp = Fn6315(m, s)
	b = m.M
	a = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fr = Fn6315(m, A)
	b = m.M
	a = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if u != 0 {
		goto aG
	}
C:
	m.StepsLeft = a - 1
	Fn11971(m, B)
	b = m.M
	a = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto L
w:
	bO = 0
	u = bO
	A = bO
	B = i
	goto d
V:
	u = 0
	A = g
	B = i
	goto d
k:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	u = e
	A = g
	B = aw
	goto d
W:
	af = *(*int32)(unsafe.Add(b, uint32(aQ)))
	ci = *(*int32)(unsafe.Add(b, uint32(af)+8))
	cj = *(*int32)(unsafe.Add(b, uint32(af)+16))
	ck = *(*int32)(unsafe.Add(b, uint32(af)+20))
	T = cj
	ag = ck
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ag == 0 {
		goto Z
	}
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(T+8))))
	if cl != 0 {
		goto aI
	}
aJ:
	T = T + (ci<<1&8 ^ 24)
	ag = ag - 1
	goto aH
D:
	u = e
	A = g
	B = 0
	goto d
aK:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto D
E:
	goto aK
aI:
	m.StepsLeft = a - 1
	ah = Fn11806(m, T, c+31, 3, 1, 0)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if ah == 0 {
		goto D
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(c)+31)))
	if cn == 0 {
		goto aL
	}
	aS = ah
aM:
	m.StepsLeft = a - 1
	cp = Fn6261(m, e, aS)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp <= 0 {
		goto E
	}
	goto aJ
aL:
	m.StepsLeft = a - 1
	aR = Fn7803(m, ah)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aR == 0 {
		goto E
	}
	aS = aR
	goto aM
X:
	m.StepsLeft = a - 1
	aU = Fn7803(m, ai)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aU == 0 {
		aw = i
		goto k
	}
	aV = aU
	goto Y
aa:
	m.StepsLeft = a - 1
	cx = Fn11969(m, aW+16)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	t = cx
	goto ab
ac:
	aj = 0
	m.StepsLeft = a - 1
	Fn18325(m, aj, 2, 8535298, aj)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	u = e
	A = g
	B = aj
	goto d
ad:
	aX = 0
	goto ae
af:
	aY = 0
	m.StepsLeft = a - 1
	j = Fn11944(m, aY, aY)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if j == 0 {
		goto o
	}
	cF = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if cF == 0 {
		goto aN
	}
	cH = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	cI = Fn6568(m, cH)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI == 1059 {
		goto F
	}
	a0 = 8737236
	a1 = 107
aO:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, a0)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a2 = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, a1, a2, a2)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
o:
	m.StepsLeft = a - 1
	Fn11940(m, j)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a3 = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, a3, 8411636)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a4 = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 524334, a4, a4)
	b = m.M
	a = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	a5 = a3
aP:
	l = a5
	goto aj
F:
	aZ = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if aZ == 0 {
		goto o
	}
	cS = *(*int32)(unsafe.Add(b, uint32(aZ)+12))
	m.StepsLeft = a - 1
	cT = Fn11921(m, cS, t)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT != 0 {
		a5 = j
		goto aP
	}
	goto o
aQ:
	*(*int32)(unsafe.Add(b, uint32(ak))) = 0
	m.StepsLeft = a - 1
	cK = Fn6558(m, 21)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(b, uint32(j)+4))
	cN = *(*int32)(unsafe.Add(b, uint32(cM)+12))
	*(*int32)(unsafe.Add(b, uint32(cN))) = cK
	cO = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	Fn6548(m, cO)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cQ = Fn6558(m, 1059)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = cQ
	goto F
aN:
	m.StepsLeft = a - 1
	ak = Fn6587(m, 13448796)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = ak
	if ak != 0 {
		goto aQ
	}
	a0 = 8446127
	a1 = 524301
	goto aO
x:
	a7 = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if a7 == 0 {
		goto l
	}
	dg = *(*int32)(unsafe.Add(b, uint32(a7)+12))
	m.StepsLeft = a - 1
	dh = Fn11921(m, dg, t)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh != 0 {
		bd = k
		goto ai
	}
	goto l
aR:
	*(*int32)(unsafe.Add(b, uint32(al))) = 0
	m.StepsLeft = a - 1
	c8 = Fn6558(m, 21)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(b, uint32(k)+4))
	db = *(*int32)(unsafe.Add(b, uint32(da)+12))
	*(*int32)(unsafe.Add(b, uint32(db))) = c8
	dc = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	Fn6548(m, dc)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	de = Fn6558(m, 23)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k))) = de
	goto x
ag:
	m.StepsLeft = a - 1
	al = Fn6587(m, 13448464)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = al
	if al != 0 {
		goto aR
	}
	a8 = 8446103
	a9 = 524301
	goto ah
z:
	if C&64 == 0 {
		goto aS
	}
aT:
	if C&20480 == 0 {
		goto aU
	}
aV:
	q = l
	goto ax
ak:
	bf = -1
	goto al
an:
	v = l + 8
	goto ao
ap:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bh = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, bh, 8660526)
	b = m.M
	a = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bi = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 107, bi, bi)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	f = bh
	goto b
aq:
	f = 0
	goto b
ar:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bk = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, bk, 8442652)
	b = m.M
	a = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bl = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 524301, bl, bl)
	b = m.M
	a = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	f = bk
	goto b
as:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8442652)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bm = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 113, bm, bm)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	f = d
	goto b
p:
	m.StepsLeft = a - 1
	ex = Fn6261(m, bj, d)
	b = m.M
	a = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ex != 0 {
		bz = d
		goto av
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8442652)
	b = m.M
	a = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bx = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 524303, bx, bx)
	b = m.M
	a = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	f = d
	goto b
au:
	d1 = m.G0
	w = d1 - 16
	m.G0 = w
	m.StepsLeft = a - 1
	x = Fn6587(m, 13447912)
	b = m.M
	a = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = x
	if x == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(b, uint32(x)+28)) = v
	*(*int32)(unsafe.Add(b, uint32(x))) = 3
	*(*int32)(unsafe.Add(b, uint32(d))) = 1
	m.StepsLeft = a - 1
	y = Fn6587(m, 13447740)
	b = m.M
	a = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if y == 0 {
		goto aX
	}
	d4 = *(*int32)(unsafe.Add(b, uint32(x)+16))
	m.StepsLeft = a - 1
	d5 = Fn6261(m, d4, y)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 == 0 {
		goto aY
	}
	ap = *(*int32)(unsafe.Add(b, uint32(y)))
	if C&65536 != 0 {
		goto aZ
	}
	bv = 0
	*(*int32)(unsafe.Add(b, uint32(ap))) = bv
	m.StepsLeft = a - 1
	ee = Fn11958(m, ap+4, h)
	b = m.M
	a = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if ee == 0 {
		p = bv
		goto c
	}
a0:
	D = 0
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = D
	V = *(*int32)(unsafe.Add(b, uint32(x)+28))
	if V == D {
		goto a1
	}
	eg = *(*int32)(unsafe.Add(b, uint32(V)))
	aq = eg
a2:
	if V == 0 {
		goto a3
	}
	eh = *(*int32)(unsafe.Add(b, uint32(V)+4))
	ar = eh
a4:
	m.StepsLeft = a - 1
	E = Fn8406(m, aq, n, ar)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if E == 0 {
		K = D
		goto h
	}
	m.StepsLeft = a - 1
	ej = Fn6888(m, E)
	b = m.M
	a = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej <= 0 {
		goto a5
	}
	m.StepsLeft = a - 1
	el = Fn6892(m, E, w+12)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el <= 0 {
		goto a6
	}
	m.StepsLeft = a - 1
	Fn8405(m, E)
	b = m.M
	a = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(b, uint32(w)+12))
	m.StepsLeft = a - 1
	W = Fn8406(m, aq, eo, ar)
	b = m.M
	a = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if W == 0 {
		K = D
		goto h
	}
	m.StepsLeft = a - 1
	eq = Fn8270(m, W)
	b = m.M
	a = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if 0 < eq {
		goto a7
	}
	K = W
h:
	m.StepsLeft = a - 1
	Fn8405(m, K)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(b, uint32(w)+12))
	m.StepsLeft = a - 1
	Fn8226(m, et)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	p = D
c:
	m.G0 = w + 16
	if p == 0 {
		f = d
		goto b
	}
	goto p
at:
	m.StepsLeft = a - 1
	o = Fn6587(m, 13447448)
	b = m.M
	a = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = o
	if o == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(o)+28)) = v
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
	bn = C & 65536
	*(*int32)(unsafe.Add(b, uint32(o))) = int32(uint32(bn) >> 15)
	an = *(*int32)(unsafe.Add(b, uint32(o)+4))
	bo = int32(uint32(bn) >> 16)
	switch bo {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8534036)
	b = m.M
	a = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bp = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 150, bp, bp)
	b = m.M
	a = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	U = 0
q:
	if U == 0 {
		f = d
		goto b
	}
	bq = *(*int32)(unsafe.Add(b, uint32(h)+112))
	*(*int32)(unsafe.Add(b, uint32(h)+112)) = bq + 1
	if base.B2i32(0 < bq) == 0 {
		f = d
		goto b
	}
	br = *(*int32)(unsafe.Add(b, uint32(n)+28))
	*(*int32)(unsafe.Add(b, uint32(n)+28)) = br + 1
	if base.B2i32(0 < br) == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(b, uint32(o)+16)) = h
	*(*int32)(unsafe.Add(b, uint32(o)+20)) = n
	if C&262144 != 0 {
		goto bb
	}
	m.StepsLeft = a - 1
	dZ = Fn11925(m, d, 0)
	b = m.M
	a = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ != 0 {
		goto p
	}
	f = d
	goto b
G:
	*(*int32)(unsafe.Add(b, uint32(an))) = bo
	U = 1
	goto q
a9:
	m.StepsLeft = a - 1
	dN = Fn11959(m, an+4, h)
	b = m.M
	a = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != 0 {
		goto G
	}
	U = 0
	goto q
a8:
	m.StepsLeft = a - 1
	dL = Fn11958(m, an+4, h)
	b = m.M
	a = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL != 0 {
		goto G
	}
	U = 0
	goto q
ba:
	m.StepsLeft = a - 1
	Fn7802(m, h)
	b = m.M
	a = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	f = d
	goto b
bb:
	if v == 0 {
		goto bc
	}
	dT = *(*int32)(unsafe.Add(b, uint32(v)))
	bs = dT
bd:
	dU = *(*int32)(unsafe.Add(b, uint32(o)+20))
	if v == 0 {
		goto be
	}
	dV = *(*int32)(unsafe.Add(b, uint32(v)+4))
	bt = dV
bf:
	m.StepsLeft = a - 1
	ao = Fn8406(m, bs, dU, bt)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(o)+24)) = ao
	if ao == 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	dX = Fn7945(m, ao)
	b = m.M
	a = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if 0 < dX {
		goto p
	}
	f = d
	goto b
bc:
	bs = 0
	goto bd
be:
	bt = 0
	goto bf
aW:
	p = 0
	goto c
aX:
	p = 0
	goto c
aY:
	m.StepsLeft = a - 1
	Fn6639(m, y, 13447740)
	b = m.M
	a = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	p = 0
	goto c
aZ:
	*(*int32)(unsafe.Add(b, uint32(ap))) = 1
	m.StepsLeft = a - 1
	d8 = Fn6587(m, 13447640)
	b = m.M
	a = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(b, uint32(y)))
	*(*int32)(unsafe.Add(b, uint32(ea)+4)) = d8
	eb = *(*int32)(unsafe.Add(b, uint32(y)))
	bu = *(*int32)(unsafe.Add(b, uint32(eb)+4))
	if bu == 0 {
		goto bg
	}
	m.StepsLeft = a - 1
	ec = Fn11959(m, bu, h)
	b = m.M
	a = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec != 0 {
		goto a0
	}
	p = 0
	goto c
bg:
	p = 0
	goto c
a7:
	*(*int32)(unsafe.Add(b, uint32(x)+20)) = W
	ev = *(*int32)(unsafe.Add(b, uint32(w)+12))
	m.StepsLeft = a - 1
	Fn8226(m, ev)
	b = m.M
	a = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(b, uint32(n)+28))
	*(*int32)(unsafe.Add(b, uint32(n)+28)) = bw + 1
	if base.B2i32(0 < bw) == 0 {
		p = D
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(y)+8)) = n
	p = 1
	goto c
a1:
	aq = 0
	goto a2
a3:
	ar = 0
	goto a4
a5:
	K = E
	goto h
a6:
	K = E
	goto h
aw:
	bA = J + 1
	if e == 0 {
		goto bh
	}
	eG = *(*int32)(unsafe.Add(b, uint32(e)))
	bB = eG
bi:
	if bA < bB {
		J = bA
		goto am
	}
	goto z
bh:
	bB = -1
	goto bi
aS:
	m.StepsLeft = a - 1
	Fn11946(m, l)
	b = m.M
	a = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto aT
aU:
	m.StepsLeft = a - 1
	eI = Fn11924(m, l, s, C)
	b = m.M
	a = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI == 0 {
		as = be
		goto y
	}
	goto aV
i:
	m.StepsLeft = a - 1
	Fn11940(m, q)
	b = m.M
	a = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	u = e
	A = g
	B = t
	goto d
e:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto i
m:
	bK = eO & 20480
	bL = 0
	m.StepsLeft = a - 1
	e3 = Fn6329(m, s, 1, bL, bL)
	b = m.M
	a = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(b, uint32(c)+40))
	switch e5 {
	case 0:
		goto bj
	case 1:
		goto bk
	case 2:
		goto bl
	default:
	}
	bN = 0
	m.StepsLeft = a - 1
	Fn18325(m, bN, 2, 8630502, bN)
	b = m.M
	a = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto i
az:
	X = bD
	bE = z + 16
	goto aA
aB:
	if bF == 0 {
		goto aF
	}
	m.StepsLeft = a - 1
	bG = Fn4704(m, z)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if bG != 0 {
		r = bG
		goto B
	}
	goto i
aC:
	av = 16
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = r + av
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = X + av
	m.StepsLeft = a - 1
	eX = Fn6342(m, g, 8964517, c+av)
	b = m.M
	a = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	bH = eX
	goto aD
aE:
	m.StepsLeft = a - 1
	Fn18598(m, r)
	b = m.M
	a = m.StepsLeft
	goto n
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto i
bl:
	if bK == 16384 {
		goto bm
	}
bn:
	bM = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if bM&4096 != 0 {
		goto bo
	}
	m.StepsLeft = a - 1
	fj = Fn11857(m, g, q)
	b = m.M
	a = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if fj == 0 {
		goto e
	}
	goto j
bj:
	if bK == 16384 {
		goto bp
	}
bq:
	m.StepsLeft = a - 1
	fc = Fn11856(m, g, q)
	b = m.M
	a = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if fc != 1 {
		goto e
	}
	goto j
bk:
	e6 = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	e7 = Fn11859(m, g, q, s, e6)
	b = m.M
	a = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 == 0 {
		goto e
	}
	goto j
bp:
	e9 = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	fa = Fn11924(m, q, s, e9)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa != 1 {
		goto e
	}
	goto bq
bm:
	fe = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	ff = Fn11924(m, q, s, fe)
	b = m.M
	a = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff != 1 {
		goto e
	}
	goto bn
bo:
	m.StepsLeft = a - 1
	fh = Fn11858(m, g, q, s, bM)
	b = m.M
	a = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fh == 0 {
		goto e
	}
	goto j
aG:
	m.StepsLeft = a - 1
	Fn6264(m, u, 3584)
	b = m.M
	a = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto C
	goto C
}
func Fn12104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[28]))))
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
	cn = Fn12104(m, ae, l1, l2, l3, l4, l5, l6)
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
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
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
	ch = Fn12104(m, ac+3, l1, l2, l3, l4, l5, l6)
	a = m.M
	e = m.StepsLeft
	if ch == 0 {
		d = c
		goto a
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[28]))))
	n = p + ci
	goto h
P:
	n = ae
	aa = 1
	goto h
s:
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = e - 1
	y = Fn12103(m, p, l1, l2, cz, i)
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
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[28]))))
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
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(h*21+j)+uint32(_consts[30]))))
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
	J = int32(*(*uint8)(unsafe.Add(a, uint32(cM+cN*14)+uint32(_consts[31]))))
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
	aA = J<<2 + 11016322
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aA-60))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(az+c7*30)+uint32(_consts[32]))))
	if c8 == bg {
		aB = bg
		goto B
	}
	bh = 0
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aA-59))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9*30+az)+uint32(_consts[32]))))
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
	ax = J<<2 + 11016322
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax-48))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+c2*30)+uint32(_consts[32]))))
	if c3 == be {
		ay = be
		goto C
	}
	bf = 0
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax-47))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4*30+aw)+uint32(_consts[32]))))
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
	au = J<<2 + 11016322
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
	ar = J<<2 + 11016322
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
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cT+cU*30)+uint32(_consts[32]))))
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
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+cR*30)+uint32(_consts[32]))))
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
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[33]))))
	eA = *(*int32)(unsafe.Add(a, uint32(ez<<2)+uint32(_consts[34])))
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
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<(uint(aI)%32))+uint32(_consts[35]))))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<8+10938032+(b-bp<<7)<<(uint(aI)%32)))))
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
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[36]))))
	aJ = dG<<2 + 10900608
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
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[33]))))
	dF = *(*int32)(unsafe.Add(a, uint32(dE<<2)+uint32(_consts[34])))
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
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[33]))))
	dD = *(*int32)(unsafe.Add(a, uint32(dC<<2)+uint32(_consts[34])))
	l = base.B2i32(r == 15) ^ base.B2i32(dD&-3 != 1)
	goto e
aV:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[37]))))
	if C == dz {
		l = w
		goto e
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(v)+uint32(_consts[38]))))
	dB = *(*int32)(unsafe.Add(a, uint32(dA&1023<<2+10901344+int32(uint32(C)>>3)&536870908)))
	l = (int32(uint32(dB)>>(uint(C)%32)) ^ base.B2i32(r == 15) ^ -1) & 1
	goto e
aU:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[37]))))
	l = base.B2i32(r == 15) ^ base.B2i32(C != dy)
	goto e
aT:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[33]))))
	l = base.B2i32(r == 15) ^ base.B2i32(C != dx)
	goto e
aS:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[33]))))
	dw = *(*int32)(unsafe.Add(a, uint32(dv<<2)+uint32(_consts[34])))
	l = base.B2i32(r == 15) ^ base.B2i32(C != dw)
	goto e
aR:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[33]))))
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
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<(uint(by)%32))+uint32(_consts[35]))))
	ed = int32(*(*uint16)(unsafe.Add(a, uint32((b-bx<<7)<<1+10938032+ec<<8))))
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
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[33]))))
	ey = *(*int32)(unsafe.Add(a, uint32(ex<<2)+uint32(_consts[34])))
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
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[33]))))
	b1 = *(*int32)(unsafe.Add(a, uint32(ev<<2)+uint32(_consts[34])))
	if base.B2i32(b1 != 4)&(base.B2i32(127 < uint32(b))|base.B2i32(b1 != 5))^k == 0 {
		goto d
	}
	goto c
bl:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[33]))))
	if 253 < uint32((aQ-29)&255) {
		aR = 0
		goto I
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[34])))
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
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[33]))))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ<<2)+uint32(_consts[34])))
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
	es = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[39]))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	et = *(*int32)(unsafe.Add(a, uint32(es&4095<<2+10902112+int32(uint32(bY)>>3)&28)))
	if (k^int32(uint32(et)>>(uint(bY)%32)))&1 != 0 {
		goto d
	}
	goto c
bi:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[38]))))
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
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[33]))))
	bX = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[34])))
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
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[33]))))
	bW = *(*int32)(unsafe.Add(a, uint32(ep<<2)+uint32(_consts[34])))
	if bW == 1 {
		goto g
	}
	if k^base.B2i32(bW != 3) == 0 {
		goto d
	}
	goto c
bd:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[37]))))
	if aO == em {
		goto g
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[38]))))
	eo = *(*int32)(unsafe.Add(a, uint32(en&1023<<2+10901344+int32(uint32(aO)>>3)&28)))
	if (k^int32(uint32(eo)>>(uint(aO)%32)))&1 != 0 {
		goto d
	}
	goto c
bc:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[37]))))
	if k^base.B2i32(ek != el) == 0 {
		goto d
	}
	goto c
bb:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[33]))))
	if k^base.B2i32(ei != ej) == 0 {
		goto d
	}
	goto c
ba:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[33]))))
	eg = *(*int32)(unsafe.Add(a, uint32(ef<<2)+uint32(_consts[34])))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if k^base.B2i32(eg != eh) == 0 {
		goto d
	}
	goto c
a9:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[33]))))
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
func Fn12148(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cW, e, an, aR, cX, cY, cZ, c0, d, c1, aS, c2, c3, ao, ap, c4 int32
	var aT, aq, aU, Y, Z, c5, aV, c6, c7, aW, ar, aX, as, at, c8, c9 int32
	var aY, da, db, dc, aa, au, z, T, aZ, a0, C, dd, de, a1, df, av int32
	var dg, a2, dh, di, a3, dj, aw, dk, ax, dl, dm, dn, do, a4, a5, a6 int32
	var dp, ab, ay, dq, a7, a8, a9, ba, az, bb, aA, ac, ad, ae, bc, dr int32
	var bd, be, aB, aC, aD, bf, D, U, bg, aE, bh, bi, bj, bk, aF, E int32
	var bl, bm, bn, bo, K, af, ag, ds, dt, bp, du, bq, dv, br, L, dw int32
	var ah, j, k, A, dx, o, p, bs, dy, dz, ai, dA, dB, bt, dC, bu int32
	var dD, N, dE, dF, aG, dG, dH, dI, dJ, dK, O, aj, P, q, r, bv int32
	var bw, aH, bx, by, bz, l, B, bA, aI, bB, dL, dM, bC, V, bD, dN int32
	var dO, bE, bF, dP, dQ, aJ, s, bG, bH, aK, aL, aM, bI, bJ, bK, bL int32
	var dR, dS, bM, dT, dU, aN, bN, bO, dV, dW, bP, bQ, bR, dX, dY, bS int32
	var ak, dZ, bT, bU, d0, d1, bV, d2, d3, bW, bX, bY, d4, d5, d6, bZ int32
	var d7, d8, d9, b0, ea, eb, ec, aO, ed, ee, ef, eg, c, eh, b1, f int32
	var ei, t, ej, ek, el, em, en, b2, eo, b3, ep, b4, eq, b5, er, b6 int32
	var b7, es, et, eu, ev, ew, ex, b8, Q, ey, b9, g, ez, u, eA, eB int32
	var eC, eD, eE, ca, eF, cb, eG, cc, eH, cd, eI, ce, cf, eJ, eK, eL int32
	var eM, eN, eO, cg, R, eP, eQ, eR, eS, ch, eT, aP, eU, eV, eW, eX int32
	var ci, eY, F, aQ, al, eZ, cj, ck, cl, cm, am, cn, co, e0, cp, e1 int32
	var S, cq, cr, e2, cs, e3, ct, e4, e5, e6, e7, e8, cu, h, e9, v int32
	var fa, fb, fc, fd, fe, cv, ff, cw, fg, cx, fh, cy, fi, cz, cA, fj int32
	var fk, fl, fm, fn, fo, cB, G, i, fp, w, fq, fr, fs, ft, fu, cC int32
	var fv, cD, fw, cE, fx, cF, fy, cG, cH, fz, fA, fB, fC, fD, fE, cI int32
	var H, cJ, fF, fG, cK, fH, fI, fJ, cL, fK, fL, W, x, fM, cM, cN int32
	var cO, cP, fN, fO, fP, fQ, fR, fS, I, fT, X, cQ, fU, cR, fV, cS int32
	var cT, fW, fX, fY, fZ, f0, f1, J, f2, y, f3, f4, cU, cV, f5, n int32
	var f6, f7, f8, f9, ga, gb int64
	_, _, _, _, _, _ = c1, c2, dC, d5, ed, eZ
	cW = m.G0
	e = cW - 224
	m.G0 = e
	an = *(*int32)(unsafe.Add(a, _consts[40]))
	if an != 0 {
		goto M
	}
	d = l0
N:
	c1 = 13702272
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aS == 0 {
		goto O
	}
	ao = aS
P:
	ap = *(*int32)(unsafe.Add(a, _consts[41]))
	c4 = *(*int32)(unsafe.Add(a, _consts[42]))
	aT = *(*int32)(unsafe.Add(a, uint32(ap+(c4|ao)<<2)))
	if aT == -1 {
		goto C
	}
	aq = aT + ap
	aU = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if aU == d {
		as = aq
		goto D
	}
	Y = aq
	Z = aU
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if base.B2i32(Z == 0)|base.B2i32(c5 != ao) != 0 {
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aV != c6 {
		goto E
	}
	m.StepsLeft = b - 1
	c7 = Fn18572(m, Z+16, d+16, aV)
	a = m.M
	b = m.StepsLeft
	if c7 == 0 {
		as = Y
		goto D
	}
E:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if aW == -1 {
		goto C
	}
	ar = aW + ap
	aX = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if aX != d {
		Y = ar
		Z = aX
		goto Q
	}
	as = ar
D:
	at = as
R:
	if at != 0 {
		goto S
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = l0 + aa
	z = int32(*(*int8)(unsafe.Add(a, uint32(au+16))))
	T = z & 255
	aZ = T - 9
	a0 = 0
	if base.B2i32(23 < uint32(aZ))|base.B2i32(int32(1)<<(uint(aZ)%32)&8388639 == a0) == a0 {
		goto U
	}
	C = dc + (l0 + 16)
	if uint32(C) <= uint32(au+16) {
		goto V
	}
	if T != 0 {
		goto W
	}
	a2 = 1
X:
	if a2 != 0 {
		goto Y
	}
	ax = au + 17
	dl = 8836014
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if dm == z&255 {
		goto Z
	}
	dn = 8836015
	do = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if do == z&255 {
		ac = dn
		ad = 14
		goto p
	}
	a4 = 13
	a5 = 8836016
	a6 = z & 255
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if base.B2i32(a6 == dp)|0 == 0 {
		goto aa
	}
	bb = a5
	aA = a4
ab:
	if aA == 0 {
		goto ac
	}
	ac = bb
	ad = aA
p:
	ae = ac
	bc = ad
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if z&255 == dr {
		goto ae
	}
	bd = 1
	be = bc - bd
	if be != 0 {
		ae = ae + bd
		bc = be
		goto ad
	}
ac:
	aB = 0
af:
	if aB == 0 {
		aF = z
		goto F
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+5)))
	aD = base.I32_extend8_s(aC)
	bf = z & 255
	if bf == aC {
		aF = aD
		goto F
	}
	D = ax
	U = 1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = 8712637
	if uint32(C) <= uint32(D) {
		K = D
		af = aD
		ag = bg
		goto n
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aE != 92 {
		goto G
	}
	bh = D + 1
	if uint32(C) <= uint32(bh) {
		goto G
	}
	bj = bh
	bk = U
ah:
	D = bj + 1
	U = bk
	goto ag
M:
	aR = 16
	cX = *(*int32)(unsafe.Add(a, uint32(an)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cZ = Fn4533(m, an+aR, cX, l0+aR, cY)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 == 0 {
		d = cZ
		goto N
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.G0 = e + 224
	m.StepsLeft = b
	return n
O:
	m.StepsLeft = b - 1
	c2 = Fn4520(m, d)
	a = m.M
	b = m.StepsLeft
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = c3
	goto P
C:
	at = 0
	goto R
S:
	if l0 == d {
		goto q
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if c8&64 != 0 {
		goto q
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = c9 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
q:
	db = *(*int32)(unsafe.Add(a, uint32(at)))
	n = db
	goto f
U:
	aa = aa + 1
	goto T
V:
	if l0 == d {
		goto r
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dd&64 != 0 {
		goto r
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = de - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
r:
	av = 0
	m.StepsLeft = b - 1
	Fn18325(m, av, 2, 8572930, av)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 1
	n = av
	goto f
W:
	a2 = base.B2i32(uint32(T-48) < 10) | base.B2i32(uint32(T|32-97) < 26) | base.B2i32(T == 92)
	goto X
Y:
	if l0 == d {
		goto s
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dh&64 != 0 {
		goto s
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = di - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
s:
	aw = 0
	m.StepsLeft = b - 1
	Fn18325(m, aw, 2, 8644950, aw)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 1
	n = aw
	goto f
n:
	if uint32(C) <= uint32(K) {
		goto ai
	}
	br = K - l0 - aa - 17
	m.StepsLeft = b - 1
	L = Fn5024(m, ax, br)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	ah = K + 1
	j = 0
	k = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(C) <= uint32(ah) {
		goto ak
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	switch A - 105 {
	case 0:
		goto al
	case 1, 2, 3, 6, 7, 8, 11, 13, 14:
		goto o
	case 4:
		goto am
	case 5:
		goto an
	case 9:
		goto ao
	case 10:
		goto ap
	case 12:
		goto aq
	case 15:
		goto ar
	default:
	}
	switch A - 83 {
	case 0, 5:
		o = j
		p = k
		goto g
	case 1, 3, 4:
		goto o
	case 2:
		goto as
	default:
	}
	switch A - 10 {
	case 0, 3:
		o = j
		p = k
		goto g
	case 1, 2:
		goto o
	default:
	}
	switch A - 65 {
	case 0:
		goto at
	case 1, 2:
		goto o
	case 3:
		goto au
	default:
	}
	if A == 32 {
		o = j
		p = k
		goto g
	}
	if A == 74 {
		goto av
	}
	if A == 0 {
		goto aw
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = base.I32_extend8_s(A)
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8928524, e)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
ax:
	*(*int32)(unsafe.Add(a, _consts[46])) = 1
	m.StepsLeft = b - 1
	Fn4966(m, L)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ai = 0
	if l0 == d {
		n = ai
		goto f
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dA&64 != 0 {
		n = ai
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = dB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt == 0 {
		cV = ai
		goto H
	}
	n = ai
	goto f
F:
	E = ax
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = 8712677
	if uint32(C) <= uint32(E) {
		K = E
		af = aF
		ag = bl
		goto n
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bm == 92 {
		goto az
	}
aA:
	if bm == z&255 {
		K = E
		af = aF
		ag = bl
		goto n
	}
	bo = E
aB:
	E = bo + 1
	goto ay
Z:
	ac = dl
	ad = 15
	goto p
aa:
	ab = a5
	ay = a4
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ab)))
	a7 = dq ^ a6*16843009
	a8 = -2139062144
	if (16843008-a7|a7)&a8 != a8 {
		ac = ab
		ad = ay
		goto p
	}
	a9 = 4
	ba = ab + a9
	az = ay - a9
	if 3 < uint32(az) {
		ab = ba
		ay = az
		goto aC
	}
	bb = ba
	aA = az
	goto ab
ae:
	aB = ae
	goto af
G:
	if aC == aE {
		goto aD
	}
	bi = U
aE:
	bj = D
	bk = bi + base.B2i32(aE == bf)
	goto ah
aD:
	if U < 2 {
		K = D
		af = aD
		ag = bg
		goto n
	}
	bi = U - 1
	goto aE
az:
	bn = E + 1
	if uint32(bn) < uint32(C) {
		bo = bn
		goto aB
	}
	goto aA
ai:
	if l0 == d {
		goto t
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ds&64 != 0 {
		goto t
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = dt - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = af
	bq = 0
	m.StepsLeft = b - 1
	Fn18325(m, bq, 2, ag, e+48)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 1
	n = bq
	goto f
H:
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	n = cV
	goto f
ak:
	dC = base.B2i32(l0 == d)
	if l0 == d {
		aO = 0
		goto I
	}
	bu = *(*int32)(unsafe.Add(a, _consts[40]))
	dD = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	m.StepsLeft = b - 1
	N = Fn4582(m, 13702368, bu+16, dD)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if dF == 1 {
		goto aF
	}
	ec = *(*int32)(unsafe.Add(a, uint32(N)))
	aO = ec
I:
	ed = 13702416
	ee = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(ee)+20)) = aO
	ef = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(ef)+40)) = k
	eg = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	c = Fn12116(m, L, br, j, e+56, e+60, eg)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	b1 = 0
	if base.B2i32(c == b1)|j&1048576 == b1 {
		goto aG
	}
	if c != 0 {
		goto h
	}
	if l0 == d {
		goto u
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if eW&64 != 0 {
		goto u
	}
	eX = *(*int32)(unsafe.Add(a, uint32(d)))
	ci = eX - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
u:
	F = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if F != 183 {
		goto aH
	}
	cs = 8534855
aI:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cs
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = e3
	ct = 0
	m.StepsLeft = b - 1
	Fn18325(m, ct, 2, 8416183, e+32)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 1
	m.StepsLeft = b - 1
	Fn4966(m, L)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	n = ct
	goto f
aw:
	bs = 0
	m.StepsLeft = b - 1
	Fn18325(m, bs, 2, 8534822, bs)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto ax
g:
	ah = ah + 1
	j = o
	k = p
	goto aj
av:
	o = j | 64
	p = k
	goto g
aq:
	o = j | 1703936
	p = k
	goto g
as:
	o = j | 262144
	p = k
	goto g
ao:
	o = j
	p = k | 128
	goto g
au:
	o = j | 16
	p = k
	goto g
at:
	o = j | -2147483648
	p = k
	goto g
ar:
	o = j | 128
	p = k
	goto g
ap:
	o = j | 32
	p = k
	goto g
an:
	o = j | 8192
	p = k
	goto g
am:
	o = j | 1024
	p = k
	goto g
al:
	o = j | 8
	p = k
	goto g
aF:
	aG = *(*int32)(unsafe.Add(a, _consts[48]))
	if aG != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	dK = Fn18597(m, 1088)
	a = m.M
	b = m.StepsLeft
	O = dK
aK:
	if O == 0 {
		goto J
	}
	aj = O
	P = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 256 {
		goto aM
	}
	if uint32(P-65) < 26 {
		goto aN
	}
	bW = P
aO:
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bW)
	bX = 1
	aj = aj + bX
	P = P + bX
	goto aL
J:
	if O == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	aO = O
	goto I
aJ:
	dG = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.StepsLeft = b - 1
	dI = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, 1088, dG)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	O = dI
	goto aK
aM:
	q = 0
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = aj + q
	if q == 256 {
		goto aR
	}
	if uint32(q-97) <= 25 {
		goto aS
	}
	if uint32(q-65) < 26 {
		goto aT
	}
	bw = q
aU:
	aH = bw
aV:
	if aH < 256 {
		goto aW
	}
	bx = q
aX:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bx)
	q = q + 1
	goto aQ
aR:
	by = 0
	base.MemoryFill(m, r, by, int32(320))
	bz = r + 171
	l = by
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 256 {
		goto aZ
	}
	aJ = 320
	s = 0
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == 576 {
		goto J
	}
	bG = 32
	bH = base.B2i32(s == bG) | base.B2i32(uint32(s-9) < 5)
	if uint32(s|bG-97) < 26 {
		goto a1
	}
	aK = bH
a2:
	if uint32(s-97) < 26 {
		goto a3
	}
	aL = aK
a4:
	if uint32(s-48) < 10 {
		goto a5
	}
	aM = aL
a6:
	bI = aM + 16
	if base.B2i32(uint32(s-48) < 10)|base.B2i32(uint32(s|32-97) < 26) != 0 {
		goto a7
	}
	bJ = aM
a8:
	if s == 95 {
		goto a9
	}
	bK = bJ
ba:
	*(*uint8)(unsafe.Add(a, uint32(s+r+320))) = uint8(bK)
	bL = 1
	aJ = aJ + bL
	s = s + bL
	goto a0
aS:
	if uint32(q-97) < 26 {
		goto bb
	}
	bv = q
bc:
	aH = bv
	goto aV
bb:
	bv = q & 95
	goto bc
aT:
	bw = q | 32
	goto aU
aW:
	bx = aH
	goto aX
v:
	if base.B2i32(uint32(V-48) < 10)|base.B2i32(uint32(V|32-97) < 6) != 0 {
		goto bd
	}
be:
	aN = V - 33
	if uint32(aN) <= 93 {
		goto bf
	}
	if 94 < uint32(l-32) {
		goto bg
	}
	bP = 1
	bQ = 4
bh:
	bR = bQ + r + 224
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	dY = dX | bP
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(dY)
bg:
	bS = 33
	ak = aN + bS
	if uint32(ak-bS) <= 93 {
		goto bi
	}
	bT = 1
bj:
	if bT == 0 {
		goto bk
	}
bl:
	if base.B2i32(ak == 127)|base.B2i32(uint32(ak) < 32) != 0 {
		goto bm
	}
bn:
	l = aN + 34
	goto aY
bo:
	if l != 95 {
		goto v
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	dS = dR | 128
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(dS)
	goto v
aZ:
	B = int32(uint32(l) >> 3)
	bA = l - 48
	if uint32(bA) < 10 {
		aI = 64
		goto K
	}
	if uint32(l-65) < 26 {
		aI = 96
		goto K
	}
	if 25 < uint32(l-97) {
		goto bp
	}
	aI = 128
K:
	bB = r + (aI + B)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	dM = int32(int64(dL) | int64(int32(1)<<(uint(l&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(dM)
bp:
	bC = 48
	V = bA + bC
	if base.B2i32(uint32(V-bC) < 10)|base.B2i32(uint32(V|32-97) < 26) != 0 {
		goto bq
	}
br:
	bE = l - 9
	if base.B2i32(23 < uint32(bE))|base.B2i32(int32(1)<<(uint(bE)%32)&8388639 == 0) != 0 {
		goto bo
	}
	bF = B + r
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	dQ = int32(int64(dP) | int64(int32(1)<<(uint(l&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(dQ)
	goto v
bq:
	bD = B + r + 160
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	dO = int32(int64(dN) | int64(int32(1)<<(uint(l&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(dO)
	goto br
a1:
	aK = bH | 2
	goto a2
a3:
	aL = aK | 4
	goto a4
a5:
	aM = aL | 8
	goto a6
a7:
	bJ = bI
	goto a8
a9:
	bK = bI
	goto ba
bd:
	bM = B + r + 32
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	dU = int32(int64(dT) | int64(int32(1)<<(uint(l&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dU)
	goto be
bf:
	bN = B + r + 192
	bO = int32(1) << (uint(l&7) % 32)
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	dW = int32(int64(bO) | int64(dV))
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(dW)
	bP = bO
	bQ = B
	goto bh
bi:
	m.StepsLeft = b - 1
	dZ = Fn18469(m, ak)
	a = m.M
	b = m.StepsLeft
	bT = dZ
	goto bj
bk:
	bU = B + r + 256
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	d1 = int32(int64(d0) | int64(int32(1)<<(uint(l&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(d1)
	goto bl
bm:
	bV = B + r + 288
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	d3 = int32(int64(d2) | int64(int32(1)<<(uint(l&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(d3)
	goto bn
aN:
	bW = P | 32
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	bY = *(*int32)(unsafe.Add(a, _consts[40]))
	d4 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	m.StepsLeft = b - 1
	d5 = Fn4596(m, 13702368, bY+16, d4)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bZ = 0
	m.StepsLeft = b - 1
	Fn18325(m, bZ, 2, 8496947, bZ)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 1
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if d8&64 != 0 {
		goto L
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)))
	b0 = d9 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
L:
	m.StepsLeft = b - 1
	Fn4966(m, L)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	n = 0
	goto f
h:
	m.StepsLeft = b - 1
	Fn4966(m, L)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[49]))
	if e7 == 4096 {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = 0
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = cu
	h = e + 80
	if 0|h == cu {
		goto bu
	}
	if c == 0 {
		goto bv
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if e9 != 1346589253 {
		goto bw
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if v&1 == 0 {
		goto bx
	}
	switch int32(4) {
	case 0:
		goto by
	case 1:
		goto bz
	case 2:
		goto bA
	case 3:
		goto bB
	case 4:
		goto bC
	case 5:
		goto bD
	case 6:
		goto bE
	case 7:
		goto bF
	case 8:
		goto bG
	case 9:
		goto bH
	case 10:
		goto bI
	case 11:
		goto bJ
	case 12:
		goto bK
	case 13:
		goto bL
	case 14:
		goto bM
	case 15:
		goto bN
	case 16:
		goto bO
	case 17:
		goto bP
	case 18:
		goto bQ
	case 19:
		goto bR
	case 20:
		goto bS
	case 21:
		goto bT
	case 22:
		goto bU
	case 23:
		goto bV
	case 24:
		goto bW
	case 25:
		goto bX
	case 26:
		goto bY
	default:
		cB = -34
	}
bZ:
	G = cB
i:
	if 0 <= G {
		goto b0
	}
	cJ = G
b1:
	if l0 == d {
		goto w
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if fF&64 != 0 {
		goto w
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)))
	cK = fG - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cK
	if cK != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
w:
	fI = *(*int32)(unsafe.Add(a, uint32(e)+64))
	m.StepsLeft = b - 1
	Fn12112(m, fI)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cJ
	cL = 0
	m.StepsLeft = b - 1
	Fn18325(m, cL, 2, 8758173, e+16)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 1
	n = cL
	goto f
aG:
	f = e + 200
	if 0|f == 0 {
		goto b2
	}
	if c == 0 {
		goto b3
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ei != 1346589253 {
		goto b4
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if t&1 == 0 {
		goto b5
	}
	switch int32(23) {
	case 0:
		goto b6
	case 1:
		goto b7
	case 2:
		goto b8
	case 3:
		goto b9
	case 4:
		goto ca
	case 5:
		goto cb
	case 6:
		goto cc
	case 7:
		goto cd
	case 8:
		goto ce
	case 9:
		goto cf
	case 10:
		goto cg
	case 11:
		goto ch
	case 12:
		goto ci
	case 13:
		goto cj
	case 14:
		goto ck
	case 15:
		goto cl
	case 16:
		goto cm
	case 17:
		goto cn
	case 18:
		goto co
	case 19:
		goto cp
	case 20:
		goto cq
	case 21:
		goto cr
	case 22:
		goto cs
	case 23:
		goto ct
	case 24:
		goto cu
	case 25:
		goto cv
	case 26:
		goto cw
	default:
		b8 = -34
	}
cx:
	Q = b8
j:
	if Q < 0 {
		goto h
	}
	ey = *(*int32)(unsafe.Add(a, uint32(e)+200))
	if ey == 0 {
		goto h
	}
	b9 = 0
	g = e + 204
	if 0|g == b9 {
		goto cy
	}
	if c == 0 {
		goto cz
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ez != 1346589253 {
		goto cA
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if u&1 == 0 {
		goto cB
	}
	switch b9 {
	case 0:
		goto cC
	case 1:
		goto cD
	case 2:
		goto cE
	case 3:
		goto cF
	case 4:
		goto cG
	case 5:
		goto cH
	case 6:
		goto cI
	case 7:
		goto cJ
	case 8:
		goto cK
	case 9:
		goto cL
	case 10:
		goto cM
	case 11:
		goto cN
	case 12:
		goto cO
	case 13:
		goto cP
	case 14:
		goto cQ
	case 15:
		goto cR
	case 16:
		goto cS
	case 17:
		goto cT
	case 18:
		goto cU
	case 19:
		goto cV
	case 20:
		goto cW
	case 21:
		goto cX
	case 22:
		goto cY
	case 23:
		goto cZ
	case 24:
		goto c0
	case 25:
		goto c1
	case 26:
		goto c2
	default:
		cg = -34
	}
c3:
	R = cg
k:
	if R < 0 {
		goto h
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+206)))
	if eP&8 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn12112(m, c)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if l0 == d {
		goto x
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if eR&64 != 0 {
		goto x
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	ch = eS - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
x:
	aP = 0
	m.StepsLeft = b - 1
	Fn18325(m, aP, 2, 8689273, aP)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 1
	m.StepsLeft = b - 1
	Fn4966(m, L)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	n = aP
	goto f
b2:
	Q = 4
	goto j
b3:
	Q = -51
	goto j
b4:
	Q = -31
	goto j
b5:
	Q = -32
	goto j
y:
	Q = -55
	goto j
b:
	b8 = 0
	goto cx
cs:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(f))) = ex
	goto b
cq:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(c)+98)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ew
	goto b
cp:
	*(*int32)(unsafe.Add(a, uint32(f))) = c + 112
	goto b
cn:
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(c)+110)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ev
	goto b
co:
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+108)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eu
	goto b
cm:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(c)+102)))
	*(*int32)(unsafe.Add(a, uint32(f))) = et
	goto b
cl:
	es = int32(*(*uint16)(unsafe.Add(a, uint32(c)+100)))
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	goto b
ck:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 == -1 {
		goto y
	}
	goto b
cj:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(t)>>13) & 1
	goto b
ch:
	if t&128 != 0 {
		goto c4
	}
	b6 = 0
c5:
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	goto b
ci:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(t)>>7) & 1
	goto b
cg:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto b
cf:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(t)>>10) & 1
	goto b
cv:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 == -1 {
		goto y
	}
	goto b
ce:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(t)>>11) & 1
	goto b
ct:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(t)>>22) & 1
	goto b
cu:
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eq<<3 + 88
	goto b
cd:
	*(*int32)(unsafe.Add(a, uint32(f))) = (c + 20) & (t << 25 >> 31)
	goto b
cb:
	if t&16 != 0 {
		goto c6
	}
	b4 = 0
c7:
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	goto b
cc:
	if t&16 != 0 {
		goto c8
	}
	b3 = int32(uint32(t)>>8) & 2
c9:
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	goto b
cw:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	goto b
cr:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != -1 {
		goto b
	}
	goto y
ca:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(f))) = en
	goto b
b9:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(c)+96)))
	*(*int32)(unsafe.Add(a, uint32(f))) = em
	goto b
b8:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	*(*int32)(unsafe.Add(a, uint32(f))) = el
	goto b
b7:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(f))) = ek
	goto b
b6:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(f))) = ej
	goto b
c8:
	b3 = 1
	goto c9
c6:
	ep = *(*int32)(unsafe.Add(a, uint32(c)+88))
	b4 = ep
	goto c7
c4:
	er = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b6 = er
	goto c5
cy:
	R = 4
	goto k
cz:
	R = -51
	goto k
cA:
	R = -31
	goto k
cB:
	R = -32
	goto k
z:
	R = -55
	goto k
c:
	cg = 0
	goto c3
cY:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(g))) = eO
	goto c
cW:
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+98)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eN
	goto c
cV:
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 112
	goto c
cT:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+110)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eM
	goto c
cU:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+108)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eL
	goto c
cS:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+102)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eK
	goto c
cR:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+100)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eJ
	goto c
cQ:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	if cf == -1 {
		goto z
	}
	goto c
cP:
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(uint32(u)>>13) & 1
	goto c
cN:
	if u&128 != 0 {
		goto da
	}
	ce = 0
db:
	*(*int32)(unsafe.Add(a, uint32(g))) = ce
	goto c
cO:
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(uint32(u)>>7) & 1
	goto c
cM:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto c
cL:
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(uint32(u)>>10) & 1
	goto c
c1:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd == -1 {
		goto z
	}
	goto c
cK:
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(uint32(u)>>11) & 1
	goto c
cZ:
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(uint32(u)>>22) & 1
	goto c
c0:
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eH<<3 + 88
	goto c
cJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = (c + 20) & (u << 25 >> 31)
	goto c
cH:
	if u&16 != 0 {
		goto dc
	}
	cc = 0
dd:
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	goto c
cI:
	if u&16 != 0 {
		goto de
	}
	cb = int32(uint32(u)>>8) & 2
df:
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	goto c
c2:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(g))) = eF
	goto c
cX:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca != -1 {
		goto c
	}
	goto z
cG:
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eE
	goto c
cF:
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+96)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eD
	goto c
cE:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eC
	goto c
cD:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(g))) = eB
	goto c
cC:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(g))) = eA
	goto c
de:
	cb = 1
	goto df
dc:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cc = eG
	goto dd
da:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ce = eI
	goto db
aH:
	aQ = e - -64
	if 100 <= F {
		goto dg
	}
	al = 0
	eZ = base.B2i32(F < al)
	if F < al {
		goto dh
	}
	cj = 1
di:
	if F < al {
		goto dj
	}
	ck = 11025893
dk:
	cl = cj
	cm = ck
dl:
	am = cm
	cn = cl + 1
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = cn - 1
	if co <= 0 {
		goto dn
	}
	m.StepsLeft = b - 1
	e0 = Fn18585(m, am)
	a = m.M
	b = m.StepsLeft
	cp = e0 + am + 1
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if e1 != 0 {
		am = cp
		cn = co
		goto dm
	}
do:
	cs = aQ
	goto aI
dg:
	cl = F - 100
	cm = 11018832
	goto dl
dh:
	cj = al - F
	goto di
dj:
	ck = 11023376
	goto dk
dn:
	S = 0
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(am+S))))
	if cq == 0 {
		goto dq
	}
	if S != 127 {
		goto dr
	}
	cr = 127
ds:
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ+cr))) = uint8(e2)
	goto do
dr:
	*(*uint8)(unsafe.Add(a, uint32(aQ+S))) = uint8(cq)
	S = S + 1
	goto dp
dq:
	cr = S
	goto ds
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 512
	m.StepsLeft = b - 1
	Fn4604(m, 13702272, 7780, e - -64)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto bt
dt:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if fL&1 == 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = 13
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = cS
	m.StepsLeft = b - 1
	cT = Fn4574(m, 13702272, d, e+208)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if cT == 0 {
		y = cS
		goto l
	}
	fX = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if fX&128 != 0 {
		goto dv
	}
	m.StepsLeft = b - 1
	f0 = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	J = f0
dw:
	*(*int32)(unsafe.Add(a, uint32(cT))) = J
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = f2
	f9 = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(J))) = gb
	y = J
l:
	if l0 == d {
		n = y
		goto f
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if f3&64 != 0 {
		n = y
		goto f
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)))
	cU = f4 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		n = y
		goto f
	}
	cV = y
	goto H
bu:
	G = 4
	goto i
bv:
	G = -51
	goto i
bw:
	G = -31
	goto i
bx:
	G = -32
	goto i
A:
	G = -55
	goto i
d:
	cB = 0
	goto bZ
bU:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(h))) = fo
	goto d
bS:
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+98)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fn
	goto d
bR:
	*(*int32)(unsafe.Add(a, uint32(h))) = c + 112
	goto d
bP:
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+110)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fm
	goto d
bQ:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+108)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fl
	goto d
bO:
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(c)+102)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fk
	goto d
bN:
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+100)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fj
	goto d
bM:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA == -1 {
		goto A
	}
	goto d
bL:
	*(*int32)(unsafe.Add(a, uint32(h))) = int32(uint32(v)>>13) & 1
	goto d
bJ:
	if v&128 != 0 {
		goto dx
	}
	cz = 0
dy:
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	goto d
bK:
	*(*int32)(unsafe.Add(a, uint32(h))) = int32(uint32(v)>>7) & 1
	goto d
bI:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto d
bH:
	*(*int32)(unsafe.Add(a, uint32(h))) = int32(uint32(v)>>10) & 1
	goto d
bX:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy == -1 {
		goto A
	}
	goto d
bG:
	*(*int32)(unsafe.Add(a, uint32(h))) = int32(uint32(v)>>11) & 1
	goto d
bV:
	*(*int32)(unsafe.Add(a, uint32(h))) = int32(uint32(v)>>22) & 1
	goto d
bW:
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fh<<3 + 88
	goto d
bF:
	*(*int32)(unsafe.Add(a, uint32(h))) = (c + 20) & (v << 25 >> 31)
	goto d
bD:
	if v&16 != 0 {
		goto dz
	}
	cx = 0
dA:
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	goto d
bE:
	if v&16 != 0 {
		goto dB
	}
	cw = int32(uint32(v)>>8) & 2
dC:
	*(*int32)(unsafe.Add(a, uint32(h))) = cw
	goto d
bY:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	goto d
bT:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != -1 {
		goto d
	}
	goto A
bC:
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fe
	goto d
bB:
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+96)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fd
	goto d
bA:
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fc
	goto d
bz:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(h))) = fb
	goto d
by:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(h))) = fa
	goto d
dB:
	cw = 1
	goto dC
dz:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cx = fg
	goto dA
dx:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+92))
	cz = fi
	goto dy
b0:
	i = e + 76
	if 0|i == 0 {
		goto dD
	}
	if c == 0 {
		goto dE
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if fp != 1346589253 {
		goto dF
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if w&1 == 0 {
		goto dG
	}
	switch int32(17) {
	case 0:
		goto dH
	case 1:
		goto dI
	case 2:
		goto dJ
	case 3:
		goto dK
	case 4:
		goto dL
	case 5:
		goto dM
	case 6:
		goto dN
	case 7:
		goto dO
	case 8:
		goto dP
	case 9:
		goto dQ
	case 10:
		goto dR
	case 11:
		goto dS
	case 12:
		goto dT
	case 13:
		goto dU
	case 14:
		goto dV
	case 15:
		goto dW
	case 16:
		goto dX
	case 17:
		goto dY
	case 18:
		goto dZ
	case 19:
		goto d0
	case 20:
		goto d1
	case 21:
		goto d2
	case 22:
		goto d3
	case 23:
		goto d4
	case 24:
		goto d5
	case 25:
		goto d6
	case 26:
		goto d7
	default:
		cI = -34
	}
d8:
	H = cI
m:
	if 0 <= H {
		goto dt
	}
	cJ = H
	goto b1
dD:
	H = 4
	goto m
dE:
	H = -51
	goto m
dF:
	H = -31
	goto m
dG:
	H = -32
	goto m
B:
	H = -55
	goto m
e:
	cI = 0
	goto d8
d3:
	fE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(i))) = fE
	goto e
d1:
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+98)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fD
	goto e
d0:
	*(*int32)(unsafe.Add(a, uint32(i))) = c + 112
	goto e
dY:
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+110)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fC
	goto e
dZ:
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+108)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fB
	goto e
dX:
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+102)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fA
	goto e
dW:
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+100)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fz
	goto e
dV:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH == -1 {
		goto B
	}
	goto e
dU:
	*(*int32)(unsafe.Add(a, uint32(i))) = int32(uint32(w)>>13) & 1
	goto e
dS:
	if w&128 != 0 {
		goto d9
	}
	cG = 0
ea:
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	goto e
dT:
	*(*int32)(unsafe.Add(a, uint32(i))) = int32(uint32(w)>>7) & 1
	goto e
dR:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto e
dQ:
	*(*int32)(unsafe.Add(a, uint32(i))) = int32(uint32(w)>>10) & 1
	goto e
d6:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF == -1 {
		goto B
	}
	goto e
dP:
	*(*int32)(unsafe.Add(a, uint32(i))) = int32(uint32(w)>>11) & 1
	goto e
d4:
	*(*int32)(unsafe.Add(a, uint32(i))) = int32(uint32(w)>>22) & 1
	goto e
d5:
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fx<<3 + 88
	goto e
dO:
	*(*int32)(unsafe.Add(a, uint32(i))) = (c + 20) & (w << 25 >> 31)
	goto e
dM:
	if w&16 != 0 {
		goto eb
	}
	cE = 0
ec:
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	goto e
dN:
	if w&16 != 0 {
		goto ed
	}
	cD = int32(uint32(w)>>8) & 2
ee:
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	goto e
d7:
	fv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(i))) = fv
	goto e
d2:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != -1 {
		goto e
	}
	goto B
dL:
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fu
	goto e
dK:
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(c)+96)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ft
	goto e
dJ:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fs
	goto e
dI:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(i))) = fr
	goto e
dH:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(i))) = fq
	goto e
ed:
	cD = 1
	goto ee
eb:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cE = fw
	goto ec
d9:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+92))
	cG = fy
	goto ea
du:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	x = Fn4964(m, W&-8+24)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = W
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cM
	*(*int64)(unsafe.Add(a, uint32(x))) = 644245094401
	cN = x + 16
	if W != 0 {
		goto ef
	}
eg:
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(W+cN))) = uint8(cO)
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = cO
	m.StepsLeft = b - 1
	cP = Fn4574(m, 13702272, x, e+208)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if cP != 0 {
		goto eh
	}
	X = cM
ei:
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cQ&64 != 0 {
		y = X
		goto l
	}
	fU = *(*int32)(unsafe.Add(a, uint32(x)))
	cR = fU - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = cR
	if cR != 0 {
		y = X
		goto l
	}
	if cQ&128 != 0 {
		goto ej
	}
	m.StepsLeft = b - 1
	Fn4966(m, x)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	y = X
	goto l
ef:
	base.MemoryCopy(m, cN, d+16, W)
	goto eg
eh:
	fO = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if fO&128 != 0 {
		goto ek
	}
	m.StepsLeft = b - 1
	fR = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	I = fR
el:
	*(*int32)(unsafe.Add(a, uint32(cP))) = I
	fT = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = fT
	f6 = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(I))) = f8
	X = I
	goto ei
ek:
	m.StepsLeft = b - 1
	fP = Fn4964(m, 28)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	I = fP
	goto el
ej:
	m.StepsLeft = b - 1
	Fn18598(m, x)
	a = m.M
	b = m.StepsLeft
	y = X
	goto l
dv:
	m.StepsLeft = b - 1
	fY = Fn4964(m, 28)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	J = fY
	goto dw
}
func Fn13935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a9, dm, b, d, ba, E, f, dn, bb, bc, do, bd, dp, e, be, F int32
	var dq, dr, ds, dt, du, dv, dw, dx, n, dy, bf, bg, dz, bh, bi, dA int32
	var bj, bk, bl, bm, bn, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, bo, dR, dS, ae, dT, dU, dV, bp, bq, dW, dX int32
	var dY, dZ, br, bs, d0, af, d1, d2, d3, d4, d5, d6, bt, ag, bu, d7 int32
	var d8, d9, ea, eb, ec, ah, u, r, ai, G, H, I, J, aj, ak, al int32
	var am, K, an, ao, L, ap, aq, bv, ar, as, at, au, bw, bx, ed, ee int32
	var by, ef, bz, bA, eg, av, bB, aw, eh, ei, v, bC, ax, ay, s, ej int32
	var ek, el, em, en, eo, ep, eq, w, N, er, es, az, bD, bE, o, bF int32
	var x, bG, bH, p, k, O, et, aA, aB, bI, aC, bJ, bK, aD, P, eu int32
	var aE, aF, bL, aG, bM, bN, ev, ew, i, j, aH, ex, ey, ez, bO, eA int32
	var eB, bP, eC, eD, aI, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, aJ int32
	var aK, eO, eP, eQ, Q, eR, bQ, eS, eT, eU, eV, eW, eX, aL, bR, bS int32
	var eY, eZ, e0, bT, e1, e2, bU, bV, e3, e4, e5, aM, e6, bW, bX, e7 int32
	var e8, bY, e9, fa, fb, fc, y, fd, fe, bZ, ff, aN, fg, fh, fi, fj int32
	var fk, fl, aO, fm, b0, fn, fo, b1, b2, fp, fq, fr, fs, b3, ft, fu int32
	var fv, fw, fx, aP, aQ, b4, l, fy, fz, fA, fB, z, b5, aR, b6, A int32
	var b7, b8, b9, ca, R, cb, cc, h, cd, fC, ce, cf, fD, cg, fE, ch int32
	var fF, ci, fG, cj, fH, ck, fI, cl, fJ, cm, cn, co, B, cp, fK, cq int32
	var fL, cr, fM, fN, cs, ct, cu, cv, cw, fO, cx, fP, cy, C, cz, cA int32
	var cB, D, t, aS, S, T, U, V, aT, aU, aV, aW, W, aX, aY, X int32
	var aZ, a0, cC, a1, a2, a3, a4, cD, a5, fQ, fR, fS, fT, q, cE, a6 int32
	var Y, cF, a7, fU, a8, fV, fW, fX, fY, g int32
	var fZ, f0, cG, cH, cI, cJ, f1, cK, f2, f3, f4, cL, cM, cN, cO, f5 int64
	var cP, f6, f7, cQ, Z, cR, cS, cT, cU, f8, cV, aa, cW, cX, cY, cZ int64
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, c0, c1, ab, ac, ad int64
	var c2, c3, c4, c5, gk, gl, c6, c7, c8, c9, gm, gn, gp, da, gq, db int64
	var dc, dd, de, gr, gs, df, gt, dg, dh, di, dj, gu, gv, dk, gw, gx int64
	var gy, dl, gz int64
	_, _ = et, eu
	a9 = 0
	dm = m.G0
	b = dm - 1488
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+608))
	E = *(*int32)(unsafe.Add(a, uint32(ba)+40))
	f = *(*int32)(unsafe.Add(a, uint32(d)+760))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+1500))
	if dn == 65535 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+1192))
	if bb == 0 {
		goto l
	}
	if l2 == 0 {
		goto t
	}
	bc = 6
	do = *(*int32)(unsafe.Add(a, uint32(f)+1196))
	if uint32(do) < uint32(l2) {
		g = bc
		goto b
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bb+l2<<1))))
	if bd != 0 {
		e = bd
		goto g
	}
	g = bc
b:
	m.G0 = b + 1488
	m.StepsLeft = c
	return g
g:
	if l3&8 != 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if be == -1 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(F)+6)))
	if dq&32767 != 0 {
		goto d
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if dr&128 != 0 {
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(F)+104))
	dt = *(*int32)(unsafe.Add(a, uint32(F)+580))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+76))
	m.StepsLeft = c - 1
	dv = m.T0[du].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, d, be, e, l3, ds, l0+76, b+708)
	a = m.M
	c = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv != 0 {
		goto d
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+710)))
	n = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dx << (uint(n) % 32)
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+708)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dy << (uint(n) % 32)
	bf = int32(*(*int16)(unsafe.Add(a, uint32(b)+712)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bf << (uint(n) % 32)
	bg = int32(*(*int16)(unsafe.Add(a, uint32(b)+714)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bg << (uint(n) % 32)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+716)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dz << (uint(n) % 32)
	bh = int32(*(*int16)(unsafe.Add(a, uint32(b)+718)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bh << (uint(n) % 32)
	bi = int32(*(*int16)(unsafe.Add(a, uint32(b)+720)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bi << (uint(n) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1651078259
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+722)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = dA << (uint(n) % 32)
	bj = l3 & 16
	if bj != 0 {
		goto u
	}
	bk = bg
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bk
	if bj != 0 {
		goto w
	}
	bl = bf
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bl
	bm = b + 32
	bn = b + 52
	dB = *(*int32)(unsafe.Add(a, uint32(d)+580))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+168))
	m.StepsLeft = c - 1
	m.T0[dC].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, 0, e, bm, bn)
	a = m.M
	c = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dE
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+305)))
	if dF == 0 {
		goto m
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+342)))
	if dG == 0 {
		goto m
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+580))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+168))
	m.StepsLeft = c - 1
	m.T0[dI].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, 1, e, bm, bn)
	a = m.M
	c = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = dK
c:
	g = 0
	goto b
l:
	dp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(dp) <= uint32(l2) {
		g = 6
		goto b
	}
	e = l2
	goto g
t:
	e = 0
	goto g
d:
	if l3&16384 != 0 {
		g = 6
		goto b
	}
	if l3&17825792 != 1048576 {
		goto h
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+932))
	if dQ == 0 {
		goto h
	}
	bo = 36
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if dR == 0 {
		g = bo
		goto b
	}
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	if dS == 0 {
		g = bo
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+580))
	dT = *(*int32)(unsafe.Add(a, uint32(ae)+188))
	m.StepsLeft = c - 1
	dU = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	c = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU != 0 {
		goto h
	}
	fZ = int64(*(*int32)(unsafe.Add(a, uint32(l1)+16)))
	f0 = int64(*(*int32)(unsafe.Add(a, uint32(l1)+20)))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1398163232
	bp = 0
	bq = b + 708
	dW = *(*int32)(unsafe.Add(a, uint32(ae)+168))
	m.StepsLeft = c - 1
	m.T0[dW].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, bp, e, bq, b+52)
	a = m.M
	c = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ae)+168))
	m.StepsLeft = c - 1
	m.T0[dY].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, 1, e, bq, b+32)
	a = m.M
	c = m.StepsLeft
	dZ = m.ExcPending
	if dZ == 0 {
		br = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = br
		bs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bs
		cG = f0 * base.I64_extend_i32_u(bs)
		cH = 63
		cI = 32768
		cJ = 16
		f1 = int64(uint64(cG+cG>>(uint(cH)%64)+cI) >> (uint(cJ) % 64))
		*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(f1)
		cK = fZ * base.I64_extend_i32_u(br)
		f2 = int64(uint64(cK+cK>>(uint(cH)%64)+cI) >> (uint(cJ) % 64))
		*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(f2)
		g = bp
		goto b
	}
a:
	m.StepsLeft = c
	return 0
u:
	bk = bi
	goto v
w:
	bl = bh
	goto x
m:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+388)))
	if dL == 65535 {
		dO = int32(*(*int16)(unsafe.Add(a, uint32(d)+220)))
		dP = int32(*(*int16)(unsafe.Add(a, uint32(d)+222)))
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = dO - dP
		goto c
	}
	dM = int32(*(*int16)(unsafe.Add(a, uint32(d)+458)))
	dN = int32(*(*int16)(unsafe.Add(a, uint32(d)+460)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = dM - dN
	goto c
h:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+936))
	if d0 == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+604))
	if af == 0 {
		goto f
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	m.StepsLeft = c - 1
	d2 = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	c = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 == 0 {
		goto f
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	m.StepsLeft = c - 1
	d5 = m.T0[d4].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l0, e, l3)
	a = m.M
	c = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 != 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+580))
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(ag)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(ag)
	bu = b + 52
	d7 = *(*int32)(unsafe.Add(a, uint32(bt)+168))
	m.StepsLeft = c - 1
	m.T0[d7].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, ag, e, bu, b+32)
	a = m.M
	c = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bt)+168))
	m.StepsLeft = c - 1
	m.T0[d9].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, 1, e, bu, b+12)
	a = m.M
	c = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = eb
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ec
	ah = l0 + 108
	u = b + 708
	r = 0
	if base.B2i32(ah == r)|base.B2i32(u == r) == r {
		goto y
	}
z:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+708))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(b)+720))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bx
	ed = *(*int32)(unsafe.Add(a, uint32(b)+716))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ed - bw
	ee = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bx - ee
	by = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if l3&1 != 0 {
		goto A
	}
	f3 = int64(*(*int32)(unsafe.Add(a, uint32(l1)+20)))
	f4 = int64(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	cL = f3 * f4
	cM = 63
	cN = 32768
	cO = 16
	f5 = int64(*(*int32)(unsafe.Add(a, uint32(l1)+16)))
	cP = f5 * base.I64_extend_i32_u(by)
	bz = base.I32_wrap_i64(int64(uint64(cL+cL>>(uint(cM)%64)+cN) >> (uint(cO) % 64)))
	bA = base.I32_wrap_i64(int64(uint64(cP+cP>>(uint(cM)%64)+cN) >> (uint(cO) % 64)))
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bA
	goto c
f:
	eg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(eg) <= uint32(e) {
		g = 6
		goto b
	}
	av = l3 & 1
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+161)) = uint8(base.B2i32(av == bB))
	aw = base.B2i32(l3&2 == bB)
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(aw)
	if av != 0 {
		goto C
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = eh
	bC = ei
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = v
	ax = *(*int32)(unsafe.Add(a, uint32(f)+2020))
	if ax != 0 {
		goto E
	}
	ga = *(*int64)(unsafe.Add(a, uint32(f)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(f)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gb
	ev = *(*int32)(unsafe.Add(a, uint32(f)+1444))
	ew = *(*int32)(unsafe.Add(a, uint32(f)+1440))
	i = ev
	j = ew
	aH = a9
n:
	ex = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = c - 1
	m.T0[ex].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, b+708, d, l1, l0, aw, int32(uint32(l3)>>16)&15, 8940, 8941)
	a = m.M
	c = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if l3&256 != 0 {
		goto F
	}
G:
	bO = l3 & 1024
	eA = int32(uint32(bO) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(b)+774)) = uint8(eA)
	eB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = c - 1
	bP = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, b+708, l1, e)
	a = m.M
	c = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if bP != 0 {
		g = bP
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aI = *(*int32)(unsafe.Add(a, uint32(eD)+52))
	if aI != 0 {
		goto H
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)+760))
	m.StepsLeft = c - 1
	eM = Fn13938(m, eL+1204, e, b+12, b+28)
	a = m.M
	c = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	aJ = eM
I:
	if aJ != 0 {
		g = aJ
		goto b
	}
	aK = b + 52
	eO = *(*int32)(unsafe.Add(a, uint32(ba)+24))
	m.StepsLeft = c - 1
	m.T0[eO].(func(*base.Module, int32, int32, int32))(m, aK, b+708, 0)
	a = m.M
	c = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eR = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = c - 1
	bQ = m.T0[eR].(func(*base.Module, int32, int32, int32) int32)(m, aK, eQ, Q)
	a = m.M
	c = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if bQ&255 == 164 {
		goto J
	}
	aL = bQ
	bR = aw
	bS = aH
K:
	m.StepsLeft = c - 1
	Fn13937(m, d, b+12, Q)
	a = m.M
	c = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if aL != 0 {
		g = aL
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+128))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+52))
	if e0 != 0 {
		goto L
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+1232))
	if bT == 0 {
		goto M
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+1236))
	e2 = *(*int32)(unsafe.Add(a, uint32(bT+e<<2)))
	bU = e1 + e2 - 1
	bV = Q
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bV
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bU
M:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+788))
	m.StepsLeft = c - 1
	m.T0[e3].(func(*base.Module, int32))(m, b+708)
	a = m.M
	c = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aM = *(*int32)(unsafe.Add(a, uint32(e5)+52))
	if aM == 0 {
		goto o
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	bW = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if bW == 0 {
		goto o
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bX
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+740))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e7
	gc = *(*int64)(unsafe.Add(a, uint32(b)+748))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = gc
	e8 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = c - 1
	bY = m.T0[bW].(func(*base.Module, int32, int32, int32, int32) int32)(m, e8, e, bX, b+12)
	a = m.M
	c = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = fa
	gd = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+748)) = gd
	if bY != 0 {
		g = bY
		goto b
	}
o:
	if bO != 0 {
		goto O
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	if uint32(fe) < 24 {
		goto P
	}
	bZ = 4
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1869968492
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(d)+250)))
	if ff != 0 {
		goto R
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+1292))
	aO = fl
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aO
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(fm)+8)) = uint8(b0)
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+305)))
	if fn == b0 {
		goto p
	}
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+342)))
	if fo == 0 {
		goto p
	}
	b1 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(b1)
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(b1)
	b2 = 1
	fp = *(*int32)(unsafe.Add(a, uint32(d)+580))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+168))
	m.StepsLeft = c - 1
	m.T0[fq].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, b2, e, b+12, b+28)
	a = m.M
	c = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fs
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b3
	aQ = b3
	b4 = b2
T:
	l = l0 + 108
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aQ
	fy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if fy != 65536 {
		goto i
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if fz != 65536 {
		goto i
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if fA != 0 {
		goto i
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fB == 0 {
		ca = aQ
		goto U
	}
i:
	z = b + 32
	b5 = 0
	if base.B2i32(l == b5)|base.B2i32(z == b5) != 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aR == 0 {
		goto j
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if b6 == 0 {
		goto j
	}
	gg = int64(*(*int32)(unsafe.Add(a, uint32(z)+12)))
	gh = int64(*(*int32)(unsafe.Add(a, uint32(z)+8)))
	gi = int64(*(*int32)(unsafe.Add(a, uint32(z)+4)))
	gj = int64(*(*int32)(unsafe.Add(a, uint32(z))))
	A = aR
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b7 = A + 4
	c0 = int64(*(*int32)(unsafe.Add(a, uint32(b7))))
	c1 = gg * c0
	ab = 63
	ac = 32768
	ad = 16
	c2 = int64(*(*int32)(unsafe.Add(a, uint32(A))))
	c3 = gh * c2
	*(*int32)(unsafe.Add(a, uint32(b7))) = base.I32_wrap_i64(int64(uint64(c1+c1>>(uint(ab)%64)+ac)>>(uint(ad)%64))) + base.I32_wrap_i64(int64(uint64(c3+c3>>(uint(ab)%64)+ac)>>(uint(ad)%64)))
	c4 = c0 * gi
	c5 = c2 * gj
	*(*int32)(unsafe.Add(a, uint32(A))) = base.I32_wrap_i64(int64(uint64(c4+c4>>(uint(ab)%64)+ac)>>(uint(ad)%64))) + base.I32_wrap_i64(int64(uint64(c5+c5>>(uint(ab)%64)+ac)>>(uint(ad)%64)))
	b8 = A + 8
	if uint32(b8) < uint32(aR+b6<<3) {
		A = b8
		goto V
	}
j:
	gk = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	gl = int64(*(*int32)(unsafe.Add(a, uint32(l0)+40)))
	c6 = gk * gl
	c7 = 63
	c8 = 32768
	c9 = 16
	gm = int64(uint64(c6+c6>>(uint(c7)%64)+c8) >> (uint(c9) % 64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(gm)
	gn = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	gp = int64(*(*int32)(unsafe.Add(a, uint32(l0)+52)))
	da = gn * gp
	b9 = base.I32_wrap_i64(int64(uint64(da+da>>(uint(c7)%64)+c8) >> (uint(c9) % 64)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b9
	ca = b9
U:
	if i|j != 0 {
		goto W
	}
	ct = ca
X:
	cu = 0
	if base.B2i32(bS == cu)&av == cu {
		goto Y
	}
Z:
	D = b + 12
	t = 0
	if base.B2i32(l == t)|base.B2i32(D == t) == t {
		goto aa
	}
ab:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cD
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a5
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fQ - a5
	fR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cD - fR
	if b4 != 0 {
		goto ac
	}
	if l3&16 == 0 {
		goto c
	}
	q = l0 + 24
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if Y < a6 {
		goto ad
	}
	cF = Y
ae:
	if Y < 0 {
		goto af
	}
	a7 = a6 - Y
ag:
	fU = base.I32_div_s(a7*12, int32(10))
	if cE != 0 {
		goto ah
	}
	a8 = fU
ai:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = a8
	fV = base.I32_div_s(a8-a7, int32(2))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	fY = base.I32_div_s(fX, int32(-2))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = fW + fY
	goto c
y:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+2)))
	if ai == 0 {
		goto aj
	}
	G = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	if ai == 1 {
		goto ak
	}
	J = G + 8
	aj = H
	ak = H
	al = I
	am = I
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if aj < K {
		goto am
	}
	an = aj
an:
	if K < ak {
		goto ao
	}
	ao = ak
ap:
	L = *(*int32)(unsafe.Add(a, uint32(J)))
	if am < L {
		goto aq
	}
	ap = am
ar:
	if L < al {
		goto as
	}
	aq = al
at:
	bv = J + 8
	if uint32(bv) < uint32(G+ai<<3) {
		J = bv
		aj = an
		ak = ao
		al = aq
		am = ap
		goto al
	}
	ar = an
	as = ao
	at = aq
	au = ap
q:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = as
	goto z
aj:
	ar = 0
	as = r
	at = r
	au = r
	goto q
ak:
	ar = H
	as = H
	at = I
	au = I
	goto q
am:
	an = K
	goto an
ao:
	ao = K
	goto ap
aq:
	ap = L
	goto ar
as:
	aq = L
	goto at
A:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	bz = ef
	bA = by
	goto B
C:
	v = 65536
	bC = 65536
	goto D
E:
	ay = 0
	s = *(*int32)(unsafe.Add(a, uint32(f)+3056))
	if s == ay {
		o = ay
		goto e
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3048)))
	switch ej {
	case 0:
		goto au
	default:
		o = ay
	case 3:
		goto av
	}
e:
	if uint32(o&255) < uint32(ax) {
		goto aw
	}
	bF = ax - 1
ax:
	x = *(*int32)(unsafe.Add(a, uint32(f+bF&255<<2)+2024))
	f6 = *(*int64)(unsafe.Add(a, uint32(x)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(x)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f7
	bG = *(*int32)(unsafe.Add(a, uint32(x)+72))
	bH = *(*int32)(unsafe.Add(a, uint32(x)+68))
	p = *(*int32)(unsafe.Add(a, uint32(f)+1436))
	k = *(*int32)(unsafe.Add(a, uint32(x)+64))
	if p == k {
		i = bG
		j = bH
		aH = a9
		goto n
	}
	O = 0
	cQ = base.I64_extend_i32_s(k)
	et = base.B2i32(k < O)
	if k < O {
		goto ay
	}
	Z = cQ
az:
	if Z == 0 {
		goto aA
	}
	cR = base.I64_extend_i32_s(p)
	if p < 0 {
		goto aB
	}
	cS = cR
aC:
	cT = base.I64_extend_i32_s(v)
	if v < 0 {
		goto aD
	}
	cU = cT
aE:
	f8 = base.I64_div_u_s(cS*cU+int64(uint64(Z)>>1), Z)
	aA = base.I32_wrap_i64(f8)
aF:
	aB = 0
	bI = v>>31 | 1
	if p < aB {
		goto aG
	}
	aC = bI
aH:
	if k < O {
		goto aI
	}
	bJ = aC
aJ:
	if bJ < 0 {
		goto aK
	}
	bK = aA
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = bK
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	P = 0
	cV = base.I64_extend_i32_s(k)
	eu = base.B2i32(k < P)
	if k < P {
		goto aM
	}
	aa = cV
aN:
	if aa == 0 {
		goto aO
	}
	cW = base.I64_extend_i32_s(p)
	if p < 0 {
		goto aP
	}
	cX = cW
aQ:
	cY = base.I64_extend_i32_s(aD)
	if aD < 0 {
		goto aR
	}
	cZ = cY
aS:
	f9 = base.I64_div_u_s(cX*cZ+int64(uint64(aa)>>1), aa)
	aE = base.I32_wrap_i64(f9)
aT:
	aF = 0
	bL = aD>>31 | 1
	if p < aF {
		goto aU
	}
	aG = bL
aV:
	if k < P {
		goto aW
	}
	bM = aG
aX:
	if bM < 0 {
		goto aY
	}
	bN = aE
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = bN
	i = bG
	j = bH
	aH = 1
	goto n
av:
	el = *(*int32)(unsafe.Add(a, uint32(f)+3068))
	em = *(*int32)(unsafe.Add(a, uint32(f)+3064))
	if uint32(e-em) < uint32(el) {
		goto a0
	}
	eo = *(*int32)(unsafe.Add(a, uint32(f)+3060))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	w = s + 2
	N = ep | eq<<8
a1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(N) <= uint32(e) {
		goto a2
	}
a3:
	o = 0
	goto e
au:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(e+s))))
	o = ek
	goto e
a0:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3072)))
	o = en
	goto e
a2:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	az = er | es<<8
	if uint32(e) < uint32(az) {
		goto a4
	}
	bE = w + 3
	if uint32(bE) < uint32(s+eo) {
		w = bE
		N = az
		goto a1
	}
	goto a3
a4:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(f)+3072)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(f)+3068)) = az - N
	*(*int32)(unsafe.Add(a, uint32(f)+3064)) = N
	o = bD
	goto e
aw:
	bF = o
	goto ax
ay:
	Z = 0 - cQ
	goto az
aA:
	aA = 2147483647
	goto aF
aB:
	cS = 0 - cR
	goto aC
aD:
	cU = 0 - cT
	goto aE
aG:
	aC = aB - bI
	goto aH
aI:
	bJ = aB - aC
	goto aJ
aK:
	bK = O - aA
	goto aL
aM:
	aa = 0 - cV
	goto aN
aO:
	aE = 2147483647
	goto aT
aP:
	cX = 0 - cW
	goto aQ
aR:
	cZ = 0 - cY
	goto aS
aU:
	aG = aF - bL
	goto aV
aW:
	bM = aF - aG
	goto aX
aY:
	bN = P - aE
	goto aZ
F:
	ez = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1301)) = uint8(ez)
	goto G
H:
	eE = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(aI)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	m.StepsLeft = c - 1
	eH = m.T0[eG].(func(*base.Module, int32, int32, int32) int32)(m, eE, e, b+52)
	a = m.M
	c = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eK
	aJ = eH
	goto I
J:
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(eT)
	eU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = c - 1
	eW = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, aK, eU, Q)
	a = m.M
	c = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	aL = eW
	bR = 0
	bS = 1
	goto K
L:
	bU = 0
	bV = 0
	goto N
O:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+740))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(b)+1292))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = fc
	y = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = i
	ge = *(*int64)(unsafe.Add(a, uint32(b)+40))
	fd = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(fd)
	*(*int64)(unsafe.Add(a, uint32(y)+20)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = gf
	goto c
P:
	bZ = 260
	goto Q
R:
	aN = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aN)
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(aN)
	fg = *(*int32)(unsafe.Add(a, uint32(d)+580))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+168))
	m.StepsLeft = c - 1
	m.T0[fh].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, aN, e, b+12, b+28)
	a = m.M
	c = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fj
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	aO = fk
	goto S
p:
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(d)+388)))
	if ft != 65535 {
		goto a5
	}
	fw = int32(*(*int16)(unsafe.Add(a, uint32(d)+220)))
	fx = int32(*(*int16)(unsafe.Add(a, uint32(d)+222)))
	aP = fw - fx
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aP
	aQ = aP
	b4 = 0
	goto T
a5:
	fu = int32(*(*int16)(unsafe.Add(a, uint32(d)+458)))
	fv = int32(*(*int16)(unsafe.Add(a, uint32(d)+460)))
	aP = fu - fv
	goto a6
W:
	if l == 0 {
		goto k
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if R == 0 {
		goto k
	}
	cb = R & 3
	cc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if 4 <= uint32(R) {
		goto a7
	}
	co = cc
a8:
	B = co
	cp = 0
a9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = fK + j
	cq = B + 4
	fL = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = fL + i
	cr = cp + 1
	if cr&65535 != cb {
		B = B + 8
		cp = cr
		goto a9
	}
k:
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = fM + j
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cs = fN + i
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cs
	ct = cs
	goto X
a7:
	h = cc
	cd = 0
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fC = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fC + j
	ce = 4
	cf = h + ce
	fD = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = fD + i
	cg = h + 8
	fE = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = fE + j
	ch = h + 12
	fF = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = fF + i
	ci = h + 16
	fG = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = fG + j
	cj = h + 20
	fH = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = fH + i
	ck = h + 24
	fI = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = fI + j
	cl = h + 28
	fJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = fJ + i
	cm = h + 32
	cn = cd + ce
	if cn&65535 != R&65532 {
		h = cm
		cd = cn
		goto ba
	}
	if cb == 0 {
		goto k
	}
	co = cm
	goto a8
Y:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if bR&base.B2i32(fO != 0) != 0 {
		goto r
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+110)))
	if cx == 0 {
		goto r
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cy = cx + 1
	C = fP
bb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gq = int64(*(*int32)(unsafe.Add(a, uint32(C))))
	db = gq * base.I64_extend_i32_s(cw)
	dc = 63
	dd = 32768
	de = 16
	gr = int64(uint64(db+db>>(uint(dc)%64)+dd) >> (uint(de) % 64))
	*(*uint32)(unsafe.Add(a, uint32(C))) = uint32(gr)
	cz = C + 4
	gs = int64(*(*int32)(unsafe.Add(a, uint32(cz))))
	df = gs * base.I64_extend_i32_s(cv)
	gt = int64(uint64(df+df>>(uint(dc)%64)+dd) >> (uint(de) % 64))
	*(*uint32)(unsafe.Add(a, uint32(cz))) = uint32(gt)
	cA = 1
	cB = cy - cA
	if uint32(cA) < uint32(cB) {
		cy = cB
		C = C + 8
		goto bb
	}
r:
	dg = base.I64_extend_i32_s(cv) * base.I64_extend_i32_s(ct)
	dh = 63
	di = 32768
	dj = 16
	gu = int64(uint64(dg+dg>>(uint(dh)%64)+di) >> (uint(dj) % 64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(gu)
	gv = int64(*(*int32)(unsafe.Add(a, uint32(l0)+40)))
	dk = gv * base.I64_extend_i32_s(cw)
	gw = int64(uint64(dk+dk>>(uint(dh)%64)+di) >> (uint(dj) % 64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(gw)
	goto Z
aa:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if aS == 0 {
		goto bc
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	U = *(*int32)(unsafe.Add(a, uint32(S)))
	if aS == 1 {
		goto bd
	}
	V = S + 8
	aT = T
	aU = T
	aV = U
	aW = U
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if aT < W {
		goto bf
	}
	aX = aT
bg:
	if W < aU {
		goto bh
	}
	aY = aU
bi:
	X = *(*int32)(unsafe.Add(a, uint32(V)))
	if aW < X {
		goto bj
	}
	aZ = aW
bk:
	if X < aV {
		goto bl
	}
	a0 = aV
bm:
	cC = V + 8
	if uint32(cC) < uint32(S+aS<<3) {
		V = cC
		aT = aX
		aU = aY
		aV = a0
		aW = aZ
		goto be
	}
	a1 = aX
	a2 = aY
	a3 = a0
	a4 = aZ
s:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a2
	goto ab
bc:
	a1 = 0
	a2 = t
	a3 = t
	a4 = t
	goto s
bd:
	a1 = T
	a2 = T
	a3 = U
	a4 = U
	goto s
bf:
	aX = W
	goto bg
bh:
	aY = W
	goto bi
bj:
	aZ = X
	goto bk
bl:
	a0 = X
	goto bm
ac:
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fT = base.I32_div_s(fS, int32(-2))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = fT + a5
	gx = int64(*(*int32)(unsafe.Add(a, uint32(l0)+168)))
	gy = int64(*(*int32)(unsafe.Add(a, uint32(l0)+48)))
	dl = gx * gy
	gz = int64(uint64(dl+dl>>63+32768) >> 16)
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(gz)
	goto c
ad:
	cF = a6
	goto ae
af:
	a7 = cF
	goto ag
ah:
	a8 = cE
	goto ai
}
func Fn14199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cJ, b, d, a6, cK, cL, cM, cN, cO, cP, p, ag, cQ, cR, a7, cS int32
	var cT, u, a8, cU, cV, cW, v, cX, cY, a9, ba, q, e, w, cZ, ah int32
	var ai, c0, x, aj, c1, y, bb, bc, z, ak, bd, al, be, bf, bg, A int32
	var am, c2, bh, bi, an, bj, bk, B, C, l, ao, D, ap, c3, E, F int32
	var bl, aq, ar, bm, bn, bo, G, c4, as, c5, bp, bq, at, br, bs, H int32
	var I, r, bt, J, g, bu, bv, c6, c7, bw, c8, c9, au, da, db, bx int32
	var by, bz, dc, dd, de, av, df, dg, bA, bB, aw, ax, bC, K, ay, dh int32
	var di, L, dj, bD, bE, f, az, aA, dk, aB, aC, dl, N, aD, dm, O int32
	var bF, bG, P, aE, bH, aF, bI, bJ, aG, bK, dn, do, bL, aH, Q, aI int32
	var dp, R, S, bM, aJ, aK, bN, bO, aL, dq, bP, dr, ds, bQ, T, dt int32
	var bR, bS, bT, du, dv, bU, dw, dx, bV, bW, dy, bX, bY, bZ, aM, aN int32
	var j, b0, b1, h, b2, aO, U, i, b3, V, b4, W, b5, aP, X, b6 int32
	var b7, b8, k, n, aQ, dz, dA, b9, dB, aR, dC, dD, dE, s, ca, cb int32
	var dF, dG, aS, aT, aU, dH, aV, cc, cd, ce, dI, dJ, aW, aX, aY, dK int32
	var aZ, cf, cg, ch, Y, a0, a1, ci, dL, Z, cj, dM, t, dN, ck, dO int32
	var cl, dP, cm, dQ, cn, o, co, cp, aa, cq, dR, ab, a2, dS, dT, ac int32
	var ad, dU, dV, cr, cs, dW, dX, dY, a3, ct, dZ, d0 int32
	var a4, d1, d2, d3, cu, cv, cw, cx, cy, cz, cA, d4, cB, cC, d5, a5 int64
	var cD, ae, cE, cF, d6, cG, af, cH, cI, d7 int64
	_, _ = c0, dl
	cJ = m.G0
	b = cJ - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l5 != 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+12)))
	if cK != 0 {
		goto l
	}
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = a4
	cL = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cL
	m.StepsLeft = c - 1
	Fn14199(m, a6, l1, l2, b+48, l4, 1)
	a = m.M
	c = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto m
	}
l:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if cN != 0 {
		goto n
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = cO + cP
	if 97 <= uint32(p) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = p
	cT = 257
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(cT)
	u = int32(uint32(p+7) >> 3)
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = u
	if p == 0 {
		goto n
	}
	if u != 0 {
		goto D
	}
E:
	a8 = u + l3 + 15
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cV = cU & (int32(-1) << (uint((0-p)&7) % 32))
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(cV)
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d3
	cW = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cW
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(cX) < uint32(v) {
		goto b
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+249)))
	if cY != 0 {
		goto F
	}
G:
	if v != 0 {
		goto H
	}
	if l5 == 0 {
		goto I
	}
J:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bT == 0 {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < du {
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0+bT*20+16)))
	if 0 <= dv {
		goto p
	}
o:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = a5
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bU
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dw
	m.StepsLeft = c - 1
	Fn14207(m, l0, b+24, b)
	a = m.M
	c = m.StepsLeft
p:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(dx)+16)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bW == bV {
		goto c
	}
	bZ = bW
	aM = l0 + 8
K:
	aN = l0 + 28
	j = 0
	b0 = bZ
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b1 = j + 1
	h = aN + j*20
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = b2 & 12
	if aO != 0 {
		goto M
	}
	U = j
N:
	i = aN + U*20
	if b2&16 != 0 {
		goto q
	}
	b3 = 65536
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b4 = 65535
	W = V & b4
	b5 = b3 - W
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = aP & b4
	b6 = b3 - X
	if uint32(b5) < uint32(b6) {
		goto O
	}
	b7 = b6
P:
	if X != 0 {
		goto Q
	}
	b8 = 0
R:
	if W != 0 {
		goto S
	}
	k = 0
T:
	if uint32(W) < uint32(X) {
		goto U
	}
	n = X
V:
	aQ = 0 - n
	if uint32(U) < uint32(b0-1) {
		goto W
	}
X:
	if j == 0 {
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if dA <= V-n-32768 {
		goto r
	}
	s = k
d:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s + V
	if aO == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s + aP
q:
	if j == 0 {
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if ca == cb {
		goto s
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(h-8)))
	aS = dF - dG
	aT = ca - cb
	aU = 0
	cD = base.I64_extend_i32_s(aT)
	dH = base.B2i32(aT < aU)
	if aT < aU {
		goto Y
	}
	ae = cD
Z:
	if ae == 0 {
		goto aa
	}
	cE = base.I64_extend_i32_s(aS)
	if aS < 0 {
		goto ab
	}
	cF = cE
ac:
	d6 = base.I64_div_u_s(cF<<16+int64(uint64(ae)>>1), ae)
	aV = base.I32_wrap_i64(d6)
ad:
	if base.B2i32(aS < 0)^dH != 0 {
		goto ae
	}
	cc = aV
af:
	*(*int32)(unsafe.Add(a, uint32(h-4))) = cc
s:
	if aO != 0 {
		goto ag
	}
	cg = j
ah:
	ch = cg + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ch) < uint32(Y) {
		j = ch
		b0 = Y
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if a1 != 0 {
		goto ai
	}
aj:
	if l5|base.B2i32(Y == 0) != 0 {
		goto c
	}
	o = l0 + 28
	co = Y
	cp = 0
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if aa&32 == 0 {
		goto al
	}
	a3 = co
am:
	ct = cp + 1
	if uint32(ct) < uint32(a3) {
		o = o + 20
		co = a3
		cp = ct
		goto ak
	}
c:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+5)) = uint8(dZ)
	d0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(d0)
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return
m:
	m.StepsLeft = c
	return
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ag == 0 {
		goto t
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cQ != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 18
t:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cR == 0 {
		goto b
	}
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(a7)
	cS = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a7
	goto b
D:
	base.MemoryFill(m, l3+16, int32(255), u)
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	a9 = b + 24
	m.StepsLeft = c - 1
	Fn14207(m, l0, d+288, a9)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn14207(m, l0, a9, d+268)
	a = m.M
	c = m.StepsLeft
	goto G
I:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(dy)+16)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bY == bX {
		goto c
	}
	bZ = bY
	aM = l0 + 8
	goto K
H:
	ba = b - -64
	q = ba
	e = 0
	w = 128
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if w&cZ == 0 {
		goto e
	}
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c0 = base.B2i32(uint32(e) < uint32(ai))
	if uint32(e) < uint32(ai) {
		y = e
		goto f
	}
	x = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aj == x {
		y = x
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if c1 != 0 {
		y = x
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = 130
	y = x
f:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = bb + bc*y
	ak = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	al = ak - bd
	if al == -1376256 {
		goto ao
	}
	if al == -1310720 {
		goto ap
	}
	if al < 0 {
		goto aq
	}
	bf = bd
ar:
	bg = bf
	A = 4
as:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	am = l4 + bg
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if c2 == 0 {
		an = am
		bj = A
		goto u
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh
	bi = A | 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi
	B = am
	C = bh
	l = bi
at:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(e) < uint32(ai) {
		E = e
		goto g
	}
	D = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ap == D {
		E = D
		goto g
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if c3 != 0 {
		E = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = 130
	E = D
g:
	F = bb + E*bc
	bl = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ar = bl - aq
	if ar == -1310720 {
		goto au
	}
	if ar == -1376256 {
		goto av
	}
	if ar < 0 {
		goto aw
	}
	bn = bl
ax:
	bo = bn
	G = 8
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+232))
	as = l4 + bo + c4<<1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if c5 == 0 {
		at = as
		br = G
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp
	bq = G | 16
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	H = as
	I = bp
	r = bq
az:
	if (l|r)&16 != 0 {
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+244))
	if bt == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+260))
	g = d + 324
	bu = bt
aA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bv = g - 16
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if c6 != 0 {
		goto aB
	}
	if r&10 == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if H < bz-J {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g-12)))
	if dc+J < H {
		goto a
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+248)))
	if dd != 0 {
		goto aC
	}
	av = (I + 32768) & -65536
	df = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if H-bz < df {
		aw = av
		goto x
	}
	dg = *(*int32)(unsafe.Add(a, uint32(g-4)))
	bA = dg + 65536
	if bA < av {
		goto aD
	}
	bB = bA
aE:
	aw = bB
x:
	ax = aw - I
	if l == 0 {
		ay = ax
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l | 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + C
	ay = ax
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = r | 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay + I
w:
	m.StepsLeft = c - 1
	Fn14207(m, l0, b+24, b)
	a = m.M
	c = m.StepsLeft
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	di = dh & (w ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(di)
e:
	L = 7
	dj = base.B2i32(e&L == L)
	if e&L == L {
		goto aF
	}
	bD = int32(uint32(w)>>1) & 127
aG:
	bE = e + 1
	if bE != v {
		q = dj + q
		e = bE
		w = bD
		goto an
	}
	if l5 != 0 {
		goto J
	}
	f = 0
	az = 128
	aA = ba
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if az&dk != 0 {
		goto aI
	}
aJ:
	T = 7
	dt = base.B2i32(f&T == T)
	if f&T == T {
		goto aK
	}
	bR = int32(uint32(az)>>1) & 127
aL:
	bS = f + 1
	if v != bS {
		f = bS
		az = bR
		aA = dt + aA
		goto aH
	}
	goto p
u:
	cw = base.I64_extend_i32_s(an) * base.I64_extend_i32_s(ah)
	bk = base.I32_wrap_i64(int64(uint64(cw+cw>>63+32768) >> 16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk
	B = an
	C = bk
	l = bj
	goto at
ao:
	bg = ak
	A = 1
	goto as
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	an = l4
	bj = be
	goto u
aq:
	bf = ak
	goto ar
v:
	cy = base.I64_extend_i32_s(at) * base.I64_extend_i32_s(ao)
	bs = base.I32_wrap_i64(int64(uint64(cy+cy>>63+32768) >> 16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	H = at
	I = bs
	r = br
	goto az
au:
	bo = aq
	G = 2
	goto ay
av:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	at = l4
	br = bm
	goto v
aw:
	bn = aq
	goto ax
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l | 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	if r == 0 {
		goto w
	}
	ay = K - C
	goto y
h:
	goto aM
a:
	bC = bu - 1
	if bC != 0 {
		g = g + 20
		bu = bC
		goto aA
	}
	goto e
aB:
	if l&5 == 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if B < c7-J {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g-12)))
	if bw+J < B {
		goto a
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+248)))
	if c8 != 0 {
		goto aN
	}
	au = (C + 32768) & -65536
	da = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if bw-B < da {
		K = au
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(g-4)))
	bx = db - 65536
	if au < bx {
		goto aO
	}
	by = bx
aP:
	K = by
	goto h
aN:
	c9 = *(*int32)(unsafe.Add(a, uint32(g-4)))
	K = c9
	goto h
aO:
	by = au
	goto aP
aC:
	de = *(*int32)(unsafe.Add(a, uint32(g-4)))
	aw = de
	goto x
aD:
	bB = av
	goto aE
aF:
	bD = 128
	goto aG
aI:
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dl = base.B2i32(uint32(f) < uint32(aC))
	if uint32(f) < uint32(aC) {
		O = f
		goto i
	}
	N = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aD == N {
		O = N
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dm != 0 {
		O = N
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 130
	O = N
i:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = bF + bG*O
	aE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aF = aE - bH
	if aF == -1376256 {
		goto aQ
	}
	if aF == -1310720 {
		goto aR
	}
	if aF < 0 {
		goto aS
	}
	bI = bH
aT:
	bJ = bI
	aG = 4
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	bK = l4 + bJ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dn == 0 {
		bL = bK
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG | 16
aV:
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f) < uint32(aC) {
		R = f
		goto j
	}
	Q = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aI == Q {
		R = Q
		goto j
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dp != 0 {
		R = Q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 130
	R = Q
j:
	S = bF + R*bG
	bM = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aK = bM - aJ
	if aK == -1310720 {
		goto aW
	}
	if aK == -1376256 {
		goto aX
	}
	if aK < 0 {
		goto aY
	}
	bN = bM
aZ:
	bO = bN
	aL = 8
a0:
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	dq = *(*int32)(unsafe.Add(a, uint32(d)+232))
	bP = l4 + bO + dq<<1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bP
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dr == 0 {
		bQ = bP
		goto A
	}
	ds = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(b))) = aL | 16
a1:
	m.StepsLeft = c - 1
	Fn14207(m, l0, b+24, b)
	a = m.M
	c = m.StepsLeft
	goto aJ
z:
	cA = base.I64_extend_i32_s(bL) * base.I64_extend_i32_s(aB)
	d4 = int64(uint64(cA+cA>>63+32768) >> 16)
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(d4)
	goto aV
aQ:
	bJ = aE
	aG = 1
	goto aU
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	bL = l4
	goto z
aS:
	bI = aE
	goto aT
A:
	cC = base.I64_extend_i32_s(bQ) * base.I64_extend_i32_s(aH)
	d5 = int64(uint64(cC+cC>>63+32768) >> 16)
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(d5)
	goto a1
aW:
	bO = aJ
	aL = 2
	goto a0
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	bQ = l4
	goto A
aY:
	bN = aJ
	goto aZ
aK:
	bR = 128
	goto aL
M:
	U = b1
	goto N
O:
	b7 = b5
	goto P
Q:
	b8 = b7
	goto R
S:
	k = b8
	goto T
U:
	n = W
	goto V
a2:
	if j != 0 {
		goto a3
	}
a4:
	if uint32(n) <= uint32(k) {
		s = aQ
		goto d
	}
	aR = aQ
a5:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(i+20))))
	if dC&16 == 0 {
		goto a6
	}
a7:
	s = aR
	goto d
W:
	dz = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if dz < k+aP+32768 {
		goto a2
	}
	goto X
r:
	if uint32(n) < uint32(k) {
		goto a8
	}
	b9 = k
a9:
	s = b9
	goto d
a8:
	b9 = aQ
	goto a9
a3:
	dB = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if V-n-32768 < dB {
		aR = 0
		goto a5
	}
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k - aR
	dD = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.StepsLeft = c - 1
	Fn14204(m, dD, b+24)
	a = m.M
	c = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto m
	}
	goto a7
Y:
	ae = 0 - cD
	goto Z
aa:
	aV = 2147483647
	goto ad
ab:
	cF = 0 - cE
	goto ac
ae:
	cc = aU - aV
	goto af
ag:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(i-12)))
	if cd != ce {
		goto ba
	}
bb:
	cg = b1
	goto ah
ba:
	dI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(i-8)))
	aW = dI - dJ
	aX = cd - ce
	aY = 0
	cG = base.I64_extend_i32_s(aX)
	dK = base.B2i32(aX < aY)
	if aX < aY {
		goto bc
	}
	af = cG
bd:
	if af == 0 {
		goto be
	}
	cH = base.I64_extend_i32_s(aW)
	if aW < 0 {
		goto bf
	}
	cI = cH
bg:
	d7 = base.I64_div_u_s(cI<<16+int64(uint64(af)>>1), af)
	aZ = base.I32_wrap_i64(d7)
bh:
	if base.B2i32(aW < 0)^dK != 0 {
		goto bi
	}
	cf = aZ
bj:
	*(*int32)(unsafe.Add(a, uint32(i-4))) = cf
	goto bb
bc:
	af = 0 - cG
	goto bd
be:
	aZ = 2147483647
	goto bh
bf:
	cI = 0 - cH
	goto bg
bi:
	cf = aY - aZ
	goto bj
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	Z = dL + ci*(a1-1)
	cj = a1
bk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(Z)))
	t = aN + dM*20
	dN = *(*int32)(unsafe.Add(a, uint32(t+32)))
	ck = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	dO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cl = ck + dO
	if dN < cl+32768 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cl
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if dP&12 == 0 {
		goto B
	}
	cm = t - 8
	dQ = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = dQ + ck
B:
	cn = cj - 1
	if cn != 0 {
		Z = Z + (0 - ci)
		cj = cn
		goto bk
	}
	goto aj
al:
	cq = *(*int32)(unsafe.Add(a, uint32(o+4)))
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cq) < uint32(dR) {
		ac = aa
		ad = cq
		goto k
	}
	ab = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a2 == ab {
		ac = aa
		ad = ab
		goto k
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if dS != 0 {
		ac = aa
		ad = ab
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = 130
	dT = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = dT
	ad = ab
k:
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cr = dU + dV*ad
	if ac&10 != 0 {
		goto bl
	}
	cs = 12
bm:
	dW = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(cr+cs))) = dW
	dX = 1
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(dX)
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a3 = dY
	goto am
bl:
	cs = 16
	goto bm
}
func Fn16392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bm, f, e, aD, bn, bo, aE, bp, aF, bq, aG, aH, br, I, aI, J int32
	var K, bs, bt, bu, aJ, bv, aK, bw, bx, by, u, bz, bA, aL, aM, L int32
	var aN, aO, aP, N, aQ, bB, bC, aR, aS, aT, aU, aV, aW, aX, v, bD int32
	var bE, O, P, Q, aY, bF, bG, aZ, a0, R, a1, i, w, S, T, U int32
	var V, W, X, l, n, bH, j, k, bI, bJ, Y, Z, x, a2, bK, y int32
	var aa, a3, bL, bM, bN, bO, z, bP, ab, ac, ad, bQ, ae, r, a4, af int32
	var ag, ah, A, B, bR, s, t, bS, bT, C, ai, a5, bU, bV, D, aj int32
	var a6, bW, bX, E, ak, a7, bY, bZ, F, al, a8, b0, b1, G, b2, b3 int32
	var am, h, an, a9, c, ba, b4, b5, b6, b7, b8, bb, b9, ca, cb, H int32
	var cc, cd, ce, cf, cg, ao, ch, ci, cj, ap, ck, cl, cm, cn, aq, d int32
	var ar, co, as, cp, cq, cr, cs, p, bc, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, at, cK, cL, cM, cN, cO int32
	var au, av, cP, aw, cQ, ax, cR, ay, cS, az, aA, cT, aB, cU, cV, cW int32
	var bd, cX, cY, cZ, g, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, dh, q, di, dj, dk, be, dl, bf, dm, dn int32
	var bg, do, dp, dq, aC, dr, ds, o int32
	var bh, bi, bj, bk, bl int64
	_, _, _, _, _, _ = bP, ci, cE, cG, dc, de
	bm = m.G0
	f = bm - 48
	m.G0 = f
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aD&16 != 0 {
		goto j
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+201)))
	if bn != 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+77)))
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(bp)
	aF = l0 + 4
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+78)))
	if bq&1 == 0 {
		goto A
	}
B:
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 2 <= I {
		goto C
	}
D:
	if aD&1 == 0 {
		goto E
	}
F:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+91)))
	if bx == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = by | 16
j:
	m.StepsLeft = b - 1
	u = Fn16404(m, e, l2, l3)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto G
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(u)+43)))
	if dm != 1 {
		o = u
		goto d
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if dn&4 == 0 {
		o = u
		goto d
	}
H:
	if l1&1 != 0 {
		goto I
	}
	aC = 8679723
J:
	if l3 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8511554, f)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
f:
	o = 0
d:
	m.G0 = f + 48
	m.StepsLeft = b
	return o
b:
	if 1 < uint32(l1) {
		o = 0
		goto d
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	dq = dp | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(dq)
	goto H
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bg
	do = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = do + 1
	goto f
A:
	aG = 0
	m.StepsLeft = b - 1
	aH = Fn16403(m, e, aG, aF, aG)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if aH != 0 {
		bg = aH
		goto n
	}
	goto B
a:
	m.StepsLeft = b
	return 0
C:
	aI = 4
	J = I<<(uint(aI)%32) - aI
	K = I + 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+J)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+78)))
	if bu&1 == 0 {
		goto M
	}
N:
	aK = K - 1
	if 2 < uint32(aK) {
		J = J - 16
		K = aK
		goto L
	}
	goto D
M:
	m.StepsLeft = b - 1
	aJ = Fn16403(m, e, K-2, aF, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if aJ != 0 {
		bg = aJ
		goto n
	}
	goto N
E:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bw & -2
	goto F
G:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if bz&4 != 0 {
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+201)))
	if bA != 0 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aL == 0 {
		goto O
	}
	aM = aL
	L = l2 + 1
	aN = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = (aN + aM&223) * -1640531535
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aP != 0 {
		aM = aP
		L = L + 1
		aN = aO
		goto P
	}
	N = aO
Q:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+408))
	if aQ != 0 {
		goto R
	}
	aS = e + 400
	aT = e + 404
S:
	aU = 13710644
	aV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aV == 0 {
		R = aU
		goto k
	}
	aW = aT
	aX = aV
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(aW)))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if N != bD {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	O = bE
	P = l2
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q == aY {
		goto V
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[51]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[51]))))
	if bF != bG {
		goto o
	}
W:
	aZ = 1
	O = O + aZ
	P = P + aZ
	goto U
O:
	N = 0
	goto Q
R:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+396))
	bC = base.I32_rem_u_s(N, bB)
	aR = aQ + bC<<3
	aS = aR
	aT = aR + 4
	goto S
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if a1 != 0 {
		h = a1
		goto l
	}
	i = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if w == i {
		goto X
	}
	if w&223 != 80 {
		goto Y
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if S == 0 {
		goto Z
	}
	if S&223 != 82 {
		goto aa
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if T == 0 {
		goto ab
	}
	if T&223 != 65 {
		goto ac
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if U == 0 {
		goto ad
	}
	if U&223 != 71 {
		goto ae
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if V == 0 {
		goto af
	}
	if V&223 != 77 {
		goto ag
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if W == 0 {
		goto ah
	}
	if W&223 != 65 {
		goto ai
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	if X == 0 {
		goto aj
	}
	if X == 95 {
		goto ak
	}
	l = 8777600
	n = X + 12229504
e:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	j = l
	k = bH
c:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[51]))))
	if k != bJ {
		ae = w
		goto p
	}
ak:
	Y = 0
	Z = 62
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(uint32(Y+Z) >> 1)
	a2 = x << 4
	bK = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[52])))
	y = 0
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2+y+7))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(y+bK))))
	if aa == a3 {
		goto an
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[51]))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[51]))))
	z = bN - bO
	if z != 0 {
		goto ao
	}
ap:
	y = y + 1
	goto am
aq:
	R = aU
	goto k
o:
	a0 = aX - 1
	if a0 != 0 {
		aW = v
		aX = a0
		goto T
	}
	goto aq
V:
	if Q != 0 {
		goto W
	}
	R = v
	goto k
l:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if a9 != 0 {
		o = a9
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ba != 0 {
		goto ar
	}
as:
	if c != 0 {
		goto at
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[53]))
	if b7 != 0 {
		goto au
	}
	cl = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aq = cm
av:
	if aq == 0 {
		goto b
	}
	d = aq
q:
	base.MemoryFill(m, d, int32(0), int32(80))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ar != 0 {
		goto aw
	}
ax:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if c == bc {
		goto r
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(ct) <= uint32(d) {
		goto s
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(cu) <= uint32(d) {
		goto ay
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(d) < uint32(cw) {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d
	goto b
p:
	r = 0
	a4 = ae & 255
	if a4 == r {
		goto az
	}
	if ae&223 != 74 {
		goto aA
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if af == 0 {
		goto aB
	}
	if af&223 != 83 {
		goto aC
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if ag == 0 {
		goto aD
	}
	if ag&223 != 79 {
		goto aE
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if ah == 0 {
		goto aF
	}
	if ah&223 == 78 {
		goto aG
	}
	A = 8556543
	B = ah + 12229504
m:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	s = A
	t = bR
g:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[51]))))
	if t != bT {
		goto b
	}
aG:
	C = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[55]))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+C))))
	if ai == a5 {
		goto aI
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[51]))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[51]))))
	if bU == bV {
		goto t
	}
	D = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[56]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+D))))
	if aj != a6 {
		goto aK
	}
	if aj == 0 {
		goto aL
	}
aM:
	D = D + 1
	goto aJ
X:
	j = 8777594
	k = i
	goto c
Y:
	l = 8777594
	n = w + 12229504
	goto e
Z:
	j = 8777595
	k = i
	goto c
aa:
	l = 8777595
	n = S + 12229504
	goto e
ab:
	j = 8777596
	k = i
	goto c
ac:
	l = 8777596
	n = T + 12229504
	goto e
ad:
	j = 8777597
	k = i
	goto c
ae:
	l = 8777597
	n = U + 12229504
	goto e
af:
	j = 8777598
	k = i
	goto c
ag:
	l = 8777598
	n = V + 12229504
	goto e
ah:
	j = 8777599
	k = i
	goto c
ai:
	l = 8777599
	n = W + 12229504
	goto e
aj:
	j = 8777600
	k = i
	goto c
u:
	if ad != 0 {
		h = ad
		goto l
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	ae = bQ
	goto p
aN:
	ad = 0
	goto u
v:
	goto aN
ao:
	bP = base.B2i32(z < 0)
	if z < 0 {
		goto aO
	}
	ab = x + 1
aP:
	if z < 0 {
		goto aQ
	}
	ac = Z
aR:
	if ab <= ac {
		Y = ab
		Z = ac
		goto al
	}
	goto v
an:
	if aa != 0 {
		goto ap
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(x))%64)&290482313538568320 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	bL = Fn16425(m, e, l2, 12234196, a2+12234304)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ad = bL
	goto u
aO:
	ab = Y
	goto aP
aQ:
	ac = x - 1
	goto aR
az:
	s = 8556540
	t = r
	goto g
aA:
	A = 8556540
	B = a4 + 12229504
	goto m
aB:
	s = 8556541
	t = r
	goto g
aC:
	A = 8556541
	B = af + 12229504
	goto m
aD:
	s = 8556542
	t = r
	goto g
aE:
	A = 8556542
	B = ag + 12229504
	goto m
aF:
	s = 8556543
	t = r
	goto g
w:
	if am == 0 {
		goto b
	}
	h = am
	goto l
h:
	m.StepsLeft = b - 1
	b2 = Fn16425(m, e, G, 13585796, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	am = b2
	goto w
t:
	C = C + 1
	goto aH
aI:
	if ai != 0 {
		goto t
	}
	G = 8619857
	goto h
aS:
	E = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[57]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+E))))
	if ak != a7 {
		goto aU
	}
	if ak == 0 {
		goto aV
	}
aW:
	E = E + 1
	goto aT
aL:
	G = 8686786
	goto h
aK:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[51]))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[51]))))
	if bW == bX {
		goto aM
	}
	goto aS
aX:
	F = 0
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[58]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+F))))
	if al != a8 {
		goto aZ
	}
	if al == 0 {
		goto a0
	}
a1:
	F = F + 1
	goto aY
aV:
	G = 8619867
	goto h
aU:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[51]))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[51]))))
	if bY == bZ {
		goto aW
	}
	goto aX
a0:
	G = 8686796
	goto h
aZ:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[51]))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[51]))))
	if b0 == b1 {
		goto a1
	}
	am = 0
	goto w
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if ba != b4 {
		goto b
	}
	goto as
at:
	m.StepsLeft = b - 1
	b5 = Fn16258(m, c, 80)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aq = b5
	goto av
au:
	b8 = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	bb = m.T0[b8].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(ca) <= 79 {
		goto a2
	}
a3:
	bh = *(*int64)(unsafe.Add(a, _consts[61]))
	if bh <= 0 {
		goto x
	}
	bi = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	bj = base.I64_extend_i32_s(bb)
	if bh-bj <= bi {
		goto a4
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
x:
	cb = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	H = m.T0[cb].(func(*base.Module, int32) int32)(m, bb)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, _consts[62]))
	ao = ce + cg
	*(*int32)(unsafe.Add(a, _consts[62])) = ao
	ch = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(ch) < uint32(ao) {
		goto a5
	}
a6:
	ci = 13710288
	cj = *(*int32)(unsafe.Add(a, _consts[66]))
	ap = cj + 1
	*(*int32)(unsafe.Add(a, _consts[66])) = ap
	ck = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(ap) <= uint32(ck) {
		d = H
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = ap
	d = H
	goto q
a2:
	*(*int32)(unsafe.Add(a, _consts[60])) = 80
	goto a3
a4:
	*(*int32)(unsafe.Add(a, _consts[63])) = 1
	bk = *(*int64)(unsafe.Add(a, _consts[68]))
	if base.B2i32(bk == 0)|base.B2i32(bi < bk-bj) != 0 {
		goto x
	}
	goto b
a5:
	*(*int32)(unsafe.Add(a, _consts[65])) = ao
	goto a6
a7:
	if as != 0 {
		goto a8
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+43)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = at
	cK = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cN | 32768
	m.StepsLeft = b - 1
	cO = Fn18585(m, p)
	a = m.M
	b = m.StepsLeft
	au = cO + at
	m.StepsLeft = b - 1
	av = Fn16258(m, c, base.I64_extend_i32_u(au))
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aw = 0
	if base.B2i32(av == aw)|base.B2i32(au == aw) == aw {
		goto ba
	}
bb:
	m.StepsLeft = b - 1
	Fn16405(m, l0, d, av)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	ax = 0
	m.StepsLeft = b - 1
	Fn16405(m, l0, d, ax)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay == 0 {
		aB = ax
		goto y
	}
	m.StepsLeft = b - 1
	cS = Fn18585(m, ay)
	a = m.M
	b = m.StepsLeft
	az = cS + 1
	m.StepsLeft = b - 1
	aA = Fn16258(m, c, base.I64_extend_i32_u(az))
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if aA == 0 {
		aB = ax
		goto y
	}
	if az != 0 {
		goto bc
	}
bd:
	aB = aA
y:
	m.StepsLeft = b - 1
	Fn16405(m, l0, d, aB)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cV + 1
	cW = *(*int32)(unsafe.Add(a, uint32(an)+8))
	m.StepsLeft = b - 1
	bd = Fn16406(m, c, d, h, cW, f+44)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cY - 1
	if bd == 0 {
		goto be
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = g
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8515931, f+32)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd
	if g == 0 {
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(c1) <= uint32(g) {
		goto z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(c2) <= uint32(g) {
		goto bf
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(g) < uint32(c4) {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = g
i:
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q == 0 {
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = di | 16384
	dj = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if dj == 0 {
		goto bg
	}
bh:
	m.StepsLeft = b - 1
	Fn16235(m, c, q)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
bi:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bf
	o = bf
	goto d
aw:
	m.StepsLeft = b - 1
	co = Fn18585(m, ar)
	a = m.M
	b = m.StepsLeft
	as = co + 1
	bl = base.I64_extend_i32_u(as)
	if c != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	cr = Fn16244(m, bl)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	p = cr
bk:
	if p != 0 {
		goto a7
	}
	goto ax
bj:
	m.StepsLeft = b - 1
	cp = Fn16258(m, c, bl)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	p = cp
	goto bk
r:
	cA = *(*int32)(unsafe.Add(a, _consts[53]))
	if cA != 0 {
		goto bl
	}
bm:
	cI = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[cI].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
s:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if cy == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn16238(m, c, d)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
ay:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = d
	goto b
bl:
	cB = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	cC = m.T0[cB].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = 13710252
	cF = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = cF - cC
	cG = 13710288
	cH = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = cH - 1
	goto bm
a8:
	base.MemoryCopy(m, p, ar, as)
	goto a9
ba:
	base.MemoryCopy(m, av, p, au)
	goto bb
bc:
	base.MemoryCopy(m, aA, ay, az)
	goto bd
be:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	o = cZ
	goto d
z:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if c6 != 0 {
		goto bn
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[53]))
	if c8 != 0 {
		goto bo
	}
bp:
	dg = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[dg].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto i
bf:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = g
	goto i
bn:
	m.StepsLeft = b - 1
	Fn16238(m, c, g)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto i
bo:
	c9 = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	da = m.T0[c9].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = 13710252
	dd = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = dd - da
	de = 13710288
	df = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = df - 1
	goto bp
bg:
	dk = *(*int32)(unsafe.Add(a, uint32(q)+24))
	be = dk - 1
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = be
	if be != 0 {
		goto bi
	}
	goto bh
I:
	aC = 8414783
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aC
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8506366, f+16)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn17103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, av, bp, bq, br, bs, bt, b, X, aw, ax, B, ay, e, f, az int32
	var bu, bv, aA, C, o, bw, D, bx, E, aB, by, aC, bz, bA, bB, bC int32
	var p, bD, aD, aE, bE, bF, bG, bH, q, aF, r, bI, aG, bJ, aH, aI int32
	var bK, l, bL, aJ, Y, bM, bN, bO, bP, s, F, bQ, bR, bS, bT, G int32
	var H, Z, bU, t, bV, bW, bX, I, bY, aK, bZ, b0, b1, J, aL, b2 int32
	var aM, aa, b3, b4, b5, b6, K, aN, ab, b7, b8, b9, ca, u, aO, ac int32
	var aP, ad, cb, cc, cd, ce, v, cf, aQ, aR, ae, cg, ch, ci, cj, w int32
	var aS, aT, af, ck, cl, cm, aU, cn, x, aV, ag, co, aW, cp, cq, cr int32
	var L, aX, cs, ct, cu, aY, cv, cw, cx, cy, aZ, a0, a1, ah, cz, cA int32
	var cB, cC, N, cD, cE, y, a2, cF, h, a3, cG, a4, a5, cH, a6, a7 int32
	var a8, j, a9, ba, z, ai, aj, cI, O, ak, cJ, al, cK, cL, cM, cN int32
	var A, bb, bc, P, bd, be, cO, am, cP, Q, cQ, cR, cS, an, R, bf int32
	var cT, S, cU, cV, cW, cX, T, cY, cZ, c0, bg, i, k, c1, ao, c2 int32
	var c3, c4, bh, c5, c6, c7, bi, c8, c9, bj, ap, da, db, aq, U, dc int32
	var dd, de, df, V, W, bk, ar, dg, dh, di, dj, n, as, g, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, bl, dF, at, dG, dH, dI, dJ, bm, dK, au, dL, dM, dN int32
	var dO, dP, bn, dQ, bo int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bA, bF, bN, b4, b8, cc, ch, cl, cp, cA, cL, c8, dh, dx, dz
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if av == 0 {
		goto p
	}
	b = av
q:
	if l1 != 0 {
		goto r
	}
s:
	m.StepsLeft = c
	return
p:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bp == 0 {
		goto t
	}
u:
	m.StepsLeft = c - 1
	bs = Fn16397(m, d)
	a = m.M
	c = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	b = bs
	goto q
t:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	br = bq | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(br)
	goto u
a:
	m.StepsLeft = c
	return
r:
	if l3 != 0 {
		goto v
	}
	X = 166
w:
	if l3 != 0 {
		goto x
	}
	aw = 32
y:
	ax = 1
	B = d + 132
	ay = l4 + ax
	e = l1
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+44))
	az = 0
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	if bu != 0 {
		r = az
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+72))
	aA = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	if aA == 0 {
		r = az
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(aA)))
	if C <= 0 {
		r = C
		goto e
	}
	o = 0
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if o != 1 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bx == 12251376 {
		goto C
	}
	E = D
D:
	aB = o + l4
	by = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aC = o + by
	bz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bz <= E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E + 1
	bC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p = bC + E*20
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(p))) = 95
f:
	aF = o + 1
	if C != aF {
		o = aF
		goto A
	}
	r = C
e:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bI == 0 {
		goto F
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if aG == 0 {
		goto G
	}
	aI = aG - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aI)
	bK = *(*int32)(unsafe.Add(a, uint32(B+aI&255<<2)))
	l = bK
H:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aJ = bL + r
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bM <= Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y + 1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s = bP + Y*20
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(s))) = 95
J:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bQ <= F {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F + 1
	bT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	G = bT + F*20
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(G))) = 17
	H = F
L:
	if l == 0 {
		t = H
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(Z) {
		t = H
		goto g
	}
	bU = Z + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bU)
	*(*int32)(unsafe.Add(a, uint32(B+Z<<2))) = l
	t = H
g:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bV != 0 {
		goto h
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if bW&16 == 0 {
		goto h
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if bX == 91 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bY <= I {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = b1 + I*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(J))) = 51
	aL = I
N:
	if l3 == 0 {
		goto O
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+60))
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ck <= af {
		goto P
	}
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af + aU
	cn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = cn + af*20
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(x))) = 64791
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	co = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if co <= ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag + 1
	cr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = cr + ag*20
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(L))) = 131
S:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cs = *(*int32)(unsafe.Add(a, uint32(b)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+83)))
	if ct != 0 {
		goto T
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aY = cu + aX*20 - 40
U:
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aX
j:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cw = *(*int32)(unsafe.Add(a, uint32(b)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+83)))
	if cx != 0 {
		goto V
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aZ = cy + aL*20
W:
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = cv
b:
	if t != 0 {
		goto X
	}
Y:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if bo != 0 {
		e = bo
		goto z
	}
	goto s
v:
	X = 165
	goto w
x:
	aw = 36
	goto y
C:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aD = bD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bE <= D {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D + 1
	bH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = bH + D*20
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(q))) = 95
	goto f
B:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	E = bw
	goto D
E:
	m.StepsLeft = c - 1
	bA = Fn16410(m, b, 95, l2, aC, aB)
	a = m.M
	c = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto f
Z:
	m.StepsLeft = c - 1
	bF = Fn16410(m, b, 95, aE, aD, ay)
	a = m.M
	c = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto f
F:
	t = 0
	goto g
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aH = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aH
	l = aH
	goto H
I:
	m.StepsLeft = c - 1
	bN = Fn16410(m, b, 95, l2, aJ, l)
	a = m.M
	c = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto J
K:
	m.StepsLeft = c - 1
	bR = Fn16410(m, b, 17, l, 0, 1)
	a = m.M
	c = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	H = bR
	goto L
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if a0 != 0 {
		goto aa
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cD == 10813 {
		goto b
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	if cE == 0 {
		i = l4
		k = r
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	cF = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	h = *(*int32)(unsafe.Add(a, uint32(cF)))
	if h == 1 {
		goto ab
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if h <= a6 {
		goto ac
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a8 + h
	j = a8 + 1
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba <= 0 {
		i = j
		k = h
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = a9 + 8
	aj = 0
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	O = j + aj
	m.StepsLeft = c - 1
	ak = Fn16939(m, d, cI, O)
	a = m.M
	c = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if ak == O {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(z)+108))
	cK = *(*int32)(unsafe.Add(a, uint32(z)+112))
	if cK <= al {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z)+108)) = al + 1
	cN = *(*int32)(unsafe.Add(a, uint32(z)+104))
	A = cN + al*20
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(A))) = 82
k:
	bc = aj + 1
	if ba != bc {
		ai = ai + 16
		aj = bc
		goto ad
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P <= y {
		i = j
		k = h
		goto d
	}
	bd = 1
	be = y + bd
	cO = *(*int32)(unsafe.Add(a, uint32(b)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+83)))
	if (P-y)&bd != 0 {
		goto af
	}
	an = y
ag:
	if be == P {
		i = j
		k = h
		goto d
	}
	R = an * 20
	bf = P - an
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if am == 0 {
		goto ai
	}
	S = 13710664
aj:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cU != 95 {
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cV != cW {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = l2
l:
	if am == 0 {
		goto ak
	}
	T = 13710664
al:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cY != 95 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cZ != c0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = l2
m:
	bg = bf - 2
	if bg != 0 {
		R = R + 40
		bf = bg
		goto ah
	}
	i = j
	k = h
d:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if c1&32 != 0 {
		goto am
	}
an:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bj != 0 {
		goto ao
	}
	ap = d
ap:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+27)))
	db = da | 2
	*(*uint16)(unsafe.Add(a, uint32(ap)+27)) = uint16(db)
	aq = *(*int32)(unsafe.Add(a, uint32(l0+aw)))
	if aq == 0 {
		goto aq
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dc <= U {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 1
	df = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = df + U*20
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(V))) = 60
	W = U
n:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dg <= ar {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar + 1
	dj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = dj + ar*20
	as = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l3
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(as)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(as)
at:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	if dk != 0 {
		goto au
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bl = dD + dE*20
	*(*int32)(unsafe.Add(a, uint32(bl-4))) = f
	dF = 248
	*(*uint8)(unsafe.Add(a, uint32(bl-19))) = uint8(dF)
c:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < at {
		goto av
	}
aw:
	if W != 0 {
		goto ax
	}
ay:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	if dK == 0 {
		goto b
	}
	if k == 1 {
		goto az
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if k <= dM {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	goto b
M:
	aK = 0
	m.StepsLeft = c - 1
	bZ = Fn16410(m, b, 51, l4, aK, aK)
	a = m.M
	c = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aL = bZ
	goto N
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	aM = b2 + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b3 <= aa {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = b6 + aa*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(K))) = 87
aB:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b7 <= ab {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 1
	ca = *(*int32)(unsafe.Add(a, uint32(b)+104))
	u = ca + ab*20
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(u))) = 82
aD:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+64))
	aP = ac + 2
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cb <= ad {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = ce + ad*20
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(v))) = 98
aF:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+64))
	aQ = cf + 2
	aR = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cg <= ae {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = cj + ae*20
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(w))) = 140
	goto j
aA:
	m.StepsLeft = c - 1
	b4 = Fn16410(m, b, 87, aM, 1, 0)
	a = m.M
	c = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto aB
aC:
	m.StepsLeft = c - 1
	b8 = Fn16410(m, b, 82, l4, aN, 0)
	a = m.M
	c = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto aD
aE:
	m.StepsLeft = c - 1
	cc = Fn16410(m, b, 98, ac, 2, aP)
	a = m.M
	c = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto aF
aG:
	m.StepsLeft = c - 1
	ch = Fn16410(m, b, 140, aR, aQ, 0)
	a = m.M
	c = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto j
P:
	m.StepsLeft = c - 1
	cl = Fn16398(m, b, 23, aT, 0, l4, 1)
	a = m.M
	c = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto Q
R:
	aW = 0
	m.StepsLeft = c - 1
	cp = Fn16410(m, b, 131, aV, aW, aW)
	a = m.M
	c = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto S
T:
	aY = 13710664
	goto U
V:
	aZ = 13710664
	goto W
aa:
	a1 = a0 + (l3 ^ ax)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(cz <= ah) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 1
		cC = *(*int32)(unsafe.Add(a, uint32(b)+104))
		N = cC + ah*20
		*(*int32)(unsafe.Add(a, uint32(N)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 1
		*(*int32)(unsafe.Add(a, uint32(N)+4)) = a1
		*(*int32)(unsafe.Add(a, uint32(N))) = 87
		goto b
	}
	m.StepsLeft = c - 1
	cA = Fn16410(m, b, 87, a1, 1, 0)
	a = m.M
	c = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
ab:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if a3 != 0 {
		a5 = a3 - 1
		*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(a5)
		cH = *(*int32)(unsafe.Add(a, uint32(B+a5&255<<2)))
		j = cH
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	a4 = cG + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a4
	j = a4
	goto i
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a6 - h
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a7 + h
	j = a7
	goto i
ae:
	m.StepsLeft = c - 1
	cL = Fn16410(m, z, 82, ak, O, 0)
	a = m.M
	c = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto k
af:
	if am == 0 {
		goto aH
	}
	Q = 13710664
aI:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cQ != 95 {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cR != cS {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l2
o:
	an = be
	goto ag
aH:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = cP + y*20
	goto aI
ai:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	S = cT + R
	goto aj
ak:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = cX + R + 20
	goto al
am:
	ao = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	m.StepsLeft = c - 1
	bh = Fn16431(m, d, c4)
	a = m.M
	c = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if bh != 0 {
		goto aJ
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	bi = c7
aK:
	m.StepsLeft = c - 1
	c8 = Fn16806(m, b, 86, ao, ao, ao, bi, -2)
	a = m.M
	c = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto an
aJ:
	bi = bh
	goto aK
ao:
	ap = bj
	goto ap
aq:
	W = 0
	goto n
ar:
	m.StepsLeft = c - 1
	dd = Fn16410(m, b, 60, aq, 0, 1)
	a = m.M
	c = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	W = dd
	goto n
as:
	m.StepsLeft = c - 1
	dh = Fn16410(m, b, X, l3, i, bk)
	a = m.M
	c = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto at
au:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dl&16 == 0 {
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+364))
	if uint32(dm) <= uint32(f) {
		goto aL
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)+356))
	if uint32(dn) <= uint32(f) {
		goto aM
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)+360))
	if !(uint32(f) < uint32(dp)) {
		dq = *(*int32)(unsafe.Add(a, uint32(g)+344))
		*(*int32)(unsafe.Add(a, uint32(f))) = dq
		*(*int32)(unsafe.Add(a, uint32(g)+344)) = f
		goto c
	}
aL:
	dr = *(*int32)(unsafe.Add(a, uint32(g)+536))
	if dr != 0 {
		goto aN
	}
	dt = *(*int32)(unsafe.Add(a, _consts[53]))
	if dt != 0 {
		goto aO
	}
aP:
	dB = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = c - 1
	m.T0[dB].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto c
aM:
	do = *(*int32)(unsafe.Add(a, uint32(g)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	*(*int32)(unsafe.Add(a, uint32(g)+352)) = f
	goto c
aN:
	m.StepsLeft = c - 1
	Fn16238(m, g, f)
	a = m.M
	c = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto c
aO:
	du = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = c - 1
	dv = m.T0[du].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = 13710252
	dy = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = dy - dv
	dz = 13710288
	dA = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = dA - 1
	goto aP
av:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(dG+at*20-18))) = uint16(k)
	goto aw
ax:
	dH = *(*int32)(unsafe.Add(a, uint32(b)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+83)))
	if dI != 0 {
		goto aQ
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bm = dJ + W*20
aR:
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = at
	goto ay
aQ:
	bm = 13710664
	goto aR
az:
	if i == 0 {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(au) {
		goto b
	}
	dL = au + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(B+au<<2))) = i
	goto b
X:
	dN = *(*int32)(unsafe.Add(a, uint32(b)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+83)))
	if dO != 0 {
		goto aS
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bn = dP + t*20
aT:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = dQ
	goto Y
aS:
	bn = 13710664
	goto aT
}
func Fn17330(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, c, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, A int32
	var a2, a3, a4, d, a5, a6, f, a7, a8, a9, ba, bb, B, C, bc, g int32
	var bd, be, bf, bg, bh, D, bi, h, bj, bk, bl, bm, bn, E, F, bo int32
	var i, bp, bq, br, bs, bt, G, bu, j, bv, bw, bx, by, bz, H, bA int32
	var k, bB, bC, bD, bE, bF, I, bG, l, bH, bI, bJ, bK, bL, J, bM int32
	var n, bN, bO, bP, bQ, bR, K, bS, o, bT, bU, bV, bW, bX, L, bY int32
	var p, bZ, b0, b1, b2, b3, N, b4, q, b5, b6, b7, b8, b9, O, P int32
	var ca, r, cb, cc, cd, ce, cf, Q, cg, s, ch, ci, cj, ck, cl, R int32
	var cm, t, cn, co, cp, cq, cr, S, T, cs, u, ct, cu, cv, cw, cx int32
	var U, cy, v, cz, cA, cB, cC, cD, V, cE, w, cF, cG, cH, cI, cJ int32
	var W, X, Y, cK, x, cL, cM, cN, cO, cP, Z, cQ, y, cR, cS, cT int32
	var cU, cV, aa, cW, e, ab, cX, cY, cZ, c0, c1, c2, ac, c3, c4, c5 int32
	var c6, c7, z, c8, c9, da, db, dc, dd, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a8, be, bk, bq, bw, bC, bI, bO, bU, b0, b6, cc, ci, co, cu, cA
	_, _, _ = cG, cM, cS
	ay = m.G0
	c = ay - 944
	m.G0 = c
	az = *(*int32)(unsafe.Add(a, _consts[70]))
	aA = *(*int32)(unsafe.Add(a, _consts[71]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+376))
	m.StepsLeft = b - 1
	Fn17331(m, az, 8829034, 2048, aB, 8753122)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[70]))
	aE = *(*int32)(unsafe.Add(a, _consts[71]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+376))
	m.StepsLeft = b - 1
	Fn17331(m, aD, 8797704, 1000, aF, 8752956)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[70]))
	aI = *(*int32)(unsafe.Add(a, _consts[71]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+376))
	m.StepsLeft = b - 1
	Fn17331(m, aH, 8779502, 1, aJ, 8752870)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[70]))
	aM = *(*int32)(unsafe.Add(a, _consts[71]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+376))
	m.StepsLeft = b - 1
	Fn17331(m, aL, 8820341, 2, aN, 8753047)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[70]))
	aQ = *(*int32)(unsafe.Add(a, _consts[71]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+376))
	m.StepsLeft = b - 1
	Fn17331(m, aP, 8820673, 4, aR, 8753086)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[70]))
	aU = *(*int32)(unsafe.Add(a, _consts[71]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+376))
	m.StepsLeft = b - 1
	Fn17331(m, aT, 8785623, 1001, aV, 8752908)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[70]))
	aY = *(*int32)(unsafe.Add(a, _consts[71]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+376))
	m.StepsLeft = b - 1
	Fn17331(m, aX, 8798499, 1002, aZ, 8752996)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[70]))
	A = c + 612
	base.MemoryFill(m, A, int32(0), int32(332))
	a2 = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, 8647000, 10, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 12254256
	*(*int32)(unsafe.Add(a, uint32(c)+852)) = 10620308
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = a3
	m.StepsLeft = b - 1
	d = Fn763(m, A, a1, 536879104)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 2048
	a6 = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	f = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, 8829041, 13, 1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	af = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = af
	m.StepsLeft = b - 1
	a8 = Fn787(m, d, f, c+592, 1, 0, c+144)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ba&64 != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	B = bb - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn18598(m, f)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 4
	C = 1
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = C
	bc = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	g = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, 8779535, 13, C)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ag = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = ag
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = ag
	m.StepsLeft = b - 1
	be = Fn787(m, d, g, c+568, 1, 0, c+136)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bg&64 != 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	D = bh - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn18598(m, g)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 2
	bi = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	h = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, 8820348, 14, 1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ah = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = ah
	m.StepsLeft = b - 1
	bk = Fn787(m, d, h, c+544, 1, 0, c+128)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bm&64 != 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	E = bn - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn18598(m, h)
	a = m.M
	b = m.StepsLeft
d:
	F = 4
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = F
	bo = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	i = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, 8820680, 11, 1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ai = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = ai
	m.StepsLeft = b - 1
	bq = Fn787(m, d, i, c+520, 1, 0, c+120)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bs&64 != 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	G = bt - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn18598(m, i)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = 1000
	bu = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	j = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, 8797711, 15, 1)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aj = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = aj
	m.StepsLeft = b - 1
	bw = Fn787(m, d, j, c+496, 1, 0, c+112)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if by&64 != 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	H = bz - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn18598(m, j)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = 1001
	bA = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	k = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, 8785630, 23, 1)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ak = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = ak
	m.StepsLeft = b - 1
	bC = Fn787(m, d, k, c+472, 1, 0, c+104)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bE&64 != 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	I = bF - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn18598(m, k)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = 1002
	bG = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	l = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, 8798506, 26, 1)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	al = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = al
	m.StepsLeft = b - 1
	bI = Fn787(m, d, l, c+448, 1, 0, c+96)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bK&64 != 0 {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	J = bL - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn18598(m, l)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = 1003
	bM = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	n = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, 8785603, 19, 1)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	am = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = am
	m.StepsLeft = b - 1
	bO = Fn787(m, d, n, c+424, 1, 0, c+88)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bQ&64 != 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	K = bR - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn18598(m, n)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 1004
	bS = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	o = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, 8785654, 22, 1)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	an = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = an
	m.StepsLeft = b - 1
	bU = Fn787(m, d, o, c+400, 1, 0, c+80)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bW&64 != 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	L = bX - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn18598(m, o)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = 1005
	bY = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	p = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, 8824517, 21, 1)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ao = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ao
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = ao
	m.StepsLeft = b - 1
	b0 = Fn787(m, d, p, c+376, 1, 0, c+72)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if b2&64 != 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	N = b3 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn18598(m, p)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	q = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, 8827515, 25, 1)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ap = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ap
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = ap
	m.StepsLeft = b - 1
	b6 = Fn787(m, d, q, c+352, 1, 0, c - -64)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if b8&64 != 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	O = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	if O != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn18598(m, q)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 4
	P = 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = P
	ca = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	r = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, 8820628, 26, P)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aq = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = aq
	m.StepsLeft = b - 1
	cc = Fn787(m, d, r, c+328, 1, 0, c+56)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if ce&64 != 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = cf - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	if Q != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn18598(m, r)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 2
	cg = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	s = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, 8819892, 26, 1)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ar = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = ar
	m.StepsLeft = b - 1
	ci = Fn787(m, d, s, c+304, 1, 0, c+48)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if ck&64 != 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	R = cl - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	if R != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn18598(m, s)
	a = m.M
	b = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 0
	cm = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	t = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, 8827696, 21, 1)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	as = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = as
	m.StepsLeft = b - 1
	co = Fn787(m, d, t, c+280, 1, 0, c+40)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cq&64 != 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	S = cr - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	if S != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn18598(m, t)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 4
	T = 1
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = T
	cs = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	u = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, 8808061, 20, T)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	at = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = at
	m.StepsLeft = b - 1
	cu = Fn787(m, d, u, c+256, 1, 0, c+32)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if cw&64 != 0 {
		goto p
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	U = cx - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	if U != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn18598(m, u)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 2
	cy = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	v = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, 8808844, 31, 1)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	au = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = au
	m.StepsLeft = b - 1
	cA = Fn787(m, d, v, c+232, 1, 0, c+24)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cC&64 != 0 {
		goto q
	}
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	V = cD - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	if V != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn18598(m, v)
	a = m.M
	b = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 0
	cE = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	w = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, 8813107, 2, 1)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	av = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = av
	m.StepsLeft = b - 1
	cG = Fn787(m, d, w, c+208, 1, 0, c+16)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if cI&64 != 0 {
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	W = cJ - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = W
	if W != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn18598(m, w)
	a = m.M
	b = m.StepsLeft
r:
	X = 4
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = X
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = Y
	cK = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	x = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, 8779231, X, Y)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aw = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = aw
	m.StepsLeft = b - 1
	cM = Fn787(m, d, x, c+184, 1, 0, c+8)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if cO&64 != 0 {
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(x)))
	Z = cP - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = Z
	if Z != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn18598(m, x)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 2
	cQ = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	y = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, 8821466, 6, 1)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	ax = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c))) = ax
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = ax
	m.StepsLeft = b - 1
	cS = Fn787(m, d, y, c+160, 1, 0, c)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if cU&64 != 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	aa = cV - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = aa
	if aa != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn18598(m, y)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 10690
	*(*int32)(unsafe.Add(a, _consts[73])) = d
	cW = m.G0
	e = cW - 32
	m.G0 = e
	ab = *(*int32)(unsafe.Add(a, _consts[74]))
	if ab == 20240423 {
		goto u
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 20240423
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	m.StepsLeft = b - 1
	Fn4501(m, 1, 8758619, e)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
v:
	if ac != -1 {
		goto w
	}
	ae = -1
x:
	m.G0 = c + 944
	m.StepsLeft = b
	return ae
y:
	m.StepsLeft = b - 1
	Fn4501(m, 1, 8474163, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	cX = Fn4536(m, 13596072, 8554804, 3)
	a = m.M
	b = m.StepsLeft
	if cX == 0 {
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, _consts[76]))
	cZ = 12253752
	c0 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cZ
	m.StepsLeft = b - 1
	c1 = Fn4578(m, 13710156, c0, cY, e+16)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	m.G0 = e + 32
	if c1 != 0 {
		goto z
	}
	ac = -1
A:
	goto v
z:
	ac = 0
	goto A
w:
	c6 = *(*int32)(unsafe.Add(a, _consts[73]))
	c7 = m.G0
	z = c7 - 16
	m.G0 = z
	m.StepsLeft = b - 1
	c8 = Fn4536(m, 13596072, 8554804, 3)
	a = m.M
	b = m.StepsLeft
	if c8 == 0 {
		goto B
	}
	da = *(*int32)(unsafe.Add(a, _consts[76]))
	db = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(z))) = c6
	m.StepsLeft = b - 1
	dc = Fn4578(m, 13710200, db, da, z)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.G0 = z + 16
	if dc != 0 {
		goto C
	}
	ad = -1
D:
	ae = ad
	goto x
B:
	m.StepsLeft = b - 1
	Fn4501(m, 1, 8474163, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ad = 0
	goto D
}
func Fn17704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn5050(m, l0, 8948168, c+16)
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
	ev = Fn5047(m, l0, Y, 0)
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
	gz = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(bX)+23)) = gz
	gA = *(*int64)(unsafe.Add(a, _consts[78]))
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
	d = Fn4801(m, c+8)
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
	eW = Fn5047(m, l0, al, 0)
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
	e2 = Fn5047(m, l0, ao, 0)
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
	Fn4966(m, d)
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
	fb = Fn5047(m, l0, as, 0)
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
	fp = Fn5047(m, l0, az, 0)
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
	fB = Fn5047(m, l0, aE, 0)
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
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	*(*uint8)(unsafe.Add(a, uint32(cL)+18)) = uint8(fE)
	fF = int32(*(*uint16)(unsafe.Add(a, _consts[80])))
	*(*uint16)(unsafe.Add(a, uint32(cL)+16)) = uint16(fF)
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fG)+12)) = cJ
	m.StepsLeft = b - 1
	Fn17612(m, l0, n)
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
	gp = Fn5047(m, l0, aV, 0)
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
	gs = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	*(*uint8)(unsafe.Add(a, uint32(dt)+18)) = uint8(gs)
	gt = int32(*(*uint16)(unsafe.Add(a, _consts[82])))
	*(*uint16)(unsafe.Add(a, uint32(dt)+16)) = uint16(gt)
	gu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gu)+12)) = dq
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn5050(m, l0, 8932158, c)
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
	dx = Fn5047(m, l0, q, 0)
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
	h = Fn18585(m, l3)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto ak
	}
	t = h
al:
	m.StepsLeft = b - 1
	dD = Fn5047(m, l0, t, 0)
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
	dI = Fn5047(m, l0, w, 0)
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
	dO = Fn5047(m, l0, z, 0)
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
	dV = Fn5047(m, l0, D, 0)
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
	dY = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	*(*uint8)(unsafe.Add(a, uint32(bl)+24)) = uint8(dY)
	gv = *(*int64)(unsafe.Add(a, _consts[84]))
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
	d2 = Fn5047(m, l0, H, 0)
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
	d5 = int32(*(*uint16)(unsafe.Add(a, _consts[85])))
	*(*uint16)(unsafe.Add(a, uint32(br)+20)) = uint16(d5)
	d6 = *(*int32)(unsafe.Add(a, _consts[86]))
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
	ek = Fn5047(m, l0, R, 0)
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
	en = int32(*(*uint16)(unsafe.Add(a, _consts[87])))
	*(*uint16)(unsafe.Add(a, uint32(bK)+24)) = uint16(en)
	gw = *(*int64)(unsafe.Add(a, _consts[88]))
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
	eg = Fn5047(m, l0, O, 0)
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
	ea = Fn5047(m, l0, K, 0)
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
	ed = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(bz)+19)) = ed
	ee = *(*int32)(unsafe.Add(a, _consts[90]))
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
	er = Fn5047(m, l0, V, 0)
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
	gx = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(bR)+21)) = gx
	gy = *(*int64)(unsafe.Add(a, _consts[92]))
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
	eA = Fn5047(m, l0, ab, 0)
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
	eD = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b5)+19)) = eD
	eE = *(*int32)(unsafe.Add(a, _consts[94]))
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
	eI = Fn5047(m, l0, af, 0)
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
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	*(*uint8)(unsafe.Add(a, uint32(cb)+24)) = uint8(eL)
	gB = *(*int64)(unsafe.Add(a, _consts[96]))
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
	eP = Fn5047(m, l0, ai, 0)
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
	Fn18598(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
M:
	as = 1
	goto O
P:
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	fh = Fn4803(m, fg, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	k = Fn18585(m, cs)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au != 0 {
		goto aY
	}
	aw = k
aZ:
	m.StepsLeft = b - 1
	fk = Fn5047(m, l0, aw, 0)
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
	fK = Fn5047(m, l0, aH, 0)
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
	gi = Fn5047(m, l0, aS, 0)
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
	fX = Fn5047(m, l0, aL, 0)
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
	f0 = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	*(*uint8)(unsafe.Add(a, uint32(c3)+20)) = uint8(f0)
	f1 = *(*int32)(unsafe.Add(a, _consts[98]))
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
	fS = Fn5047(m, l0, aJ, 0)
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
	fV = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(cX)+23)) = fV
	gD = *(*int64)(unsafe.Add(a, _consts[100]))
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
	gb = Fn5047(m, l0, aP, 0)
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
	ge = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	*(*uint8)(unsafe.Add(a, uint32(dh)+20)) = uint8(ge)
	gf = *(*int32)(unsafe.Add(a, _consts[102]))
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
	f6 = Fn5047(m, l0, aN, 0)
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
	f9 = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(db)+23)) = f9
	gE = *(*int64)(unsafe.Add(a, _consts[104]))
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
