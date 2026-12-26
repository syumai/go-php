package p12

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p11"
	"math"
	"unsafe"
)

func Fn64(m *base.Module) int32 {
	return 65534
}
func Fn627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cv, d, aS, S, T, cw, z, cx, aT, U, V, cy, cz, cA, aU int32
	var c, cB, e, W, X, aV, aW, aX, aY, aZ, Y, cC, cD, cE, cF, Z int32
	var A, cG, cH, a0, cI, a1, a2, a3, aa, a4, a5, f, k, l, a6, a7 int32
	var ab, a8, a9, ba, bb, bc, h, ac, ad, bd, be, bf, bg, bh, bi, ae int32
	var af, bj, bk, bl, bm, bn, bo, ag, ah, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, ai, by, bz, g, n, o, bA, bB, aj, bC, t, cJ, bD, ak int32
	var al, B, am, an, ao, cK, cL, ap, bE, cM, aq, bF, bG, bH, u, cN int32
	var bI, ar, as, bJ, bK, cO, at, p, au, av, cP, cQ, bL, cR, aw, q int32
	var cS, cT, cU, bM, cV, cW, bN, cX, cY, cZ, c0, c1, ax, c2, ay, C int32
	var v, c3, bO, az, bP, bQ, c4, w, D, aA, c5, c6, bR, bS, bT, c7 int32
	var E, F, c8, aB, bU, G, aC, c9, da, db, H, I, dc, aD, bV, J int32
	var aE, dd, de, bW, df, dg, K, L, N, dh, O, di, x, dj, y, dk int32
	var dl, bX, dm, aF, aG, dn, aH, do, dp, dq, dr, ds, bY, r, dt, du int32
	var dv, dw, dx, dy, bZ, dz, aI, aJ, dA, aK, dB, dC, dD, dE, dF, b0 int32
	var aL, dG, dH, dI, dJ, dK, dL, b1, b2, b3, s, aM, aN, P, aO, dM int32
	var dN, b4, dO, dP, aP, b5, dQ, Q int32
	var b6, i, b7, b8, b9, ca, cb, cc, cd, ce, dR, dS, cf, dT, dU, dV int64
	var j, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, dW, cq, cr, cs, dX int64
	var dY, aQ, dZ, aR, ct int64
	var cu float64
	R = 0
	cv = m.G0
	d = cv - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aS == R {
		goto s
	}
	S = 0
	T = aS + -1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = int32(uint32(S+T) >> 1)
	cx = *(*int32)(unsafe.Add(a, uint32(cw+z<<3)))
	m.StepsLeft = b - 1
	aT = Fn657(m, l0, cx)
	a = m.M
	b = m.StepsLeft
	if -1 < aT {
		goto u
	}
	U = S
	V = z + -1
v:
	if U <= V {
		S = U
		T = V
		goto t
	}
s:
	aU = 0
w:
	if aU == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	c = Fn628(m, l0)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = e
	X = 8526300
	aV = 3
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aW != aX {
		goto z
	}
	aY = 1
	aZ = aV + -1
	if aZ != 0 {
		W = W + aY
		X = X + aY
		aV = aZ
		goto y
	}
	Y = 0
A:
	if Y != 0 {
		goto B
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(base.B2i32(cD == 1))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(e)+5)))
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(cE)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e + 4
	a0 = cC + -48
C:
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+106)) = uint8(cI)
	if 4294967292 < uint32(a0+-5) {
		goto D
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
b:
	m.StepsLeft = b - 1
	Fn631(m, c)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Q = 0
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return Q
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b5
	goto b
k:
	b5 = 1
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP
	goto b
c:
	aP = 1
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 6
	Q = R
	goto f
F:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+z<<3)+4))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = cy + cA
	aU = 1
	goto w
u:
	if aT == 0 {
		goto F
	}
	U = z + 1
	V = T
	goto v
a:
	m.StepsLeft = b
	return 0
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	f = 16711935
	k = 8
	l = 24
	a6 = base.I32_rotr(a5&f, k) | base.I32_rotr(a5, l)&f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a6
	a7 = base.I32_rotr(a4&f, k) | base.I32_rotr(a4, l)&f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a7
	ab = base.I32_rotr(aa&f, k) | base.I32_rotr(aa, l)&f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	a8 = base.I32_rotr(a3&f, k) | base.I32_rotr(a3, l)&f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a8
	a9 = base.I32_rotr(a2&f, k) | base.I32_rotr(a2, l)&f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a9
	ba = base.I32_rotr(a1&f, k) | base.I32_rotr(a1, l)&f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ba
	bb = e + 44
	if aa != 0 {
		goto G
	}
	bc = bb
H:
	h = bc + a7*6 + a6 + a8<<3 + a9 + ba
	ac = h
	ad = 8553600
	bd = 5
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if be != bf {
		goto J
	}
	bg = 1
	bh = bd + -1
	if bh != 0 {
		ac = ac + bg
		ad = ad + bg
		bd = bh
		goto I
	}
	bi = 0
K:
	if bi == 0 {
		goto h
	}
	ae = h
	af = 8553137
	bj = 5
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bk != bl {
		goto M
	}
	bm = 1
	bn = bj + -1
	if bn != 0 {
		ae = ae + bm
		af = af + bm
		bj = bn
		goto L
	}
	bo = 0
N:
	if bo == 0 {
		goto h
	}
	ag = h
	ah = 8552641
	bp = 5
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bq != br {
		goto P
	}
	bs = 1
	bt = bp + -1
	if bt != 0 {
		ag = ag + bs
		ah = ah + bs
		bp = bt
		goto O
	}
	bu = 0
Q:
	if bu == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto b
B:
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if cF != 1718180436 {
		goto i
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch Z + -50 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
	}
	if Z == 0 {
		A = Z
		goto d
	}
	goto i
z:
	Y = aW - aX
	goto A
d:
	cG = 16191
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(cG)
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(cH)
	a0 = A
	goto C
T:
	A = 4
	goto d
S:
	A = 3
	goto d
R:
	A = 2
	goto d
h:
	bv = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+32))
	by = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+40))
	g = 16711935
	n = 8
	o = 24
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_u(base.I32_rotr(bz&g, n) | base.I32_rotr(bz, o)&g)
	bA = base.I32_rotr(by&g, n) | base.I32_rotr(by, o)&g
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_extend_i32_u(bA)
	bB = base.I32_rotr(ai&g, n) | base.I32_rotr(ai, o)&g
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = base.I64_extend_i32_u(bB)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = base.I64_extend_i32_u(base.I32_rotr(bx&g, n) | base.I32_rotr(bx, o)&g)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(base.I32_rotr(bw&g, n) | base.I32_rotr(bw, o)&g)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(base.I32_rotr(bv&g, n) | base.I32_rotr(bv, o)&g)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h + 20
	aj = h + 44
	if ai != 0 {
		goto U
	}
	bC = 0
	aq = aj
	bF = bC
	bG = bC
	bH = bA
V:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bG
	m.StepsLeft = b - 1
	u = Fn5415(m, bH*6)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ar = bI * 6
	if ar == 0 {
		goto W
	}
	base.MemoryCopy(m, u, aq, ar)
W:
	as = aq + ar
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	bJ = 1
	m.StepsLeft = b - 1
	bK = Fn5424(m, bJ, bI*20+40)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bK
	if bK == 0 {
		bW = u
		goto l
	}
	at = 0
	p = at
	au = at
	av = at
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if uint64(dS) <= uint64(base.I64_extend_i32_u(au)) {
		goto Y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(cP+p))) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bL = cQ + p
	cR = *(*int32)(unsafe.Add(a, uint32(bL)))
	aw = 1
	q = u + av
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(q+aw))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	bM = 8
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	*(*int32)(unsafe.Add(a, uint32(bL))) = cR<<(uint(aw)%32) + (cS<<16 | cT<<24 | cU<<(uint(bM)%32)) + cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bN = 4
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(q+bN))))
	*(*int32)(unsafe.Add(a, uint32(cW+p+bN))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	*(*int32)(unsafe.Add(a, uint32(cY+p+bM))) = cZ
	p = p + 20
	au = au + aw
	av = av + 6
	goto X
G:
	bc = bb + ab<<2 + ab
	goto H
J:
	bi = be - bf
	goto K
M:
	bo = bk - bl
	goto N
P:
	bu = bq - br
	goto Q
U:
	m.StepsLeft = b - 1
	t = Fn5415(m, bB<<3)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if t == 0 {
		goto k
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	bD = base.I32_wrap_i64(b6)
	ak = bD << 3
	if ak == 0 {
		goto Z
	}
	base.MemoryCopy(m, t, aj, ak)
Z:
	al = aj + ak
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
	B = 0
	am = t + -8
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(b6) <= uint64(base.I64_extend_i32_u(B)) {
		goto ab
	}
	an = am + 8
	i = *(*int64)(unsafe.Add(a, uint32(an)))
	b7 = 56
	b8 = 65280
	b9 = 40
	ca = 16711680
	cb = 24
	cc = 4278190080
	cd = 8
	ce = i<<(uint(b7)%64) | i&b8<<(uint(b9)%64) | (i&ca<<(uint(cb)%64) | i&cc<<(uint(cd)%64)) | (int64(uint64(i)>>(uint(cd)%64))&cc | int64(uint64(i)>>(uint(cb)%64))&ca | (int64(uint64(i)>>(uint(b9)%64))&b8 | int64(uint64(i)>>(uint(b7)%64))))
	*(*int64)(unsafe.Add(a, uint32(an))) = ce
	if B == 0 {
		goto m
	}
	dR = *(*int64)(unsafe.Add(a, uint32(am)))
	if dR < ce {
		goto m
	}
	b5 = 2
	goto j
ab:
	m.StepsLeft = b - 1
	ao = Fn5415(m, bD)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if ao != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn5416(m, t)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto k
m:
	B = B + 1
	am = an
	goto aa
ac:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ap == 0 {
		goto ad
	}
	base.MemoryCopy(m, ao, al, ap)
ad:
	bE = al + ap
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bE
	cM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aq = bE
	bF = ao
	bG = t
	bH = cM
	goto V
n:
	L = -1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = L + 1
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(K+L+2))))
	if dh != 10 {
		L = N
		goto ae
	}
	m.StepsLeft = b - 1
	O = Fn5424(m, 1, L+2)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = O
	if N == 0 {
		goto af
	}
	base.MemoryCopy(m, O, K+1, N)
af:
	x = K + N
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x + 2
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dj != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9
e:
	if Y != 0 {
		goto ah
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(x+10)))
	b2 = *(*int32)(unsafe.Add(a, uint32(x+6)))
	b3 = *(*int32)(unsafe.Add(a, uint32(x+2)))
	s = 16711935
	aM = 8
	aN = 24
	cu = float64(100000)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_add(base.F64_div(base.F64_convert_i32_u(base.I32_rotr(b3&s, aM)|base.I32_rotr(b3, aN)&s), cu), float64(-90))
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = base.F64_add(base.F64_div(base.F64_convert_i32_u(base.I32_rotr(b2&s, aM)|base.I32_rotr(b2, aN)&s), cu), float64(-180))
	P = base.I32_rotr(b1&s, aM) | base.I32_rotr(b1, aN)&s
	m.StepsLeft = b - 1
	aO = Fn5415(m, P+1)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aO
	if P == 0 {
		goto ai
	}
	base.MemoryCopy(m, aO, x+14, P)
ai:
	dN = 0
	*(*uint8)(unsafe.Add(a, uint32(aO+P))) = uint8(dN)
	Q = c
	goto f
aj:
	m.StepsLeft = b - 1
	Fn5416(m, I)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	K = bV
	goto n
l:
	m.StepsLeft = b - 1
	Fn5416(m, bW)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	aP = bJ
	goto g
Y:
	m.StepsLeft = b - 1
	Fn5416(m, u)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	ax = Fn5415(m, c1)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ax
	if ax == 0 {
		aP = 4
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ay == 0 {
		goto ak
	}
	base.MemoryCopy(m, ax, as, ay)
ak:
	C = as + ay
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	cf = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if cf == 0 {
		E = C
		goto o
	}
	m.StepsLeft = b - 1
	v = Fn5415(m, base.I32_wrap_i64(cf)*12)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	az = bO * 12
	if az == 0 {
		goto al
	}
	base.MemoryCopy(m, v, C, az)
al:
	bP = C + az
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bP
	m.StepsLeft = b - 1
	bQ = Fn5415(m, bO<<4)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bQ
	if bQ == 0 {
		bW = v
		goto l
	}
	w = v
	D = 8
	aA = 0
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if uint64(dT) <= uint64(base.I64_extend_i32_u(aA)) {
		goto an
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	dU = int64(*(*uint32)(unsafe.Add(a, uint32(w+4))))
	dV = int64(*(*int32)(unsafe.Add(a, uint32(w))))
	j = dU<<32 + dV
	cg = 56
	ch = 65280
	ci = 40
	cj = 16711680
	ck = 24
	cl = 4278190080
	cm = 8
	*(*int64)(unsafe.Add(a, uint32(c5+D+-8))) = j<<(uint(cg)%64) | j&ch<<(uint(ci)%64) | (j&cj<<(uint(ck)%64) | j&cl<<(uint(cm)%64)) | (int64(uint64(j)>>(uint(cm)%64))&cl | int64(uint64(j)>>(uint(ck)%64))&cj | (int64(uint64(j)>>(uint(ci)%64))&ch | int64(uint64(j)>>(uint(cg)%64))))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bR = 8
	bS = *(*int32)(unsafe.Add(a, uint32(w+bR)))
	bT = 16711935
	*(*int32)(unsafe.Add(a, uint32(c6+D))) = base.I32_rotr(bS&bT, bR) | base.I32_rotr(bS, int32(24))&bT
	w = w + 12
	D = D + 16
	aA = aA + 1
	goto am
o:
	cn = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if cn == 0 {
		H = E
		goto p
	}
	m.StepsLeft = b - 1
	F = Fn5415(m, base.I32_wrap_i64(cn))
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if F == 0 {
		goto c
	}
	co = *(*int64)(unsafe.Add(a, uint32(c)+40))
	aB = base.I32_wrap_i64(co)
	if aB == 0 {
		goto ao
	}
	base.MemoryCopy(m, F, E, aB)
ao:
	bU = E + aB
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bU
	G = 0
	aC = 12
	cp = co
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(cp) <= uint64(base.I64_extend_i32_u(G)) {
		goto aq
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(F+G))))
	*(*int32)(unsafe.Add(a, uint32(c9+aC))) = da
	dW = *(*int64)(unsafe.Add(a, uint32(c)+40))
	G = G + 1
	aC = aC + 20
	cp = dW
	goto ap
an:
	m.StepsLeft = b - 1
	Fn5416(m, v)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	E = bP
	goto o
p:
	cq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if cq == 0 {
		K = H
		goto n
	}
	m.StepsLeft = b - 1
	I = Fn5415(m, base.I32_wrap_i64(cq))
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if I == 0 {
		goto c
	}
	cr = *(*int64)(unsafe.Add(a, uint32(c)+32))
	aD = base.I32_wrap_i64(cr)
	if aD == 0 {
		goto ar
	}
	base.MemoryCopy(m, I, H, aD)
ar:
	bV = H + aD
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bV
	J = 0
	aE = 16
	cs = cr
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(cs) <= uint64(base.I64_extend_i32_u(J)) {
		goto aj
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+88))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(I+J))))
	*(*int32)(unsafe.Add(a, uint32(dd+aE))) = de
	dX = *(*int64)(unsafe.Add(a, uint32(c)+32))
	J = J + 1
	aE = aE + 20
	cs = dX
	goto as
aq:
	m.StepsLeft = b - 1
	Fn5416(m, F)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	H = bU
	goto p
ag:
	m.StepsLeft = b - 1
	y = Fn613(m, O)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = y
	if y == 0 {
		goto E
	}
	dl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bX = 0
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	dY = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aQ = dY
	aF = bX
	aG = 8
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(aQ == 0) == 0 {
		goto au
	}
	bY = -9999999
av:
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = bY
	r = *(*int32)(unsafe.Add(a, uint32(c)+140))
	dt = *(*int32)(unsafe.Add(a, uint32(r)+40))
	if dt != -9999999 {
		goto aw
	}
	du = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	dw = Fn630(m, c, du, 0, dv)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(dy)+40)) = dw
	goto e
au:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aH = dn + aG
	do = *(*int32)(unsafe.Add(a, uint32(aH+-8)))
	if dl != do {
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aH+-4)))
	if bX != dp {
		goto q
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dr = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.StepsLeft = b - 1
	ds = Fn7213(m, dm, dq+dr)
	a = m.M
	b = m.StepsLeft
	if ds == 0 {
		bY = aF
		goto av
	}
q:
	aQ = aQ + -1
	aF = aF + 1
	aG = aG + 20
	goto at
aw:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bZ == 0 {
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dZ = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aR = dZ
	aI = 0
	aJ = 8
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(aR == 0) == 0 {
		goto ay
	}
	b0 = -9999999
az:
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = b0
	aL = *(*int32)(unsafe.Add(a, uint32(c)+140))
	dG = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	if dG != -9999999 {
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	m.StepsLeft = b - 1
	dJ = Fn630(m, c, dH, 1, dI)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(dL)+44)) = dJ
	goto e
ay:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aK = dA + aJ
	dB = *(*int32)(unsafe.Add(a, uint32(aK+-8)))
	if dz != dB {
		goto r
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aK+-4)))
	if 1 != dC {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dE = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.StepsLeft = b - 1
	dF = Fn7213(m, bZ, dD+dE)
	a = m.M
	b = m.StepsLeft
	if dF == 0 {
		b0 = aI
		goto az
	}
r:
	aR = aR + -1
	aI = aI + 1
	aJ = aJ + 20
	goto ax
ah:
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = ct
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = ct
	m.StepsLeft = b - 1
	b4 = Fn5388(m)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = 63
	*(*uint16)(unsafe.Add(a, uint32(b4))) = uint16(dP)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = b4
	Q = c
	goto f
}
func Fn1034(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var c1, b, c2, c3, k, c4, aO, c5, aP, c6, aQ, c7, aR, c8, aS, c9 int32
	var aT, da, aU, db, aV, F, G, aW, dc, H, dd, aX, aY, aZ, de, I int32
	var a0, df, a1, dg, a2, dh, a3, J, K, a4, di, L, dj, a5, a6, a7 int32
	var dk, N, a8, dl, O, P, a9, dm, Q, dn, ba, bb, bc, do, R, bd int32
	var dp, dq, be, dr, l, ds, bf, bg, dt, du, dv, n, o, dw, bh, dx int32
	var bi, bj, bk, S, dy, dz, bl, dA, T, bm, bn, dB, p, dC, bo, bp int32
	var dD, dE, dF, q, U, dG, bq, dH, br, bs, bt, f, dI, dJ, dK, bu int32
	var dL, bv, bw, r, g, dM, s, V, bx, W, dN, X, dO, by, dP, bz int32
	var bA, bB, bC, dQ, dR, dS, bD, dT, Y, dU, dV, bE, dW, bF, bG, dX int32
	var Z, bH, aa, dY, ab, dZ, bI, d0, ac, bJ, bK, bL, d1, d2, h, d3 int32
	var t, ad, bM, ae, d4, af, d5, bN, d6, bO, bP, bQ, bR, d7, bS, d8 int32
	var bT, d9, u, ea, ag, bU, ah, eb, ai, ec, bV, ed, bW, bX, i, bY int32
	var ee, ef, bZ, aj, b0, v, ak, b1, b2, eg, al, eh, ei, w, b3, am int32
	var b4, b5, ej, an, ao, b6, ap, ek, el, b7, em, b8, b9, en, eo, aq int32
	var ca, ar, ep, as, eq, cb, er, x, cc, cd, ce, es, et, eu, cf, at int32
	var au, ev, ew, cg, ex, ch, ci, cj, ey, ez, av, ck, aw, cl, ax, eA int32
	var cm, eB, eC, y, z, cn, co, cp, eD, eE, ay, az, eF, cq, eG, cr int32
	var cs, ct, eH, aA, cu, aB, eI, aC, eJ, cv, eK, cw, cx, cy, eL, aD int32
	var cz, aE, eM, aF, eN, cA, eO, aG, cB, cC, cD, eP, eQ, eR, A, eS int32
	var cE, aH, cF, aI, eT, cG, eU, eV, B, C, cH, cI, cJ, eW, eX, aJ int32
	var aK, eY, cK, eZ, cL, cM, cN, cO, e, e0, cP, aL, e1, aM, e2, cQ int32
	var e3, D, aN, cR, cS, e4, cT, cU, E, e5, j, cV, e6, cW, e7, d int32
	var cX, e8, e9, fa, fb, fc, cY, fd, fe, ff, fg, fh, fi int64
	var cZ, c0 float64
	_, _, _, _, _, _, _, _ = dt, dD, ee, es, eD, eP, eW, e4
	c1 = m.G0
	b = c1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cX
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c2 != 0 {
		goto s
	}
	m.StepsLeft = c - 1
	Fn3436(m, 1)
	a = m.M
	c = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = b + 96
	m.StepsLeft = c
	return d
s:
	k = l0 + 16
	m.StepsLeft = c - 1
	c4 = Fn7216(m, k, 8570559)
	a = m.M
	c = m.StepsLeft
	aO = k + c4
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if c5 != 0 {
		goto t
	}
	aP = 0
u:
	if aP == 0 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn3433(m, 1, 8566578, 0)
	a = m.M
	c = m.StepsLeft
	c6 = m.ExcPending
	if c6 == 0 {
		d = -1
		goto b
	}
a:
	m.StepsLeft = c
	return 0
v:
	if l1 == 0 {
		goto c
	}
	if l9 != 0 {
		goto c
	}
	aQ = l1 + 16
	m.StepsLeft = c - 1
	c7 = Fn7216(m, aQ, 8570560)
	a = m.M
	c = m.StepsLeft
	aR = aQ + c7
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if c8 != 0 {
		goto w
	}
	aS = 0
x:
	if aS == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3433(m, 2, 8566512, 0)
	a = m.M
	c = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	d = -1
	goto b
t:
	aP = aO
	goto u
c:
	if l3 == 0 {
		goto e
	}
	aT = l3 + 16
	m.StepsLeft = c - 1
	da = Fn7216(m, aT, 8570560)
	a = m.M
	c = m.StepsLeft
	aU = aT + da
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if db != 0 {
		goto y
	}
	aV = 0
z:
	if aV == 0 {
		goto e
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	if G == F {
		I = F
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if dc == 1 {
		aZ = aW
		goto g
	}
	m.StepsLeft = c - 1
	H = Fn4802(m, G)
	a = m.M
	c = m.StepsLeft
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	switch dd + -1 {
	case 0:
		aZ = H
		goto g
	case 1:
		goto A
	default:
		I = F
	}
f:
	a0 = I
B:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	m.StepsLeft = c - 1
	Fn5355(m, 8566492, b+32)
	a = m.M
	c = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	d = -1
	goto b
w:
	aS = aR
	goto x
e:
	if l4 == 0 {
		goto h
	}
	a1 = l4 + 16
	m.StepsLeft = c - 1
	dg = Fn7216(m, a1, 8570560)
	a = m.M
	c = m.StepsLeft
	a2 = a1 + dg
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if dh != 0 {
		goto C
	}
	a3 = 0
D:
	if a3 == 0 {
		goto h
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	if K == J {
		N = J
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if di == 1 {
		a7 = a4
		goto j
	}
	m.StepsLeft = c - 1
	L = Fn4802(m, K)
	a = m.M
	c = m.StepsLeft
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	switch dj + -1 {
	case 0:
		a7 = L
		goto j
	case 1:
		goto E
	default:
		N = J
	}
i:
	a8 = N
F:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	m.StepsLeft = c - 1
	Fn5355(m, 8566404, b+16)
	a = m.M
	c = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	d = -1
	goto b
y:
	aV = aU
	goto z
g:
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	I = de + 16
	goto f
A:
	aX = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if aX != 0 {
		goto G
	}
	aY = 8456567
H:
	a0 = aY
	goto B
G:
	aY = aX + 16
	goto H
h:
	if l5 != 0 {
		goto k
	}
	if l8 == 0 {
		goto k
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	if P == O {
		R = O
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if dm == 1 {
		bc = a9
		goto m
	}
	m.StepsLeft = c - 1
	Q = Fn4802(m, P)
	a = m.M
	c = m.StepsLeft
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	switch dn + -1 {
	case 0:
		bc = Q
		goto m
	case 1:
		goto I
	default:
		R = O
	}
l:
	bd = R
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	m.StepsLeft = c - 1
	Fn5355(m, 8451426, b)
	a = m.M
	c = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	d = -1
	goto b
C:
	a3 = a2
	goto D
j:
	dk = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	N = dk + 16
	goto i
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if a5 != 0 {
		goto K
	}
	a6 = 8456567
L:
	a8 = a6
	goto F
K:
	a6 = a5 + 16
	goto L
k:
	if l1 == 0 {
		goto M
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dq != 0 {
		goto N
	}
M:
	be = 12
	m.StepsLeft = c - 1
	Fn5447(m, b+40, be)
	a = m.M
	c = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ds = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bf = 12
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bf
	bg = l + ds
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bg)+24)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e8 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(bg)+16)) = e8
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = n + bf
	if uint32(o) < uint32(dv) {
		bi = l
		bj = be
		goto O
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+40, o)
	a = m.M
	c = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dx = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = bh
	bj = dx
O:
	if n == 0 {
		goto P
	}
	base.MemoryCopy(m, bi+bj+16, k, n)
P:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = o
	S = n + 70
	dy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(S) < uint32(dy) {
		T = bk
		bm = o
		goto Q
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+40, S)
	a = m.M
	c = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dA = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	T = bl
	bm = dA
Q:
	base.MemoryCopy(m, T+bm+16, int32(8554815), int32(58))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = S
n:
	if l3 == 0 {
		goto o
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if eo == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aq != 0 {
		goto R
	}
	as = 7
S:
	m.StepsLeft = c - 1
	Fn5447(m, b+40, as)
	a = m.M
	c = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	er = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	x = as
	cc = cb
	cd = er
T:
	ce = cc + cd
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ce)+19)) = et
	eu = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = eu
	cf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = x
	at = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	au = at + x
	ev = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(au) < uint32(ev) {
		ch = x
		ci = cf
		goto U
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+40, au)
	a = m.M
	c = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ex = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	ch = ex
	ci = cg
U:
	if at == 0 {
		goto V
	}
	cj = 16
	base.MemoryCopy(m, ci+ch+cj, l3+cj, at)
V:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = au
o:
	if l4 == 0 {
		goto p
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if ez == 0 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if av != 0 {
		goto W
	}
	ax = 9
X:
	m.StepsLeft = c - 1
	Fn5447(m, b+40, ax)
	a = m.M
	c = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eB = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = cm
	z = ax
	cn = eB
	co = eC
Y:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = z
	cp = y + cn
	eD = 0
	eE = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(cp)+24)) = uint8(eE)
	fe = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(cp)+16)) = fe
	ay = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	az = ay + z
	if uint32(az) < uint32(co) {
		cr = y
		cs = z
		goto Z
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+40, az)
	a = m.M
	c = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eG = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	cr = cq
	cs = eG
Z:
	if ay == 0 {
		goto aa
	}
	ct = 16
	base.MemoryCopy(m, cr+cs+ct, l4+ct, ay)
aa:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = az
p:
	if l5 == 0 {
		goto ab
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aA != 0 {
		goto ac
	}
	aC = 8
ad:
	m.StepsLeft = c - 1
	Fn5447(m, b+40, aC)
	a = m.M
	c = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eK = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	cw = cv
	cx = aC
	cy = eK
ae:
	*(*int64)(unsafe.Add(a, uint32(cw+cy)+16)) = 7310034214939992123
	eL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(eL)+12)) = cx
ab:
	if l6 == 0 {
		goto af
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aD != 0 {
		goto ag
	}
	aF = 10
ah:
	m.StepsLeft = c - 1
	Fn5447(m, b+40, aF)
	a = m.M
	c = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eO = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aG = cA
	cB = aF
	cC = eO
ai:
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = cB
	cD = aG + cC
	eP = 0
	eQ = int32(*(*uint16)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(cD)+24)) = uint16(eQ)
	ff = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(cD)+16)) = ff
af:
	if l7 != 0 {
		goto aj
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e = eR
q:
	if l8 != 0 {
		goto ak
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cT = e
	cU = e0
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cT + 16
	m.StepsLeft = c - 1
	E = Fn2794(m, 1, b+48)
	a = m.M
	c = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cV&64 != 0 {
		d = E
		goto b
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(j)))
	cW = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cW
	if cW != 0 {
		d = E
		goto b
	}
	if cV&128 == 0 {
		goto am
	}
	m.StepsLeft = c - 1
	Fn7239(m, j)
	a = m.M
	c = m.StepsLeft
	d = E
	goto b
m:
	do = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	R = do + 16
	goto l
I:
	ba = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if ba != 0 {
		goto an
	}
	bb = 8456567
ao:
	bd = bb
	goto J
an:
	bb = ba + 16
	goto ao
N:
	bn = 12
	m.StepsLeft = c - 1
	Fn5447(m, b+40, bn)
	a = m.M
	c = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bo = 12
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bo
	bp = p + dC
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bp)+24)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e9 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(bp)+16)) = e9
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = q + bo
	if uint32(U) < uint32(dF) {
		br = p
		bs = bn
		goto ap
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+40, U)
	a = m.M
	c = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = bq
	bs = dH
ap:
	if q == 0 {
		goto aq
	}
	base.MemoryCopy(m, br+bs+16, k, q)
aq:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = U
	f = q + 13
	dI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(f) < uint32(dI) {
		bu = bt
		goto ar
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+40, f)
	a = m.M
	c = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bu = dK
ar:
	dL = 61
	*(*uint8)(unsafe.Add(a, uint32(bu+f+15))) = uint8(dL)
	bv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = f
	bw = l1 + 16
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l9 == 0 {
		goto as
	}
	m.StepsLeft = c - 1
	g = Fn283(m, bw, r)
	a = m.M
	c = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if V == 0 {
		X = s
		goto at
	}
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = bx + s
	dN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(W) < uint32(dN) {
		bz = W
		bA = V
		bB = bx
		goto au
	}
	X = W
at:
	m.StepsLeft = c - 1
	Fn5447(m, b+40, X)
	a = m.M
	c = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dP = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bz = X
	bA = by
	bB = dP
au:
	if s == 0 {
		goto av
	}
	bC = 16
	base.MemoryCopy(m, bA+bB+bC, g+bC, s)
av:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(dQ)+12)) = bz
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dR&64 != 0 {
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(g)))
	bD = dS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn5416(m, g)
	a = m.M
	c = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
d:
	if l2 < 1 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Z != 0 {
		goto aw
	}
	ab = 10
ax:
	m.StepsLeft = c - 1
	Fn5447(m, b+40, ab)
	a = m.M
	c = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d0 = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ac = bI
	bJ = ab
	bK = d0
ay:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bJ
	bL = ac + bK
	d1 = 0
	d2 = int32(*(*uint16)(unsafe.Add(a, _consts[11])))
	*(*uint16)(unsafe.Add(a, uint32(bL)+24)) = uint16(d2)
	fa = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(bL)+16)) = fa
	m.StepsLeft = c - 1
	h = Fn879(m, 8520123, 21, l2, d1)
	a = m.M
	c = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ad == 0 {
		af = t
		goto az
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = bM + t
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ae) < uint32(d4) {
		bO = ae
		bP = ad
		bQ = bM
		goto aA
	}
	af = ae
az:
	m.StepsLeft = c - 1
	Fn5447(m, b+40, af)
	a = m.M
	c = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d6 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	bO = af
	bP = bN
	bQ = d6
aA:
	if t == 0 {
		goto aB
	}
	bR = 16
	base.MemoryCopy(m, bP+bQ+bR, h+bR, t)
aB:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(d7)+12)) = bO
	bS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bS&64 != 0 {
		goto r
	}
	if bS&128 == 0 {
		goto aC
	}
	m.StepsLeft = c - 1
	Fn7239(m, h)
	a = m.M
	c = m.StepsLeft
r:
	bT = 0
	d9 = m.G0
	u = d9 - 16
	m.G0 = u
	m.StepsLeft = c - 1
	ea = Fn6931(m, u, bT)
	a = m.M
	c = m.StepsLeft
	if ea == bT {
		goto aD
	}
	m.StepsLeft = c - 1
	fb = Fn6935(m, 0)
	a = m.M
	c = m.StepsLeft
	cY = fb
aE:
	m.G0 = u + 16
	cZ = base.F64_convert_i64_s(l2 - cY)
	if base.F64_lt(cZ, float64(0)) != 0 {
		goto aF
	}
	c0 = cZ
aG:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ag != 0 {
		goto aH
	}
	ai = 10
aI:
	m.StepsLeft = c - 1
	Fn5447(m, b+40, ai)
	a = m.M
	c = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ed = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bW = ai
	bX = ed
	i = bV
aJ:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bW
	bY = i + bX
	ee = 0
	ef = int32(*(*uint16)(unsafe.Add(a, _consts[13])))
	*(*uint16)(unsafe.Add(a, uint32(bY)+24)) = uint16(ef)
	fd = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(bY)+16)) = fd
	bZ = b + 95
	aj = base.I32_trunc_sat_f64_s(c0)
	if -1 < aj {
		goto aK
	}
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(b0)
	v = b0 - aj
	ak = b + 94
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b1 = 10
	b2 = base.I32_div_u_s(v, b1)
	eg = v - b2*b1 | 48
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(eg)
	al = ak + -1
	if 9 < uint32(v) {
		v = b2
		ak = al
		goto aL
	}
	eh = 45
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(eh)
	an = al
aM:
	ao = bZ - an
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ap = ao + b6
	ek = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ap) < uint32(ek) {
		b8 = b6
		b9 = i
		goto aN
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+40, ap)
	a = m.M
	c = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	em = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b8 = em
	b9 = b7
aN:
	if ao == 0 {
		goto aO
	}
	base.MemoryCopy(m, b9+b8+16, an, ao)
aO:
	en = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(en)+12)) = ap
	goto n
as:
	Y = r + f
	dU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(Y) < uint32(dU) {
		bF = f
		bG = bv
		goto aP
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+40, Y)
	a = m.M
	c = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dW = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = dW
	bG = bE
aP:
	if r == 0 {
		goto aQ
	}
	base.MemoryCopy(m, bG+bF+16, bw, r)
aQ:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = Y
	goto d
aw:
	bH = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = bH + 10
	dY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aa) < uint32(dY) {
		ac = Z
		bJ = aa
		bK = bH
		goto ay
	}
	ab = aa
	goto ax
aC:
	m.StepsLeft = c - 1
	Fn5416(m, h)
	a = m.M
	c = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto r
aD:
	fc = *(*int64)(unsafe.Add(a, uint32(u)))
	cY = fc
	goto aE
aF:
	c0 = float64(0)
	goto aG
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = bU + 10
	eb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ah) < uint32(eb) {
		bW = ah
		bX = bU
		i = ag
		goto aJ
	}
	ai = ah
	goto aI
aK:
	ei = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(ei)
	w = aj
	b3 = bZ
aR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	am = b3 + -1
	b4 = 10
	b5 = base.I32_div_u_s(w, b4)
	ej = w - b5*b4 | 48
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(ej)
	if 9 < uint32(w) {
		w = b5
		b3 = am
		goto aR
	}
	an = am
	goto aM
R:
	ca = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = ca + 7
	ep = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ar) < uint32(ep) {
		x = ar
		cc = aq
		cd = ca
		goto T
	}
	as = ar
	goto S
W:
	ck = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = ck + 9
	cl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aw) < uint32(cl) {
		y = av
		z = aw
		cn = ck
		co = cl
		goto Y
	}
	ax = aw
	goto X
ac:
	cu = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = cu + 8
	eI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aB) < uint32(eI) {
		cw = aA
		cx = aB
		cy = cu
		goto ae
	}
	aC = aB
	goto ad
ag:
	cz = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = cz + 10
	eM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aE) < uint32(eM) {
		aG = aD
		cB = aE
		cC = cz
		goto ai
	}
	aF = aE
	goto ah
aj:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eS = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	if eS == 0 {
		e = A
		goto q
	}
	if A != 0 {
		goto aS
	}
	aI = 11
aT:
	m.StepsLeft = c - 1
	Fn5447(m, b+40, aI)
	a = m.M
	c = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eU = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B = cG
	C = aI
	cH = eU
	cI = eV
aU:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	cJ = B + cH
	eW = 0
	eX = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(cJ)+23)) = eX
	fg = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(cJ)+16)) = fg
	aJ = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	aK = aJ + C
	if uint32(aK) < uint32(cI) {
		cL = B
		cM = C
		goto aV
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+40, aK)
	a = m.M
	c = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eZ = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	cL = cK
	cM = eZ
aV:
	if aJ == 0 {
		goto aW
	}
	cN = 16
	base.MemoryCopy(m, cL+cM+cN, l7+cN, aJ)
aW:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = aK
	e = cO
	goto q
aS:
	cE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aH = cE + 11
	cF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aH) < uint32(cF) {
		B = A
		C = aH
		cH = cE
		cI = cF
		goto aU
	}
	aI = aH
	goto aT
ak:
	if e != 0 {
		goto aX
	}
	aM = 13
aY:
	m.StepsLeft = c - 1
	Fn5447(m, b+40, aM)
	a = m.M
	c = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e3 = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	D = cQ
	aN = aM
	cR = e3
aZ:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aN
	cS = D + cR
	e4 = 0
	fh = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(cS)+21)) = fh
	fi = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(cS)+16)) = fi
	cT = D
	cU = aN
	goto al
aX:
	cP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = cP + 13
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aL) < uint32(e1) {
		D = e
		aN = aL
		cR = cP
		goto aZ
	}
	aM = aL
	goto aY
am:
	m.StepsLeft = c - 1
	Fn5416(m, j)
	a = m.M
	c = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	d = E
	goto b
}
func Fn1255(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, bq, c, at, br, au, R, bs, av, bt, bu, S, aw, bv, bw, bx int32
	var z, by, ax, bz, bA, ay, az, A, bB, bC, bD, aA, T, w, bE, U int32
	var aB, aC, aD, bF, V, B, d, bG, e, bH, bI, f, bJ, aE, aF, aG int32
	var aH, aI, aJ, bK, C, D, bL, aK, bM, aL, bN, W, X, aM, aN, bO int32
	var aO, aP, bP, bQ, i, bR, aQ, E, F, aR, bS, bT, p, bU, bV, q int32
	var aS, bW, aT, bX, bY, j, bZ, aU, G, Y, aV, Z, b0, aW, aX, H int32
	var b1, b2, aY, b3, aZ, b4, b5, k, b6, a0, I, aa, a1, ab, b7, a2 int32
	var a3, J, b8, b9, a4, ca, cb, cc, cd, ac, ce, cf, a5, cg, a6, a7 int32
	var ch, ci, l, cj, a8, K, L, a9, ad, ck, cl, ba, cm, cn, co, r int32
	var s, bb, x, bc, cp, cq, n, cr, bd, be, N, O, ae, cs, af, ct int32
	var cu, bf, y, bg, cv, cw, o, cx, bh, bi, P, Q, ag, cy, ah, cz int32
	var cA, bj, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, bk, bl, ai, aj int32
	var ak, al, cL int32
	var t, g, bm, am, bn, an, h, u, v, bo, ao, cM, cN, ap, cO, cP float64
	var bp, aq, cQ, cR, ar, cS, cT, cU float64
	_, _, _ = cc, cn, cD
	as = 0
	bq = m.G0
	c = bq - 256
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if at&-2 == 2 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	au = 0
	ai = 1
	aj = as
	ak = au
	al = au
g:
	m.StepsLeft = b - 1
	Fn3421(m, ai, aj, 0, ak, al)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
b:
	m.G0 = c + 256
	m.StepsLeft = b
	return
o:
	R = l0 + 48
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if 2 < uint32((bs+-4)&255) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = R
q:
	S = l0 + 64
	aw = 2
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if uint32(aw) < uint32((bv+-4)&255) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = S
s:
	if at == 2 {
		goto h
	}
	z = l0 + 80
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if by&254 != 4 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = z
	A = z
u:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if bB != 5 {
		goto v
	}
	t = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_ne(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8508758, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
i:
	ai = 9
	aj = bk
	ak = 24
	al = bl
	goto g
p:
	av = 1
	m.StepsLeft = b - 1
	bt = Fn3451(m, R, c+252, av)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		bk = av
		bl = R
		goto i
	}
	goto q
r:
	m.StepsLeft = b - 1
	bw = Fn3451(m, S, c+248, 2)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		bk = aw
		bl = S
		goto i
	}
	goto s
j:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+252))
	m.StepsLeft = b - 1
	e = Fn1256(m, bG, 1, c+212, c+216)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+248))
	m.StepsLeft = b - 1
	f = Fn1256(m, bI, 2, c+196, c+200)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	if 5 < uint32(e) {
		goto x
	}
	if uint32(f) < 6 {
		W = e
		X = f
		goto d
	}
x:
	if uint32(e) < 6 {
		goto y
	}
	if 5 < uint32(f) {
		goto z
	}
y:
	if 5 < uint32(e) {
		goto A
	}
	aE = 4
	if f == 7 {
		C = e
		D = aE
		goto e
	}
	aG = e
	aH = aE
	aI = 8555741
B:
	aJ = 0
	m.StepsLeft = b - 1
	Fn6840(m, aJ, 2, aI, aJ)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	C = aG
	D = aH
e:
	bL = *(*int32)(unsafe.Add(a, _consts[17]))
	if bL == 0 {
		W = C
		X = D
		goto d
	}
	goto b
h:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if ay != 0 {
		A = ay
		goto u
	}
	az = 0
	V = az
	B = az
	d = 1
	h = float64(1)
	goto j
t:
	ax = 3
	m.StepsLeft = b - 1
	bz = Fn3450(m, z, c+244, ax)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto h
	}
	ai = 9
	aj = ax
	ak = 22
	al = z
	goto g
k:
	if base.F64_ne(an, float64(0)) != 0 {
		V = aB
		B = aC
		d = aD
		h = an
		goto j
	}
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8555997, 0)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
v:
	w = *(*int32)(unsafe.Add(a, uint32(A)))
	if -1 < w {
		U = w
		goto l
	}
	if w != -2147483648 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = -2147483648
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8513341, c+192)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
w:
	if base.F64_eq(t, t) != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8508720, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
D:
	aA = base.F64_lt(t, float64(0))
	if aA != 0 {
		goto E
	}
	g = t
F:
	if base.F64_gt(g, float64(2.147483647e+09)) != 0 {
		goto G
	}
	if base.F64_lt(g, float64(-2.147483648e+09)) == 0 {
		goto H
	}
G:
	bm = float64(4.294967296e+09)
	am = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), bm)), g)
	if base.F64_lt(am, float64(0)) != 0 {
		goto I
	}
	bn = am
J:
	T = base.I32_trunc_sat_f64_u(bn)
K:
	aB = base.F64_ne(g, base.F64_convert_i32_s(T))
	aC = aA
	aD = T
	an = g
	goto k
H:
	T = base.I32_trunc_sat_f64_s(g)
	goto K
E:
	g = base.F64_neg(t)
	goto F
I:
	bn = base.F64_add(base.F64_ceil(am), bm)
	goto J
l:
	aB = 0
	aC = int32(uint32(w) >> 31)
	aD = U
	an = base.F64_convert_i32_u(U)
	goto k
C:
	U = 0 - w
	goto l
L:
	*(*int64)(unsafe.Add(a, uint32(c+176))) = 33554432
	*(*int64)(unsafe.Add(a, uint32(c+168))) = base.I64_extend_i32_u(y)
	*(*int32)(unsafe.Add(a, uint32(c+160))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = base.I64_extend_i32_u(y + -33554431)
	m.StepsLeft = b - 1
	Fn5355(m, 8556397, c+144)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
M:
	*(*int64)(unsafe.Add(a, uint32(c+128))) = 33554432
	*(*int64)(unsafe.Add(a, uint32(c+120))) = base.I64_extend_i32_u(x)
	*(*int32)(unsafe.Add(a, uint32(c+112))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = base.I64_extend_i32_u(x + -33554431)
	m.StepsLeft = b - 1
	Fn5355(m, 8556397, c+96)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(c+80))) = 4719772409484279808
	*(*float64)(unsafe.Add(a, uint32(c+72))) = h
	*(*float64)(unsafe.Add(a, uint32(c+64))) = v
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = u
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_add(aq, float64(-3.3554432e+07))
	m.StepsLeft = b - 1
	Fn5355(m, 8476246, c+48)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
O:
	*(*int64)(unsafe.Add(a, uint32(c+32))) = 4719772409484279808
	*(*float64)(unsafe.Add(a, uint32(c+24))) = h
	*(*float64)(unsafe.Add(a, uint32(c+16))) = u
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(ao, float64(-3.3554432e+07))
	m.StepsLeft = b - 1
	Fn5355(m, 8476246, c)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8561028, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8424817, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
P:
	r = *(*int32)(unsafe.Add(a, uint32(c)+212))
	s = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if r <= s {
		goto Q
	}
	bb = r - s
	if uint32(bb) < uint32(d) {
		goto c
	}
	x = base.I32_div_u_s(bb, d)
	if 33554430 < uint32(x) {
		goto M
	}
	m.StepsLeft = b - 1
	bc = Fn5201(m, x+1)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bc
	m.StepsLeft = b - 1
	Fn5205(m, bc)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+20))
	be = 0
	N = cr + bd<<4
	O = be
	ae = be
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) < uint32(O) {
		goto S
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = 4
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + cs
	N = N + 16
	O = O + 1
	ae = ae - d
	goto R
T:
	if base.F64_gt(v, u) == 0 {
		goto U
	}
	if B != 0 {
		goto f
	}
	bp = base.F64_sub(v, u)
	if base.F64_lt(bp, h) != 0 {
		goto c
	}
	aq = base.F64_add(base.F64_div(bp, h), float64(1))
	if base.F64_ge(aq, float64(3.3554432e+07)) != 0 {
		goto N
	}
	a5 = 0
	m.StepsLeft = b - 1
	cQ = Fn1065(m, aq, a5, 1)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	a6 = base.I32_trunc_sat_f64_u(cQ)
	m.StepsLeft = b - 1
	a7 = Fn5201(m, a6)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	m.StepsLeft = b - 1
	Fn5205(m, a7)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cR = *(*float64)(unsafe.Add(a, uint32(c)+216))
	K = cj + a8<<4
	L = a5
	ar = cR
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a6) <= uint32(L) {
		goto m
	}
	cS = *(*float64)(unsafe.Add(a, uint32(c)+200))
	if base.F64_le(ar, cS) == 0 {
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(K))) = ar
	*(*int32)(unsafe.Add(a, uint32(K+8))) = 5
	a9 = L + 1
	cT = *(*float64)(unsafe.Add(a, uint32(c)+216))
	K = K + 16
	L = a9
	ar = base.F64_add(base.F64_mul(h, base.F64_convert_i32_u(a9)), cT)
	goto V
n:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	ac = aQ + F
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ac
	ce = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ac
	cf = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ac + (cf - ce)
	goto b
W:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+252))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+16)))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+248))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+16)))
	if uint32(p) <= uint32(q) {
		goto X
	}
	aS = p - q
	if aS < d {
		goto c
	}
	bW = base.I32_div_s(aS, d)
	m.StepsLeft = b - 1
	aT = Fn5201(m, bW+1)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT
	m.StepsLeft = b - 1
	Fn5205(m, aT)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+20))
	G = bZ + aU<<4
	Y = aU
	aV = p
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = aV & 255
	if uint32(Z) < uint32(q) {
		H = Y
		goto Z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = 6
	*(*int32)(unsafe.Add(a, uint32(G))) = b0
	aW = Y + 1
	aX = Z - d
	if -1 < aX {
		G = G + 16
		Y = aW
		aV = aX
		goto Y
	}
	H = aW
Z:
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = H
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = H - b1 + b2
	goto b
d:
	aM = 5
	if V|(base.B2i32(X == aM)|base.B2i32(W == aM)) != 1 {
		goto P
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+216))
	v = *(*float64)(unsafe.Add(a, uint32(c)+200))
	if base.F64_gt(u, v) == 0 {
		goto T
	}
	bo = base.F64_sub(u, v)
	if base.F64_lt(bo, h) != 0 {
		goto c
	}
	ao = base.F64_add(base.F64_div(bo, h), float64(1))
	if base.F64_ge(ao, float64(3.3554432e+07)) != 0 {
		goto O
	}
	aN = 0
	m.StepsLeft = b - 1
	cM = Fn1065(m, ao, aN, 1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aO = base.I32_trunc_sat_f64_u(cM)
	m.StepsLeft = b - 1
	aP = Fn5201(m, aO)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	m.StepsLeft = b - 1
	Fn5205(m, aP)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cN = *(*float64)(unsafe.Add(a, uint32(c)+216))
	E = bR + aQ<<4
	F = aN
	ap = cN
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aO) <= uint32(F) {
		goto n
	}
	cO = *(*float64)(unsafe.Add(a, uint32(c)+200))
	if base.F64_ge(ap, cO) == 0 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(E))) = ap
	*(*int32)(unsafe.Add(a, uint32(E+8))) = 5
	cP = *(*float64)(unsafe.Add(a, uint32(c)+216))
	aR = F + 1
	E = E + 16
	F = aR
	ap = base.F64_sub(cP, base.F64_mul(h, base.F64_convert_i32_u(aR)))
	goto aa
z:
	if V == 0 {
		goto W
	}
	if e == 6 {
		goto ab
	}
	if f != 6 {
		goto ac
	}
ab:
	aK = 0
	m.StepsLeft = b - 1
	Fn6840(m, aK, 2, 8555506, aK)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
ac:
	aL = 4
	bN = *(*int32)(unsafe.Add(a, _consts[17]))
	if bN != 0 {
		goto b
	}
	W = aL
	X = aL
	goto d
A:
	if 5 < uint32(f) {
		C = e
		D = f
		goto e
	}
	aF = 4
	if e == 7 {
		C = aF
		D = f
		goto e
	}
	aG = aF
	aH = f
	aI = 8555608
	goto B
X:
	if uint32(q) <= uint32(p) {
		goto ad
	}
	if B != 0 {
		goto f
	}
	aY = q - p
	if aY < d {
		goto c
	}
	b3 = base.I32_div_s(aY, d)
	m.StepsLeft = b - 1
	aZ = Fn5201(m, b3+1)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aZ
	m.StepsLeft = b - 1
	Fn5205(m, aZ)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	I = b6 + a0<<4
	aa = a0
	a1 = p
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = a1 & 255
	if uint32(q) < uint32(ab) {
		J = aa
		goto af
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = 6
	*(*int32)(unsafe.Add(a, uint32(I))) = b7
	a2 = aa + 1
	a3 = d + ab
	if a3 < 256 {
		I = I + 16
		aa = a2
		a1 = a3
		goto ae
	}
	J = a2
af:
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = J
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = J - b8 + b9
	goto b
ad:
	m.StepsLeft = b - 1
	a4 = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 6
	cb = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = cb
	m.StepsLeft = b - 1
	cc = Fn5241(m, a4, c+224)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto b
U:
	m.StepsLeft = b - 1
	ba = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 5
	cU = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(c)+224)) = cU
	m.StepsLeft = b - 1
	cn = Fn5241(m, ba, c+224)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 0
	ad = a8 + L
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = ad
	ck = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ad
	cl = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ad + (cl - ck)
	goto b
Q:
	if s <= r {
		goto ag
	}
	if B != 0 {
		goto f
	}
	bf = s - r
	if uint32(bf) < uint32(d) {
		goto c
	}
	y = base.I32_div_u_s(bf, d)
	if 33554430 < uint32(y) {
		goto L
	}
	m.StepsLeft = b - 1
	bg = Fn5201(m, y+1)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bg
	m.StepsLeft = b - 1
	Fn5205(m, bg)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bi = 0
	P = cx + bh<<4
	Q = bi
	ag = bi
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) < uint32(Q) {
		goto ai
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = 4
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + cy
	P = P + 16
	Q = Q + 1
	ag = ag + d
	goto ah
S:
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	af = bd + O
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = af
	ct = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = af
	cu = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = af + (cu - ct)
	goto b
ag:
	m.StepsLeft = b - 1
	bj = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 4
	cC = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = cC
	m.StepsLeft = b - 1
	cD = Fn5241(m, bj, c+224)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
	ah = bh + Q
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = ah
	cz = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ah
	cA = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ah + (cA - cz)
	goto b
}
func Fn1264(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bk, cN, d, aI, cO, bl, bm, cP, cQ, h, aJ, cR, R, cS, cT, cU int32
	var cV, cW, cX, aK, cY, cZ, bn, c0, c1, c2, c3, aL, c4, c5, bo, bp int32
	var bq, c6, c7, br, aM, c8, bs, bt, aN, Z, r, c9, da, aO, db, dc int32
	var dd, de, aa, ab, bu, bv, bw, aP, ac, bx, aQ, by, bz, bA, df, bB int32
	var x, bC, c, ad, bD, dg, f, ae, dh, di, dj, aR, s, af, dk, aS int32
	var bE, bF, bG, dl, t, bH, bI, bJ, e, bK, l, bL, bM, bN, dm, bO int32
	var dn, bP, do, bQ, y, k, i, z, dp, dq, dr, ds, dt, du, dv, aT int32
	var ag, dw, bR, dx, dy, dz, dA, aU, A, ah, dB, aV, bS, bT, bU, bV int32
	var bW, bX, bY, ai, n, aj, B, dC, dD, dE, bZ, dF, dG, dH, aW, ak int32
	var dI, b0, dJ, dK, dL, dM, aX, C, al, dN, aY, b1, b2, b3, aZ, a0 int32
	var u, o, D, E, dO, dP, dQ, b4, dR, b5, dS, dT, dU, dV, dW, dX int32
	var a1, am, dY, b6, dZ, d0, d1, d2, a2, F, an, d3, a3, b7, b8, b9 int32
	var a4, a5, ao, S, T, d4, d5, d6, G, ap, a6, d7, d8, ca, d9, ea int32
	var eb, cb, cc, ec, aq, v, U, ar, ed, ee, ef, eg, eh, ei, ej, a7 int32
	var as, ek, cd, el, em, en, eo, a8, H, at, ep, a9, ce, cf, cg, ch int32
	var ci, cj, ck, p, q, j, I, eq, er, cl, es, et, eu, ev, ew, ex int32
	var ey, ba, au, ez, cm, eA, eB, eC, eD, bb, J, av, eE, bc, cn, co int32
	var cp, cq, cr, cs, K, aw, V, eF, eG, eH, ct, g, L, W, eI, eJ int32
	var eK, cu, eL, cv, eM, eN, eO, eP, eQ, cw, ax, X, ay, eR, eS, eT int32
	var bd, N, az, eU, be, cx, cy, cz, eV, eW, eX, O, aA, bf, eY, eZ int32
	var cA, e0, e1, e2, cB, cC, P, Y, aB, w, e3, e4, cD, e5, e6, e7 int32
	var e8, e9, fa, fb, bg, aC, fc, cE, fd, fe, ff, fg, bh, Q, aD, fh int32
	var bi, cF, cG, cH, cI, cJ, cK, bj, fi, fj, cL, fk, fl, cM, fm, fn int32
	var fo, fp, fq, fr, fs, ft, fu, fv, aE, aF, aG, aH, fw int32
	_, _, _, _, _, _, _, _, _, _, _ = dr, dS, ea, ef, es, eu, eM, eO, e1, e5, e7
	bk = 0
	cN = m.G0
	d = cN - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bk
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967292 < uint32(aI+-5) {
		goto N
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bl = 0
	aE = bk
	aF = 1
	aG = bl
	aH = bl
d:
	m.StepsLeft = b - 1
	Fn3421(m, aF, aH, 0, aE, aG)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
l:
	m.G0 = d + 64
	m.StepsLeft = b
	return
N:
	bm = l0 + 48
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cP != 10 {
		h = bm
		goto O
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	h = cQ + 8
O:
	aJ = 9
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if cR != 7 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(cS) < 2 {
		goto n
	}
	m.StepsLeft = b - 1
	cT = Fn5221(m, R)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(h))) = cT
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if cV&64 != 0 {
		goto n
	}
	cW = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = cW + -1
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if cX != 7 {
		goto m
	}
n:
	aK = l0 + 64
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cY != 4 {
		goto P
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cZ
Q:
	if aI != 2 {
		goto R
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(h)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+24))
	bt = 0
	aN = c3
S:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aN
	Z = bt
	r = aN
T:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c9 != 4 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn5119(m, Z)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
U:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aO == 0 {
		goto e
	}
	db = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if dc == 1 {
		goto e
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aO)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+27)))
	if de != 0 {
		goto e
	}
	bB = 10170688
	x = 0
	bC = 7
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(l1))) = bB
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bD = 0
	if Z == bD {
		f = bD
		goto W
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Z)))
	f = dg
W:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dh = *(*int32)(unsafe.Add(a, _consts[19]))
	di = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dj = *(*int32)(unsafe.Add(a, _consts[20]))
	aR = dh * 12
	s = di
	af = dj
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aR == 0 {
		goto Y
	}
	dk = *(*int32)(unsafe.Add(a, uint32(af)))
	if dk != c {
		bG = s
		goto Z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if uint32(aS) < uint32(s) {
		goto aa
	}
	bE = s
ab:
	if uint32(aS) < 0 {
		goto ac
	}
	bF = bE
ad:
	bG = bF
Z:
	aR = aR + -12
	s = bG
	af = af + 12
	goto X
a:
	m.StepsLeft = b
	return
m:
	aE = 6
	aF = aJ
	aG = h
	aH = 1
	goto d
P:
	bn = 2
	m.StepsLeft = b - 1
	c0 = Fn3446(m, aK, d+16, bn)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 != 0 {
		goto Q
	}
	aE = 0
	aF = aJ
	aG = aK
	aH = bn
	goto d
R:
	aL = l0 + 80
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch c4 + -1 {
	case 0:
		bo = 0
		bp = 1
		goto o
	default:
	case 3:
		goto ae
	}
	bq = 3
	m.StepsLeft = b - 1
	c6 = Fn3446(m, aL, d+12, bq)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 != 0 {
		goto af
	}
	aE = 1
	aF = aJ
	aG = aL
	aH = bq
	goto d
p:
	if aI == 4 {
		goto ag
	}
	aM = 0
ah:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	bs = *(*int32)(unsafe.Add(a, uint32(c8)+24))
	if br == 0 {
		Z = aM
		r = bs
		goto T
	}
	bt = aM
	aN = bs
	goto S
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bo
	br = bp
	goto p
ae:
	c5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	bo = c5
	bp = 0
	goto o
af:
	br = 0
	goto p
ag:
	aM = l0 + 96
	goto ah
e:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r < ab {
		aP = r
		goto q
	}
	if ab <= -1 {
		goto ai
	}
	ac = ab
aj:
	if -1 < aa {
		goto ak
	}
	aQ = aa + r - ac
al:
	by = 0
	if by < aQ {
		goto am
	}
	bz = by
an:
	m.StepsLeft = b - 1
	bA = Fn5201(m, bz)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bB = bA
	x = bA
	bC = 775
	goto V
q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aP
	ac = aP
	goto aj
ai:
	bu = ab + r
	bv = 0
	if bv < bu {
		goto ao
	}
	bw = bv
ap:
	aP = bw
	goto q
ao:
	bw = bu
	goto ap
ak:
	if uint32(r) < uint32(ac+aa) {
		goto aq
	}
	bx = aa
ar:
	aQ = bx
	goto al
aq:
	bx = r - ac
	goto ar
am:
	bz = aQ
	goto an
Y:
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dl + 1
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if t < ad {
		e = t
		goto r
	}
	if ad <= -1 {
		goto as
	}
	e = ad
r:
	if -1 < ae {
		goto at
	}
	l = t + ae - e
au:
	bL = 0
	if bL < l {
		goto av
	}
	bM = bL
aw:
	bN = 0
	if f == bN {
		bO = bN
		goto ax
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bO = dm
ax:
	m.StepsLeft = b - 1
	Fn5199(m, d+20, bO+bM, 80, 0)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if do&4 == 0 {
		goto ay
	}
	bQ = 0
	y = bP
	k = s
	i = bQ
	z = bQ
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e <= i {
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(dp) <= uint32(z) {
		goto s
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(y+8))))
	if dq == 0 {
		bW = k
		bX = i
		goto t
	}
	m.StepsLeft = b - 1
	dr = Fn5241(m, d+20, y)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if z != k {
		bV = k
		goto u
	}
	if k == i {
		goto f
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if dt == 0 {
		goto f
	}
	du = *(*int32)(unsafe.Add(a, _consts[19]))
	dv = *(*int32)(unsafe.Add(a, _consts[20]))
	aT = du * 12
	ag = dv
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT == 0 {
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dw != c {
		goto v
	}
	bR = ag + 4
	dx = *(*int32)(unsafe.Add(a, uint32(bR)))
	if dx != k {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = i
v:
	aT = aT + -12
	ag = ag + 12
	goto aA
aa:
	bE = aS
	goto ab
ac:
	bF = s
	goto ad
as:
	bH = t + ad
	bI = 0
	if bI < bH {
		goto aB
	}
	bJ = bI
aC:
	e = bJ
	goto r
aB:
	bJ = bH
	goto aC
at:
	if uint32(t) < uint32(e+ae) {
		goto aD
	}
	bK = ae
aE:
	l = bK
	goto au
aD:
	bK = t - e
	goto aE
av:
	bM = t - l
	goto aw
w:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bj
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(d)+30)) = uint8(fi)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(bj)
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	cL = fj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn5253(m, c)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5251(m, d+20)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cM = 0
	m.StepsLeft = b - 1
	Fn5351(m, cM, 8454103, cM)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto l
ay:
	ck = 0
	p = bP
	q = s
	j = ck
	I = ck
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e <= j {
		goto x
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(eq) <= uint32(I) {
		goto x
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if er == 0 {
		cr = q
		cs = j
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(p+20)))
	if cl != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	es = Fn5241(m, d+20, p)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
aI:
	if I != q {
		cq = q
		goto z
	}
	if q == j {
		goto g
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ew == 0 {
		goto g
	}
	ex = *(*int32)(unsafe.Add(a, _consts[19]))
	ey = *(*int32)(unsafe.Add(a, _consts[20]))
	ba = ex * 12
	au = ey
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba == 0 {
		goto g
	}
	ez = *(*int32)(unsafe.Add(a, uint32(au)))
	if ez != c {
		goto A
	}
	cm = au + 4
	eA = *(*int32)(unsafe.Add(a, uint32(cm)))
	if eA != q {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = j
A:
	ba = ba + -12
	au = au + 12
	goto aJ
s:
	bY = l + e
	if x != 0 {
		goto aK
	}
	ai = y
	n = k
	aj = i
	B = z
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l <= aj-e {
		ao = n
		S = i
		T = B
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(dC) <= uint32(B) {
		ao = n
		S = i
		T = B
		goto b
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ai+8))))
	if dD == 0 {
		aZ = n
		a0 = aj
		goto h
	}
	m.StepsLeft = b - 1
	Fn5245(m, c, ai)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bZ = aj + 1
	if B != n {
		aZ = n
		a0 = bZ
		goto h
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if dF == 0 {
		goto B
	}
	dG = *(*int32)(unsafe.Add(a, _consts[19]))
	dH = *(*int32)(unsafe.Add(a, _consts[20]))
	aW = dG * 12
	ak = dH
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW == 0 {
		goto B
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if dI != c {
		goto C
	}
	b0 = ak + 4
	dJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if dJ != n {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = bY
C:
	aW = aW + -12
	ak = ak + 12
	goto aM
t:
	y = y + 16
	k = bW
	i = bX
	z = z + 1
	goto az
u:
	bW = bV
	bX = i + 1
	goto t
f:
	dy = *(*int32)(unsafe.Add(a, _consts[19]))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dA = *(*int32)(unsafe.Add(a, _consts[20]))
	aU = dy * 12
	A = dz
	ah = dA
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU == 0 {
		goto aO
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if dB != c {
		bU = A
		goto aP
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if uint32(aV) < uint32(A) {
		goto aQ
	}
	bS = A
aR:
	if uint32(aV) < uint32(k+1) {
		goto aS
	}
	bT = bS
aT:
	bU = bT
aP:
	aU = aU + -12
	A = bU
	ah = ah + 12
	goto aN
aO:
	bV = A
	goto u
aQ:
	bS = aV
	goto aR
aS:
	bT = A
	goto aT
b:
	if f == 0 {
		cc = S
		goto D
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	G = d5
	ap = S
	a6 = d6
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 == 0 {
		cc = ap
		goto D
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	if d7 == 0 {
		cb = ap
		goto aV
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(G+9))))
	if d8 == 0 {
		goto aW
	}
	ca = *(*int32)(unsafe.Add(a, uint32(G)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = d9 + 1
aW:
	m.StepsLeft = b - 1
	ea = Fn5241(m, d+20, G)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	cb = ap + 1
aV:
	G = G + (d4<<1&8 ^ 24)
	ap = cb
	a6 = a6 + -1
	goto aU
aK:
	u = y
	o = k
	D = i
	E = z
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l <= D-e {
		ao = o
		S = D
		T = E
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(dO) <= uint32(E) {
		ao = o
		S = D
		T = E
		goto b
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	if dP == 0 {
		a4 = o
		a5 = D
		goto i
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(u+9))))
	if dQ == 0 {
		goto aY
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(u)))
	dR = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = dR + 1
aY:
	b5 = D + 1
	m.StepsLeft = b - 1
	dS = Fn5241(m, x, u)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5245(m, c, u)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if E != o {
		a4 = o
		a5 = b5
		goto i
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if dV == 0 {
		goto E
	}
	dW = *(*int32)(unsafe.Add(a, _consts[19]))
	dX = *(*int32)(unsafe.Add(a, _consts[20]))
	a1 = dW * 12
	am = dX
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a1 == 0 {
		goto E
	}
	dY = *(*int32)(unsafe.Add(a, uint32(am)))
	if dY != c {
		goto F
	}
	b6 = am + 4
	dZ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if dZ != o {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = bY
F:
	a1 = a1 + -12
	am = am + 12
	goto aZ
h:
	ai = ai + 16
	n = aZ
	aj = a0
	B = B + 1
	goto aL
B:
	dK = *(*int32)(unsafe.Add(a, _consts[19]))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dM = *(*int32)(unsafe.Add(a, _consts[20]))
	aX = dK * 12
	C = dL
	al = dM
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX == 0 {
		goto a1
	}
	dN = *(*int32)(unsafe.Add(a, uint32(al)))
	if dN != c {
		b3 = C
		goto a2
	}
	aY = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if uint32(aY) < uint32(C) {
		goto a3
	}
	b1 = C
a4:
	if uint32(aY) < uint32(n+1) {
		goto a5
	}
	b2 = b1
a6:
	b3 = b2
a2:
	aX = aX + -12
	C = b3
	al = al + 12
	goto a0
a1:
	aZ = C
	a0 = bZ
	goto h
a3:
	b1 = aY
	goto a4
a5:
	b2 = C
	goto a6
i:
	u = u + 16
	o = a4
	D = a5
	E = E + 1
	goto aX
E:
	d0 = *(*int32)(unsafe.Add(a, _consts[19]))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d2 = *(*int32)(unsafe.Add(a, _consts[20]))
	a2 = d0 * 12
	F = d1
	an = d2
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 == 0 {
		goto a8
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if d3 != c {
		b9 = F
		goto a9
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if uint32(a3) < uint32(F) {
		goto ba
	}
	b7 = F
bb:
	if uint32(a3) < uint32(o+1) {
		goto bc
	}
	b8 = b7
bd:
	b9 = b8
a9:
	a2 = a2 + -12
	F = b9
	an = an + 12
	goto a7
a8:
	a4 = F
	a5 = b5
	goto i
ba:
	b7 = a3
	goto bb
bc:
	b8 = F
	goto bd
D:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = ec + T<<4
	v = ao
	U = cc
	ar = T
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ed) <= uint32(ar) {
		goto w
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aq+8))))
	if ee == 0 {
		ci = v
		cj = U
		goto G
	}
	m.StepsLeft = b - 1
	ef = Fn5241(m, d+20, aq)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ar != v {
		ch = v
		goto H
	}
	if v == U {
		goto j
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if eh == 0 {
		goto j
	}
	ei = *(*int32)(unsafe.Add(a, _consts[19]))
	ej = *(*int32)(unsafe.Add(a, _consts[20]))
	a7 = ei * 12
	as = ej
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a7 == 0 {
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(as)))
	if ek != c {
		goto I
	}
	cd = as + 4
	el = *(*int32)(unsafe.Add(a, uint32(cd)))
	if el != v {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = U
I:
	a7 = a7 + -12
	as = as + 12
	goto bf
G:
	aq = aq + 16
	v = ci
	U = cj
	ar = ar + 1
	goto be
H:
	ci = ch
	cj = U + 1
	goto G
j:
	em = *(*int32)(unsafe.Add(a, _consts[19]))
	en = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eo = *(*int32)(unsafe.Add(a, _consts[20]))
	a8 = em * 12
	H = en
	at = eo
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 == 0 {
		goto bh
	}
	ep = *(*int32)(unsafe.Add(a, uint32(at)))
	if ep != c {
		cg = H
		goto bi
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if uint32(a9) < uint32(H) {
		goto bj
	}
	ce = H
bk:
	if uint32(a9) < uint32(v+1) {
		goto bl
	}
	cf = ce
bm:
	cg = cf
bi:
	a8 = a8 + -12
	H = cg
	at = at + 12
	goto bg
bh:
	ch = H
	goto H
bj:
	ce = a9
	goto bk
bl:
	cf = H
	goto bm
x:
	if x != 0 {
		goto bn
	}
	K = p
	aw = j
	V = I
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l <= aw-e {
		ax = K
		X = j
		ay = V
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(eF) <= uint32(V) {
		ax = K
		X = j
		ay = V
		goto c
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(K+8))))
	if eG == 0 {
		ct = aw
		goto bp
	}
	m.StepsLeft = b - 1
	Fn5246(m, c, K)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	ct = aw + 1
bp:
	K = K + 24
	aw = ct
	V = V + 1
	goto bo
y:
	p = p + 24
	q = cr
	j = cs
	I = I + 1
	goto aG
aH:
	m.StepsLeft = b - 1
	eu = Fn5228(m, d+20, cl, p)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto aI
z:
	cr = cq
	cs = j + 1
	goto y
g:
	eB = *(*int32)(unsafe.Add(a, _consts[19]))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eD = *(*int32)(unsafe.Add(a, _consts[20]))
	bb = eB * 12
	J = eC
	av = eD
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bb == 0 {
		goto br
	}
	eE = *(*int32)(unsafe.Add(a, uint32(av)))
	if eE != c {
		cp = J
		goto bs
	}
	bc = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if uint32(bc) < uint32(J) {
		goto bt
	}
	cn = J
bu:
	if uint32(bc) < uint32(q+1) {
		goto bv
	}
	co = cn
bw:
	cp = co
bs:
	bb = bb + -12
	J = cp
	av = av + 12
	goto bq
br:
	cq = J
	goto z
bt:
	cn = bc
	goto bu
bv:
	co = J
	goto bw
c:
	eR = *(*int32)(unsafe.Add(a, _consts[19]))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eT = *(*int32)(unsafe.Add(a, _consts[20]))
	bd = eR * 12
	N = eS
	az = eT
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bd == 0 {
		goto by
	}
	eU = *(*int32)(unsafe.Add(a, uint32(az)))
	if eU != c {
		cz = N
		goto bz
	}
	be = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if uint32(be) < uint32(N) {
		goto bA
	}
	cx = N
bB:
	if uint32(be) < uint32(q) {
		goto bC
	}
	cy = cx
bD:
	cz = cy
bz:
	bd = bd + -12
	N = cz
	az = az + 12
	goto bx
bn:
	g = p
	L = j
	W = I
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l <= L-e {
		ax = g
		X = L
		ay = W
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(eI) <= uint32(W) {
		ax = g
		X = L
		ay = W
		goto c
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if eJ == 0 {
		cw = L
		goto bF
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	if eK == 0 {
		goto bG
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	eL = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = eL + 1
bG:
	cv = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if cv != 0 {
		goto bH
	}
	m.StepsLeft = b - 1
	eM = Fn5241(m, x, g)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
bI:
	m.StepsLeft = b - 1
	Fn5246(m, c, g)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cw = L + 1
bF:
	g = g + 24
	L = cw
	W = W + 1
	goto bE
bH:
	m.StepsLeft = b - 1
	eO = Fn5228(m, x, cv, g)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto bI
by:
	if f == 0 {
		cC = X
		goto J
	}
	eV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	O = eW
	aA = X
	bf = eX
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf == 0 {
		cC = aA
		goto J
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(O+8))))
	if eY == 0 {
		cB = aA
		goto bK
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(O+9))))
	if eZ == 0 {
		goto bL
	}
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	e0 = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = e0 + 1
bL:
	m.StepsLeft = b - 1
	e1 = Fn5241(m, d+20, O)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cB = aA + 1
bK:
	O = O + (eV<<1&8 ^ 24)
	aA = cB
	bf = bf + -1
	goto bJ
bA:
	cx = be
	goto bB
bC:
	cy = N
	goto bD
J:
	P = ax
	Y = cC
	aB = ay
	w = N
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(e3) <= uint32(aB) {
		goto w
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(P+8))))
	if e4 == 0 {
		cJ = Y
		cK = w
		goto K
	}
	cD = *(*int32)(unsafe.Add(a, uint32(P+20)))
	if cD != 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	e5 = Fn5241(m, d+20, P)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
bO:
	if aB != w {
		cI = w
		goto L
	}
	if w == Y {
		goto k
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if e9 == 0 {
		goto k
	}
	fa = *(*int32)(unsafe.Add(a, _consts[19]))
	fb = *(*int32)(unsafe.Add(a, _consts[20]))
	bg = fa * 12
	aC = fb
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg == 0 {
		goto k
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if fc != c {
		goto M
	}
	cE = aC + 4
	fd = *(*int32)(unsafe.Add(a, uint32(cE)))
	if fd != w {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = Y
M:
	bg = bg + -12
	aC = aC + 12
	goto bP
K:
	P = P + 24
	Y = cJ
	aB = aB + 1
	w = cK
	goto bM
bN:
	m.StepsLeft = b - 1
	e7 = Fn5228(m, d+20, cD, P)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto bO
L:
	cJ = Y + 1
	cK = cI
	goto K
k:
	fe = *(*int32)(unsafe.Add(a, _consts[19]))
	ff = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fg = *(*int32)(unsafe.Add(a, _consts[20]))
	bh = fe * 12
	Q = ff
	aD = fg
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh == 0 {
		goto bR
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if fh != c {
		cH = Q
		goto bS
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	if uint32(bi) < uint32(Q) {
		goto bT
	}
	cF = Q
bU:
	if uint32(bi) < uint32(w+1) {
		goto bV
	}
	cG = cF
bW:
	cH = cG
bS:
	bh = bh + -12
	Q = cH
	aD = aD + 12
	goto bQ
bR:
	cI = Q
	goto L
bT:
	cF = bi
	goto bU
bV:
	cG = Q
	goto bW
aF:
	m.StepsLeft = b - 1
	Fn5251(m, c)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(d)+48))
	fq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fr
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fp
	fs = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fv
	goto l
}
func Fn1466(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cG, c, a5, cH, ax, H, cI, cJ, a6, cK, cL, cM, a7, a8, I, J int32
	var cN, cO, a9, cP, cQ, cR, ba, bb, e, K, cS, cT, bc, cU, cV, cW int32
	var n, L, cX, cY, bd, cZ, c0, be, ay, c1, C, bf, bg, c2, c3, bh int32
	var bi, N, f, O, bj, bk, bl, bm, i, az, bn, bo, aA, aB, P, c4 int32
	var aC, c5, bp, Q, aD, c6, bq, c7, br, R, aE, c8, bs, c9, bt, S int32
	var da, db, bu, dc, dd, de, df, dg, T, aF, aG, bv, u, bw, dh, bx int32
	var v, di, by, bz, U, bA, bB, bC, V, dj, bD, dk, bE, dl, dm, bF int32
	var dn, do, dp, w, bG, dq, dr, ds, dt, D, j, k, l, aH, o, bH int32
	var W, du, dv, dw, bI, p, bJ, bK, bL, bM, dx, dy, x, g, aI, X int32
	var dz, Y, aJ, dA, bN, dB, Z, aK, dC, bO, dD, aa, ab, dE, dF, dG int32
	var dH, E, aL, bP, bQ, bR, bS, bT, aM, ac, bU, bV, bW, bX, aN, aO int32
	var aP, d, aQ, ad, dI, aR, ae, dJ, bY, dK, aS, af, dL, bZ, dM, ag int32
	var ah, dN, dO, dP, dQ, b0, dR, aT, dS, F, aU, ai, b1, b2, b3, aV int32
	var q, aj, aW, ak, dT, aX, al, dU, b4, dV, aY, am, dW, b5, dX, an int32
	var ao, dY, dZ, b6, d0, G, y, d1, b7, r, d2, b8, b9, ca, cb, cc int32
	var cd, d3, ce, d4, ap, d5, d6, cf, d7, d8, d9, cg, z, ea, ch, ci int32
	var cj, ck, cl, aZ, cm, eb, cn, ec, a0, A, ed, co, cp, cq, cr, ee int32
	var cs, h, s, ef, ct, cu, a1, a2, eg, aq, cv, ar, eh, a3, a4, cw int32
	var as, B, ei, cx, cy, ej, cz, t, ek, el, em, en, eo, ep, eq, er int32
	var cA, es, cB, cC, cD, cE, cF, at, au, av, aw, et int32
	_, _ = el, en
	cG = m.G0
	c = cG - 48
	m.G0 = c
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967293 < uint32(a5+-5) {
		goto K
	}
	m.StepsLeft = b - 1
	Fn3420(m, 3, 4)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ax = 0
	at = 1
	au = ax
	av = ax
	aw = ax
f:
	m.StepsLeft = b - 1
	Fn3421(m, at, av, 0, au, aw)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return
K:
	H = l0 + 48
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch cI + -6 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	a6 = 1
	m.StepsLeft = b - 1
	cK = Fn3453(m, H, c+40, a6)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		cE = a6
		cF = H
		goto p
	}
	I = 0
N:
	J = l0 + 64
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch cN + -6 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	a9 = 2
	m.StepsLeft = b - 1
	cP = Fn3453(m, J, c+36, a9)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		cE = a9
		cF = J
		goto p
	}
	e = 0
Q:
	K = l0 + 80
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch cS + -4 {
	case 0:
		goto R
	default:
	case 3:
		goto S
	}
	bc = 3
	m.StepsLeft = b - 1
	cU = Fn3446(m, K, c+32, bc)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU != 0 {
		goto q
	}
	at = 9
	au = 8
	av = bc
	aw = K
	goto f
a:
	m.StepsLeft = b
	return
p:
	at = 9
	au = 26
	av = cE
	aw = cF
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a7
	I = a8
	goto N
L:
	cM = *(*int32)(unsafe.Add(a, uint32(H)))
	a7 = cM
	a8 = 0
	goto r
M:
	cJ = *(*int32)(unsafe.Add(a, uint32(H)))
	a7 = 0
	a8 = cJ
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ba
	e = bb
	goto Q
O:
	cR = *(*int32)(unsafe.Add(a, uint32(J)))
	ba = cR
	bb = 0
	goto s
P:
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	ba = 0
	bb = cO
	goto s
t:
	if a5 == 3 {
		goto u
	}
	L = l0 + 96
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch cX + -1 {
	case 0:
		goto u
	default:
	case 3:
		goto T
	case 6:
		goto U
	}
	bd = 4
	m.StepsLeft = b - 1
	cZ = Fn3446(m, L, c+28, bd)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ != 0 {
		C = 0
		goto g
	}
	be = 9
	at = be
	au = be
	av = bd
	aw = L
	goto f
q:
	n = 0
	goto t
R:
	cW = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cW
	goto q
S:
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	n = cT
	goto t
v:
	m.StepsLeft = b - 1
	dq = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = dq
	ds = *(*int32)(unsafe.Add(a, uint32(I)+20))
	dt = *(*int32)(unsafe.Add(a, uint32(I)+16))
	D = 0
	j = D
	k = D
	l = D
	aH = ds
	o = dt
	bH = D
	W = D
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == 0 {
		goto d
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if du&4 == 0 {
		goto W
	}
	bI = o + 16
	p = bH
	bJ = W + 1
	bK = W
X:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bL == 6 {
		goto Y
	}
	if bL == 0 {
		cB = j
		cC = k
		cD = l
		goto w
	}
	m.StepsLeft = b - 1
	bM = Fn5123(m, o)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	x = bM
	g = bM
Z:
	if n == 0 {
		goto aa
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(aI) < uint32(j) {
		goto ab
	}
	X = aI
ac:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if dz&4 == 0 {
		goto ad
	}
	Y = j
	aJ = j << 4
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == Y {
		goto x
	}
	dA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bN = dA + aJ
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bN+8))))
	if dB != 0 {
		aa = Y
		ab = bN
		goto y
	}
	Y = Y + 1
	aJ = aJ + 16
	goto ae
z:
	m.StepsLeft = b - 1
	Fn3432(m, 3, 8472244, 0)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto d
af:
	m.StepsLeft = b - 1
	Fn3432(m, 4, 8472244, 0)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto d
A:
	f = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if -1 < O {
		goto ag
	}
	bj = f + O
	bk = 0
	if bk < bj {
		goto ah
	}
	bl = bk
ai:
	i = bl
aj:
	az = 0
	bn = N - i + f
	if az < bn {
		goto ak
	}
	bo = az
al:
	if N < 0 {
		goto am
	}
	aA = N
an:
	if uint32(aA) < uint32(f) {
		goto ao
	}
	aB = f
ap:
	if f < aB+i {
		goto aq
	}
	P = aB
ar:
	if e != 0 {
		goto as
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bv = c4
	u = az
	bw = f
at:
	dh = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bx = dh + (bw - P)
	m.StepsLeft = b - 1
	v = Fn5419(m, 1, bx, 24)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bx
	by = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	bz = 16
	U = v + bz
	bA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bB = bA + bz
	if i == by {
		goto au
	}
	base.MemoryCopy(m, U, bB, i)
au:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	V = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if V == 0 {
		goto B
	}
	if V == 0 {
		goto B
	}
	base.MemoryCopy(m, U+i, bC+16, V)
B:
	dj = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bD = dj - (P + i)
	if bD == 0 {
		goto av
	}
	base.MemoryCopy(m, U+i+V, bB+i+P, bD)
av:
	dk = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(U+dk))) = uint8(bE)
	if u == bE {
		goto h
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if dl&64 != 0 {
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(u)))
	bF = dm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	if bF != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, u)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto d
aw:
	if C != 0 {
		goto af
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if C != 0 {
		goto ax
	}
	bh = c3
ay:
	bi = bg
	N = bh
	goto A
az:
	if n != 0 {
		goto z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bi = ay
	N = c2
	goto A
g:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bg == bf {
		w = C
		bG = bf
		goto v
	}
	if n == 0 {
		goto aw
	}
	goto z
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(L)))
	C = c1
	goto g
u:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ay != 0 {
		goto az
	}
	w = 0
	bG = 1
	goto v
T:
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cY
	C = 0
	goto g
ax:
	bh = 0
	goto ay
ag:
	if uint32(O) < uint32(f) {
		goto aA
	}
	bm = f
aB:
	i = bm
	goto aj
ah:
	bl = bj
	goto ai
aA:
	bm = O
	goto aB
ak:
	bo = bn
	goto al
am:
	aA = bo
	goto an
ao:
	aB = aA
	goto ap
aq:
	P = f - i
	goto ar
as:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if c5&4 == 0 {
		goto aC
	}
	bp = 0
	Q = bp
	aD = bp
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC == Q {
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bq = c6 + aD
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bq+8))))
	if c7 != 0 {
		bt = Q
		S = bq
		goto C
	}
	Q = Q + 1
	aD = aD + 16
	goto aD
j:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = T
	bv = T
	u = aF
	bw = aG
	goto at
i:
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[21]))
	T = dg
	aF = df
	aG = f
	goto j
C:
	if uint32(aC) <= uint32(bt) {
		goto i
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if da != 6 {
		goto aE
	}
	db = *(*int32)(unsafe.Add(a, uint32(S)))
	T = db
	aF = 0
	aG = f
	goto j
aC:
	br = 0
	R = br
	aE = br
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC == R {
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bs = c8 + aE
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bs+8))))
	if c9 != 0 {
		bt = R
		S = bs
		goto C
	}
	R = R + 1
	aE = aE + 24
	goto aF
aE:
	m.StepsLeft = b - 1
	bu = Fn5123(m, S)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	T = bu
	aF = bu
	aG = de
	goto j
W:
	dv = *(*int32)(unsafe.Add(a, uint32(o)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bI = o + 24
	p = dv
	bJ = W
	bK = dw
	goto X
w:
	j = cB
	k = cC
	l = cD
	aH = aH + -1
	o = bI
	bH = p
	W = bJ
	goto V
Y:
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	x = 0
	g = dy
	goto Z
k:
	if w == 0 {
		goto aG
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if uint32(aQ) < uint32(l) {
		goto aH
	}
	ad = aQ
aI:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if dI&4 == 0 {
		goto aJ
	}
	aR = l << 4
	ae = l
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == ae {
		goto D
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bY = dJ + aR
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bY+8))))
	if dK != 0 {
		ag = ae
		ah = bY
		goto E
	}
	aR = aR + 16
	ae = ae + 1
	goto aK
x:
	aP = X
	d = 0
	goto k
l:
	aP = aN
	d = aO
	goto k
aa:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if -1 < ac {
		goto aL
	}
	bU = aM + ac
	bV = 0
	if bV < bU {
		goto aM
	}
	bW = bV
aN:
	aN = j
	aO = bW
	goto l
ab:
	X = j
	goto ac
y:
	if uint32(aa) < uint32(aI) {
		goto aO
	}
	aN = aa
	aO = 0
	goto l
ad:
	Z = j
	aK = j * 24
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == Z {
		goto x
	}
	dC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bO = dC + aK
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bO+8))))
	if dD != 0 {
		aa = Z
		ab = bO
		goto y
	}
	Z = Z + 1
	aK = aK + 24
	goto aP
aO:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if dE != 4 {
		goto aQ
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ab)))
	E = dF
aR:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if -1 < E {
		goto aS
	}
	bP = aL + E
	bQ = 0
	if bQ < bP {
		goto aT
	}
	bR = bQ
aU:
	bT = bR
aV:
	aP = aa + 1
	d = bT
	goto k
aQ:
	m.StepsLeft = b - 1
	dG = Fn5109(m, ab, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	E = dG
	goto aR
aS:
	if E < aL {
		goto aW
	}
	bS = aL
aX:
	bT = bS
	goto aV
aT:
	bR = bP
	goto aU
aW:
	bS = E
	goto aX
aL:
	if ac < aM {
		goto aY
	}
	bX = aM
aZ:
	aN = j
	aO = bX
	goto l
aM:
	bW = bU
	goto aN
aY:
	bX = ac
	goto aZ
m:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b1 = ai + (F - d)
	b2 = 0
	if b2 < b1 {
		goto a0
	}
	b3 = b2
a1:
	if F < 0 {
		goto a2
	}
	aV = F
a3:
	if uint32(ai) < uint32(aV+d) {
		goto a4
	}
	q = aV
a5:
	aj = ai - q
	if e == 0 {
		goto a6
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aW) < uint32(k) {
		goto a7
	}
	ak = aW
a8:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if dT&4 == 0 {
		goto a9
	}
	aX = k << 4
	al = k
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == al {
		goto F
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b4 = dU + aX
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b4+8))))
	if dV != 0 {
		an = al
		ao = b4
		goto G
	}
	aX = aX + 16
	al = al + 1
	goto ba
n:
	dS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	F = dS
	aU = aT
	goto m
D:
	aT = ad
	goto n
aG:
	if bG != 0 {
		aT = l
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	F = dR
	aU = l
	goto m
aH:
	ad = l
	goto aI
E:
	if uint32(aQ) <= uint32(ag) {
		aT = ag
		goto n
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if dN != 4 {
		goto bb
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ah)))
	b0 = dO
bc:
	F = b0
	aU = ag + 1
	goto m
aJ:
	aS = l * 24
	af = l
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == af {
		goto D
	}
	dL = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bZ = dL + aS
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+8))))
	if dM != 0 {
		ag = af
		ah = bZ
		goto E
	}
	aS = aS + 24
	af = af + 1
	goto bd
bb:
	m.StepsLeft = b - 1
	dP = Fn5109(m, ah, 0)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	b0 = dP
	goto bc
a0:
	b3 = b1
	goto a1
a2:
	aV = b3
	goto a3
a4:
	q = ai - d
	goto a5
b:
	ef = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(h+ef)+16)) = uint8(ct)
	if p == ct {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(p)+16)))
	if 57 < a1 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if 47 < a1 {
		goto bf
	}
	if a1 != 45 {
		goto e
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if uint32((eg+-58)&255) < 246 {
		goto e
	}
bf:
	aq = p + 16
	cv = c + 44
	ar = 0
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	a3 = base.B2i32(eh == 45)
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(aq+a3))))
	if uint32(a2) < 2 {
		goto bg
	}
	if a4 == 48 {
		t = ar
		goto c
	}
bg:
	cw = a2 - a3
	if 10 < cw {
		t = ar
		goto c
	}
	if a4 < 51 {
		goto bh
	}
	if cw == 10 {
		t = ar
		goto c
	}
bh:
	as = a3 + 1
	B = a4 + -48
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = B
	if a2 != as {
		goto bj
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ei != 45 {
		goto bk
	}
	cx = 0
	if B+-1 < cx {
		t = cx
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0 - B
H:
	t = 1
c:
	if t == 0 {
		goto e
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	el = Fn5242(m, cu, ek, c+8)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
I:
	if x == 0 {
		goto o
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if eq&64 != 0 {
		goto o
	}
	er = *(*int32)(unsafe.Add(a, uint32(x)))
	cA = er + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cA
	if cA != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5416(m, x)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
o:
	cB = aP
	cC = s
	cD = aU
	goto w
J:
	m.StepsLeft = b - 1
	A = Fn5419(m, 1, aj, 24)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aj
	co = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = co
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	cp = 16
	cq = A + cp
	cr = g + cp
	if d == co {
		goto bl
	}
	base.MemoryCopy(m, cq, cr, d)
bl:
	ee = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cs = ee - (q + d)
	if cs == 0 {
		h = A
		s = a0
		goto b
	}
	base.MemoryCopy(m, cq+d, cr+d+q, cs)
	h = A
	s = a0
	goto b
F:
	a0 = ak
	goto J
a6:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	cg = d9 + aj
	m.StepsLeft = b - 1
	z = Fn5419(m, 1, cg, 24)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cg
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ch
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	ci = 16
	cj = g + ci
	ck = z + ci
	if d == ch {
		goto bm
	}
	base.MemoryCopy(m, ck, cj, d)
bm:
	cl = ck + d
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if cm == 0 {
		goto bn
	}
	base.MemoryCopy(m, cl, aZ+16, cm)
bn:
	eb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cn = eb - (q + d)
	if cn == 0 {
		h = z
		s = k
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	base.MemoryCopy(m, cl+ec, cj+d+q, cn)
	h = z
	s = k
	goto b
a7:
	ak = k
	goto a8
G:
	if uint32(aW) <= uint32(an) {
		a0 = an
		goto J
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if dY != 6 {
		goto bo
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	G = dZ
	y = 0
bp:
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b7 = d1 + aj
	m.StepsLeft = b - 1
	r = Fn5419(m, 1, b7, 24)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b7
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b8
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	b9 = 16
	ca = g + b9
	cb = r + b9
	if d == b8 {
		goto bq
	}
	base.MemoryCopy(m, cb, ca, d)
bq:
	cc = cb + d
	cd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if cd == 0 {
		goto br
	}
	base.MemoryCopy(m, cc, G+16, cd)
br:
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ce = d3 - (q + d)
	if ce == 0 {
		goto bs
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	base.MemoryCopy(m, cc+d4, ca+d+q, ce)
bs:
	ap = an + 1
	if y == 0 {
		h = r
		s = ap
		goto b
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if d5&64 != 0 {
		h = r
		s = ap
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(y)))
	cf = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		h = r
		s = ap
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, y)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	h = r
	s = ap
	goto b
a9:
	aY = k * 24
	am = k
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == am {
		goto F
	}
	dW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b5 = dW + aY
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b5+8))))
	if dX != 0 {
		an = am
		ao = b5
		goto G
	}
	aY = aY + 24
	am = am + 1
	goto bt
bo:
	m.StepsLeft = b - 1
	b6 = Fn5123(m, ao)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	G = b6
	y = b6
	goto bp
be:
	m.StepsLeft = b - 1
	Fn3487(m, l1, bK, h)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto I
e:
	m.StepsLeft = b - 1
	en = Fn5226(m, cu, p, c+8)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto I
bj:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aq+as))))
	cz = (ej + -48) & 255
	if 9 < uint32(cz) {
		t = ar
		goto c
	}
	as = as + 1
	B = B*10 + cz
	goto bi
bk:
	cy = 0
	if B < cy {
		t = cy
		goto c
	}
	goto H
	goto H
}
func Fn1547(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, c, aM, aN, d, g, aO, J, aP, aQ, K, aR, aS, L, aT, aU int32
	var aV, N, aW, aX, O, aY, aZ, a0, a1, a2, P, a3, a4, Q, a5, a6 int32
	var a7, a8, a9, e, w, ba, bb, bc, bd, R, be, bf, S, bg, bh, T int32
	var k, x, t, U, bi, bj, bk, V, p, W, X, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, y, bw, Y, bx, by, bz, bA, bB, bC, i int32
	var Z, bD, bE, bF, aa, ab, bG, bH, ac, ad, bI, bJ, l, ae, af, bK int32
	var bL, f, bM, ag, bN, bO, h, bP, ah, ai, aj, z, A, ak, al, am int32
	var B, bQ, an, bR, bS, ao, C, bT, bU, bV, bW, ap, bX, D, bY, bZ int32
	var aq, j, u, E, ar, b0, b1, b2, as, n, at, au, av, aw, q, r int32
	var b3, b4, b5, b6, ax, b7, F, G, b8, ay, s, v, b9, ca, cb, cc int32
	var cd, ce, cf, H, az, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, o, cw, cx, cy, aA, cz, aB, cA, cB, cC, cD int32
	var aC, cE, cF, cG, cH, cI, aD, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var aE, cS, cT, I, cU, cV, aF, aG, cW, cX, aH, aI, cY, aJ, aK, cZ int32
	var c0 int32
	var c1 float64
	var c2 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aM, aP, aR, aT, aW, aZ, a3, a6, a8, ba, be, bm, bo, br, bt, bz
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bB, bG, bK, bT, ca, ce, ch, cj, cl, co, cq, ct, cx, cF, cK, cM
	_, _ = cW, cZ
	aL = m.G0
	c = aL - 400
	m.G0 = c
	if l1 < 2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = l1 + -1
	m.StepsLeft = b - 1
	aM = Fn6835(m, 8515465, c+384)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
n:
	d = l0
	g = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch aO + -1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8:
		goto x
	case 9:
		goto y
	default:
	}
	if g != 0 {
		goto z
	}
	aK = 8581403
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	m.StepsLeft = b - 1
	cZ = Fn6835(m, 8580123, c)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
b:
	m.G0 = c + 400
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
y:
	aH = 1
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	cY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(aH) < uint32(cY) {
		goto B
	}
	aJ = g
C:
	d = aI + 8
	g = aJ
	goto o
x:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	m.StepsLeft = b - 1
	aE = Fn5264(m, 11252012, cR)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto D
	}
	I = 0
E:
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if I != 0 {
		goto F
	}
	aF = 8449684
G:
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = cV
	if g != 0 {
		goto H
	}
	aG = 8581403
I:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = aG
	m.StepsLeft = b - 1
	cW = Fn6835(m, 8580475, c+368)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
w:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+19)))
	if bD&16 == 0 {
		goto J
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if g != 0 {
		goto K
	}
	aa = 8581403
L:
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = aa
	ab = 16
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = bF + ab
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = bE + ab
	m.StepsLeft = b - 1
	bG = Fn6835(m, 8580437, c+352)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
v:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w&64 != 0 {
		goto g
	}
	if w&32 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	ba = Fn2725(m, 8580368, 12)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = a2
	if g != 0 {
		goto N
	}
	P = 8581403
O:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = P
	m.StepsLeft = b - 1
	a3 = Fn6835(m, 8568103, c+96)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	m.StepsLeft = b - 1
	a6 = Fn2725(m, Q+16, a5)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn2725(m, 8580958, 2)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
t:
	c1 = *(*float64)(unsafe.Add(a, uint32(d)))
	if g != 0 {
		goto P
	}
	O = 8581403
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = O
	aY = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aY
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = c1
	m.StepsLeft = b - 1
	aZ = Fn6837(m, 8580578, c+80)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
s:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aV
	if g != 0 {
		goto R
	}
	N = 8581403
S:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = N
	m.StepsLeft = b - 1
	aW = Fn6835(m, 8580567, c+64)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
p:
	if g != 0 {
		goto T
	}
	L = 8581403
U:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	m.StepsLeft = b - 1
	aT = Fn6835(m, 8573297, c+48)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
r:
	if g != 0 {
		goto V
	}
	K = 8581403
W:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	m.StepsLeft = b - 1
	aR = Fn6835(m, 8580504, c+32)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
q:
	if g != 0 {
		goto X
	}
	J = 8581403
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	m.StepsLeft = b - 1
	aP = Fn6835(m, 8580518, c+16)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
X:
	J = 8564927
	goto Y
V:
	K = 8564927
	goto W
T:
	L = 8564927
	goto U
R:
	N = 8564927
	goto S
P:
	O = 8564927
	goto Q
N:
	P = 8564927
	goto O
g:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = bd
	if g != 0 {
		goto Z
	}
	R = 8581403
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = R
	m.StepsLeft = b - 1
	be = Fn6835(m, 8572454, c+160)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	S = l1 + 1
	bg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T = 0
	k = bh
	x = bg
	t = T
	U = T
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto ac
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bi&4 == 0 {
		goto ad
	}
	V = t
	p = U
	W = t + 1
	X = k + 16
ae:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bl == 0 {
		goto af
	}
	if p != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = S
	m.StepsLeft = b - 1
	bm = Fn6835(m, 8579665, c+128)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
ah:
	m.StepsLeft = b - 1
	Fn1547(m, k, l1+2)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
af:
	k = X
	x = x + -1
	t = W
	U = p
	goto ab
M:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w | 32
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bc + 1
	goto g
Z:
	R = 8564927
	goto aa
ac:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y&64 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y & -97
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn5094(m, e)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
e:
	if l1 < 2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l1 + -1
	m.StepsLeft = b - 1
	bz = Fn6835(m, 8515465, c+112)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
aj:
	m.StepsLeft = b - 1
	bB = Fn2725(m, 8571959, 2)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
ad:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	V = bk
	p = bj
	W = t
	X = k + 24
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = S
	m.StepsLeft = b - 1
	bo = Fn6835(m, 8566267, c+144)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	br = Fn2725(m, p+16, bq)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bt = Fn6835(m, 8579676, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto ah
ai:
	if y&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5072(m, e)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto e
J:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+19)))
	if bI&64 == ac {
		l = ac
		goto ak
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	l = i + bJ<<4 + 44
ak:
	if l == 0 {
		goto al
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if ae&32 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae | 32
am:
	m.StepsLeft = b - 1
	f = Fn3173(m, d, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+68))
	m.StepsLeft = b - 1
	h = m.T0[bO].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if uint32(ai) < 1073741824 {
		z = 8581403
		goto an
	}
	if ai&1073741824 != 0 {
		goto ao
	}
	aj = 8569310
ap:
	z = aj
an:
	if g != 0 {
		goto aq
	}
	A = 8581403
ar:
	ak = h + 16
	al = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if f == 0 {
		goto as
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if am&32 == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	B = Fn5215(m, f)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if B != bQ {
		ao = B
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am & -33
	C = B
j:
	*(*int32)(unsafe.Add(a, uint32(c+336))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = A
	m.StepsLeft = b - 1
	bT = Fn6835(m, 8572469, c+320)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bV&64 != 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
k:
	D = l1 + 1
	bY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aq = 0
	j = bZ
	u = aq
	E = bY
	ar = aq
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto av
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if b0&4 == 0 {
		goto aw
	}
	as = u + 1
	n = ar
	at = j + 16
	au = u
ax:
	av = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aw == 12 {
		goto ay
	}
	if aw != 0 {
		s = j
		v = av
		goto f
	}
c:
	j = at
	u = as
	E = E + -1
	ar = n
	goto au
K:
	aa = 8564927
	goto L
az:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = af | 32
	goto am
h:
	m.StepsLeft = b - 1
	bK = Fn2725(m, 8580368, 12)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
al:
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if af&32 == 0 {
		goto az
	}
	goto h
ao:
	aj = 8569131
	goto ap
aq:
	A = 8564927
	goto ar
d:
	if l1 < 2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l1 + -1
	m.StepsLeft = b - 1
	cK = Fn6835(m, 8515465, c+176)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
aA:
	m.StepsLeft = b - 1
	cM = Fn2725(m, 8571959, 2)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if l == 0 {
		goto aB
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = cO & -33
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(c+208))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = A
	m.StepsLeft = b - 1
	cF = Fn6835(m, 8572469, c+192)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if cH&64 != 0 {
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = cI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto d
i:
	C = ao
	goto j
at:
	an = 11252608
	if f == an {
		m.StepsLeft = b - 1
		bR = Fn5215(m, an)
		a = m.M
		b = m.StepsLeft
		C = bR
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ao = bS
	goto i
av:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cC&64 != 0 {
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = cD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5253(m, f)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto d
aw:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	as = u
	n = b1
	at = j + 24
	au = b2
	goto ax
f:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if b9 != 0 {
		goto aC
	}
	if v == 0 {
		goto c
	}
aC:
	if n != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = D
	m.StepsLeft = b - 1
	ca = Fn6835(m, 8579665, c+256)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
aE:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if cv != 0 {
		goto aF
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = c2
	m.StepsLeft = b - 1
	o = Fn4904(m, c+248)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = o + 16
	m.StepsLeft = b - 1
	cx = Fn6835(m, 8580453, c+224)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aA&64 != 0 {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = cz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto c
	}
	if aA&128 == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn7239(m, o)
	a = m.M
	b = m.StepsLeft
	goto c
ay:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if n == 0 {
		s = q
		v = av
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+15)))
	if b3&64 == 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	b4 = Fn125(m, r, q)
	a = m.M
	b = m.StepsLeft
	F = b4
aI:
	if F == 0 {
		goto aJ
	}
	G = F
aK:
	b8 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if b8&33554431 != 0 {
		ay = G
		goto aL
	}
aJ:
	ay = 0
aL:
	s = q
	v = ay
	goto f
aH:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+180))
	ax = *(*int32)(unsafe.Add(a, uint32(b6+(q-r+-32)>>2)))
	if ax != 0 {
		G = ax
		goto aK
	}
	m.StepsLeft = b - 1
	b7 = Fn3233(m, r, q)
	a = m.M
	b = m.StepsLeft
	F = b7
	goto aI
aD:
	m.StepsLeft = b - 1
	cc = Fn4906(m, n, c+392, c+396, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = D
	m.StepsLeft = b - 1
	ce = Fn6835(m, 8519240, c+304)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if H == 0 {
		goto l
	}
	if cc != 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+396))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cg != 42 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = az
	m.StepsLeft = b - 1
	ch = Fn6835(m, 8502097, c+272)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
m:
	cs = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	ct = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, 8579677, 4)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto aE
l:
	m.StepsLeft = b - 1
	cl = Fn6835(m, 8568121, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	co = Fn2725(m, n+16, cn)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cq = Fn6835(m, 8568121, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto m
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = az
	m.StepsLeft = b - 1
	cj = Fn6835(m, 8480567, c+288)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto m
aF:
	m.StepsLeft = b - 1
	Fn1547(m, s, l1+2)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto c
aG:
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto c
aB:
	cP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cP & -33
	goto b
D:
	cS = *(*int32)(unsafe.Add(a, uint32(aE)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	I = cT
	goto E
F:
	aF = I
	goto G
H:
	aG = 8564927
	goto I
B:
	aJ = aH
	goto C
z:
	aK = 8564927
	goto A
}
func Fn1679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var cs, c, bk, bl, ct, bm, cu, bn, H, bo, cv, an, bp, cw, t, bq int32
	var cx, ao, ap, I, cy, cz, aq, br, cA, p, bs, cB, cC, cD, n, ar int32
	var i, f, g, bt, cE, h, J, as, cF, at, au, av, K, cG, bu, aw int32
	var ax, L, cH, bv, bw, ay, N, O, bx, cI, u, by, cJ, az, aA, o int32
	var cK, bz, bA, cL, aB, aC, q, cM, aD, bB, cN, aE, aF, aG, cO, bC int32
	var bD, aH, aI, cP, P, bE, cQ, bF, bG, cR, Q, bH, aJ, bI, aK, bJ int32
	var bK, bL, cS, R, bM, cT, aL, cU, aM, S, aN, aO, aP, T, bN, U int32
	var V, bO, cV, cW, cX, cY, cZ, c0, W, X, v, w, x, c1, bP, bQ int32
	var aQ, bR, c2, bS, aR, aS, aT, c3, c4, y, bT, bU, c5, Y, bV, Z int32
	var c6, c7, z, A, aa, aU, aV, aW, c8, aX, aY, ab, c9, aZ, a0, ac int32
	var da, ad, r, ae, a1, bW, bX, db, a2, a3, a4, dc, bY, bZ, b0, dd int32
	var b1, b2, b3, de, af, ag, j, ah, df, dg, dh, di, dj, dk, dl, B int32
	var b4, dm, ai, s, C, D, E, dn, b5, do, dp, b6, dq, dr, b7, ds int32
	var dt, a5, b8, du, dv, a6, b9, dw, k, ca, a7, dx, cb, a8, a9, aj int32
	var dy, ba, bb, bc, dz, dA, dB, ak, F, bd, be, cc, l, al, dC, dD int32
	var dE, dF, dG, dH, dI, G, cd, dJ, bf, bg, am, dK, ce, cf, cg, ch int32
	var ci, dL, cj, dM, dN, ck, bh, dO, cl, dP, cm, cn, dQ, d, e, co int32
	var cp, cq, bi, bj int32
	var cr, dR, dS int64
	cs = m.G0
	c = cs - 352
	m.G0 = c
	if l3 == 0 {
		goto A
	}
	cr = 0
	*(*int64)(unsafe.Add(b, uint32(l3)+8)) = cr
	*(*int64)(unsafe.Add(b, uint32(l3))) = cr
A:
	if l1 == 0 {
		cq = c
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(c)+268)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+264)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+260)) = l0
	bk = 0
	*(*int32)(unsafe.Add(b, uint32(c)+256)) = bk
	base.MemoryFill(m, c+12, bk, int32(244))
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bl = Fn1677(m, c+260, -1, c+256, c+272)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if bl != 0 {
		e = bl
		goto c
	}
	bm = *(*int32)(unsafe.Add(b, uint32(c)+288))
	cu = *(*int32)(unsafe.Add(b, uint32(c)+276))
	if cu != 1635018093 {
		goto C
	}
	bn = c + 229
	H = bm
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bo = Fn1677(m, c+260, H, c+256, c+292)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if bo != 0 {
		e = bo
		goto c
	}
	an = *(*int32)(unsafe.Add(b, uint32(c)+296))
	if an == 1717924457 {
		goto E
	}
	if an == 1886548073 {
		goto F
	}
	if an != 1836345712 {
		goto G
	}
	bp = 4
	cw = *(*int32)(unsafe.Add(b, uint32(c)+300))
	if cw != 0 {
		goto H
	}
	t = 2
I:
	if uint32(H) < uint32(t) {
		e = bp
		goto c
	}
	m.StepsLeft = a - 1
	bq = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, t)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if bq != 0 {
		goto J
	}
	e = 2
c:
	if uint32(e) < 3 {
		cq = c
		goto q
	}
	co = 3
	if e == co {
		goto K
	}
	cp = co
L:
	bi = cp
	bj = c
r:
	m.G0 = bj + 352
	m.StepsLeft = a
	return bi
q:
	bi = 1
	bj = cq
	goto r
b:
	if l3 == 0 {
		goto s
	}
	if d != 0 {
		goto s
	}
	dR = *(*int64)(unsafe.Add(b, uint32(c)+24))
	*(*int64)(unsafe.Add(b, uint32(l3)+8)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(c)+16))
	*(*int64)(unsafe.Add(b, uint32(l3))) = dS
M:
	bi = 0
	bj = c
	goto r
j:
	d = 4
	goto b
d:
	d = 2
	goto b
N:
	d = 0
	goto b
a:
	m.StepsLeft = a
	return 0
t:
	goto N
C:
	m.StepsLeft = a - 1
	cn = Fn1678(m, c+260, bm)
	b = m.M
	a = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if cn == 0 {
		goto B
	}
	e = cn
	goto c
O:
	dP = int32(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	if dP != 0 {
		goto P
	}
	cm = 4
Q:
	e = cm
	goto c
e:
	dO = *(*int32)(unsafe.Add(b, uint32(c)+292))
	cl = H - dO
	if cl != 0 {
		H = cl
		goto D
	}
	goto O
E:
	dt = *(*int32)(unsafe.Add(b, uint32(c)+308))
	a5 = dt
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	b8 = Fn1677(m, c+260, a5, c+256, c+332)
	b = m.M
	a = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if b8 != 0 {
		bh = b8
		goto u
	}
	dv = *(*int32)(unsafe.Add(b, uint32(c)+336))
	if dv != 1735223652 {
		goto S
	}
	a6 = 4
	b9 = *(*int32)(unsafe.Add(b, uint32(c)+348))
	dw = *(*int32)(unsafe.Add(b, uint32(c)+340))
	if dw != 0 {
		goto T
	}
	k = 2
U:
	ca = k + 2
	if uint32(b9) < uint32(ca) {
		d = a6
		goto b
	}
	m.StepsLeft = a - 1
	a7 = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, ca)
	b = m.M
	a = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if a7 == 0 {
		goto d
	}
	cb = 0
	a8 = a7
	a9 = k
	aj = cb
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a9 != 0 {
		goto W
	}
	ba = a7 + k
	bb = 2
	bc = 0
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bb != 0 {
		goto Y
	}
	dA = int32(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	dB = int32(*(*uint8)(unsafe.Add(b, uint32(c)+33)))
	ak = cb
	F = dB
	bd = k<<1 + 2
	be = dA
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bc == ak {
		cc = be
		goto aa
	}
	if ak != 16 {
		goto ab
	}
	cc = 1
aa:
	*(*uint8)(unsafe.Add(b, uint32(c)+32)) = uint8(cc)
	*(*uint8)(unsafe.Add(b, uint32(c)+33)) = uint8(F)
	l = c + 12
	al = 1
	dC = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if dC == 0 {
		G = al
		goto f
	}
	dD = int32(*(*uint8)(unsafe.Add(b, uint32(l)+119)))
	if dD == 0 {
		G = al
		goto f
	}
	dE = int32(*(*uint8)(unsafe.Add(b, uint32(l)+216)))
	if dE == 0 {
		G = al
		goto f
	}
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(l)+2)))
	m.StepsLeft = a - 1
	dG = Fn1682(m, l, dF, 0)
	b = m.M
	a = m.StepsLeft
	if dG != 0 {
		G = al
		goto f
	}
	dH = int32(*(*uint8)(unsafe.Add(b, uint32(l)+1)))
	if dH == 0 {
		goto ac
	}
	dI = *(*int32)(unsafe.Add(b, uint32(l)+16))
	*(*int32)(unsafe.Add(b, uint32(l)+16)) = dI + 1
ac:
	G = 0
f:
	if G == 0 {
		goto t
	}
ad:
	dN = *(*int32)(unsafe.Add(b, uint32(c)+332))
	ck = a5 - dN
	if ck != 0 {
		a5 = ck
		goto R
	}
	goto e
G:
	dr = *(*int32)(unsafe.Add(b, uint32(c)+308))
	m.StepsLeft = a - 1
	b7 = Fn1678(m, c+260, dr)
	b = m.M
	a = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if b7 != 0 {
		e = b7
		goto c
	}
	goto e
ae:
	*(*uint8)(unsafe.Add(b, uint32(c)+14)) = uint8(I)
	do = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+12)) = uint8(do)
	dp = *(*int32)(unsafe.Add(b, uint32(c)+308))
	m.StepsLeft = a - 1
	b6 = Fn1678(m, c+260, dp-t)
	b = m.M
	a = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if b6 != 0 {
		e = b6
		goto c
	}
	goto e
F:
	cz = *(*int32)(unsafe.Add(b, uint32(c)+308))
	aq = cz
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	br = Fn1677(m, c+260, aq, c+256, c+312)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if br != 0 {
		ai = br
		goto k
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+328))
	bs = *(*int32)(unsafe.Add(b, uint32(c)+316))
	if bs == 1634562153 {
		goto ag
	}
	if bs != 1868787817 {
		goto ah
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(c)+131)))
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(c)+13)))
	n = cC
	ar = p
	i = 1
	f = cB
	g = cD
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bt = Fn1677(m, c+260, ar, c+256, c+332)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if bt == 0 {
		goto aj
	}
	s = bt
	C = n
	D = f
	E = g
g:
	*(*uint8)(unsafe.Add(b, uint32(c)+131)) = uint8(D)
	*(*uint8)(unsafe.Add(b, uint32(c)+32)) = uint8(C)
	*(*uint8)(unsafe.Add(b, uint32(c)+13)) = uint8(E)
	if s != 1 {
		d = s
		goto b
	}
l:
	dn = *(*int32)(unsafe.Add(b, uint32(c)+312))
	b5 = aq - dn
	if b5 != 0 {
		aq = b5
		goto af
	}
	goto e
H:
	t = bp
	goto I
J:
	ao = bq
	ap = t
	I = 0
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ap != 0 {
		goto al
	}
	if uint32(I) <= 255 {
		goto ae
	}
	e = 3
	goto c
al:
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	ao = ao + 1
	ap = ap + -1
	I = I<<8 | cy
	goto ak
k:
	if ai != 1 {
		e = ai
		goto c
	}
	goto e
h:
	*(*uint8)(unsafe.Add(b, uint32(c)+32)) = uint8(ag)
	j = c + 12
	ah = 1
	df = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if df == 0 {
		B = ah
		goto i
	}
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(j)+119)))
	if dg == 0 {
		B = ah
		goto i
	}
	dh = int32(*(*uint8)(unsafe.Add(b, uint32(j)+216)))
	if dh == 0 {
		B = ah
		goto i
	}
	di = int32(*(*uint8)(unsafe.Add(b, uint32(j)+2)))
	m.StepsLeft = a - 1
	dj = Fn1682(m, j, di, 0)
	b = m.M
	a = m.StepsLeft
	if dj != 0 {
		B = ah
		goto i
	}
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(j)+1)))
	if dk == 0 {
		goto am
	}
	dl = *(*int32)(unsafe.Add(b, uint32(j)+16))
	*(*int32)(unsafe.Add(b, uint32(j)+16)) = dl + 1
am:
	B = 0
i:
	if B == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	b4 = Fn1678(m, c+260, p-af)
	b = m.M
	a = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if b4 == 0 {
		goto l
	}
	ai = b4
	goto k
v:
	*(*uint8)(unsafe.Add(b, uint32(c)+66)) = uint8(z)
	af = A
	ag = 1
	goto h
an:
	*(*uint8)(unsafe.Add(b, uint32(c)+66)) = uint8(z)
	af = A
	ag = aU
	goto h
ah:
	m.StepsLeft = a - 1
	b3 = Fn1678(m, c+260, p)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if b3 != 0 {
		ai = b3
		goto k
	}
	goto l
ag:
	bQ = 4
	if uint32(p) < uint32(bQ) {
		d = bQ
		goto b
	}
	aQ = 2
	m.StepsLeft = a - 1
	bR = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, 4)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if bR == 0 {
		d = aQ
		goto b
	}
	bS = 4
	aR = bR
	aS = bS
	aT = 0
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aS != 0 {
		goto ap
	}
	c4 = *(*int32)(unsafe.Add(b, uint32(c)+320))
	if c4 != 0 {
		goto aq
	}
	y = 2
ar:
	bT = 1
	bU = y | bT
	c5 = *(*int32)(unsafe.Add(b, uint32(c)+324))
	Y = c5 & bT
	if Y != 0 {
		goto as
	}
	bV = -129
at:
	Z = Y + 1
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+66)))
	z = c7
	A = bS
	aa = 0
	aU = c6
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aa == aT {
		goto an
	}
	if aa == 32 {
		goto v
	}
	if 31 < uint32(z&255) {
		goto v
	}
	aV = A + bU
	if uint32(p) < uint32(aV) {
		goto j
	}
	m.StepsLeft = a - 1
	aW = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, bU)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if aW == 0 {
		d = aQ
		goto b
	}
	aX = aW
	aY = y
	ab = 0
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aY != 0 {
		goto aw
	}
	aZ = aW + y
	a0 = 1
	ac = 0
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a0 != 0 {
		goto ay
	}
	ad = 0
	r = z
	ae = aV
	a1 = aU
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ac == ad {
		goto aA
	}
	if ad == 32 {
		goto aB
	}
	bW = r & 255
	if 31 < uint32(bW) {
		goto aC
	}
	if uint32(p) < uint32(Y+ae+1) {
		goto j
	}
	m.StepsLeft = a - 1
	bX = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, Z)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if bX == 0 {
		d = aQ
		goto b
	}
	a2 = bX
	a3 = Z
	a4 = 0
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a3 != 0 {
		goto aE
	}
	bY = a4 & bV
	if 255 < uint32(bY) {
		goto w
	}
	if 255 < uint32(ab) {
		goto w
	}
	bZ = 1
	b0 = c + 67 + bW<<(uint(bZ)%32)
	*(*uint8)(unsafe.Add(b, uint32(b0)+1)) = uint8(ab)
	*(*uint8)(unsafe.Add(b, uint32(b0))) = uint8(bY)
	b1 = r + bZ
	b2 = a1
aF:
	ad = ad + 1
	r = b1
	ae = ae + Z
	a1 = b2
	goto az
aG:
	*(*uint8)(unsafe.Add(b, uint32(c)+131)) = uint8(w)
	*(*uint8)(unsafe.Add(b, uint32(c)+32)) = uint8(v)
	*(*uint8)(unsafe.Add(b, uint32(c)+13)) = uint8(x)
	goto l
aj:
	h = *(*int32)(unsafe.Add(b, uint32(c)+348))
	J = *(*int32)(unsafe.Add(b, uint32(c)+336))
	if J == 1127315041 {
		goto aH
	}
	if J == 1131967841 {
		goto aI
	}
	if J == 1769498992 {
		goto aJ
	}
	if J != 1701868393 {
		goto aK
	}
	if uint32(h) < 8 {
		goto j
	}
	m.StepsLeft = a - 1
	as = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, 8)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if as == 0 {
		goto d
	}
	at = 4
	au = as
	av = at
	K = 0
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if av != 0 {
		goto aM
	}
	bu = 4
	aw = as + bu
	ax = bu
	L = 0
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ax != 0 {
		goto aO
	}
	if K == 0 {
		d = at
		goto b
	}
	if L == 0 {
		d = at
		goto b
	}
	bv = 1
	bw = f & 255
	if 7 < uint32(bw) {
		N = bv
		O = f
		goto x
	}
	if 255 < uint32(i) {
		N = bv
		O = f
		goto x
	}
	ay = c + 132 + bw*12
	*(*int32)(unsafe.Add(b, uint32(ay)+8)) = L
	*(*int32)(unsafe.Add(b, uint32(ay)+4)) = K
	*(*uint8)(unsafe.Add(b, uint32(ay))) = uint8(i)
	N = n
	O = f + 1
x:
	m.StepsLeft = a - 1
	bx = Fn1678(m, c+260, h+-8)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if bx != 0 {
		s = bx
		C = N
		D = O
		E = g
		goto g
	}
	v = N
	w = O
	x = g
m:
	c1 = *(*int32)(unsafe.Add(b, uint32(c)+332))
	bP = ar - c1
	if bP != 0 {
		n = v
		ar = bP
		i = i + 1
		f = w
		g = x
		goto ai
	}
	goto aG
n:
	if W != 0 {
		s = W
		C = n
		D = f
		E = X
		goto g
	}
	v = n
	w = f
	x = X
	goto m
aK:
	m.StepsLeft = a - 1
	cZ = Fn1678(m, c+260, h)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	W = cZ
	X = g
	goto n
aI:
	if uint32(h) < 44 {
		goto aP
	}
	m.StepsLeft = a - 1
	aL = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, 44)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if aL == 0 {
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(b, _consts[24])))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if S == 0 {
		U = aM
		V = S
		goto o
	}
	if S != aM&255 {
		U = aM
		V = S
		goto o
	}
	aN = aL + 1
	aO = 8517834
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if T == 0 {
		U = aP
		V = T
		goto o
	}
	bN = 1
	if T == aP&255 {
		aN = aN + bN
		aO = aO + bN
		goto aQ
	}
	U = aP
	V = T
o:
	if V-U&255 != 0 {
		goto aR
	}
	bO = 1
aS:
	m.StepsLeft = a - 1
	cV = Fn1678(m, c+260, h+-44)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	W = cV
	X = bO
	goto n
aH:
	bF = 4
	if uint32(h) < 3 {
		d = bF
		goto b
	}
	m.StepsLeft = a - 1
	bG = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, 3)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if bG == 0 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(bG)+2)))
	if Q&96 == 32 {
		d = bF
		goto b
	}
	bH = 1
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(c)+228)))
	if 7 < uint32(aJ) {
		R = bH
		goto y
	}
	if 255 < uint32(i) {
		R = bH
		goto y
	}
	bI = 3
	aK = bn + aJ*bI
	if Q&16 != 0 {
		goto aT
	}
	bJ = bI
aU:
	*(*uint8)(unsafe.Add(b, uint32(aK)+2)) = uint8(bJ)
	if Q&32 != 0 {
		goto aV
	}
	bK = 10
aW:
	if Q&64 != 0 {
		goto aX
	}
	bL = 8
aY:
	*(*uint8)(unsafe.Add(b, uint32(aK)+1)) = uint8(bL)
	*(*uint8)(unsafe.Add(b, uint32(aK))) = uint8(i)
	cS = aJ + 1
	*(*uint8)(unsafe.Add(b, uint32(c)+228)) = uint8(cS)
	R = n
y:
	m.StepsLeft = a - 1
	bM = Fn1678(m, c+260, h+-3)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if bM == 0 {
		v = R
		w = f
		x = g
		goto m
	}
	s = bM
	C = R
	D = f
	E = g
	goto g
aJ:
	u = 4
	if h == 0 {
		d = u
		goto b
	}
	m.StepsLeft = a - 1
	by = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if by == 0 {
		goto d
	}
	az = by
	aA = 1
	o = 0
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aA != 0 {
		goto a0
	}
	if o == 0 {
		d = u
		goto b
	}
	bz = o + 1
	if uint32(h) < uint32(bz) {
		d = u
		goto b
	}
	m.StepsLeft = a - 1
	bA = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if bA == 0 {
		goto d
	}
	aB = bA
	aC = 1
	q = 0
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aC != 0 {
		goto a2
	}
	if q == 0 {
		d = u
		goto b
	}
	aD = 1
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == aD {
		goto a4
	}
	m.StepsLeft = a - 1
	bB = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if bB == 0 {
		goto d
	}
	aE = bB
	aF = 1
	aG = 0
a5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aF != 0 {
		goto a6
	}
	if aG != q {
		d = u
		goto b
	}
	bC = aD + 1
	if bC != 34 {
		aD = bC
		goto a3
	}
	d = 3
	goto b
aM:
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	au = au + 1
	av = av + -1
	K = K<<8 | cG
	goto aL
aO:
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	aw = aw + 1
	ax = ax + -1
	L = L<<8 | cH
	goto aN
a0:
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	az = az + 1
	aA = aA + -1
	o = o<<8 | cK
	goto aZ
a2:
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	aB = aB + 1
	aC = aC + -1
	q = q<<8 | cM
	goto a1
a4:
	bD = 1
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(c)+228)))
	if 7 < uint32(aH) {
		P = bD
		goto z
	}
	if 255 < uint32(o|i|q) {
		P = bD
		goto z
	}
	aI = bn + aH*3
	*(*uint8)(unsafe.Add(b, uint32(aI)+2)) = uint8(o)
	*(*uint8)(unsafe.Add(b, uint32(aI)+1)) = uint8(q)
	*(*uint8)(unsafe.Add(b, uint32(aI))) = uint8(i)
	cP = aH + 1
	*(*uint8)(unsafe.Add(b, uint32(c)+228)) = uint8(cP)
	P = n
z:
	m.StepsLeft = a - 1
	bE = Fn1678(m, c+260, h-bz)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if bE != 0 {
		s = bE
		C = P
		D = f
		E = g
		goto g
	}
	v = P
	w = f
	x = g
	goto m
a6:
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	aE = aE + 1
	aF = aF + -1
	aG = aG<<8 | cO
	goto a5
aT:
	bJ = 1
	goto aU
aV:
	bK = 12
	goto aW
aX:
	bL = bK
	goto aY
aP:
	m.StepsLeft = a - 1
	cX = Fn1678(m, c+260, h)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	W = cX
	X = g
	goto n
aR:
	bO = g
	goto aS
ap:
	c3 = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	aR = aR + 1
	aS = aS + -1
	aT = aT<<8 | c3
	goto ao
aq:
	y = 4
	goto ar
as:
	bV = -32769
	goto at
aw:
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	aX = aX + 1
	aY = aY + -1
	ab = ab<<8 | c9
	goto av
ay:
	da = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	aZ = aZ + 1
	a0 = a0 + -1
	ac = ac<<8 | da
	goto ax
w:
	b1 = r
	b2 = 1
	goto aF
aC:
	dd = 32
	*(*uint8)(unsafe.Add(b, uint32(c)+66)) = uint8(dd)
	af = ae
	ag = 1
	goto h
aB:
	*(*uint8)(unsafe.Add(b, uint32(c)+66)) = uint8(r)
	af = Y<<5 | y + 33 + A
	ag = 1
	goto h
aA:
	z = r
	A = ac*Z + aV
	aa = aa + 1
	aU = a1
	goto au
aE:
	dc = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	a2 = a2 + 1
	a3 = a3 + -1
	a4 = a4<<8 | dc
	goto aD
u:
	if bh != 1 {
		e = bh
		goto c
	}
	goto e
S:
	dL = *(*int32)(unsafe.Add(b, uint32(c)+348))
	m.StepsLeft = a - 1
	cj = Fn1678(m, c+260, dL)
	b = m.M
	a = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if cj != 0 {
		bh = cj
		goto u
	}
	goto ad
T:
	k = a6
	goto U
W:
	dy = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	a8 = a8 + 1
	a9 = a9 + -1
	aj = aj<<8 | dy
	goto V
Y:
	dz = int32(*(*uint8)(unsafe.Add(b, uint32(ba))))
	ba = ba + 1
	bb = bb + -1
	bc = bc<<8 | dz
	goto X
ab:
	if uint32(b9) < uint32(bd) {
		d = a6
		goto b
	}
	m.StepsLeft = a - 1
	cd = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, k)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if cd == 0 {
		goto d
	}
	bf = cd
	bg = k
	am = 0
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bg != 0 {
		goto a8
	}
	if 255 < uint32(aj) {
		goto p
	}
	if 255 < uint32(am) {
		goto p
	}
	ce = F & 255
	if 15 < uint32(ce) {
		goto p
	}
	cf = 1
	cg = c + 34 + ce<<(uint(cf)%32)
	*(*uint8)(unsafe.Add(b, uint32(cg)+1)) = uint8(aj)
	*(*uint8)(unsafe.Add(b, uint32(cg))) = uint8(am)
	ch = F + cf
	ci = be
a9:
	ak = ak + 1
	F = ch
	bd = bd + k
	be = ci
	goto Z
a8:
	dK = int32(*(*uint8)(unsafe.Add(b, uint32(bf))))
	bf = bf + 1
	bg = bg + -1
	am = am<<8 | dK
	goto a7
p:
	ch = F
	ci = 1
	goto a9
P:
	cm = 3
	goto Q
s:
	if d != 0 {
		e = d
		goto c
	}
	goto M
K:
	cp = 2
	goto L
}
func Fn1693(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cC, c, Z, aU, aV, cD, aa, ab, cE, cF, aW, cG, cH, aX, aY, aZ int32
	var a0, cI, l, cJ, n, cK, E, cL, F, cM, G, cN, ac, o, a1, a2 int32
	var a3, a4, ad, a5, a6, a7, ae, a8, a9, cO, s, ba, cP, bb, af, bc int32
	var cQ, cR, H, cS, t, cT, cU, cV, I, bd, be, cW, cX, cY, cZ, f int32
	var i, c0, h, c1, J, c2, c3, c4, c5, u, c6, c7, c8, bf, bg, c9 int32
	var da, bh, db, dc, K, dd, de, df, dg, L, dh, di, bi, N, bj, bk int32
	var bl, O, dj, dk, dl, dm, P, dn, bm, v, ag, ah, ai, g, aj, do int32
	var bn, bo, Q, bp, bq, w, ak, al, am, an, ao, dp, br, bs, R, bt int32
	var bu, x, ap, aq, ar, as, at, dq, bv, bw, dr, S, bx, by, y, au int32
	var av, aw, ax, ay, ds, bz, bA, T, bB, bC, z, az, aA, aB, aC, aD int32
	var dt, bD, bE, du, U, dv, dw, dx, dy, aE, dz, bF, V, bG, bH, bI int32
	var p, dA, dB, bJ, dC, dD, W, aF, dE, dF, dG, dH, aG, dI, dJ, bK int32
	var bL, dK, aH, bM, bN, dL, dM, dN, dO, dP, dQ, aI, dR, dS, dT, dU int32
	var dV, dW, dX, dY, bO, dZ, aJ, d0, j, d1, d2, d3, d4, d5, d6, A int32
	var d7, bP, d8, d9, bQ, bR, bS, bT, bU, ea, eb, bV, bW, bX, bY, bZ int32
	var b0, b1, B, ec, ed, ee, aK, ef, aL, eg, eh, ei, ej, ek, el, C int32
	var em, en, b2, b3, eo, b4, k, ep, aM, b5, eq, er, b6, es, et, eu int32
	var b7, b8, b9, ca, D, ev, ew, cb, aN, aO, cc, cd, ce, cf, cg, ch int32
	var q, r, ex, ey, ci, cj, ez, eA, eB, eC, ck, cl, eD, eE, eF, eG int32
	var cm, cn, eH, eI, aP, co, eJ, eK, cp, eL, eM, eN, eO, eP, eQ, cq int32
	var eR, cr, eS, cs, ct, X, eT, eU, Y, cu, eV, eW, eX, eY, cv, eZ int32
	var aQ, d, e, e0, e1, e2, e3, e4, e5, e6, aR, e7, e8, aS, e9, fa int32
	var fb, fc, fd, cw, fe, cx, ff, cy, fg, fh, fi, aT, cz, fj, cA, fk int32
	var fl, cB, fm, fn, fo, fp, fq int32
	var fr int64
	_, _, _, _, _ = dX, ej, eN, fb, fp
	cC = m.G0
	c = cC - 64
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aU = -3
	if uint32(aU) < uint32(Z+aU) {
		goto w
	}
	aV = 1
	m.StepsLeft = b - 1
	Fn3420(m, aV, 2)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aa = 0
	aX = aV
	aY = aa
	aZ = aa
	a0 = aa
x:
	m.StepsLeft = b - 1
	Fn3421(m, aX, a0, 0, aY, aZ)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
g:
	m.G0 = c + 64
	m.StepsLeft = b
	return
k:
	if l2 == 0 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = l + 16
	if n&3 == 0 {
		o = n
		goto c
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cK != 0 {
		goto y
	}
	ba = n - n
z:
	if cJ == ba {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8422045, 0)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto g
w:
	ab = l0 + 48
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cE != 6 {
		goto A
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cF
	goto k
a:
	m.StepsLeft = b
	return
A:
	aW = 1
	m.StepsLeft = b - 1
	cG = Fn3453(m, ab, c+12, aW)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != 0 {
		goto k
	}
	aX = 9
	aY = 4
	aZ = ab
	a0 = aW
	goto x
l:
	bb = l0 + 64
	if Z == 1 {
		goto B
	}
	af = bb
C:
	if Z != 2 {
		I = af
		goto m
	}
	m.StepsLeft = b - 1
	bc = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cR != 10 {
		t = af
		goto D
	}
	H = *(*int32)(unsafe.Add(a, uint32(bb)))
	cS = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if cS != 0 {
		goto E
	}
	t = H + 8
D:
	m.StepsLeft = b - 1
	Fn5096(m, t)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	I = t
m:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l2 == 0 {
		goto F
	}
	be = 0
	m.StepsLeft = b - 1
	cW = Fn2969(m, bd+16, 8515694, 24, be, be)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	f = cW
G:
	if f != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
d:
	ba = s - n
	goto z
c:
	a1 = o + -5
	a2 = o + -4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 4
	a4 = a1 + a3
	ad = a2 + a3
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a6 = -2139062144
	if (16843008-a5|a5)&a6 == a6 {
		a1 = a4
		a2 = ad
		goto I
	}
	a7 = a4
	ae = ad
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 1
	a9 = a7 + a8
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cO != 0 {
		a7 = a9
		ae = ae + a8
		goto J
	}
	s = a9
	goto d
y:
	E = l + 17
	if E&3 == 0 {
		o = E
		goto c
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cL == 0 {
		s = E
		goto d
	}
	F = l + 18
	if F&3 == 0 {
		o = F
		goto c
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cM == 0 {
		s = F
		goto d
	}
	G = l + 19
	if G&3 == 0 {
		o = G
		goto c
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cN == 0 {
		s = G
		goto d
	}
	ac = l + 20
	if ac&3 != 0 {
		s = ac
		goto d
	}
	o = ac
	goto c
B:
	af = 0
	goto C
E:
	m.StepsLeft = b - 1
	cU = Fn3551(m, H, bc)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU == -1 {
		goto g
	}
	I = H + 8
	goto m
F:
	m.StepsLeft = b - 1
	cY = Fn583(m, 1, bd)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	f = cY
	goto G
H:
	i = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	h = Fn1689(m, f, c0+16, i)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	switch h {
	case 0:
		goto e
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	case 8:
		goto R
	case 9:
		goto S
	case 10:
		goto n
	default:
	case 13:
		goto T
	case 14:
		goto U
	case 15:
		goto V
	case 16:
		goto W
	case 17:
		goto X
	case 18:
		goto Y
	case 19:
		cp = i
		goto o
	case 20:
		goto Z
	}
	eN = 11246776
	eO = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if eO&4 == 0 {
		goto aa
	}
	eP = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(eP) <= uint32(h) {
		goto p
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[27]))
	cq = eQ + h<<4
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+8)))
	if eR != 0 {
		Y = cq
		goto q
	}
p:
	Y = 0
q:
	if Y == 0 {
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Y)))
	eV = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	m.StepsLeft = b - 1
	eW = m.T0[eV].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(cu)))
	d = eW
	e = eY
b:
	if d == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	e0 = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e0
	e2 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn3485(m, l1, 0, e2)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn3485(m, l1, 1, e4)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3485(m, l1, 2, h)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR == 0 {
		goto ab
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if e7 != 2 {
		goto h
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+16)))
	if e8 != 30832 {
		goto h
	}
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aS == 0 {
		goto ac
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if e9 != 2 {
		goto h
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+16)))
	if fa != 30832 {
		goto h
	}
ac:
	fr = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = fr
	m.StepsLeft = b - 1
	fb = Fn536(m, c+16, 41, 8566053, c)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3488(m, l1, 3, c+16)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
h:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cw == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8414574, 4, cw)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
ad:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cx == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8420272, 8, cx)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
ae:
	if e != 0 {
		cz = e
		goto af
	}
	if 20 < uint32(h) {
		goto ag
	}
	if int32(base.Ui32(int32(2091007))>>(uint(h)%32))&1 != 0 {
		goto ah
	}
ag:
	m.StepsLeft = b - 1
	cy = Fn5264(m, 11246776, h)
	a = m.M
	b = m.StepsLeft
	if cy != 0 {
		goto ai
	}
	aT = 8462229
r:
	cz = aT
af:
	m.StepsLeft = b - 1
	Fn3481(m, l1, 8486224, 4, cz)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cA == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn3480(m, l1, 8405971, 10, cA)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
ak:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cB == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn3480(m, l1, 8405959, 11, cB)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
s:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
am:
	m.StepsLeft = b - 1
	fp = Fn2924(m, f, 3)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto am
i:
	d = 0
	e = aQ
	goto b
T:
	cv = 0
	m.StepsLeft = b - 1
	Fn6840(m, cv, 8, 8507623, cv)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto e
o:
	m.StepsLeft = b - 1
	eL = Fn1699(m, f)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	d = eL
	e = cp
	goto b
Z:
	co = 0
	m.StepsLeft = b - 1
	eJ = Fn2944(m, f, co, co)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ != 0 {
		goto e
	}
	cp = 0
	goto o
Y:
	D = 0
	m.StepsLeft = b - 1
	ev = Fn2930(m, f, c+16, 18)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if ev != 18 {
		d = D
		e = D
		goto b
	}
	cb = 0
	aN = c + 16
	aO = 9205107
	cc = 3
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cd != ce {
		goto ao
	}
	cf = 1
	cg = cc + -1
	if cg != 0 {
		aN = aN + cf
		aO = aO + cf
		cc = cg
		goto an
	}
	ch = cb
ap:
	if ch != 0 {
		d = cb
		e = D
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if q == 32 {
		goto t
	}
	if q == 88 {
		goto t
	}
	if q != 76 {
		d = 0
		e = D
		goto b
	}
t:
	m.StepsLeft = b - 1
	r = Fn5424(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if q == 88 {
		goto aq
	}
	if q == 76 {
		goto ar
	}
	if q != 32 {
		goto as
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	ci = 63
	cj = 8
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ey&ci<<(uint(cj)%32) | ez
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	aP = eA&ci<<(uint(cj)%32) | eB
u:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aP
as:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 8
	d = r
	e = D
	goto b
X:
	C = 0
	m.StepsLeft = b - 1
	em = Fn2930(m, f, c+16, 2)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em != 2 {
		d = C
		e = C
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if b2 != 0 {
		d = 0
		e = C
		goto b
	}
	b3 = 0
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	b4 = b2<<8 | eo
	if b4 == b3 {
		d = b3
		e = C
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn5424(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	aM = b4
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM < 1 {
		goto v
	}
	b5 = 16
	m.StepsLeft = b - 1
	eq = Fn2930(m, f, c+b5, b5)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq != 16 {
		goto v
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	es = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(b6) < uint32(es) {
		goto au
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int32)(unsafe.Add(a, uint32(k))) = et
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b6
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = eu
au:
	aM = aM + -1
	goto at
W:
	m.StepsLeft = b - 1
	ej = Fn1691(m, f, c+16)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = el
	e = i
	goto b
V:
	m.StepsLeft = b - 1
	aK = Fn5424(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	aL = 0
	m.StepsLeft = b - 1
	eg = Fn1690(m, f, c+16, aL)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg != 0 {
		d = aK
		e = aL
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, aK)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	aQ = aL
	goto i
U:
	j = 0
	m.StepsLeft = b - 1
	d1 = Fn2930(m, f, c+16, 8)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 != 8 {
		d = j
		e = j
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d3 == 1296190537 {
		goto f
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if d4 != 541934160 {
		d = 0
		e = j
		goto b
	}
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	d5 = Fn2930(m, f, c+16, 8)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 != 8 {
		aQ = j
		goto i
	}
	A = 0
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	bP = d7 << 24
	if bP < A {
		d = A
		e = j
		goto b
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	bQ = 8
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	bS = d8<<16 | d9<<(uint(bQ)%32) | bP | bR + bR&1
	bT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bU = 16711935
	if base.I32_rotr(bT&bU, bQ)|base.I32_rotr(bT, int32(24))&bU != 1112361028 {
		goto av
	}
	if uint32(bS) < 9 {
		d = A
		e = j
		goto b
	}
	m.StepsLeft = b - 1
	ea = Fn2930(m, f, c+16, 9)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != 9 {
		d = A
		e = j
		goto b
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	bW = 8
	bX = base.I32_extend16_s(bV<<(uint(bW)%32) | int32(uint32(bV)>>(uint(bW)%32)))
	if bX < 1 {
		goto f
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	bZ = 8
	b0 = base.I32_extend16_s(bY<<(uint(bZ)%32) | int32(uint32(bY)>>(uint(bZ)%32)))
	if b0 < 1 {
		goto f
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if 31 < uint32((b1+-1)&255) {
		goto f
	}
	m.StepsLeft = b - 1
	B = Fn5424(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(B))) = bX
	d = B
	e = j
	goto b
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aI = Fn1698(m, f)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dS = Fn2930(m, f, c+16, 4)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != 4 {
		goto j
	}
	if aI == 1 {
		aQ = i
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dU == 1664249962 {
		goto aw
	}
	if aI < 1 {
		goto j
	}
	m.StepsLeft = b - 1
	dV = Fn2944(m, f, aI+-8, 1)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV == 0 {
		goto n
	}
j:
	aJ = 0
	m.StepsLeft = b - 1
	Fn6840(m, aJ, 2, 8465006, aJ)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d = aJ
	e = i
	goto b
S:
	m.StepsLeft = b - 1
	dP = Fn1697(m, f)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	d = dP
	e = i
	goto b
R:
	m.StepsLeft = b - 1
	dN = Fn1696(m, f, 1)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	d = dN
	e = i
	goto b
Q:
	bN = 0
	m.StepsLeft = b - 1
	dL = Fn1696(m, f, bN)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	d = dL
	e = bN
	goto b
P:
	p = 0
	m.StepsLeft = b - 1
	dA = Fn2944(m, f, 11, 1)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		d = p
		e = p
		goto b
	}
	bJ = 16
	m.StepsLeft = b - 1
	dC = Fn2930(m, f, c+bJ, bJ)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC != 16 {
		d = 0
		e = p
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W != 12 {
		goto ax
	}
	m.StepsLeft = b - 1
	aF = Fn5424(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = dF
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = dG
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	aH = aF
	bM = dH
ay:
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = bM
	d = aH
	e = p
	goto b
O:
	U = 0
	m.StepsLeft = b - 1
	dv = Fn2944(m, f, 11, 1)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv != 0 {
		d = U
		e = U
		goto b
	}
	m.StepsLeft = b - 1
	dx = Fn2930(m, f, c+16, 8)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx != 8 {
		d = 0
		e = U
		goto b
	}
	m.StepsLeft = b - 1
	aE = Fn5424(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = 16711935
	bG = 8
	bH = 24
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = base.I32_rotr(bF&V, bG) | base.I32_rotr(bF, bH)&V
	bI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aE))) = base.I32_rotr(bI&V, bG) | base.I32_rotr(bI, bH)&V
	d = aE
	e = U
	goto b
N:
	O = 0
	m.StepsLeft = b - 1
	dj = Fn2944(m, f, 5, 1)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj != 0 {
		d = O
		e = O
		goto b
	}
	m.StepsLeft = b - 1
	dl = Fn2930(m, f, c+16, 32)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != 32 {
		d = 0
		e = O
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn5424(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bm = c + 16
	ag = 0
	ai = 4
	aj = 0
	v = ag
	ah = ai
	g = aj
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 5 == v {
		goto aA
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(v)>>3)))))
	bn = -1
	bo = 1
	ag = v + bo
	ai = ah + bn
	aj = int32(int64(int32(uint32(do)>>(uint((v^bn)&7)%32))&bo<<(uint(ah)%32)) + int64(g))
	v = ag
	ah = ai
	g = aj
	goto az
M:
	K = 0
	m.StepsLeft = b - 1
	dd = Fn2944(m, f, 8, 1)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd != 0 {
		d = K
		e = K
		goto b
	}
	m.StepsLeft = b - 1
	df = Fn2930(m, f, c+16, 9)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if uint32(df) < 9 {
		d = 0
		e = K
		goto b
	}
	m.StepsLeft = b - 1
	L = Fn5424(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = di
	bi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = 16711935
	bj = 8
	bk = 24
	*(*int32)(unsafe.Add(a, uint32(L))) = base.I32_rotr(bi&N, bj) | base.I32_rotr(bi, bk)&N
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = base.I32_rotr(bl&N, bj) | base.I32_rotr(bl, bk)&N
	d = L
	e = K
	goto b
L:
	if I == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	c9 = Fn1694(m, f, I)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	d = c9
	e = i
	goto b
K:
	J = 0
	m.StepsLeft = b - 1
	c2 = Fn2944(m, f, 3, 1)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 != 0 {
		d = J
		e = J
		goto b
	}
	m.StepsLeft = b - 1
	c4 = Fn2930(m, f, c+16, 5)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 != 5 {
		d = 0
		e = J
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn5424(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = 3
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c8
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	bg = 7
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = int32(uint32(base.I32_extend8_s(bf))>>(uint(bg)%32)) & (bf&bg + 1)
	d = u
	e = J
	goto b
aB:
	bh = 0
	m.StepsLeft = b - 1
	db = Fn1694(m, f, bh)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	d = db
	e = bh
	goto b
aA:
	Q = g + 5
	bp = g + Q
	if uint32(bp) < uint32(Q) {
		goto aC
	}
	bq = bp
aD:
	ak = Q
	am = g + -1
	ao = 0
	w = ak
	al = am
	an = ao
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bq != w {
		dp = int32(*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(w)>>3)))))
		br = -1
		bs = 1
		ak = w + bs
		am = al + br
		ao = int32(int64(int32(uint32(dp)>>(uint((w^br)&7)%32))&bs<<(uint(al)%32)) + int64(an))
		w = ak
		al = am
		an = ao
		goto aE
	}
	R = 5
	bt = g + R
	if uint32(bt) < uint32(R) {
		goto aF
	}
	bu = bt
aG:
	ap = R
	ar = g + -1
	at = 0
	x = ap
	aq = ar
	as = at
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bu == x {
		goto aI
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c+16+int32(uint32(x)>>3)))))
	bv = -1
	bw = 1
	ap = x + bw
	ar = aq + bv
	at = int32(int64(int32(uint32(dq)>>(uint((x^bv)&7)%32))&bw<<(uint(aq)%32)) + int64(as))
	x = ap
	aq = ar
	as = at
	goto aH
aC:
	bq = Q
	goto aD
aI:
	dr = base.I32_div_u_s(an-as, int32(20))
	*(*int32)(unsafe.Add(a, uint32(P))) = dr
	S = g*3 + 5
	bx = g + S
	if uint32(bx) < uint32(S) {
		goto aJ
	}
	by = bx
aK:
	au = S
	aw = g + -1
	ay = 0
	y = au
	av = aw
	ax = ay
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if by == y {
		goto aM
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(c+16+int32(uint32(y)>>3)))))
	bz = -1
	bA = 1
	au = y + bA
	aw = av + bz
	ay = int32(int64(int32(uint32(ds)>>(uint((y^bz)&7)%32))&bA<<(uint(av)%32)) + int64(ax))
	y = au
	av = aw
	ax = ay
	goto aL
aF:
	bu = R
	goto aG
aM:
	T = g<<1 + 5
	bB = g + T
	if uint32(bB) < uint32(T) {
		goto aN
	}
	bC = bB
aO:
	az = T
	aB = g + -1
	aD = 0
	z = az
	aA = aB
	aC = aD
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bC == z {
		goto aQ
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c+16+int32(uint32(z)>>3)))))
	bD = -1
	bE = 1
	az = z + bE
	aB = aA + bD
	aD = int32(int64(int32(uint32(dt)>>(uint((z^bD)&7)%32))&bE<<(uint(aA)%32)) + int64(aC))
	z = az
	aA = aB
	aC = aD
	goto aP
aJ:
	by = S
	goto aK
aQ:
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = 0
	du = base.I32_div_u_s(ax-aC, int32(20))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = du
	d = P
	e = O
	goto b
aN:
	bC = T
	goto aO
ax:
	if W < 13 {
		d = 0
		e = p
		goto b
	}
	if uint32(W) < 65 {
		goto aR
	}
	if W&2147483631 != 108 {
		d = 0
		e = p
		goto b
	}
aR:
	m.StepsLeft = b - 1
	aG = Fn5424(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aG))) = dJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bL = bK >> 31
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bK ^ bL - bL
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	aH = aG
	bM = dK
	goto ay
aw:
	m.StepsLeft = b - 1
	dX = Fn2944(m, f, 3, 1)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bO = Fn1697(m, f)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if bO != 0 {
		d = bO
		e = i
		goto b
	}
	goto j
av:
	m.StepsLeft = b - 1
	ed = Fn2944(m, f, bS, 1)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if ed == 0 {
		goto f
	}
	d = A
	e = j
	goto b
v:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b7 != 0 {
		goto aS
	}
	b8 = 256
aT:
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if b9 != 0 {
		goto aU
	}
	ca = 256
aV:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ca
	d = k
	e = C
	goto b
aS:
	b8 = b7
	goto aT
aU:
	ca = b9
	goto aV
ao:
	ch = cd - ce
	goto ap
aq:
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	cm = 16
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = eF | eG<<(uint(cm)%32) + cn
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+31)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	aP = eH | eI<<(uint(cm)%32) + cn
	goto u
ar:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	cl = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = eC | ck&63<<8 + cl
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	aP = int32(uint32(ck)>>6) | eD<<2 | eE&15<<10 + cl
	goto u
aa:
	cr = *(*int32)(unsafe.Add(a, _consts[27]))
	eS = *(*int32)(unsafe.Add(a, _consts[28]))
	cs = cr + (eS|h)<<2
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if ct == -1 {
		goto p
	}
	X = cr + ct
	eT = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if eT != h {
		goto aX
	}
	eU = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if eU == 0 {
		Y = X
		goto q
	}
aX:
	cs = X + 12
	goto aW
ah:
	fi = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[29])))
	aT = fi
	goto r
ai:
	fg = *(*int32)(unsafe.Add(a, uint32(cy)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	aT = fh
	goto r
aj:
	m.StepsLeft = b - 1
	Fn3481(m, l1, 8405971, 10, 8394570)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3481(m, l1, 8405959, 11, 8394570)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn1905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.StepsLeft
	a := m.M
	var bD, i, ab, ac, bE, f, L, N, bF, n, ad, ae, bG, af, ag, bH int32
	var q, ah, bI, bJ, bK, O, ai, aj, bL, ak, al, bM, v, P, bN, A int32
	var B, bO, am, an, ao, ap, bP, c, bQ, r, w, bR, k, aq, s, x int32
	var ar, as, at, bS, Q, bT, au, av, bU, bV, bW, aw, ax, ay, bX, bY int32
	var bZ, az, aA, aB, b0, aC, aD, b1, R, b2, b3, aE, aF, b4, aG, t int32
	var l, aH, b5, aI, aJ, d, aK, aL, e, aM, aN, b6, y, b7, aO, aP int32
	var b8, aQ, b9, aR, aS, ca, aT, cb, C, cc, aU, D, cd, ce, aV, aW int32
	var aX, aY, aZ, a0, cf, S, cg, E, a1, a2, a3, ch, h, a4, ci, F int32
	var cj, a5, T, ck, a6, a7, a8, a9, cl, j, cm, cn, ba, co, cp, cq int32
	var U, bb, cr, bc, bd, cs, z, be, o, G, ct, bf, H, u, bg, bh int32
	var cu, cv, bi, bj, cw, bk, cx, bl, V, bm, W, cy, cz, cA, cB, bn int32
	var cC, cD, bo, cE, cF, I, bp, bq, cG, cH, br, X, bs, Y, bt, bu int32
	var p, cI, cJ, bv, bw, cK, cL, bx, by, cM, cN, bz, Z, bA, aa, bB int32
	var bC, J, K, b int32
	bD = m.G0
	i = bD - 16
	m.G0 = i
	if l1 == 0 {
		goto w
	}
	if l0|l4 != 0 {
		goto x
	}
w:
	ab = 2
	if l3 == 0 {
		b = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = ab
a:
	m.G0 = i + 16
	m.StepsLeft = g
	return b
x:
	if 0 < l2 {
		goto y
	}
	ac = 4
	if l3 == 0 {
		b = ac
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = ac
	goto a
y:
	if l0 == 0 {
		goto z
	}
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bE)
A:
	f = l2 + -1
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N == L {
		q = L
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = bF - N
	if l0 == 0 {
		goto B
	}
	if n < l2 {
		goto C
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ad)
	ae = 4
	if l3 == ad {
		b = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = ae
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto A
h:
	if l1 != 0 {
		goto D
	}
	ai = 0
E:
	if ai != 0 {
		goto F
	}
	j = q
e:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if cm != 0 {
		goto G
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cn == 0 {
		z = j
		goto i
	}
	if l1 != 0 {
		goto H
	}
	bb = 0
I:
	if bb == 0 {
		z = j
		goto i
	}
G:
	if l0 == 0 {
		goto J
	}
	if f <= j {
		goto K
	}
	cr = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+j))) = uint8(cr)
	z = j + 1
i:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if be == 0 {
		W = z
		goto l
	}
	o = be
	G = z
L:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	H = ct - bf
	if l0 == 0 {
		goto M
	}
	u = H + G
	if u < l2 {
		goto N
	}
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bg)
	bh = 4
	if l3 == bg {
		b = bh
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = bh
	goto a
B:
	bH = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = n + bH + 1
	q = L
	goto h
C:
	if n == 0 {
		goto O
	}
	base.MemoryCopy(m, l0, N, n)
O:
	if !(f <= n) {
		bG = 58
		*(*uint8)(unsafe.Add(a, uint32(l0+n))) = uint8(bG)
		q = n + 1
		goto h
	}
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(af)
	ag = 4
	if l3 == af {
		b = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = ag
	goto a
F:
	if l0 == 0 {
		goto P
	}
	aj = q + 2
	if l2 <= aj {
		goto Q
	}
	bL = 12079
	*(*uint16)(unsafe.Add(a, uint32(l0+q))) = uint16(bL)
	v = aj
R:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		c = v
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = bN - P
	if l0 == 0 {
		goto S
	}
	B = A + v
	if l2 <= B {
		goto T
	}
	if A == 0 {
		goto U
	}
	base.MemoryCopy(m, l0+v, P, A)
U:
	if f <= B {
		goto V
	}
	bO = 64
	*(*uint8)(unsafe.Add(a, uint32(l0+B))) = uint8(bO)
	c = B + 1
m:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bQ == 0 {
		goto W
	}
	r = 0
	w = c
X:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if r == 4 {
		h = w
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(bR+r))))
	if 9 < uint32(k) {
		goto Y
	}
	aq = 1
Z:
	if 99 < uint32(k) {
		goto aa
	}
	s = aq
ab:
	if l0 == 0 {
		goto ac
	}
	x = s + w
	if l2 <= x {
		goto ad
	}
	if uint32(k) < 100 {
		goto ae
	}
	ar = 255
	as = k & ar
	at = 10
	bS = base.I32_rem_u_s(as, at)
	Q = 48
	bT = bS | Q
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(bT)
	au = 100
	av = base.I32_div_u_s(as, au)
	bU = av | Q
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(bU)
	bV = base.I32_div_u_s((k-av*au)&ar, at)
	bW = bV | Q
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(bW)
n:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(i+12+s))) = uint8(az)
	if s == az {
		goto af
	}
	base.MemoryCopy(m, l0+w, i+12, s)
af:
	if r != 3 {
		goto ag
	}
	R = x
o:
	r = r + 1
	w = R
	goto X
D:
	ah = 1
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bI != 0 {
		O = ah
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bJ != 0 {
		O = ah
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	O = base.B2i32(bK != 0)
p:
	ai = O
	goto E
P:
	bM = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bM + 2
	v = q
	goto R
Q:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ak)
	al = 4
	if l3 == ak {
		b = al
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = al
	goto a
S:
	bP = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = A + bP + 1
	c = v
	goto m
V:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ao)
	ap = 4
	if l3 == ao {
		b = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = ap
	goto a
T:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(am)
	an = 4
	if l3 == am {
		b = an
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = an
	goto a
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if a4 == 0 {
		j = h
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	F = ci - a4
	if l0 == 0 {
		goto ah
	}
	if f <= h {
		goto ai
	}
	cj = 58
	*(*uint8)(unsafe.Add(a, uint32(l0+h))) = uint8(cj)
	a5 = h + 1
	T = F + a5
	if l2 <= T {
		goto aj
	}
	if F == 0 {
		j = T
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	base.MemoryCopy(m, l0+a5, ck, F)
	j = T
	goto e
W:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if b2 == 0 {
		goto ak
	}
	if l0 == 0 {
		goto al
	}
	if f <= c {
		goto am
	}
	b3 = 91
	*(*uint8)(unsafe.Add(a, uint32(l0+c))) = uint8(b3)
	aG = c + 1
an:
	t = 0
	l = aG
ao:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if t == 16 {
		goto ap
	}
	if l0 == 0 {
		goto aq
	}
	aH = l + 2
	if l2 <= aH {
		goto ar
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b5+t))))
	switch int32(uint32(aI) >> 4) {
	case 0:
		aJ = 48
		goto as
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	case 6:
		goto ay
	case 7:
		goto az
	case 8:
		goto aA
	case 9:
		goto aB
	case 10:
		goto aC
	case 11:
		goto aD
	case 12:
		goto aE
	case 13:
		goto aF
	case 14:
		goto aG
	default:
	}
	aJ = 102
as:
	d = aJ
b:
	aK = l0 + l
	switch aI & 15 {
	case 0:
		aL = 48
		goto aH
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	case 4:
		goto aL
	case 5:
		goto aM
	case 6:
		goto aN
	case 7:
		goto aO
	case 8:
		goto aP
	case 9:
		goto aQ
	case 10:
		goto aR
	case 11:
		goto aS
	case 12:
		goto aT
	case 13:
		goto aU
	case 14:
		goto aV
	default:
	}
	aL = 102
aH:
	e = aL
c:
	*(*uint8)(unsafe.Add(a, uint32(aK)+1)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(d)
	y = aH
aW:
	if t == 15 {
		goto j
	}
	if t&1 == 0 {
		goto j
	}
	if l0 == 0 {
		goto aX
	}
	if f <= y {
		goto aY
	}
	b7 = 58
	*(*uint8)(unsafe.Add(a, uint32(l0+y))) = uint8(b7)
	aQ = y + 1
aZ:
	t = t + 1
	l = aQ
	goto ao
Y:
	aq = 2
	goto Z
aa:
	s = 3
	goto ab
ac:
	b1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = s + base.B2i32(r != 3) + b1
	R = w
	goto o
ag:
	if f <= x {
		goto a0
	}
	b0 = 46
	*(*uint8)(unsafe.Add(a, uint32(l0+x))) = uint8(b0)
	R = x + 1
	goto o
ad:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aA)
	aB = 4
	if l3 == aA {
		b = aB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = aB
	goto a
ae:
	if !(uint32(k) < 10) {
		aw = 10
		ax = base.I32_div_u_s(k&255, aw)
		ay = 48
		bX = ax | ay
		*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(bX)
		bY = k - ax*aw | ay
		*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(bY)
		goto n
	}
	bZ = k | 48
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(bZ)
	goto n
a0:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aC)
	aD = 4
	if l3 == aC {
		b = aD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = aD
	goto a
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aT == 0 {
		goto a1
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = cb - aT
	if l0 == 0 {
		goto a2
	}
	if f <= c {
		goto a3
	}
	cc = 91
	*(*uint8)(unsafe.Add(a, uint32(l0+c))) = uint8(cc)
	aU = c + 1
	D = C + aU
	if l2 <= D {
		goto a4
	}
	if C == 0 {
		goto a5
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	base.MemoryCopy(m, l0+aU, cd, C)
a5:
	if f <= D {
		goto a6
	}
	ce = 93
	*(*uint8)(unsafe.Add(a, uint32(l0+D))) = uint8(ce)
	h = D + 1
	goto d
al:
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = b4 + 1
	aG = c
	goto an
am:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aE)
	aF = 4
	if l3 == aE {
		b = aF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = aF
	goto a
ap:
	if l0 == 0 {
		goto a7
	}
	if f <= l {
		goto a8
	}
	b9 = 93
	*(*uint8)(unsafe.Add(a, uint32(l0+l))) = uint8(b9)
	h = l + 1
	goto d
aq:
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = b6 + 2
	y = l
	goto aW
ar:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aM)
	aN = 4
	if l3 == aM {
		b = aN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = aN
	goto a
aG:
	d = 101
	goto b
aF:
	d = 100
	goto b
aE:
	d = 99
	goto b
aD:
	d = 98
	goto b
aC:
	d = 97
	goto b
aB:
	d = 57
	goto b
aA:
	d = 56
	goto b
az:
	d = 55
	goto b
ay:
	d = 54
	goto b
ax:
	d = 53
	goto b
aw:
	d = 52
	goto b
av:
	d = 51
	goto b
au:
	d = 50
	goto b
at:
	d = 49
	goto b
aV:
	e = 101
	goto c
aU:
	e = 100
	goto c
aT:
	e = 99
	goto c
aS:
	e = 98
	goto c
aR:
	e = 97
	goto c
aQ:
	e = 57
	goto c
aP:
	e = 56
	goto c
aO:
	e = 55
	goto c
aN:
	e = 54
	goto c
aM:
	e = 53
	goto c
aL:
	e = 52
	goto c
aK:
	e = 51
	goto c
aJ:
	e = 50
	goto c
aI:
	e = 49
	goto c
j:
	aQ = y
	goto aZ
aX:
	b8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = b8 + 1
	goto j
aY:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aO)
	aP = 4
	if l3 == aO {
		b = aP
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = aP
	goto a
a7:
	ca = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ca + 1
	h = l
	goto d
a8:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aR)
	aS = 4
	if l3 == aR {
		b = aS
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = aS
	goto a
a1:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if S == 0 {
		h = c
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	E = cg - S
	if l0 == 0 {
		goto a9
	}
	a1 = E + c
	if l2 <= a1 {
		goto ba
	}
	if E == 0 {
		goto bb
	}
	base.MemoryCopy(m, l0+c, S, E)
bb:
	h = a1
	goto d
a2:
	cf = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = C + cf + 2
	h = c
	goto d
a6:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aZ)
	a0 = 4
	if l3 == aZ {
		b = a0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = a0
	goto a
a4:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aX)
	aY = 4
	if l3 == aX {
		b = aY
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = aY
	goto a
a3:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aV)
	aW = 4
	if l3 == aV {
		b = aW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = aW
	goto a
a9:
	ch = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ch + E
	h = c
	goto d
ba:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a2)
	a3 = 4
	if l3 == a2 {
		b = a3
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = a3
	goto a
ah:
	cl = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = F + cl + 1
	j = h
	goto e
aj:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a8)
	a9 = 4
	if l3 == a8 {
		b = a9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = a9
	goto a
ai:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a6)
	a7 = 4
	if l3 == a6 {
		b = a7
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = a7
	goto a
H:
	ba = 1
	co = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if co != 0 {
		U = ba
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if cp != 0 {
		U = ba
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	U = base.B2i32(cq != 0)
q:
	bb = U
	goto I
J:
	cs = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = cs + 1
	z = j
	goto i
K:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bc)
	bd = 4
	if l3 == bc {
		b = bd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = bd
	goto a
f:
	b = 0
	goto a
k:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+J))) = uint8(K)
	if l3 == K {
		b = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = J + 1
	b = K
	goto a
bc:
	if l0 == 0 {
		goto f
	}
	J = p
	goto k
bd:
	if p < f {
		goto be
	}
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bx)
	by = 4
	if l3 == bx {
		b = by
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = by
	goto a
r:
	bw = bv + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = bw
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l4))) = cK - cL + bw
	goto f
s:
	cJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	bv = cJ
	goto r
g:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if cI == 0 {
		goto bc
	}
	if l0 != 0 {
		goto bd
	}
	goto s
t:
	if I < f {
		goto bf
	}
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bp)
	bq = 4
	if l3 == bp {
		b = bq
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = bq
	goto a
bg:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if cF != 0 {
		goto s
	}
	goto f
u:
	cB = *(*int32)(unsafe.Add(a, uint32(l4)))
	bn = cB + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = bn
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bo = cC - cD + bn
	*(*int32)(unsafe.Add(a, uint32(l4))) = bo
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if cE == 0 {
		goto f
	}
	bv = bo
	goto r
bh:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if cA == 0 {
		goto bg
	}
	goto u
bi:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if cz != 0 {
		I = u
		goto t
	}
	p = u
	goto g
l:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if cy != 0 {
		goto bj
	}
	p = W
	goto g
bk:
	W = V
	goto l
v:
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bm != 0 {
		o = bm
		G = V
		goto L
	}
	goto bk
M:
	cw = *(*int32)(unsafe.Add(a, uint32(l4)))
	bk = cw + H
	*(*int32)(unsafe.Add(a, uint32(l4))) = bk
	cx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cx == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = bk + 1
	bl = o + 8
	V = G
	goto v
N:
	if H == 0 {
		goto bl
	}
	base.MemoryCopy(m, l0+G, bf, H)
bl:
	cu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cu == 0 {
		goto bi
	}
	if !(f <= u) {
		cv = 47
		*(*uint8)(unsafe.Add(a, uint32(l0+u))) = uint8(cv)
		bl = o + 8
		V = u + 1
		goto v
	}
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bi)
	bj = 4
	if l3 == bi {
		b = bj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = bj
	goto a
bj:
	if l0 == 0 {
		goto u
	}
	I = W
	goto t
bf:
	cG = 63
	*(*uint8)(unsafe.Add(a, uint32(l0+I))) = uint8(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	X = cH - br
	bs = I + 1
	Y = X + bs
	if l2 <= Y {
		goto bm
	}
	if X == 0 {
		p = Y
		goto g
	}
	base.MemoryCopy(m, l0+bs, br, X)
	p = Y
	goto g
bm:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bt)
	bu = 4
	if l3 == bt {
		b = bu
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = bu
	goto a
be:
	cM = 35
	*(*uint8)(unsafe.Add(a, uint32(l0+p))) = uint8(cM)
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	Z = cN - bz
	bA = p + 1
	aa = Z + bA
	if l2 <= aa {
		goto bn
	}
	if Z == 0 {
		J = aa
		goto k
	}
	base.MemoryCopy(m, l0+bA, bz, Z)
	J = aa
	goto k
bn:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bB)
	bC = 4
	if l3 == bB {
		b = bC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = bC
	goto a
}
func Fn2551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bQ, c, bR, az, bS, bT, aA, n, o, aB, p, aC, q, bU, bV, B int32
	var C, e, aD, r, bW, bX, bY, aE, d, aF, j, aG, aH, bZ, s, aI int32
	var D, aJ, b0, b1, b2, b3, b4, aK, aL, b5, b6, aM, aN, b7, f, aO int32
	var b8, b9, ca, aP, aQ, cb, cc, cd, ce, h, cf, cg, ch, ci, cj, ck int32
	var cl, aR, cm, g, cn, co, E, k, cp, aS, F, G, aT, aU, cq, aV int32
	var cr, cs, ct, cu, cv, cw, cx, aW, cy, cz, cA, cB, t, cC, cD, H int32
	var aX, I, cE, cF, aY, cG, cH, cI, cJ, cK, aZ, J, K, a0, cL, a1 int32
	var cM, cN, a2, L, a3, N, O, cO, cP, a4, cQ, a5, a6, cR, u, P int32
	var a7, Q, cS, R, cT, a8, cU, a9, ba, bb, cV, cW, S, bc, T, cX int32
	var U, cY, bd, cZ, be, bf, bg, c0, bh, v, V, bi, bj, c1, W, c2 int32
	var c3, w, bk, X, bl, bm, c4, Y, x, Z, bn, aa, c5, ab, c6, bo int32
	var c7, bp, bq, br, c8, ac, bs, ad, c9, ae, da, bt, db, bu, bv, bw int32
	var bx, dc, dd, de, df, af, dg, ag, dh, ah, di, dj, ai, by, dk, dl int32
	var i, dm, aj, bz, y, ak, bA, bB, dn, al, do, dp, z, bC, am, bD int32
	var bE, dq, an, A, ao, bF, ap, dr, aq, ds, bG, dt, bH, bI, bJ, du int32
	var l, dv, dw, dx, bK, dy, ar, dz, as, dA, at, dB, dC, au, bL, dD int32
	var dE, av, dF, aw, dG, ax, dH, dI, ay, bM, dJ, dK, bN, bO, dL, dM int32
	var dN, bP, dO, dP int32
	var dQ float64
	_, _ = b5, dc
	bQ = m.G0
	c = bQ - 64
	m.G0 = c
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bR&32 != 0 {
		goto d
	}
	if l6 != 0 {
		n = l6
		goto h
	}
	az = *(*int32)(unsafe.Add(a, _consts[30]))
	bS = *(*int32)(unsafe.Add(a, _consts[31]))
	bT = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if bT != 0 {
		goto i
	}
	aA = bS
j:
	n = aA
h:
	o = 0
	aB = 16
	p = l4 + aB
	aC = c + 62
	q = c + 63
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = base.B2i32(l7 == 2)
	C = bU
	e = bV
	aD = o
	r = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bW&4 == 0 {
		goto l
	}
	aE = e + 16
	d = aD
	aF = r + 1
	j = r
m:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aG == 12 {
		goto n
	}
	if aG == 0 {
		goto b
	}
	s = e
	aI = 1
o:
	if d == 0 {
		goto p
	}
	D = d + 16
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aJ
	if l5 == 0 {
		aK = aJ
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.StepsLeft = b - 1
	b1 = Fn3124(m, b0, d, aI)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto b
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if b3 == 0 {
		goto r
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = b4
q:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
e:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aM != 10 {
		f = s
		aO = aM
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+16)))
	f = aN + 8
	aO = b7
s:
	switch aO&255 + -1 {
	case 0, 8:
		goto b
	default:
	case 6:
		goto f
	case 7:
		goto t
	}
u:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L == 0 {
		goto v
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = a3 + N
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(O) < uint32(cO) {
		a5 = L
		a6 = a3
		goto w
	}
	m.StepsLeft = b - 1
	Fn5447(m, l1, O)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = a4
	a6 = cQ
w:
	if N == 0 {
		goto x
	}
	base.MemoryCopy(m, a5+a6+16, n+aB, N)
x:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = O
v:
	if l4 == 0 {
		goto y
	}
	u = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P == 0 {
		R = u
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = a7 + u
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(Q) < uint32(cS) {
		a9 = Q
		ba = a7
		bb = P
		goto A
	}
	R = Q
z:
	m.StepsLeft = b - 1
	Fn5447(m, l1, R)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = R
	ba = cU
	bb = a8
A:
	if u == 0 {
		goto B
	}
	base.MemoryCopy(m, bb+ba+16, p, u)
B:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = a9
y:
	if a2 == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn284(m, l1, a2, cN, B)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
D:
	if l4 == 0 {
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac != 0 {
		goto F
	}
	ae = 3
G:
	m.StepsLeft = b - 1
	Fn5447(m, l1, ae)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	db = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = bt
	bv = ae
	bw = db
H:
	bx = bu + bw
	dc = 0
	dd = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	*(*uint8)(unsafe.Add(a, uint32(bx)+18)) = uint8(dd)
	de = int32(*(*uint16)(unsafe.Add(a, _consts[33])))
	*(*uint16)(unsafe.Add(a, uint32(bx)+16)) = uint16(de)
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = bv
E:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if af != 0 {
		goto I
	}
	ah = 1
J:
	m.StepsLeft = b - 1
	Fn5447(m, l1, ah)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = ah
	by = dj
K:
	dk = 61
	*(*uint8)(unsafe.Add(a, uint32(by+ai+15))) = uint8(dk)
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = ai
	i = f
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch dm + -2 {
	default:
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto R
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar != 0 {
		goto S
	}
	at = 1
T:
	m.StepsLeft = b - 1
	Fn5447(m, l1, at)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = at
	bL = dC
U:
	dD = 48
	*(*uint8)(unsafe.Add(a, uint32(bL+au+15))) = uint8(dD)
	dE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = au
b:
	C = C + -1
	e = aE
	aD = d
	r = aF
	goto k
d:
	m.G0 = c + 64
	m.StepsLeft = b
	return
i:
	aA = az
	goto j
l:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aE = e + 24
	d = bX
	aF = r
	j = bY
	goto m
n:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+8)))
	if bZ == 0 {
		goto b
	}
	s = aH
	aI = 0
	goto o
r:
	m.StepsLeft = b - 1
	b5 = Fn4906(m, d, c+32, c+28, c+24)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto e
p:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aL
	goto e
a:
	m.StepsLeft = b
	return
f:
	if d == 0 {
		goto V
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l7 != 2 {
		goto W
	}
	m.StepsLeft = b - 1
	cb = Fn283(m, aQ, aP)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	h = cb
X:
	if l4 == 0 {
		goto Y
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	ch = Fn5301(m, p, cf, h+16, cg, 8534060, 6)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aR = ch
Z:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	H = aR
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aX&64 != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX | 32
ab:
	I = 0
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch cE + -7 {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
		J = I
		K = I
	}
g:
	a0 = 0
	m.StepsLeft = b - 1
	Fn2551(m, J, l1, a0, a0, H, K, n, l7)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a1&64 != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a1 & -97
ae:
	m.StepsLeft = b - 1
	Fn5416(m, H)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
t:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+19)))
	if ca&16 != 0 {
		goto u
	}
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	m.StepsLeft = b - 1
	g = Fn5312(m, c+32, 0, 8513758, c+16)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if base.B2i32(l2 != o)&base.B2i32(l4 != o) == 0 {
		goto af
	}
	co = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	E = l3 + 6 + g + co
	m.StepsLeft = b - 1
	k = Fn5415(m, E&-8+24)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = E
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	F = k + 16
	G = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if G == aS {
		goto ag
	}
	base.MemoryCopy(m, F, p, G)
ag:
	aT = F + G
	if l3 == 0 {
		goto ah
	}
	base.MemoryCopy(m, aT, l2, l3)
ah:
	aU = aT + l3
	if g == 0 {
		goto ai
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, aU, cq, g)
ai:
	aV = aU + g
	cr = 0
	cs = int32(*(*uint16)(unsafe.Add(a, _consts[34])))
	*(*uint16)(unsafe.Add(a, uint32(aV)+4)) = uint16(cs)
	ct = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ct
	*(*uint8)(unsafe.Add(a, uint32(F+E))) = uint8(cr)
	t = k
c:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn5416(m, cC)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	H = t
	goto aa
W:
	m.StepsLeft = b - 1
	cd = Fn276(m, aQ, aP)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	h = cd
	goto X
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	ck = Fn5300(m, h+16, cj, 8534063, 3)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aR = ck
	goto Z
af:
	if l4 == 0 {
		goto aj
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	cw = Fn5301(m, p, cu, cv, g, 8534060, 6)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	t = cw
	goto c
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if l2 == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	cy = Fn5301(m, l2, l3, aW, g, 8534063, 3)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	t = cy
	goto c
ak:
	m.StepsLeft = b - 1
	cA = Fn5300(m, aW, g, 8534063, 3)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	t = cA
	goto c
ad:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	cG = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+56))
	m.StepsLeft = b - 1
	cI = m.T0[cH].(func(*base.Module, int32) int32)(m, aY)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if cK&255 == 8 {
		goto al
	}
	aZ = 0
am:
	J = cI
	K = aZ
	goto g
ac:
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	J = cF
	K = I
	goto g
al:
	aZ = f
	goto am
C:
	if l2 == 0 {
		goto an
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S == 0 {
		U = l3
		goto ao
	}
	bc = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = bc + l3
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(T) < uint32(cX) {
		be = T
		bf = S
		bg = bc
		goto ap
	}
	U = T
ao:
	m.StepsLeft = b - 1
	Fn5447(m, l1, U)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	be = U
	bf = bd
	bg = cZ
ap:
	if l3 == 0 {
		goto aq
	}
	base.MemoryCopy(m, bf+bg+16, l2, l3)
aq:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = be
an:
	if -1 < j {
		goto ar
	}
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(bh)
	v = bh - j
	V = aC
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 10
	bj = base.I32_div_u_s(v, bi)
	c1 = v - bj*bi | 48
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(c1)
	W = V + -1
	if 9 < uint32(v) {
		v = bj
		V = W
		goto as
	}
	c2 = 45
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(c2)
	Y = W
at:
	x = q - Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Z == 0 {
		ab = x
		goto au
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = bn + x
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aa) < uint32(c5) {
		bp = aa
		bq = Z
		br = bn
		goto av
	}
	ab = aa
au:
	m.StepsLeft = b - 1
	Fn5447(m, l1, ab)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = ab
	bq = bo
	br = c7
av:
	if x == 0 {
		goto aw
	}
	base.MemoryCopy(m, bq+br+16, Y, x)
aw:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = bp
	goto D
ar:
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(c3)
	w = j
	bk = q
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = bk + -1
	bl = 10
	bm = base.I32_div_u_s(w, bl)
	c4 = w - bm*bl | 48
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(c4)
	if 9 < uint32(w) {
		w = bm
		bk = X
		goto ax
	}
	Y = X
	goto at
F:
	bs = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = bs + 3
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ad) < uint32(c9) {
		bu = ac
		bv = ad
		bw = bs
		goto H
	}
	ae = ad
	goto G
I:
	dg = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = dg + 1
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ag) < uint32(dh) {
		ai = ag
		by = af
		goto K
	}
	ah = ag
	goto J
P:
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	dO = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	m.StepsLeft = b - 1
	Fn284(m, l1, bP+16, dO, B)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto b
Q:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	dM = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = dM + 16
	m.StepsLeft = b - 1
	Fn5355(m, 8472718, c)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto b
R:
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(bO)+304))
	if dL != 0 {
		i = bN + 48
		goto L
	}
	goto ay
M:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if av != 0 {
		goto az
	}
	ax = 1
aA:
	m.StepsLeft = b - 1
	Fn5447(m, l1, ax)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = ax
	bM = dI
aB:
	dJ = 49
	*(*uint8)(unsafe.Add(a, uint32(bM+ay+15))) = uint8(dJ)
	dK = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = ay
	goto b
O:
	dQ = *(*float64)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	l = Fn5116(m, dQ)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	Fn284(m, l1, l+16, dw, B)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bK&64 != 0 {
		goto b
	}
	if bK&128 == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn7239(m, l)
	a = m.M
	b = m.StepsLeft
	goto b
N:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if -1 < aj {
		goto aD
	}
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(bz)
	y = bz - aj
	ak = aC
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = 10
	bB = base.I32_div_u_s(y, bA)
	dn = y - bB*bA | 48
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(dn)
	al = ak + -1
	if 9 < uint32(y) {
		y = bB
		ak = al
		goto aE
	}
	do = 45
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(do)
	an = al
aF:
	A = q - an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao == 0 {
		aq = A
		goto aG
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = bF + A
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ap) < uint32(dr) {
		bH = ap
		bI = ao
		bJ = bF
		goto aH
	}
	aq = ap
aG:
	m.StepsLeft = b - 1
	Fn5447(m, l1, aq)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	dt = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = aq
	bI = bG
	bJ = dt
aH:
	if A == 0 {
		goto aI
	}
	base.MemoryCopy(m, bI+bJ+16, an, A)
aI:
	du = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = bH
	goto b
aD:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(dp)
	z = aj
	bC = q
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = bC + -1
	bD = 10
	bE = base.I32_div_u_s(z, bD)
	dq = z - bE*bD | 48
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(dq)
	if 9 < uint32(z) {
		z = bE
		bC = am
		goto aJ
	}
	an = am
	goto aF
aC:
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto b
S:
	dz = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = dz + 1
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(as) < uint32(dA) {
		au = as
		bL = ar
		goto U
	}
	at = as
	goto T
az:
	dF = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = dF + 1
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aw) < uint32(dG) {
		ay = aw
		bM = av
		goto aB
	}
	ax = aw
	goto aA
}
func Fn2693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cl, c, A, aD, aE, aF, g, e, B, C, aG, D, E, aH, cm, cn int32
	var aI, co, aJ, aK, aL, cp, h, cq, u, cr, aM, cs, aN, ct, aO, cu int32
	var i, cv, v, F, aP, G, cw, H, cx, aQ, cy, aR, aS, aT, aU, cz int32
	var aV, cA, I, j, cB, w, J, aW, K, cC, L, cD, aX, cE, aY, aZ int32
	var a0, a1, cF, a2, cG, N, k, cH, x, O, a3, P, cI, Q, cJ, a4 int32
	var cK, a5, a6, a7, a8, cL, a9, cM, cN, cO, ba, cP, cQ, R, bb, S int32
	var cR, T, cS, bc, cT, bd, be, bf, cU, cV, U, bg, V, cW, W, cX int32
	var bh, cY, bi, bj, bk, cZ, X, bl, Y, c0, Z, c1, bm, c2, bn, bo int32
	var bp, c3, aa, l, ab, bq, ac, br, c4, ad, c5, bs, c6, bt, bu, bv int32
	var bw, c7, ae, c8, af, bx, c9, ag, da, db, ah, by, dc, dd, ai, n int32
	var aj, bz, ak, bA, de, al, df, bB, dg, bC, bD, bE, bF, dh, f, d int32
	var am, bG, an, bH, di, ao, dj, bI, dk, bJ, bK, bL, y, dl, dm, dn int32
	var ap, o, aq, bM, ar, bN, do, as, dp, bO, dq, bP, bQ, bR, bS, dr int32
	var at, bT, au, bU, ds, av, dt, bV, du, bW, bX, bY, bZ, dv, dw, dx int32
	var aw, p, ax, b0, ay, b1, dy, az, dz, b2, dA, b3, b4, b5, b6, dB int32
	var aA, b7, aB, b8, dC, aC, dD, b9, dE, ca, cb, cc, dF, q, dG, dH int32
	var cd, dI, ce, r, dJ, dK, cf, dL, cg, s, dM, dN, ch, dO, ci, t int32
	var dP, dQ, cj, dR, ck, dS, dT int32
	var z, dU, dV, dW, dX int64
	_, _, _ = cO, cU, dS
	cl = m.G0
	c = cl - 32
	m.G0 = c
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	if l5 != 0 {
		goto o
	}
	A = 968
p:
	aD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[36])))
	if aD != 0 {
		goto q
	}
	if l5 != 0 {
		goto r
	}
	aE = 11248256
s:
	base.MemoryFill(m, aE, int32(0), int32(88))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[36]))) = 1
	if l5 != 0 {
		goto t
	}
	aF = 980
u:
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[36]))) = l5
q:
	if l5 != 0 {
		goto v
	}
	g = 11248304
w:
	if l5 != 0 {
		goto x
	}
	e = 960
y:
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, _consts[30]))
	D = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	E = D + C
	if l5 != 0 {
		goto z
	}
	aH = 964
A:
	cm = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[36])))
	if uint32(E) < uint32(cm) {
		aJ = B
		aK = C
		goto B
	}
	m.StepsLeft = b - 1
	Fn5447(m, g, E)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	co = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = aI
	aK = co
B:
	if D == 0 {
		goto C
	}
	aL = 16
	base.MemoryCopy(m, aJ+aK+aL, aG+aL, D)
C:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = E
c:
	if l4 == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	h = Fn283(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn5447(m, c+24, u)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if u == 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = 16
	base.MemoryCopy(m, aM+cs+aN, h+aN, u)
E:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = u
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aO&64 != 0 {
		goto d
	}
	if aO&128 == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	i = Fn283(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F == 0 {
		H = v
		goto G
	}
	aP = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = aP + v
	cw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(G) < uint32(cw) {
		aR = G
		aS = F
		aT = aP
		goto H
	}
	H = G
G:
	m.StepsLeft = b - 1
	Fn5447(m, c+16, H)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aR = H
	aS = aQ
	aT = cy
H:
	if v == 0 {
		goto I
	}
	aU = 16
	base.MemoryCopy(m, aS+aT+aU, i+aU, v)
I:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = aR
	aV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aV&64 != 0 {
		goto e
	}
	if aV&128 == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn7239(m, i)
	a = m.M
	b = m.StepsLeft
e:
	I = 0
	m.StepsLeft = b - 1
	j = Fn740(m, l0, l1, I, 11, I, I, 1)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == 0 {
		L = w
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = aW + w
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(K) < uint32(cC) {
		aY = K
		aZ = J
		a0 = aW
		goto L
	}
	L = K
K:
	m.StepsLeft = b - 1
	Fn5447(m, c+8, L)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = L
	aZ = aX
	a0 = cE
L:
	if w == 0 {
		goto M
	}
	a1 = 16
	base.MemoryCopy(m, aZ+a0+a1, j+a1, w)
M:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = aY
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a2&64 != 0 {
		goto f
	}
	if a2&128 == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn7239(m, j)
	a = m.M
	b = m.StepsLeft
f:
	N = 0
	m.StepsLeft = b - 1
	k = Fn740(m, l2, l3, N, 11, N, N, 1)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		Q = x
		goto O
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = a3 + x
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(P) < uint32(cI) {
		a5 = O
		a6 = P
		a7 = a3
		goto P
	}
	Q = P
O:
	m.StepsLeft = b - 1
	Fn5447(m, c, Q)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	cK = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = a4
	a6 = Q
	a7 = cK
P:
	if x == 0 {
		goto Q
	}
	a8 = 16
	base.MemoryCopy(m, a5+a7+a8, k+a8, x)
Q:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = a6
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a9&64 != 0 {
		goto b
	}
	if a9&128 == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn7239(m, k)
	a = m.M
	b = m.StepsLeft
b:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aa == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if l == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if ab == 0 {
		ad = l
		goto S
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = bq + l
	if l5 != 0 {
		goto T
	}
	br = 964
U:
	c4 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[36])))
	if uint32(ac) < uint32(c4) {
		bt = ab
		bu = ac
		bv = bq
		goto V
	}
	ad = ac
S:
	m.StepsLeft = b - 1
	Fn5447(m, g, ad)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	c6 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = bs
	bu = ad
	bv = c6
V:
	if l == 0 {
		goto W
	}
	bw = 16
	base.MemoryCopy(m, bt+bv+bw, aa+bw, l)
W:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = bu
g:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if ae != 0 {
		goto X
	}
	ag = 1
Y:
	m.StepsLeft = b - 1
	Fn5447(m, g, ag)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	ah = ag
	by = db
Z:
	dc = 61
	*(*uint8)(unsafe.Add(a, uint32(by+ah+15))) = uint8(dc)
	dd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ai == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if n == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if aj == 0 {
		al = n
		goto aa
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = bz + n
	if l5 != 0 {
		goto ab
	}
	bA = 964
ac:
	de = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[36])))
	if uint32(ak) < uint32(de) {
		bC = aj
		bD = ak
		bE = bz
		goto ad
	}
	al = ak
aa:
	m.StepsLeft = b - 1
	Fn5447(m, g, al)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	dg = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bC = bB
	bD = al
	bE = dg
ad:
	if n == 0 {
		goto ae
	}
	bF = 16
	base.MemoryCopy(m, bC+bE+bF, ai+bF, n)
ae:
	dh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = bD
h:
	if l5 != 0 {
		goto af
	}
	f = 11248296
ag:
	if l5 != 0 {
		goto ah
	}
	d = 952
ai:
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if am != 0 {
		goto aj
	}
	ao = 27
ak:
	m.StepsLeft = b - 1
	Fn5447(m, f, ao)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	dk = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bJ = dk
	bK = bI
	bL = ao
al:
	y = bK + bJ
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(y)+39)) = dm
	dU = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = dU
	dV = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = dV
	dW = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = dW
	dn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = bL
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap == dl {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if o == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if aq == 0 {
		as = o
		goto am
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = bM + o
	if l5 != 0 {
		goto an
	}
	bN = 956
ao:
	do = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[36])))
	if uint32(ar) < uint32(do) {
		bP = ar
		bQ = aq
		bR = bM
		goto ap
	}
	as = ar
am:
	m.StepsLeft = b - 1
	Fn5447(m, f, as)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	dq = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bP = as
	bQ = bO
	bR = dq
ap:
	if o == 0 {
		goto aq
	}
	bS = 16
	base.MemoryCopy(m, bQ+bR+bS, ap+bS, o)
aq:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = bP
i:
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if at != 0 {
		goto ar
	}
	av = 9
as:
	m.StepsLeft = b - 1
	Fn5447(m, f, av)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	du = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bW = du
	bX = bV
	bY = av
at:
	bZ = bX + bW
	dv = 0
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	*(*uint8)(unsafe.Add(a, uint32(bZ)+24)) = uint8(dw)
	dX = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(bZ)+16)) = dX
	dx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(dx)+12)) = bY
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw == dv {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if p == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if ax == 0 {
		az = p
		goto au
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = b0 + p
	if l5 != 0 {
		goto av
	}
	b1 = 956
aw:
	dy = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[36])))
	if uint32(ay) < uint32(dy) {
		b3 = ay
		b4 = ax
		b5 = b0
		goto ax
	}
	az = ay
au:
	m.StepsLeft = b - 1
	Fn5447(m, f, az)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	dA = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	b3 = az
	b4 = b2
	b5 = dA
ax:
	if p == 0 {
		goto ay
	}
	b6 = 16
	base.MemoryCopy(m, b4+b5+b6, aw+b6, p)
ay:
	dB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = b3
j:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if aA != 0 {
		goto az
	}
	aC = 4
aA:
	m.StepsLeft = b - 1
	Fn5447(m, f, aC)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	dE = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ca = dE
	cb = b9
	cc = aC
aB:
	*(*int32)(unsafe.Add(a, uint32(cb+ca)+16)) = 1043275810
	dF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = cc
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q == 0 {
		goto aC
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if dG&64 != 0 {
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(q)))
	cd = dH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cd
	if cd != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5416(m, q)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
aC:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ce
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r == ce {
		goto aD
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if dJ&64 != 0 {
		goto l
	}
	dK = *(*int32)(unsafe.Add(a, uint32(r)))
	cf = dK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cf
	if cf != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5416(m, r)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
aD:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cg
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == cg {
		goto aE
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if dM&64 != 0 {
		goto m
	}
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	ch = dN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5416(m, s)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
aE:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ci
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == ci {
		goto aF
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dP&64 != 0 {
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	cj = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5416(m, t)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if aD != 0 {
		goto aG
	}
	if l5 != 0 {
		goto aH
	}
	ck = 1381
aI:
	m.StepsLeft = b - 1
	dS = Fn2750(m, 8441174, 12, ck, 0, 112)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
aG:
	m.G0 = c + 32
	m.StepsLeft = b
	return
o:
	A = 832
	goto p
r:
	aE = 11248120
	goto s
t:
	aF = 844
	goto u
v:
	g = 11248168
	goto w
x:
	e = 824
	goto y
z:
	aH = 828
	goto A
a:
	m.StepsLeft = b
	return
D:
	m.StepsLeft = b - 1
	Fn5447(m, c+24, l1)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = base.B2i32(l1 == 0)
	if l1 == 0 {
		goto aJ
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	base.MemoryCopy(m, ba+cP+16, l0, l1)
aJ:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = l1
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if R == 0 {
		T = l3
		goto aK
	}
	bb = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = bb + l3
	cR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(S) < uint32(cR) {
		bd = S
		be = R
		bf = bb
		goto aL
	}
	T = S
aK:
	m.StepsLeft = b - 1
	Fn5447(m, c+16, T)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bd = T
	be = bc
	bf = cT
aL:
	cU = base.B2i32(l3 == 0)
	if l3 == 0 {
		goto aM
	}
	base.MemoryCopy(m, be+bf+16, l2, l3)
aM:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = bd
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U == 0 {
		W = l1
		goto aN
	}
	bg = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = bg + l1
	cW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(V) < uint32(cW) {
		bi = V
		bj = U
		bk = bg
		goto aO
	}
	W = V
aN:
	m.StepsLeft = b - 1
	Fn5447(m, c+8, W)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = W
	bj = bh
	bk = cY
aO:
	if l1 == 0 {
		goto aP
	}
	base.MemoryCopy(m, bj+bk+16, l0, l1)
aP:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = bi
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X == 0 {
		Z = l3
		goto aQ
	}
	bl = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = bl + l3
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(Y) < uint32(c0) {
		bn = X
		bo = Y
		bp = bl
		goto aR
	}
	Z = Y
aQ:
	m.StepsLeft = b - 1
	Fn5447(m, c, Z)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bn = bm
	bo = Z
	bp = c2
aR:
	if l3 == 0 {
		goto aS
	}
	base.MemoryCopy(m, bn+bp+16, l2, l3)
aS:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = bo
	goto b
F:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto d
J:
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto e
N:
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto f
R:
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
T:
	br = 828
	goto U
X:
	c8 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = c8 + 1
	if l5 != 0 {
		goto aT
	}
	bx = 964
aU:
	c9 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[36])))
	if uint32(af) < uint32(c9) {
		ah = af
		by = ae
		goto Z
	}
	ag = af
	goto Y
aT:
	bx = 828
	goto aU
ab:
	bA = 828
	goto ac
af:
	f = 11248160
	goto ag
aj:
	bG = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = bG + 27
	if l5 != 0 {
		goto aV
	}
	bH = 956
aW:
	di = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[36])))
	if uint32(an) < uint32(di) {
		bJ = bG
		bK = am
		bL = an
		goto al
	}
	ao = an
	goto ak
ah:
	d = 816
	goto ai
aV:
	bH = 820
	goto aW
an:
	bN = 820
	goto ao
ar:
	bT = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = bT + 9
	if l5 != 0 {
		goto aX
	}
	bU = 956
aY:
	ds = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[36])))
	if uint32(au) < uint32(ds) {
		bW = bT
		bX = at
		bY = au
		goto at
	}
	av = au
	goto as
aX:
	bU = 820
	goto aY
av:
	b1 = 820
	goto aw
az:
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = b7 + 4
	if l5 != 0 {
		goto aZ
	}
	b8 = 956
a0:
	dC = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[36])))
	if uint32(aB) < uint32(dC) {
		ca = b7
		cb = aA
		cc = aB
		goto aB
	}
	aC = aB
	goto aA
aZ:
	b8 = 820
	goto a0
aH:
	ck = 1380
	goto aI
}
func Fn3129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bT, c, e, bU, E, bV, bW, bX, bY, aR, aS, bZ, b0, V, W, b1 int32
	var aT, X, aU, F, G, b2, aV, b3, b4, aW, Y, aX, Z, aa, b5, b6 int32
	var ab, b7, s, t, aY, aZ, ac, ad, ae, b8, af, i, b9, a0, H, a1 int32
	var ag, ca, cb, w, ah, cc, cd, ai, a2, a3, I, a4, J, aj, a5, j int32
	var ak, ce, a6, cf, cg, a7, ch, al, a8, k, o, a9, K, am, ba, ci int32
	var cj, L, N, ck, cl, an, cm, bb, ao, ap, aq, bc, bd, be, bf, bg int32
	var ar, cn, f, co, bh, cp, cq, cr, bi, cs, ct, cu, p, bj, cv, cw int32
	var bk, cx, as, cy, bl, cz, at, cA, cB, cC, cD, au, cE, cF, cG, av int32
	var bm, cH, cI, cJ, cK, cL, O, bn, bo, bp, cM, cN, P, cO, cP, cQ int32
	var cR, aw, cS, bq, cT, l, x, g, br, bs, cU, ax, cV, cW, cX, cY int32
	var cZ, ay, bt, az, c0, bu, c1, aA, c2, c3, c4, bv, bw, q, y, u int32
	var c5, bx, c6, aB, c7, z, c8, aC, by, Q, aD, aE, bz, c9, da, aF int32
	var aG, db, bA, aH, bB, R, S, dc, bC, dd, de, bD, aI, bE, aJ, A int32
	var df, dg, aK, aL, v, bF, dh, bG, di, bH, dj, dk, bI, bJ, r, dl int32
	var bK, dm, dn, do, dp, dq, dr, ds, bL, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, bM, dC, dD, dE, dF, dG, bN, aM, B, aN, dH, dI, C, dJ int32
	var dK, dL, bO, T, U, dM, bP, dN, dO, dP, dQ, dR, aO, dS, dT, dU int32
	var bQ, dV, dW, dX, bR, dY, D, dZ, d0, d1, aP, d2, d3, aQ, d4, n int32
	var d5, d6, d7, d8, d9, ea, bS, eb, ec, ed, h, d int32
	_, _, _ = bZ, c9, d8
	bT = m.G0
	c = bT - 112
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 3 {
		E = 0
		goto O
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+196))
	E = base.B2i32(bU == 0)
O:
	if l3 == 0 {
		goto x
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e != bV {
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = bW
	o = bX
P:
	if k < 16 {
		goto Q
	}
	a9 = l0 + k
	if o != 0 {
		l = a9
		x = k
		g = o
		goto y
	}
	bv = a9
	bw = k
R:
	q = bv
	y = bw
	u = 0
j:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if c5 != 0 {
		d = q
		goto b
	}
	bx = 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	if c6&bx != 0 {
		aM = q
		B = u
		aN = bx
		goto o
	}
	aL = y
	v = u
z:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 != 3 {
		goto S
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bF)+208))
	if dh != 0 {
		goto T
	}
S:
	bG = 11252440
	di = *(*int32)(unsafe.Add(a, uint32(bF)+196))
	if di == 0 {
		bI = bG
		bJ = v
		goto A
	}
	m.StepsLeft = b - 1
	bH = Fn3126(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if dk&1 != 0 {
		goto U
	}
	bR = bH
V:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = dY + 1
	D = bR
W:
	dZ = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = dZ | 1
	m.StepsLeft = b - 1
	Fn3135(m, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = d1 & -2
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if aP != 0 {
		goto X
	}
	n = 11252440
f:
	if v == 0 {
		goto Y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+196))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	m.StepsLeft = b - 1
	d8 = Fn3637(m, v, n, int32(uint32(d7)>>31), 1)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
Y:
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = ea + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bS
	if bS != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	h = n
c:
	d = h
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return d
d:
	d = 11252440
	goto b
aa:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn3134(m, dW, l1)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto d
o:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(dH) < 1073741824 {
		goto B
	}
	if B == 0 {
		goto ab
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+12)))
	if dI&4 == 0 {
		goto B
	}
ab:
	m.StepsLeft = b - 1
	C = Fn118(m, l0)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	if aN != 0 {
		goto C
	}
	if l2 != 3 {
		T = 1
		goto ac
	}
	dK = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+208))
	if dL != 0 {
		goto ad
	}
	bO = 1
ae:
	T = bO
ac:
	m.StepsLeft = b - 1
	U = Fn3126(m, C, l1)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if bP&T != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bP | T
	m.StepsLeft = b - 1
	dN = Fn3129(m, C, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = dP & (T ^ -1)
	d = dN
	goto b
D:
	aM = bN
	B = v
	aN = 0
	goto o
U:
	if aL == 0 {
		goto aa
	}
	bN = bG
	goto D
T:
	m.StepsLeft = b - 1
	r = Fn3126(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if bK&8 != 0 {
		goto af
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = dm + 1
	dn = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = dn | 8
	m.StepsLeft = b - 1
	Fn3132(m, l0, l1, c+96)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = dp & -9
	m.StepsLeft = b - 1
	dq = Fn5140(m, c+96)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq != 0 {
		goto ag
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = ds + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bL
	if bL != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
E:
	m.StepsLeft = b - 1
	Fn5095(m, c+96)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto d
A:
	aM = bI
	B = bJ
	aN = 1
	goto o
p:
	aL = 1
	v = aK
	goto z
q:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bz != 0 {
		aF = bz
		goto ai
	}
	m.StepsLeft = b - 1
	c9 = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = da
ai:
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	db = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aG+(db|aF)<<2)))
	if bA == -1 {
		goto F
	}
	aH = aG + bA
	bB = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if bB == l1 {
		aJ = aH
		goto G
	}
	R = aH
	S = bB
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if dc != aF {
		goto r
	}
	if S == 0 {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bC != dd {
		goto r
	}
	m.StepsLeft = b - 1
	de = Fn7207(m, S+16, l1+16, bC)
	a = m.M
	b = m.StepsLeft
	if de == 0 {
		aJ = R
		goto G
	}
r:
	bD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bD == -1 {
		goto F
	}
	aI = aG + bD
	bE = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if bE != l1 {
		R = aI
		S = bE
		goto aj
	}
	aJ = aI
G:
	A = aJ
ak:
	if A == 0 {
		aK = aD
		goto p
	}
	if l3 == 0 {
		d = A
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(aE)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dg - A + -2
	d = A
	goto b
k:
	aC = 0
	by = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if by == aC {
		aK = aC
		goto p
	}
	Q = by
	aD = aC
	aE = l0 + 24
	goto q
s:
	if l3 == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	goto k
g:
	c8 = *(*int32)(unsafe.Add(a, _consts[17]))
	if c8 != 0 {
		goto d
	}
	aL = 0
	v = z
	goto z
H:
	aB = 0
	if E == aB {
		z = aB
		goto g
	}
	m.StepsLeft = b - 1
	Fn3123(m, s, e, l1)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	z = aB
	goto g
y:
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if br&7296 == 0 {
		q = l
		y = x
		u = g
		goto j
	}
	if 5 < uint32(l2) {
		q = l
		y = x
		u = g
		goto j
	}
	if int32(1)<<(uint(l2)%32)&38 == 0 {
		q = l
		y = x
		u = g
		goto j
	}
	if br&128 != 0 {
		goto al
	}
	bs = *(*int32)(unsafe.Add(a, _consts[43]))
	if bs != 0 {
		ax = bs
		goto am
	}
	m.StepsLeft = b - 1
	cU = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	ax = cU
am:
	cV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if cV != ax {
		goto an
	}
	ay = 1
I:
	if ay != 0 {
		q = l
		y = x
		u = g
		goto j
	}
al:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bt != 8 {
		goto ao
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(l4))) = az
	if bu&65280 == 0 {
		h = l4
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = c1 + 1
	h = l4
	goto c
t:
	co = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bh = *(*int32)(unsafe.Add(a, uint32(co)))
	if bh != 0 {
		goto ap
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if cp&2 == 0 {
		goto aq
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	bi = 16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l1 + bi
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cr + bi
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8391708, c+48)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto d
x:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if bY == 0 {
		goto ar
	}
	aR = e + 84
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aS != 0 {
		V = aS
		goto as
	}
	m.StepsLeft = b - 1
	bZ = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = b0
as:
	W = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(W+(b1|V)<<2)))
	if aT == -1 {
		goto J
	}
	X = W + aT
	aU = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aU == l1 {
		Z = X
		goto K
	}
	F = X
	G = aU
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if b2 != V {
		goto u
	}
	if G == 0 {
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aV != b3 {
		goto u
	}
	m.StepsLeft = b - 1
	b4 = Fn7207(m, G+16, l1+16, aV)
	a = m.M
	b = m.StepsLeft
	if b4 == 0 {
		Z = F
		goto K
	}
u:
	aW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if aW == -1 {
		goto J
	}
	Y = W + aW
	aX = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if aX != l1 {
		F = Y
		G = aX
		goto at
	}
	Z = Y
K:
	aa = Z
au:
	if aa != 0 {
		goto av
	}
ar:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if b5 != 0 {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b6 == 0 {
		goto s
	}
	ab = 0
	if E == ab {
		z = ab
		goto g
	}
	m.StepsLeft = b - 1
	Fn3120(m)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	z = ab
	goto g
av:
	s = *(*int32)(unsafe.Add(a, uint32(aa)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t&14 == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, _consts[43]))
	if aY != 0 {
		i = aY
		goto aw
	}
	aZ = 11252760
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if ac != 0 {
		goto ay
	}
	af = 0
L:
	i = af
aw:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if b9 == i {
		goto l
	}
	if t&8 == 0 {
		goto az
	}
	if i == 0 {
		goto h
	}
	if i == e {
		goto h
	}
	a0 = e
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if H == 0 {
		goto aB
	}
	if H != i {
		a0 = H
		goto aA
	}
aB:
	if H == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	a1 = Fn5198(m, i+84, l1)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(a1)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if ca&4 == 0 {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if cb == i {
		w = ag
		goto aC
	}
h:
	w = 0
aC:
	if w == 0 {
		goto aD
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if t&16 != 0 {
		j = w
		ak = ah
		goto v
	}
	if ah&16 == 0 {
		j = w
		ak = ah
		goto v
	}
aD:
	if t&1 != 0 {
		goto l
	}
az:
	if t&4 == 0 {
		goto aE
	}
	cc = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if cc != e {
		goto s
	}
	goto H
J:
	aa = 0
	goto au
a:
	m.StepsLeft = b
	return 0
v:
	if ak&16 == 0 {
		goto aF
	}
	if E == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l1 + a6
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ce + a6
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8514452, c+80)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto k
l:
	j = s
	ak = t
	goto v
ay:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if ad == 0 {
		goto aG
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if b8 != 1 {
		af = ae
		goto L
	}
	if ae != 0 {
		af = ae
		goto L
	}
aG:
	aZ = ac + 32
	goto ax
aE:
	cd = *(*int32)(unsafe.Add(a, uint32(s)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(cd)+20))
	if i != 0 {
		goto aH
	}
	a5 = 0
aI:
	if a5 == 0 {
		goto H
	}
	goto l
aH:
	a2 = 1
	if ai == i {
		aj = a2
		goto M
	}
	a3 = ai
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if I == 0 {
		goto aK
	}
	if I != i {
		a3 = I
		goto aJ
	}
aK:
	if I != 0 {
		aj = a2
		goto M
	}
	a4 = i
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if J == ai {
		goto aM
	}
	if J != 0 {
		a4 = J
		goto aL
	}
aM:
	aj = base.B2i32(J != 0)
M:
	a5 = aj
	goto aI
aF:
	cg = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if cg == 0 {
		goto aN
	}
	if l3 == 0 {
		f = j
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	f = j
	goto t
aN:
	a7 = 0
	ch = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if ch&33554431 == a7 {
		al = a7
		goto aO
	}
	al = j
aO:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if l3 == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
aP:
	k = a8
	o = al
	goto P
Q:
	if -1 < k {
		goto aQ
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if K == 0 {
		aK = o
		goto p
	}
	am = l0 + 24
	if k == -1 {
		Q = K
		aD = o
		aE = am
		goto q
	}
	ba = -2 - k
	ci = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if uint32(ci*24) <= uint32(ba) {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(K)+16))
	L = cj + ba
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if N == l1 {
		d = L
		goto b
	}
	if N == 0 {
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(L)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ck != cl {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if an != cm {
		goto m
	}
	bb = 16
	ao = 0
	if an == ao {
		ar = ao
		goto N
	}
	ap = N + bb
	aq = l1 + bb
	bc = an
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bd != be {
		goto aS
	}
	bf = 1
	bg = bc + -1
	if bg != 0 {
		ap = ap + bf
		aq = aq + bf
		bc = bg
		goto aR
	}
	ar = ao
N:
	if ar == 0 {
		d = L
		goto b
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = -1
	cn = *(*int32)(unsafe.Add(a, uint32(am)))
	Q = cn
	aD = o
	aE = am
	goto q
aQ:
	if k == 0 {
		z = o
		goto g
	}
	f = o
	goto t
aS:
	ar = bd - be
	goto N
ap:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	cA = Fn3130(m, f, l1, bh, l0, l4)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != 0 {
		goto aT
	}
	cC = *(*int32)(unsafe.Add(a, _consts[17]))
	if cC != 0 {
		goto d
	}
	if l3 == 0 {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, _consts[4]))
	au = *(*int32)(unsafe.Add(a, uint32(cD)))
	if au == 0 {
		goto n
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(au)+24)))
	if cE != 82 {
		goto n
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(au)+25)))
	if cF != 0 {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cG | 2
n:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = l0 + av
	cH = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if cH&33554431 == 0 {
		bv = bm
		bw = av
		goto R
	}
	l = bm
	x = av
	g = f
	goto y
aq:
	if l3 == 0 {
		goto aU
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ct | 2
aU:
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	p = l0 + cu
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bj == 0 {
		bI = p
		bJ = f
		goto A
	}
	if 5 < uint32(l2) {
		d = p
		goto b
	}
	if int32(1)<<(uint(l2)%32)&38 == 0 {
		d = p
		goto b
	}
	if bj == 8 {
		goto aV
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	bk = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1 + bk
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cw + bk
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8500187, c+32)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	d = p
	goto b
aV:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	cy = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(l4))) = as
	if bl&65280 == 0 {
		h = l4
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cz + 1
	h = l4
	goto c
aT:
	if l3 == 0 {
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, _consts[44]))
	if cI != 1426 {
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(at)+236))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	if cK != 1475 {
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(at)+248))
	if cL != 0 {
		goto e
	}
	O = 0
	bn = *(*int32)(unsafe.Add(a, _consts[4]))
	if bn == O {
		P = O
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if bo == 0 {
		P = O
		goto w
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+48))
	if bp == 0 {
		P = O
		goto w
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cN = *(*int32)(unsafe.Add(a, uint32(bp)+32))
	P = base.B2i32(cM == cN)
w:
	if P != 0 {
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+5)))
	if cQ&16 != 0 {
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cR | 8
e:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if aw == 0 {
		goto d
	}
	if aw == 10 {
		h = l4
		goto c
	}
	if 5 < uint32(l2) {
		h = l4
		goto c
	}
	if int32(1)<<(uint(l2)%32)&38 == 0 {
		h = l4
		goto c
	}
	if aw == 8 {
		h = l4
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bq = 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l1 + bq
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cS + bq
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8500187, c+64)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	h = l4
	goto c
an:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if cW&8 == 0 {
		ay = 0
		goto I
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+20))
	m.StepsLeft = b - 1
	cZ = Fn3122(m, cY, ax)
	a = m.M
	b = m.StepsLeft
	ay = cZ
	goto I
ao:
	aA = 11252440
	if l2 != 5 {
		goto aW
	}
	if bt == 0 {
		d = aA
		goto b
	}
aW:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if c2&128 == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn3586(m, g)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	d = aA
	goto b
aX:
	m.StepsLeft = b - 1
	Fn3589(m, g, 8392362)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	d = aA
	goto b
F:
	A = 0
	goto ak
i:
	bN = 11252440
	goto D
af:
	if bK&1 != 0 {
		goto i
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+196))
	if dG != 0 {
		bR = r
		goto V
	}
	goto i
ag:
	m.StepsLeft = b - 1
	Fn5095(m, c+96)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+196))
	if dz == 0 {
		goto aY
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if dA&1 == 0 {
		D = r
		goto W
	}
aY:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = dB + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bM
	if bM != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto i
ah:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if du&-1008 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto E
aZ:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dD&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto i
B:
	aO = 11252440
	if l2 == 3 {
		d = aO
		goto b
	}
	if B == 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn3133(m, B, l1)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	d = aO
	goto b
C:
	m.StepsLeft = b - 1
	dQ = Fn3129(m, C, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	d = dQ
	goto b
ad:
	bO = 8
	goto ae
a0:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	bQ = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + bQ
	*(*int32)(unsafe.Add(a, uint32(c))) = dU + bQ
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8428791, c)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	d = aO
	goto b
X:
	if aP == 10 {
		n = l4
		goto f
	}
	if 5 < uint32(l2) {
		n = l4
		goto f
	}
	if int32(1)<<(uint(l2)%32)&38 == 0 {
		n = l4
		goto f
	}
	if aP == 8 {
		n = l4
		goto f
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	aQ = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + aQ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d3 + aQ
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8409898, c+aQ)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	n = l4
	goto f
Z:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ec&-1008 != 0 {
		h = n
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	h = n
	goto c
}
func Fn3138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ce, c, af, ag, g, ah, cf, cg, ch, ci, a2, a3, cj, ck, ai, aj int32
	var cl, a4, ak, a5, L, N, cm, a6, cn, co, a7, al, a8, am, an, cp int32
	var cq, a9, cr, r, s, ba, bb, ao, ap, aq, cs, ar, h, ct, bc, O int32
	var bd, as, cu, cv, B, at, cw, cx, au, be, bf, P, bg, Q, av, bh int32
	var j, aw, bi, bj, cy, ax, cz, cA, bk, cB, ay, bl, l, t, bm, e int32
	var cC, bn, cD, cE, cF, bo, cG, cH, bp, cI, cJ, bq, cK, az, cL, cM int32
	var R, br, cN, cO, cP, cQ, aA, cR, cS, cT, bs, cU, aB, bt, cV, aC int32
	var cW, cX, cY, cZ, c0, aD, c1, c2, bu, c3, bv, c4, c5, bw, c6, aE int32
	var n, S, i, bx, T, aF, c7, c8, c9, da, aG, db, dc, by, dd, C int32
	var D, de, df, dg, aH, bz, dh, aI, di, dj, dk, dl, dm, aJ, dn, bA int32
	var bB, bC, o, U, u, p, V, do, dp, bD, dq, bE, dr, bF, ds, E int32
	var aK, dt, bG, aL, v, w, aM, x, bH, du, dv, bI, bJ, dw, aN, bK int32
	var dx, dy, aO, aP, dz, bL, aQ, bM, W, X, dA, bN, dB, dC, bO, aR int32
	var bP, aS, Y, dD, bQ, dE, F, y, G, dF, dG, dH, dI, z, dJ, dK int32
	var dL, dM, dN, bR, bS, dO, bT, dP, dQ, dR, bU, dS, dT, dU, dV, dW int32
	var dX, dY, dZ, H, I, d0, bV, d1, Z, d2, bW, bX, d3, d4, d5, d6 int32
	var bY, d7, d8, d9, ea, eb, ec, ed, ee, aa, aT, ef, eg, aU, bZ, b0 int32
	var eh, aV, ei, ej, ek, b1, el, em, en, eo, b2, ep, J, ab, ac, k int32
	var ad, b3, b4, eq, aW, er, es, aX, et, eu, ev, b5, ew, aY, ex, A int32
	var ey, ez, eA, f, aZ, eB, b6, K, b7, eC, a0, eD, eE, b8, b9, ca int32
	var eF, a1, cb, eG, ae, eH, eI, cc, eJ, q, eK, eL, cd, eM, eN, d int32
	var eO, eP, eQ, eR int64
	_, _ = cj, dx
	ce = m.G0
	c = ce - 80
	m.G0 = c
	af = l2 + 4
	ag = l2 + 8
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if l3 == 0 {
		goto w
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g != cf {
		goto w
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	l = cg
	t = ch
R:
	if l <= 15 {
		goto S
	}
	bm = l0 + l
	if t != 0 {
		n = bm
		S = l
		i = t
		goto x
	}
	bA = bm
	bB = l
T:
	bC = 0
	o = bA
	U = bC
	u = bB
	p = bC
	V = 1
n:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if do == 0 {
		goto U
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if dp == 0 {
		goto V
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	dq = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = dq + 1
V:
	if V != 0 {
		J = l2
		ab = af
		ac = ag
		k = o
		goto g
	}
	aa = o
	aT = p
W:
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	ef = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = eg + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ef
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eQ
	aU = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[4]))
	if bZ == aU {
		aV = aU
		goto y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	if b0 == 0 {
		aV = aU
		goto y
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	aV = int32(uint32(eh) >> 31)
y:
	m.StepsLeft = b - 1
	ei = Fn3590(m, aT, c+32, aV)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = ek + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b1
	if b1 != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn3588(m, aT)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	d = 11252456
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
g:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ad
	b3 = *(*int32)(unsafe.Add(a, _consts[4]))
	if b3 == ad {
		aW = ad
		goto z
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	if b4 == 0 {
		aW = ad
		goto z
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	aW = int32(uint32(eq) >> 31)
z:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if er == 0 {
		A = k
		goto o
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if es != 10 {
		aY = k
		goto A
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	et = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	if et == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	eu = Fn3635(m, k, J, 2, aW, c+28)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	f = eu
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aZ == 0 {
		d = f
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	b6 = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b6
	if b6 != 0 {
		goto aa
	}
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	if K == 0 {
		q = f
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if b7 == 0 {
		q = f
		goto c
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if eC == 1 {
		q = f
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a0 == 0 {
		q = f
		goto c
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+24)))
	if eD != 24 {
		q = f
		goto c
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+27)))
	if eE == 0 {
		q = f
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b8&65280 == 0 {
		ae = f
		goto B
	}
	if b8&255 != 10 {
		a1 = f
		goto ab
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ca = b9 + 8
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+17)))
	if eF == 0 {
		ae = ca
		goto B
	}
	a1 = ca
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(a1)))
	eG = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = eG + 1
	ae = a1
B:
	eR = *(*int64)(unsafe.Add(a, uint32(ae)))
	eH = *(*int32)(unsafe.Add(a, uint32(K)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	cc = K + eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = eJ
	*(*int64)(unsafe.Add(a, uint32(cc))) = eR
	q = 0
c:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn5094(m, eK)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	d = q
	goto b
C:
	m.StepsLeft = b - 1
	ed = Fn3139(m, l0, l1, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	d = ed
	goto b
h:
	d = l2
	goto b
D:
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto h
i:
	if H < 16 {
		goto ac
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if d0 == 0 {
		goto ad
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = d1 + 1
ad:
	Z = l0 + H
	if I != 0 {
		aa = Z
		aT = I
		goto W
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = d2
	*(*int64)(unsafe.Add(a, uint32(Z))) = eP
	d = Z
	goto b
ae:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741823 < uint32(dZ) {
		goto C
	}
	H = y
	I = G
	goto i
af:
	if y == 0 {
		goto ag
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(dU) < 1073741824 {
		H = y
		I = G
		goto i
	}
	m.StepsLeft = b - 1
	dV = Fn3139(m, l0, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	d = dV
	goto b
E:
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto h
j:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+200))
	if dG == 0 {
		goto ae
	}
	if F != 0 {
		z = F
		goto ah
	}
	m.StepsLeft = b - 1
	dH = Fn3126(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	z = dH
ah:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if dJ&2 != 0 {
		goto af
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = dK + 1
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = dL | 2
	dM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dM
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dN&64 != 0 {
		goto ai
	}
	bR = 262
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(bS)+200))
	bT = 0
	m.StepsLeft = b - 1
	Fn4818(m, dO, l0, bS, bT, 2, c+48, bT)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = dQ & -3
	dR = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = dR + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bU
	if bU == 0 {
		goto D
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dS&-1008 != 0 {
		goto h
	}
	goto E
d:
	aM = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x == aM {
		F = aM
		y = v
		G = w
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(bH) < 2 {
		aN = x
		goto ak
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if du&64 != 0 {
		bI = x
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bH + -1
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bI = dv
al:
	m.StepsLeft = b - 1
	bJ = Fn5221(m, bI)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bJ
	aN = bJ
ak:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bK != 0 {
		aO = bK
		goto am
	}
	m.StepsLeft = b - 1
	dx = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = dy
am:
	aP = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aP+(dz|aO)<<2)))
	if bL == -1 {
		goto F
	}
	aQ = aP + bL
	bM = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if bM == l1 {
		aS = aQ
		goto G
	}
	W = aQ
	X = bM
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if dA != aO {
		goto p
	}
	if X == 0 {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bN != dB {
		goto p
	}
	m.StepsLeft = b - 1
	dC = Fn7207(m, X+16, l1+16, bN)
	a = m.M
	b = m.StepsLeft
	if dC == 0 {
		aS = W
		goto G
	}
p:
	bO = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if bO == -1 {
		goto F
	}
	aR = aP + bO
	bP = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if bP != l1 {
		W = aR
		X = bP
		goto an
	}
	aS = aR
G:
	Y = aS
ao:
	if Y == 0 {
		F = aM
		y = v
		G = w
		goto j
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if dD == 0 {
		J = l2
		ab = af
		ac = ag
		k = Y
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	dE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dE + 1
	J = l2
	ab = af
	ac = ag
	k = Y
	goto g
q:
	bG = -1
	aL = 0
	if l3 == aL {
		v = bG
		w = aL
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	v = bG
	w = aL
	goto d
e:
	aK = 0
	dt = *(*int32)(unsafe.Add(a, _consts[17]))
	if dt == aK {
		F = aK
		y = aK
		G = E
		goto j
	}
	d = 11252456
	goto b
H:
	bF = 0
	if ah != 0 {
		E = bF
		goto e
	}
	m.StepsLeft = b - 1
	Fn3123(m, r, g, l1)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	E = bF
	goto e
x:
	bx = 0
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if T&7296 == bx {
		by = bx
		goto ap
	}
	aF = 0
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if c7 != 0 {
		C = aF
		D = T
		goto k
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if c8&1 != 0 {
		C = aF
		D = T
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+200))
	if da == 0 {
		C = aF
		D = T
		goto k
	}
	m.StepsLeft = b - 1
	aG = Fn3126(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if dc&2 != 0 {
		goto aq
	}
	by = aG
ap:
	o = n
	U = by
	u = S
	p = i
	V = 0
	goto n
r:
	cC = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if bn != 0 {
		goto ar
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if cD&2 == 0 {
		goto as
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	bo = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + bo
	*(*int32)(unsafe.Add(a, uint32(c))) = cF + bo
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8391750, c)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	d = 11252456
	goto b
w:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if ci == 0 {
		goto at
	}
	a2 = g + 84
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a3 != 0 {
		ai = a3
		goto au
	}
	m.StepsLeft = b - 1
	cj = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = ck
au:
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(aj+(cl|ai)<<2)))
	if a4 == -1 {
		goto I
	}
	ak = aj + a4
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if a5 == l1 {
		am = ak
		goto J
	}
	L = ak
	N = a5
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if cm != ai {
		goto s
	}
	if N == 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a6 != cn {
		goto s
	}
	m.StepsLeft = b - 1
	co = Fn7207(m, N+16, l1+16, a6)
	a = m.M
	b = m.StepsLeft
	if co == 0 {
		am = L
		goto J
	}
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if a7 == -1 {
		goto I
	}
	al = aj + a7
	a8 = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if a8 != l1 {
		L = al
		N = a8
		goto av
	}
	am = al
J:
	an = am
aw:
	if an != 0 {
		goto ax
	}
at:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cp != 0 {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cq == 0 {
		goto q
	}
	a9 = 0
	if ah != 0 {
		E = a9
		goto e
	}
	m.StepsLeft = b - 1
	Fn3120(m)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	E = a9
	goto e
ax:
	r = *(*int32)(unsafe.Add(a, uint32(an)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s&14 == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, _consts[43]))
	if ba != 0 {
		h = ba
		goto ay
	}
	bb = 11252760
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(bb)))
	if ao != 0 {
		goto aA
	}
	ar = 0
K:
	h = ar
ay:
	ct = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if ct == h {
		goto l
	}
	if s&8 == 0 {
		goto aB
	}
	if h == 0 {
		goto f
	}
	if h == g {
		goto f
	}
	bc = g
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if O == 0 {
		goto aD
	}
	if O != h {
		bc = O
		goto aC
	}
aD:
	if O == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bd = Fn5198(m, h+84, l1)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(bd)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if cu&4 == 0 {
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if cv == h {
		B = as
		goto aE
	}
f:
	B = 0
aE:
	if B == 0 {
		goto aF
	}
	at = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if s&16 != 0 {
		j = B
		aw = at
		goto t
	}
	if at&16 == 0 {
		j = B
		aw = at
		goto t
	}
aF:
	if s&1 != 0 {
		goto l
	}
aB:
	if s&4 == 0 {
		goto aG
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if cw != g {
		goto q
	}
	goto H
I:
	an = 0
	goto aw
a:
	m.StepsLeft = b
	return 0
t:
	if aw&16 == 0 {
		goto aH
	}
	bi = -1
	bj = 0
	if ah != 0 {
		v = bi
		w = bj
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cy + ax
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8514452, c+ax)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	v = bi
	w = bj
	goto d
l:
	j = r
	aw = s
	goto t
aA:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if ap == 0 {
		goto aI
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cs != 1 {
		ar = aq
		goto K
	}
	if aq != 0 {
		ar = aq
		goto K
	}
aI:
	bb = ao + 32
	goto az
aG:
	cx = *(*int32)(unsafe.Add(a, uint32(r)+32))
	au = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	if h != 0 {
		goto aJ
	}
	bh = 0
aK:
	if bh == 0 {
		goto H
	}
	goto l
aJ:
	be = 1
	if au == h {
		av = be
		goto L
	}
	bf = au
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if P == 0 {
		goto aM
	}
	if P != h {
		bf = P
		goto aL
	}
aM:
	if P != 0 {
		av = be
		goto L
	}
	bg = h
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if Q == au {
		goto aO
	}
	if Q != 0 {
		bg = Q
		goto aN
	}
aO:
	av = base.B2i32(Q != 0)
L:
	bh = av
	goto aK
aH:
	cA = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if cA == 0 {
		goto aP
	}
	if l3 == 0 {
		e = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	e = j
	goto r
aP:
	bk = 0
	cB = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if cB&33554431 == bk {
		ay = bk
		goto aQ
	}
	ay = j
aQ:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if l3 == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
aR:
	l = bl
	t = ay
	goto R
S:
	if l <= -1 {
		v = l
		w = t
		goto d
	}
	if l == 0 {
		E = t
		goto e
	}
	e = t
	goto r
M:
	n = l0 + aE
	S = aE
	i = e
	goto x
aS:
	if br&7168 == 0 {
		goto N
	}
	bt = *(*int32)(unsafe.Add(a, _consts[43]))
	if bt != 0 {
		aC = bt
		goto aT
	}
	m.StepsLeft = b - 1
	cV = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	aC = cV
aT:
	cW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cW != aC {
		goto aU
	}
	aD = 1
O:
	if aD != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn3589(m, e, 8392373)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	d = 11252456
	goto b
P:
	bA = l0 + aB
	bB = aB
	goto T
ar:
	m.StepsLeft = b - 1
	cJ = Fn3131(m, e)
	a = m.M
	b = m.StepsLeft
	if cJ == 0 {
		R = 1
		goto u
	}
	bq = 0
	cK = *(*int32)(unsafe.Add(a, _consts[4]))
	az = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	if az == l0 {
		R = bq
		goto u
	}
	cL = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if cL&-1073741824 != 1073741824 {
		goto aV
	}
	m.StepsLeft = b - 1
	cM = Fn109(m, az)
	a = m.M
	b = m.StepsLeft
	if cM == l0 {
		R = bq
		goto u
	}
aV:
	R = 1
u:
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if R != 0 {
		goto aS
	}
	if br&512 == 0 {
		goto aW
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	m.StepsLeft = b - 1
	Fn3137(m, cO, l1, 0)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	d = 11252456
	goto b
as:
	if l3 == 0 {
		goto aX
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cH | 4
aX:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cI&33554431 == 0 {
		aB = bp
		goto P
	}
	aE = bp
	goto M
aW:
	if l3 == 0 {
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[4]))
	aA = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if aA == 0 {
		goto m
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+24)))
	if cR != 24 {
		goto m
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+25)))
	if cS != 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cT | 4
m:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cU&33554431 != 0 {
		aE = bs
		goto M
	}
	aB = bs
	goto P
N:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c2 + bu
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bv = 0
	m.StepsLeft = b - 1
	Fn4818(m, bn, l0, c3, bv, bu, l2, bv)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bw
	if bw == 0 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c6&-1008 == 0 {
		goto E
	}
	goto h
aU:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if cX&8 == 0 {
		aD = 0
		goto O
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+20))
	m.StepsLeft = b - 1
	c0 = Fn3122(m, cZ, aC)
	a = m.M
	b = m.StepsLeft
	aD = c0
	goto O
k:
	if D&128 == 0 {
		goto v
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if de == 0 {
		goto v
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if df&2 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3584(m, i)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	d = 11252456
	goto b
aq:
	dd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C = aG
	D = dd
	goto k
v:
	aH = 0
	if D&7168 == aH {
		o = n
		U = C
		u = S
		p = i
		V = aH
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, _consts[43]))
	if bz != 0 {
		aI = bz
		goto aY
	}
	m.StepsLeft = b - 1
	dh = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	aI = dh
aY:
	di = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if di != aI {
		goto aZ
	}
	aJ = 1
Q:
	if aJ != 0 {
		o = n
		U = C
		u = S
		p = i
		V = aH
		goto n
	}
	m.StepsLeft = b - 1
	Fn3589(m, i, 8392373)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	d = 11252456
	goto b
aZ:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if dj&8 == 0 {
		aJ = 0
		goto Q
	}
	dk = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+20))
	m.StepsLeft = b - 1
	dm = Fn3122(m, dl, aI)
	a = m.M
	b = m.StepsLeft
	aJ = dm
	goto Q
U:
	bE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bE&1 == 0 {
		F = U
		y = u
		G = p
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(dr) < 1073741824 {
		H = u
		I = p
		goto i
	}
	if bE&4 == 0 {
		H = u
		I = p
		goto i
	}
	goto C
F:
	Y = 0
	goto ao
ai:
	bR = 6
	goto aj
ag:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn3134(m, dX, l1)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	d = 11252456
	goto b
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	if bX&8192 == 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn3140(m, bW, l1)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d = 11252456
	goto b
a0:
	if bX&32768 != 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	d4 = Fn3141(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if d4 == 0 {
		d = 11252456
		goto b
	}
a1:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if d6 == 0 {
		goto a2
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l2)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = d7 + 1
a2:
	m.StepsLeft = b - 1
	d8 = Fn3115(m, l0)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ea = Fn5228(m, d8, l1, l2)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	d = ea
	goto b
X:
	if ei != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	d = 11252456
	goto b
a3:
	b2 = c + 32
	ep = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ep & -4
	J = b2
	ab = b2 | 4
	ac = c + 40
	k = aa
	goto g
o:
	ey = *(*int32)(unsafe.Add(a, uint32(J)))
	ez = *(*int32)(unsafe.Add(a, uint32(ab)))
	eA = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(A))) = ey
	f = A
	goto Z
A:
	ex = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ex
	A = aY
	goto o
Y:
	b5 = aX + 8
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+17)))
	if ew == 0 {
		A = b5
		goto o
	}
	aY = b5
	goto A
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eM = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if eM&-1008 != 0 {
		d = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, cd)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn3139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, h, n, f, o, d, p, e, q, i, r, s, t, u, v int32
	var g, j, k, w int32
	l = m.G0
	c = l - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
c:
	m.StepsLeft = b - 1
	d = Fn118(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	k = 11252456
e:
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return k
d:
	if l4 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn3126(m, d, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i&2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i | 2
	m.StepsLeft = b - 1
	r = Fn3138(m, d, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t & -3
	g = r
f:
	if g == c {
		goto g
	}
	j = g
h:
	k = j
	goto e
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	u = Fn3138(m, d, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
	goto f
g:
	j = l2
	goto h
}
func Fn3508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d5, d6, c, d7, d8, d9, aC, ea, q, eb, A, r, d, i, ec, S int32
	var ed, T, ee, bB, U, ef, aD, s, bC, bD, bE, bF, aE, bG, bH, bI int32
	var aF, bJ, bK, eg, B, bL, eh, aG, j, ei, V, ej, W, ek, bM, X int32
	var el, aH, t, bN, bO, bP, bQ, aI, bR, bS, bT, aJ, bU, bV, em, C int32
	var bW, en, eo, ep, eq, bX, bY, er, es, et, aK, eu, ev, ew, aL, Y int32
	var D, bZ, aM, b0, b1, aN, u, ex, b2, Z, aO, v, ey, ez, eA, eB int32
	var aP, E, p, aa, b3, b4, b5, b6, aQ, eC, b7, eD, b8, aR, F, b9 int32
	var aS, ca, aT, G, aU, aV, aW, eE, eF, cb, cc, cd, ab, ac, eG, eH int32
	var eI, ce, aX, cf, aY, H, aZ, a0, a1, eJ, eK, cg, ch, ci, ad, ae int32
	var eL, eM, eN, cj, eO, ck, cl, eP, eQ, cm, eR, cn, co, a2, a3, a4 int32
	var eS, eT, cp, cq, cr, a5, eU, eV, eW, eX, o, af, a6, a7, cs, I int32
	var a8, a9, eY, ct, eZ, e0, cu, ba, bb, e1, cv, cw, cx, cy, e2, e3 int32
	var e4, e5, e6, e7, e8, cz, e9, fa, cA, cB, fb, fc, cC, fd, cD, cE int32
	var fe, ff, fg, fh, fi, fj, f, fk, k, fl, fm, cF, fn, cG, cH, ag int32
	var cI, fo, ah, fp, bc, fq, fr, cJ, cK, fs, ft, fu, fv, fw, fx, cL int32
	var cM, fy, fz, cN, fA, fB, fC, cO, fD, fE, cP, fF, fG, bd, fH, be int32
	var ai, bf, bg, aj, fI, cQ, cR, cS, cT, bh, bi, ak, g, al, h, am int32
	var cU, bj, cV, cW, fJ, bk, cX, fK, an, fL, ao, fM, cY, ap, fN, bl int32
	var w, cZ, c0, c1, c2, bm, c3, c4, c5, bn, c6, c7, fO, J, c8, fP int32
	var c9, fQ, fR, fS, da, bo, e, aq, fT, fU, db, dc, fV, K, fW, ar int32
	var fX, as, fY, dd, at, fZ, bp, x, de, df, dg, dh, bq, di, dj, dk int32
	var br, dl, dm, f0, L, dn, do, dp, f1, f2, f3, N, f4, f5, dq, dr int32
	var ds, dt, du, f6, dv, dw, y, dx, f7, f8, dy, f9, ga, dz, dA, gb int32
	var O, gc, gd, ge, dB, gf, gg, dC, dD, gh, au, av, dE, gi, dF, gj int32
	var gk, P, n, gl, aw, gm, ax, gn, dG, ay, gp, bs, z, dH, dI, dJ int32
	var dK, bt, dL, dM, dN, bu, dO, dP, gq, Q, R, l, gr, dQ, dR, dS int32
	var az, dT, gs, gt, gu, dU, gv, gw, bv, bw, gx, dV, bx, dW, aA, aB int32
	var gy, dX, gz, gA, dY, by, dZ, bz, d0, d1, gB, d2, d3, gC, gD, gE int32
	var gF, d4 int32
	var bA int64
	_, _, _, _ = fo, fq, fy, gv
	d5 = 0
	d6 = m.G0
	c = d6 - 288
	m.G0 = c
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = bA
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = bA
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = bA
	d7 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = d7
	d8 = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	d9 = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = d8 & base.B2i32(d9 != -1)
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(aC)
	ea = base.B2i32(l3 == aC)
	if l3 == aC {
		goto N
	}
	q = 2
O:
	eb = *(*int32)(unsafe.Add(a, _consts[48]))
	if l2 != 0 {
		goto P
	}
	A = eb
Q:
	r = 0
	d = l1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		d4 = d5
		goto v
	}
	if i&3 == 0 {
		s = i
		goto c
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ec != 0 {
		goto R
	}
	bL = i - i
S:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = eh
	aG = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == aG {
		bX = i
		bY = aG
		goto T
	}
	if j&3 == 0 {
		t = j
		goto d
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ei != 0 {
		goto U
	}
	bW = j - j
V:
	en = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	eo = m.T0[en].(func(*base.Module, int32, int32, int32) int32)(m, j, bW, 1)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	bX = eq
	bY = eo
T:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bY
	er = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	es = m.T0[er].(func(*base.Module, int32, int32, int32) int32)(m, bX, bL, 1)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = es
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aK
	eu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = eu
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if ev != 1 {
		aO = aG
		goto w
	}
	ew = *(*int32)(unsafe.Add(a, _consts[50]))
	aL = ew << 2
	Y = (aL + 7) & -8
	D = *(*int32)(unsafe.Add(a, _consts[51]))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bZ-aM) < uint32(Y) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aM + Y
	Z = aM
X:
	if aL == 0 {
		aO = Z
		goto w
	}
	base.MemoryFill(m, Z, int32(0), aL)
	aO = Z
w:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aO
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if v != 0 {
		goto Y
	}
	E = 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = E
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = p + 16
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aa
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b3 == -1 {
		goto aa
	}
	b4 = b3
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if b5&100663296 == 0 {
		aQ = E
		goto ac
	}
	b6 = E | 4096
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = b6
	aQ = b6
ac:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(p+aa<<4)+11)))
	if eC&8 == 0 {
		b8 = aQ
		aR = b5
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aa + -1
	b7 = aQ | 16384
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = b7
	eD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b8 = b7
	aR = eD
ad:
	if aR&33554431 == 0 {
		goto y
	}
	if aR&16777216 == 0 {
		goto z
	}
	if l0 != 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b9 = 8475868
	aS = 0
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ca == aS {
		ab = b9
		ac = aS
		goto q
	}
	aT = F + 1
	G = b9
	aU = ca
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = aU & 255
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aW != 0 {
		goto af
	}
	ab = G
	ac = aV
q:
	m.StepsLeft = b - 1
	eG = Fn7086(m, ac)
	a = m.M
	b = m.StepsLeft
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	m.StepsLeft = b - 1
	eI = Fn7086(m, eH)
	a = m.M
	b = m.StepsLeft
	if eG-eI == 0 {
		goto A
	}
	ce = 8403775
	aX = 0
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cf == aX {
		ad = ce
		ae = aX
		goto r
	}
	aY = F + 1
	H = ce
	aZ = cf
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = aZ & 255
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a1 != 0 {
		goto ah
	}
	ad = H
	ae = a0
r:
	m.StepsLeft = b - 1
	eL = Fn7086(m, ae)
	a = m.M
	b = m.StepsLeft
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	m.StepsLeft = b - 1
	eN = Fn7086(m, eM)
	a = m.M
	b = m.StepsLeft
	if eL-eN == 0 {
		goto A
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = b8 | 8192
y:
	if l0 == 0 {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+128))
	eR = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	if eR != 10 {
		goto n
	}
	cn = cm + 16
	co = 8471418
	if cn != co {
		goto ai
	}
	a5 = 0
B:
	if a5 != 0 {
		goto n
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+125)))
	if eU&32 != 0 {
		goto n
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eV + 16
	m.StepsLeft = b - 1
	Fn5342(m, 32, 8483663, c+64)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 10154256
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = 0
	eX = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = eX | 8192
n:
	o = c + 120
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(af)
	*(*uint16)(unsafe.Add(a, uint32(o)+1)) = uint16(af)
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if a6 == af {
		goto o
	}
	a7 = 12
	cs = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(cs) < uint32(a7) {
		goto aj
	}
	I = a7
ak:
	a8 = af
	a9 = a6 + 8
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I<<1 == a8 {
		goto am
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a9)))
	ct = a8 + 2
	eZ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = int32(int64(int32(uint32(eY)>>19)&192<<(uint(ct)%32)) | int64(eZ))
	a8 = ct
	a9 = a9 + 16
	goto al
N:
	q = 32
	goto O
P:
	A = l2
	goto Q
v:
	m.G0 = c + 288
	m.StepsLeft = b
	return d4
C:
	d4 = -1
	goto v
D:
	m.StepsLeft = b - 1
	Fn3511(m, l1, r, A)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto C
p:
	P = d
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	if n == 0 {
		goto D
	}
	if n&3 == 0 {
		z = n
		goto e
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if gl != 0 {
		goto ao
	}
	R = n - n
ap:
	m.StepsLeft = b - 1
	l = Fn5415(m, R&-8+24)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dQ
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	dR = l + 16
	dS = *(*int32)(unsafe.Add(a, uint32(P)))
	az = dQ
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = dS + az
	if uint32(dS+R) <= uint32(dT) {
		goto ar
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(dR+az))) = uint8(gt)
	az = az + 1
	goto aq
as:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	goto p
f:
	bL = B - i
	goto S
c:
	bC = s + -5
	bD = s + -4
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = 4
	bF = bC + bE
	aE = bD + bE
	bG = *(*int32)(unsafe.Add(a, uint32(aE)))
	bH = -2139062144
	if (16843008-bG|bG)&bH == bH {
		bC = bF
		bD = aE
		goto at
	}
	bI = bF
	aF = aE
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = 1
	bK = bI + bJ
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if eg != 0 {
		bI = bK
		aF = aF + bJ
		goto au
	}
	B = bK
	goto f
R:
	S = i + 1
	if S&3 == 0 {
		s = S
		goto c
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ed == 0 {
		B = S
		goto f
	}
	T = i + 2
	if T&3 == 0 {
		s = T
		goto c
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ee == 0 {
		B = T
		goto f
	}
	bB = 3
	U = i + bB
	if U&bB == 0 {
		s = U
		goto c
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if ef == 0 {
		B = U
		goto f
	}
	aD = i + 4
	if aD&3 != 0 {
		B = aD
		goto f
	}
	s = aD
	goto c
g:
	bW = C - j
	goto V
d:
	bN = t + -5
	bO = t + -4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = 4
	bQ = bN + bP
	aI = bO + bP
	bR = *(*int32)(unsafe.Add(a, uint32(aI)))
	bS = -2139062144
	if (16843008-bR|bR)&bS == bS {
		bN = bQ
		bO = aI
		goto av
	}
	bT = bQ
	aJ = aI
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = 1
	bV = bT + bU
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if em != 0 {
		bT = bV
		aJ = aJ + bU
		goto aw
	}
	C = bV
	goto g
U:
	V = j + 1
	if V&3 == 0 {
		t = V
		goto d
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if ej == 0 {
		C = V
		goto g
	}
	W = j + 2
	if W&3 == 0 {
		t = W
		goto d
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ek == 0 {
		C = W
		goto g
	}
	bM = 3
	X = j + bM
	if X&bM == 0 {
		t = X
		goto d
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if el == 0 {
		C = X
		goto g
	}
	aH = j + 4
	if aH&3 != 0 {
		C = aH
		goto g
	}
	t = aH
	goto d
a:
	m.StepsLeft = b
	return 0
W:
	b0 = Y + 16
	b1 = bZ - D
	if uint32(b1) < uint32(b0) {
		goto ax
	}
	aN = b1
ay:
	m.StepsLeft = b - 1
	u = Fn5415(m, aN)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = D
	*(*int32)(unsafe.Add(a, _consts[51])) = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = u + aN
	b2 = u + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = b2 + Y
	Z = b2
	goto X
ax:
	aN = b0
	goto ay
Y:
	if v&7 != 0 {
		E = v
		goto x
	}
	if l0 == 0 {
		aP = v
		goto E
	}
	if v == 2048 {
		aP = v
		goto E
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ez
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ey + 16
	m.StepsLeft = b - 1
	Fn5342(m, q, 8480650, c+112)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = eB
E:
	E = aP | 1
	goto x
b:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	fh = Fn5184(m, fg, ea)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	f = m.T0[fj].(func(*base.Module, int32) int32)(m, fh)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn7236(m, 88)
	a = m.M
	b = m.StepsLeft
	base.MemoryCopy(m, k, c+120, int32(88))
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = k
	m.StepsLeft = b - 1
	fl = Fn5225(m, A, f, c+272)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if fl != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn7239(m, k)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cF&64 != 0 {
		goto p
	}
	fn = *(*int32)(unsafe.Add(a, uint32(f)))
	cG = fn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cG
	if cG != 0 {
		goto p
	}
	if cF&128 == 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
	goto p
F:
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fe
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cD
	m.StepsLeft = b - 1
	Fn5342(m, q, 8410264, c+48)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = F
	m.StepsLeft = b - 1
	Fn5345(m, 16, 8484541, c+96)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if l0 != 0 {
		goto aA
	}
	cj = 8581403
	ck = cj
	cl = cj
aB:
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = eP
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cl
	m.StepsLeft = b - 1
	Fn5342(m, 32, 8562826, c+80)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 0
	goto y
aa:
	b4 = aa
	goto ab
aC:
	ab = cc
	ac = aS
	goto q
af:
	if aU&255 == aW {
		goto aD
	}
	m.StepsLeft = b - 1
	eE = Fn7086(m, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eF = Fn7086(m, aW)
	a = m.M
	b = m.StepsLeft
	if eE != eF {
		ab = G
		ac = aV
		goto q
	}
aD:
	cb = 1
	cc = G + cb
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if cd != 0 {
		aT = aT + cb
		G = cc
		aU = cd
		goto ae
	}
	goto aC
aE:
	ad = ch
	ae = aX
	goto r
ah:
	if aZ&255 == a1 {
		goto aF
	}
	m.StepsLeft = b - 1
	eJ = Fn7086(m, a0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eK = Fn7086(m, a1)
	a = m.M
	b = m.StepsLeft
	if eJ != eK {
		ad = H
		ae = a0
		goto r
	}
aF:
	cg = 1
	ch = H + cg
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if ci != 0 {
		aY = aY + cg
		H = ch
		aZ = ci
		goto ag
	}
	goto aE
aA:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ck = 8550478
	cl = eO + 16
	goto aB
ai:
	a2 = cn
	a3 = co
	a4 = 10
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 == 0 {
		goto aH
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	cp = 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+uint32(_consts[52]))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[52]))))
	if cq == cr {
		a2 = a2 + cp
		a3 = a3 + cp
		a4 = a4 + -1
		goto aG
	}
	a5 = cq - cr
	goto B
aH:
	a5 = 0
	goto B
aI:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cv&64 == 0 {
		goto aJ
	}
	if l0 == 0 {
		goto aK
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cx = cw & 1
	if cx != 0 {
		goto aL
	}
	cy = 80
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cw | cy
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if e2&16 == 0 {
		goto b
	}
	if cx != 0 {
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cD = e3 + 16
	cE = 8550478
	goto F
o:
	goto aI
aj:
	I = cs
	goto ak
am:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if e0&64 == 0 {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a6+I<<4)+8))
	if cu&100663296 == 0 {
		goto o
	}
	ba = I<<1 + 2
	bb = a7 - I
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bb == 0 {
		goto o
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = int32(int64(e1) | int64(int32(uint32(cu)>>19)&192<<(uint(ba)%32)))
	ba = ba + 2
	bb = bb + -1
	goto aN
aK:
	cC = 8581403
	if cv&16 != 0 {
		cD = cC
		cE = cC
		goto F
	}
	goto b
aJ:
	if l0 == 0 {
		goto aO
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if e4&1 == 0 {
		goto aP
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e6
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e5 + 16
	m.StepsLeft = b - 1
	Fn5342(m, q, 8563323, c+32)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto C
aL:
	cy = 16
	goto aM
G:
	fb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fb
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	m.StepsLeft = b - 1
	Fn5342(m, q, 8452771, c)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto D
aP:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if e9 != 0 {
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cA = 8550478
	cB = fa + 16
	goto G
aO:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if e8 != 0 {
		goto b
	}
	cz = 8581403
	cA = cz
	cB = cz
	goto G
az:
	cH = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if cH == 0 {
		goto H
	}
	ag = cH
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cI == 0 {
		goto aR
	}
	fo = 0
	ah = *(*int32)(unsafe.Add(a, _consts[54]))
	fp = *(*int32)(unsafe.Add(a, _consts[55]))
	if ah != fp {
		cL = ah
		cM = cI
		goto aS
	}
	if ah != 0 {
		goto aT
	}
	bc = 8
aU:
	*(*int32)(unsafe.Add(a, _consts[55])) = bc
	fq = 0
	fr = *(*int32)(unsafe.Add(a, _consts[56]))
	cJ = 2
	cK = 4
	m.StepsLeft = b - 1
	fs = Fn7241(m, fr, bc<<(uint(cJ)%32)|cK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[56])) = fs
	ft = *(*int32)(unsafe.Add(a, _consts[57]))
	fu = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	fv = Fn7241(m, ft, fu<<(uint(cJ)%32)+cK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[57])) = fv
	fw = *(*int32)(unsafe.Add(a, _consts[54]))
	fx = *(*int32)(unsafe.Add(a, uint32(ag)))
	cL = fw
	cM = fx
aS:
	fy = 0
	fz = *(*int32)(unsafe.Add(a, _consts[56]))
	cN = 2
	*(*int32)(unsafe.Add(a, uint32(fz+cL<<(uint(cN)%32)))) = cM
	fA = *(*int32)(unsafe.Add(a, _consts[57]))
	fB = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(fA+fB<<(uint(cN)%32)))) = k
	fC = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = fC + 1
	ag = ag + 8
	goto aQ
H:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	be = int32(uint32(bd)>>14)&1 + fH
	ai = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if ai == 0 {
		goto I
	}
	if be == 0 {
		goto I
	}
	bf = be
	bg = ai + 8
	aj = bd
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf == 0 {
		cS = aj
		goto J
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if fI&33554431 == 0 {
		cR = aj
		goto aW
	}
	cQ = aj | 256
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cQ
	cR = cQ
aW:
	bf = bf + -1
	bg = bg + 16
	aj = cR
	goto aV
aR:
	cO = 0
	fD = *(*int32)(unsafe.Add(a, _consts[56]))
	fE = *(*int32)(unsafe.Add(a, _consts[54]))
	cP = 2
	*(*int32)(unsafe.Add(a, uint32(fD+fE<<(uint(cP)%32)))) = cO
	fF = *(*int32)(unsafe.Add(a, _consts[57]))
	fG = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(fF+fG<<(uint(cP)%32)))) = cO
	goto H
aT:
	bc = ah << 1
	goto aU
s:
	if l0 == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn3509(m, l0, k, f, 16)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3510(m, l0, k, f)
	a = m.M
	b = m.StepsLeft
aX:
	au = r + 1
	av = d + 28
	dE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dE&64 != 0 {
		r = au
		d = av
		goto m
	}
	gi = *(*int32)(unsafe.Add(a, uint32(f)))
	dF = gi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dF
	if dF != 0 {
		r = au
		d = av
		goto m
	}
	if dE&128 == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
	r = au
	d = av
	goto m
J:
	if cS&8448 == 0 {
		goto s
	}
	cT = be + 1
	bh = cT << 4
	m.StepsLeft = b - 1
	bi = Fn7236(m, bh)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto aZ
	}
	base.MemoryCopy(m, bi, ai+-16, bh)
aZ:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = bi + 16
	ak = 0
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == cT {
		goto s
	}
	g = bi + ak<<4
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if al&8388608 == 0 {
		N = al
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = al & -8388609
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = 1
	cU = h
	bj = 12
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = 124
	m.StepsLeft = b - 1
	cW = Fn7212(m, cU, cV)
	a = m.M
	b = m.StepsLeft
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if fJ == cV {
		goto a2
	}
	bk = 0
a3:
	if bk == 0 {
		goto a4
	}
	cX = 1
	am = am + cX
	cU = bk + cX
	bj = bj + 8
	goto a1
I:
	if ai == 0 {
		goto s
	}
	cS = bd
	goto J
t:
	if N&2097152 == 0 {
		dr = N
		goto a5
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[58]))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+252))
	dq = N | 16777344
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f5
	dr = dq
a5:
	ds = g + 4
	if dr&4194304 == 0 {
		goto a6
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = dt + 4
	f6 = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = du + f6<<3
	dw = du
a7:
	y = dw
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if dx&16777216 == 0 {
		goto a9
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(y)))
	f8 = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	dy = m.T0[f8].(func(*base.Module, int32) int32)(m, f7)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5360(m, dy)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dy
K:
	dD = y + 8
	if uint32(dD) < uint32(dv) {
		y = dD
		goto a8
	}
	ak = ak + 1
	goto a0
a4:
	if am != 1 {
		goto ba
	}
	if h&3 == 0 {
		w = h
		goto h
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fK != 0 {
		goto bb
	}
	c8 = h - h
bc:
	fP = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	c9 = m.T0[fP].(func(*base.Module, int32, int32, int32) int32)(m, h, c8, 1)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5360(m, c9)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c9
	fS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	da = fS | 16777216
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = da
	N = da
	goto t
a2:
	bk = cW
	goto a3
ba:
	m.StepsLeft = b - 1
	bo = Fn7236(m, bj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(bo))) = am
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = al&-29622273 | 4456448
	e = h
	aq = bo + 4
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = 0
	fU = *(*int32)(unsafe.Add(a, _consts[49]))
	db = 124
	m.StepsLeft = b - 1
	dc = Fn7212(m, e, db)
	a = m.M
	b = m.StepsLeft
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if fV == db {
		goto be
	}
	K = fT
bf:
	if K == 0 {
		goto bg
	}
	do = K - e
bh:
	m.StepsLeft = b - 1
	dp = m.T0[fU].(func(*base.Module, int32, int32, int32) int32)(m, e, do, 1)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5360(m, dp)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = 16777216
	*(*int32)(unsafe.Add(a, uint32(aq))) = dp
	if K != 0 {
		e = K + 1
		aq = aq + 8
		goto bd
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = f3
	goto t
i:
	c8 = J - h
	goto bc
h:
	cZ = w + -5
	c0 = w + -4
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = 4
	c2 = cZ + c1
	bm = c0 + c1
	c3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	c4 = -2139062144
	if (16843008-c3|c3)&c4 == c4 {
		cZ = c2
		c0 = bm
		goto bi
	}
	c5 = c2
	bn = bm
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = 1
	c7 = c5 + c6
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if fO != 0 {
		c5 = c7
		bn = bn + c6
		goto bj
	}
	J = c7
	goto i
bb:
	an = h + 1
	if an&3 == 0 {
		w = an
		goto h
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if fL == 0 {
		J = an
		goto i
	}
	ao = h + 2
	if ao&3 == 0 {
		w = ao
		goto h
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if fM == 0 {
		J = ao
		goto i
	}
	cY = 3
	ap = h + cY
	if ap&cY == 0 {
		w = ap
		goto h
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if fN == 0 {
		J = ap
		goto i
	}
	bl = h + 4
	if bl&3 != 0 {
		J = bl
		goto i
	}
	w = bl
	goto h
bg:
	if e&3 == 0 {
		x = e
		goto j
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if fW != 0 {
		goto bk
	}
	dn = e - e
bl:
	do = dn
	goto bh
be:
	K = dc
	goto bf
k:
	dn = L - e
	goto bl
j:
	de = x + -5
	df = x + -4
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = 4
	dh = de + dg
	bq = df + dg
	di = *(*int32)(unsafe.Add(a, uint32(bq)))
	dj = -2139062144
	if (16843008-di|di)&dj == dj {
		de = dh
		df = bq
		goto bm
	}
	dk = dh
	br = bq
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = 1
	dm = dk + dl
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if f0 != 0 {
		dk = dm
		br = br + dl
		goto bn
	}
	L = dm
	goto k
bk:
	ar = e + 1
	if ar&3 == 0 {
		x = ar
		goto j
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if fX == 0 {
		L = ar
		goto k
	}
	as = e + 2
	if as&3 == 0 {
		x = as
		goto j
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if fY == 0 {
		L = as
		goto k
	}
	dd = 3
	at = e + dd
	if at&dd == 0 {
		x = at
		goto j
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if fZ == 0 {
		L = at
		goto k
	}
	bp = e + 4
	if bp&3 != 0 {
		L = bp
		goto k
	}
	x = bp
	goto j
a6:
	dv = g + 12
	dw = ds
	goto a7
a9:
	if dx&4194304 == 0 {
		goto K
	}
	dz = *(*int32)(unsafe.Add(a, uint32(y)))
	dA = dz + 4
	gb = *(*int32)(unsafe.Add(a, uint32(dz)))
	O = dA
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(O+7))))
	if gc&1 == 0 {
		goto bp
	}
	gd = *(*int32)(unsafe.Add(a, uint32(O)))
	ge = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	dB = m.T0[ge].(func(*base.Module, int32) int32)(m, gd)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5360(m, dB)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dB
bp:
	dC = O + 8
	if uint32(dC) < uint32(dA+gb<<3) {
		O = dC
		goto bo
	}
	goto K
aY:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	r = au
	d = av
	goto m
l:
	R = Q - n
	goto ap
e:
	dH = z + -5
	dI = z + -4
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = 4
	dK = dH + dJ
	bt = dI + dJ
	dL = *(*int32)(unsafe.Add(a, uint32(bt)))
	dM = -2139062144
	if (16843008-dL|dL)&dM == dM {
		dH = dK
		dI = bt
		goto bq
	}
	dN = dK
	bu = bt
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = 1
	dP = dN + dO
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if gq != 0 {
		dN = dP
		bu = bu + dO
		goto br
	}
	Q = dP
	goto l
ao:
	aw = n + 1
	if aw&3 == 0 {
		z = aw
		goto e
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if gm == 0 {
		Q = aw
		goto l
	}
	ax = n + 2
	if ax&3 == 0 {
		z = ax
		goto e
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if gn == 0 {
		Q = ax
		goto l
	}
	dG = 3
	ay = n + dG
	if ay&dG == 0 {
		z = ay
		goto e
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if gp == 0 {
		Q = ay
		goto l
	}
	bs = n + 4
	if bs&3 != 0 {
		Q = bs
		goto l
	}
	z = bs
	goto e
bs:
	dU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dU != 0 {
		bv = dU
		goto bt
	}
	m.StepsLeft = b - 1
	gv = Fn5285(m, l)
	a = m.M
	b = m.StepsLeft
	gw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bv = gw
bt:
	bw = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gx = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bw+(gx|bv)<<2)))
	if dV == -1 {
		goto L
	}
	bx = bw + dV
	dW = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	if dW == l {
		bz = bx
		goto M
	}
	aA = bx
	aB = dW
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if gy != bv {
		goto u
	}
	if aB == 0 {
		goto u
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dX != gz {
		goto u
	}
	m.StepsLeft = b - 1
	gA = Fn7207(m, aB+16, l+16, dX)
	a = m.M
	b = m.StepsLeft
	if gA == 0 {
		bz = aA
		goto M
	}
u:
	dY = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if dY == -1 {
		goto L
	}
	by = bw + dY
	dZ = *(*int32)(unsafe.Add(a, uint32(by)+20))
	if dZ != l {
		aA = by
		aB = dZ
		goto bu
	}
	bz = by
M:
	d0 = bz
bv:
	if d0 == 0 {
		goto bw
	}
	if l0 != 0 {
		goto bx
	}
	d1 = 8581403
	d2 = d1
	d3 = d1
by:
	gC = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gC
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d3
	m.StepsLeft = b - 1
	Fn5342(m, q, 8426720, c+16)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
bw:
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	P = P + 28
	goto an
ar:
	gu = 0
	*(*uint8)(unsafe.Add(a, uint32(dR+R))) = uint8(gu)
	goto bs
L:
	d0 = 0
	goto bv
bx:
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d2 = 8550478
	d3 = gB + 16
	goto by
}
func Fn4948(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bd, c, V, be, r, o, p, W, z, X, Y, A, i, bf, d, Z int32
	var s, B, aa, C, bg, bh, bi, bj, D, bk, t, bl, ab, E, bm, j int32
	var bn, ac, ad, ae, F, G, H, bo, bp, af, ag, ah, I, bq, J, k int32
	var l, br, bs, ai, bt, bu, bv, aj, bw, bx, by, bz, ak, bA, bB, al int32
	var bC, bD, bE, bF, bG, h, am, bH, an, ao, bI, bJ, ap, bK, aq, bL int32
	var bM, K, bN, g, bO, ar, as, bP, bQ, L, N, bR, at, O, au, u int32
	var v, bS, av, bT, bU, aw, P, ax, Q, ay, az, R, bV, f, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, w, ca, cb, cc int32
	var cd, q, ce, cf, cg, ch, ci, cj, aA, aB, ck, aC, cl, aD, cm, x int32
	var S, T, aE, cn, aF, co, cp, cq, cr, cs, aG, aH, aI, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, y, cG, cH, aJ, cI, aK int32
	var cJ, aL, aM, cK, cL, aN, cM, aO, cN, cO, cP, cQ, aP, cR, aQ, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, e, c1, aR, aS, c2, c3, c4, aT int32
	var c5, c6, c7, c8, c9, da, db, dc, aU, aV, aW, aX, aY, aZ, a0, dd int32
	var de, df, a1, dg, dh, a2, di, dj, dk, dl, dm, dn, n, do, dp, a3 int32
	var dq, dr, ds, dt, du, a4, a5, a6, dv, dw, dx, U, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, a7, dK, a8, dL, dM, dN, a9, dO int32
	var dP, ba, bb, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, bc int64
	_, _, _, _, _, _ = bH, bP, dc, du, dC, dN
	bd = m.G0
	c = bd - 144
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	p = *(*int32)(unsafe.Add(a, _consts[51]))
	W = *(*int32)(unsafe.Add(a, uint32(p)+4))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(W-z) < 328 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 328
	d = z
u:
	Z = *(*int32)(unsafe.Add(a, _consts[59]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s&4 != 0 {
		goto v
	}
	if Z != 0 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if s&268435456 == 0 {
		goto x
	}
	C = 8487398
j:
	m.StepsLeft = b - 1
	Fn4867(m, B, C)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bh = Fn4951(m, B)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	D = m.T0[bj].(func(*base.Module, int32) int32)(m, bh)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn5184(m, D, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[60]))
	if ab == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	E = Fn5197(m, ab, B)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if E == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if j != bn {
		goto l
	}
	ac = 16
	ad = t + ac
	ae = E + ac
	if ad != ae {
		goto y
	}
	I = 0
m:
	if I != 0 {
		goto l
	}
k:
	m.StepsLeft = b - 1
	Fn4952(m, t, 1)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	az = t
	R = D
z:
	bV = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	f = m.T0[bV].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	bX = 2
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = f
	m.StepsLeft = b - 1
	Fn4912(m, d, 1)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if bZ&4 != 0 {
		goto A
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn5360(m, b0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
A:
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if b2&128 == 0 {
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b3 | 1024
	m.StepsLeft = b - 1
	b4 = Fn5359(m)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = b4
	m.StepsLeft = b - 1
	b6 = Fn5359(m)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = b6
B:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b8 | b9
	w = *(*int32)(unsafe.Add(a, _consts[62]))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if ca&64 != 0 {
		goto C
	}
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cb + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = w
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = cd
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q == 0 {
		goto D
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if ce&64 != 0 {
		goto E
	}
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cf + 1
E:
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = q
D:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if cg&4 == 0 {
		goto F
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ch | 536870912
F:
	if o == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	ci = Fn4953(m, o, 8487264)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ci
G:
	*(*int32)(unsafe.Add(a, _consts[59])) = d
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aA == 0 {
		goto H
	}
	aB = 0
	m.StepsLeft = b - 1
	Fn4954(m, d+300, aA, aB, 1, aB)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
H:
	if r == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, _consts[59]))
	cl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	aD = Fn5415(m, cl<<3)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	x = aD
	S = 0
	T = r + 12
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aE) <= uint32(S) {
		goto J
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	aF = Fn4953(m, cn, 8487518)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	m.StepsLeft = b - 1
	cp = Fn5184(m, aF, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = cp
	x = x + 8
	S = S + 1
	T = T + 4
	goto I
t:
	X = W - p
	Y = 344
	if uint32(Y) < uint32(X) {
		goto K
	}
	A = Y
L:
	m.StepsLeft = b - 1
	i = Fn5415(m, A)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[51])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + A
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 344
	d = i + 16
	goto u
K:
	A = X
	goto L
a:
	m.StepsLeft = b
	return
o:
	bc = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bc
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bc
	m.StepsLeft = b - 1
	dT = Fn4900(m, c+64, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dT + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8458706, c+48)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = D + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8558874, c+80)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8501119, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = J
	k = J
	l = J
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto d
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if br&64 != 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
d:
	if k == 0 {
		goto e
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bu&64 != 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = bv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
e:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, _consts[63]))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+100))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ak == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	bA = Fn4953(m, ak, 8487264)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	h = bA
p:
	am = 16
	bH = 348
	an = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(c+112))) = an
	*(*int32)(unsafe.Add(a, _consts[64])) = an + 1
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = h + am
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bz + am
	m.StepsLeft = b - 1
	bI = Fn5314(m, ao, 8395127, c+96)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ap&64 != 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto f
	}
	if ap&128 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
f:
	bM = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	K = m.T0[bM].(func(*base.Module, int32) int32)(m, bI)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn5184(m, K, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[65]))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if as != 0 {
		L = as
		goto P
	}
	m.StepsLeft = b - 1
	bP = Fn5285(m, g)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = bQ
P:
	N = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	at = *(*int32)(unsafe.Add(a, uint32(N+(bR|L)<<2)))
	if at == -1 {
		goto q
	}
	O = N + at
	au = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if au == g {
		Q = O
		goto r
	}
	u = O
	v = au
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bS != L {
		goto g
	}
	if v == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if av != bT {
		goto g
	}
	m.StepsLeft = b - 1
	bU = Fn7207(m, v+16, g+16, av)
	a = m.M
	b = m.StepsLeft
	if bU == 0 {
		Q = u
		goto r
	}
g:
	aw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aw == -1 {
		goto q
	}
	P = N + aw
	ax = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if ax != g {
		u = P
		v = ax
		goto Q
	}
	Q = P
r:
	ay = Q
R:
	if ay != 0 {
		k = g
		l = K
		goto M
	}
	az = g
	R = K
	goto z
x:
	if s&1 != 0 {
		C = 8487515
		goto j
	}
	if s&2 != 0 {
		goto S
	}
	aa = 8487262
T:
	C = aa
	goto j
S:
	aa = 8487070
	goto T
y:
	F = ad
	G = ae
	H = j
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto V
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	af = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[52]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[52]))))
	if ag == ah {
		F = F + af
		G = G + af
		H = H + -1
		goto U
	}
	I = ag - ah
	goto m
V:
	I = base.B2i32(uint32(j) < uint32(j)) - base.B2i32(uint32(j) < uint32(j))
	goto m
N:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if al == 0 {
		bC = *(*int32)(unsafe.Add(a, _consts[58]))
		bD = *(*int32)(unsafe.Add(a, uint32(bC)+12))
		h = bD
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(al)+12))
	m.StepsLeft = b - 1
	bF = Fn4953(m, bE, 8487518)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	h = bF
	goto p
O:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto f
q:
	ay = 0
	goto R
n:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if cr&16 == 0 {
		goto W
	}
	if V == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn4955(m, c+136, V)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if aG&29360128 != 0 {
		goto o
	}
	aH = aG & 262143
	if aH == 16 {
		aI = 4
		goto Y
	}
	if aH != 64 {
		goto o
	}
	aI = 6
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = aI
	dW = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = dW
	m.StepsLeft = b - 1
	Fn3010(m, c+72, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
X:
	m.StepsLeft = b - 1
	Fn401(m, d)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn410(m, d)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
W:
	m.StepsLeft = b - 1
	Fn4949(m, be)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[66])) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cy&83 != 16 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn3088(m, d)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
Z:
	*(*int32)(unsafe.Add(a, _consts[59])) = Z
	if l2 == 0 {
		goto aa
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cA | 512
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if cB != 0 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if cC != 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+280))
	if cD != 0 {
		goto c
	}
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if cE&64 != 0 {
		goto c
	}
	if l2 == 0 {
		goto ab
	}
	if o == 0 {
		goto ac
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	y = Fn4822(m, cF, 0, 128)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+316))
	aJ = *(*int32)(unsafe.Add(a, _consts[67]))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cI != 1 {
		goto ad
	}
	aM = int32(uint32(aJ&16) >> 4)
ae:
	if aM != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	cK = Fn3104(m, d, y, f, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aN&64 != 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto b
	}
	if aN&128 == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 144
	m.StepsLeft = b
	return
J:
	*(*int32)(unsafe.Add(a, uint32(aC)+284)) = aD
	*(*int32)(unsafe.Add(a, uint32(aC)+268)) = aE
	goto n
c:
	m.StepsLeft = b - 1
	e = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR == 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	aS = Fn5184(m, aR, 0)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(c3)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aS
	c4 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if c4&64 != 0 {
		goto ah
	}
	aT = 262
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aT
	m.StepsLeft = b - 1
	c5 = Fn4920(m, c+120)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c5
ag:
	c7 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+25)) = uint8(c7)
	m.StepsLeft = b - 1
	c8 = Fn4957(m, c+116)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c8
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if da&4 == 0 {
		goto aj
	}
	db = 146
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(db)
	dc = 28
	aU = *(*int32)(unsafe.Add(a, _consts[63]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(aU)+52)) = aV + aW
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aV
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, _consts[63]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+44))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(aX)+44)) = aY + aZ
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a0)
	if a0 != aZ {
		goto ak
	}
	dd = *(*int32)(unsafe.Add(a, _consts[63]))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+120))
	df = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = de + df<<4
	dg = *(*int32)(unsafe.Add(a, uint32(a1)))
	dX = *(*int64)(unsafe.Add(a, uint32(a1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dX
	a2 = dg
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a2
	di = *(*int32)(unsafe.Add(a, _consts[65]))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = d
	m.StepsLeft = b - 1
	dk = Fn5225(m, di, dj, c+120)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R + 16
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8470432, c+32)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn3066(m, d)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3087(m, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c0 | 8
	goto c
ab:
	if o != 0 {
		goto c
	}
	goto s
ac:
	cO = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = d
	m.StepsLeft = b - 1
	cP = Fn5225(m, cO, f, c+120)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aP&64 != 0 {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto h
	}
	if aP&128 == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	Fn3066(m, d)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3087(m, d)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cV | 8
	cW = *(*int32)(unsafe.Add(a, uint32(c)+116))
	m.StepsLeft = b - 1
	Fn4898(m, d, cW)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
ad:
	aK = 0
	if aJ&8192 == aK {
		aL = aK
		goto an
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+316))
	aL = base.B2i32(cJ != cH)
an:
	aM = aL
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
am:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto h
ah:
	aT = 6
	goto ai
aj:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+116))
	n = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto i
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if do&64 != 0 {
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(n)))
	a3 = dp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, n)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
i:
	dr = *(*int32)(unsafe.Add(a, _consts[63]))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+100))
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	du = 348
	a4 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = a4 + 1
	a5 = 16
	*(*int32)(unsafe.Add(a, uint32(c+a5))) = a4
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dn + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dt
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ds + a5
	m.StepsLeft = b - 1
	dv = Fn5314(m, a6, 8395114, c)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	U = m.T0[dx].(func(*base.Module, int32) int32)(m, dv)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = d
	m.StepsLeft = b - 1
	dA = Fn5225(m, dz, U, c+120)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA == 0 {
		n = U
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = U
	m.StepsLeft = b - 1
	dC = Fn4957(m, c+136)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = 144
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(dE)
	if l2 == 0 {
		goto b
	}
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if dF&32 == 0 {
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if dG != 0 {
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if dH != 0 {
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+280))
	if dI != 0 {
		goto b
	}
	if o != 0 {
		goto ap
	}
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(dJ)
	a7 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = a7
	dK = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if dK&64 != 0 {
		goto aq
	}
	a8 = 262
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a8
	m.StepsLeft = b - 1
	dL = Fn4920(m, c+120)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dL
ap:
	dN = 28
	a9 = *(*int32)(unsafe.Add(a, _consts[63]))
	dO = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = dO | 65536
	dP = 145
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(dP)
	ba = *(*int32)(unsafe.Add(a, _consts[63]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+52))
	*(*int32)(unsafe.Add(a, uint32(ba)+52)) = bb + 4
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(dQ)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	goto b
ak:
	dh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = dh
	goto al
aq:
	a8 = 6
	goto ar
}
func Fn5012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bO, c, U, s, bP, bQ, bR, V, aC, bS, bT, aD, d, C, W, e int32
	var D, E, F, bU, aE, G, t, aF, X, Y, bV, aG, bW, aH, aI, aJ int32
	var u, aK, aL, H, Z, aa, v, k, l, bX, I, aM, aN, J, aO, K int32
	var L, bY, N, aP, n, aQ, bZ, aR, aS, aT, ab, ac, ad, b0, b1, aU int32
	var aV, aW, ae, aX, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, af, ag int32
	var cc, cd, aY, ce, cf, ah, cg, aZ, a0, ai, o, ch, a1, aj, ci, a2 int32
	var a3, p, cj, ck, cl, cm, cn, O, w, a4, x, a5, a6, a7, a8, a9 int32
	var ba, ak, bb, co, P, Q, R, cp, bc, cq, cr, cs, ct, cu, cv, S int32
	var y, bd, al, be, bf, am, q, cw, bg, f, bh, cx, bi, an, ao, cy int32
	var bj, cz, cA, bk, r, h, bl, bm, cB, bn, bo, bp, ap, aq, ar, cC int32
	var cD, bq, br, bs, as, cE, cF, i, bt, bu, cG, bv, bw, bx, at, au int32
	var av, cH, cI, by, bz, bA, aw, bB, cJ, cK, z, bC, ax, bD, bE, ay int32
	var j, cL, A, cM, bF, g, bG, bH, cN, az, B, aA, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY int32
	var bI, T, cZ, c0, c1, c2, c3, c4, bJ, aB, bK, c5, c6, c7, bL, c8 int64
	var c9, bM, bN int64
	_ = bX
	bO = m.G0
	c = bO - 176
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	s = U & 256
	if s == 0 {
		goto o
	}
	bP = U & 65279
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(bP)
o:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch bQ + -144 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	m.StepsLeft = b - 1
	Fn5015(m, c+168, l1)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	g = base.I32_wrap_i64(int64(uint64(bL) >> 32))
b:
	bG = g & 262143
	if s == 0 {
		goto r
	}
	if bG == 1022 {
		goto s
	}
r:
	bH = g & 2
	if s == 0 {
		goto t
	}
	if bH != 0 {
		goto u
	}
t:
	if s != 0 {
		goto e
	}
	if l2 == 0 {
		goto e
	}
	if bH != 0 {
		goto e
	}
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(cN)
e:
	if l2 != 0 {
		goto v
	}
	if s == 0 {
		B = bG
		aA = g
		goto w
	}
v:
	az = g | 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	B = az & 262143
	aA = az
w:
	if B&16384 == 0 {
		goto x
	}
	if B != 16384 {
		goto y
	}
	if aA&29360128 == 0 {
		goto c
	}
y:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8483955, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8483911, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8489363, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8463906, 0)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = r + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8483764, c+128)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bN = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = bN
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bN
	m.StepsLeft = b - 1
	cS = Fn4900(m, c+120, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cS + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8483764, c+112)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bM = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = bM
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = bM
	m.StepsLeft = b - 1
	cP = Fn4900(m, c+152, 0)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = cP + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8483764, c+144)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = (cv<<3 + 11) & -8
	y = *(*int32)(unsafe.Add(a, _consts[51]))
	bd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bd-al) < uint32(S) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al + S
	f = al
C:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = cx
	an = bh
	ao = l1 + 12
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(an) < uint32(bi) {
		goto E
	}
	if l2 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bj = cy&-30932993 | 5767168
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bj
	g = bj
	goto b
p:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = bR << 3
	aC = V | 4
	if uint32(V) < 32768 {
		goto G
	}
	m.StepsLeft = b - 1
	bS = Fn5415(m, aC)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	d = bS
H:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	W = d + 4
	e = C
	D = C
	E = 1
	F = C
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(D) < uint32(bU) {
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE == 0 {
		p = e
		goto K
	}
	G = (aE<<3 + 11) & -8
	t = *(*int32)(unsafe.Add(a, _consts[51]))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aF-X) < uint32(G) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = X + G
	aj = X
M:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = ci<<3 | 4
	if a2 == 0 {
		goto N
	}
	base.MemoryCopy(m, aj, d, a2)
N:
	a3 = e&-30670849 | 5505024
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	p = a3
K:
	if uint32(V) < 32768 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
O:
	if p&256 == 0 {
		g = p
		goto b
	}
	if p&32768 != 0 {
		goto P
	}
	if (E|base.B2i32(p&29360128 == 0))&1 != 0 {
		g = p
		goto b
	}
P:
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = bJ
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = bJ
	m.StepsLeft = b - 1
	ck = Fn4900(m, c+104, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ck + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8405388, c+96)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aD = c - (aC+15)&-16
	m.G0 = aD
	d = aD
	goto H
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8510425, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = a4
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bc
	c7 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = c7
	m.StepsLeft = b - 1
	cq = Fn4900(m, c+88, bc)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cq + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8405357, c+80)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8483998, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = P
	D = D + 1
	E = Q
	F = R
	goto I
S:
	m.StepsLeft = b - 1
	Fn5015(m, c+168, Y)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = aB
	O = base.I32_wrap_i64(int64(uint64(aB) >> 32))
	w = O & 262143
	if w == 1022 {
		goto R
	}
	a4 = w & e
	if a4 != 0 {
		goto Q
	}
	if e&8 == 0 {
		goto T
	}
	if w == 4 {
		goto h
	}
T:
	if e&4 == 0 {
		goto U
	}
	if w == 8 {
		goto h
	}
U:
	x = w | e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = O & -262144
	a5 = O & 29360128
	if a5 != 0 {
		goto V
	}
	P = x
	Q = E
	R = F
	goto d
L:
	aZ = G + 16
	a0 = aF - t
	if uint32(a0) < uint32(aZ) {
		goto W
	}
	ai = a0
X:
	m.StepsLeft = b - 1
	o = Fn5415(m, ai)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[51])) = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + ai
	a1 = o + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = a1 + G
	aj = a1
	goto M
J:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+12+D<<2)))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if bV != 145 {
		goto S
	}
	if e&29360128 == 0 {
		goto i
	}
	if e&4194304 != 0 {
		goto i
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_wrap_i64(int64(uint64(bI)>>32)) & -262144
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	aG = e&-29360129 | 4194304
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aG
	m.StepsLeft = b - 1
	Fn4955(m, c+168, Y)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = T
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	*(*int64)(unsafe.Add(a, uint32(W+aH<<3))) = T
	aJ = base.I32_wrap_i64(int64(uint64(T) >> 32))
	u = base.I32_wrap_i64(T)
	aK = 0
	aL = aI
	H = aK
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(H) < uint32(aL+-1) {
		goto Z
	}
	P = aG
	Q = aK
	R = 1
	goto d
aa:
	ah = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag + ah
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af + ah
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8432123, c+ah)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Z = W + H<<3
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aa&524288 == 0 {
		goto ab
	}
	v = *(*int32)(unsafe.Add(a, uint32(Z)))
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	bX = base.B2i32(uint32(k) < uint32(l))
	if uint32(k) < uint32(l) {
		goto ac
	}
	I = u
ad:
	aM = I + 4
	if uint32(k) < uint32(l) {
		goto ae
	}
	aN = l
af:
	if uint32(k) < uint32(l) {
		goto ag
	}
	J = v
ah:
	aO = J + 4
	K = aM
	L = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aM+aN<<3) <= uint32(K) {
		goto aj
	}
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	N = aO
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aO+bY<<3) <= uint32(N) {
		aX = L
		goto al
	}
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	n = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(K)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if n != bZ {
		goto j
	}
	aR = 16
	aS = aP + aR
	aT = aQ + aR
	if aS != aT {
		goto am
	}
	ae = 0
k:
	if ae != 0 {
		goto j
	}
	aX = L + 1
al:
	K = K + 8
	L = aX
	goto ai
l:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = cf
	H = H + 1
	goto Y
aj:
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if L != b3 {
		goto l
	}
	if uint32(l) <= uint32(k) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = v
	c1 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = c1
	m.StepsLeft = b - 1
	b4 = Fn4900(m, c+48, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = u
	c2 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = c2
	m.StepsLeft = b - 1
	b6 = Fn4900(m, c+40, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	af = b4
	ag = b6
ao:
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	if cc == cd {
		goto aa
	}
	aY = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af + aY
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag + aY
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8432063, c+32)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cZ = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(c))) = c0
	m.StepsLeft = b - 1
	Fn5014(m, c+8, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto l
ac:
	I = v
	goto ad
ae:
	aN = k
	goto af
ag:
	J = u
	goto ah
j:
	N = N + 8
	goto ak
am:
	ab = aS
	ac = aT
	ad = n
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 0 {
		goto aq
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aU = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[52]))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[52]))))
	if aV == aW {
		ab = ab + aU
		ac = ac + aU
		ad = ad + -1
		goto ap
	}
	ae = aV - aW
	goto k
aq:
	ae = base.B2i32(uint32(n) < uint32(n)) - base.B2i32(uint32(n) < uint32(n))
	goto k
an:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = u
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = c3
	m.StepsLeft = b - 1
	b8 = Fn4900(m, c+64, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = v
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = c4
	m.StepsLeft = b - 1
	ca = Fn4900(m, c+56, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	af = b8
	ag = ca
	goto ao
W:
	ai = aZ
	goto X
V:
	a6 = 0
	a7 = (base.B2i32(a5 == a6) | int32(uint32(O&2097152)>>21)) & E
	if (base.B2i32(e&29360128 != a6)|F)&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = base.I32_wrap_i64(aB)
		a8 = x | 16777216
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a8
		P = a8
		Q = a7
		R = 0
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a9 == 0 {
		goto ar
	}
	ak = a9
	bb = x
as:
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
	c5 = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(W+ak<<3))) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = c6
	m.StepsLeft = b - 1
	Fn5016(m, d, c+72)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	P = bb
	Q = a7
	R = F
	goto d
ar:
	bK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	ba = x&-29360129 | 4194304
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_wrap_i64(int64(uint64(bK)>>32)) & -262144
	ak = 1
	bb = ba
	goto as
B:
	be = S + 16
	bf = bd - y
	if uint32(bf) < uint32(be) {
		goto at
	}
	am = bf
au:
	m.StepsLeft = b - 1
	q = Fn5415(m, am)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[51])) = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + am
	bg = q + 16
	*(*int32)(unsafe.Add(a, uint32(q))) = bg + S
	f = bg
	goto C
at:
	am = be
	goto au
F:
	z = *(*int32)(unsafe.Add(a, _consts[51]))
	bC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bC-ax) < 16 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ax + 16
	A = ax
aw:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 5767168
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bF = cM&-30670849 | 5505024
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bF
	g = bF
	goto b
E:
	cz = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	Fn5015(m, c+160, cz)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if bk&2097152 != 0 {
		goto A
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if bk&31457279 == 0 {
		goto ax
	}
	if r == 0 {
		goto z
	}
ax:
	h = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bl = *(*int32)(unsafe.Add(a, _consts[58]))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+256))
	cB = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if h != cB {
		i = h
		bt = bl
		goto ay
	}
	bn = 16
	bo = r + bn
	bp = bm + bn
	if bo != bp {
		goto az
	}
	as = 0
m:
	if as == 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, _consts[58]))
	cF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = cF
	bt = cE
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+260))
	cG = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if i != cG {
		goto aA
	}
	bv = 16
	bw = r + bv
	bx = bu + bv
	if bw != bx {
		goto aB
	}
	aw = 0
n:
	if aw == 0 {
		goto g
	}
aA:
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bB + 1
	c8 = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(f+4+bB<<3))) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = c9
	m.StepsLeft = b - 1
	Fn5016(m, f, c+136)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = cK
	an = an + 1
	ao = ao + 4
	goto D
az:
	ap = bo
	aq = bp
	ar = h
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == 0 {
		goto aD
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bq = 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[52]))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+uint32(_consts[52]))))
	if br == bs {
		ap = ap + bq
		aq = aq + bq
		ar = ar + -1
		goto aC
	}
	as = br - bs
	goto m
aD:
	as = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto m
aB:
	at = bw
	au = bx
	av = i
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 0 {
		goto aF
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	by = 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[52]))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[52]))))
	if bz == bA {
		at = at + by
		au = au + by
		av = av + -1
		goto aE
	}
	aw = bz - bA
	goto n
aF:
	aw = base.B2i32(uint32(i) < uint32(i)) - base.B2i32(uint32(i) < uint32(i))
	goto n
av:
	bD = bC - z
	bE = 32
	if uint32(bE) < uint32(bD) {
		goto aG
	}
	ay = bE
aH:
	m.StepsLeft = b - 1
	j = Fn5415(m, ay)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[51])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + ay
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 32
	A = j + 16
	goto aw
aG:
	ay = bD
	goto aH
c:
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(U)
	m.G0 = c + 176
	m.StepsLeft = b
	return
x:
	if uint32(B) < 131072 {
		goto c
	}
	if B != 131072 {
		goto f
	}
	if aA&29360128 != 0 {
		goto f
	}
	goto c
	goto c
}
func Fn5490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b4, N, aP, d, s, aQ, b5, k, aR, aS, aT, aU, an, c, ao, e int32
	var aV, b6, b7, b8, O, aW, t, aX, ap, aY, aq, P, ar, b9, as, Q int32
	var R, ca, cb, cc, cd, ce, cf, at, aZ, cg, ch, a0, ci, cj, a1, ck int32
	var a2, u, a3, au, cl, cm, v, cn, a4, a5, a6, av, co, a7, cp, cq int32
	var a8, cr, a9, aw, ba, bb, ax, cs, w, bc, bd, ct, be, cu, ay, bf int32
	var cv, cw, cx, bg, cy, cz, az, aA, aB, S, x, bh, cA, cB, cC, y int32
	var j, cD, cE, cF, bi, bj, cG, cH, cI, i, cJ, bk, bl, cK, cL, bm int32
	var bn, bo, aC, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, bp, c0, c1, c2, c3, c4, c5, z, bq, c6, c7, c8, T, c9, da int32
	var U, br, db, A, bs, dc, dd, de, l, df, dg, dh, bt, bu, di, dj int32
	var dk, B, bv, dl, dm, dn, V, do, dp, W, bw, dq, C, bx, dr, ds int32
	var dt, n, du, dv, dw, by, bz, dx, dy, dz, D, bA, dA, dB, dC, X int32
	var dD, dE, Y, bB, dF, E, bC, dG, dH, dI, o, dJ, dK, dL, bD, bE int32
	var dM, dN, dO, Z, bF, dP, F, bG, dQ, dR, dS, p, dT, dU, dV, bH int32
	var bI, dW, dX, dY, G, bJ, dZ, d0, d1, aa, d2, d3, ab, bK, d4, H int32
	var bL, d5, d6, d7, q, d8, d9, ea, bM, bN, eb, ec, ed, I, bO, ee int32
	var ef, eg, ac, eh, ei, ad, bP, ej, J, bQ, ek, el, em, r, en, eo int32
	var ep, bR, bS, eq, er, es, K, bT, et, eu, ev, ae, ew, ex, ey, ez int32
	var bU, eA, eB, eC, eD, eE, eF, eG, aD, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, aE, aF, eP, aG, bV, eQ, af, ag, eR, bW, eS, bX, eT, bY, eU int32
	var ah, eV, eW, aH, eX, bZ, b0, b1, ai, eY, eZ, aI, e0, aj, e1, e2 int32
	var aJ, e3, e4, e5, e6, ak, e7, e8, aK, e9, f, L, aL, aM, b2, al int32
	var fa, fb, aN, fc, fd, fe, ff, fg, b3, am, fh, fi, aO, fj, g, h int32
	_, _, _, _, _, _, _, _ = dh, dw, dL, dV, ea, ep, eP, eQ
	b4 = m.G0
	N = b4 - 16
	m.G0 = N
	aP = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aP + 1
	if aP <= 999 {
		goto C
	}
	h = 4
c:
	m.G0 = N + 16
	m.StepsLeft = b
	return h
C:
	if l2 != 0 {
		goto D
	}
	d = 32
E:
	s = l0 + 20
	aQ = l0 + 45
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	k = l1
	aR = b5
	aS = 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = k + 3
	aU = aR&255 + -137
	if 6 < uint32(aU) {
		an = aT
		goto k
	}
	if int32(1)<<(uint(aU)%32)&99 == 0 {
		an = aT
		goto k
	}
	an = k + 5
k:
	c = an
	ao = aS
	e = 0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e&1 != 0 {
		goto G
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aV {
	case 0, 1, 2, 3, 12, 13, 14, 15, 18, 20, 22, 23, 24, 25, 26, 28, 31, 32, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 113, 114, 115, 116, 117, 125, 126, 139, 144, 145, 146, 147, 148, 149, 150, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166:
		goto l
	case 4, 5, 169, 170:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto K
	case 9:
		goto L
	case 10:
		goto M
	case 11:
		goto N
	case 16:
		goto O
	case 17, 21:
		goto P
	case 19:
		goto Q
	case 27:
		goto R
	case 29, 35, 36, 43:
		aG = c
		goto m
	case 30, 48, 49, 56:
		aE = c
		goto n
	case 33, 34, 37, 38, 42, 44:
		goto S
	case 39, 40, 45:
		goto T
	case 41:
		goto U
	case 46, 47, 50, 51, 55, 57:
		goto V
	case 52, 53, 58:
		goto W
	case 54:
		goto X
	case 85, 86, 89, 90, 94, 96:
		aC = c
		goto o
	case 87, 88, 95:
		goto Y
	case 91, 92, 97:
		goto Z
	case 93:
		goto aa
	default:
		h = 3
		goto c
	case 110:
		goto p
	case 111:
		ay = 0
		goto i
	case 112:
		goto ab
	case 118:
		goto ac
	case 119:
		goto ad
	case 120:
		ao = 2
		e = 1
		goto a
	case 121, 122, 123, 124:
		goto ae
	case 127, 131:
		goto af
	case 128, 129, 130, 132:
		goto ag
	case 133, 134, 135, 136, 137, 138, 140, 141, 142, 143:
		goto f
	case 151, 152, 153:
		goto ah
	case 167:
		goto ai
	}
D:
	d = 16
	goto E
e:
	e = 1
	goto a
b:
	c = g
	e = 0
	goto a
H:
	g = c + 1
	goto b
f:
	m.StepsLeft = b - 1
	b3 = Fn5490(m, l0, c, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	switch b3 + -1 {
	case 0:
		e = 1
		goto a
	case 1:
		goto aj
	default:
		h = b3
		goto c
	}
af:
	ak = c
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+2)))
	aK = ak + e7<<8 + e8
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if e9 == 120 {
		ak = aK
		goto ak
	}
	f = aK + 3
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aL = 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL&1 != 0 {
		goto al
	}
	aM = 0
	switch L + -6 {
	case 0, 1, 2, 3, 4, 5, 11, 13, 15, 23, 24, 29, 30, 35, 37, 42, 43:
		c = f
		e = aM
		goto a
	case 6, 7, 8, 9, 12, 14, 16, 17, 18, 19, 20, 21, 22, 25, 26, 27, 28, 31, 32, 33, 34, 36, 38, 39, 40, 41:
		goto f
	case 10:
		goto am
	default:
	}
	switch L + -54 {
	case 0, 2:
		c = f
		e = aM
		goto a
	default:
		goto f
	}
ac:
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	g = c + e6
	goto b
ad:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	g = c + e4<<8 + e5
	goto b
ag:
	aj = c
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	aJ = aj + e1<<8 + e2
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if e3 == 120 {
		aj = aJ
		goto an
	}
	g = aJ + 3
	goto b
ah:
	bZ = 1
	b0 = c + bZ
	m.StepsLeft = b - 1
	b1 = Fn5490(m, l0, b0, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if uint32(bZ) < uint32(b1+-1) {
		h = b1
		goto c
	}
	ai = b0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+2)))
	aI = ai + eY<<8 + eZ
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if e0 == 120 {
		ai = aI
		goto ao
	}
	g = aI + 3
	goto b
ai:
	ah = c + 1
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	aH = ah + eV<<8 + eW
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if eX == 120 {
		ah = aH
		goto ap
	}
	g = aH + 3
	goto b
S:
	bY = 0
	m.StepsLeft = b - 1
	eU = Fn5494(m, l0, c+1, bY, l2, l3)
	a = m.M
	b = m.StepsLeft
	c = eU
	e = bY
	goto a
V:
	bX = 1
	m.StepsLeft = b - 1
	eT = Fn5494(m, l0, c+bX, bX, l2, l3)
	a = m.M
	b = m.StepsLeft
	c = eT
	e = 0
	goto a
T:
	bW = 0
	m.StepsLeft = b - 1
	eS = Fn5494(m, l0, c+3, bW, l2, l3)
	a = m.M
	b = m.StepsLeft
	c = eS
	e = bW
	goto a
W:
	m.StepsLeft = b - 1
	eR = Fn5494(m, l0, c+3, 1, l2, l3)
	a = m.M
	b = m.StepsLeft
	c = eR
	e = 0
	goto a
h:
	c = af
	e = ag
	goto a
m:
	bV = 1
	m.StepsLeft = b - 1
	eQ = Fn5494(m, l0, aG+bV, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	af = aG
	ag = bV
	goto h
U:
	aG = c + 2
	goto m
n:
	aF = 1
	m.StepsLeft = b - 1
	eP = Fn5494(m, l0, aE+aF, aF, l2, l3)
	a = m.M
	b = m.StepsLeft
	af = aE
	ag = aF
	goto h
X:
	aE = c + 2
	goto n
Q:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	eG = eF | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(eG)
	aD = 1
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	eI = eH | aD
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(eI)
	if l2 == 0 {
		goto aq
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	eK = eJ | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(eK)
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	eM = eL | 14
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(eM)
	af = c
	ag = aD
	goto h
P:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	ey = ex | 60
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(ey)
	if l2 == 0 {
		goto ar
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	bU = 4
	eA = ez | bU
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(eA)
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	eC = eB | bU
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(eC)
	goto e
I:
	es = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == K {
		goto at
	}
	bT = l0 + 20 + K
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(es+576+K))))
	ev = et | (eu ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(ev)
	K = K + 1
	goto as
J:
	ei = m.G0
	ad = ei - 16
	m.G0 = ad
	bP = l0 + 20
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == J {
		goto av
	}
	bQ = bP + J
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ej+576+J))))
	em = ek | el
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(em)
	J = J + 1
	goto au
K:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == I {
		goto ax
	}
	bO = l0 + 20 + I
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ed+512+I))))
	eg = ee | (ef ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(eg)
	I = I + 1
	goto aw
L:
	d3 = m.G0
	ab = d3 - 16
	m.G0 = ab
	bK = l0 + 20
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == H {
		goto az
	}
	bL = bK + H
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+512+H))))
	d7 = d5 | d6
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(d7)
	H = H + 1
	goto ay
M:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == G {
		goto aB
	}
	bJ = l0 + 20 + G
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dY+672+G))))
	d1 = dZ | (d0 ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(d1)
	G = G + 1
	goto aA
N:
	dO = m.G0
	Z = dO - 16
	m.G0 = Z
	bF = l0 + 20
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == F {
		goto aD
	}
	bG = bF + F
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dP+672+F))))
	dS = dQ | dR
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(dS)
	F = F + 1
	goto aC
Y:
	g = c + 1
	goto b
aa:
	g = c + 3
	goto b
o:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	switch cM + -6 {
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
	case 5:
		goto aJ
	default:
		h = 0
		goto c
	case 11, 15:
		goto aK
	case 13:
		goto aL
	}
Z:
	aC = c + 2
	goto o
j:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bk = cJ + -98
	if 11 < uint32(bk) {
		c = i
		e = 1
		goto a
	}
	bl = int32(1) << (uint(bk) % 32)
	if bl&1331 != 0 {
		goto aM
	}
	if bl&2240 == 0 {
		c = i
		e = 1
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	bm = cK | cL
	bn = 0
	if bm != 0 {
		goto aN
	}
	bo = 5
aO:
	c = i + bo
	e = base.B2i32(bm != bn)
	goto a
aP:
	h = 3
	goto c
r:
	if l2 != 0 {
		goto aQ
	}
	x = 0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 32 {
		i = aB
		goto j
	}
	bh = s + x
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(S+x))))
	cC = cA | cB
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(cC)
	x = x + 1
	goto aR
p:
	aB = c + 33
	S = c + 1
	goto r
s:
	if aA != 0 {
		aB = az
		S = aA
		goto r
	}
	i = az
	goto j
i:
	if l2 == 0 {
		bg = aV
		goto aS
	}
	bf = -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bf
	*(*int32)(unsafe.Add(a, uint32(aQ)+3)) = bf
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	cw = cv | 240
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(cw)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bg = cx
aS:
	if bg&255 != 112 {
		goto p
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	az = c + cy<<8 + cz
	aA = ay
	goto s
ab:
	a2 = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if u&4 != 0 {
		h = a2
		goto c
	}
	if u&3 == 1 {
		h = a2
		goto c
	}
	a3 = c + 4
	au = u << 30 >> 31 & a3
	if l2 == 0 {
		ay = au
		goto i
	}
	if u&1 != 0 {
		ay = au
		goto i
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	v = a3 + u&2<<4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch cn {
	case 0:
		az = c + cl<<8 + cm
		aA = au
		goto s
	case 1:
		goto aT
	case 2:
		goto aU
	default:
		goto aP
	}
G:
	a0 = 120
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	a1 = k + ci<<8 + cj
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if ck == a0 {
		k = a1
		aR = a0
		aS = ao
		goto F
	}
	h = ao
	goto c
ae:
	h = 2
	goto c
aV:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	O = 10188704 + b8<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = O + 4
	t = *(*int32)(unsafe.Add(a, uint32(O)))
	if t == -1 {
		goto e
	}
	if l2 == 0 {
		goto aW
	}
	aX = N + 10
	ap = 0
	aY = *(*int32)(unsafe.Add(a, _consts[69]))
	if ap < aY {
		goto aX
	}
	aq = ap
aY:
	P = ap
	ar = 10181840
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == P {
		as = aq
		goto a0
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b9 < t {
		goto a1
	}
	as = P
a0:
	Q = t
	R = as
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R < 1 {
		goto a3
	}
	ca = Q&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(aX+R))) = uint8(ca)
	Q = int32(uint32(Q) >> 6)
	R = R + -1
	goto a2
l:
	h = 0
	goto c
O:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b7 == 10 {
		goto aV
	}
	goto l
R:
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	g = c + b6
	goto b
v:
	aZ = s + int32(uint32(at)>>3)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	ch = int32(int64(cg) | int64(int32(1)<<(uint(at&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(ch)
	O = aW
	goto u
aW:
	if uint32(t) < 256 {
		at = t
		goto v
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+51)))
	cf = ce | 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+51)) = uint8(cf)
	O = aW
	goto u
a4:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(N)+10)))
	at = cd
	goto v
aX:
	aq = aY
	goto aY
a1:
	P = P + 1
	ar = ar + 4
	goto aZ
a3:
	cb = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[71])))
	cc = cb | Q
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(cc)
	goto a4
aU:
	a8 = v + 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	a9 = a8
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = a9 + 1
	ba = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	if ba < -64 {
		a9 = aw
		goto a5
	}
	bb = aw
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = bb + 1
	cs = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	if cs < -64 {
		bb = ax
		goto a6
	}
	w = cr
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = 255
	if uint32(ba&bc) < uint32(w&bc) {
		v = ax
		goto t
	}
	bd = s + int32(uint32(w&248)>>3)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	be = 1
	cu = int32(int64(ct) | int64(be<<(uint(w&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(cu)
	w = w + be
	goto a7
aT:
	a4 = v + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a6 = a4
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = a6 + 1
	co = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	if co < -64 {
		a6 = av
		goto a8
	}
	a7 = s + int32(uint32(a5&248)>>3)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	cq = int32(int64(cp) | int64(int32(1)<<(uint(a5&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(cq)
	v = av
	goto t
aQ:
	y = 0
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y != 16 {
		goto ba
	}
	j = 128
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 255 < uint32(j) {
		i = aB
		goto j
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(j)>>3)))))
	if int32(uint32(cD)>>(uint(j&7)%32))&1 == 0 {
		bi = j
		goto bc
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	cF = int32(int64(cE) | int64(int32(1)<<(uint(int32(uint32(j)>>6))%32)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(cF)
	bi = j | 63
bc:
	j = bi + 1
	goto bb
ba:
	bj = s + y
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(S+y))))
	cI = cG | cH
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(cI)
	y = y + 1
	goto a9
aM:
	g = i + 1
	goto b
aN:
	bo = bn
	goto aO
d:
	g = aC + 2
	goto b
aJ:
	dE = m.G0
	Y = dE - 16
	m.G0 = Y
	bB = l0 + 20
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = 0
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == E {
		goto be
	}
	bC = bB + E
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dF+672+E))))
	dI = dG | dH
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(dI)
	E = E + 1
	goto bd
aI:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = 0
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == D {
		goto bg
	}
	bA = l0 + 20 + D
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dz+672+D))))
	dC = dA | (dB ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(dC)
	D = D + 1
	goto bf
aH:
	dp = m.G0
	W = dp - 16
	m.G0 = W
	bw = l0 + 20
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = 0
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == C {
		goto bi
	}
	bx = bw + C
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dq+512+C))))
	dt = dr | ds
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(dt)
	C = C + 1
	goto bh
aG:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = 0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == B {
		goto bk
	}
	bv = l0 + 20 + B
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dk+512+B))))
	dn = dl | (dm ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(dn)
	B = B + 1
	goto bj
aF:
	da = m.G0
	U = da - 16
	m.G0 = U
	br = l0 + 20
	db = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = 0
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == A {
		goto bm
	}
	bs = br + A
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(db+576+A))))
	de = dc | dd
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(de)
	A = A + 1
	goto bl
aE:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = 0
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == z {
		goto bo
	}
	bq = l0 + 20 + z
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c5+576+z))))
	c8 = c6 | (c7 ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(c8)
	z = z + 1
	goto bn
aK:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	cY = cX | 60
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(cY)
	if l2 == 0 {
		goto bp
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	bp = 4
	c0 = cZ | bp
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(c0)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	c2 = c1 | bp
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(c2)
	goto d
aL:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	cO = cN | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(cO)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	cQ = cP | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(cQ)
	if l2 != 0 {
		cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
		cS = cR | 4
		*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(cS)
		cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
		cU = cT | 14
		*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(cU)
		goto d
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	cW = cV | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(cW)
	goto d
bp:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	c4 = c3 | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c4)
	goto d
bo:
	if d == 32 {
		goto bq
	}
	T = 0
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T != 8 {
		c9 = 255
		*(*uint8)(unsafe.Add(a, uint32(l0+44+T))) = uint8(c9)
		T = T + 1
		goto br
	}
bq:
	goto d
bm:
	if d == 32 {
		goto w
	}
	l = 128
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 256 {
		goto w
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df+int32(uint32(l)>>3))+512)))
	if int32(uint32(dg)>>(uint(l&7)%32))&1 == 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	dh = Fn5488(m, l, U+10)
	a = m.M
	b = m.StepsLeft
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(U)+10)))
	bu = br + int32(uint32(bt)>>3)
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	dj = int32(int64(int32(1)<<(uint(bt&7)%32)) | int64(di))
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(dj)
bt:
	l = l + 1
	goto bs
w:
	m.G0 = U + 16
	goto d
bk:
	if d == 32 {
		goto bu
	}
	V = 0
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != 8 {
		do = 255
		*(*uint8)(unsafe.Add(a, uint32(l0+44+V))) = uint8(do)
		V = V + 1
		goto bv
	}
bu:
	goto d
bi:
	if d == 32 {
		goto x
	}
	n = 128
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 256 {
		goto x
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(n)>>3))+512)))
	if int32(uint32(dv)>>(uint(n&7)%32))&1 == 0 {
		goto bx
	}
	m.StepsLeft = b - 1
	dw = Fn5488(m, n, W+10)
	a = m.M
	b = m.StepsLeft
	by = int32(*(*uint8)(unsafe.Add(a, uint32(W)+10)))
	bz = bw + int32(uint32(by)>>3)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	dy = int32(int64(int32(1)<<(uint(by&7)%32)) | int64(dx))
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(dy)
bx:
	n = n + 1
	goto bw
x:
	m.G0 = W + 16
	goto d
bg:
	if d == 32 {
		goto by
	}
	X = 0
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X != 8 {
		dD = 255
		*(*uint8)(unsafe.Add(a, uint32(l0+44+X))) = uint8(dD)
		X = X + 1
		goto bz
	}
by:
	goto d
be:
	if d == 32 {
		goto y
	}
	o = 128
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 256 {
		goto y
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ+int32(uint32(o)>>3))+512)))
	if int32(uint32(dK)>>(uint(o&7)%32))&1 == 0 {
		goto bB
	}
	m.StepsLeft = b - 1
	dL = Fn5488(m, o, Y+10)
	a = m.M
	b = m.StepsLeft
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+10)))
	bE = bB + int32(uint32(bD)>>3)
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	dN = int32(int64(int32(1)<<(uint(bD&7)%32)) | int64(dM))
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(dN)
bB:
	o = o + 1
	goto bA
y:
	m.G0 = Y + 16
	goto d
aD:
	if d == 32 {
		goto z
	}
	p = 128
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 256 {
		goto z
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT+int32(uint32(p)>>3))+512)))
	if int32(uint32(dU)>>(uint(p&7)%32))&1 == 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	dV = Fn5488(m, p, Z+10)
	a = m.M
	b = m.StepsLeft
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+10)))
	bI = bF + int32(uint32(bH)>>3)
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	dX = int32(int64(int32(1)<<(uint(bH&7)%32)) | int64(dW))
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(dX)
bD:
	p = p + 1
	goto bC
z:
	m.G0 = Z + 16
	goto e
aB:
	if d == 32 {
		goto bE
	}
	aa = 0
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa != 8 {
		d2 = 255
		*(*uint8)(unsafe.Add(a, uint32(l0+44+aa))) = uint8(d2)
		aa = aa + 1
		goto bF
	}
bE:
	goto e
az:
	if d == 32 {
		goto A
	}
	q = 128
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 256 {
		goto A
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8+int32(uint32(q)>>3))+512)))
	if int32(uint32(d9)>>(uint(q&7)%32))&1 == 0 {
		goto bH
	}
	m.StepsLeft = b - 1
	ea = Fn5488(m, q, ab+10)
	a = m.M
	b = m.StepsLeft
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+10)))
	bN = bK + int32(uint32(bM)>>3)
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	ec = int32(int64(int32(1)<<(uint(bM&7)%32)) | int64(eb))
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(ec)
bH:
	q = q + 1
	goto bG
A:
	m.G0 = ab + 16
	goto e
ax:
	if d == 32 {
		goto bI
	}
	ac = 0
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac != 8 {
		eh = 255
		*(*uint8)(unsafe.Add(a, uint32(l0+44+ac))) = uint8(eh)
		ac = ac + 1
		goto bJ
	}
bI:
	goto e
av:
	if d == 32 {
		goto B
	}
	r = 128
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 256 {
		goto B
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(en+int32(uint32(r)>>3))+512)))
	if int32(uint32(eo)>>(uint(r&7)%32))&1 == 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	ep = Fn5488(m, r, ad+10)
	a = m.M
	b = m.StepsLeft
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+10)))
	bS = bP + int32(uint32(bR)>>3)
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	er = int32(int64(int32(1)<<(uint(bR&7)%32)) | int64(eq))
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(er)
bL:
	r = r + 1
	goto bK
B:
	m.G0 = ad + 16
	goto e
at:
	if d == 32 {
		goto bM
	}
	ae = 0
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae != 8 {
		ew = 255
		*(*uint8)(unsafe.Add(a, uint32(l0+44+ae))) = uint8(ew)
		ae = ae + 1
		goto bN
	}
bM:
	goto e
ar:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	eE = eD | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(eE)
	goto e
aq:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	eO = eN | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(eO)
	af = c
	ag = aD
	goto h
am:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if fg == 10 {
		c = f
		e = aM
		goto a
	}
	goto f
bO:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	f = f + fe<<8 + ff
	goto g
bP:
	fd = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	f = f + fd
	goto g
bQ:
	al = f
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(al)+2)))
	aN = al + fa<<8 + fb
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if fc == 120 {
		al = aN
		goto bR
	}
	f = aN + 3
	goto g
bS:
	f = f + 1
	goto g
al:
	b2 = 0
	switch L + -118 {
	case 0:
		goto bP
	case 1:
		goto bO
	case 2, 3, 4, 5, 6, 7, 8:
		aL = b2
		goto q
	case 9, 10, 11, 12, 13, 14:
		goto bQ
	default:
	}
	if uint32(L+-4) < 2 {
		goto bT
	}
	if 2 <= uint32(L+-169) {
		aL = b2
		goto q
	}
bT:
	goto bS
aj:
	am = c
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	aO = am + fh<<8 + fi
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if fj == 120 {
		am = aO
		goto bU
	}
	g = aO + 3
	goto b
}
func Fn5491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cg, n, a0, ch, ci, cj, a1, an, a2, a3, ao, E, f, d, ap, F int32
	var j, e, a4, aq, ar, as, a5, at, T, au, U, av, l, t, G, aw int32
	var ck, k, c, o, cl, cm, a6, cn, co, a7, cp, ax, V, cq, cr, ay int32
	var cs, ct, cu, a8, az, aA, a9, W, cv, cw, aB, cx, H, cy, cz, ba int32
	var X, cA, cB, aC, bb, bc, bd, cC, cD, cE, cF, Y, cG, cH, aD, cI int32
	var aE, aF, be, cJ, bf, cK, bg, aG, cL, cM, aH, bh, cN, cO, cP, cQ int32
	var bi, bj, bk, bl, bm, bn, cR, bo, cS, bp, cT, bq, cU, cV, cW, cX int32
	var w, cY, br, bs, bt, cZ, c0, bu, aI, c1, c2, bv, c3, c4, c5, c6 int32
	var Z, aJ, aa, ab, c7, c8, x, c9, bw, bx, g, p, da, db, dc, dd int32
	var de, by, bz, bA, df, dg, y, dh, bB, di, bC, dj, bD, dk, bE, I int32
	var dl, J, bF, dm, ac, dn, do, aK, dp, ad, dq, dr, aL, aM, bG, bH int32
	var bI, aN, aO, ae, aP, aQ, ds, dt, du, dv, dw, af, bJ, dx, dy, bK int32
	var dz, z, dA, dB, bL, ag, dC, dD, aR, dE, ah, dF, dG, ai, aS, aT int32
	var aU, aV, dH, dI, u, dJ, bM, aW, dK, bN, h, q, dL, dM, dN, dO int32
	var dP, bO, bP, bQ, dQ, dR, A, dS, bR, dT, bS, dU, bT, dV, bU, K int32
	var dW, L, bV, dX, aj, dY, dZ, ak, d0, bW, i, r, d1, d2, d3, d4 int32
	var d5, bX, bY, bZ, d6, d7, b0, d8, b1, d9, b2, ea, b3, eb, b4, N int32
	var ec, O, b5, ed, al, ee, ef, aX, P, am, b6, b7, aY, aZ, b8, b9 int32
	var B, D, Q, C, eg, ca, cb, cc, eh, ei, R, S, ej, cd, ce, cf int32
	var v, s int32
	_ = ck
	cg = m.G0
	n = cg - 16
	m.G0 = n
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 5 <= uint32((a0+116)&255) {
		goto G
	}
	s = 0
b:
	m.G0 = n + 16
	m.StepsLeft = b
	return s
G:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = a1 + 1
	if 1000 < a1 {
		goto n
	}
	an = ch & 2097152
	a2 = l6 + 4
	if uint32((a0+119)&255) < 2 {
		goto H
	}
	a3 = 3
I:
	ao = -1
	E = 0
	d = E
	F = E
	e = l1 + a3
	aq = l1 + cj<<8 + ci
	as = ao
	at = E
	au = ao
	av = E
	t = E
	aw = ao
	f = d
	ap = F
	j = e
	a4 = aq
	ar = as
	a5 = at
	T = au
	U = av
	l = t
	G = aw
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = base.B2i32(65534 < f)
	if 65534 < f {
		goto J
	}
	k = f
K:
	if 65534 < f {
		goto L
	}
	c = j
M:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch o {
	case 0, 120, 121, 122, 123, 124:
		goto N
	case 1, 2, 4, 5, 23, 24, 25, 26, 27, 28, 118, 125, 126, 145, 146, 147, 148, 149, 150, 169, 170:
		bc = c
		bd = o
		goto o
	case 3, 155, 157, 159, 161, 163, 166:
		goto O
	case 6, 7, 8, 9, 10, 11, 12, 13, 18, 19, 20, 21, 22:
		bj = c
		goto p
	case 14:
		goto P
	case 15, 16:
		goto Q
	case 17:
		goto R
	case 29, 30, 31, 32, 35, 36, 43, 48, 49, 56, 61, 62, 69, 74, 75, 82:
		goto S
	case 33, 34, 37, 38, 39, 40, 42, 44, 45, 46, 47, 50, 51, 52, 53, 55, 57, 58, 59, 60, 63, 64, 65, 66, 68, 70, 71, 72, 73, 76, 77, 78, 79, 81, 83, 84:
		goto T
	case 41, 54, 67, 80:
		goto U
	case 85, 86, 89, 90, 94, 96:
		goto V
	case 87, 88, 95:
		goto W
	case 91, 92, 97:
		goto X
	case 93:
		goto Y
	default:
		s = -3
		goto b
	case 110, 111, 112:
		goto Z
	case 113, 114:
		goto aa
	case 115, 116:
		goto ab
	case 117:
		goto ac
	case 119:
		goto ad
	case 127, 128, 129, 130, 131, 132:
		goto ae
	case 133, 134, 136, 140, 141:
		goto k
	case 135:
		goto af
	case 137, 138, 142, 143:
		goto ag
	case 139, 144:
		goto ah
	case 151, 152, 153, 167:
		goto ai
	case 154, 156, 158, 160, 162:
		goto aj
	case 164, 165:
	}
n:
	s = -1
	goto b
H:
	a3 = 5
	goto I
J:
	k = 65535
	goto K
c:
	d = k
	e = v
	f = d
	j = e
	goto a
q:
	s = H
	goto b
g:
	C = c + Q
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ca = eg + -98
	if uint32(ca) <= 11 {
		goto ak
	}
	R = C
	S = 1
m:
	if B < 1 {
		goto al
	}
	ej = base.I32_div_u_s(int32(2147483647), B)
	if uint32(ej) < uint32(S) {
		d = 65535
		e = R
		t = D
		f = d
		j = e
		l = t
		goto a
	}
al:
	cd = 65535
	ce = S * B
	if cd-k < ce {
		goto am
	}
	cf = ce + k
an:
	d = cf
	e = R
	t = D
	f = d
	j = e
	l = t
	goto a
r:
	B = b9
	D = b8
	Q = aI
	goto g
s:
	s = -2
	goto b
aa:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	u = dH<<8 | dI
	dJ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if dJ < u {
		goto ao
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l6+u<<2)))
	if -1 < bM {
		B = bM
		D = l
		Q = 3
		goto g
	}
ao:
	aW = 0
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if dK&2 != 0 {
		P = aW
		am = l
		goto l
	}
	bN = 0
	h = l2
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if q == 112 {
		goto ap
	}
	if q == 119 {
		goto aq
	}
	if q == 0 {
		A = bN
		goto t
	}
	if 1 < uint32((q+-125)&255) {
		goto ar
	}
	if u < bN {
		goto u
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[72]))))
	h = h + dL
	goto d
ac:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bK = 8
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	z = l2 + dy<<(uint(bK)%32) + dz
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	bL = dA<<(uint(bK)%32) | dB
	if bL != T {
		goto as
	}
	aS = U + k
	aT = T
	aU = U
	aV = l
v:
	d = aS
	F = 0
	e = c + ap + 3
	au = aT
	av = aU
	t = aV
	f = d
	ap = F
	j = e
	T = au
	U = av
	l = t
	goto a
T:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[72]))))
	af = c + dw
	if l3 == 0 {
		d = k
		e = af
		f = d
		j = e
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(af+-1))))
	if uint32(bJ) < 192 {
		d = k
		e = af
		f = d
		j = e
		goto a
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bJ&63)+uint32(_consts[73]))))
	v = af + dx
	goto c
aj:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[72]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	v = c + du + dv
	goto c
O:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[72]))))
	v = c + dt
	goto c
ab:
	bu = 0
	aI = 5
	if an != 0 {
		B = bu
		D = l
		Q = aI
		goto g
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if c1&2 != 0 {
		B = bu
		D = l
		Q = aI
		goto g
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bv = 8
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+108)))
	Z = l
	aJ = c2<<(uint(bv)%32) | c3
	aa = l0 + 112 + (c4<<(uint(bv)%32)|c5)*c6
	ab = 2147483647
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ < 1 {
		b8 = Z
		b9 = ab
		goto r
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	x = c7<<8 | c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if c9 < x {
		goto au
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l6+x<<2)))
	if -1 < bw {
		ae = bw
		aP = Z
		goto w
	}
au:
	bx = 0
	g = l2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p == 112 {
		goto av
	}
	if p == 119 {
		goto aw
	}
	if p == 0 {
		y = bx
		goto x
	}
	if 1 < uint32((p+-125)&255) {
		goto ax
	}
	if x < bx {
		goto y
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[72]))))
	g = g + da
	goto e
Z:
	if o != 112 {
		goto ay
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	w = c + cV<<8 + cW
az:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	br = cY + -98
	if 11 < uint32(br) {
		goto aA
	}
	bs = int32(1) << (uint(br) % 32)
	if bs&1331 == 0 {
		goto aB
	}
	bt = k
aC:
	d = bt
	e = w + 1
	f = d
	j = e
	goto a
X:
	bp = 2
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((cT+-15)&255) < uint32(bp) {
		goto aD
	}
	bq = 0
aE:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[72]))))
	v = c + bq + cU
	goto c
V:
	bn = 2
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((cR+-15)&255) < uint32(bn) {
		goto aF
	}
	bo = 0
aG:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[72]))))
	v = c + bo + cS
	goto c
P:
	if l3 != 0 {
		goto n
	}
	bm = 1
	d = k + bm
	e = c + bm
	f = d
	j = e
	goto a
R:
	bl = 1
	d = k + bl
	e = c + bl
	f = d
	j = e
	goto a
p:
	bk = 1
	d = k + bk
	e = bj + bk
	f = d
	j = e
	goto a
Q:
	bj = c + 2
	goto p
Y:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((cQ+-15)&255) < 2 {
		goto aH
	}
	bi = 4
aI:
	d = cO<<8 | cP + k
	e = c + bi
	f = d
	j = e
	goto a
U:
	aG = c + 4
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aH = cL<<8 | cM + k
	if l3 == 0 {
		d = aH
		e = aG
		f = d
		j = e
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32(bh) < 192 {
		d = aH
		e = aG
		f = d
		j = e
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bh&63)+uint32(_consts[73]))))
	d = aH
	e = aG + cN
	f = d
	j = e
	goto a
W:
	bf = 2
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((cK+-15)&255) < uint32(bf) {
		goto aJ
	}
	bg = bf
aK:
	d = k + 1
	e = c + bg
	f = d
	j = e
	goto a
S:
	aE = c + 2
	aF = k + 1
	if l3 == 0 {
		d = aF
		e = aE
		f = d
		j = e
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(be) < 192 {
		d = aF
		e = aE
		f = d
		j = e
		goto a
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(be&63)+uint32(_consts[73]))))
	d = aF
	e = aE + cJ
	f = d
	j = e
	goto a
ai:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[72]))))
	Y = c + cF
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	aD = Y + cG<<8 + cH
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if cI == 120 {
		Y = aD
		goto aL
	}
	v = aD + 3
	goto c
ad:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	v = c + cD<<8 + cE
	goto c
o:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[72]))))
	v = bc + cC
	goto c
ae:
	X = c
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	aC = X + cA<<8 + cB
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bb == 120 {
		X = aC
		goto aM
	}
	bc = aC
	bd = bb
	goto o
N:
	if G < 0 {
		goto aN
	}
	if l != 0 {
		H = G
		goto z
	}
	if G <= k {
		H = G
		goto z
	}
aN:
	H = k
z:
	if o != 120 {
		goto q
	}
	if H == 0 {
		goto q
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ba = 0
	d = ba
	e = c + 3
	aq = c + cy<<8 + cz
	t = ba
	aw = H
	f = d
	j = e
	a4 = aq
	l = t
	G = aw
	goto a
ag:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	a8 = ct<<8 | cu
	if an != 0 {
		goto aO
	}
	if a8 == ar {
		aA = a5
		a9 = ar
		goto aP
	}
aO:
	m.StepsLeft = b - 1
	az = Fn5491(m, l0, c, l2, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	if az < 0 {
		s = az
		goto b
	}
	aA = az
	a9 = a8
aP:
	W = c
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	aB = W + cv<<8 + cw
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if cx == 120 {
		W = aB
		goto aQ
	}
	d = aA + k
	e = aB + 3
	as = a9
	at = aA
	f = d
	j = e
	ar = as
	a5 = at
	goto a
k:
	m.StepsLeft = b - 1
	ax = Fn5491(m, l0, c, l2, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	if ax < 0 {
		s = ax
		goto b
	}
	V = c
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	ay = V + cq<<8 + cr
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if cs == 120 {
		V = ay
		goto aR
	}
	d = ax + k
	e = ay + 3
	f = d
	j = e
	goto a
af:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if co != 117 {
		goto k
	}
	a7 = 3
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if cp == 121 {
		d = k
		F = a7
		e = c + a7
		f = d
		ap = F
		j = e
		goto a
	}
	goto k
ah:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a6 = c + cl<<8 + cm
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if cn == 120 {
		goto k
	}
	v = a6 + 3
	goto c
L:
	c = a4
	goto M
aJ:
	bg = 4
	goto aK
aH:
	bi = 6
	goto aI
aF:
	bo = bn
	goto aG
aD:
	bq = bp
	goto aE
ay:
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	w = c + cX
	goto az
aA:
	d = k + 1
	e = w
	f = d
	j = e
	goto a
aS:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	d = cZ<<8 | c0 + k
	e = w + 5
	f = d
	j = e
	goto a
aB:
	if bs&524 == 0 {
		goto aS
	}
	bt = k + 1
	goto aC
w:
	if ae < ab {
		goto aT
	}
	aQ = ab
aU:
	if ae < 1 {
		b8 = aP
		b9 = aQ
		goto r
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+108)))
	Z = aP
	aJ = aJ + -1
	aa = aa + ds
	ab = aQ
	goto at
aV:
	if y == 0 {
		goto s
	}
	ac = y
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	aK = ac + dn<<8 + do
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if dp == 120 {
		ac = aK
		goto aW
	}
	if uint32(c) <= uint32(y) {
		goto aX
	}
	if uint32(c) < uint32(aK) {
		goto A
	}
aX:
	ad = l4
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 0 {
		goto aZ
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if dq == y {
		goto A
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ad)))
	ad = dr
	goto aY
h:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[72]))))
	J = I + dl
	if l3 == 0 {
		g = J
		goto e
	}
	if 55 < uint32((p+-29)&255) {
		g = J
		goto e
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(J+-1))))
	if uint32(bF) < 192 {
		g = J
		goto e
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bF&63)+uint32(_consts[73]))))
	g = J + dm
	goto e
a0:
	bD = 2
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32((dk+-15)&255) < uint32(bD) {
		goto a1
	}
	bE = 0
a2:
	I = g + bE
	goto h
a3:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	I = g + dj
	goto h
a4:
	if int32(1)<<(uint(by)%32)&3647 != 0 {
		goto a0
	}
	bB = 2
	di = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if uint32((di+-15)&255) < uint32(bB) {
		goto a5
	}
	bC = 0
a6:
	I = g + bC
	goto h
a7:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[72]))))
	g = g + dh
	goto e
x:
	goto aV
y:
	y = g
	goto x
ax:
	by = p + -85
	if uint32(by) <= 12 {
		goto a4
	}
	bz = p + -137
	if 25 < uint32(bz) {
		I = g
		goto h
	}
	bA = int32(1) << (uint(bz) % 32)
	if bA&44695552 != 0 {
		goto a3
	}
	if bA&99 == 0 {
		I = g
		goto h
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if df<<8|dg != x {
		goto a7
	}
	goto y
aw:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	g = g + dd<<8 + de
	goto e
av:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	g = g + db<<8 + dc
	goto e
a5:
	bC = bB
	goto a6
a1:
	bE = bD
	goto a2
B:
	bH = 2
	*(*int32)(unsafe.Add(a, uint32(l6+x<<(uint(bH)%32)))) = aM
	bI = *(*int32)(unsafe.Add(a, uint32(l6)))
	aN = bI + 1
	aO = a2 + bI<<(uint(bH)%32)
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x <= aN {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = -1
	aN = aN + 1
	aO = aO + 4
	goto a8
A:
	aM = 0
	bG = 1
	goto B
aZ:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l4
	m.StepsLeft = b - 1
	aL = Fn5491(m, l0, y, l2, l3, n+8, l5, l6)
	a = m.M
	b = m.StepsLeft
	if aL < 0 {
		s = aL
		goto b
	}
	aM = aL
	bG = Z
	goto B
a9:
	*(*int32)(unsafe.Add(a, uint32(l6))) = x
	ae = aM
	aP = bG
	goto w
aT:
	aQ = ae
	goto aU
as:
	ag = z
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	aR = ag + dC<<8 + dD
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if dE == 120 {
		ag = aR
		goto ba
	}
	if uint32(c) <= uint32(z) {
		goto bb
	}
	if uint32(c) < uint32(aR) {
		goto bc
	}
bb:
	ah = l4
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 0 {
		goto be
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if dF != z {
		dG = *(*int32)(unsafe.Add(a, uint32(ah)))
		ah = dG
		goto bd
	}
bc:
	aS = k
	aT = T
	aU = U
	aV = 1
	goto v
be:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l4
	m.StepsLeft = b - 1
	ai = Fn5491(m, l0, z, l2, l3, n+8, l5, l6)
	a = m.M
	b = m.StepsLeft
	if !(0 <= ai) {
		s = ai
		goto b
	}
	aS = ai + k
	aT = bL
	aU = ai
	aV = l
	goto v
l:
	b6 = 2
	*(*int32)(unsafe.Add(a, uint32(l6+u<<(uint(b6)%32)))) = P
	b7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	aY = b7 + 1
	aZ = a2 + b7<<(uint(b6)%32)
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u <= aY {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = -1
	aY = aY + 1
	aZ = aZ + 4
	goto bf
bh:
	if A == 0 {
		goto s
	}
	aj = A
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	ak = aj + dY<<8 + dZ
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if d0 == 120 {
		aj = ak
		goto bi
	}
	if an == 0 {
		goto C
	}
	bW = 0
	i = ak
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r == 112 {
		goto bj
	}
	if r == 119 {
		goto bk
	}
	if r == 0 {
		b0 = bW
		goto D
	}
	if 1 < uint32((r+-125)&255) {
		goto bl
	}
	if u < bW {
		goto E
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[72]))))
	i = i + d1
	goto f
i:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[72]))))
	L = K + dW
	if l3 == 0 {
		h = L
		goto d
	}
	if 55 < uint32((q+-29)&255) {
		h = L
		goto d
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(L+-1))))
	if uint32(bV) < 192 {
		h = L
		goto d
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bV&63)+uint32(_consts[73]))))
	h = L + dX
	goto d
bm:
	bT = 2
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if uint32((dV+-15)&255) < uint32(bT) {
		goto bn
	}
	bU = 0
bo:
	K = h + bU
	goto i
bp:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	K = h + dU
	goto i
bq:
	if int32(1)<<(uint(bO)%32)&3647 != 0 {
		goto bm
	}
	bR = 2
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if uint32((dT+-15)&255) < uint32(bR) {
		goto br
	}
	bS = 0
bs:
	K = h + bS
	goto i
bt:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[72]))))
	h = h + dS
	goto d
t:
	goto bh
u:
	A = h
	goto t
ar:
	bO = q + -85
	if uint32(bO) <= 12 {
		goto bq
	}
	bP = q + -137
	if 25 < uint32(bP) {
		K = h
		goto i
	}
	bQ = int32(1) << (uint(bP) % 32)
	if bQ&44695552 != 0 {
		goto bp
	}
	if bQ&99 == 0 {
		K = h
		goto i
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if dQ<<8|dR != u {
		goto bt
	}
	goto u
aq:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	h = h + dO<<8 + dP
	goto d
ap:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	h = h + dM<<8 + dN
	goto d
br:
	bS = bR
	goto bs
bn:
	bU = bT
	goto bo
C:
	if uint32(c) <= uint32(A) {
		goto bu
	}
	if uint32(c) < uint32(ak) {
		goto F
	}
bu:
	al = l4
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 0 {
		goto bw
	}
	ee = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if ee == A {
		goto F
	}
	ef = *(*int32)(unsafe.Add(a, uint32(al)))
	al = ef
	goto bv
bx:
	if b0 != 0 {
		P = aW
		am = l
		goto l
	}
	goto C
j:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[72]))))
	O = N + ec
	if l3 == 0 {
		i = O
		goto f
	}
	if 55 < uint32((r+-29)&255) {
		i = O
		goto f
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(O+-1))))
	if uint32(b5) < 192 {
		i = O
		goto f
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b5&63)+uint32(_consts[73]))))
	i = O + ed
	goto f
by:
	b3 = 2
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if uint32((eb+-15)&255) < uint32(b3) {
		goto bz
	}
	b4 = 0
bA:
	N = i + b4
	goto j
bB:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	N = i + ea
	goto j
bC:
	if int32(1)<<(uint(bX)%32)&3647 != 0 {
		goto by
	}
	b1 = 2
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if uint32((d9+-15)&255) < uint32(b1) {
		goto bD
	}
	b2 = 0
bE:
	N = i + b2
	goto j
bF:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[72]))))
	i = i + d8
	goto f
D:
	goto bx
E:
	b0 = i
	goto D
bl:
	bX = r + -85
	if uint32(bX) <= 12 {
		goto bC
	}
	bY = r + -137
	if 25 < uint32(bY) {
		N = i
		goto j
	}
	bZ = int32(1) << (uint(bY) % 32)
	if bZ&44695552 != 0 {
		goto bB
	}
	if bZ&99 == 0 {
		N = i
		goto j
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if d6<<8|d7 != u {
		goto bF
	}
	goto E
bk:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	i = i + d4<<8 + d5
	goto f
bj:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	i = i + d2<<8 + d3
	goto f
bD:
	b2 = b1
	goto bE
bz:
	b4 = b3
	goto bA
F:
	P = aW
	am = 1
	goto l
bw:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l4
	m.StepsLeft = b - 1
	aX = Fn5491(m, l0, A, l2, l3, n+8, l5, l6)
	a = m.M
	b = m.StepsLeft
	if aX < 0 {
		s = aX
		goto b
	}
	P = aX
	am = l
	goto l
bg:
	*(*int32)(unsafe.Add(a, uint32(l6))) = u
	B = P
	D = am
	Q = 3
	goto g
ak:
	cb = int32(1) << (uint(ca) % 32)
	if cb&1331 != 0 {
		goto bG
	}
	if cb&524 == 0 {
		goto bH
	}
	cc = 1
	R = C + cc
	S = cc
	goto m
bG:
	R = C + 1
	S = 0
	goto m
bH:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	R = C + 5
	S = eh<<8 | ei
	goto m
am:
	cf = cd
	goto an
}
func Fn5506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, K, g, d, b, i, z, A, B, C, L, j, k, D, N, l int32
	var o, O, p, q, r, s, E, F, h, P, Q, t, R, u, n, v int32
	var S, w, T, U, G, H, V, I, e, f, J, W, x int32
	y = 0
	K = m.G0
	g = K - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(l3)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	d = l0
	b = y
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == -2147483648 {
		goto b
	}
	if -1 < i {
		e = d
		f = b
		goto a
	}
	switch int32(uint32(i+2147418112) >> 16) {
	case 0, 2, 8, 9, 10, 11, 12, 13, 21, 22, 29, 30, 41, 42, 43, 45, 47, 49, 51, 52, 53, 54, 55, 56, 57, 58, 59:
		e = d
		f = b
		goto a
	case 1, 7, 14, 25, 33, 34, 35, 38:
		goto h
	case 3, 26, 32, 60, 61, 62:
		A = b
		goto c
	case 4, 27, 28, 31:
		z = b
		goto d
	case 5:
		B = b
		goto e
	case 6:
		goto i
	case 15:
		goto j
	case 16, 17, 18, 19:
		goto k
	case 20:
		goto l
	case 23:
		goto m
	case 24:
		goto n
	case 36, 37, 39:
		goto o
	case 40, 44, 46, 48, 50:
		goto p
	default:
		x = 170
	}
f:
	m.G0 = g + 16
	m.StepsLeft = c
	return x
b:
	x = 0
	goto f
q:
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = W
	goto f
a:
	J = e + 4
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	d = J
	b = f
	goto g
m:
	if uint32(i+2145910769) < 2 {
		goto r
	}
	I = 0
s:
	e = d + I
	f = b
	goto a
o:
	j = g + 12
	k = g + 8
	D = 0
	N = m.G0
	l = N - 16
	m.G0 = l
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = o + 4
	q = o
	r = 2147483647
	s = D
	E = p
	F = D
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 4
	m.StepsLeft = c - 1
	h = Fn5518(m, j, l+12, k, l4, l2, l3)
	a = m.M
	c = m.StepsLeft
	if -1 < h {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if P != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 125
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if Q != -1 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l3)+84)) = O
w:
	H = 0
y:
	m.G0 = l + 16
	if H == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = V
	f = b
	goto a
p:
	C = d + 4
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	e = C + L<<2
	f = b
	goto a
e:
	e = d + 12
	f = B
	goto a
l:
	B = b + 1
	goto e
i:
	e = d + 16
	f = b
	goto a
c:
	e = d + 8
	f = A
	goto a
k:
	A = b + 1
	goto c
d:
	e = d + 4
	f = z
	goto a
j:
	z = b + 1
	goto d
h:
	e = d
	f = b + 1
	goto a
n:
	if !(b <= 0) {
		e = d
		f = b + -1
		goto a
	}
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
z:
	if v != 0 {
		goto A
	}
	G = 65535
B:
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	H = 1
	goto y
u:
	t = *(*int32)(unsafe.Add(a, uint32(l)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if h <= R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+168)) = h
C:
	if s < h {
		goto D
	}
	u = s
E:
	if t < r {
		goto F
	}
	n = r
G:
	if h == t {
		goto H
	}
	v = 1
I:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = S | h
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	if T<<16 == -2147418112 {
		q = w
		r = n
		s = u
		E = w
		F = v
		goto t
	}
	goto z
D:
	u = h
	goto E
F:
	n = t
	goto G
H:
	v = F
	goto I
A:
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	U = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	if uint32(u) <= uint32(U) {
		G = n
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 200
	goto x
r:
	I = 4
	goto s
}
func Fn5512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, u, d, f, v, g, h, i, j, q, r, c, w, x, k, y int32
	var l, e, n, z, o, A, B, s, t int32
	p = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f + 4
	h = f
	i = 2147483647
	j = p
	q = g
	r = p
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 4
	m.StepsLeft = b - 1
	c = Fn5518(m, l0, d+12, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if -1 < c {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 125
c:
	x = *(*int32)(unsafe.Add(a, uint32(l4)+84))
	if x != -1 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4)+84)) = v
d:
	t = 0
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return t
g:
	if n != 0 {
		goto h
	}
	s = 65535
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	t = 1
	goto f
b:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l4)+168))
	if c <= y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+168)) = c
j:
	if j < c {
		goto k
	}
	l = j
l:
	if k < i {
		goto m
	}
	e = i
n:
	if c == k {
		goto o
	}
	n = 1
p:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z | c
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if A<<16 == -2147418112 {
		h = o
		i = e
		j = l
		q = o
		r = n
		goto a
	}
	goto g
k:
	l = c
	goto l
m:
	e = k
	goto n
o:
	n = r
	goto p
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	B = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	if uint32(l) <= uint32(B) {
		s = e
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 200
	goto e
}
func Fn5518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cg, c, a5, a6, aa, d, az, V, n, s, G, W, E, ch, a7, e int32
	var o, ab, a8, a9, ba, ci, aA, A, B, bb, cj, bc, bd, ac, X, ck int32
	var aB, be, bf, bg, cl, C, p, f, ad, bh, bi, bj, bk, cm, cn, co int32
	var bl, q, r, bm, cp, ae, aC, cq, aD, af, cr, ag, aE, cs, aF, aG int32
	var aH, aI, bn, bo, H, ct, cu, aJ, cv, aK, ah, aL, cw, aM, cx, cy int32
	var bp, bq, cz, cA, ai, br, cB, Q, aN, cC, cD, cE, aO, aP, aQ, bs int32
	var bt, bu, bv, bw, aR, cF, cG, cH, cI, aj, cJ, bx, cK, ak, t, cL int32
	var cM, D, aS, by, bz, g, j, al, bA, bB, bC, cN, bD, u, v, bE int32
	var cO, bF, bG, am, bH, an, cP, cQ, aT, bI, bJ, cR, ao, cS, I, cT int32
	var aU, cU, aV, aW, aX, bK, ap, aq, bL, cV, cW, bM, cX, R, cY, h int32
	var k, ar, bN, bO, bP, cZ, bQ, w, x, bR, c0, bS, bT, aY, bU, as int32
	var J, Y, bV, c1, at, c2, K, c3, aZ, c4, c5, c6, a0, a1, a2, bW int32
	var au, av, bX, c7, c8, bY, c9, S, bZ, da, b0, db, aw, Z, dc, b1 int32
	var b2, b3, a3, b4, i, l, ax, b5, b6, b7, dd, b8, y, z, b9, de int32
	var ca, cb, ay, cc, a4, L, F, N, O, T, U, P, cd, df, ce, cf int32
	cg = m.G0
	c = cg - 32
	m.G0 = c
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a6 + 1
	if 2000 < a6 {
		goto O
	}
	aa = 0
	d = a5
	az = aa
	V = aa
	n = aa
	s = aa
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G <= -1 {
		goto Q
	}
	a4 = 1
y:
	L = n
	F = a4
	N = 1
i:
	if s^2147483647 < F {
		goto R
	}
	O = N
	T = L
	U = s
	P = F
j:
	cd = P + U
	if cd < 65536 {
		goto S
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 187
a:
	cf = -1
T:
	m.G0 = c + 32
	m.StepsLeft = b
	return cf
O:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 135
	goto a
S:
	df = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ce = df + 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ce
	d = ce
	az = O
	V = P
	n = O + T
	s = cd
	goto P
h:
	O = E
	T = n
	U = s
	P = 0
	goto j
Q:
	W = 1
	E = 0
	switch int32(uint32(G+2147418112) >> 16) {
	case 0, 24:
		cc = d
		goto z
	case 1, 25, 33:
		bU = E
		goto A
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto W
	case 5:
		goto X
	case 6:
		goto Y
	case 7:
		goto Z
	case 8, 21, 43, 45, 47, 49:
		O = E
		T = n
		U = s
		P = E
		goto j
	case 9, 13:
		goto aa
	default:
	case 11, 22:
		L = n
		F = W
		N = W
		goto i
	case 14:
		goto ab
	case 15:
		goto ac
	case 16, 17, 18, 19:
		as = 12
		J = E
		goto k
	case 20:
		goto ad
	case 23:
		goto ae
	case 26:
		goto af
	case 31:
		goto ag
	case 32:
		goto B
	case 34, 35, 38:
		goto ah
	case 36, 37, 39:
		goto ai
	case 40, 44, 46, 48, 50:
		goto aj
	case 41, 42:
		goto ak
	case 57, 58, 59:
		aw = E
		Z = W
		goto C
	case 60, 61, 62:
		goto al
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 125
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = cc
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	cf = s
	goto T
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 190
	goto a
ak:
	b4 = 0
	i = d
	l = b4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	b5 = int32(uint32(ax) >> 16)
	switch b5 + -32768 {
	case 0:
		b8 = 0
		goto D
	case 1:
		goto an
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto ao
	case 3:
		goto ap
	default:
	case 13:
		goto aq
	case 24:
		goto ar
	case 25:
		goto as
	case 41, 45, 47, 49, 51:
		goto at
	}
	if ax <= -1 {
		y = i
		z = l
		goto d
	}
	ca = i
	cb = l
au:
	i = ca + 4
	l = cb
	goto am
W:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 4
	L = n
	F = 1
	N = W
	goto i
C:
	if V == 0 {
		goto p
	}
	if Z == 0 {
		goto p
	}
	dc = base.I32_div_u_s(s^2147483647, V)
	if uint32(Z+-1) <= uint32(dc) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 187
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b0 == 65536 {
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = db
	Z = b0
	goto C
E:
	da = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = n
	F = bZ
	N = da
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + as
	Y = c + 24
	bV = c + 28
	c1 = m.G0
	at = c1 - 16
	m.G0 = at
	c2 = *(*int32)(unsafe.Add(a, uint32(l5)+128))
	K = c2 + J<<3
	if J <= 0 {
		goto q
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if c3&32 != 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if aZ&1073741824 != 0 {
		S = -1
		goto l
	}
	if -1 < aZ {
		goto q
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = b - 1
	c5 = Fn5519(m, c4, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(bV))) = c6
	S = aZ & 65535
l:
	m.G0 = at + 16
	if S < 0 {
		goto a
	}
	bZ = S
	goto E
A:
	as = 4
	J = bU
	goto k
Z:
	bU = G & 65535
	goto A
ad:
	as = 16
	J = 0
	goto k
ab:
	as = 4
	J = 0
	goto k
ac:
	h = d + 4
	k = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	bN = int32(uint32(ar) >> 16)
	switch bN + -32768 {
	case 0:
		bQ = 0
		goto F
	case 1:
		goto aw
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto ax
	case 3:
		goto ay
	default:
	case 13:
		goto az
	case 24:
		goto aA
	case 25:
		goto aB
	case 41, 45, 47, 49, 51:
		goto aC
	}
	if ar <= -1 {
		w = h
		x = k
		goto e
	}
	bS = h
	bT = k
aD:
	h = bS + 4
	k = bT
	goto av
m:
	cL = *(*int32)(unsafe.Add(a, uint32(l5)+112))
	if uint32(t) <= uint32(cL) {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(l2))) = 115
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 4
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = cK
	t = bx
	goto m
ag:
	bx = G & 65535
	goto G
U:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+105)))
	if cH&2 != 0 {
		goto c
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if cI&32 != 0 {
		goto c
	}
	aj = G & 65535
	if 9 < uint32(aj) {
		bx = aj
		goto G
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l5+44+aj<<2)))
	ak = cJ
	t = aj
	goto m
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 8
	cA = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(l5)+96))
	Q = cB
	aN = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(cC) <= uint32(aN) {
		goto H
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(Q+8))))
	if br != cD {
		goto aG
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Q)))
	aO = cA + ai
	aP = cE
	aQ = br
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ != 0 {
		goto aI
	}
	bw = 0
aJ:
	if bw == 0 {
		goto aK
	}
aG:
	Q = Q + 12
	aN = aN + 1
	goto aF
V:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+105)))
	if cz&2 != 0 {
		goto c
	}
	goto B
ai:
	aD = 0
	af = c + 24
	cr = m.G0
	ag = cr - 16
	m.G0 = ag
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	cs = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = aE + 4
	aG = aE
	aH = 2147483647
	aI = aD
	bn = aF
	bo = aD
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bn + 4
	m.StepsLeft = b - 1
	H = Fn5518(m, af, ag+12, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	if -1 < H {
		goto aM
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ct != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 125
aN:
	cu = *(*int32)(unsafe.Add(a, uint32(l5)+84))
	if cu != -1 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = cs
aO:
	bq = 0
aQ:
	m.G0 = ag + 16
	if bq != 0 {
		O = E
		T = n
		U = s
		P = aD
		goto j
	}
	goto a
ah:
	be = d + 4
	bf = c + 24
	bg = 0
	cl = m.G0
	C = cl - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bg
	p = be
	f = bg
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if ad == -2147483648 {
		goto r
	}
	if -1 < ad {
		q = p
		r = f
		goto b
	}
	switch int32(uint32(ad+2147418112) >> 16) {
	case 0, 2, 8, 9, 10, 11, 12, 13, 21, 22, 29, 30, 41, 42, 43, 45, 47, 49, 51, 52, 53, 54, 55, 56, 57, 58, 59:
		q = p
		r = f
		goto b
	case 1, 7, 14, 25, 33, 34, 35, 38:
		goto aS
	case 3, 26, 32, 60, 61, 62:
		bi = f
		goto I
	case 4, 27, 28, 31:
		bh = f
		goto J
	case 5:
		bj = f
		goto K
	case 6:
		goto aT
	case 15:
		goto aU
	case 16, 17, 18, 19:
		goto aV
	case 20:
		goto aW
	case 23:
		goto aX
	case 24:
		goto aY
	case 36, 37, 39:
		goto aZ
	case 40, 44, 46, 48, 50:
		goto a0
	default:
		ae = 170
	}
L:
	m.G0 = C + 16
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	if ae != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	switch base.I32_rotl(cq+2144075776, int32(16)) {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8:
		goto a1
	case 9, 10, 11:
		goto a2
	default:
		O = E
		T = n
		U = s
		P = 0
		goto j
	}
ae:
	X = G & 65535
	if X != 17 {
		goto a3
	}
	L = n
	F = 2
	N = W
	goto i
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 16
	goto h
X:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 12
	goto h
aa:
	a7 = 1
	e = d
	o = 0
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = int32(uint32(ab) >> 16)
	switch a8 + -32768 {
	case 0:
		aA = 0
		goto s
	case 1:
		goto a5
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto a6
	case 3:
		goto a7
	default:
	case 13:
		goto a8
	case 24:
		goto a9
	case 25:
		goto ba
	case 41, 45, 47, 49, 51:
		goto bb
	}
	if ab <= -1 {
		A = e
		B = o
		goto g
	}
	bc = e
	bd = o
bc:
	e = bc + 4
	o = bd
	goto a4
af:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 8
	goto h
aj:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + ch<<2 + 4
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	if ac != 0 {
		L = n
		F = a7
		N = 1
		goto i
	}
	goto o
g:
	bb = a8 & 32767
	if uint32(bb) <= 63 {
		goto bd
	}
	ac = 0
	goto t
s:
	ac = aA
	goto t
a8:
	aA = e
	goto s
ba:
	if o != 0 {
		goto be
	}
	ac = e
	goto t
a5:
	if o|a7 != 0 {
		A = e
		B = o
		goto g
	}
	aA = e
	goto s
a6:
	A = e
	B = o + 1
	goto g
bb:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = e + ci<<2
	B = o
	goto g
a9:
	ba = ab & 65535
	if uint32(ba+-27) < 2 {
		goto bf
	}
	if 1 < uint32(ba+-15) {
		A = e
		B = o
		goto g
	}
	A = e + 4
	B = o
	goto g
a7:
	if 9 < uint32(ab&65534) {
		goto bg
	}
	a9 = 0
bh:
	A = e + a9
	B = o
	goto g
bg:
	a9 = 4
	goto bh
bf:
	A = e + 8
	B = o
	goto g
be:
	A = e
	B = o + -1
	goto g
bd:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[75]))))
	bc = A + cj<<2
	bd = B
	goto bc
a3:
	if X == 22 {
		goto a
	}
	if 16 < uint32(X+-6) {
		goto h
	}
	if X != 14 {
		goto bi
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l5)+104))
	if ck&524288 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 136
		goto a
	}
bi:
	aB = 1
	if uint32(aB) < uint32(X+-15) {
		a4 = aB
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 4
	a4 = aB
	goto y
r:
	ae = 0
	goto L
bj:
	cp = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ae = cp
	goto L
b:
	bm = q + 4
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bm
	p = bm
	f = r
	goto aR
aX:
	if uint32(ad+2145910769) < 2 {
		goto bk
	}
	bl = 0
bl:
	q = p + bl
	r = f
	goto b
aZ:
	m.StepsLeft = b - 1
	cn = Fn5512(m, C+12, C+8, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		goto bj
	}
	co = *(*int32)(unsafe.Add(a, uint32(C)+12))
	q = co
	r = f
	goto b
a0:
	bk = p + 4
	cm = *(*int32)(unsafe.Add(a, uint32(bk)))
	q = bk + cm<<2
	r = f
	goto b
K:
	q = p + 12
	r = bj
	goto b
aW:
	bj = f + 1
	goto K
aT:
	q = p + 16
	r = f
	goto b
I:
	q = p + 8
	r = bi
	goto b
aV:
	bi = f + 1
	goto I
J:
	q = p + 4
	r = bh
	goto b
aU:
	bh = f + 1
	goto J
aS:
	q = p
	r = f + 1
	goto b
aY:
	if !(f <= 0) {
		q = p
		r = f + -1
		goto b
	}
	if bf == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = p
	goto r
bk:
	bl = 4
	goto bl
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC + 12
	goto h
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC + 4
	goto h
bm:
	if aL != 0 {
		goto bn
	}
	bp = 65535
bo:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp
	bq = 1
	goto aQ
aM:
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(l5)+168))
	if H <= cv {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+168)) = H
bp:
	if aI < H {
		goto bq
	}
	aK = aI
br:
	if aJ < aH {
		goto bs
	}
	ah = aH
bt:
	if H == aJ {
		goto bu
	}
	aL = 1
bv:
	cw = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = cw | H
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+2)))
	if cx<<16 == -2147418112 {
		aG = aM
		aH = ah
		aI = aK
		bn = aM
		bo = aL
		goto aL
	}
	goto bm
bq:
	aK = H
	goto br
bs:
	ah = aJ
	goto bt
bu:
	aL = bo
	goto bv
bn:
	*(*int32)(unsafe.Add(a, uint32(aF))) = ah
	cy = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	if uint32(aK) <= uint32(cy) {
		bp = ah
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 200
	goto aP
bw:
	if G&-65536 == -2145320960 {
		ak = ai
		t = aR
		goto m
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(Q+10))))
	if cF&65535 != 0 {
		goto c
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if cG&32 == 0 {
		ak = ai
		t = aR
		goto m
	}
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 115
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = ai
	goto a
aK:
	aR = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if aR != 0 {
		goto bw
	}
	goto H
aI:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if bs == bt {
		goto bx
	}
	if uint32(bt) < uint32(bs) {
		goto by
	}
	bu = -1
bz:
	bw = bu
	goto aJ
bx:
	bv = 1
	aO = aO + bv
	aP = aP + bv
	aQ = aQ + -1
	goto aH
by:
	bu = 1
	goto bz
aE:
	if t == 0 {
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l5)+120))
	D = cM
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if aS == -2147483648 {
		goto M
	}
	if aS&-65536 != -2147155968 {
		goto bB
	}
	by = D + 4
bC:
	D = by + 4
	goto bA
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	bz = D + 4
	g = bz
	j = 0
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	bA = int32(uint32(al) >> 16)
	switch bA + -32768 {
	case 0:
		bD = 0
		goto N
	case 1:
		goto bE
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto bF
	case 3:
		goto bG
	default:
	case 13:
		goto bH
	case 24:
		goto bI
	case 25:
		goto bJ
	case 41, 45, 47, 49, 51:
		goto bK
	}
	if al <= -1 {
		u = g
		v = j
		goto f
	}
	bF = g
	bG = j
bL:
	g = bF + 4
	j = bG
	goto bD
bB:
	if aS == t|-2146959360 {
		goto M
	}
	by = D
	goto bC
u:
	if am == 0 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(bH) <= uint32(D) {
		goto bM
	}
	if uint32(bH) < uint32(am) {
		goto c
	}
bM:
	an = l4
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 0 {
		goto bO
	}
	cP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if cP == D {
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(an)))
	an = cQ
	goto bN
f:
	bE = bA & 32767
	if uint32(bE) <= 63 {
		goto bP
	}
	am = 0
	goto u
N:
	am = bD
	goto u
bH:
	u = g
	v = j
	goto f
bJ:
	if j != 0 {
		goto bQ
	}
	am = g
	goto u
bE:
	if j|2 != 0 {
		u = g
		v = j
		goto f
	}
	bD = g
	goto N
bF:
	u = g
	v = j + 1
	goto f
bK:
	cN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = g + cN<<2
	v = j
	goto f
bI:
	bC = al & 65535
	if uint32(bC+-27) < 2 {
		goto bR
	}
	if 1 < uint32(bC+-15) {
		u = g
		v = j
		goto f
	}
	u = g + 4
	v = j
	goto f
bG:
	if 9 < uint32(al&65534) {
		goto bS
	}
	bB = 0
bT:
	u = g + bB
	v = j
	goto f
bS:
	bB = 4
	goto bT
bR:
	u = g + 8
	v = j
	goto f
bQ:
	u = g
	v = j + -1
	goto f
bP:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[75]))))
	bF = u + cO<<2
	bG = v
	goto bL
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bz
	aT = c + 12
	bI = c + 28
	bJ = 16
	cR = m.G0
	ao = cR - bJ
	m.G0 = ao
	cS = *(*int32)(unsafe.Add(a, uint32(l5)+128))
	I = cS + t<<3
	if t <= 0 {
		goto v
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if cT&32 != 0 {
		goto v
	}
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	if aU&1073741824 != 0 {
		R = -1
		goto n
	}
	if -1 < aU {
		goto v
	}
	cU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(bI))) = cU
	R = aU & 65535
n:
	m.G0 = ao + 16
	if -1 < R {
		bZ = R
		goto E
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cY == 0 {
		goto c
	}
	goto a
v:
	aV = 2147483647
	aW = -1
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aX = Fn5518(m, aT, ao+12, l2, l3, c+bJ, l5)
	a = m.M
	b = m.StepsLeft
	if aX < 0 {
		goto bV
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if bK < aV {
		goto bW
	}
	ap = aV
bX:
	if aW < aX {
		goto bY
	}
	aq = aW
bZ:
	bL = *(*int32)(unsafe.Add(a, uint32(aT)))
	cV = *(*int32)(unsafe.Add(a, uint32(bL)))
	if cV == -2145845248 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bL + 4
	aV = ap
	aW = aq
	goto bU
bV:
	bM = -1
	if t < 1 {
		R = bM
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cX | 1073741824
	R = bM
	goto n
b0:
	if t < 1 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ap
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aq | cW | -2147483648
b1:
	*(*int32)(unsafe.Add(a, uint32(bI))) = ap
	R = aq
	goto n
bW:
	ap = bK
	goto bX
bY:
	aq = aX
	goto bZ
w:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aY
	goto h
e:
	bR = bN & 32767
	if uint32(bR) <= 63 {
		goto b2
	}
	aY = 0
	goto w
F:
	aY = bQ
	goto w
az:
	w = h
	x = k
	goto e
aB:
	if k != 0 {
		goto b3
	}
	aY = h
	goto w
aw:
	if k|2 != 0 {
		w = h
		x = k
		goto e
	}
	bQ = h
	goto F
ax:
	w = h
	x = k + 1
	goto e
aC:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = h + cZ<<2
	x = k
	goto e
aA:
	bP = ar & 65535
	if uint32(bP+-27) < 2 {
		goto b4
	}
	if 1 < uint32(bP+-15) {
		w = h
		x = k
		goto e
	}
	w = h + 4
	x = k
	goto e
ay:
	if 9 < uint32(ar&65534) {
		goto b5
	}
	bO = 0
b6:
	w = h + bO
	x = k
	goto e
b5:
	bO = 4
	goto b6
b4:
	w = h + 8
	x = k
	goto e
b3:
	w = h
	x = k + -1
	goto e
b2:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[75]))))
	bS = w + c0<<2
	bT = x
	goto aD
q:
	a0 = 2147483647
	a1 = -1
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a2 = Fn5518(m, Y, at+12, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	if a2 < 0 {
		goto b8
	}
	bW = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if bW < a0 {
		goto b9
	}
	au = a0
ca:
	if a1 < a2 {
		goto cb
	}
	av = a1
cc:
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if c7 == -2145845248 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bX + 4
	a0 = au
	a1 = av
	goto b7
b8:
	bY = -1
	if J < 1 {
		S = bY
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c9 | 1073741824
	S = bY
	goto l
cd:
	if J < 1 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = au
	c8 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = av | c8 | -2147483648
ce:
	*(*int32)(unsafe.Add(a, uint32(bV))) = au
	S = av
	goto l
b9:
	au = bW
	goto ca
cb:
	av = a2
	goto cc
p:
	b1 = 0
	if aw != 0 {
		goto cf
	}
	b2 = az
cg:
	b3 = n - b2
	if aw != 0 {
		goto ch
	}
	a3 = 0
ci:
	if Z != 0 {
		goto cj
	}
	O = a3
	T = b3
	U = s - V
	P = b1
	goto j
cf:
	b2 = b1
	goto cg
ch:
	a3 = (aw + -1) * az
	goto ci
cj:
	L = b3
	F = (Z + -1) * V
	N = a3
	goto i
x:
	if ay != 0 {
		cc = ay
		goto z
	}
	goto o
d:
	b9 = b5 & 32767
	if uint32(b9) <= 63 {
		goto ck
	}
	ay = 0
	goto x
D:
	ay = b8
	goto x
aq:
	y = i
	z = l
	goto d
as:
	if l != 0 {
		goto cl
	}
	ay = i
	goto x
an:
	if l|b4 != 0 {
		y = i
		z = l
		goto d
	}
	b8 = i
	goto D
ao:
	y = i
	z = l + 1
	goto d
at:
	dd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	y = i + dd<<2
	z = l
	goto d
ar:
	b7 = ax & 65535
	if uint32(b7+-27) < 2 {
		goto cm
	}
	if 1 < uint32(b7+-15) {
		y = i
		z = l
		goto d
	}
	y = i + 4
	z = l
	goto d
ap:
	if 9 < uint32(ax&65534) {
		goto cn
	}
	b6 = 0
co:
	y = i + b6
	z = l
	goto d
cn:
	b6 = 4
	goto co
cm:
	y = i + 8
	z = l
	goto d
cl:
	y = i
	z = l + -1
	goto d
ck:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[75]))))
	ca = y + de<<2
	cb = z
	goto au
}
func Fn5520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var C, i, D, g, E, n, F, b, c, j, s, t, u, G, v, e int32
	var f, w, H, x, y, o, I, p, q, r, z, k, l, A, J, K int32
	var B, L, h int32
	C = m.G0
	i = C - 16
	m.G0 = i
	D = *(*int32)(unsafe.Add(a, uint32(l7)+128))
	g = D + l5<<3
	if l5 <= 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+110)))
	if E&32 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n&1073741824 != 0 {
		h = -1
		goto b
	}
	if -1 < n {
		goto c
	}
	if l2 == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = F
	c = 0
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	s = int32(uint32(j) >> 16)
	switch s + -32768 {
	case 0:
		v = 0
		goto f
	case 1:
		goto i
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto j
	case 3:
		goto k
	default:
	case 13:
		goto l
	case 24:
		goto m
	case 25:
		goto n
	case 41, 45, 47, 49, 51:
		goto o
	}
	if j <= -1 {
		e = b
		f = c
		goto a
	}
	x = b
	y = c
p:
	b = x + 4
	c = y
	goto h
b:
	m.G0 = i + 16
	m.StepsLeft = d
	return h
c:
	p = 2147483647
	q = -1
q:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	m.StepsLeft = d - 1
	r = Fn5518(m, l0, i+12, l3, l4, l6, l7)
	a = m.M
	d = m.StepsLeft
	if r < 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z < p {
		goto s
	}
	k = p
t:
	if q < r {
		goto u
	}
	l = q
v:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if J == -2145845248 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = A + 4
	p = k
	q = l
	goto q
e:
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	h = n & 65535
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto e
a:
	w = s & 32767
	if uint32(w) <= 63 {
		goto w
	}
	o = 0
	goto d
f:
	o = v
	goto d
l:
	e = b
	f = c
	goto a
n:
	if c != 0 {
		goto x
	}
	o = b
	goto d
i:
	if c|2 != 0 {
		e = b
		f = c
		goto a
	}
	v = b
	goto f
j:
	e = b
	f = c + 1
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = b + G<<2
	f = c
	goto a
m:
	u = j & 65535
	if uint32(u+-27) < 2 {
		goto y
	}
	if 1 < uint32(u+-15) {
		e = b
		f = c
		goto a
	}
	e = b + 4
	f = c
	goto a
k:
	if 9 < uint32(j&65534) {
		goto z
	}
	t = 0
A:
	e = b + t
	f = c
	goto a
z:
	t = 4
	goto A
y:
	e = b + 8
	f = c
	goto a
x:
	e = b
	f = c + -1
	goto a
w:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[75]))))
	x = e + H<<2
	y = f
	goto p
r:
	B = -1
	if l5 < 1 {
		h = B
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L | 1073741824
	h = B
	goto b
g:
	if l5 < 1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l | K | -2147483648
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	h = l
	goto b
s:
	k = z
	goto t
u:
	l = r
	goto v
	goto g
}
func Fn5536(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b6, e, ad, aD, b7, b8, b9, ca, c, cb, aE, cc, cd, ae, af, ce int32
	var aF, ag, aG, O, P, cf, aH, cg, ch, aI, ah, aJ, ai, aj, ci, cj int32
	var aK, ck, cl, cm, Q, ak, r, H, aL, u, cn, co, aM, cp, al, cq int32
	var cr, cs, aN, ct, am, cu, an, cv, cw, cx, cy, aO, aP, cz, R, ao int32
	var cA, aQ, aR, aS, ap, aT, aq, S, T, U, aU, cB, aV, ar, as, at int32
	var aW, v, I, aX, au, aY, aZ, a0, a1, av, w, a2, a3, a4, a5, C int32
	var V, W, cC, cD, a6, cE, a7, cF, a8, J, cG, h, X, i, t, cH int32
	var k, l, a9, cI, cJ, Y, cK, cL, ba, cM, cN, x, bb, cO, cP, aw int32
	var ax, cQ, bc, ay, bd, Z, aa, cR, be, cS, cT, bf, az, bg, aA, aB int32
	var cU, cV, D, cW, bh, cX, cY, cZ, bi, c0, c1, bj, K, p, c2, bk int32
	var bl, c3, c4, c5, bm, c6, bn, c7, E, c8, c9, da, d, db, dc, dd int32
	var bo, de, F, bp, ab, df, bq, br, bs, bt, ac, bu, bv, dg, bw, dh int32
	var bx, G, by, bz, di, dj, bA, dk, dl, dm, dn, do, f, dp, n, dq int32
	var dr, ds, dt, du, bB, dv, bC, bD, dw, bE, dx, bF, bG, dy, bH, bI int32
	var dz, dA, dB, dC, dD, dE, bJ, y, dF, dG, bK, dH, bL, dI, g, dJ int32
	var o, dK, dL, dM, dN, dO, bM, dP, bN, bO, dQ, bP, dR, bQ, bR, dS int32
	var bS, bT, dT, dU, dV, dW, dX, dY, bU, z, dZ, d0, bV, d1, bW, d2 int32
	var d3, L, q, d4, aC, bX, bY, bZ, d5, d6, d7, d8, d9, ea, A, eb int32
	var N, b0, ec, b1, ed, b2, b3, ee, ef, eg, eh, ei, ej, B, ek, s int32
	var el, em, b4, b5, en, j int32
	var eo, ep, eq, er, es, et int64
	_, _, _, _, _, _, _ = cb, cc, cM, cN, cO, c4, df
	b6 = m.G0
	e = b6 - 224
	m.G0 = e
	if l1 == 0 {
		c = l0
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, _consts[76]))
	if ad == 0 {
		c = l0
		goto x
	}
	aD = 16
	b7 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	b9 = Fn5300(m, ad+aD, b7, l0+aD, b8)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	c = b9
x:
	cb = 11255088
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE != 0 {
		ae = aE
		goto J
	}
	m.StepsLeft = b - 1
	cc = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = cd
J:
	af = *(*int32)(unsafe.Add(a, _consts[77]))
	ce = *(*int32)(unsafe.Add(a, _consts[78]))
	aF = *(*int32)(unsafe.Add(a, uint32(af+(ce|ae)<<2)))
	if aF == -1 {
		goto y
	}
	ag = af + aF
	aG = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if aG == c {
		ai = ag
		goto z
	}
	O = ag
	P = aG
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if cf != ae {
		goto l
	}
	if P == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aH != cg {
		goto l
	}
	m.StepsLeft = b - 1
	ch = Fn7207(m, P+16, c+16, aH)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		ai = O
		goto z
	}
l:
	aI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if aI == -1 {
		goto y
	}
	ah = af + aI
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if aJ != c {
		O = ah
		P = aJ
		goto K
	}
	ai = ah
z:
	aj = ai
L:
	if aj == 0 {
		goto M
	}
	if c == l0 {
		goto m
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ci&64 != 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
m:
	cl = *(*int32)(unsafe.Add(a, uint32(aj)))
	j = cl
d:
	m.G0 = e + 224
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
M:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = l0 + Q
	r = int32(*(*int8)(unsafe.Add(a, uint32(ak+16))))
	H = r & 255
	aL = H + -9
	if 23 < uint32(aL) {
		goto A
	}
	if int32(1)<<(uint(aL)%32)&8388639 == 0 {
		goto A
	}
	Q = Q + 1
	goto N
y:
	aj = 0
	goto L
A:
	u = l0 + 16 + cm
	if uint32(ak+16) < uint32(u) {
		goto O
	}
	if c == l0 {
		goto n
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cn&64 != 0 {
		goto n
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = co + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
n:
	al = 0
	m.StepsLeft = b - 1
	Fn6840(m, al, 2, 8454963, al)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 1
	j = al
	goto d
O:
	if base.B2i32(uint32(H+-48) < 10)|base.B2i32(uint32(H|32+-97) < 26) != 0 {
		goto B
	}
	if H == 92 {
		goto B
	}
	if H != 0 {
		goto P
	}
B:
	if c == l0 {
		goto o
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cr&64 != 0 {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
o:
	am = 0
	m.StepsLeft = b - 1
	Fn6840(m, am, 2, 8479786, am)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 1
	j = am
	goto d
P:
	an = ak + 17
	cv = 8534646
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if cw != r&255 {
		goto Q
	}
	S = cv
	T = 15
p:
	U = S
	aU = T
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cB != r&255 {
		goto S
	}
	ar = U
T:
	if ar == 0 {
		av = r
		goto C
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+5)))
	at = base.I32_extend8_s(as)
	aW = r & 255
	if aW == as {
		av = at
		goto C
	}
	v = an
	I = 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 8497940
	if uint32(u) <= uint32(v) {
		C = v
		V = aX
		W = at
		goto j
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if au != 92 {
		goto D
	}
	aY = v + 1
	if uint32(u) <= uint32(aY) {
		goto D
	}
	a0 = aY
	a1 = I
V:
	v = a0 + 1
	I = a1
	goto U
j:
	if uint32(C) < uint32(u) {
		goto W
	}
	if c == l0 {
		goto q
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cC&64 != 0 {
		goto q
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = W
	a7 = 0
	m.StepsLeft = b - 1
	Fn6840(m, a7, 2, V, e+64)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 1
	j = a7
	goto d
C:
	w = an
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 8497980
	if uint32(u) <= uint32(w) {
		C = w
		V = a2
		W = av
		goto j
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a3 != 92 {
		goto Y
	}
	a4 = w + 1
	if uint32(a4) < uint32(u) {
		a5 = a4
		goto Z
	}
Y:
	if a3 == r&255 {
		C = w
		V = a2
		W = av
		goto j
	}
	a5 = w
Z:
	w = a5 + 1
	goto X
E:
	ar = 0
	goto T
aa:
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if cz == r&255 {
		aT = aP
		aq = aO
		goto ab
	}
	R = aP
	ao = aO
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	aQ = cA ^ r&255*16843009
	aR = -2139062144
	if (16843008-aQ|aQ)&aR != aR {
		S = R
		T = ao
		goto p
	}
	aS = R + 4
	ap = ao + -4
	if 3 < uint32(ap) {
		R = aS
		ao = ap
		goto ac
	}
	aT = aS
	aq = ap
ab:
	if aq == 0 {
		goto E
	}
	S = aT
	T = aq
	goto p
Q:
	cx = 8534647
	cy = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if cy == r&255 {
		S = cx
		T = 14
		goto p
	}
	aO = 13
	aP = 8534648
	goto aa
S:
	aV = aU + -1
	if aV != 0 {
		U = U + 1
		aU = aV
		goto R
	}
	goto E
D:
	if au != as {
		aZ = I
		goto ad
	}
	if I < 2 {
		C = v
		V = aX
		W = at
		goto j
	}
	aZ = I + -1
ad:
	a0 = v
	a1 = aZ + base.B2i32(au == aW)
	goto V
W:
	a8 = C - l0 - Q + -17
	m.StepsLeft = b - 1
	J = Fn5426(m, an, a8)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	h = 0
	X = C + 1
	i = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(u) <= uint32(X) {
		goto af
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	switch t + -105 {
	case 0:
		goto ag
	case 1, 2, 3, 6, 7, 8, 11, 13, 14:
		goto k
	case 4:
		goto ah
	case 5:
		goto ai
	case 9:
		goto aj
	case 10:
		goto ak
	case 12:
		goto al
	case 15:
		goto am
	default:
	}
	switch t + -83 {
	case 0, 5:
		k = h
		l = i
		goto e
	case 1, 3, 4:
		goto k
	case 2:
		goto an
	default:
	}
	switch t + -10 {
	case 0, 3:
		k = h
		l = i
		goto e
	case 1, 2:
		goto k
	default:
	}
	switch t + -65 {
	case 0:
		goto ao
	case 1, 2:
		goto k
	case 3:
		goto ap
	default:
	}
	if t == 32 {
		k = h
		l = i
		goto e
	}
	if t == 74 {
		goto aq
	}
	if t == 0 {
		goto ar
	}
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = base.I32_extend8_s(t)
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8564634, e)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
as:
	*(*int32)(unsafe.Add(a, _consts[79])) = 1
	m.StepsLeft = b - 1
	Fn5416(m, J)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Y = 0
	if c == l0 {
		j = Y
		goto d
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cK&64 != 0 {
		j = Y
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = cL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba == 0 {
		b5 = Y
		goto F
	}
	j = Y
	goto d
F:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	j = b5
	goto d
af:
	cM = base.B2i32(c == l0)
	if c == l0 {
		E = 0
		goto f
	}
	cN = 11255184
	x = *(*int32)(unsafe.Add(a, _consts[76]))
	bb = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bb != 0 {
		aw = bb
		goto at
	}
	m.StepsLeft = b - 1
	cO = Fn5285(m, x)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aw = cP
at:
	ax = *(*int32)(unsafe.Add(a, _consts[83]))
	cQ = *(*int32)(unsafe.Add(a, _consts[84]))
	bc = *(*int32)(unsafe.Add(a, uint32(ax+(cQ|aw)<<2)))
	if bc == -1 {
		goto G
	}
	ay = ax + bc
	bd = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if bd == x {
		aA = ay
		goto H
	}
	Z = ay
	aa = bd
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if cR != aw {
		goto r
	}
	if aa == 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if be != cS {
		goto r
	}
	m.StepsLeft = b - 1
	cT = Fn7207(m, aa+16, x+16, be)
	a = m.M
	b = m.StepsLeft
	if cT == 0 {
		aA = Z
		goto H
	}
r:
	bf = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if bf == -1 {
		goto G
	}
	az = ax + bf
	bg = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if bg != x {
		Z = az
		aa = bg
		goto au
	}
	aA = az
H:
	aB = aA
av:
	if aB == 0 {
		goto aw
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aB)))
	E = cU
f:
	c8 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(c8)+20)) = E
	c9 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(c9)+40)) = i
	da = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	d = Fn5500(m, J, a8, h, e+72, e+76, da)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if d != 0 {
		goto ax
	}
	if c == l0 {
		goto s
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dc&64 != 0 {
		goto s
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
s:
	F = *(*int32)(unsafe.Add(a, uint32(e)+72))
	bp = e + 80
	if F < 100 {
		goto ay
	}
	bs = 10306928
	bt = F + -100
az:
	ac = bs
	bu = bt + 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = bu + -1
	if bv < 1 {
		goto aB
	}
	m.StepsLeft = b - 1
	dg = Fn7221(m, ac)
	a = m.M
	b = m.StepsLeft
	bw = ac + dg + 1
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if dh != 0 {
		ac = bw
		bu = bv
		goto aA
	}
aC:
	dj = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dj
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 80
	bA = 0
	m.StepsLeft = b - 1
	Fn6840(m, bA, 2, 8396827, e+16)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 1
	m.StepsLeft = b - 1
	Fn5416(m, J)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	j = bA
	goto d
ar:
	a9 = 0
	m.StepsLeft = b - 1
	Fn6840(m, a9, 2, 8442849, a9)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto as
e:
	h = k
	X = X + 1
	i = l
	goto ae
aq:
	k = h | 64
	l = i
	goto e
al:
	k = h | 655360
	l = i
	goto e
an:
	k = h | 262144
	l = i
	goto e
aj:
	k = h
	l = i | 128
	goto e
ap:
	k = h | 16
	l = i
	goto e
ao:
	k = h | -2147483648
	l = i
	goto e
am:
	k = h | 128
	l = i
	goto e
ak:
	k = h | 32
	l = i
	goto e
ai:
	k = h | 8192
	l = i
	goto e
ah:
	k = h | 1024
	l = i
	goto e
ag:
	k = h | 8
	l = i
	goto e
aw:
	cV = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	D = Fn5459(m, cV)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if D != 0 {
		goto aD
	}
	bh = 0
	m.StepsLeft = b - 1
	Fn6840(m, bh, 2, 8423857, bh)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 1
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cY&64 != 0 {
		goto I
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
I:
	m.StepsLeft = b - 1
	Fn5416(m, J)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	j = 0
	goto d
G:
	aB = 0
	goto av
aD:
	bj = *(*int32)(unsafe.Add(a, _consts[76]))
	K = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	m.StepsLeft = b - 1
	p = Fn5420(m, K&-8+24)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = K
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(p))) = 644245094401
	bl = p + 16
	if K == bk {
		goto aE
	}
	base.MemoryCopy(m, bl, bj+16, K)
aE:
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(bl+K))) = uint8(c3)
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = D
	m.StepsLeft = b - 1
	c4 = Fn5225(m, 11255184, p, e+80)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bm&64 != 0 {
		E = D
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	bn = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		E = D
		goto f
	}
	if bm&128 != 0 {
		m.StepsLeft = b - 1
		Fn7239(m, p)
		a = m.M
		b = m.StepsLeft
		E = D
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, p)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	E = D
	goto f
ax:
	m.StepsLeft = b - 1
	Fn5416(m, J)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, _consts[87]))
	if dn != 4096 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 512
	m.StepsLeft = b - 1
	Fn5258(m, 11255088, 2737, e+80)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = 0
	f = e + 96
	if f != 0 {
		goto aG
	}
	y = 4
g:
	if -1 < y {
		goto aH
	}
	if c == l0 {
		goto t
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dF&64 != 0 {
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = dG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	bL = 0
	m.StepsLeft = b - 1
	Fn6840(m, bL, 2, 8513089, e+32)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 1
	j = bL
	goto d
ay:
	ab = 0
	df = base.B2i32(F < ab)
	if F < ab {
		goto aI
	}
	bq = 1
aJ:
	if F < ab {
		goto aK
	}
	br = 10313989
aL:
	bs = br
	bt = bq
	goto az
aI:
	bq = ab - F
	goto aJ
aK:
	br = 10311472
	goto aL
aB:
	bx = 127
	G = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ac+G))))
	if by != 0 {
		goto aN
	}
	bz = G
aO:
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(bp+bz))) = uint8(di)
	goto aC
aP:
	*(*uint8)(unsafe.Add(a, uint32(bp+G))) = uint8(by)
	G = G + 1
	goto aM
aN:
	if bx != G {
		goto aP
	}
	bz = bx
	goto aO
aH:
	g = e + 92
	if g != 0 {
		goto aQ
	}
	z = 4
h:
	if -1 < z {
		goto aR
	}
	if c == l0 {
		goto u
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dZ&64 != 0 {
		goto u
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = z
	bW = 0
	m.StepsLeft = b - 1
	Fn6840(m, bW, 2, 8513051, e+48)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 1
	j = bW
	goto d
aG:
	if d == 0 {
		y = -51
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if dp != 1346589253 {
		y = -31
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if n&1 == 0 {
		y = -32
		goto g
	}
	switch int32(4) {
	case 0:
		goto aS
	case 1:
		goto aT
	case 2:
		goto aU
	case 3:
		goto aV
	case 4:
		goto aW
	case 5:
		goto aX
	case 6:
		goto aY
	case 7:
		goto aZ
	case 8:
		goto a0
	case 9:
		goto a1
	case 10:
		goto a2
	case 11:
		goto a3
	case 12:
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
	case 18:
		goto ba
	case 19:
		goto bb
	case 20:
		goto bc
	case 21:
		goto bd
	case 22:
		goto be
	case 23:
		goto bf
	case 24:
		goto bg
	case 25:
		goto bh
	case 26:
		goto bi
	default:
		bJ = -34
	}
bj:
	y = bJ
	goto g
v:
	y = -55
	goto g
b:
	bJ = 0
	goto bj
be:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(f))) = dE
	goto b
bc:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+98)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dD
	goto b
bb:
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 112
	goto b
a9:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+110)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dC
	goto b
ba:
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+108)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dB
	goto b
a8:
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+102)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dA
	goto b
a7:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(d)+100)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dz
	goto b
a6:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI == -1 {
		goto v
	}
	goto b
a5:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(n)>>13) & 1
	goto b
a3:
	bG = 0
	if n&128 == bG {
		bH = bG
		goto bk
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+92))
	bH = dy
bk:
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	goto b
a4:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(n)>>7) & 1
	goto b
a2:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto b
a1:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(n)>>10) & 1
	goto b
bh:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF == -1 {
		goto v
	}
	goto b
a0:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(n)>>11) & 1
	goto b
bf:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(n)>>22) & 1
	goto b
bg:
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dx<<3 + 88
	goto b
aZ:
	*(*int32)(unsafe.Add(a, uint32(f))) = n << 25 >> 31 & (d + 20)
	goto b
aX:
	bD = 0
	if n&16 == bD {
		bE = bD
		goto bl
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bE = dw
bl:
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	goto b
aY:
	if n&16 != 0 {
		goto bm
	}
	bC = int32(uint32(n)>>8) & 2
bn:
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	goto b
bi:
	dv = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(f))) = dv
	goto b
bd:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != -1 {
		goto b
	}
	goto v
aW:
	du = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(f))) = du
	goto b
aV:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(d)+96)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	goto b
aU:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(d)+106)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ds
	goto b
aT:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(f))) = dr
	goto b
aS:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(f))) = dq
	goto b
bm:
	bC = 1
	goto bn
aR:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if d3&1 != 0 {
		goto bo
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	q = Fn5420(m, L&-8+24)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = L
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(q))) = 644245094401
	bX = q + 16
	if L == aC {
		goto bp
	}
	base.MemoryCopy(m, bX, c+16, L)
bp:
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(bX+L))) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = bY
	m.StepsLeft = b - 1
	bZ = Fn5228(m, 11255088, q, e+208)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if bZ == 0 {
		N = aC
		goto bq
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if d6&128 == 0 {
		goto br
	}
	m.StepsLeft = b - 1
	d7 = Fn5420(m, 28)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	A = d7
bs:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = A
	eb = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = eb
	eo = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(e)+88))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(A))) = eq
	N = A
bq:
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if b0&64 != 0 {
		s = N
		goto i
	}
	ec = *(*int32)(unsafe.Add(a, uint32(q)))
	b1 = ec + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		s = N
		goto i
	}
	if b0&128 == 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn7239(m, q)
	a = m.M
	b = m.StepsLeft
	s = N
i:
	if c == l0 {
		j = s
		goto d
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if el&64 != 0 {
		j = s
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = em + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	if b4 != 0 {
		j = s
		goto d
	}
	b5 = s
	goto F
aQ:
	if d == 0 {
		z = -51
		goto h
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if dJ != 1346589253 {
		z = -31
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if o&1 == 0 {
		z = -32
		goto h
	}
	switch int32(17) {
	case 0:
		goto bu
	case 1:
		goto bv
	case 2:
		goto bw
	case 3:
		goto bx
	case 4:
		goto by
	case 5:
		goto bz
	case 6:
		goto bA
	case 7:
		goto bB
	case 8:
		goto bC
	case 9:
		goto bD
	case 10:
		goto bE
	case 11:
		goto bF
	case 12:
		goto bG
	case 13:
		goto bH
	case 14:
		goto bI
	case 15:
		goto bJ
	case 16:
		goto bK
	case 17:
		goto bL
	case 18:
		goto bM
	case 19:
		goto bN
	case 20:
		goto bO
	case 21:
		goto bP
	case 22:
		goto bQ
	case 23:
		goto bR
	case 24:
		goto bS
	case 25:
		goto bT
	case 26:
		goto bU
	default:
		bU = -34
	}
bV:
	z = bU
	goto h
w:
	z = -55
	goto h
c:
	bU = 0
	goto bV
bQ:
	dY = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	goto c
bO:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+98)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	goto c
bN:
	*(*int32)(unsafe.Add(a, uint32(g))) = d + 112
	goto c
bL:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+110)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dW
	goto c
bM:
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+108)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dV
	goto c
bK:
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+102)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dU
	goto c
bJ:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+100)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dT
	goto c
bI:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	if bT == -1 {
		goto w
	}
	goto c
bH:
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(uint32(o)>>13) & 1
	goto c
bF:
	bR = 0
	if o&128 == bR {
		bS = bR
		goto bW
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+92))
	bS = dS
bW:
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	goto c
bG:
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(uint32(o)>>7) & 1
	goto c
bE:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto c
bD:
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(uint32(o)>>10) & 1
	goto c
bT:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	if bQ == -1 {
		goto w
	}
	goto c
bC:
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(uint32(o)>>11) & 1
	goto c
bR:
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(uint32(o)>>22) & 1
	goto c
bS:
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dR<<3 + 88
	goto c
bB:
	*(*int32)(unsafe.Add(a, uint32(g))) = o << 25 >> 31 & (d + 20)
	goto c
bz:
	bO = 0
	if o&16 == bO {
		bP = bO
		goto bX
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bP = dQ
bX:
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	goto c
bA:
	if o&16 != 0 {
		goto bY
	}
	bN = int32(uint32(o)>>8) & 2
bZ:
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	goto c
bU:
	dP = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(g))) = dP
	goto c
bP:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	if bM != -1 {
		goto c
	}
	goto w
by:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dO
	goto c
bx:
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+96)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	goto c
bw:
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+106)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	goto c
bv:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(g))) = dL
	goto c
bu:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(g))) = dK
	goto c
bY:
	bN = 1
	goto bZ
bo:
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = 13
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = b2
	m.StepsLeft = b - 1
	b3 = Fn5228(m, 11255088, c, e+208)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if b3 == 0 {
		s = b2
		goto i
	}
	ef = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if ef&128 == 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	eg = Fn5420(m, 28)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	B = eg
b1:
	*(*int32)(unsafe.Add(a, uint32(b3))) = B
	ek = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = ek
	er = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = er
	es = *(*int64)(unsafe.Add(a, uint32(e)+88))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = es
	et = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(B))) = et
	s = B
	goto i
br:
	m.StepsLeft = b - 1
	d9 = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	A = d9
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5416(m, q)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	s = N
	goto i
b0:
	m.StepsLeft = b - 1
	ei = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	B = ei
	goto b1
}
func Fn5689(m *base.Module, l0 int32) {
	n := m.StepsLeft
	a := m.M
	var aw, e, F, o, G, H, I, J, K, L, N, O, P, b, c, Q int32
	var f, d, R, g, S, h, T, U, V, W, X int32
	var ax, ay, az, aA, aB, aC, aD, aE, Y, af, Z, ag, aa, ah, ab, ai int64
	var ac, aj, ad, ak, ae, al, am, aF, an, p, q, r, s, t, u, v int64
	var x, w, y, z, A, B, C, D, E, i, j, k, l, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, ao, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, ap, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, aq int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, ar, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, as, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, at, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, au, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, av int64
	aw = m.G0
	e = aw - 128
	m.G0 = e
	F = 0
	for {
		n--
		if n < 0 {
			n = base.StepsOut(m, n)
		}
		if F == 64 {
			break
		}
		o = l0 + F
		ax = int64(*(*uint8)(unsafe.Add(a, uint32(o+105))))
		ay = int64(*(*uint8)(unsafe.Add(a, uint32(o+104))))
		az = int64(*(*uint8)(unsafe.Add(a, uint32(o+106))))
		aA = int64(*(*uint8)(unsafe.Add(a, uint32(o+107))))
		aB = int64(*(*uint8)(unsafe.Add(a, uint32(o+108))))
		aC = int64(*(*uint8)(unsafe.Add(a, uint32(o+109))))
		aD = int64(*(*uint8)(unsafe.Add(a, uint32(o+110))))
		aE = int64(*(*uint8)(unsafe.Add(a, uint32(o+111))))
		*(*int64)(unsafe.Add(a, uint32(e+64+F))) = ax<<48 | ay<<56 | az<<40 | aA<<32 | aB<<24 | aC<<16 | aD<<8 ^ aE
		F = F + 8
		continue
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
	p = Y ^ af
	q = Z ^ ag
	r = aa ^ ah
	s = ab ^ ai
	t = ac ^ aj
	u = ad ^ ak
	v = ae ^ al
	G = 8
	x = am
	w = an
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
		if G == 88 {
			break
		}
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
		l = 56
		b = 3
		aG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[89])))
		c = 255
		aH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[90])))
		aI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[91])))
		aJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[92])))
		Q = base.I32_wrap_i64(p)
		f = 21
		d = 2040
		aK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(f)%32))&d)+uint32(_consts[93])))
		R = base.I32_wrap_i64(q)
		g = 13
		aL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(g)%32))&d)+uint32(_consts[94])))
		S = base.I32_wrap_i64(r)
		h = 5
		aM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(h)%32))&d)+uint32(_consts[95])))
		T = base.I32_wrap_i64(s)
		aN = *(*int64)(unsafe.Add(a, uint32(T&c<<(uint(b)%32))+uint32(_consts[96])))
		aO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[90])))
		aP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[89])))
		aQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[91])))
		aR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[92])))
		U = base.I32_wrap_i64(E)
		aS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(f)%32))&d)+uint32(_consts[93])))
		V = base.I32_wrap_i64(D)
		aT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(g)%32))&d)+uint32(_consts[94])))
		W = base.I32_wrap_i64(C)
		aU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(h)%32))&d)+uint32(_consts[95])))
		X = base.I32_wrap_i64(B)
		aV = *(*int64)(unsafe.Add(a, uint32(X&c<<(uint(b)%32))+uint32(_consts[96])))
		ao = aO ^ aP ^ aQ ^ aR ^ aS ^ aT ^ aU ^ aV
		aW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[89])))
		aX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[90])))
		aY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[91])))
		aZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[92])))
		a0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(f)%32))&d)+uint32(_consts[93])))
		a1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(g)%32))&d)+uint32(_consts[94])))
		a2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(h)%32))&d)+uint32(_consts[95])))
		a3 = *(*int64)(unsafe.Add(a, uint32(L&c<<(uint(b)%32))+uint32(_consts[96])))
		a4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[90])))
		a5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[89])))
		a6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[91])))
		a7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[92])))
		a8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(f)%32))&d)+uint32(_consts[93])))
		a9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(g)%32))&d)+uint32(_consts[94])))
		ba = *(*int64)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(h)%32))&d)+uint32(_consts[95])))
		bb = *(*int64)(unsafe.Add(a, uint32(H&c<<(uint(b)%32))+uint32(_consts[96])))
		ap = a4 ^ a5 ^ a6 ^ a7 ^ a8 ^ a9 ^ ba ^ bb
		bc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[89])))
		bd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[90])))
		be = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[91])))
		bf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[92])))
		bg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(f)%32))&d)+uint32(_consts[93])))
		bh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(g)%32))&d)+uint32(_consts[94])))
		bi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(h)%32))&d)+uint32(_consts[95])))
		bj = *(*int64)(unsafe.Add(a, uint32(N&c<<(uint(b)%32))+uint32(_consts[96])))
		bk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[90])))
		bl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[89])))
		bm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[91])))
		bn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[92])))
		bo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(f)%32))&d)+uint32(_consts[93])))
		bp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(g)%32))&d)+uint32(_consts[94])))
		bq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(h)%32))&d)+uint32(_consts[95])))
		br = *(*int64)(unsafe.Add(a, uint32(I&c<<(uint(b)%32))+uint32(_consts[96])))
		aq = bk ^ bl ^ bm ^ bn ^ bo ^ bp ^ bq ^ br
		bs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[89])))
		bt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[90])))
		bu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[91])))
		bv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[92])))
		bw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(f)%32))&d)+uint32(_consts[93])))
		bx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(g)%32))&d)+uint32(_consts[94])))
		by = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(h)%32))&d)+uint32(_consts[95])))
		bz = *(*int64)(unsafe.Add(a, uint32(O&c<<(uint(b)%32))+uint32(_consts[96])))
		bA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[90])))
		bB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[89])))
		bC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[91])))
		bD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[92])))
		bE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(f)%32))&d)+uint32(_consts[93])))
		bF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(g)%32))&d)+uint32(_consts[94])))
		bG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(h)%32))&d)+uint32(_consts[95])))
		bH = *(*int64)(unsafe.Add(a, uint32(J&c<<(uint(b)%32))+uint32(_consts[96])))
		bI = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[97])))
		ar = bA ^ bB ^ bC ^ bD ^ bE ^ bF ^ bG ^ bH ^ bI
		bJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[89])))
		bK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[90])))
		bL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[91])))
		bM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[92])))
		bN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(f)%32))&d)+uint32(_consts[93])))
		bO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(g)%32))&d)+uint32(_consts[94])))
		bP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(h)%32))&d)+uint32(_consts[95])))
		bQ = *(*int64)(unsafe.Add(a, uint32(S&c<<(uint(b)%32))+uint32(_consts[96])))
		bR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[90])))
		bS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[89])))
		bT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[91])))
		bU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[92])))
		bV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(f)%32))&d)+uint32(_consts[93])))
		bW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(g)%32))&d)+uint32(_consts[94])))
		bX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(h)%32))&d)+uint32(_consts[95])))
		bY = *(*int64)(unsafe.Add(a, uint32(W&c<<(uint(b)%32))+uint32(_consts[96])))
		as = bR ^ bS ^ bT ^ bU ^ bV ^ bW ^ bX ^ bY
		bZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[89])))
		b0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[90])))
		b1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[91])))
		b2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[92])))
		b3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(f)%32))&d)+uint32(_consts[93])))
		b4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(g)%32))&d)+uint32(_consts[94])))
		b5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(h)%32))&d)+uint32(_consts[95])))
		b6 = *(*int64)(unsafe.Add(a, uint32(R&c<<(uint(b)%32))+uint32(_consts[96])))
		b7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[90])))
		b8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[89])))
		b9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[91])))
		ca = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[92])))
		cb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(f)%32))&d)+uint32(_consts[93])))
		cc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(g)%32))&d)+uint32(_consts[94])))
		cd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(h)%32))&d)+uint32(_consts[95])))
		ce = *(*int64)(unsafe.Add(a, uint32(V&c<<(uint(b)%32))+uint32(_consts[96])))
		at = b7 ^ b8 ^ b9 ^ ca ^ cb ^ cc ^ cd ^ ce
		cf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[89])))
		cg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[90])))
		ch = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[91])))
		ci = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[92])))
		cj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(f)%32))&d)+uint32(_consts[93])))
		ck = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(g)%32))&d)+uint32(_consts[94])))
		cl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(h)%32))&d)+uint32(_consts[95])))
		cm = *(*int64)(unsafe.Add(a, uint32(Q&c<<(uint(b)%32))+uint32(_consts[96])))
		cn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[90])))
		co = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[89])))
		cp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[91])))
		cq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[92])))
		cr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(f)%32))&d)+uint32(_consts[93])))
		cs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(g)%32))&d)+uint32(_consts[94])))
		ct = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(h)%32))&d)+uint32(_consts[95])))
		cu = *(*int64)(unsafe.Add(a, uint32(U&c<<(uint(b)%32))+uint32(_consts[96])))
		au = cn ^ co ^ cp ^ cq ^ cr ^ cs ^ ct ^ cu
		cv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[89])))
		cw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[90])))
		cx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[91])))
		cy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[92])))
		cz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(f)%32))&d)+uint32(_consts[93])))
		cA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(g)%32))&d)+uint32(_consts[94])))
		cB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(h)%32))&d)+uint32(_consts[95])))
		cC = *(*int64)(unsafe.Add(a, uint32(P&c<<(uint(b)%32))+uint32(_consts[96])))
		cD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[90])))
		cE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[89])))
		cF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[91])))
		cG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[92])))
		cH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(f)%32))&d)+uint32(_consts[93])))
		cI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(g)%32))&d)+uint32(_consts[94])))
		cJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(h)%32))&d)+uint32(_consts[95])))
		cK = *(*int64)(unsafe.Add(a, uint32(K&c<<(uint(b)%32))+uint32(_consts[96])))
		av = cD ^ cE ^ cF ^ cG ^ cH ^ cI ^ cJ ^ cK
		p = cv ^ cw ^ cx ^ cy ^ cz ^ cA ^ cB ^ cC ^ av
		q = cf ^ cg ^ ch ^ ci ^ cj ^ ck ^ cl ^ cm ^ au
		r = bZ ^ b0 ^ b1 ^ b2 ^ b3 ^ b4 ^ b5 ^ b6 ^ at
		s = bJ ^ bK ^ bL ^ bM ^ bN ^ bO ^ bP ^ bQ ^ as
		t = aG ^ aH ^ aI ^ aJ ^ aK ^ aL ^ aM ^ aN ^ ao
		u = aW ^ aX ^ aY ^ aZ ^ a0 ^ a1 ^ a2 ^ a3 ^ ap
		v = bs ^ bt ^ bu ^ bv ^ bw ^ bx ^ by ^ bz ^ ar
		G = G + 8
		x = aq
		w = bc ^ bd ^ be ^ bf ^ bg ^ bh ^ bi ^ bj ^ aq
		y = ar
		z = ap
		A = ao
		B = as
		C = at
		D = au
		E = av
		continue
		break
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an ^ w
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = af ^ p ^ Y
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ag ^ q ^ Z
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ah ^ r ^ aa
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ai ^ s ^ ab
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aj ^ t ^ ac
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ak ^ u ^ ad
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = al ^ v ^ ae
	base.MemoryFill(m, e, int32(0), int32(64))
	m.G0 = e + 128
	m.StepsLeft = n
	return
}
func Fn6051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cz, c, au, cA, cB, av, i, aw, j, cC, k, cD, ax, cE, ay, az int32
	var aA, aB, cF, cG, cH, cI, l, n, aC, o, cJ, p, cK, aD, cL, aE int32
	var aF, aG, aH, cM, cN, cO, cP, cQ, aI, aJ, q, aK, r, cR, s, cS int32
	var aL, cT, aM, aN, aO, aP, cU, cV, cW, t, aQ, u, cX, v, cY, aR int32
	var cZ, aS, aT, aU, w, aV, x, c0, y, c1, aW, c2, aX, aY, aZ, a0 int32
	var c3, c4, z, c5, c6, a1, A, a2, B, c7, C, c8, a3, c9, a4, a5 int32
	var a6, a7, da, D, a8, E, db, F, dc, a9, dd, ba, bb, bc, bd, de int32
	var be, df, bf, G, bg, H, dg, I, dh, bh, di, bi, bj, bk, bl, dj int32
	var dk, dl, dm, dn, J, K, bm, L, do, N, dp, bn, dq, bo, bp, bq int32
	var br, dr, ds, dt, du, bs, O, bt, P, dv, Q, dw, bu, dx, bv, bw int32
	var bx, dy, dz, d, dA, g, R, by, S, dB, T, dC, bz, dD, bA, bB int32
	var bC, bD, dE, U, dF, V, dG, W, dH, dI, X, bE, dJ, dK, bF, dL int32
	var bG, dM, bH, dN, dO, dP, dQ, bI, dR, bJ, bK, dS, dT, Y, dU, dV int32
	var dW, dX, Z, h, dY, aa, bL, ab, dZ, ac, d0, bM, d1, bN, bO, bP int32
	var bQ, d2, d3, d4, d5, d6, d7, ad, bR, ae, d8, af, d9, bS, ea, bT int32
	var bU, bV, eb, ec, ed, bW, e, ee, bX, ag, ef, ah, eg, bY, eh, bZ int32
	var b0, b1, b2, ei, ej, b3, ai, ek, aj, el, b4, em, b5, b6, b7, b8 int32
	var en, eo, ep, b9, eq, er, ca, f, es, cb, ak, et, al, eu, cc, ev int32
	var cd, ce, cf, cg, ew, ex, ch, am, ey, an, ez, ci, eA, cj, ck, cl int32
	var cm, eB, eC, eD, cn, eE, ao, co, ap, eF, aq, eG, cp, eH, cq, cr int32
	var cs, eI, eJ, eK, eL, ar, ct, as, eM, at, eN, cu, eO, cv, cw, cx int32
	var cy, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cF, cM, cU, c3, da, de, dj, dr, dO, d2, ei, en, ew, eB, eP
	cz = m.G0
	c = cz - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l2
	if l1 == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if au == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = au + 16
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8572788, c+64)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8569800, c+48)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if av&64 == 0 {
		l = av
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto j
	}
	k = 9
k:
	m.StepsLeft = b - 1
	Fn5447(m, l0, k)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	cE = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = k
	az = ax
	aA = cE
l:
	aB = az + aA
	cF = 0
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	*(*uint8)(unsafe.Add(a, uint32(aB)+24)) = uint8(cG)
	eT = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = eT
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = ay
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = cI
i:
	if l&32 == 0 {
		aI = l
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto n
	}
	p = 6
o:
	m.StepsLeft = b - 1
	Fn5447(m, l0, p)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = p
	aF = aD
	aG = cL
p:
	aH = aF + aG
	cM = 0
	cN = int32(*(*uint16)(unsafe.Add(a, _consts[100])))
	*(*uint16)(unsafe.Add(a, uint32(aH)+20)) = uint16(cN)
	cO = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = aE
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = cQ
m:
	aJ = 7
	switch aI&aJ + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	case 3:
		goto s
	}
t:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = c6 & 7168
	if a1 == 2048 {
		goto u
	}
	if a1 != 4096 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A != 0 {
		goto w
	}
	C = 13
x:
	m.StepsLeft = b - 1
	Fn5447(m, l0, C)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c9 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = a3
	a5 = C
	a6 = c9
y:
	a7 = a4 + a6
	da = 0
	eV = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(a7)+21)) = eV
	eW = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(a7)+16)) = eW
	be = a5
z:
	df = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = be
v:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bf&16 == 0 {
		J = bf
		goto A
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G != 0 {
		goto B
	}
	I = 7
C:
	m.StepsLeft = b - 1
	Fn5447(m, l0, I)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	di = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = I
	bj = bh
	bk = di
D:
	bl = bj + bk
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(bl)+19)) = dk
	dl = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = bi
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = dn
A:
	if J&128 == 0 {
		bs = J
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K != 0 {
		goto F
	}
	N = 9
G:
	m.StepsLeft = b - 1
	Fn5447(m, l0, N)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	dq = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = N
	bp = bn
	bq = dq
H:
	br = bp + bq
	dr = 0
	ds = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	*(*uint8)(unsafe.Add(a, uint32(br)+24)) = uint8(ds)
	eZ = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(br)+16)) = eZ
	dt = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dt)+12)) = bo
	du = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = du
E:
	if bs&512 == 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O != 0 {
		goto J
	}
	Q = 8
K:
	m.StepsLeft = b - 1
	Fn5447(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	dx = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bv = Q
	bw = bu
	bx = dx
L:
	*(*int64)(unsafe.Add(a, uint32(bw+bx)+16)) = 2336349463791167862
	dy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = bv
I:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if dz&33554431 == 0 {
		goto b
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e0
	m.StepsLeft = b - 1
	d = Fn4904(m, c+40)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R == 0 {
		T = g
		goto M
	}
	by = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = by + g
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) < uint32(dB) {
		bA = S
		bB = R
		bC = by
		goto N
	}
	T = S
M:
	m.StepsLeft = b - 1
	Fn5447(m, l0, T)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	dD = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bA = T
	bB = bz
	bC = dD
N:
	if g == 0 {
		goto O
	}
	bD = 16
	base.MemoryCopy(m, bB+bC+bD, d+bD, g)
O:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = bA
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U != 0 {
		goto P
	}
	W = 1
Q:
	m.StepsLeft = b - 1
	Fn5447(m, l0, W)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = W
	bE = dI
R:
	dJ = 32
	*(*uint8)(unsafe.Add(a, uint32(bE+X+15))) = uint8(dJ)
	dK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = X
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bF&64 != 0 {
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	bG = dL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto b
	}
	if bF&128 == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
b:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bH != 0 {
		bI = bH
		goto T
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	dO = Fn4906(m, dN, c+72, c+76, 0)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bI = dQ
T:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bI
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8428924, c+32)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bK&16 == 0 {
		goto U
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bJ)+32))
	dT = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = dS + dT<<4
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if dU != 12 {
		Z = Y
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(Y)))
	h = dV
V:
	if h == 0 {
		goto e
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dY == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa != 0 {
		goto W
	}
	ac = 3
X:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ac)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = bM
	bO = ac
	bP = d1
Y:
	bQ = bN + bP
	d2 = 0
	d3 = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	*(*uint8)(unsafe.Add(a, uint32(bQ)+18)) = uint8(d3)
	d4 = int32(*(*uint16)(unsafe.Add(a, _consts[109])))
	*(*uint16)(unsafe.Add(a, uint32(bQ)+16)) = uint16(d4)
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = bO
	m.StepsLeft = b - 1
	Fn5959(m, l0, h)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
e:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if d7 == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad != 0 {
		goto Z
	}
	af = 2
aa:
	m.StepsLeft = b - 1
	Fn5447(m, l0, af)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	ea = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bT = af
	bU = bS
	bV = ea
ab:
	eb = 31520
	*(*uint16)(unsafe.Add(a, uint32(bU+bV)+16)) = uint16(eb)
	ec = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = bT
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(ed)))
	if bW == 0 {
		goto ac
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+4)))
	if ee&32 == 0 {
		goto ad
	}
	if e != 0 {
		goto ae
	}
	ah = 11
af:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ah)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	eh = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	bZ = ah
	b0 = bY
	b1 = eh
ag:
	b2 = b0 + b1
	ei = 0
	ej = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(b2)+23)) = ej
	e1 = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b2)+16)) = e1
	b9 = bZ
ah:
	eq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eq)+12)) = b9
ac:
	er = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if ca == 0 {
		goto ai
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+4)))
	if es&32 == 0 {
		goto aj
	}
	if f != 0 {
		goto ak
	}
	al = 11
al:
	m.StepsLeft = b - 1
	Fn5447(m, l0, al)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	ev = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	cd = cc
	ce = ev
	cf = al
am:
	cg = cd + ce
	ew = 0
	ex = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(cg)+23)) = ex
	e2 = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(cg)+16)) = e2
	cn = cf
an:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = cn
ai:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao != 0 {
		goto ao
	}
	aq = 2
ap:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	eH = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cq = cp
	cr = eH
	cs = aq
aq:
	eI = 32032
	*(*uint16)(unsafe.Add(a, uint32(cq+cr)+16)) = uint16(eI)
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eJ)+12)) = cs
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ar != 0 {
		goto ar
	}
	at = 3
as:
	m.StepsLeft = b - 1
	Fn5447(m, l0, at)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	eO = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cv = cu
	cw = eO
	cx = at
at:
	cy = cv + cw
	eP = 0
	eQ = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	*(*uint8)(unsafe.Add(a, uint32(cy)+18)) = uint8(eQ)
	eR = int32(*(*uint16)(unsafe.Add(a, _consts[115])))
	*(*uint16)(unsafe.Add(a, uint32(cy)+16)) = uint16(eR)
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = cx
	m.G0 = c + 80
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8569800, c+16)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8428907, c)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
j:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = aw + 9
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(cC) {
		ay = j
		az = i
		aA = aw
		goto l
	}
	k = j
	goto k
n:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aC + 6
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(cJ) {
		aE = o
		aF = n
		aG = aC
		goto p
	}
	p = o
	goto o
d:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = z
	goto t
r:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		goto au
	}
	y = 10
av:
	m.StepsLeft = b - 1
	Fn5447(m, l0, y)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = y
	aY = aW
	aZ = c2
aw:
	a0 = aY + aZ
	c3 = 0
	c4 = int32(*(*uint16)(unsafe.Add(a, _consts[116])))
	*(*uint16)(unsafe.Add(a, uint32(a0)+24)) = uint16(c4)
	eU = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(a0)+16)) = eU
	z = aX
	goto d
s:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != 0 {
		goto ax
	}
	v = 8
ay:
	m.StepsLeft = b - 1
	Fn5447(m, l0, v)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = v
	aT = aR
	aU = cZ
az:
	*(*int64)(unsafe.Add(a, uint32(aT+aU)+16)) = 2334399943808742000
	z = aS
	goto d
q:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		s = aJ
		goto aA
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = aK + 7
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(r) < uint32(cR) {
		aM = r
		aN = q
		aO = aK
		goto aB
	}
	s = r
aA:
	m.StepsLeft = b - 1
	Fn5447(m, l0, s)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	cT = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aM = s
	aN = aL
	aO = cT
aB:
	aP = aN + aO
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(aP)+19)) = cV
	cW = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = cW
	z = aM
	goto d
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = aQ + 8
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(cX) {
		aS = u
		aT = t
		aU = aQ
		goto az
	}
	v = u
	goto ay
au:
	aV = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = aV + 10
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(c0) {
		aX = x
		aY = w
		aZ = aV
		goto aw
	}
	y = x
	goto av
u:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D != 0 {
		goto aC
	}
	F = 15
aD:
	m.StepsLeft = b - 1
	Fn5447(m, l0, F)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dd = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = a9
	bb = F
	bc = dd
aE:
	bd = ba + bc
	de = 0
	eX = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(bd)+23)) = eX
	eY = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(bd)+16)) = eY
	be = bb
	goto z
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = a2 + 13
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(c7) {
		a4 = A
		a5 = B
		a6 = a2
		goto y
	}
	C = B
	goto x
aC:
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = a8 + 15
	db = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(E) < uint32(db) {
		ba = D
		bb = E
		bc = a8
		goto aE
	}
	F = E
	goto aD
B:
	bg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = bg + 7
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(H) < uint32(dg) {
		bi = H
		bj = G
		bk = bg
		goto D
	}
	I = H
	goto C
F:
	bm = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = bm + 9
	do = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(L) < uint32(do) {
		bo = L
		bp = K
		bq = bm
		goto H
	}
	N = L
	goto G
J:
	bt = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = bt + 8
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(P) < uint32(dv) {
		bv = P
		bw = O
		bx = bt
		goto L
	}
	Q = P
	goto K
P:
	dF = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = dF + 1
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(V) < uint32(dG) {
		X = V
		bE = U
		goto R
	}
	W = V
	goto Q
S:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto b
c:
	h = Z
	goto V
U:
	if bK&512 != 0 {
		Z = 0
		goto c
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bJ)+28))
	dX = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = dW + (dX+-32)&-16
	goto c
W:
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = bL + 3
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ab) < uint32(dZ) {
		bN = aa
		bO = ab
		bP = bL
		goto Y
	}
	ac = ab
	goto X
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = bR + 2
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(d8) {
		bT = ae
		bU = ad
		bV = bR
		goto ab
	}
	af = ae
	goto aa
ad:
	if e != 0 {
		goto aF
	}
	aj = 5
aG:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aj)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	em = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b5 = aj
	b6 = b4
	b7 = em
aH:
	b8 = b6 + b7
	en = 0
	eo = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	*(*uint8)(unsafe.Add(a, uint32(b8)+20)) = uint8(eo)
	ep = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = ep
	b9 = b5
	goto ah
ae:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = bX + 11
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(ef) {
		bZ = ag
		b0 = e
		b1 = bX
		goto ag
	}
	ah = ag
	goto af
aF:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = b3 + 5
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ai) < uint32(ek) {
		b5 = ai
		b6 = e
		b7 = b3
		goto aH
	}
	aj = ai
	goto aG
aj:
	if f != 0 {
		goto aI
	}
	an = 5
aJ:
	m.StepsLeft = b - 1
	Fn5447(m, l0, an)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	eA = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	cj = ci
	ck = eA
	cl = an
aK:
	cm = cj + ck
	eB = 0
	eC = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	*(*uint8)(unsafe.Add(a, uint32(cm)+20)) = uint8(eC)
	eD = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(cm)+16)) = eD
	cn = cl
	goto an
ak:
	cb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = cb + 11
	et = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ak) < uint32(et) {
		cd = f
		ce = cb
		cf = ak
		goto am
	}
	al = ak
	goto al
aI:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = ch + 5
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(am) < uint32(ey) {
		cj = f
		ck = ch
		cl = am
		goto aK
	}
	an = am
	goto aJ
ao:
	co = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = co + 2
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ap) < uint32(eF) {
		cq = ao
		cr = co
		cs = ap
		goto aq
	}
	aq = ap
	goto ap
ar:
	ct = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = ct + 3
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(as) < uint32(eM) {
		cv = ar
		cw = ct
		cx = as
		goto at
	}
	at = as
	goto as
}
func Fn6852(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, aZ, b, am, k, e, d, f, g, h, i, j, l, a0, a1, a2 int32
	var a3, T, a4, a5, a6, a7, a8, a9, ba, bb, an, ao, U, V, ap, bc int32
	var bd, aq, ar, G, w, as, be, bf, bg, bh, bi, bj, at, au, H, p int32
	var I, av, bk, bl, bm, bn, bo, bp, aw, ax, ay, J, q, K, L, az int32
	var bq, br, bs, bt, bu, bv, aA, aB, aC, N, o, r, s, t, aD, O int32
	var bw, bx, W, by, bz, aE, bA, bB, bC, aF, aG, X, Y, Z, aa, ab int32
	var ac, aH, bD, bE, aI, aJ, P, u, x, y, z, A, aK, bF, bG, aL int32
	var bH, bI, bJ, bK, aM, aN, Q, v, B, C, D, E, F, aO, bL, bM int32
	var bN, ad, aP, aQ, bO, bP, bQ, bR, aR, aS, R, ae, S, af, ag, ah int32
	var ai, aj, aT, aU, bS, bT, bU, bV, bW, bX, bY, bZ, aV, aW, ak, aX int32
	var aY, b0, al, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca int64
	_, _, _, _, _, _, _ = a1, ba, bi, bB, bJ, bQ, bX
	n = 0
	aZ = m.G0
	b = aZ - 1632
	m.G0 = b
	am = -1
	k = n
	e = n
	d = n
	f = n
	g = n
	h = n
	i = n
	j = n
	l = n
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch am + -1 {
	case 0:
		R = k
		ae = e
		S = d
		af = f
		ag = g
		ah = h
		ai = i
		aj = j
		aT = l
		goto b
	case 1:
		Q = k
		v = e
		B = f
		C = g
		D = h
		E = i
		F = j
		aO = l
		goto c
	case 2:
		P = k
		u = f
		x = g
		y = h
		z = i
		A = j
		aK = l
		goto d
	case 3:
		X = k
		Y = f
		Z = g
		aa = h
		ab = i
		ac = j
		aH = l
		goto e
	case 4:
		N = k
		o = g
		r = h
		s = i
		t = j
		aD = l
		goto i
	case 5:
		J = k
		q = h
		K = i
		L = j
		az = l
		goto j
	case 6:
		H = k
		p = i
		I = j
		av = l
		goto k
	case 7:
		G = k
		w = j
		as = l
		goto l
	case 8:
		U = k
		V = j
		ap = l
		goto m
	default:
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = a0
	a1 = 741
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	a3 = a2 | 1
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(a3)
	T = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	a4 = *(*int32)(unsafe.Add(a, _consts[47]))
	if a4 == -1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = j
	a5 = T & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(a5)
	m.StepsLeft = c - 1
	Fn391(m)
	a = m.M
	c = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
n:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if a7 != 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = j
	a8 = T & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(a8)
	m.StepsLeft = c - 1
	Fn2659(m)
	a = m.M
	c = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
o:
	ba = 256
	bb = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = b + 1424
	an = b + 1424
	ao = b + 12
	if ao == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	U = T
	V = bb
	ap = 0
m:
	if ap != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = V
	bc = U & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(bc)
	m.StepsLeft = c - 1
	Fn5333(m)
	a = m.M
	c = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, _consts[129])) = b + 1248
	aq = b + 1248
	ar = b + 12
	if ar == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	G = U
	w = V
	as = 0
l:
	if as != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = w
	be = G & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(be)
	m.StepsLeft = c - 1
	Fn2737(m)
	a = m.M
	c = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, _consts[129])) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = w
	bg = G & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(bg)
	m.StepsLeft = c - 1
	Fn2495(m)
	a = m.M
	c = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = 256
	bj = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = b + 1072
	at = b + 1072
	au = b + 12
	if au == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	H = G
	p = bj
	I = w
	av = 0
k:
	if av == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1612)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1616)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+1624)) = I
		bk = H & 1
		*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(bk)
		bl = 0
		*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(bl)
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = p
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if bm != 1 {
		aw = p
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = I
	bn = H & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(bn)
	m.StepsLeft = c - 1
	Fn3523(m)
	a = m.M
	c = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, _consts[129]))
	aw = bp
u:
	*(*int32)(unsafe.Add(a, _consts[129])) = b + 896
	ax = b + 896
	ay = b + 12
	if ay == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	J = H
	q = aw
	K = p
	L = I
	az = 0
j:
	if az != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = L
	bq = J & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(bq)
	m.StepsLeft = c - 1
	Fn2720(m)
	a = m.M
	c = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, _consts[129])) = q
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if bs != 1 {
		aA = q
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = L
	bt = J & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(bt)
	m.StepsLeft = c - 1
	Fn2661(m)
	a = m.M
	c = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, _consts[129]))
	aA = bv
x:
	*(*int32)(unsafe.Add(a, _consts[129])) = b + 720
	aB = b + 720
	aC = b + 12
	if aC == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	N = J
	o = aA
	r = q
	s = K
	t = L
	aD = 0
i:
	if aD != 0 {
		goto f
	}
	O = 0
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if O == 6 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = t
	bw = N & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(bw)
	m.StepsLeft = c - 1
	Fn5095(m, O<<4+11257232)
	a = m.M
	c = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	O = O + 1
	goto z
A:
	m.G0 = b + 1632
	m.StepsLeft = c
	return
a:
	bZ = int32(m.ExcTag)
	ca = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bZ == 0 {
		goto B
	}
	m.ExcPending = 1
C:
	m.StepsLeft = c
	return
b:
	if aT != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = aj
	aU = 1
	bS = R & aU
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(bS)
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	m.StepsLeft = c - 1
	Fn5433(m, (bT|(R^-1))&aU, 0)
	a = m.M
	c = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, _consts[129])) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = aj
	bV = R & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(bV)
	bW = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = c - 1
	bX = Fn5428(m, bW)
	a = m.M
	c = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto A
c:
	if aO != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = F
	bL = Q & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(bL)
	m.StepsLeft = c - 1
	Fn2950(m)
	a = m.M
	c = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
E:
	*(*int32)(unsafe.Add(a, _consts[129])) = v
	bN = *(*int32)(unsafe.Add(a, _consts[51]))
	ad = bN
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = F
	aP = Q & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	m.StepsLeft = c - 1
	Fn5416(m, ad)
	a = m.M
	c = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if aQ != 0 {
		ad = aQ
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(aP)
	m.StepsLeft = c - 1
	Fn5298(m)
	a = m.M
	c = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = 256
	bR = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = b + 16
	aR = b + 16
	aS = b + 12
	if aS == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	R = Q
	ae = v
	S = bR
	af = B
	ag = C
	ah = D
	ai = E
	aj = F
	aT = 0
	goto b
d:
	if aK != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = A
	bF = P & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(bF)
	m.StepsLeft = c - 1
	Fn2788(m)
	a = m.M
	c = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
H:
	*(*int32)(unsafe.Add(a, _consts[129])) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = A
	aL = P & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(aL)
	m.StepsLeft = c - 1
	Fn2789(m)
	a = m.M
	c = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(aL)
	m.StepsLeft = c - 1
	Fn259(m)
	a = m.M
	c = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = 256
	bK = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = b + 192
	aM = b + 192
	aN = b + 12
	if aN == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	Q = P
	v = bK
	B = u
	C = x
	D = y
	E = z
	F = A
	aO = 0
	goto c
e:
	if aH != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = ac
	bD = X & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(bD)
	m.StepsLeft = c - 1
	Fn3525(m)
	a = m.M
	c = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, _consts[129])) = b + 368
	aI = b + 368
	aJ = b + 12
	if aJ == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	P = X
	u = Y
	x = Z
	y = aa
	z = ab
	A = ac
	aK = 0
	goto d
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[129])) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = t
	W = N & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(W)
	m.StepsLeft = c - 1
	Fn5334(m)
	a = m.M
	c = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(W)
	m.StepsLeft = c - 1
	Fn6853(m)
	a = m.M
	c = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[133]))
	if aE == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(W)
	m.StepsLeft = c - 1
	Fn5416(m, aE)
	a = m.M
	c = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = 0
L:
	*(*int64)(unsafe.Add(a, _consts[134])) = -4294967296
	bB = 256
	bC = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = b + 544
	aF = b + 544
	aG = b + 12
	if aG != 0 {
		*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 4
		*(*int32)(unsafe.Add(a, uint32(aF))) = aG
		X = N
		Y = bC
		Z = o
		aa = r
		ab = s
		ac = t
		aH = 0
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aV = int32(ca)
	m.G0 = b
	aW = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = b + 12
	aY = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aY == 0 {
		goto g
	}
	if aX == 0 {
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b0 == aX {
		goto M
	}
	al = 0
N:
	if al != 0 {
		b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1631)))
		b2 = *(*int32)(unsafe.Add(a, uint32(b)+1624))
		b3 = *(*int32)(unsafe.Add(a, uint32(b)+1620))
		b4 = *(*int32)(unsafe.Add(a, uint32(b)+1616))
		b5 = *(*int32)(unsafe.Add(a, uint32(b)+1612))
		b6 = *(*int32)(unsafe.Add(a, uint32(b)+1608))
		b7 = *(*int32)(unsafe.Add(a, uint32(b)+1604))
		b8 = *(*int32)(unsafe.Add(a, uint32(b)+1600))
		am = al
		k = b1
		e = b7
		d = b8
		f = b6
		g = b5
		h = b4
		i = b3
		j = b2
		l = aW
		goto h
	}
	m.StepsLeft = c - 1
	Fn6904(m, ak, aW)
	a = m.M
	c = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	al = aY
	goto N
}
func Fn7052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var b2, g, d, al, O, am, b3, an, w, o, ao, b4, P, ap, aq, ar int32
	var x, b5, as, at, Q, au, b6, av, y, p, aw, b7, R, ax, ay, az int32
	var z, b8, aA, aB, S, aC, b9, aD, A, q, aE, ca, T, aF, aG, aH int32
	var B, cb, aI, aJ, U, aK, cc, aL, C, r, aM, cd, V, aN, aO, aP int32
	var ce, aQ, cf, aR, f, i, W, j, aS, aT, aU, X, aV, aW, aX, Y int32
	var cg, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, D int32
	var E, Z, aa, bc, ab, bd, be, bf, k, l, F, n, bg, ac, bh, bi int32
	var bj, bk, bl, bm, c, ch, bn, ci, bo, cj, bp, ck, bq, cl, br, cm int32
	var bs, cn, bt, co, cp, bu, bv, bw, e, bx, ad, by, cq, bz, G, s int32
	var bA, cr, ae, bB, bC, bD, H, cs, bE, bF, af, bG, ct, bH, I, t int32
	var bI, cu, ag, bJ, bK, bL, J, cv, bM, bN, ah, bO, cw, bP, K, u int32
	var bQ, cx, ai, bR, bS, bT, L, cy, bU, bV, aj, bW, cz, bX, N, v int32
	var bY, cA, ak, bZ, b0, b1, cB, b int32
	_, _, _, _, _, _, _, _ = b4, b7, ca, cd, cr, cu, cx, cA
	b2 = m.G0
	g = b2 - 16
	switch l0 + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = 5
	m.StepsLeft = h
	return -1
a:
	m.StepsLeft = h
	return b
j:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aQ != 58 {
		aR = l1
		goto e
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if cf == 58 {
		goto k
	}
	m.StepsLeft = h
	return 0
i:
	d = 0
	al = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	O = al + -48
	if 9 < uint32(O) {
		b = d
		goto a
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32(am+-48) <= 9 {
		goto l
	}
	aq = O
	ar = 1
m:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aq)
	x = l1 + ar
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if b5 != 46 {
		b = d
		goto a
	}
	as = x + 1
	at = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	Q = at + -48
	if 9 < uint32(Q) {
		b = d
		goto a
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(x)+2)))
	if uint32(au+-48) <= 9 {
		goto n
	}
	ay = 1
	az = Q
o:
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(az)
	z = as + ay
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if b8 != 46 {
		b = d
		goto a
	}
	aA = z + 1
	aB = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	S = aB + -48
	if 9 < uint32(S) {
		b = d
		goto a
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	if uint32(aC+-48) <= 9 {
		goto p
	}
	aG = 1
	aH = S
q:
	*(*uint8)(unsafe.Add(a, uint32(l2)+2)) = uint8(aH)
	B = aA + aG
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cb != 46 {
		b = d
		goto a
	}
	aI = B + 1
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	U = aJ + -48
	if 9 < uint32(U) {
		b = d
		goto a
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(B)+2)))
	if 9 < uint32(aK+-48) {
		aO = U
		aP = 1
		goto r
	}
	if aJ == 48 {
		b = d
		goto a
	}
	cc = int32(*(*int8)(unsafe.Add(a, uint32(B)+3)))
	aL = -48
	C = cc + aL
	r = 10
	aM = U*r + aK + aL
	cd = base.B2i32(uint32(C) < uint32(r))
	if uint32(C) < uint32(r) {
		goto s
	}
	V = aM
t:
	if 255 < uint32(V) {
		b = d
		goto a
	}
	if uint32(C) < uint32(r) {
		goto u
	}
	aN = 2
v:
	aO = V
	aP = aN
r:
	*(*uint8)(unsafe.Add(a, uint32(l2)+3)) = uint8(aO)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aI+aP))))
	m.StepsLeft = h
	return base.B2i32(ce == 0)
l:
	if al == 48 {
		b = d
		goto a
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	an = -48
	w = b3 + an
	o = 10
	ao = O*o + am + an
	b4 = base.B2i32(uint32(w) < uint32(o))
	if uint32(w) < uint32(o) {
		goto w
	}
	P = ao
x:
	if 255 < uint32(P) {
		b = d
		goto a
	}
	if uint32(w) < uint32(o) {
		goto y
	}
	ap = 2
z:
	aq = P
	ar = ap
	goto m
w:
	P = w + ao*o
	goto x
y:
	ap = 3
	goto z
n:
	if at == 48 {
		b = d
		goto a
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(x)+3)))
	av = -48
	y = b6 + av
	p = 10
	aw = Q*p + au + av
	b7 = base.B2i32(uint32(y) < uint32(p))
	if uint32(y) < uint32(p) {
		goto A
	}
	R = aw
B:
	if 255 < uint32(R) {
		b = d
		goto a
	}
	if uint32(y) < uint32(p) {
		goto C
	}
	ax = 2
D:
	ay = ax
	az = R
	goto o
A:
	R = y + aw*p
	goto B
C:
	ax = 3
	goto D
p:
	if aB == 48 {
		b = d
		goto a
	}
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(z)+3)))
	aD = -48
	A = b9 + aD
	q = 10
	aE = S*q + aC + aD
	ca = base.B2i32(uint32(A) < uint32(q))
	if uint32(A) < uint32(q) {
		goto E
	}
	T = aE
F:
	if 255 < uint32(T) {
		b = d
		goto a
	}
	if uint32(A) < uint32(q) {
		goto G
	}
	aF = 2
H:
	aG = aF
	aH = T
	goto q
E:
	T = A + aE*q
	goto F
G:
	aF = 3
	goto H
s:
	V = C + aM*r
	goto t
u:
	aN = 3
	goto v
e:
	f = 0
	i = aR
	W = aQ
	j = -1
I:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	if W&255 != 58 {
		goto J
	}
	if j < 0 {
		goto K
	}
J:
	aS = base.I32_extend8_s(W)
	aT = aS + -48
	if uint32(aT) < 10 {
		X = aT
		goto L
	}
	aU = aS | 32
	if 5 < uint32(aU+-97) {
		goto f
	}
	X = aU + -87
L:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	aW = aV + -48
	if uint32(aW) < 10 {
		a0 = aW
		goto g
	}
	aX = aV | 32
	if uint32(aX+-97) <= 5 {
		goto M
	}
	D = X
	E = 1
c:
	*(*uint16)(unsafe.Add(a, uint32(g|f&7<<1))) = uint16(D)
	Z = i + E
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aa != 0 {
		goto N
	}
	bc = 1
	if -1 < j {
		k = f
		l = i
		F = bc
		n = j
		goto b
	}
	if f == 7 {
		k = f
		l = i
		F = bc
		n = j
		goto b
	}
	m.StepsLeft = h
	return 0
k:
	aR = l1 + 1
	goto e
O:
	e = 0
	bx = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	ad = bx + -48
	if 9 < uint32(ad) {
		b = e
		goto a
	}
	by = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	if uint32(by+-48) <= 9 {
		goto P
	}
	bC = ad
	bD = 1
Q:
	*(*uint8)(unsafe.Add(a, uint32(l2)+12)) = uint8(bC)
	H = l + bD
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cs != 46 {
		b = e
		goto a
	}
	bE = H + 1
	bF = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	af = bF + -48
	if 9 < uint32(af) {
		b = e
		goto a
	}
	bG = int32(*(*int8)(unsafe.Add(a, uint32(H)+2)))
	if uint32(bG+-48) <= 9 {
		goto R
	}
	bK = 1
	bL = af
S:
	*(*uint8)(unsafe.Add(a, uint32(l2)+13)) = uint8(bL)
	J = bE + bK
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cv != 46 {
		b = e
		goto a
	}
	bM = J + 1
	bN = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	ah = bN + -48
	if 9 < uint32(ah) {
		b = e
		goto a
	}
	bO = int32(*(*int8)(unsafe.Add(a, uint32(J)+2)))
	if uint32(bO+-48) <= 9 {
		goto T
	}
	bS = 1
	bT = ah
U:
	*(*uint8)(unsafe.Add(a, uint32(l2)+14)) = uint8(bT)
	L = bM + bS
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cy != 46 {
		b = e
		goto a
	}
	bU = L + 1
	bV = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	aj = bV + -48
	if 9 < uint32(aj) {
		b = e
		goto a
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(L)+2)))
	if 9 < uint32(bW+-48) {
		b0 = aj
		b1 = 1
		goto V
	}
	if bV == 48 {
		b = e
		goto a
	}
	cz = int32(*(*int8)(unsafe.Add(a, uint32(L)+3)))
	bX = -48
	N = cz + bX
	v = 10
	bY = aj*v + bW + bX
	cA = base.B2i32(uint32(N) < uint32(v))
	if uint32(N) < uint32(v) {
		goto W
	}
	ak = bY
X:
	if 255 < uint32(ak) {
		b = e
		goto a
	}
	if uint32(N) < uint32(v) {
		goto Y
	}
	bZ = 2
Z:
	b0 = ak
	b1 = bZ
V:
	*(*uint8)(unsafe.Add(a, uint32(l2)+15)) = uint8(b0)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bU+b1))))
	b = base.B2i32(cB == 0)
	goto a
h:
	f = f + 1
	i = bv
	W = bu
	j = bw
	goto I
aa:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	bu = cp
	bv = Z + 1
	bw = j
	goto h
b:
	if n < 0 {
		goto d
	}
	bg = 1
	ac = g + n<<(uint(bg)%32)
	bh = (k-n)<<(uint(bg)%32) + 2
	if bh == 0 {
		goto ab
	}
	base.MemoryCopy(m, ac-k<<1+14, ac, bh)
ab:
	if 6 < k {
		goto d
	}
	bi = 7 - k
	bj = 1
	if bj < bi {
		goto ac
	}
	bk = bj
ad:
	bl = bk << 1
	if bl == 0 {
		goto d
	}
	base.MemoryFill(m, ac, int32(0), bl)
d:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	c = 8
	ch = bm<<(uint(c)%32) | int32(uint32(bm)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(ch)
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	ci = bn<<(uint(c)%32) | int32(uint32(bn)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(ci)
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	cj = bo<<(uint(c)%32) | int32(uint32(bo)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(cj)
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	ck = bp<<(uint(c)%32) | int32(uint32(bp)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+6)) = uint16(ck)
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	cl = bq<<(uint(c)%32) | int32(uint32(bq)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(cl)
	br = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	cm = br<<(uint(c)%32) | int32(uint32(br)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+10)) = uint16(cm)
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	cn = bs<<(uint(c)%32) | int32(uint32(bs)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+12)) = uint16(cn)
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	co = bt<<(uint(c)%32) | int32(uint32(bt)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+14)) = uint16(co)
	if F == 0 {
		goto O
	}
	m.StepsLeft = h
	return 1
g:
	a1 = a0 + X<<4
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	a3 = a2 + -48
	if uint32(a3) < 10 {
		a5 = a3
		goto ae
	}
	a4 = a2 | 32
	if 5 < uint32(a4+-97) {
		goto af
	}
	a5 = a4 + -87
ae:
	a6 = a5 + a1<<4
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	a8 = a7 + -48
	if uint32(a8) < 10 {
		ba = a8
		goto ag
	}
	a9 = a7 | 32
	if 5 < uint32(a9+-97) {
		goto ah
	}
	ba = a9 + -87
ag:
	bb = 4
	D = ba + a6<<(uint(bb)%32)
	E = bb
	goto c
M:
	a0 = aX + -87
	goto g
f:
	m.StepsLeft = h
	return 0
K:
	Y = 1
	cg = 0
	*(*uint16)(unsafe.Add(a, uint32(g|f&7<<(uint(Y)%32)))) = uint16(cg)
	aY = i + Y
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if aZ == 0 {
		k = f
		l = aY
		F = Y
		n = f
		goto b
	}
	if f != 7 {
		bu = aZ
		bv = aY
		bw = f
		goto h
	}
	goto f
ah:
	D = a6
	E = 3
	goto c
af:
	D = a1
	E = 2
	goto c
N:
	ab = 0
	if f == 7 {
		b = ab
		goto a
	}
	if aa == 58 {
		goto aa
	}
	if aa != 46 {
		b = ab
		goto a
	}
	if 5 < uint32(f) {
		goto ai
	}
	if j < 0 {
		b = ab
		goto a
	}
ai:
	bd = 0
	be = 1
	bf = f + be
	*(*uint16)(unsafe.Add(a, uint32(g|bf&7<<(uint(be)%32)))) = uint16(bd)
	k = bf
	l = i
	F = bd
	n = j
	goto b
ac:
	bk = bi
	goto ad
P:
	if bx == 48 {
		b = e
		goto a
	}
	cq = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	bz = -48
	G = cq + bz
	s = 10
	bA = ad*s + by + bz
	cr = base.B2i32(uint32(G) < uint32(s))
	if uint32(G) < uint32(s) {
		goto aj
	}
	ae = bA
ak:
	if 255 < uint32(ae) {
		b = e
		goto a
	}
	if uint32(G) < uint32(s) {
		goto al
	}
	bB = 2
am:
	bC = ae
	bD = bB
	goto Q
aj:
	ae = G + bA*s
	goto ak
al:
	bB = 3
	goto am
R:
	if bF == 48 {
		b = e
		goto a
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(H)+3)))
	bH = -48
	I = ct + bH
	t = 10
	bI = af*t + bG + bH
	cu = base.B2i32(uint32(I) < uint32(t))
	if uint32(I) < uint32(t) {
		goto an
	}
	ag = bI
ao:
	if 255 < uint32(ag) {
		b = e
		goto a
	}
	if uint32(I) < uint32(t) {
		goto ap
	}
	bJ = 2
aq:
	bK = bJ
	bL = ag
	goto S
an:
	ag = I + bI*t
	goto ao
ap:
	bJ = 3
	goto aq
T:
	if bN == 48 {
		b = e
		goto a
	}
	cw = int32(*(*int8)(unsafe.Add(a, uint32(J)+3)))
	bP = -48
	K = cw + bP
	u = 10
	bQ = ah*u + bO + bP
	cx = base.B2i32(uint32(K) < uint32(u))
	if uint32(K) < uint32(u) {
		goto ar
	}
	ai = bQ
as:
	if 255 < uint32(ai) {
		b = e
		goto a
	}
	if uint32(K) < uint32(u) {
		goto at
	}
	bR = 2
au:
	bS = bR
	bT = ai
	goto U
ar:
	ai = K + bQ*u
	goto as
at:
	bR = 3
	goto au
W:
	ak = N + bY*v
	goto X
Y:
	bZ = 3
	goto Z
}
