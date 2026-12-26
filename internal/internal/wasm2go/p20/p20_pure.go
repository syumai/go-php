package p20

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p19"
	"unsafe"
)

func Fn251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, d, aT, S, aU, aV, T, h, U, V, aW, W, X, Y, o, p int32
	var q, aX, aY, Z, aa, ab, r, aZ, a0, g, s, ac, a1, ad, ae, af int32
	var t, u, v, a2, a3, ag, ah, ai, w, a4, a5, i, aj, ak, a6, al int32
	var am, an, x, y, z, a7, a8, ao, ap, aq, A, a9, j, B, ba, bb int32
	var C, bc, bd, be, D, E, F, bf, G, bg, H, bh, ar, I, bi, as int32
	var bj, f, bk, at, bl, au, av, bm, bn, k, aw, bo, bp, J, K, bq int32
	var ax, L, ay, l, n, br, az, bs, bt, aA, N, aB, O, P, aC, aD int32
	var bu, c, aE, aF, bv, bw, bx, aG, aH, aI, aJ, aK, aL, aM, by, bz int32
	var aN, aO, bA, Q, bB, bC, bD, bE, bF, bG, bH, bI, aP, R, aQ, bJ int32
	var bK, bL, bM, bN, aR, e int32
	_ = bo
	aS = m.G0
	d = aS - 64
	m.G0 = d
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aT&32 == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aU) <= uint32(int32(uint32(S+-1)>>2)) {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(aV+S)))
	if T != 0 {
		f = T
		goto d
	}
e:
	m.StepsLeft = b - 1
	as = Fn4831(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if as == 0 {
		goto c
	}
	f = as
d:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if bk&1 == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if at == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, uint32(bl+at)))
	if au == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if av != 0 {
		k = av
		goto h
	}
s:
	m.StepsLeft = b - 1
	bm = Fn3464(m, f)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	k = bm
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aw != 0 {
		J = aw
		goto t
	}
	m.StepsLeft = b - 1
	bo = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = bp
t:
	K = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(K+(bq|J)<<2)))
	if ax == -1 {
		goto i
	}
	L = K + ax
	ay = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ay == l1 {
		O = L
		goto j
	}
	l = L
	n = ay
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if br != J {
		goto f
	}
	if n == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if az != bs {
		goto f
	}
	m.StepsLeft = b - 1
	bt = Fn7207(m, n+16, l1+16, az)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		O = l
		goto j
	}
f:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aA == -1 {
		goto i
	}
	N = K + aA
	aB = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aB != l1 {
		l = N
		n = aB
		goto u
	}
	O = N
j:
	P = O
v:
	if P != 0 {
		goto w
	}
	if l3&256 != 0 {
		goto c
	}
	aC = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + aC
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + aC
	aD = 0
	m.StepsLeft = b - 1
	Fn5351(m, aD, 8427248, d)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	e = aD
b:
	m.G0 = d + 64
	m.StepsLeft = b
	return e
c:
	e = 0
	goto b
r:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+256))
	aW = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if h != aW {
		g = h
		s = U
		goto x
	}
	W = 16
	X = l0 + W
	Y = V + W
	if X != Y {
		goto y
	}
	r = 0
k:
	if r == 0 {
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = a0
	s = aZ
x:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+260))
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if g != a1 {
		i = g
		aj = s
		goto A
	}
	ad = 16
	ae = l0 + ad
	af = ac + ad
	if ae != af {
		goto B
	}
	w = 0
l:
	if w == 0 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = a5
	aj = a4
A:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+80))
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if i != a6 {
		goto e
	}
	al = 16
	am = l0 + al
	an = ak + al
	if am != an {
		goto D
	}
	A = 0
m:
	if A != 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[3]))
	j = a9
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if ba != 8 {
		goto F
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = bb
o:
	E = D
G:
	if E != 0 {
		f = E
		goto d
	}
	F = 0
	m.StepsLeft = b - 1
	Fn5351(m, F, 8477381, F)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	e = F
	goto b
C:
	if l2 != 0 {
		goto H
	}
	H = 0
	m.StepsLeft = b - 1
	Fn5351(m, H, 8477029, H)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	e = H
	goto b
z:
	if l2 != 0 {
		f = l2
		goto d
	}
	G = 0
	m.StepsLeft = b - 1
	Fn5351(m, G, 8477229, G)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	e = G
	goto b
y:
	o = X
	p = Y
	q = h
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto J
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	Z = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[4]))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[4]))))
	if aa == ab {
		o = o + Z
		p = p + Z
		q = q + -1
		goto I
	}
	r = aa - ab
	goto k
J:
	r = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto k
B:
	t = ae
	u = af
	v = g
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto L
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ag = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[4]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[4]))))
	if ah == ai {
		t = t + ag
		u = u + ag
		v = v + -1
		goto K
	}
	w = ah - ai
	goto l
L:
	w = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto l
D:
	x = am
	y = an
	z = i
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto N
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ao = 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[4]))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[4]))))
	if ap == aq {
		x = x + ao
		y = y + ao
		z = z + -1
		goto M
	}
	A = ap - aq
	goto m
N:
	A = base.B2i32(uint32(i) < uint32(i)) - base.B2i32(uint32(i) < uint32(i))
	goto m
n:
	E = 0
	goto G
F:
	if B != 0 {
		D = B
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if C == 0 {
		goto O
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bc != 1 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bd != 0 {
		D = 0
		goto o
	}
O:
	be = *(*int32)(unsafe.Add(a, uint32(j)+32))
	j = be
	goto E
a:
	m.StepsLeft = b
	return 0
H:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar != 0 {
		f = ar
		goto d
	}
	I = 0
	m.StepsLeft = b - 1
	Fn5351(m, I, 8403591, I)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	e = I
	goto b
g:
	k = f + 128
	goto h
w:
	c = *(*int32)(unsafe.Add(a, uint32(P)))
	aE = 1
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aF&aE != 0 {
		aG = aE
		goto p
	}
	if aF&4 == 0 {
		goto P
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = base.B2i32(bv == l2)
Q:
	if aH != 0 {
		goto R
	}
	if l3&256 != 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aI&4 != 0 {
		goto S
	}
	aJ = 8502116
T:
	if aI&1 != 0 {
		goto U
	}
	aK = aJ
V:
	aL = 16
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = l1 + aL
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l0 + aL
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aK
	aM = 0
	m.StepsLeft = b - 1
	Fn5351(m, aM, 8427122, d+48)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	e = aM
	goto b
i:
	P = 0
	goto v
R:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bz&2 == 0 {
		goto W
	}
	if l3&256 != 0 {
		goto c
	}
	aN = 16
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l1 + aN
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0 + aN
	aO = 0
	m.StepsLeft = b - 1
	Fn5351(m, aO, 8391413, d+32)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	e = aO
	goto b
p:
	aH = aG
	goto Q
P:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bx = Fn3151(m, bw, l2)
	a = m.M
	b = m.StepsLeft
	aG = bx
	goto p
S:
	aJ = 8480924
	goto T
U:
	aK = 8514846
	goto V
W:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q&2048 == 0 {
		goto q
	}
	if Q&16|l3&256 != 0 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if bC != 2 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q | 16
X:
	m.StepsLeft = b - 1
	Fn3604(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if bF != 2 {
		goto Y
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bG & -17
Y:
	bH = *(*int32)(unsafe.Add(a, _consts[5]))
	if bH != 0 {
		goto c
	}
q:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bI != 11 {
		e = c
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aP&128 == 0 {
		goto Z
	}
	R = 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1 + R
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + R
	aQ = 0
	m.StepsLeft = b - 1
	Fn5351(m, aQ, 8427200, d+R)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	e = aQ
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aP | 128
	bK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bL = Fn3466(m, c, l1, bK)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bN & -129
	if bL != 0 {
		goto aa
	}
	aR = c
ab:
	e = aR
	goto b
aa:
	aR = 0
	goto ab
}
func Fn374(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bQ, C, bR, aM, aN, L, N, aO, bS, bT, aP, bU, bV, bW, x, aQ int32
	var O, aR, aS, P, r, bX, c, D, h, Q, R, i, d, y, aT, n int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, t, b6, aU, S, b7, aV, T, b8 int32
	var aW, U, b9, aX, V, ca, aY, W, cb, aZ, a0, cc, X, a1, cd, a2 int32
	var a3, E, ce, Y, cf, cg, Z, ch, a4, aa, ab, a5, j, e, z, a6 int32
	var o, ci, cj, ck, cl, cm, cn, co, cp, u, cq, a7, ac, cr, a8, ad int32
	var cs, a9, ae, ct, ba, af, cu, bb, ag, cv, bc, bd, cw, ah, be, cx int32
	var bf, bg, F, cy, ai, cz, cA, aj, cB, bh, bi, cC, s, bj, cD, cE int32
	var ak, al, cF, bk, am, bl, G, H, cG, bm, cH, cI, bn, an, bo, ao int32
	var ap, cJ, bp, aq, ar, bq, k, f, A, br, p, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, v, cS, bs, as, cT, bt, at, cU, bu, au, cV, bv, av int32
	var cW, bw, aw, cX, bx, by, cY, ax, bz, cZ, bA, bB, I, c0, ay, c1 int32
	var c2, az, c3, bC, aA, aB, bD, l, g, B, bE, q, c4, c5, c6, c7 int32
	var c8, c9, da, db, w, dc, bF, aC, dd, bG, aD, de, bH, aE, df, bI int32
	var aF, dg, bJ, aG, dh, bK, bL, di, aH, bM, dj, bN, bO, J, dk, aI int32
	var dl, dm, aJ, dn, aK, K, bP, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz int32
	var aL int64
	_ = cD
	bQ = m.G0
	C = bQ - 16
	m.G0 = C
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if aM != 0 {
		goto N
	}
	aP = 0
O:
	if aP != 0 {
		goto P
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bU != 1 {
		goto Q
	}
	m.StepsLeft = b - 1
	bV = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	c = bV
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+240)) = c
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(c))) = aL
	D = 0
	h = l1 + 40
	Q = 8498139
	R = 6
	i = 5381
	d = D
	y = D
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = R + y
	if uint32(aT) < 8 {
		goto S
	}
	n = 33
	bY = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))))
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))))
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))))
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))))
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))))
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))))
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))))
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))))
	i = (((((((i*n+bY)*n+bZ)*n+b0)*n+b1)*n+b2)*n+b3)*n+b4)*n + b5
	d = d + 8
	y = y + -8
	goto R
P:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(C))) = dy + 16
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8486084, C)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aN = aM + 1
	L = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = aN + -1
	aO = 0
	if N == aO {
		goto U
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+L)))
	if bT != bR {
		aN = N
		L = L + 4
		goto T
	}
U:
	aP = base.B2i32(N != aO)
	goto O
Q:
	x = *(*int32)(unsafe.Add(a, _consts[15]))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aQ-O) < 24 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 24
	c = O
	goto i
b:
	m.StepsLeft = b
	return 0
V:
	aR = aQ - x
	aS = 40
	if uint32(aS) < uint32(aR) {
		goto W
	}
	P = aS
X:
	m.StepsLeft = b - 1
	r = Fn5415(m, P)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = x
	*(*int32)(unsafe.Add(a, _consts[15])) = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = r + P
	*(*int32)(unsafe.Add(a, uint32(r))) = r + 40
	c = r + 16
	goto i
W:
	P = aR
	goto X
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a4
	aa = 8499134
	ab = 5
	a5 = 0
	j = 5381
	e = a5
	z = a5
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = ab + z
	if uint32(a6) < 8 {
		goto Z
	}
	o = 33
	ci = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))))
	cj = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))))
	ck = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))))
	cl = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))))
	cm = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))))
	cn = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))))
	co = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))))
	cp = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))))
	j = (((((((j*o+ci)*o+cj)*o+ck)*o+cl)*o+cm)*o+cn)*o+co)*o + cp
	e = e + 8
	z = z + -8
	goto Y
aa:
	if Z == 0 {
		a4 = D
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	a4 = ch
	goto j
S:
	t = Q - y
	switch aT {
	default:
		X = i
	case 1:
		goto ab
	case 2:
		aY = i
		W = t
		goto k
	case 3:
		goto ac
	case 4:
		aW = i
		U = t
		goto l
	case 5:
		goto ad
	case 6:
		aU = i
		S = t
		goto m
	case 7:
		goto ae
	}
af:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a2 = a1 + (cd|X)<<2
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 != -1 {
		goto ah
	}
	Z = 0
ai:
	goto aa
n:
	cc = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	X = aZ*33 + cc
	goto af
k:
	cb = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	aZ = aY*33 + cb
	a0 = W + 1
	goto n
o:
	ca = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aY = aX*33 + ca
	W = V + 1
	goto k
l:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	aX = aW*33 + b9
	V = U + 1
	goto o
p:
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	aW = aV*33 + b8
	U = T + 1
	goto l
m:
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	aV = aU*33 + b7
	T = S + 1
	goto p
ae:
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))))
	aU = i*33 + b6
	S = Q - y + 1
	goto m
ab:
	aZ = i
	a0 = t
	goto n
ac:
	aX = i
	V = t
	goto o
ad:
	aV = i
	T = t
	goto p
ah:
	E = a1 + a3
	ce = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if ce != X|-2147483648 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if Y == 0 {
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if cf != R {
		goto c
	}
	m.StepsLeft = b - 1
	cg = Fn7207(m, Y+16, Q, R)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		Z = E
		goto ai
	}
c:
	a2 = E + 12
	goto ag
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bh
	bi = 0
	cC = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, uint32(cC)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bj != 0 {
		ak = bj
		goto aj
	}
	m.StepsLeft = b - 1
	cD = Fn5285(m, s)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ak = cE
aj:
	al = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(al+(cF|ak)<<2)))
	if bk == -1 {
		goto r
	}
	am = al + bk
	bl = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if bl == s {
		ao = am
		goto s
	}
	G = am
	H = bl
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if cG != ak {
		goto d
	}
	if H == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bm != cH {
		goto d
	}
	m.StepsLeft = b - 1
	cI = Fn7207(m, H+16, s+16, bm)
	a = m.M
	b = m.StepsLeft
	if cI == 0 {
		ao = G
		goto s
	}
d:
	bn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if bn == -1 {
		goto r
	}
	an = al + bn
	bo = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if bo != s {
		G = an
		H = bo
		goto ak
	}
	ao = an
s:
	ap = ao
al:
	if ap == 0 {
		bp = bi
		goto am
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	bp = cJ
am:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bp
	aq = 8403488
	ar = 7
	bq = 0
	k = 5381
	f = bq
	A = bq
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = ar + A
	if uint32(br) < 8 {
		goto ao
	}
	p = 33
	cK = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))))
	cL = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))))
	cM = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))))
	cN = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))))
	cO = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))))
	cP = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))))
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))))
	cR = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))))
	k = (((((((k*p+cK)*p+cL)*p+cM)*p+cN)*p+cO)*p+cP)*p+cQ)*p + cR
	f = f + 8
	A = A + -8
	goto an
ap:
	if aj == 0 {
		bh = D
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	bh = cB
	goto q
Z:
	u = aa - z
	switch a6 {
	default:
		ah = j
	case 1:
		goto aq
	case 2:
		bb = j
		ag = u
		goto t
	case 3:
		goto ar
	case 4:
		a9 = j
		ae = u
		goto u
	case 5:
		goto as
	case 6:
		a7 = j
		ac = u
		goto v
	case 7:
		goto at
	}
au:
	be = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bf = be + (cx|ah)<<2
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg != -1 {
		goto aw
	}
	aj = 0
ax:
	goto ap
w:
	cw = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	ah = bc*33 + cw
	goto au
t:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	bc = bb*33 + cv
	bd = ag + 1
	goto w
x:
	cu = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	bb = ba*33 + cu
	ag = af + 1
	goto t
u:
	ct = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	ba = a9*33 + ct
	af = ae + 1
	goto x
y:
	cs = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	a9 = a8*33 + cs
	ae = ad + 1
	goto u
v:
	cr = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	a8 = a7*33 + cr
	ad = ac + 1
	goto y
at:
	cq = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))))
	a7 = j*33 + cq
	ac = aa - z + 1
	goto v
aq:
	bc = j
	bd = u
	goto w
ar:
	ba = j
	af = u
	goto x
as:
	a8 = j
	ad = u
	goto y
aw:
	F = be + bg
	cy = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if cy != ah|-2147483648 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ai == 0 {
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if cz != ab {
		goto e
	}
	m.StepsLeft = b - 1
	cA = Fn7207(m, ai+16, aa, ab)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		aj = F
		goto ax
	}
e:
	bf = F + 12
	goto av
r:
	ap = 0
	goto al
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bC
	aA = 8398185
	aB = 4
	bD = 0
	l = 5381
	g = bD
	B = bD
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = aB + B
	if uint32(bE) < 8 {
		goto az
	}
	q = 33
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))))
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))))
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))))
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[35]))))
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[36]))))
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[37]))))
	da = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[38]))))
	db = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[39]))))
	l = (((((((l*q+c4)*q+c5)*q+c6)*q+c7)*q+c8)*q+c9)*q+da)*q + db
	g = g + 8
	B = B + -8
	goto ay
aA:
	if az == 0 {
		bC = bi
		goto z
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(az)))
	bC = c3
	goto z
ao:
	v = aq - A
	switch br {
	default:
		ax = k
	case 1:
		goto aB
	case 2:
		bw = k
		aw = v
		goto A
	case 3:
		goto aC
	case 4:
		bu = k
		au = v
		goto B
	case 5:
		goto aD
	case 6:
		bs = k
		as = v
		goto C
	case 7:
		goto aE
	}
aF:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bA = bz + (cZ|ax)<<2
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB != -1 {
		goto aH
	}
	az = 0
aI:
	goto aA
D:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	ax = bx*33 + cY
	goto aF
A:
	cX = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	bx = bw*33 + cX
	by = aw + 1
	goto D
E:
	cW = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	bw = bv*33 + cW
	aw = av + 1
	goto A
B:
	cV = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	bv = bu*33 + cV
	av = au + 1
	goto E
F:
	cU = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	bu = bt*33 + cU
	au = at + 1
	goto B
C:
	cT = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bt = bs*33 + cT
	at = as + 1
	goto F
aE:
	cS = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))))
	bs = k*33 + cS
	as = aq - A + 1
	goto C
aB:
	bx = k
	by = v
	goto D
aC:
	bv = k
	av = v
	goto E
aD:
	bt = k
	at = v
	goto F
aH:
	I = bz + bB
	c0 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if c0 != ax|-2147483648 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if ay == 0 {
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if c1 != ar {
		goto f
	}
	m.StepsLeft = b - 1
	c2 = Fn7207(m, ay+16, aq, ar)
	a = m.M
	b = m.StepsLeft
	if c2 == 0 {
		az = I
		goto aI
	}
f:
	bA = I + 12
	goto aG
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	K = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	if K == 59 {
		goto a
	}
	if K == 0 {
		goto a
	}
	if K == 60 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bP == 0 {
		goto g
	}
	do = *(*int32)(unsafe.Add(a, uint32(bP)+252))
	if do != K {
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	if dq == l1 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	if ds == l1 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	if du == l1 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	if dw == l1 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if dx != l1 {
		goto g
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+252)) = 60
g:
	m.G0 = C + 16
	m.StepsLeft = b
	return 0
aJ:
	dn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = dn
	goto G
aK:
	if aJ != 0 {
		goto aJ
	}
	aK = 0
	goto G
az:
	w = aA - B
	switch bE {
	default:
		aH = l
	case 1:
		goto aL
	case 2:
		bJ = l
		aG = w
		goto H
	case 3:
		goto aM
	case 4:
		bH = l
		aE = w
		goto I
	case 5:
		goto aN
	case 6:
		bF = l
		aC = w
		goto J
	case 7:
		goto aO
	}
aP:
	bM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bN = bM + (dj|aH)<<2
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if bO != -1 {
		goto aR
	}
	aJ = 0
aS:
	goto aK
K:
	di = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	aH = bK*33 + di
	goto aP
H:
	dh = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	bK = bJ*33 + dh
	bL = aG + 1
	goto K
L:
	dg = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	bJ = bI*33 + dg
	aG = aF + 1
	goto H
I:
	df = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	bI = bH*33 + df
	aF = aE + 1
	goto L
M:
	de = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	bH = bG*33 + de
	aE = aD + 1
	goto I
J:
	dd = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	bG = bF*33 + dd
	aD = aC + 1
	goto M
aO:
	dc = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))))
	bF = l*33 + dc
	aC = aA - B + 1
	goto J
aL:
	bK = l
	bL = w
	goto K
aM:
	bI = l
	aF = w
	goto L
aN:
	bG = l
	aD = w
	goto M
aR:
	J = bM + bO
	dk = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if dk != aH|-2147483648 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aI == 0 {
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if dl != aB {
		goto h
	}
	m.StepsLeft = b - 1
	dm = Fn7207(m, aI+16, aA, aB)
	a = m.M
	b = m.StepsLeft
	if dm == 0 {
		aJ = J
		goto aS
	}
h:
	bN = J + 12
	goto aQ
}
func Fn746(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, T, c, k, z, U, A, p, V, W, B, X, Y, q, Z, aa int32
	var C, ab, ac, r, ad, D, E, ae, af, F, ag, l, G, d, ah, ai int32
	var aj, s, ak, al, am, t, an, e, ao, ap, H, aq, I, u, ar, as int32
	var J, at, au, K, f, n, av, aw, ax, ay, az, L, N, g, O, h int32
	var P, aA, o, i, aB, Q, aC, aD, aE, aF, R, S, v, w, x, y int32
	var aG int32
	_ = az
	j = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 11
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(k) < 4 {
		goto n
	}
	z = 0
	m.StepsLeft = a - 1
	Fn3420(m, z, 3)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = 0
	v = 1
	w = A
	x = z
	y = A
j:
	m.StepsLeft = a - 1
	Fn3421(m, v, x, 0, w, y)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
n:
	if k == 0 {
		l = j
		goto d
	}
	p = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if V != 4 {
		goto o
	}
	W = *(*int32)(unsafe.Add(b, uint32(p)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = W
p:
	if k == 1 {
		l = j
		goto d
	}
	q = l0 + 64
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if Z != 4 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(b, uint32(q)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = aa
r:
	if k != 3 {
		l = j
		goto d
	}
	r = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if ad != 6 {
		goto s
	}
	F = r
t:
	ag = *(*int32)(unsafe.Add(b, uint32(F)))
	l = ag + 16
d:
	G = 0
	m.StepsLeft = a - 1
	d = Fn732(m, l, G)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(b, uint32(c)+4))
	s = aj & 48
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = base.B2i32(ai != 0) & base.B2i32(s != 16) & base.B2i32(uint32(d) < 9)
	m.StepsLeft = a - 1
	ak = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = ak
	am = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if am == 0 {
		goto u
	}
	if s == 48 {
		goto v
	}
	t = 9098752
w:
	if uint32(d) < 2 {
		goto x
	}
	an = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[40])))
	e = 0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 256 {
		goto c
	}
	if e == 34 {
		goto z
	}
	if e != 39 {
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if ao&1 != 0 {
		goto e
	}
f:
	e = e + 1
	goto y
a:
	m.StepsLeft = a
	return
k:
	v = 9
	w = 0
	x = R
	y = S
	goto j
A:
	v = 9
	w = 4
	x = E
	y = r
	goto j
o:
	B = 1
	m.StepsLeft = a - 1
	X = Fn3446(m, p, c+8, B)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		R = B
		S = p
		goto k
	}
	goto p
q:
	C = 2
	m.StepsLeft = a - 1
	ab = Fn3446(m, q, c+4, C)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		R = C
		S = q
		goto k
	}
	goto r
s:
	D = c + 12
	E = 3
	m.StepsLeft = a - 1
	ae = Fn3453(m, r, D, E)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto A
	}
	F = D
	goto t
x:
	az = base.B2i32(d == 1)
	if d == 1 {
		goto B
	}
	L = 64
C:
	if d == 1 {
		goto D
	}
	N = 30
E:
	g = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == N {
		goto c
	}
	O = *(*int32)(unsafe.Add(b, uint32(t+g<<2)))
	if O == 9007280 {
		goto l
	}
	h = 0
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == L {
		goto l
	}
	P = O + h<<2
	aA = *(*int32)(unsafe.Add(b, uint32(P)))
	if aA == 9007536 {
		goto m
	}
	o = 4
	i = h<<6 | g<<12
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 772 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(b, uint32(P)))
	Q = aB + o
	aC = *(*int32)(unsafe.Add(b, uint32(Q)))
	if aC == 0 {
		goto g
	}
	if i == 34 {
		goto I
	}
	if i != 39 {
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if aD&1 != 0 {
		goto b
	}
g:
	o = o + 12
	i = i + 1
	goto H
u:
	if s != 0 {
		goto J
	}
	K = 9160832
K:
	f = G
	n = K
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 64 {
		goto c
	}
	av = *(*int32)(unsafe.Add(b, uint32(n+4)))
	if av == 0 {
		goto h
	}
	if f == 34 {
		goto M
	}
	if f != 39 {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if aw&1 != 0 {
		goto i
	}
h:
	f = f + 1
	n = n + 12
	goto L
v:
	t = 9098624
	goto w
e:
	H = 4
	aq = *(*int32)(unsafe.Add(b, uint32(an+int32(uint32(e)>>(uint(H)%32))&268435452)))
	I = 63
	u = int32(*(*uint16)(unsafe.Add(b, uint32(aq+e&I<<1))))
	ar = *(*int32)(unsafe.Add(b, uint32(t+int32(uint32(u)>>10)&60)))
	as = *(*int32)(unsafe.Add(b, uint32(ar+int32(uint32(u)>>(uint(H)%32))&252)))
	J = as + u&I*12
	at = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if at == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn747(m, J, e, d, l1)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
z:
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if ap&2 == 0 {
		goto f
	}
	goto e
J:
	K = 9095584
	goto K
i:
	m.StepsLeft = a - 1
	Fn747(m, n, f, 1, l1)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto h
M:
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if ax&2 == 0 {
		goto h
	}
	goto i
B:
	L = 4
	goto C
D:
	N = 1
	goto E
l:
	g = g + 1
	goto F
m:
	h = h + 1
	goto G
b:
	m.StepsLeft = a - 1
	Fn747(m, Q+-4, i, d, l1)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto g
I:
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if aE&2 == 0 {
		goto g
	}
	goto b
	goto b
}
func Fn1058(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, aM, c, aN, aO, Q, R, S, aP, l, e, T, U, V, aQ, f int32
	var n, aR, W, X, x, y, Y, Z, aS, aT, aa, o, ab, p, ac, aU int32
	var aV, ad, ae, z, aW, aX, aY, af, aZ, A, B, C, D, E, a0, a1 int32
	var q, r, i, a2, a3, a4, a5, ag, a6, d, a7, s, a8, t, a9, ah int32
	var u, ba, F, g, ai, aj, ak, al, G, am, an, ao, H, ap, aq, bb int32
	var j, h, k, bc, ar, as, bd, at, au, v, I, be, w, bf, bg, bh int32
	var bi, av, J, bj, aw, ax, ay, az, K, L, bk, bl, aA, N, bm, bn int32
	var O, bo, aB, aC, P, bp, aD, aE, aF, bq, br, bs, bt, bu, bv, aG int32
	var aH, bw, bx, by, bz, bA, bB, bC, aI, aJ, bD, bE, aK, bF, bG, bH int32
	_, _, _, _ = bq, bw, bA, bF
	aL = 0
	aM = m.G0
	c = aM - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aL
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if aN != 1 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, _consts[42]))
	if 0 < aO {
		goto s
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	R = -3
	if uint32(R) < uint32(Q+R) {
		goto t
	}
	S = 1
	m.StepsLeft = b - 1
	Fn3420(m, S, 2)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	l = 0
	A = l
	B = S
	C = l
	D = l
	E = l
i:
	m.StepsLeft = b - 1
	Fn3421(m, B, E, A, C, D)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	a2 = Fn5140(m, l0+48)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	i = 0
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = r
	i = q
	goto j
l:
	q = V
	r = 0
	goto e
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	q = T
	r = a1
	goto e
t:
	if Q == 1 {
		goto k
	}
	e = l0 + 64
	T = 0
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if U != 8 {
		ad = U
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = 0
	f = *(*int32)(unsafe.Add(a, _consts[43]))
	if f == aQ {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if n == f {
		goto l
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aR&1 == 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+268))
	if W != 0 {
		goto x
	}
	ac = 0
y:
	if ac == 0 {
		goto z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	q = aU
	r = 0
	goto e
a:
	m.StepsLeft = b
	return
m:
	ae = ad & 255
	if ae == 6 {
		goto v
	}
	if ae == 1 {
		q = T
		r = 0
		goto e
	}
	z = 2
	m.StepsLeft = b - 1
	aW = Fn3453(m, e, c+108, z)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto k
	}
	aY = 0
	af = *(*int32)(unsafe.Add(a, _consts[43]))
	if af != 0 {
		goto A
	}
	A = aY
	B = 9
	C = 33
	D = e
	E = z
	goto i
z:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	ad = aV
	goto m
f:
	ac = p
	goto y
w:
	aa = n
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = base.B2i32(o == f)
	if o == f {
		p = ab
		goto f
	}
	if o != 0 {
		aa = o
		goto B
	}
	p = ab
	goto f
x:
	X = W + 1
	x = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = X + -1
	Y = 0
	Z = base.B2i32(y != Y)
	if y == Y {
		p = Z
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+284))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+x)))
	if aT != f {
		X = y
		x = x + 4
		goto C
	}
	p = Z
	goto f
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	A = aZ + 16
	B = 6
	C = 0
	D = e
	E = z
	goto i
u:
	if i == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a4 + 1
	m.StepsLeft = b - 1
	Fn3379(m, i)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
D:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if ag != 0 {
		goto n
	}
	a6 = 0
	d = *(*int32)(unsafe.Add(a, _consts[45]))
	if d == a6 {
		goto n
	}
	if d&3 == 0 {
		g = d
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a7 != 0 {
		goto E
	}
	h = d - d
F:
	m.StepsLeft = b - 1
	k = Fn5415(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	as = k + 16
	if h == ar {
		goto G
	}
	base.MemoryCopy(m, as, d, h)
G:
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = 262
	*(*int32)(unsafe.Add(a, _consts[46])) = k
	*(*uint8)(unsafe.Add(a, uint32(as+h))) = uint8(bd)
H:
	at = *(*int32)(unsafe.Add(a, _consts[47]))
	if at != -1 {
		aw = at
		goto o
	}
	au = 11252760
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(au)))
	if v != 0 {
		goto J
	}
	ax = 0
K:
	ay = *(*int32)(unsafe.Add(a, _consts[48]))
	if ay != 0 {
		aA = ay
		goto p
	}
	az = 11252760
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(az)))
	if K != 0 {
		goto M
	}
	N = 0
N:
	if N != 0 {
		O = N
		goto O
	}
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+40))
	O = bn
O:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	bo = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ax
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	if bo&64 != 0 {
		goto P
	}
	aC = 262
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aC
	P = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if P != 0 {
		goto R
	}
	aE = 3
S:
	aF = 0
	m.StepsLeft = b - 1
	bq = Fn4815(m, aF, 11165576, c+16, aE, c+32, aF)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
T:
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if bt != 1 {
		goto U
	}
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[50]))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aG != 0 {
		goto V
	}
	aH = bu
W:
	m.StepsLeft = b - 1
	bw = Fn3385(m, bv, aH, 1)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if by != 1 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	bA = Fn3380(m, bz, 1)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
g:
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if bE != 1 {
		goto X
	}
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	if aK == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	bF = Fn3380(m, aK, 2)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
Y:
	m.StepsLeft = b - 1
	Fn3411(m)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
n:
	if ag == 0 {
		goto T
	}
	goto H
d:
	h = j - d
	goto F
c:
	ai = g + -5
	aj = g + -4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 4
	al = ai + ak
	G = aj + ak
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	an = -2139062144
	if (16843008-am|am)&an == an {
		ai = al
		aj = G
		goto Z
	}
	ao = al
	H = G
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 1
	aq = ao + ap
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bb != 0 {
		ao = aq
		H = H + ap
		goto aa
	}
	j = aq
	goto d
E:
	s = d + 1
	if s&3 == 0 {
		g = s
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a8 == 0 {
		j = s
		goto d
	}
	t = d + 2
	if t&3 == 0 {
		g = t
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a9 == 0 {
		j = t
		goto d
	}
	ah = 3
	u = d + ah
	if u&ah == 0 {
		g = u
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ba == 0 {
		j = u
		goto d
	}
	F = d + 4
	if F&3 != 0 {
		j = F
		goto d
	}
	g = F
	goto c
o:
	ax = aw
	goto K
ab:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		goto ac
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)+64))
	J = bf
q:
	bj = *(*int32)(unsafe.Add(a, uint32(J)+20))
	aw = bj
	goto o
J:
	I = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if I == 0 {
		goto ad
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if be != 1 {
		goto ab
	}
ad:
	au = v + 32
	goto I
ac:
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	if bg == 0 {
		goto h
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(w)+24)))
	if bh != 149 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if bi != 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, _consts[52]))
	if av != 0 {
		J = av
		goto q
	}
h:
	J = w
	goto q
p:
	N = aA
	goto N
ae:
	bl = *(*int32)(unsafe.Add(a, uint32(L)+100))
	aA = bl
	goto p
M:
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if L == 0 {
		goto af
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bk != 1 {
		goto ae
	}
af:
	az = K + 32
	goto L
P:
	aC = 6
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = P
	bp = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if bp&64 != 0 {
		goto ag
	}
	aD = 262
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aD
	aE = aB
	goto S
ag:
	aD = 6
	goto ah
U:
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if bC != 1 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aI != 0 {
		goto ai
	}
	aJ = 8451185
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8507130, c)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto g
V:
	aH = aG + 16
	goto W
ai:
	aJ = aI + 16
	goto aj
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1266(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, e, ao, ap, u, d, F, aq, ar, G, f, as, v, at, H, I int32
	var w, J, r, s, au, K, av, aw, L, x, N, y, c, ax, ay, i int32
	var l, az, O, aA, P, Q, R, S, z, aB, t, j, aC, aD, T, aE int32
	var aF, aG, aH, aI, U, n, aJ, aK, V, aL, aM, A, aN, aO, aP, W int32
	var aQ, g, aR, k, aS, aT, o, X, aU, B, aV, Y, aW, Z, aa, aX int32
	var p, ab, aY, C, aZ, ac, a0, ad, ae, D, q, a1, a2, a3, a4, a5 int32
	var af, E, a6, ag, a7, a8, a9, ah, h, ai, ba, bb, bc, bd, aj, be int32
	var ak, bf, bg, bh, bi, bj, al, bk, bl, am, bm int32
	var bn int64
	_, _ = az, aG
	an = m.G0
	e = an - 16
	m.G0 = e
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = ao
	d = ap
	F = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		am = 1
		goto v
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&4 == 0 {
		goto w
	}
	G = d + 16
	f = F
x:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if as == 0 {
		goto c
	}
	if f == 0 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v+(at|H)<<2)))
	if I == -1 {
		goto g
	}
	w = v + I
	J = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if J == f {
		y = w
		goto h
	}
	r = w
	s = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if au != H {
		goto d
	}
	if s == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if K != av {
		goto d
	}
	m.StepsLeft = b - 1
	aw = Fn7207(m, s+16, f+16, K)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		y = r
		goto h
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if L == -1 {
		goto g
	}
	x = v + L
	N = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if N != f {
		r = x
		s = N
		goto z
	}
	y = x
h:
	c = y
A:
	if c == 0 {
		goto B
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ax != 10 {
		i = d
		goto C
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	i = ay + 8
C:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	az = base.B2i32(l != 10)
	if l != 10 {
		P = l
		Q = c
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	P = aA
	Q = O + 8
D:
	R = 0
	S = 1
	if P&255 != 7 {
		t = S
		j = R
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(Q)))
	if z == 0 {
		t = S
		j = R
		goto i
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if aB&32 != 0 {
		goto E
	}
	t = 0
	j = z
i:
	if d != c {
		goto j
	}
	if l != 10 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if aD&1 == 0 {
		goto k
	}
E:
	T = 0
	m.StepsLeft = b - 1
	Fn5351(m, T, 8502164, T)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
l:
	am = 0
v:
	m.G0 = e + 16
	m.StepsLeft = b
	return am
c:
	u = u + -1
	d = G
	F = f
	goto u
m:
	m.StepsLeft = b - 1
	Fn5095(m, e)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
w:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = d + 24
	f = ar
	goto x
e:
	m.StepsLeft = b - 1
	Fn3615(m)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if af != 8 {
		ah = af
		h = i
		goto F
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if ag&65280 == 0 {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a7 + 1
G:
	m.StepsLeft = b - 1
	Fn5119(m, e)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	ah = a9
	h = e
F:
	if ah&255 != 7 {
		goto H
	}
	if t != 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ai&64 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ai | 32
n:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	bc = Fn1266(m, ba, bb)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if t != 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aj&64 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aj & -97
o:
	if bc == 0 {
		goto l
	}
	goto m
f:
	if D&255 != 7 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(a1) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	a2 = Fn5221(m, q)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if a4&64 != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = a5 + -1
	goto b
I:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aX == 0 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aY != 10 {
		goto q
	}
	if ab != 1 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if ac&65280 == 0 {
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	ad = a0
	ae = C
J:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
p:
	goto c
B:
	m.StepsLeft = b - 1
	k = Fn5228(m, l0, f, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if aT == 0 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aU != 10 {
		goto s
	}
	if X != 1 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if Y&65280 == 0 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	Z = aW
	aa = B
K:
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
r:
	goto c
y:
	m.StepsLeft = b - 1
	g = Fn5240(m, l0, d)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if g != 0 {
		goto I
	}
	goto e
g:
	c = 0
	goto A
t:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if U != 10 {
		D = U
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(n)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	V = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn5410(m, n)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	D = aM
	goto f
k:
	m.StepsLeft = b - 1
	Fn5119(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto t
j:
	if l != 1 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5119(m, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn3491(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH == 0 {
		goto t
	}
a:
	m.StepsLeft = b
	return 0
L:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A&255 != 7 {
		goto M
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aO = Fn5221(m, aN)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	goto b
M:
	if A&65280 == 0 {
		D = A
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aQ + 1
	goto b
s:
	Z = X
	aa = o
	goto K
q:
	ad = ab
	ae = p
	goto J
H:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if be == 0 {
		goto N
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bf + 1
N:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bh = Fn5240(m, bg, h)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto m
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if bj == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bk + -1
	goto e
}
func Fn1416(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var I, ap, c, J, K, L, aq, N, x, ar, as, O, at, au, y, av int32
	var P, Q, aw, ax, R, S, T, U, V, W, ay, az, q, d, X, Y int32
	var z, e, Z, aa, ab, r, ac, aA, aB, A, s, aC, aD, t, k, aE int32
	var aF, ad, aG, B, l, ae, u, C, af, ag, D, ah, ai, h, f, v int32
	var aj, E, ak, w, F, G, aH, H, al, g, n, i, j, aI, aJ, aK int32
	var o, aL, am, an, aM, p, aN, ao int32
	I = 0
	ap = m.G0
	c = ap - 272
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = I
	J = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	K = -3
	if uint32(K) < uint32(J+K) {
		goto k
	}
	L = 1
	m.StepsLeft = a - 1
	Fn3420(m, L, 2)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	N = 0
	T = L
	U = I
	V = N
	W = N
l:
	m.StepsLeft = a - 1
	Fn3421(m, T, U, 0, V, W)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
m:
	m.G0 = c + 272
	m.StepsLeft = a
	return
e:
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if q == 0 {
		goto n
	}
	X = 16
	Y = q + X
	z = d + X
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	Z = z + e
	aa = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if aa != 1 {
		goto o
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	r = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != r {
		goto q
	}
	w = Z
r:
	F = e + d + 17
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = F + -1
	if G == w {
		H = w
		al = e
		goto f
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(F+-2))))
	if aH == ab&255 {
		F = G
		goto s
	}
	g = w
	n = e
	i = G
b:
	j = i - g
	if n != j {
		goto t
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if aI&64 != 0 {
		p = d
		goto c
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = aJ + 1
	p = d
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	aN = *(*int32)(unsafe.Add(b, uint32(p)+4))
	if aN&64 != 0 {
		goto u
	}
	ao = 262
v:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = ao
	goto m
g:
	az = *(*int32)(unsafe.Add(b, uint32(c)+8))
	q = az
	goto e
k:
	x = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ar != 6 {
		goto w
	}
	as = *(*int32)(unsafe.Add(b, uint32(x)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = as
x:
	if J == 1 {
		goto g
	}
	y = l0 + 64
	av = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if av != 6 {
		goto y
	}
	P = *(*int32)(unsafe.Add(b, uint32(y)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = P
	q = P
	goto e
a:
	m.StepsLeft = a
	return
h:
	T = 9
	U = R
	V = 4
	W = S
	goto l
w:
	O = 1
	m.StepsLeft = a - 1
	at = Fn3453(m, x, c+12, O)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		R = O
		S = x
		goto h
	}
	goto x
y:
	Q = 2
	m.StepsLeft = a - 1
	aw = Fn3453(m, y, c+8, Q)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto g
	}
	R = Q
	S = y
	goto h
f:
	g = H
	n = al
	i = H
	goto b
n:
	B = d + 16
	l = *(*int32)(unsafe.Add(b, uint32(d)+12))
	ae = B + l
	u = 0
	C = B
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l != u {
		goto A
	}
	h = ae
i:
	f = ae
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == h {
		H = h
		al = l
		goto f
	}
	v = f + -1
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	E = aj & 255
	if 32 < uint32(E) {
		g = h
		n = l
		i = f
		goto b
	}
	if aj&59 == 9 {
		f = v
		goto d
	}
	ak = E + -10
	if 22 < uint32(ak) {
		goto B
	}
	if int32(1)<<(uint(ak)%32)&4194307 != 0 {
		f = v
		goto d
	}
B:
	if E == 0 {
		f = v
		goto d
	}
	g = h
	n = l
	i = f
	goto b
o:
	m.StepsLeft = a - 1
	Fn1415(m, Y, aa, c+16)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	A = e
	s = z
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A != 0 {
		goto D
	}
	t = Z
E:
	k = e + d + 15
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k+1 != t {
		goto G
	}
	ad = t
H:
	aG = *(*int32)(unsafe.Add(b, uint32(d)+12))
	g = t
	n = aG
	i = ad
	goto b
q:
	ac = z + r
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if aA != ab&255 {
		w = ac
		goto r
	}
	r = r + 1
	goto p
I:
	A = A + -1
	s = s + 1
	goto C
D:
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(c+16+aC))))
	if aD != 0 {
		goto I
	}
	t = s
	goto E
J:
	ad = k + 1
	goto H
G:
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(aE+(c+16)))))
	if aF != 0 {
		k = k + -1
		goto F
	}
	goto J
A:
	af = B + u
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	D = ag & 255
	if 32 < uint32(D) {
		h = af
		goto i
	}
	if ag&59 == 9 {
		goto j
	}
	ah = D + -10
	if 22 < uint32(ah) {
		goto K
	}
	if int32(1)<<(uint(ah)%32)&4194307 != 0 {
		goto j
	}
K:
	if D != 0 {
		h = C
		goto i
	}
j:
	ai = 1
	u = u + ai
	C = C + ai
	goto z
t:
	if i == g {
		aK = *(*int32)(unsafe.Add(b, _consts[54]))
		p = aK
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn5415(m, j&-8+24)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = j
	am = 0
	*(*int32)(unsafe.Add(b, uint32(o)+8)) = am
	*(*int64)(unsafe.Add(b, uint32(o))) = 94489280513
	an = o + 16
	if j == am {
		goto L
	}
	base.MemoryCopy(m, an, g, j)
L:
	aM = 0
	*(*uint8)(unsafe.Add(b, uint32(an+j))) = uint8(aM)
	p = o
	goto c
u:
	ao = 6
	goto v
}
func Fn1425(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, A, ai, aj, ak, al, k, B, R, am, an, l, ao, ap, q, aq int32
	var S, r, ar, as, T, s, at, au, av, aw, c, f, e, C, g, ax int32
	var D, ay, az, E, F, G, aA, H, aB, aC, aD, t, u, v, U, V int32
	var h, aE, W, X, Y, Z, aa, i, d, j, I, J, n, aF, w, aG int32
	var aH, ab, aI, aJ, K, x, ac, L, ad, ae, aK, y, N, af, ag, aL int32
	var O, aM, ah, o, z, p, aN, aO, P int32
	Q = m.G0
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	switch A {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
i:
	r = A << 3
	if uint32(r) < 32769 {
		goto j
	}
	m.StepsLeft = b - 1
	ar = Fn5415(m, r)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	s = ar
k:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = s
	f = av
	e = 0
	C = aw
	g = at & 512
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto m
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch ax {
	case 0:
		t = c
		u = e
		v = g
		goto c
	default:
	case 4:
		goto n
	case 6:
		goto o
	}
	m.StepsLeft = b - 1
	H = Fn5123(m, f)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	aC = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	aD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	t = c + 8
	u = aC + e
	v = g & aD & 512
c:
	c = t
	f = f + (au<<1&8 ^ 24)
	e = u
	C = C + -1
	g = v
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = P
	m.G0 = Q
	m.StepsLeft = b
	return
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = ak
	B = al
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto i
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if R == 6 {
		goto q
	}
	if R == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	am = Fn5123(m, k)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	q = am
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aq&64 != 0 {
		goto s
	}
	S = 262
t:
	P = S
	goto d
g:
	ai = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai
	P = 6
	goto d
r:
	k = k + (aj<<1&8 ^ 24)
	B = B + -1
	goto p
q:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ao&64 != 0 {
		q = l
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ap + 1
	q = l
	goto f
a:
	m.StepsLeft = b
	return
s:
	S = 6
	goto t
j:
	T = Q - (r+15)&-16
	m.G0 = T
	s = T
	goto k
m:
	U = A + -1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	h = Fn5419(m, U, V, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	W = V*U + e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	X = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g | 22
	Y = h + W
	*(*uint8)(unsafe.Add(a, uint32(Y)+16)) = uint8(X)
	Z = 16
	aa = l0 + Z
	i = c
	d = Y + Z
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = i + -8
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if I == 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	n = d - J
	if J == 0 {
		goto v
	}
	base.MemoryCopy(m, n, I+16, J)
v:
	aF = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	if aF == 0 {
		o = n
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if aG&64 != 0 {
		o = n
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	ab = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	if ab != 0 {
		o = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, w)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	o = n
b:
	if j == s {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = o - z
	if z != 1 {
		goto x
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aN)
	i = j
	d = p
	goto e
y:
	t = c + 8
	u = F
	v = g
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	F = e + base.B2i32(E < 1)
	G = E
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto y
	}
	aA = base.I32_div_s(G, int32(10))
	F = F + 1
	G = aA
	goto z
o:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	ay = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(D)+4))
	t = c + 8
	u = ay + e
	v = g & az & 512
	goto c
w:
	if uint32(r) < 32769 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn5416(m, s)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	P = 262
	goto d
u:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	K = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	if K < 0 {
		goto B
	}
	x = K
	ac = d
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = ac + -1
	ad = 10
	ae = base.I32_div_u_s(x, ad)
	aK = x - ae*ad | 48
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aK)
	if 9 < uint32(x) {
		x = ae
		ac = L
		goto C
	}
	ah = L
D:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aJ)
	o = ah
	goto b
B:
	y = 0 - K
	N = d + -1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 10
	ag = base.I32_div_u_s(y, af)
	aL = y - ag*af | 48
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aL)
	O = N + -1
	if 9 < uint32(y) {
		y = ag
		N = O
		goto E
	}
	aM = 45
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aM)
	ah = O
	goto D
x:
	if z == 0 {
		i = j
		d = p
		goto e
	}
	base.MemoryCopy(m, p, aa, z)
	i = j
	d = p
	goto e
}
func Fn1429(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ab, c, u, v, w, ac, x, p, ad, ae, y, af, ag, q, z int32
	var A, ah, ai, B, C, D, aj, r, ak, E, d, F, al, G, am, e int32
	var an, ao, ap, s, aq, ar, H, I, as, J, i, at, K, L, N, O int32
	var au, P, j, k, l, av, aw, g, Q, R, ax, ay, n, f, az, S int32
	var aA, T, h, U, aB, V, aC, aD, o, aE, aF, aG, W, X, Y, Z int32
	var aa, aH int32
	t = 0
	ab = m.G0
	c = ab - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = -3
	if uint32(v) < uint32(u+v) {
		goto h
	}
	w = 1
	m.StepsLeft = b - 1
	Fn3420(m, w, 2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = 0
	X = w
	Y = t
	Z = x
	aa = x
i:
	m.StepsLeft = b - 1
	Fn3421(m, X, Y, 0, Z, aa)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	p = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad != 6 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
k:
	if u == 1 {
		goto e
	}
	q = l0 + 64
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if z == 6 {
		goto l
	}
	if z == 1 {
		r = 0
		goto f
	}
	A = 2
	m.StepsLeft = b - 1
	ah = Fn3453(m, q, c+8, A)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto e
	}
	B = A
	C = 5
	D = q
m:
	X = 9
	Y = B
	Z = C
	aa = D
	goto i
a:
	m.StepsLeft = b
	return
g:
	if E == 0 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, _consts[55]))
	if d == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F&64 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	G = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto b
	}
	if F&128 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if an&64 != 0 {
		s = e
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = ap
p:
	*(*int32)(unsafe.Add(a, _consts[55])) = e
	*(*int32)(unsafe.Add(a, _consts[56])) = s + 16
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, _consts[57])) = aq
	J = e
q:
	i = *(*int32)(unsafe.Add(a, _consts[56]))
	at = *(*int32)(unsafe.Add(a, _consts[57]))
	K = J + at
	L = K + 16
	if uint32(i) < uint32(L) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
e:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = ak
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	E = r
	goto g
l:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	r = aj
	goto f
j:
	y = 1
	m.StepsLeft = b - 1
	af = Fn3453(m, p, c+12, y)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto k
	}
	B = y
	C = 4
	D = p
	goto m
n:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	H = *(*int32)(unsafe.Add(a, _consts[55]))
	if H != 0 {
		J = H
		goto q
	}
	I = 0
	m.StepsLeft = b - 1
	Fn6840(m, I, 2, 8453093, I)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
o:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
r:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = N + 16
	au = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = O + au
	j = O
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < uint32(P) {
		goto t
	}
	k = i
	l = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[58]))))
	if aw != 0 {
		goto v
	}
	g = 17
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = k + g
	R = Q + -16
	if uint32(L) <= uint32(R) {
		goto x
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[58]))))
	if ay == 0 {
		g = g + 1
		goto w
	}
x:
	n = g + -16
	m.StepsLeft = b - 1
	f = Fn5415(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	if n == S {
		goto y
	}
	base.MemoryCopy(m, f+16, i+l, n)
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(f+g))) = uint8(aA)
	*(*int32)(unsafe.Add(a, _consts[56])) = Q + -15
z:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = aD + 16
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P) <= uint32(o) {
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[58]))) = uint8(aF)
	o = o + 1
	goto A
t:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[58]))) = uint8(W)
	j = j + W
	goto s
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	h = *(*int32)(unsafe.Add(a, _consts[55]))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if U&64 != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	V = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto c
	}
	if U&128 == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
	goto z
v:
	if l == K-i+15 {
		goto B
	}
	T = 1
	k = k + T
	l = l + T
	goto u
C:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1502(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ag, c, H, I, J, ah, K, q, ai, aj, L, ak, al, k, am int32
	var N, O, P, an, ao, r, s, t, u, ap, v, l, aq, ar, as, w int32
	var f, Q, at, au, g, av, aw, d, x, ax, y, ay, z, az, aA, h int32
	var R, aB, S, A, n, aC, aD, T, aE, U, V, W, X, o, aF, aG int32
	var aH, Y, aI, aJ, Z, aK, aa, aL, B, aM, aN, ab, aO, aP, p, aQ int32
	var C, D, E, ac, i, e, aR, ad, F, ae, aS, aT, aU, aV, j, aW int32
	var aX, af, aY int32
	G = 0
	ag = m.G0
	c = ag - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	I = -3
	if uint32(I) < uint32(H+I) {
		goto k
	}
	J = 1
	m.StepsLeft = b - 1
	Fn3420(m, J, 2)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	K = 0
	r = J
	s = G
	t = K
	u = K
f:
	m.StepsLeft = b - 1
	Fn3421(m, r, s, 0, t, u)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	m.StepsLeft = b - 1
	e = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	F = e + 16
	if i == ad {
		goto m
	}
	base.MemoryCopy(m, F, ac+16, i)
m:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(F+i))) = uint8(ae)
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	m.StepsLeft = b - 1
	aU = Fn1503(m, F, aT, E, D, ae)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aU
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aW&64 != 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	af = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto l
e:
	D = C
	E = 0
	goto c
g:
	C = 0
	goto e
h:
	if p == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	D = aQ
	E = p + 16
	goto c
i:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = aP
	goto h
n:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == v {
		C = v
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+16))
	as = *(*int32)(unsafe.Add(a, uint32(l)+20))
	w = as
	f = ar
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto p
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if Q == 6 {
		goto q
	}
	if Q == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	at = Fn5123(m, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = at
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 0 {
		goto r
	}
	z = 1
s:
	m.StepsLeft = b - 1
	Fn5447(m, c, z)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	h = z
	R = aA
t:
	aB = 60
	*(*uint8)(unsafe.Add(a, uint32(R+h+15))) = uint8(aB)
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = h
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = A + h
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(n) < uint32(aC) {
		U = h
		V = S
		goto u
	}
	m.StepsLeft = b - 1
	Fn5447(m, c, n)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = aE
	V = T
u:
	if A == 0 {
		goto v
	}
	W = 16
	base.MemoryCopy(m, V+U+W, d+W, A)
v:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = n
	o = n + 1
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(o) < uint32(aF) {
		Y = X
		goto w
	}
	m.StepsLeft = b - 1
	Fn5447(m, c, o)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = aH
w:
	aI = 62
	*(*uint8)(unsafe.Add(a, uint32(Y+o+15))) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = o
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Z&64 != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto b
	}
	if Z&128 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
b:
	w = w + -1
	f = f + (aq<<1&8 ^ 24)
	goto o
k:
	q = l0 + 48
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ai != 6 {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
z:
	if H == 1 {
		goto i
	}
	k = l0 + 64
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch am + -1 {
	case 0:
		goto A
	default:
	case 5:
		goto B
	case 6:
		goto n
	}
	P = 2
	m.StepsLeft = b - 1
	an = Fn3453(m, k, c+8, P)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto i
	}
	r = 9
	s = P
	t = 27
	u = k
	goto f
a:
	m.StepsLeft = b
	return
y:
	L = 1
	m.StepsLeft = b - 1
	ak = Fn3453(m, q, c+12, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto z
	}
	r = 9
	s = L
	t = 4
	u = q
	goto f
A:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	C = O
	goto e
B:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	p = N
	goto h
p:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(B+aM)+16)) = uint8(aN)
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	D = aO
	E = ab + 16
	goto c
q:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if av&64 != 0 {
		d = g
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
	d = g
	goto j
r:
	ax = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = ax + 1
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(y) < uint32(ay) {
		h = y
		R = x
		goto t
	}
	z = y
	goto s
x:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aR, b2, b3, b4, aS, F, b5, b6, aT, k, as, aU, at, aV, w, aW int32
	var ae, aX, b7, b8, b9, aY, G, ca, c, H, aZ, d, cb, I, a0, cc int32
	var x, q, l, a1, cd, J, a2, a3, K, ce, L, a4, a5, N, cf, O int32
	var a6, a7, a8, P, cg, a9, n, e, f, ch, af, au, ci, ba, bb, bc int32
	var av, aw, ag, y, z, ah, bd, cj, be, bf, bg, bh, bi, bj, bk, ck int32
	var g, r, o, bl, cl, Q, bm, bn, R, cm, S, bo, bp, T, cn, U int32
	var bq, br, bs, V, co, bt, p, h, i, cp, ai, ax, cq, bu, bv, bw int32
	var ay, az, aj, A, B, ak, bx, cr, by, C, cs, aA, aB, aC, bz, bA int32
	var bB, bC, bD, aD, ct, W, al, aE, am, cu, bE, s, X, cv, cw, cx int32
	var cy, bF, aF, cz, bG, bH, bI, an, bJ, aG, aH, aI, bK, bL, bM, bN int32
	var bO, aJ, bP, Y, aK, Z, bQ, ao, aa, t, u, aL, ab, v, ac, ad int32
	var cA, aM, j, cB, bR, D, cC, cD, bS, bT, bU, bV, bW, bX, bY, aN int32
	var aO, E, cE, bZ, aP, b0, ap, aq, b1, aQ, cF, ar int32
	aR = m.G0
	b2 = *(*int32)(unsafe.Add(b, uint32(l2)))
	b3 = *(*int32)(unsafe.Add(b, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(b, uint32(b3)+12))
	aS = b4 & -8
	F = aS + 24
	if uint32(F) < 32769 {
		goto z
	}
	m.StepsLeft = a - 1
	b5 = Fn5415(m, F)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto o
	}
	k = b5
A:
	as = 0
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = as
	*(*int64)(unsafe.Add(b, uint32(k))) = 94489280513
	aU = *(*int32)(unsafe.Add(b, uint32(l0)))
	at = *(*int32)(unsafe.Add(b, uint32(aU)+12))
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = at
	aV = 16
	w = k + aV
	aW = aU + aV
	ae = as
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = aW + ae
	if uint32(aW+at) <= uint32(aX) {
		goto C
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(b7)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(b, uint32(w+ae))) = uint8(b8)
	ae = ae + 1
	goto B
z:
	aT = aR - (aS+39)&-16
	m.G0 = aT
	k = aT
	goto A
o:
	m.StepsLeft = a
	return 0
D:
	aY = 16
	G = l1 + aY
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+31)))
	c = G + ca
	H = as
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H == 5 {
		goto F
	}
	aZ = l0 + 26 + H
	d = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	if d == 0 {
		bI = c
		goto G
	}
	cb = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	I = G + cb
	a0 = 1
	cc = int32(*(*uint16)(unsafe.Add(b, uint32(l0+aY+H<<(uint(a0)%32)))))
	x = w + cc
	if d != a0 {
		goto H
	}
	q = int32(*(*int8)(unsafe.Add(b, uint32(x))))
	l = I - c
	a1 = 0
	if c&3 == a1 {
		goto p
	}
	if l == 0 {
		goto p
	}
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cd != q&255 {
		goto I
	}
	y = c
	z = l
c:
	ah = y
	bd = z
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if cj != q&255 {
		goto K
	}
	bf = ah
L:
	aF = bf
M:
	if aF == 0 {
		goto e
	}
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	bG = aF
	bH = cz
N:
	bI = bG + bH
G:
	c = bI
	H = H + 1
	goto E
C:
	b9 = 0
	*(*uint8)(unsafe.Add(b, uint32(w+at))) = uint8(b9)
	goto D
f:
	m.G0 = aR
	m.StepsLeft = a
	return ar
h:
	m.StepsLeft = a - 1
	Fn5416(m, k)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto o
	}
	ar = aQ
	goto f
e:
	b1 = 0
	if uint32(F) <= 32768 {
		ar = b1
		goto f
	}
	aQ = b1
	goto h
F:
	if l1 == k {
		goto O
	}
	an = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	bJ = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if an != bJ {
		goto q
	}
	aG = 0
	if an == aG {
		aJ = aG
		goto r
	}
	aH = G
	aI = w
	bK = an
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if bL != bM {
		goto Q
	}
	bN = 1
	bO = bK + -1
	if bO != 0 {
		aH = aH + bN
		aI = aI + bN
		bK = bO
		goto P
	}
	aJ = aG
r:
	if aJ != 0 {
		goto q
	}
O:
	*(*int32)(unsafe.Add(b, uint32(l2))) = l0
	bP = 1
	if uint32(F) <= 32768 {
		ar = bP
		goto f
	}
	aQ = bP
	goto h
H:
	bg = I - c
	if uint32(bg) < uint32(d) {
		goto e
	}
	if uint32(d) < 9 {
		goto R
	}
	if 1023 < uint32(bg) {
		goto S
	}
R:
	bh = d + -2
	bi = 1
	bj = I - d
	bk = d + -1
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(x+bk))))
	g = c
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bj) < uint32(g) {
		goto e
	}
	r = int32(*(*int8)(unsafe.Add(b, uint32(x))))
	o = bj + bi - g
	bl = 0
	if g&3 == bl {
		goto s
	}
	if o == 0 {
		goto s
	}
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if cl != r&255 {
		goto U
	}
	A = g
	B = o
d:
	ak = A
	bx = B
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if cr != r&255 {
		goto W
	}
	C = ak
X:
	if C == 0 {
		goto e
	}
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(C+bk))))
	if ck&255 != cs {
		goto Y
	}
	aA = 0
	if bh == aA {
		aD = aA
		goto t
	}
	aB = x + bi
	aC = C + 1
	bz = bh
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if bA != bB {
		goto aa
	}
	bC = 1
	bD = bz + -1
	if bD != 0 {
		aB = aB + bC
		aC = aC + bC
		bz = bD
		goto Z
	}
	aD = aA
t:
	if aD == 0 {
		bG = C
		bH = d
		goto N
	}
Y:
	g = C + 1
	goto T
i:
	bf = 0
	goto L
a:
	if n == 0 {
		goto i
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if ch == q&255 {
		aw = e
		ag = f
		goto u
	}
	if uint32(f) < 4 {
		aw = e
		ag = f
		goto u
	}
	af = e
	au = f
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ci = *(*int32)(unsafe.Add(b, uint32(af)))
	ba = ci ^ q&255*16843009
	bb = -2139062144
	if (16843008-ba|ba)&bb != bb {
		y = af
		z = au
		goto c
	}
	bc = af + 4
	av = au + -4
	if 3 < uint32(av) {
		af = bc
		au = av
		goto ab
	}
	aw = bc
	ag = av
u:
	if ag == 0 {
		goto i
	}
	y = aw
	z = ag
	goto c
p:
	n = base.B2i32(l != a1)
	e = c
	f = l
	goto a
I:
	J = l + -1
	a2 = 0
	a3 = base.B2i32(J != a2)
	K = c + 1
	if K&3 == a2 {
		n = a3
		e = K
		f = J
		goto a
	}
	if J == 0 {
		n = a3
		e = K
		f = J
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if ce == q&255 {
		y = K
		z = J
		goto c
	}
	L = l + -2
	a4 = 0
	a5 = base.B2i32(L != a4)
	N = c + 2
	if N&3 == a4 {
		n = a5
		e = N
		f = L
		goto a
	}
	if L == 0 {
		n = a5
		e = N
		f = L
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if cf == q&255 {
		y = N
		z = L
		goto c
	}
	O = l + -3
	a6 = 0
	a7 = base.B2i32(O != a6)
	a8 = 3
	P = c + a8
	if P&a8 == a6 {
		n = a7
		e = P
		f = O
		goto a
	}
	if O == 0 {
		n = a7
		e = P
		f = O
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if cg == q&255 {
		y = P
		z = O
		goto c
	}
	a9 = l + -4
	n = base.B2i32(a9 != 0)
	e = c + 4
	f = a9
	goto a
K:
	be = bd + -1
	if be != 0 {
		ah = ah + 1
		bd = be
		goto J
	}
	goto i
S:
	ct = m.G0
	W = ct - 1024
	m.G0 = W
	if uint32(I-c) <= uint32(d+-1) {
		goto j
	}
	al = 0
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if al != 1024 {
		goto ad
	}
	aE = x
	am = d
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if am == 0 {
		goto af
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	*(*int32)(unsafe.Add(b, uint32(W+cu<<2))) = am
	aE = aE + 1
	am = am + -1
	goto ae
k:
	C = 0
	goto X
b:
	if p == 0 {
		goto k
	}
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if cp == r&255 {
		az = h
		aj = i
		goto v
	}
	if uint32(i) < 4 {
		az = h
		aj = i
		goto v
	}
	ai = h
	ax = i
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cq = *(*int32)(unsafe.Add(b, uint32(ai)))
	bu = cq ^ r&255*16843009
	bv = -2139062144
	if (16843008-bu|bu)&bv != bv {
		A = ai
		B = ax
		goto d
	}
	bw = ai + 4
	ay = ax + -4
	if 3 < uint32(ay) {
		ai = bw
		ax = ay
		goto ag
	}
	az = bw
	aj = ay
v:
	if aj == 0 {
		goto k
	}
	A = az
	B = aj
	goto d
s:
	p = base.B2i32(o != bl)
	h = g
	i = o
	goto b
U:
	Q = o + -1
	bm = 0
	bn = base.B2i32(Q != bm)
	R = g + 1
	if R&3 == bm {
		p = bn
		h = R
		i = Q
		goto b
	}
	if Q == 0 {
		p = bn
		h = R
		i = Q
		goto b
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if cm == r&255 {
		A = R
		B = Q
		goto d
	}
	S = o + -2
	bo = 0
	bp = base.B2i32(S != bo)
	T = g + 2
	if T&3 == bo {
		p = bp
		h = T
		i = S
		goto b
	}
	if S == 0 {
		p = bp
		h = T
		i = S
		goto b
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if cn == r&255 {
		A = T
		B = S
		goto d
	}
	U = o + -3
	bq = 0
	br = base.B2i32(U != bq)
	bs = 3
	V = g + bs
	if V&bs == bq {
		p = br
		h = V
		i = U
		goto b
	}
	if U == 0 {
		p = br
		h = V
		i = U
		goto b
	}
	co = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if co == r&255 {
		A = V
		B = U
		goto d
	}
	bt = o + -4
	p = base.B2i32(bt != 0)
	h = g + 4
	i = bt
	goto b
W:
	by = bx + -1
	if by != 0 {
		ak = ak + 1
		bx = by
		goto V
	}
	goto k
aa:
	aD = bA - bB
	goto t
ah:
	aF = bF
	goto M
w:
	m.G0 = W + 1024
	goto ah
j:
	bF = 0
	goto w
ad:
	*(*int32)(unsafe.Add(b, uint32(W+al))) = d + 1
	al = al + 4
	goto ac
af:
	bE = I - d
	s = c
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bE) < uint32(s) {
		goto j
	}
	X = 0
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == X {
		bF = s
		goto w
	}
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(x+X))))
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(s+X))))
	if cv == cw {
		X = X + 1
		goto aj
	}
	if s == bE {
		goto j
	}
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(s+d))))
	cy = *(*int32)(unsafe.Add(b, uint32(W+cx<<2)))
	s = s + cy
	goto ai
q:
	Y = w + bJ
	aK = G + an
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+31)))
	bQ = 0
	aa = bQ
	u = w + Z
	ab = bQ
	ac = G + Z
	ao = aa
	t = u
	aL = ab
	v = ac
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(v) < uint32(aK) {
		goto ak
	}
	ad = t
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(Y) <= uint32(ad) {
		goto x
	}
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if cA != 42 {
		goto x
	}
	ad = ad + 1
	goto al
Q:
	aJ = bL - bM
	goto r
m:
	aa = ap
	u = ap
	ab = aq
	ac = aq
	ao = aa
	t = u
	aL = ab
	v = ac
	goto l
g:
	b0 = 0
	if 32769 <= uint32(F) {
		aQ = b0
		goto h
	}
	ar = b0
	goto f
n:
	bV = *(*int32)(unsafe.Add(b, uint32(l0)))
	bW = *(*int32)(unsafe.Add(b, uint32(bV)+12))
	bX = bW - Z
	if uint32(bW) < uint32(bX) {
		goto am
	}
	bY = bX
an:
	aN = bY
	aO = Z + bV + 16
	E = Z
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aN != 0 {
		goto ap
	}
	if b2 == 0 {
		goto aq
	}
	cE = *(*int32)(unsafe.Add(b, uint32(l3)))
	if uint32(E) <= uint32(cE) {
		goto g
	}
aq:
	*(*int32)(unsafe.Add(b, uint32(l2))) = l0
	*(*int32)(unsafe.Add(b, uint32(l3))) = E
	goto g
x:
	if ad != Y {
		goto g
	}
	goto n
ak:
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aM != 42 {
		goto ar
	}
	j = t + 1
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(Y) <= uint32(j) {
		goto at
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if cB == 42 {
		j = j + 1
		goto as
	}
at:
	if j == Y {
		goto n
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if bR == 63 {
		aa = j
		u = j
		ab = v
		ao = aa
		t = u
		aL = ab
		goto l
	}
	D = v
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aK) <= uint32(D) {
		ap = j
		aq = D
		goto m
	}
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if cC == bR {
		ap = j
		aq = D
		goto m
	}
	D = D + 1
	goto au
ar:
	if aM == 63 {
		goto av
	}
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if aM != cD&255 {
		goto aw
	}
av:
	bS = 1
	bT = v + bS
	bU = t + bS
	if bU != Y {
		u = bU
		ac = bT
		t = u
		v = ac
		goto l
	}
	if bT == aK {
		goto n
	}
aw:
	if ao == 0 {
		goto g
	}
	ap = ao
	aq = aL + 1
	goto m
am:
	bY = 0
	goto an
ap:
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	if bZ == 42 {
		aP = E
		goto y
	}
	if bZ == 63 {
		aP = E
		goto y
	}
	aP = E + 1
y:
	aN = aN + -1
	aO = aO + 1
	E = aP
	goto ao
}
func Fn1604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	k := m.StepsLeft
	a := m.M
	var ar, I, as, at, au, av, aw, ax, ay, az, h, e, f, g, c, b int32
	var i, d, J, K, L, N, O, j, P, Q, R, aA, aB, aC, v, l int32
	var S, T, U, V, W, n, w, x, y, aD, aE, aF, X, z, aG, Y int32
	var Z, aa, aH, aI, aJ, A, aK, aL, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, B, ak, al, am, o, an, C, D, E, F, G, H, ao, ap, aq int32
	var p, q, r, s, t, u int32
	if l1 == 0 {
		goto q
	}
	if l2 != 0 {
		goto r
	}
q:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ar != 0 {
		goto s
	}
	I = 0
t:
	m.StepsLeft = k
	return I
r:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l4)))
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = as
	e = at
	f = au
	g = av
	c = aw
	b = ax
	i = ay
	d = az
a:
	k--
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	switch e {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		n = h
		w = c
		x = b
		goto f
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	default:
		goto a
	}
s:
	I = 4
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	m.StepsLeft = k
	return u
g:
	p = h
	q = 0
	r = ao
	s = ap
	t = b
	u = aq
	goto b
d:
	h = C
	e = D
	f = E
	g = F
	c = G
	b = H
	goto a
c:
	an = 0
	p = h
	q = o
	r = f
	s = an
	t = b
	u = an
	goto b
h:
	e = 5
	c = ak
	b = al
	d = am
	goto a
i:
	B = 0
	e = B
	c = c + -1
	b = b + 1
	i = B
	d = B
	goto a
j:
	aj = 1
	ak = c + -1
	al = b + aj
	am = d + aj
	goto h
k:
	p = h
	q = ai
	r = f
	s = c
	t = b
	u = 3
	goto b
l:
	p = ae
	q = af
	r = 0
	s = ag
	t = ah
	u = 2
	goto b
m:
	e = ac
	c = c + -1
	b = b + 1
	d = ad
	goto a
n:
	ac = X
	ad = d
	goto m
z:
	A = 0
	if uint32(d) <= uint32(i) {
		e = A
		i = A
		d = A
		goto a
	}
	if f != 0 {
		goto A
	}
	ae = h
	af = 6
	ag = c
	ah = b
	goto l
y:
	if c != 0 {
		goto B
	}
	o = 5
	goto c
x:
	if c != 0 {
		goto C
	}
	o = 4
	goto c
f:
	if f != 0 {
		goto D
	}
	ae = n
	af = 3
	ag = w
	ah = x
	goto l
e:
	l = v & 255
	if base.B2i32(uint32(l+-48) < 10)|base.B2i32(uint32(l|32+-97) < 6) == 0 {
		ai = e
		goto k
	}
	if 64 < uint32(l) {
		goto E
	}
	S = -48
F:
	T = S + l | h<<4
	U = c + -1
	V = b + 1
	W = 2
	if e != W {
		h = T
		e = W
		c = U
		b = V
		goto a
	}
	n = T
	w = U
	x = V
	goto f
w:
	if c != 0 {
		goto G
	}
	o = 2
	goto c
v:
	if c != 0 {
		goto H
	}
	o = 1
	goto c
u:
	if c == 0 {
		J = 0
		ao = f
		ap = J
		aq = J
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if K == 61 {
		L = 1
		N = f
		O = g
		goto o
	}
	if f != 0 {
		goto I
	}
	ao = 0
	ap = c
	aq = 2
	goto g
o:
	C = h
	D = L
	E = N
	F = O
	G = c + -1
	H = b + 1
	goto d
I:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(K)
	L = 0
	N = f + -1
	O = g + 1
	goto o
H:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if j == 32 {
		goto J
	}
	if j != 9 {
		goto K
	}
J:
	C = h
	D = 4
	E = f
	F = g
	G = c + -1
	H = b + 1
	goto d
K:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = base.B2i32(P|d == 0)
	if j != 13 {
		goto L
	}
	if Q != 0 {
		R = 1
		ak = c + -1
		al = b + R
		am = R
		goto h
	}
L:
	if base.B2i32(j != 10)|(Q^1) == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aA) <= uint32(d) {
		v = j
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(P+d))))
	if j != aB {
		v = j
		goto e
	}
	goto j
G:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	v = aC
	goto e
E:
	S = -55
	goto F
D:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(n)
	C = n
	D = 0
	E = f + -1
	F = g + 1
	G = w
	H = x
	goto d
C:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aD) <= uint32(d) {
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+d))))
	if y == aF {
		ac = 5
		ad = d + 1
		goto m
	}
M:
	X = 4
	if y == 32 {
		goto n
	}
	if y != 9 {
		ai = X
		goto k
	}
	goto n
B:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z != 0 {
		goto p
	}
	if d != 1 {
		goto p
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aG == 10 {
		goto i
	}
p:
	Y = 0
	if z != 0 {
		goto N
	}
	Z = 0
	if d != 0 {
		e = Y
		i = Z
		d = Z
		goto a
	}
N:
	aa = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aH) <= uint32(d) {
		e = Y
		i = aa
		d = aa
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(z+d))))
	if aI != aJ {
		e = 6
		goto a
	}
	goto j
A:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+i))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aL)
	ab = 1
	e = 6
	f = f + -1
	g = g + ab
	i = i + ab
	goto a
}
func Fn1638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var eB, b, eC, ax, eD, ay, eE, ck, az, eF, aS, q, cl, cm, cn, co int32
	var aT, cp, cq, cr, aU, cs, ct, eG, z, d, cu, eH, eI, eJ, cv, aV int32
	var g, e, cw, aW, r, aX, cx, eK, aY, cy, cz, A, eL, aZ, B, eM int32
	var cA, a0, s, aA, C, cB, a1, cC, eN, a2, cD, cE, D, eO, a3, E int32
	var eP, cF, a4, t, a5, cG, eQ, a6, cH, cI, F, eR, a7, G, eS, cJ int32
	var a8, a9, cK, eT, ba, cL, cM, H, eU, bb, I, eV, cN, bc, bd, cO int32
	var eW, be, cP, cQ, J, eX, bf, K, eY, cR, bg, bh, cS, eZ, bi, cT int32
	var cU, L, e0, bj, N, e1, cV, bk, h, O, cW, cX, bl, e2, cY, aB int32
	var cZ, c0, e3, e4, c1, c2, c3, c4, c5, e5, e6, e7, e8, aC, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int32
	var P, u, aD, c6, o, bm, c7, fr, bn, c8, c9, Q, fs, bo, R, ft int32
	var da, bp, aE, v, S, T, db, bq, dc, fu, br, dd, de, U, fv, bs int32
	var V, fw, df, bt, fx, fy, fz, aF, W, dg, dh, bu, X, di, dj, Y int32
	var dk, bv, Z, dl, dm, aa, dn, do, bw, ab, dp, dq, ac, dr, ds, l int32
	var k, n, p, fA, aG, aH, bx, by, dt, du, dv, dw, bz, ad, ae, af int32
	var w, x, y, aI, aJ, dx, dy, dz, dA, dB, dC, aK, aL, fB, dD, fC int32
	var dE, dF, dG, dH, bA, dI, dJ, dK, bB, dL, dM, fD, fE, i, f, ag int32
	var dN, dO, bC, fF, dP, aM, dQ, dR, fG, fH, dS, dT, dU, dV, dW, fI int32
	var fJ, fK, fL, aN, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, ah, dX, bD, dY, f4, bE, dZ, d0, ai, f5 int32
	var bF, aj, f6, d1, bG, aO, ak, d2, bH, d3, f7, bI, d4, d5, al, f8 int32
	var bJ, am, f9, d6, bK, d7, ga, bL, d8, gb, bM, d9, ea, an, gc, bN int32
	var ao, gd, eb, bO, ge, bP, ec, gf, bQ, ed, ee, ap, gg, bR, aq, gh int32
	var ef, bS, aP, ar, eg, bT, eh, gi, bU, ei, ej, as, gj, bV, at, gk int32
	var ek, bW, bX, el, gl, bY, em, en, au, gm, bZ, av, gn, eo, b0, ep int32
	var j, aw, eq, er, b1, gp, es, aQ, et, eu, gq, gr, ev, ew, ex, ey int32
	var ez, gs, gt, gu, gv, aR, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, b2, b3, b4, gR, gS int32
	var gT, gU, b5, b6, b7, gV, gW, gX, gY, b8, b9, ca, gZ, g0, g1, g2 int32
	var cb, cc, cd, g3, g4, g5, g6, ce, cf, cg, g7, g8, ch, ci, cj, g9 int32
	var ha, eA int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eL, eO, eR, eU, eX, e0, e3, e6, fs, fv, fx, fC, fG, fJ, f5, f8
	_, _, _, _, _, _ = gc, gg, gj, gm, gq, gt
	eB = m.G0
	b = eB - 320
	m.G0 = b
	if l0&3 == 0 {
		q = l0
		goto b
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if eC != 0 {
		goto P
	}
	d = l0 - l0
Q:
	cu = 0
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if eH != 36 {
		aV = cu
		goto r
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if eI != 49 {
		aV = 0
		goto r
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if eJ == 36 {
		goto R
	}
	cv = 0
S:
	aV = cv
r:
	g = l1 + aV
	e = cu
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(g+e))))
	if cw == 0 {
		goto e
	}
	if cw == 36 {
		goto e
	}
	if e == 8 {
		goto e
	}
	e = e + 1
	goto T
c:
	d = z - l0
	goto Q
b:
	cl = q + -5
	cm = q + -4
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cn = 4
	co = cl + cn
	aT = cm + cn
	cp = *(*int32)(unsafe.Add(a, uint32(aT)))
	cq = -2139062144
	if (16843008-cp|cp)&cq == cq {
		cl = co
		cm = aT
		goto U
	}
	cr = co
	aU = aT
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cs = 1
	ct = cr + cs
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if eG != 0 {
		cr = ct
		aU = aU + cs
		goto V
	}
	z = ct
	goto c
P:
	ax = l0 + 1
	if ax&3 == 0 {
		q = ax
		goto b
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if eD == 0 {
		z = ax
		goto c
	}
	ay = l0 + 2
	if ay&3 == 0 {
		q = ay
		goto b
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if eE == 0 {
		z = ay
		goto c
	}
	ck = 3
	az = l0 + ck
	if az&ck == 0 {
		q = az
		goto b
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if eF == 0 {
		z = az
		goto c
	}
	aS = l0 + 4
	if aS&3 != 0 {
		z = aS
		goto c
	}
	q = aS
	goto b
R:
	cv = 3
	goto S
e:
	aW = b + 152
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(aW))) = 0
	r = b + 152
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	cx = (aX + d) & 536870911
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	eK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = eK + base.B2i32(uint32(cx) < uint32(aX)) + int32(uint32(d)>>29)
	aY = aX & 63
	if aY == 0 {
		aZ = l0
		B = d
		goto s
	}
	cy = b + 176
	cz = cy + aY
	A = 64 - aY
	if uint32(A) <= uint32(d) {
		goto W
	}
	if d == 0 {
		goto f
	}
	base.MemoryCopy(m, cz, l0, d)
X:
	s = b + 152
	aA = 8564961
	C = 3
	cB = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	cC = (a1 + C) & 536870911
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	eN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = eN + base.B2i32(uint32(cC) < uint32(a1)) + cB
	a2 = a1 & 63
	if a2 == cB {
		a3 = aA
		E = C
		goto t
	}
	cD = b + 176
	cE = cD + a2
	D = 64 - a2
	if uint32(D) <= uint32(C) {
		goto Y
	}
	base.MemoryCopy(m, cE, aA, C)
Z:
	t = b + 152
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	cG = (a5 + e) & 536870911
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	eQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = eQ + base.B2i32(uint32(cG) < uint32(a5)) + int32(uint32(e)>>29)
	a6 = a5 & 63
	if a6 == 0 {
		a7 = g
		G = e
		goto u
	}
	cH = b + 176
	cI = cH + a6
	F = 64 - a6
	if uint32(F) <= uint32(e) {
		goto aa
	}
	if e == 0 {
		goto g
	}
	base.MemoryCopy(m, cI, g, e)
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	cK = (a9 + d) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = cK
	eT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eT + base.B2i32(uint32(cK) < uint32(a9)) + int32(uint32(d)>>29)
	ba = a9 & 63
	if ba == 0 {
		bb = l0
		I = d
		goto v
	}
	cL = b + 24
	cM = cL + ba
	H = 64 - ba
	if uint32(H) <= uint32(d) {
		goto ac
	}
	if d == 0 {
		goto h
	}
	base.MemoryCopy(m, cM, l0, d)
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	cO = (bd + e) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = cO
	eW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eW + base.B2i32(uint32(cO) < uint32(bd)) + int32(uint32(e)>>29)
	be = bd & 63
	if be == 0 {
		bf = g
		K = e
		goto w
	}
	cP = b + 24
	cQ = cP + be
	J = 64 - be
	if uint32(J) <= uint32(e) {
		goto ae
	}
	if e == 0 {
		goto i
	}
	base.MemoryCopy(m, cQ, g, e)
af:
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	cS = (bh + d) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = cS
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eZ + base.B2i32(uint32(cS) < uint32(bh)) + int32(uint32(d)>>29)
	bi = bh & 63
	if bi == 0 {
		bj = l0
		N = d
		goto x
	}
	cT = b + 24
	cU = cT + bi
	L = 64 - bi
	if uint32(L) <= uint32(d) {
		goto ag
	}
	if d == 0 {
		goto j
	}
	base.MemoryCopy(m, cU, l0, d)
ah:
	h = b + 304
	O = b + 24
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	cX = 63
	bl = cW & cX
	e2 = 128
	*(*uint8)(unsafe.Add(a, uint32(O+bl))) = uint8(e2)
	cY = bl + 1
	aB = bl ^ cX
	if uint32(aB) <= 7 {
		goto ai
	}
	c1 = cW
	c2 = aB
	c3 = cY
aj:
	c4 = c2 + -8
	if c4 == 0 {
		goto ak
	}
	base.MemoryFill(m, O+c3, int32(0), c4)
ak:
	c5 = c1 << 3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e5
	m.StepsLeft = c - 1
	e6 = Fn2987(m, b, O, 64)
	a = m.M
	c = m.StepsLeft
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(e7)
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = 8
	e9 = int32(uint32(e8) >> (uint(aC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(e9)
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(fa)
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(fb)
	fc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(fc)
	fd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fe = int32(uint32(fd) >> (uint(aC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(fe)
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(ff)
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(fg)
	fh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(fh)
	fi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fj = int32(uint32(fi) >> (uint(aC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h)+9)) = uint8(fj)
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(fk)
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(fl)
	fm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(fm)
	fn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fo = int32(uint32(fn) >> (uint(aC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(fo)
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(fp)
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(fq)
	m.StepsLeft = c - 1
	Fn7205(m, b, 152)
	a = m.M
	c = m.StepsLeft
	P = d
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if P < 1 {
		goto am
	}
	u = b + 152
	aD = b + 304
	c6 = 16
	if uint32(P) < uint32(c6) {
		goto an
	}
	o = c6
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	c7 = (bm + o) & 536870911
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	fr = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = fr + base.B2i32(uint32(c7) < uint32(bm)) + int32(uint32(o)>>29)
	bn = bm & 63
	if bn == 0 {
		bo = aD
		R = o
		goto y
	}
	c8 = b + 176
	c9 = c8 + bn
	Q = 64 - bn
	if uint32(Q) <= uint32(o) {
		goto ap
	}
	if o == 0 {
		goto k
	}
	base.MemoryCopy(m, c9, aD, o)
aq:
	P = P + -16
	goto al
f:
	goto X
s:
	if 64 <= uint32(B) {
		goto ar
	}
	cA = aZ
	a0 = B
as:
	if a0 == 0 {
		goto f
	}
	base.MemoryCopy(m, b+176, cA, a0)
	goto f
W:
	if A == 0 {
		goto at
	}
	base.MemoryCopy(m, cz, l0, A)
at:
	m.StepsLeft = c - 1
	eL = Fn2987(m, r, cy, 64)
	a = m.M
	c = m.StepsLeft
	aZ = l0 + A
	B = d - A
	goto s
ar:
	m.StepsLeft = c - 1
	eM = Fn2987(m, r, aZ, B&-64)
	a = m.M
	c = m.StepsLeft
	cA = eM
	a0 = B & 63
	goto as
z:
	goto Z
t:
	if 64 <= uint32(E) {
		goto au
	}
	cF = a3
	a4 = E
av:
	if a4 == 0 {
		goto z
	}
	base.MemoryCopy(m, b+176, cF, a4)
	goto z
Y:
	if D == 0 {
		goto aw
	}
	base.MemoryCopy(m, cE, aA, D)
aw:
	m.StepsLeft = c - 1
	eO = Fn2987(m, s, cD, 64)
	a = m.M
	c = m.StepsLeft
	a3 = aA + D
	E = C - D
	goto t
au:
	m.StepsLeft = c - 1
	eP = Fn2987(m, s, a3, E&-64)
	a = m.M
	c = m.StepsLeft
	cF = eP
	a4 = E & 63
	goto av
g:
	goto ab
u:
	if 64 <= uint32(G) {
		goto ax
	}
	cJ = a7
	a8 = G
ay:
	if a8 == 0 {
		goto g
	}
	base.MemoryCopy(m, b+176, cJ, a8)
	goto g
aa:
	if F == 0 {
		goto az
	}
	base.MemoryCopy(m, cI, g, F)
az:
	m.StepsLeft = c - 1
	eR = Fn2987(m, t, cH, 64)
	a = m.M
	c = m.StepsLeft
	a7 = g + F
	G = e - F
	goto u
ax:
	m.StepsLeft = c - 1
	eS = Fn2987(m, t, a7, G&-64)
	a = m.M
	c = m.StepsLeft
	cJ = eS
	a8 = G & 63
	goto ay
h:
	goto ad
v:
	if 64 <= uint32(I) {
		goto aA
	}
	cN = bb
	bc = I
aB:
	if bc == 0 {
		goto h
	}
	base.MemoryCopy(m, b+24, cN, bc)
	goto h
ac:
	if H == 0 {
		goto aC
	}
	base.MemoryCopy(m, cM, l0, H)
aC:
	m.StepsLeft = c - 1
	eU = Fn2987(m, b, cL, 64)
	a = m.M
	c = m.StepsLeft
	bb = l0 + H
	I = d - H
	goto v
aA:
	m.StepsLeft = c - 1
	eV = Fn2987(m, b, bb, I&-64)
	a = m.M
	c = m.StepsLeft
	cN = eV
	bc = I & 63
	goto aB
i:
	goto af
w:
	if 64 <= uint32(K) {
		goto aD
	}
	cR = bf
	bg = K
aE:
	if bg == 0 {
		goto i
	}
	base.MemoryCopy(m, b+24, cR, bg)
	goto i
ae:
	if J == 0 {
		goto aF
	}
	base.MemoryCopy(m, cQ, g, J)
aF:
	m.StepsLeft = c - 1
	eX = Fn2987(m, b, cP, 64)
	a = m.M
	c = m.StepsLeft
	bf = g + J
	K = e - J
	goto w
aD:
	m.StepsLeft = c - 1
	eY = Fn2987(m, b, bf, K&-64)
	a = m.M
	c = m.StepsLeft
	cR = eY
	bg = K & 63
	goto aE
j:
	goto ah
x:
	if 64 <= uint32(N) {
		goto aG
	}
	cV = bj
	bk = N
aH:
	if bk == 0 {
		goto j
	}
	base.MemoryCopy(m, b+24, cV, bk)
	goto j
ag:
	if L == 0 {
		goto aI
	}
	base.MemoryCopy(m, cU, l0, L)
aI:
	m.StepsLeft = c - 1
	e0 = Fn2987(m, b, cT, 64)
	a = m.M
	c = m.StepsLeft
	bj = l0 + L
	N = d - L
	goto x
aG:
	m.StepsLeft = c - 1
	e1 = Fn2987(m, b, bj, N&-64)
	a = m.M
	c = m.StepsLeft
	cV = e1
	bk = N & 63
	goto aH
ai:
	cZ = 0
	if aB == cZ {
		goto aJ
	}
	base.MemoryFill(m, O+cY, int32(0), aB)
aJ:
	c0 = 64
	m.StepsLeft = c - 1
	e3 = Fn2987(m, b, O, c0)
	a = m.M
	c = m.StepsLeft
	e4 = *(*int32)(unsafe.Add(a, uint32(b)))
	c1 = e4
	c2 = c0
	c3 = cZ
	goto aj
am:
	base.MemoryFill(m, b+304, int32(0), int32(16))
	aE = d
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aE == 0 {
		goto aL
	}
	v = b + 152
	if aE&1 != 0 {
		goto aM
	}
	S = l0
aN:
	T = 1
	db = 0
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	dc = (bq + T) & 536870911
	*(*int32)(unsafe.Add(a, uint32(v))) = dc
	fu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = fu + base.B2i32(uint32(dc) < uint32(bq)) + db
	br = bq & 63
	if br == db {
		bs = S
		V = T
		goto A
	}
	dd = b + 176
	de = dd + br
	U = 64 - br
	if uint32(U) <= uint32(T) {
		goto aO
	}
	base.MemoryCopy(m, de, S, T)
aP:
	aE = int32(uint32(aE) >> 1)
	goto aK
an:
	o = P
	goto ao
k:
	goto aq
y:
	if 64 <= uint32(R) {
		goto aQ
	}
	da = bo
	bp = R
aR:
	if bp == 0 {
		goto k
	}
	base.MemoryCopy(m, b+176, da, bp)
	goto k
ap:
	if Q == 0 {
		goto aS
	}
	base.MemoryCopy(m, c9, aD, Q)
aS:
	m.StepsLeft = c - 1
	fs = Fn2987(m, u, c8, 64)
	a = m.M
	c = m.StepsLeft
	bo = aD + Q
	R = o - Q
	goto y
aQ:
	m.StepsLeft = c - 1
	ft = Fn2987(m, u, bo, R&-64)
	a = m.M
	c = m.StepsLeft
	da = ft
	bp = R & 63
	goto aR
aL:
	fx = 0
	fy = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(fy)
	fz = int32(*(*uint16)(unsafe.Add(a, _consts[61])))
	*(*uint16)(unsafe.Add(a, _consts[62])) = uint16(fz)
	aF = 11246611
	if e+1 != 0 {
		goto aT
	}
	dD = g
aU:
	m.StepsLeft = c - 1
	fC = Fn7221(m, dD)
	a = m.M
	c = m.StepsLeft
	dE = 11246603
	dF = 11246604
aV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dG = 4
	dH = dE + dG
	bA = dF + dG
	dI = *(*int32)(unsafe.Add(a, uint32(bA)))
	dJ = -2139062144
	if (16843008-dI|dI)&dJ == dJ {
		dE = dH
		dF = bA
		goto aV
	}
	dK = dH
	bB = bA
aW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dL = 1
	dM = dK + dL
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if fD != 0 {
		dK = dM
		bB = bB + dL
		goto aW
	}
	fE = 36
	*(*uint16)(unsafe.Add(a, uint32(dM-11246608)+uint32(_consts[62]))) = uint16(fE)
	i = b + 304
	f = b + 152
	ag = b + 176
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	dO = 63
	bC = dN & dO
	fF = 128
	*(*uint8)(unsafe.Add(a, uint32(ag+bC))) = uint8(fF)
	dP = bC + 1
	aM = bC ^ dO
	if uint32(aM) <= 7 {
		goto aX
	}
	dS = dN
	dT = aM
	dU = dP
aY:
	dV = dT + -8
	if dV == 0 {
		goto aZ
	}
	base.MemoryFill(m, ag+dU, int32(0), dV)
aZ:
	dW = dS << 3
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = dW
	*(*int32)(unsafe.Add(a, uint32(f))) = dW
	fI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = fI
	m.StepsLeft = c - 1
	fJ = Fn2987(m, f, ag, 64)
	a = m.M
	c = m.StepsLeft
	fK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(fK)
	fL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = 8
	fM = int32(uint32(fL) >> (uint(aN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(fM)
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(fN)
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(fO)
	fP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(fP)
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fR = int32(uint32(fQ) >> (uint(aN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(fR)
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(f)+14)))
	*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(fS)
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(fT)
	fU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(fU)
	fV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fW = int32(uint32(fV) >> (uint(aN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(i)+9)) = uint8(fW)
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(f)+18)))
	*(*uint8)(unsafe.Add(a, uint32(i)+10)) = uint8(fX)
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	*(*uint8)(unsafe.Add(a, uint32(i)+11)) = uint8(fY)
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(fZ)
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	f1 = int32(uint32(f0) >> (uint(aN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(f1)
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(f2)
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(f3)
	m.StepsLeft = c - 1
	Fn7205(m, f, 152)
	a = m.M
	c = m.StepsLeft
	ah = 0
a0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ah == 1000 {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	dX = ah & 1
	if dX == 0 {
		goto a2
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	dY = (bD + d) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = dY
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f4 + base.B2i32(uint32(dY) < uint32(bD)) + int32(uint32(d)>>29)
	bE = bD & 63
	if bE == 0 {
		bF = l0
		aj = d
		goto B
	}
	dZ = b + 24
	d0 = dZ + bE
	ai = 64 - bE
	if uint32(ai) <= uint32(d) {
		goto a3
	}
	if d == 0 {
		goto l
	}
	base.MemoryCopy(m, d0, l0, d)
C:
	d7 = ah & 65535
	ga = base.I32_rem_u_s(d7, int32(3))
	if ga == 0 {
		goto D
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	d8 = (bL + e) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = d8
	gb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gb + base.B2i32(uint32(d8) < uint32(bL)) + int32(uint32(e)>>29)
	bM = bL & 63
	if bM == 0 {
		bN = g
		ao = e
		goto E
	}
	d9 = b + 24
	ea = d9 + bM
	an = 64 - bM
	if uint32(an) <= uint32(e) {
		goto a4
	}
	if e == 0 {
		goto m
	}
	base.MemoryCopy(m, ea, g, e)
D:
	ge = base.I32_rem_u_s(d7, int32(7))
	if ge == 0 {
		goto F
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	ec = (bP + d) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = ec
	gf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gf + base.B2i32(uint32(ec) < uint32(bP)) + int32(uint32(d)>>29)
	bQ = bP & 63
	if bQ == 0 {
		bR = l0
		aq = d
		goto G
	}
	ed = b + 24
	ee = ed + bQ
	ap = 64 - bQ
	if uint32(ap) <= uint32(d) {
		goto a5
	}
	if d == 0 {
		goto n
	}
	base.MemoryCopy(m, ee, l0, d)
F:
	if dX == 0 {
		goto a6
	}
	aP = b + 304
	ar = 16
	eg = 0
	bT = *(*int32)(unsafe.Add(a, uint32(b)))
	eh = (bT + ar) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = eh
	gi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gi + base.B2i32(uint32(eh) < uint32(bT)) + eg
	bU = bT & 63
	if bU == eg {
		bV = aP
		at = ar
		goto H
	}
	ei = b + 24
	ej = ei + bU
	as = 64 - bU
	if uint32(as) <= uint32(ar) {
		goto a7
	}
	base.MemoryCopy(m, ej, aP, ar)
I:
	ep = 1
	j = b + 304
	aw = b + 24
	eq = *(*int32)(unsafe.Add(a, uint32(b)))
	er = 63
	b1 = eq & er
	gp = 128
	*(*uint8)(unsafe.Add(a, uint32(aw+b1))) = uint8(gp)
	es = b1 + ep
	aQ = b1 ^ er
	if uint32(aQ) <= 7 {
		goto a8
	}
	ev = eq
	ew = aQ
	ex = es
a9:
	ey = ew + -8
	if ey == 0 {
		goto ba
	}
	base.MemoryFill(m, aw+ex, int32(0), ey)
ba:
	ez = ev << 3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ez
	*(*int32)(unsafe.Add(a, uint32(b))) = ez
	gs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gs
	m.StepsLeft = c - 1
	gt = Fn2987(m, b, aw, 64)
	a = m.M
	c = m.StepsLeft
	gu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(gu)
	gv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aR = 8
	gw = int32(uint32(gv) >> (uint(aR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(gw)
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(gx)
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(gy)
	gz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(gz)
	gA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gB = int32(uint32(gA) >> (uint(aR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+5)) = uint8(gB)
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	*(*uint8)(unsafe.Add(a, uint32(j)+6)) = uint8(gC)
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(j)+7)) = uint8(gD)
	gE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(gE)
	gF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gG = int32(uint32(gF) >> (uint(aR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+9)) = uint8(gG)
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	*(*uint8)(unsafe.Add(a, uint32(j)+10)) = uint8(gH)
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	*(*uint8)(unsafe.Add(a, uint32(j)+11)) = uint8(gI)
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(gJ)
	gK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gL = int32(uint32(gK) >> (uint(aR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+13)) = uint8(gL)
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(gM)
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(gN)
	m.StepsLeft = c - 1
	Fn7205(m, b, 152)
	a = m.M
	c = m.StepsLeft
	ah = ah + ep
	goto a0
aM:
	S = b + 304
	goto aN
J:
	goto aP
A:
	if 64 <= uint32(V) {
		goto bb
	}
	df = bs
	bt = V
bc:
	if bt == 0 {
		goto J
	}
	base.MemoryCopy(m, b+176, df, bt)
	goto J
aO:
	if U == 0 {
		goto bd
	}
	base.MemoryCopy(m, de, S, U)
bd:
	m.StepsLeft = c - 1
	fv = Fn2987(m, v, dd, 64)
	a = m.M
	c = m.StepsLeft
	bs = S + U
	V = T - U
	goto A
bb:
	m.StepsLeft = c - 1
	fw = Fn2987(m, v, bs, V&-64)
	a = m.M
	c = m.StepsLeft
	df = fw
	bt = V & 63
	goto bc
aT:
	eA = 0
	W = e + eA
	if (g^aF)&3 == eA {
		goto be
	}
	ad = aF
	ae = g
	af = W
o:
	if af == 0 {
		aK = ad
		aL = ae
		goto p
	}
	w = ad
	x = ae
	y = af
d:
	aI = w
	aJ = x
	dx = y
bf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(dy)
	if dy == 0 {
		aK = aI
		aL = aJ
		goto p
	}
	dz = 1
	dA = aI + dz
	dB = aJ + dz
	dC = dx + -1
	if dC != 0 {
		aI = dA
		aJ = dB
		dx = dC
		goto bf
	}
	aK = dA
	aL = dB
p:
	fB = 0
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(fB)
	dD = aL
	goto aU
be:
	dg = 0
	if g&3 == dg {
		goto K
	}
	if W == 0 {
		goto K
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(dh)
	if dh != 0 {
		goto bg
	}
	w = aF
	x = g
	y = W
	goto d
a:
	if p == 0 {
		aK = l
		aL = k
		goto p
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if fA == 0 {
		ad = l
		ae = k
		af = n
		goto o
	}
	if uint32(n) < 4 {
		ad = l
		ae = k
		af = n
		goto o
	}
	aG = l
	aH = k
	bx = n
bh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	by = *(*int32)(unsafe.Add(a, uint32(aH)))
	dt = -2139062144
	if (16843008-by|by)&dt != dt {
		w = aG
		x = aH
		y = bx
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = by
	du = 4
	dv = aG + du
	dw = aH + du
	bz = bx + -4
	if 3 < uint32(bz) {
		aG = dv
		aH = dw
		bx = bz
		goto bh
	}
	ad = dv
	ae = dw
	af = bz
	goto o
K:
	l = aF
	k = g
	n = W
	p = base.B2i32(W != dg)
	goto a
bg:
	bu = 11246612
	X = e + -1
	di = 0
	dj = base.B2i32(X != di)
	Y = g + 1
	if Y&3 == di {
		l = bu
		k = Y
		n = X
		p = dj
		goto a
	}
	if X == 0 {
		l = bu
		k = Y
		n = X
		p = dj
		goto a
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(dk)
	if dk == 0 {
		w = bu
		x = Y
		y = X
		goto d
	}
	bv = 11246613
	Z = e + -2
	dl = 0
	dm = base.B2i32(Z != dl)
	aa = g + 2
	if aa&3 == dl {
		l = bv
		k = aa
		n = Z
		p = dm
		goto a
	}
	if Z == 0 {
		l = bv
		k = aa
		n = Z
		p = dm
		goto a
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(dn)
	if dn == 0 {
		w = bv
		x = aa
		y = Z
		goto d
	}
	do = 3
	bw = 11246614
	ab = e + -3
	dp = 0
	dq = base.B2i32(ab != dp)
	ac = g + do
	if ac&do == dp {
		l = bw
		k = ac
		n = ab
		p = dq
		goto a
	}
	if ab == 0 {
		l = bw
		k = ac
		n = ab
		p = dq
		goto a
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(dr)
	if dr == 0 {
		w = bw
		x = ac
		y = ab
		goto d
	}
	ds = e + -4
	l = 11246615
	k = g + 4
	n = ds
	p = base.B2i32(ds != 0)
	goto a
aX:
	dQ = 0
	if aM == dQ {
		goto bi
	}
	base.MemoryFill(m, ag+dP, int32(0), aM)
bi:
	dR = 64
	m.StepsLeft = c - 1
	fG = Fn2987(m, f, ag, dR)
	a = m.M
	c = m.StepsLeft
	fH = *(*int32)(unsafe.Add(a, uint32(f)))
	dS = fH
	dT = dR
	dU = dQ
	goto aY
a1:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+310)))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+316)))
	b2 = e + 11246612
	b3 = gO<<8 | gP<<16 | gQ
	b4 = 4
bj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if b4 < 1 {
		goto bk
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(b3&63)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(gR)
	b2 = b2 + 1
	b3 = int32(uint32(b3) >> 6)
	b4 = b4 + -1
	goto bj
a2:
	aO = b + 304
	ak = 16
	d2 = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	d3 = (bH + ak) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = d3
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f7 + base.B2i32(uint32(d3) < uint32(bH)) + d2
	bI = bH & 63
	if bI == d2 {
		bJ = aO
		am = ak
		goto L
	}
	d4 = b + 24
	d5 = d4 + bI
	al = 64 - bI
	if uint32(al) <= uint32(ak) {
		goto bl
	}
	base.MemoryCopy(m, d5, aO, ak)
bm:
	goto C
l:
	goto C
B:
	if 64 <= uint32(aj) {
		goto bn
	}
	d1 = bF
	bG = aj
bo:
	if bG == 0 {
		goto l
	}
	base.MemoryCopy(m, b+24, d1, bG)
	goto l
a3:
	if ai == 0 {
		goto bp
	}
	base.MemoryCopy(m, d0, l0, ai)
bp:
	m.StepsLeft = c - 1
	f5 = Fn2987(m, b, dZ, 64)
	a = m.M
	c = m.StepsLeft
	bF = l0 + ai
	aj = d - ai
	goto B
bn:
	m.StepsLeft = c - 1
	f6 = Fn2987(m, b, bF, aj&-64)
	a = m.M
	c = m.StepsLeft
	d1 = f6
	bG = aj & 63
	goto bo
M:
	goto bm
L:
	if 64 <= uint32(am) {
		goto bq
	}
	d6 = bJ
	bK = am
br:
	if bK == 0 {
		goto M
	}
	base.MemoryCopy(m, b+24, d6, bK)
	goto M
bl:
	if al == 0 {
		goto bs
	}
	base.MemoryCopy(m, d5, aO, al)
bs:
	m.StepsLeft = c - 1
	f8 = Fn2987(m, b, d4, 64)
	a = m.M
	c = m.StepsLeft
	bJ = aO + al
	am = ak - al
	goto L
bq:
	m.StepsLeft = c - 1
	f9 = Fn2987(m, b, bJ, am&-64)
	a = m.M
	c = m.StepsLeft
	d6 = f9
	bK = am & 63
	goto br
m:
	goto D
E:
	if 64 <= uint32(ao) {
		goto bt
	}
	eb = bN
	bO = ao
bu:
	if bO == 0 {
		goto m
	}
	base.MemoryCopy(m, b+24, eb, bO)
	goto m
a4:
	if an == 0 {
		goto bv
	}
	base.MemoryCopy(m, ea, g, an)
bv:
	m.StepsLeft = c - 1
	gc = Fn2987(m, b, d9, 64)
	a = m.M
	c = m.StepsLeft
	bN = g + an
	ao = e - an
	goto E
bt:
	m.StepsLeft = c - 1
	gd = Fn2987(m, b, bN, ao&-64)
	a = m.M
	c = m.StepsLeft
	eb = gd
	bO = ao & 63
	goto bu
n:
	goto F
G:
	if 64 <= uint32(aq) {
		goto bw
	}
	ef = bR
	bS = aq
bx:
	if bS == 0 {
		goto n
	}
	base.MemoryCopy(m, b+24, ef, bS)
	goto n
a5:
	if ap == 0 {
		goto by
	}
	base.MemoryCopy(m, ee, l0, ap)
by:
	m.StepsLeft = c - 1
	gg = Fn2987(m, b, ed, 64)
	a = m.M
	c = m.StepsLeft
	bR = l0 + ap
	aq = d - ap
	goto G
bw:
	m.StepsLeft = c - 1
	gh = Fn2987(m, b, bR, aq&-64)
	a = m.M
	c = m.StepsLeft
	ef = gh
	bS = aq & 63
	goto bx
a6:
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	el = (bX + d) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = el
	gl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gl + base.B2i32(uint32(el) < uint32(bX)) + int32(uint32(d)>>29)
	bY = bX & 63
	if bY == 0 {
		bZ = l0
		av = d
		goto N
	}
	em = b + 24
	en = em + bY
	au = 64 - bY
	if uint32(au) <= uint32(d) {
		goto bz
	}
	if d == 0 {
		goto q
	}
	base.MemoryCopy(m, en, l0, d)
bA:
	goto I
O:
	goto I
H:
	if 64 <= uint32(at) {
		goto bB
	}
	ek = bV
	bW = at
bC:
	if bW == 0 {
		goto O
	}
	base.MemoryCopy(m, b+24, ek, bW)
	goto O
a7:
	if as == 0 {
		goto bD
	}
	base.MemoryCopy(m, ej, aP, as)
bD:
	m.StepsLeft = c - 1
	gj = Fn2987(m, b, ei, 64)
	a = m.M
	c = m.StepsLeft
	bV = aP + as
	at = ar - as
	goto H
bB:
	m.StepsLeft = c - 1
	gk = Fn2987(m, b, bV, at&-64)
	a = m.M
	c = m.StepsLeft
	ek = gk
	bW = at & 63
	goto bC
q:
	goto bA
N:
	if 64 <= uint32(av) {
		goto bE
	}
	eo = bZ
	b0 = av
bF:
	if b0 == 0 {
		goto q
	}
	base.MemoryCopy(m, b+24, eo, b0)
	goto q
bz:
	if au == 0 {
		goto bG
	}
	base.MemoryCopy(m, en, l0, au)
bG:
	m.StepsLeft = c - 1
	gm = Fn2987(m, b, em, 64)
	a = m.M
	c = m.StepsLeft
	bZ = l0 + au
	av = d - au
	goto N
bE:
	m.StepsLeft = c - 1
	gn = Fn2987(m, b, bZ, av&-64)
	a = m.M
	c = m.StepsLeft
	eo = gn
	b0 = av & 63
	goto bF
a8:
	et = 0
	if aQ == et {
		goto bH
	}
	base.MemoryFill(m, aw+es, int32(0), aQ)
bH:
	eu = 64
	m.StepsLeft = c - 1
	gq = Fn2987(m, b, aw, eu)
	a = m.M
	c = m.StepsLeft
	gr = *(*int32)(unsafe.Add(a, uint32(b)))
	ev = gr
	ew = eu
	ex = et
	goto a9
bk:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+311)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+305)))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+317)))
	b5 = e + 11246616
	b6 = gS<<8 | gT<<16 | gU
	b7 = 4
bI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(b7 < 1) {
		gV = int32(*(*uint8)(unsafe.Add(a, uint32(b6&63)+uint32(_consts[67]))))
		*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(gV)
		b5 = b5 + 1
		b6 = int32(uint32(b6) >> 6)
		b7 = b7 + -1
		goto bI
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+306)))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	b8 = e + 11246620
	b9 = gW<<8 | gX<<16 | gY
	ca = 4
bJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(ca < 1) {
		gZ = int32(*(*uint8)(unsafe.Add(a, uint32(b9&63)+uint32(_consts[67]))))
		*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(gZ)
		b8 = b8 + 1
		b9 = int32(uint32(b9) >> 6)
		ca = ca + -1
		goto bJ
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+313)))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+307)))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+319)))
	cb = e + 11246624
	cc = g0<<8 | g1<<16 | g2
	cd = 4
bK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(cd < 1) {
		g3 = int32(*(*uint8)(unsafe.Add(a, uint32(cc&63)+uint32(_consts[67]))))
		*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(g3)
		cb = cb + 1
		cc = int32(uint32(cc) >> 6)
		cd = cd + -1
		goto bK
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+314)))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+308)))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+309)))
	ce = e + 11246628
	cf = g4<<8 | g5<<16 | g6
	cg = 4
bL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(cg < 1) {
		g7 = int32(*(*uint8)(unsafe.Add(a, uint32(cf&63)+uint32(_consts[67]))))
		*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(g7)
		ce = ce + 1
		cf = int32(uint32(cf) >> 6)
		cg = cg + -1
		goto bL
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+315)))
	ch = e + 11246632
	ci = g8
	cj = 2
bM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(cj < 1) {
		g9 = int32(*(*uint8)(unsafe.Add(a, uint32(ci&63)+uint32(_consts[67]))))
		*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(g9)
		ch = ch + 1
		ci = int32(uint32(ci) >> 6)
		cj = cj + -1
		goto bM
	}
bN:
	ha = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[68]))) = uint8(ha)
	*(*int32)(unsafe.Add(a, _consts[69])) = e + 11246634
	base.MemoryFill(m, b+304, int32(0), int32(16))
	m.G0 = b + 320
	m.StepsLeft = c
	return 11246608
	goto bN
}
func Fn2066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var o, b, k, c, p, q, Q, r, s, R, S, t, u, T, U, v int32
	var V, W, w, x, y, z, X, A, B, Y, Z, aa, C, ab, ac, D int32
	var E, ad, F, G, ae, af, f, l, H, ag, e, i, j, ah, g, n int32
	var ai, aj, ak, al, I, J, K, L, N, O, am, P, an, ao, ap, d int32
	_ = ai
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = l3
	k = o
	c = 0
i:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	switch k {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+2) {
		goto b
	}
	if b == 8722 {
		goto m
	}
	l = b
n:
	H = l + -65377
	if 62 < uint32(H) {
		e = l
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[70])))
	e = ag
o:
	if 65510 < uint32(e) {
		g = 65535
		goto c
	}
	if 13261 < uint32(e) {
		goto p
	}
	if 939 <= uint32(e+-167) {
		goto q
	}
	i = -334
	j = 11100128
e:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(j+e<<1+i))))
	g = ah
c:
	n = g & 65535
	if n == 65535 {
		goto f
	}
	if k == 2 {
		goto g
	}
	if uint32(l2) < uint32(f+3) {
		goto b
	}
	ai = 0
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(aj)
	ak = int32(*(*uint16)(unsafe.Add(a, _consts[72])))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = al + I
	J = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J
	b = e
	k = J
	c = c + I
	goto i
a:
	m.StepsLeft = h
	return base.I32_extend8_s(d)
f:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap - base.I32_extend8_s(c)
	d = 255
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao - base.I32_extend8_s(c)
	d = 254
	goto a
g:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + K
	L = 94
	N = base.I32_div_u_s(n&65535, L)
	O = 33
	am = N + O
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(am)
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = P + K
	an = n - N*L + O
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(an)
	d = c + 2
	goto a
l:
	if 127 < uint32(b) {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(Z+4) {
		goto b
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aa
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, _consts[74])))
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(ac)
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = D + E
	*(*uint8)(unsafe.Add(a, uint32(D)+3)) = uint8(b)
	d = c + E
	goto a
k:
	if 27 < uint32(b) {
		goto s
	}
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto f
	}
s:
	if 127 < uint32(b) {
		goto t
	}
	if b == 92 {
		goto h
	}
	if b == 126 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + u
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(b)
	d = c + u
	goto a
j:
	if 27 < uint32(b) {
		goto u
	}
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto f
	}
u:
	if !(127 < uint32(b)) {
		p = *(*int32)(unsafe.Add(a, uint32(l1)))
		q = 1
		*(*int32)(unsafe.Add(a, uint32(l1))) = p + q
		*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(b)
		d = c + q
		goto a
	}
	if b == 8254 {
		goto v
	}
	if b != 165 {
		goto d
	}
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(Q+4) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	r = c + 4
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 165 {
		*(*int32)(unsafe.Add(a, uint32(s))) = 1548363803
		R = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = R + 4
		d = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 2118789147
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + 4
	d = r
	goto a
t:
	if b == 8254 {
		goto w
	}
	if b != 165 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + z
	X = 92
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(X)
	d = c + z
	goto a
h:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(T+4) {
		goto b
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(V)
	W = int32(*(*uint16)(unsafe.Add(a, _consts[74])))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(W)
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w + x
	*(*uint8)(unsafe.Add(a, uint32(w)+3)) = uint8(b)
	d = c + x
	goto a
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + B
	Y = 126
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(Y)
	d = c + B
	goto a
r:
	if b == 8254 {
		goto x
	}
	if b != 165 {
		goto d
	}
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(ad+4) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	F = c + 4
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 165 {
		*(*int32)(unsafe.Add(a, uint32(G))) = 1548363803
		ae = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = ae + 4
		d = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 2118789147
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = af + 4
	d = F
	goto a
m:
	l = 65293
	goto n
p:
	if uint32(e) < 19968 {
		g = 65535
		goto c
	}
	if 40865 <= uint32(e) {
		goto y
	}
	i = -39936
	j = 11112128
	goto e
q:
	if uint32(e) <= 8207 {
		g = 65535
		goto c
	}
	i = -16416
	j = 11102016
	goto e
y:
	if uint32(e) < 63785 {
		g = 65535
		goto c
	}
	if e == 65510 {
		g = 65535
		goto c
	}
	i = -127570
	j = 11153936
	goto e
	goto g
}
func Fn2354(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aA, c, n, W, aB, F, G, aC, aD, X, aE, aF, o, H, aG int32
	var Y, I, aH, aI, Z, aJ, aK, r, aa, aL, f, aM, s, aN, ab, ac int32
	var J, K, ad, ae, aO, aP, af, t, ag, u, ah, aQ, ai, aR, aj, aS int32
	var ak, g, h, i, j, k, aT, l, e, aU, aV, aW, aX, aY, aZ, a0 int32
	var d, L, a1, a2, v, N, a3, al, w, O, P, Q, a4, am, an, ao int32
	var x, R, y, S, a5, a6, a7, ap, aq, z, A, a8, B, T, ar, as int32
	var a9, C, p, ba, at, au, U, V, av, aw, bb, bc, ax, D, ay, E int32
	var az, bd, be, bf, bg, bh, bi int32
	q = 0
	aA = m.G0
	c = aA - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n) < 5 {
		goto k
	}
	W = 0
	m.StepsLeft = b - 1
	Fn3420(m, W, 4)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	F = 0
	g = F
	h = W
	i = 1
	j = F
	k = F
c:
	m.StepsLeft = b - 1
	Fn3421(m, i, k, g, j, h)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aW = Fn3387(m, l0, l1, aU, aV, l)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == -1 {
		goto d
	}
	if e != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10170688
	aY = *(*int32)(unsafe.Add(a, _consts[75]))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn3556(m, aY, aZ, 8416593, 6, c+8)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto d
h:
	l = r
	e = o
	goto b
k:
	if n != 0 {
		goto m
	}
	l = q
	e = 0
	goto b
a:
	m.StepsLeft = b
	return
m:
	G = l0 + 48
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aC != 6 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
o:
	if n == 1 {
		l = q
		e = 0
		goto b
	}
	o = l0 + 64
	H = 9
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aG == 7 {
		goto p
	}
	g = 0
	h = o
	i = H
	j = 6
	k = 2
	goto c
n:
	X = 1
	m.StepsLeft = b - 1
	aE = Fn3453(m, G, c+28, X)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto o
	}
	g = 0
	h = G
	i = 9
	j = 4
	k = X
	goto c
p:
	Y = 0
	if uint32(n) < 3 {
		l = Y
		e = o
		goto b
	}
	I = l0 + 80
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aH != 4 {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aI
r:
	if n != 4 {
		l = Y
		e = o
		goto b
	}
	r = l0 + 96
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aa != 8 {
		ai = aa
		goto s
	}
	aL = 0
	f = *(*int32)(unsafe.Add(a, _consts[43]))
	if f == aL {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if s == f {
		goto h
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aN&1 == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)+268))
	if ab != 0 {
		goto u
	}
	ah = 0
v:
	if ah != 0 {
		goto h
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	ai = aQ
s:
	if ai&255 == 1 {
		l = 0
		e = o
		goto b
	}
	aR = 0
	aj = *(*int32)(unsafe.Add(a, _consts[43]))
	if aj != 0 {
		goto w
	}
	g = aR
	h = r
	i = H
	j = 19
	k = 4
	goto c
q:
	Z = 3
	m.StepsLeft = b - 1
	aJ = Fn3446(m, I, c+24, Z)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto r
	}
	g = 0
	h = I
	i = H
	j = 0
	k = Z
	goto c
e:
	ah = u
	goto v
t:
	af = s
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ag = base.B2i32(t == f)
	if t == f {
		u = ag
		goto e
	}
	if t != 0 {
		af = t
		goto x
	}
	u = ag
	goto e
u:
	ac = ab + 1
	J = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = ac + -1
	ad = 0
	ae = base.B2i32(K != ad)
	if K == ad {
		u = ae
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)+284))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+J)))
	if aP != f {
		ac = K
		J = J + 4
		goto y
	}
	u = ae
	goto e
w:
	aS = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = 4
	g = aS + 16
	h = r
	i = ak
	j = 0
	k = ak
	goto c
l:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if L != 0 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	z = a2
	A = a1
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = a8
	T = z
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 0 {
		goto B
	}
	ar = 8
	as = int32(*(*uint8)(unsafe.Add(a, uint32(B+ar))))
	if as == ar {
		goto C
	}
	if as == 0 {
		goto j
	}
f:
	bg = *(*int32)(unsafe.Add(a, _consts[76]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 16
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8431787, c)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto d
z:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v&4 == 0 {
		goto D
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if N == L {
		z = L
		A = v
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = 0
	w = al
	O = a3
	P = N << 4
	Q = al
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P != 0 {
		goto F
	}
	z = N
	A = v
	goto i
D:
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = 0
	R = an * 24
	y = ao + 20
	S = ao
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 0 {
		z = an
		A = v
		goto i
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if a5 == 0 {
		ap = x
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a6 != 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y+-4)))
	if a7 != x {
		goto f
	}
	ap = x + 1
H:
	aq = 24
	x = ap
	R = R + -24
	y = y + aq
	S = S + aq
	goto G
F:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if a4 == 0 {
		am = w
		goto I
	}
	if Q != w {
		goto f
	}
	am = w + 1
I:
	w = am
	O = O + 16
	P = P + -16
	Q = Q + 1
	goto E
B:
	bd = *(*int32)(unsafe.Add(a, _consts[75]))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn3556(m, bd, be, 8416593, 6, e)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto d
j:
	B = B + (A<<1&8 ^ 24)
	T = T + -1
	goto A
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	p = *(*int32)(unsafe.Add(a, _consts[76]))
	if C == p {
		goto j
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ba&1 == 0 {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(C)+268))
	if at != 0 {
		goto K
	}
	az = 0
L:
	if az == 0 {
		goto f
	}
	goto j
g:
	az = E
	goto L
J:
	ax = C
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ay = base.B2i32(D == p)
	if D == p {
		E = ay
		goto g
	}
	if D != 0 {
		ax = D
		goto M
	}
	E = ay
	goto g
K:
	au = at + 1
	U = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = au + -1
	av = 0
	aw = base.B2i32(V != av)
	if V == av {
		E = aw
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)+284))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+U)))
	if bc != p {
		au = V
		U = U + 4
		goto N
	}
	E = aw
	goto g
}
func Fn2451(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a4, c, x, P, Q, a5, R, y, a6, S, a7, a8, a9, e, ba int32
	var T, g, bb, o, bc, p, bd, q, be, z, h, U, V, W, X, A int32
	var Y, Z, aa, B, ab, ac, bf, l, ad, ae, C, D, bg, bh, af, ag int32
	var ah, bi, bj, r, E, bk, bl, ai, aj, ak, bm, bn, i, n, al, am int32
	var an, bo, j, d, ao, s, bp, ap, F, k, G, H, t, I, bq, br int32
	var aq, ar, as, at, u, v, bs, bt, bu, bv, bw, bx, au, by, bz, av int32
	var bA, aw, ax, bB, bC, bD, bE, J, ay, az, bF, bG, bH, aA, aB, bI int32
	var bJ, bK, aC, bL, K, aD, bM, L, N, bN, aE, aF, aG, aH, aI, bO int32
	var bP, bQ, bR, bS, bT, bU, f, aJ, aK, aL, bV, aM, bW, aN, bX, aO int32
	var aP, aQ, aR, aS, bY, bZ, b0, b1, O, b2, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, b3 int32
	var a2, b4, b5, a3, b6, b7 int64
	_, _, _, _, _ = bC, bM, bN, bS, bX
	w = 0
	a4 = m.G0
	c = a4 - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = -4
	if uint32(P) < uint32(x+P) {
		goto q
	}
	Q = 1
	m.StepsLeft = b - 1
	Fn3420(m, Q, 3)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	R = 0
	aY = Q
	aZ = w
	a0 = R
	a1 = R
r:
	m.StepsLeft = b - 1
	Fn3421(m, aY, aZ, 0, a0, a1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
q:
	y = l0 + 48
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a6 != 6 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	e = S
t:
	if e != 0 {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, 12))
	ae = ba
v:
	C = 1
	if x == C {
		i = C
		n = C
		goto e
	}
	D = l0 + 64
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch bg + -1 {
	case 0:
		af = 0
		ag = 1
		goto g
	default:
	case 3:
		goto w
	}
	ah = 2
	m.StepsLeft = b - 1
	bi = Fn3446(m, D, c+44, ah)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		aT = ah
		aU = D
		goto h
	}
	r = 0
x:
	if x == 3 {
		goto y
	}
	i = 1
	n = r
e:
	if ae != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
a:
	m.StepsLeft = b
	return
i:
	aY = 9
	aZ = aV
	a0 = aW
	a1 = aX
	goto r
j:
	aV = 1
	aW = 16
	aX = y
	goto i
s:
	m.StepsLeft = b - 1
	a7 = Fn3453(m, y, c+24, 1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = a9
	goto t
u:
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = e + 16
	if g&3 == 0 {
		h = g
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bb != 0 {
		goto A
	}
	ad = g - g
B:
	if T == ad {
		ae = T
		goto v
	}
	goto j
d:
	ad = l - g
	goto B
c:
	U = h + -5
	V = h + -4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 4
	X = U + W
	A = V + W
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	Z = -2139062144
	if (16843008-Y|Y)&Z == Z {
		U = X
		V = A
		goto C
	}
	aa = X
	B = A
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 1
	ac = aa + ab
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bf != 0 {
		aa = ac
		B = B + ab
		goto D
	}
	l = ac
	goto d
A:
	o = e + 17
	if o&3 == 0 {
		h = o
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bc == 0 {
		l = o
		goto d
	}
	p = e + 18
	if p&3 == 0 {
		h = p
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bd == 0 {
		l = p
		goto d
	}
	q = e + 19
	if q&3 == 0 {
		h = q
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if be == 0 {
		l = q
		goto d
	}
	z = e + 20
	if z&3 != 0 {
		l = z
		goto d
	}
	h = z
	goto c
h:
	aV = aT
	aW = 1
	aX = aU
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = af
	r = ag
	goto x
w:
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	af = bh
	ag = 0
	goto g
y:
	E = l0 + 80
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch bk + -1 {
	case 0:
		ai = 1
		aj = 0
		goto k
	default:
	case 3:
		goto E
	}
	ak = 3
	m.StepsLeft = b - 1
	bm = Fn3446(m, E, c+40, ak)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		aT = ak
		aU = E
		goto h
	}
	i = 0
	n = r
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aj
	i = ai
	n = r
	goto e
E:
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	ai = 0
	aj = bl
	goto k
z:
	al = n & i
	if al != 0 {
		j = 0
		goto l
	}
	am = 1
	an = n ^ am
	if i&an != am {
		goto F
	}
	a2 = int64(*(*int32)(unsafe.Add(a, uint32(c)+44)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a2
	j = c + 24
l:
	d = e + 16
	ao = 0
	m.StepsLeft = b - 1
	s = Fn2961(m, d, ao, ao)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if s != 11157616 {
		goto G
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if ap == 0 {
		at = d
		goto H
	}
	F = 8556297
	k = d
	G = 6
	H = ap
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = H & 255
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I == 0 {
		u = k
		v = t
		goto f
	}
	if G == 0 {
		u = k
		v = t
		goto f
	}
	if H&255 == I {
		goto J
	}
	m.StepsLeft = b - 1
	bq = Fn7086(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	br = Fn7086(m, I)
	a = m.M
	b = m.StepsLeft
	if bq != br {
		u = k
		v = t
		goto f
	}
J:
	aq = 1
	ar = k + aq
	as = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if as != 0 {
		F = F + aq
		k = ar
		G = G + -1
		H = as
		goto I
	}
	at = ar
H:
	u = at
	v = 0
f:
	m.StepsLeft = b - 1
	bs = Fn7086(m, v)
	a = m.M
	b = m.StepsLeft
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	m.StepsLeft = b - 1
	bu = Fn7086(m, bt)
	a = m.M
	b = m.StepsLeft
	if bs-bu == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	bv = Fn2813(m, d)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
F:
	if i|an != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8443152, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
L:
	b4 = int64(*(*int32)(unsafe.Add(a, uint32(c)+44)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b4
	b5 = int64(*(*int32)(unsafe.Add(a, uint32(c)+40)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b5
	j = c + 24
	goto l
K:
	bE = m.G0
	J = bE - 16
	m.G0 = J
	m.StepsLeft = b - 1
	ay = Fn7001(m, d, J+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	az = -1
	if ay != az {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 44
	aA = az
N:
	m.G0 = J + 16
	if aA == 0 {
		goto n
	}
	aB = 8396230
	bI = int32(*(*int8)(unsafe.Add(a, _consts[79])))
	m.StepsLeft = b - 1
	bJ = Fn7206(m, 8515888, bI, 4)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		goto O
	}
	bK = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = 28
	N = bK
P:
	if N != 0 {
		goto Q
	}
	bN = 0
	aE = *(*int32)(unsafe.Add(a, _consts[78]))
	aF = *(*int32)(unsafe.Add(a, _consts[80]))
	if aF != 0 {
		aH = aF
		goto R
	}
	aG = 28034768
	*(*int32)(unsafe.Add(a, _consts[80])) = aG
	aH = aG
R:
	if 76 < uint32(aE) {
		goto S
	}
	aI = aE
T:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[81]))))
	bP = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	m.StepsLeft = b - 1
	bQ = Fn7088(m, bO+10414028, bP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8431915, c+16)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	if al != 0 {
		goto U
	}
	av = 0
	m.StepsLeft = b - 1
	Fn6840(m, av, 2, 8462616, av)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	au = *(*int32)(unsafe.Add(a, uint32(bx)+40))
	if au == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	by = m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, s, d, 1, j, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
G:
	if s == 0 {
		goto o
	}
	goto m
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
U:
	aw = 0
	m.StepsLeft = b - 1
	ax = Fn2969(m, d, 8515520, 8, aw, aw)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if ax == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	bC = Fn2924(m, ax, 3)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	bU = m.G0
	f = bU - 48
	m.G0 = f
	m.StepsLeft = b - 1
	aJ = Fn7001(m, d, f+44, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	aK = -1
	if aJ != aK {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 44
	aN = aK
Y:
	m.G0 = f + 48
	if aN != -1 {
		goto Z
	}
	bX = 0
	aO = *(*int32)(unsafe.Add(a, _consts[78]))
	aP = *(*int32)(unsafe.Add(a, _consts[80]))
	if aP != 0 {
		aR = aP
		goto aa
	}
	aQ = 28034768
	*(*int32)(unsafe.Add(a, _consts[80])) = aQ
	aR = aQ
aa:
	if 76 < uint32(aO) {
		goto ab
	}
	aS = aO
ac:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1)+uint32(_consts[81]))))
	bZ = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	m.StepsLeft = b - 1
	b0 = Fn7088(m, bY+10414028, bZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8434496, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
M:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	bH = Fn6991(m, ay, bG, 0, bF)
	a = m.M
	b = m.StepsLeft
	aA = bH
	goto N
Q:
	m.StepsLeft = b - 1
	bS = Fn7156(m, N)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto n
O:
	aC = 0
	m.StepsLeft = b - 1
	bL = Fn7161(m, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	K = Fn7009(m, d, bL)
	a = m.M
	b = m.StepsLeft
	if K < aC {
		L = aC
		goto p
	}
	m.StepsLeft = b - 1
	aD = Fn7144(m, K, aB)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		L = aD
		goto p
	}
	m.StepsLeft = b - 1
	bM = Fn6946(m, K)
	a = m.M
	b = m.StepsLeft
	L = 0
p:
	N = L
	goto P
S:
	aI = 0
	goto T
Z:
	O = 0
	m.StepsLeft = b - 1
	Fn2447(m, O, O, O)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
X:
	aL = 0
	bV = *(*int32)(unsafe.Add(a, _consts[82]))
	if j == aL {
		aM = aL
		goto ad
	}
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = a3
	b6 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = b7
	aM = f + 8
ad:
	m.StepsLeft = b - 1
	bW = Fn6993(m, aJ, bV, aM, 0)
	a = m.M
	b = m.StepsLeft
	aN = bW
	goto Y
ab:
	aS = 0
	goto ac
}
func Fn2580(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ah, c, i, G, H, ai, I, u, aj, J, K, ak, al, L, N int32
	var am, v, j, p, w, O, an, ao, ap, aq, P, Q, R, S, T, U int32
	var V, x, y, z, A, ar, as, at, au, f, g, av, W, X, aw, q int32
	var B, C, r, k, ax, Y, ay, az, aA, Z, h, D, E, F, aa, l int32
	var aB, aC, aD, aE, aF, aG, ab, s, aH, d, ac, aI, n, aJ, aK, aL int32
	var aM, aN, aO, e, o, aP, aQ, aR, aS, ad, aT, ae, aU, aV, af, aW int32
	var aX, aY, ag, aZ, a0, a1, a2 int32
	_, _, _, _ = ay, aC, aL, aQ
	t = 0
	ah = m.G0
	c = ah - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = -6
	if uint32(G) < uint32(i+G) {
		goto o
	}
	H = 1
	m.StepsLeft = b - 1
	Fn3420(m, H, 5)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	I = 0
	x = t
	y = H
	z = I
	A = I
f:
	m.StepsLeft = b - 1
	Fn3421(m, y, A, 0, x, z)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	aa = N + 16
	if h == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if aB == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aC = Fn3547(m, l)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
h:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = 0
	m.StepsLeft = b - 1
	s = Fn698(m, aa, am, 8, aG|1, ab, ab, E, c+16, c+24)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if d != 0 {
		goto r
	}
	ac = 8439109
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8559859, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if aJ == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aL = Fn3545(m, n, aK)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h == 0 {
		goto j
	}
	if e == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aP == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	aQ = Fn3548(m, o, e)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
k:
	k = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ax == 0 {
		goto v
	}
	Y = 0
	m.StepsLeft = b - 1
	ay = Fn3545(m, k, Y)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	h = B
	D = Y
	E = C
	F = r
	goto d
c:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if av&16 != 0 {
		q = v
		goto l
	}
	W = *(*int32)(unsafe.Add(a, _consts[83]))
	if W != 0 {
		q = W
		goto l
	}
	m.StepsLeft = b - 1
	X = Fn2973(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = X
	q = X
l:
	if g != 0 {
		B = f
		C = q
		r = g
		goto k
	}
	h = f
	D = 1
	E = q
	F = 0
	goto d
w:
	as = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	at = Fn4848(m, T, 8398149, as)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	B = p
	C = at
	r = j
	goto k
o:
	u = l0 + 48
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj != 6 {
		goto x
	}
	L = u
y:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	am = *(*int32)(unsafe.Add(a, uint32(N)+12))
	v = 0
	if i == 1 {
		f = v
		g = v
		goto c
	}
	j = l0 + 64
	if 3 <= uint32(i) {
		goto z
	}
	f = 0
	g = j
	goto c
a:
	m.StepsLeft = b
	return
m:
	S = 5
	if i != S {
		f = p
		g = j
		goto c
	}
	T = l0 + 112
	U = 9
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if V == U {
		goto w
	}
	if V == 1 {
		f = p
		g = j
		goto c
	}
	x = 15
	y = U
	z = T
	A = S
	goto f
n:
	x = P
	y = 9
	z = Q
	A = R
	goto f
x:
	J = c + 28
	K = 1
	m.StepsLeft = b - 1
	ak = Fn3453(m, u, J, K)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		L = J
		goto y
	}
	P = 4
	Q = u
	R = K
	goto n
z:
	p = l0 + 80
	if i == 3 {
		f = p
		g = j
		goto c
	}
	w = l0 + 96
	O = 4
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if an == O {
		ao = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = ao
		goto m
	}
	m.StepsLeft = b - 1
	ap = Fn3446(m, w, c+20, 4)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto m
	}
	P = 0
	Q = w
	R = O
	goto n
v:
	m.StepsLeft = b - 1
	Fn5096(m, k+8)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 4
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Z
	h = B
	D = Z
	E = C
	F = r
	goto d
p:
	m.StepsLeft = b - 1
	Fn5096(m, l+8)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 6
	aF = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aF
	goto h
q:
	if d == 0 {
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aX&64 != 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = a0
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+56)))
	a2 = a1 | 16
	*(*uint16)(unsafe.Add(a, uint32(s)+56)) = uint16(a2)
	goto g
r:
	ac = d + 16
	goto s
t:
	m.StepsLeft = b - 1
	Fn5096(m, n+8)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 4
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aO
	goto i
j:
	if e == 0 {
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aU&64 != 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	af = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	Fn5096(m, o+8)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ad
	aT = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if aT&64 != 0 {
		goto A
	}
	ae = 262
B:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ae
	goto b
A:
	ae = 6
	goto B
}
func Fn2808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, c, r, as, at, au, J, K, av, L, aw, s, ax, j, ay, N int32
	var O, az, t, aA, P, aB, aC, aD, k, aE, aF, Q, aG, aH, aI, l int32
	var aJ, aK, R, S, aL, u, T, v, aM, aN, aO, U, aP, V, n, aQ int32
	var w, aR, x, aS, W, y, aT, A, h, X, Y, Z, aa, B, ab, ac int32
	var ad, C, ae, af, aU, o, p, ag, D, aV, E, aW, ah, aX, ai, aj int32
	var ak, aY, aZ, F, a0, G, d, a1, e, a2, a3, q, a4, a5, i, a6 int32
	var al, am, an, ao, a7, a8, H, I, a9, g, ba, bb, bc, bd, be, bf int32
	var z, ap, bg, aq, bh, f int32
	ar = m.G0
	c = ar - 4112
	m.G0 = c
	r = l3 + l2
	if base.I32_popcnt(l5) != 1 {
		goto f
	}
	if l5&15 == 0 {
		goto f
	}
	as = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if as != 1 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5416(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
m:
	J = 0
	if l1 != 0 {
		goto n
	}
	K = J
o:
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	av = 0
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(av)
	f = J
b:
	m.G0 = c + 4112
	m.StepsLeft = b
	return f
f:
	L = -1
	if l1 == 0 {
		f = L
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aw == 0 {
		f = L
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = 0
	m.StepsLeft = b - 1
	s = Fn5425(m, l1+16)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	j = s
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto g
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ay == 0 {
		goto g
	}
	N = 58
	m.StepsLeft = b - 1
	O = Fn7212(m, j, N)
	a = m.M
	b = m.StepsLeft
	az = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if az == N {
		goto q
	}
	t = 0
r:
	if t != 0 {
		goto s
	}
	P = 0
t:
	m.StepsLeft = b - 1
	aB = Fn2809(m, j, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5416(m, s)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	if k == 0 {
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aE&64 != 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q == 0 {
		S = k
		goto h
	}
c:
	f = -1
	goto b
a:
	m.StepsLeft = b
	return 0
n:
	K = l1 + 16
	goto o
g:
	m.StepsLeft = b - 1
	Fn5416(m, s)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	if F == 0 {
		goto v
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(F+a0)+16)) = uint8(G)
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	if d == G {
		I = G
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(a1) {
		goto w
	}
	I = d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = 0
	g = I
x:
	m.StepsLeft = b - 1
	ba = Fn5425(m, g+16)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if bc != 1 {
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5416(m, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	bf = 1
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(bf)
	z = 0
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ap&64 != 0 {
		f = z
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		f = z
		goto b
	}
	if ap&128 == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
	f = z
	goto b
s:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aA)
	P = t + 1
	goto t
q:
	t = O
	goto r
A:
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	if u != 0 {
		goto B
	}
	n = 0
j:
	if c&3 == 0 {
		h = c
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aQ != 0 {
		goto C
	}
	p = c - c
D:
	if n == 0 {
		E = p
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	D = ag + p
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	if uint32(D) < uint32(aV) {
		ai = n
		aj = D
		ak = ag
		goto F
	}
	E = D
E:
	m.StepsLeft = b - 1
	Fn5447(m, c+4104, E)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = ah
	aj = E
	ak = aX
F:
	if p == 0 {
		goto G
	}
	base.MemoryCopy(m, ai+ak+16, c, p)
G:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = aj
	j = P
	goto p
h:
	m.StepsLeft = b - 1
	Fn5416(m, S)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
u:
	m.StepsLeft = b - 1
	aG = Fn2810(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn5416(m, s)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	if l == 0 {
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aJ&64 != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	R = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto c
	}
	S = l
	goto h
B:
	T = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if T == 0 {
		n = u
		goto j
	}
	v = T + 1
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	if uint32(v) < uint32(aM) {
		U = u
		goto H
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+4104, v)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	U = aO
H:
	aP = 58
	*(*uint8)(unsafe.Add(a, uint32(U+v+15))) = uint8(aP)
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = v
	n = V
	goto j
e:
	p = o - c
	goto D
d:
	X = h + -5
	Y = h + -4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 4
	aa = X + Z
	B = Y + Z
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	ac = -2139062144
	if (16843008-ab|ab)&ac == ac {
		X = aa
		Y = B
		goto I
	}
	ad = aa
	C = B
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 1
	af = ad + ae
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aU != 0 {
		ad = af
		C = C + ae
		goto J
	}
	o = af
	goto e
C:
	w = c + 1
	if w&3 == 0 {
		h = w
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aR == 0 {
		o = w
		goto e
	}
	x = c + 2
	if x&3 == 0 {
		h = x
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aS == 0 {
		o = x
		goto e
	}
	W = 3
	y = c + W
	if y&W == 0 {
		h = y
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aT == 0 {
		o = y
		goto e
	}
	A = c + 4
	if A&3 != 0 {
		o = A
		goto e
	}
	h = A
	goto d
v:
	a9 = *(*int32)(unsafe.Add(a, _consts[54]))
	g = a9
	goto x
w:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a2&64 != 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a3 != 1 {
		goto k
	}
	m.StepsLeft = b - 1
	q = Fn5417(m, d, e&-8+24)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a5 & -513
	H = q
l:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = e
	I = H
	goto i
k:
	m.StepsLeft = b - 1
	i = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(al) {
		goto K
	}
	am = al
L:
	an = am + 1
	if an == 0 {
		goto M
	}
	ao = 16
	base.MemoryCopy(m, i+ao, d+ao, an)
M:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a7&64 != 0 {
		H = i
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a8 + -1
	H = i
	goto l
K:
	am = e
	goto L
z:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	f = z
	goto b
}
func Fn2865(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aT, bN, k, au, aU, aV, bO, aW, av, bP, aX, bQ, bR, bS, l, bT int32
	var w, bU, Z, bV, aa, bW, ab, bX, aw, x, aY, aZ, a0, a1, ax, a2 int32
	var a3, a4, ay, a5, a6, bY, C, a7, az, aA, bZ, b0, a8, b1, b2, a9 int32
	var ba, bb, bc, ac, ad, ae, af, b3, D, E, b4, b5, b6, b7, bd, be int32
	var b8, ag, h, b9, ca, cb, n, cc, F, cd, G, ce, bf, cf, cg, H int32
	var I, ah, ai, J, ch, ci, o, cj, bg, i, aB, aj, j, ck, aC, bh int32
	var cl, aD, t, p, bi, cm, K, bj, bk, L, cn, N, bl, bm, O, co int32
	var P, bn, bo, Q, cp, bp, q, d, e, cq, ak, aE, cr, bq, br, bs int32
	var aF, aG, al, y, z, am, bt, cs, bu, an, aH, aI, aJ, aK, aL, c int32
	var aM, ao, R, ap, u, aN, aO, aP, S, ct, bv, v, r, bw, cu, T int32
	var bx, by, U, cv, V, bz, bA, W, cw, X, bB, bC, bD, Y, cx, bE int32
	var s, f, g, cy, aq, aQ, cz, bF, bG, bH, aR, aS, ar, A, B, as int32
	var bI, cA, bJ, at, bK, bL, cB, cC, cD, bM int32
	_ = cC
	aT = 0
	bN = m.G0
	k = bN - 16
	m.G0 = k
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = aT
	au = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	aU = -4
	if uint32(aU) < uint32(au+aU) {
		goto z
	}
	aV = 1
	m.StepsLeft = a - 1
	Fn3420(m, aV, 3)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aW = 0
	ac = aW
	ad = aT
	ae = aV
	af = aW
k:
	m.StepsLeft = a - 1
	Fn3421(m, ae, ad, 0, ac, af)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
l:
	m.G0 = k + 16
	m.StepsLeft = a
	return
i:
	E = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if E&-24 == 0 {
		goto A
	}
	m.StepsLeft = a - 1
	Fn3433(m, 2, 8479110, 0)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto l
z:
	av = l0 + 48
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bP != 6 {
		goto B
	}
	aX = *(*int32)(unsafe.Add(b, uint32(av)))
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = aX
	l = aX
C:
	if l == 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(b, uint32(l)+12))
	w = l + 16
	if w&3 == 0 {
		x = w
		goto d
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if bU != 0 {
		goto D
	}
	a7 = w - w
E:
	if bT == a7 {
		goto q
	}
F:
	ac = 16
	ad = 1
	ae = 9
	af = av
	goto k
a:
	m.StepsLeft = a
	return
q:
	az = 0
	if au == 1 {
		D = az
		goto i
	}
	aA = l0 + 64
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bZ != 4 {
		goto G
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(aA)))
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = b0
H:
	a9 = 3
	if au != a9 {
		D = az
		goto i
	}
	ba = l0 + 80
	bb = 9
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if bc != bb {
		goto I
	}
	D = ba
	goto i
B:
	m.StepsLeft = a - 1
	bQ = Fn3453(m, av, k+12, 1)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		goto F
	}
	bS = *(*int32)(unsafe.Add(b, uint32(k)+12))
	l = bS
	goto C
e:
	a7 = C - w
	goto E
d:
	aY = x + -5
	aZ = x + -4
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = 4
	a1 = aY + a0
	ax = aZ + a0
	a2 = *(*int32)(unsafe.Add(b, uint32(ax)))
	a3 = -2139062144
	if (16843008-a2|a2)&a3 == a3 {
		aY = a1
		aZ = ax
		goto J
	}
	a4 = a1
	ay = ax
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = 1
	a6 = a4 + a5
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if bY != 0 {
		a4 = a6
		ay = ay + a5
		goto K
	}
	C = a6
	goto e
D:
	Z = l + 17
	if Z&3 == 0 {
		x = Z
		goto d
	}
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bV == 0 {
		C = Z
		goto e
	}
	aa = l + 18
	if aa&3 == 0 {
		x = aa
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if bW == 0 {
		C = aa
		goto e
	}
	ab = l + 19
	if ab&3 == 0 {
		x = ab
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if bX == 0 {
		C = ab
		goto e
	}
	aw = l + 20
	if aw&3 != 0 {
		C = aw
		goto e
	}
	x = aw
	goto d
G:
	a8 = 2
	m.StepsLeft = a - 1
	b1 = Fn3446(m, aA, k+8, a8)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto H
	}
	ac = 0
	ad = a8
	ae = 9
	af = aA
	goto k
I:
	if bc == 1 {
		D = az
		goto i
	}
	ac = 15
	ad = a9
	ae = bb
	af = ba
	goto k
A:
	if D == 0 {
		goto L
	}
	b5 = *(*int32)(unsafe.Add(b, _consts[84]))
	m.StepsLeft = a - 1
	b6 = Fn4848(m, D, 8398149, b5)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ag = b6
m:
	m.StepsLeft = a - 1
	h = Fn2969(m, l+16, 8515694, E&1|8, 0, ag)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if h != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto l
L:
	if 15 < uint32(E) {
		ag = 0
		goto m
	}
	bd = *(*int32)(unsafe.Add(b, _consts[83]))
	if bd != 0 {
		ag = bd
		goto m
	}
	m.StepsLeft = a - 1
	be = Fn2973(m)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[83])) = be
	ag = be
	goto m
M:
	m.StepsLeft = a - 1
	ca = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = ca
	m.StepsLeft = a - 1
	n = Fn2948(m, h, -1, 0)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	F = n + 16
	cd = *(*int32)(unsafe.Add(b, uint32(n)+12))
	G = F + cd
	if n != 0 {
		goto N
	}
	ce = *(*int32)(unsafe.Add(b, uint32(h)+112))
	bf = *(*int32)(unsafe.Add(b, uint32(h)+108))
	cf = *(*int32)(unsafe.Add(b, uint32(h)+100))
	H = ce - bf
	I = cf + bf
O:
	ah = *(*int32)(unsafe.Add(b, uint32(h)+76))
	if ah&4 == 0 {
		goto P
	}
	m.StepsLeft = a - 1
	ai = Fn7206(m, I, 13, H)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	J = Fn7206(m, I, 10, H)
	b = m.M
	a = m.StepsLeft
	if ai == 0 {
		goto r
	}
	if J == ai+1 {
		goto r
	}
	if J == 0 {
		goto Q
	}
	if uint32(J) < uint32(ai) {
		goto s
	}
Q:
	*(*int32)(unsafe.Add(b, uint32(h)+76)) = ah&-13 | 8
	o = ai
j:
	if o != 0 {
		goto R
	}
	aH = G
	aI = 0
	aJ = 1
	aK = o
	aL = 10
t:
	aM = aH
	R = aI
	u = aJ
	aO = F
	S = aK
	c = aM
	ao = R
	ap = u
	aN = aO
	aP = S
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch ap {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	if base.B2i32(c != G) == 0 {
		goto U
	}
	bK = G
V:
	aM = bK
	u = 1
	aO = c
	c = aM
	ap = u
	aN = aO
	goto n
f:
	m.StepsLeft = a - 1
	cC = Fn2924(m, h, 3)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto l
R:
	cj = *(*int32)(unsafe.Add(b, uint32(h)+76))
	bg = cj & 8
	if bg != 0 {
		goto W
	}
	i = 10
X:
	if E&2 != 0 {
		goto Y
	}
	aH = F
	aI = 0
	aJ = 0
	aK = o
	aL = i
	goto t
N:
	cg = *(*int32)(unsafe.Add(b, uint32(n)+12))
	H = cg
	I = n + 16
	goto O
P:
	if ah&8 == 0 {
		goto Z
	}
	m.StepsLeft = a - 1
	ch = Fn7206(m, I, 13, H)
	b = m.M
	a = m.StepsLeft
	o = ch
	goto j
s:
	*(*int32)(unsafe.Add(b, uint32(h)+76)) = ah & -5
	o = J
	goto j
r:
	if J != 0 {
		goto s
	}
	o = 0
	goto j
Z:
	m.StepsLeft = a - 1
	ci = Fn7206(m, I, 10, H)
	b = m.M
	a = m.StepsLeft
	o = ci
	goto j
W:
	i = 13
	goto X
Y:
	aB = F
	aj = 0
	j = o
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bg != 0 {
		aC = 0
		goto u
	}
	if j == F {
		aC = 0
		goto u
	}
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(j+-1))))
	aC = base.B2i32(ck == 13)
u:
	bh = aC + aB
	if E&4 == 0 {
		goto ab
	}
	if bh == j {
		aD = aj
		goto ac
	}
ab:
	m.StepsLeft = a - 1
	Fn3489(m, l1, aj, aB, j-bh)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aD = aj + 1
ac:
	t = j + 1
	p = G - t
	bi = 0
	if t&3 == bi {
		goto v
	}
	if p == 0 {
		goto v
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if cm != i&255 {
		goto ad
	}
	y = t
	z = p
g:
	am = y
	bt = z
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if cs != i&255 {
		goto af
	}
	an = am
ag:
	if an != 0 {
		aB = t
		aj = aD
		j = an
		goto aa
	}
	aH = t
	aI = aD
	aJ = 2
	aK = an
	aL = i
	goto t
o:
	an = 0
	goto ag
b:
	if q == 0 {
		goto o
	}
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if cq == i&255 {
		aG = d
		al = e
		goto w
	}
	if uint32(e) < 4 {
		aG = d
		al = e
		goto w
	}
	ak = d
	aE = e
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cr = *(*int32)(unsafe.Add(b, uint32(ak)))
	bq = cr ^ i&255*16843009
	br = -2139062144
	if (16843008-bq|bq)&br != br {
		y = ak
		z = aE
		goto g
	}
	bs = ak + 4
	aF = aE + -4
	if 3 < uint32(aF) {
		ak = bs
		aE = aF
		goto ah
	}
	aG = bs
	al = aF
w:
	if al == 0 {
		goto o
	}
	y = aG
	z = al
	goto g
v:
	q = base.B2i32(p != bi)
	d = t
	e = p
	goto b
ad:
	K = p + -1
	bj = 0
	bk = base.B2i32(K != bj)
	L = j + 2
	if L&3 == bj {
		q = bk
		d = L
		e = K
		goto b
	}
	if K == 0 {
		q = bk
		d = L
		e = K
		goto b
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if cn == i&255 {
		y = L
		z = K
		goto g
	}
	N = p + -2
	bl = 0
	bm = base.B2i32(N != bl)
	bM = 3
	O = j + bM
	if O&bM == bl {
		q = bm
		d = O
		e = N
		goto b
	}
	if N == 0 {
		q = bm
		d = O
		e = N
		goto b
	}
	co = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if co == i&255 {
		y = O
		z = N
		goto g
	}
	P = p + -3
	bn = 0
	bo = base.B2i32(P != bn)
	Q = j + 4
	if Q&3 == bn {
		q = bo
		d = Q
		e = P
		goto b
	}
	if P == 0 {
		q = bo
		d = Q
		e = P
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if cp == i&255 {
		y = Q
		z = P
		goto g
	}
	bp = p + -4
	q = base.B2i32(bp != 0)
	d = j + 5
	e = bp
	goto b
af:
	bu = bt + -1
	if bu != 0 {
		am = am + 1
		bt = bu
		goto ae
	}
	goto o
ai:
	R = bv
	u = 0
	S = at
	ao = R
	ap = u
	aP = S
	goto n
aj:
	R = bv
	u = 2
	S = at
	ao = R
	ap = u
	aP = S
	goto n
U:
	bL = *(*int32)(unsafe.Add(b, uint32(n)+4))
	if bL&64 != 0 {
		goto f
	}
	if bL&128 == 0 {
		goto ak
	}
	m.StepsLeft = a - 1
	Fn7239(m, n)
	b = m.M
	a = m.StepsLeft
	goto f
T:
	m.StepsLeft = a - 1
	Fn3489(m, l1, ao, aN, c-aN)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bv = ao + 1
	v = aL & 255
	r = G - c
	bw = 0
	if c&3 == bw {
		goto x
	}
	if r == 0 {
		goto x
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cu != v&255 {
		goto al
	}
	A = c
	B = r
h:
	as = A
	bI = B
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if cA != v&255 {
		goto an
	}
	at = as
ao:
	if at != 0 {
		goto ai
	}
	goto aj
S:
	bK = aP + 1
	goto V
p:
	at = 0
	goto ao
c:
	if s == 0 {
		goto p
	}
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if cy == v&255 {
		aS = f
		ar = g
		goto y
	}
	if uint32(g) < 4 {
		aS = f
		ar = g
		goto y
	}
	aq = f
	aQ = g
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cz = *(*int32)(unsafe.Add(b, uint32(aq)))
	bF = cz ^ v&255*16843009
	bG = -2139062144
	if (16843008-bF|bF)&bG != bG {
		A = aq
		B = aQ
		goto h
	}
	bH = aq + 4
	aR = aQ + -4
	if 3 < uint32(aR) {
		aq = bH
		aQ = aR
		goto ap
	}
	aS = bH
	ar = aR
y:
	if ar == 0 {
		goto p
	}
	A = aS
	B = ar
	goto h
x:
	s = base.B2i32(r != bw)
	f = c
	g = r
	goto c
al:
	T = r + -1
	bx = 0
	by = base.B2i32(T != bx)
	U = c + 1
	if U&3 == bx {
		s = by
		f = U
		g = T
		goto c
	}
	if T == 0 {
		s = by
		f = U
		g = T
		goto c
	}
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if cv == v&255 {
		A = U
		B = T
		goto h
	}
	V = r + -2
	bz = 0
	bA = base.B2i32(V != bz)
	W = c + 2
	if W&3 == bz {
		s = bA
		f = W
		g = V
		goto c
	}
	if V == 0 {
		s = bA
		f = W
		g = V
		goto c
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if cw == v&255 {
		A = W
		B = V
		goto h
	}
	X = r + -3
	bB = 0
	bC = base.B2i32(X != bB)
	bD = 3
	Y = c + bD
	if Y&bD == bB {
		s = bC
		f = Y
		g = X
		goto c
	}
	if X == 0 {
		s = bC
		f = Y
		g = X
		goto c
	}
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if cx == v&255 {
		A = Y
		B = X
		goto h
	}
	bE = r + -4
	s = base.B2i32(bE != 0)
	f = c + 4
	g = bE
	goto c
an:
	bJ = bI + -1
	if bJ != 0 {
		as = as + 1
		bI = bJ
		goto am
	}
	goto p
ak:
	m.StepsLeft = a - 1
	Fn5416(m, n)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2924(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, K, v, L, o, p, w, f, j, i, N, d, O, x, P int32
	var Q, R, S, y, T, U, V, W, z, A, X, Y, Z, aa, ab, ac int32
	var k, ad, ae, B, af, ag, ah, ai, g, q, r, C, aj, ak, D, al int32
	var am, E, an, ao, F, ap, aq, s, G, H, ar, as, at, au, I, t int32
	var av, aw, l, ax, ay, n, u, az, aA, J, aB, aC, aD, aE, h int32
	_, _, _, _, _, _, _ = R, V, af, al, ap, ar, aD
	c = l0
	e = l1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e&40 != 0 {
		goto n
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if K&4 != 0 {
		h = 1
		goto b
	}
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if v != 0 {
		goto o
	}
	o = 0
p:
	p = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if p&32 != 0 {
		goto q
	}
	w = int32(uint32(e)>>2) & 1
	if e&8 == 0 {
		f = w
		goto h
	}
	if p&512 == 0 {
		f = w
		goto h
	}
q:
	f = 1
h:
	j = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	switch int32(uint32(i)>>(uint(j)%32)) & 3 {
	case 0:
		d = e
		goto i
	case 1:
		goto r
	default:
		h = j
	}
b:
	m.StepsLeft = b
	return h
s:
	if f == 0 {
		goto j
	}
	if i&96 != 64 {
		goto j
	}
	P = i | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(P)
	m.StepsLeft = b
	return 0
o:
	L = *(*int32)(unsafe.Add(a, uint32(v)+16))
	o = L
	goto p
i:
	O = (i+2)&6 | i&65529
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(O)
	if d&40 != 8 {
		goto e
	}
	if d&3 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if x == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	c = x
	e = d&-106 | 65
	goto m
r:
	if e&32 == 0 {
		h = j
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if N != 0 {
		h = j
		goto b
	}
	d = e | 8
	goto i
e:
	goto s
j:
	if p < 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Q == 0 {
		goto u
	}
t:
	m.StepsLeft = b - 1
	R = Fn2925(m, c, 1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
u:
	if d&8 != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if y == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4843(m, y)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d&64 != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	V = Fn4841(m, U)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
f:
	z = 1
	if d&z == 0 {
		g = z
		goto c
	}
	if f != 0 {
		goto k
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	if A&96 != 64 {
		goto k
	}
	X = A & 65497
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Z = Fn7156(m, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		m.StepsLeft = b
		return Z
	}
a:
	m.StepsLeft = b
	return 0
c:
	if d&2 == 0 {
		goto d
	}
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q != 0 {
		goto w
	}
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if r == 0 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if C == 0 {
		D = r
		goto z
	}
	m.StepsLeft = b - 1
	Fn4843(m, C)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = ak
z:
	m.StepsLeft = b - 1
	al = Fn727(m, D, 1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto x
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	m.StepsLeft = b - 1
	k = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, f^1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if f != 0 {
		g = k
		goto c
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	if ae&96 != 32 {
		g = k
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if B == 0 {
		g = k
		goto c
	}
	m.StepsLeft = b - 1
	af = Fn7156(m, B)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	ai = ah & 65439
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(ai)
	g = k
	goto c
d:
	if o == 0 {
		h = g
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+24))
	m.StepsLeft = b - 1
	aD = Fn4841(m, aC)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	h = g
	goto b
y:
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if s == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if G == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ar = m.T0[H].(func(*base.Module, int32, int32) int32)(m, s, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
g:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if at == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+40)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
A:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if t == 0 {
		l = I
		goto B
	}
	if I&1 == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn7239(m, t)
	a = m.M
	b = m.StepsLeft
D:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	l = aw
B:
	if d&16 == 0 {
		n = l
		goto l
	}
	if l&1 == 0 {
		n = l
		goto l
	}
	m.StepsLeft = b - 1
	Fn5258(m, 11252860, 1421, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	n = ay
l:
	u = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if u == 0 {
		J = n
		goto E
	}
	if n&1 == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn7239(m, u)
	a = m.M
	b = m.StepsLeft
G:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	J = aA
E:
	if J&1 == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
w:
	E = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if E == 0 {
		F = q
		goto I
	}
	m.StepsLeft = b - 1
	Fn4843(m, E)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = ao
I:
	m.StepsLeft = b - 1
	ap = Fn727(m, F, 1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto v
C:
	m.StepsLeft = b - 1
	Fn5416(m, t)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto D
F:
	m.StepsLeft = b - 1
	Fn5416(m, u)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bE, e, aB, n, c, O, C, aC, P, bF, bG, aD, Q, R, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, f, S, v, h, aM, k, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, r, bP, aN, T, bQ, aO, U, bR, aP, V, bS, aQ int32
	var W, bT, aR, X, bU, aS, aT, bV, Y, aU, bW, aV, aW, D, bX, Z int32
	var bY, bZ, aa, b0, o, b1, w, b2, b3, aX, g, ab, x, i, aY, l int32
	var b4, b5, b6, b7, b8, b9, ca, cb, s, cc, aZ, ac, cd, a0, ad, ce int32
	var a1, ae, cf, a2, af, cg, a3, ag, ch, a4, a5, ci, ah, a6, cj, a7 int32
	var a8, E, ck, ai, cl, cm, aj, cn, a9, y, ak, ba, co, bb, al, am int32
	var cp, p, z, q, bc, bd, an, t, ao, ap, F, aq, cq, cr, be, bf int32
	var bg, bh, G, H, cs, ct, cu, bi, bj, bk, ar, u, as, at, I, au int32
	var cv, cw, bl, bm, bn, bo, J, K, cx, cy, cz, bp, bq, br, bs, cA int32
	var bt, A, cB, j, cC, cD, cE, B, av, cF, bu, bv, aw, bw, L, N int32
	var cG, bx, cH, cI, by, ax, bz, ay, az, cJ, aA, cK, cL, cM, cN, cO int32
	var bA, bB, cP, bC, cQ, bD, d int32
	bE = m.G0
	e = bE - 96
	m.G0 = e
	aB = *(*int32)(unsafe.Add(a, _consts[89]))
	if l1 == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
C:
	if l2&2 != 0 {
		goto D
	}
	if aB != 0 {
		goto E
	}
	n = 11249224
F:
	c = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = l0 + c
	C = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if base.B2i32(uint32(C+-48) < 10)|base.B2i32(uint32(C|32+-97) < 26) != 0 {
		goto H
	}
	aC = C&255 + -43
	if 3 < uint32(aC) {
		goto k
	}
	if aC == 1 {
		goto k
	}
H:
	c = c + 1
	goto G
a:
	m.G0 = e + 96
	m.StepsLeft = b
	return d
d:
	d = q
	goto a
D:
	if l2&64 != 0 {
		goto I
	}
	bD = 11157616
J:
	d = bD
	goto a
E:
	n = aB
	goto F
k:
	P = 0
	if C != 58 {
		j = P
		goto b
	}
	if uint32(c) < 2 {
		j = 0
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	if bF != 47 {
		goto K
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	if bG == 47 {
		goto L
	}
K:
	if c != 4 {
		j = 0
		goto b
	}
	aD = 0
	Q = 8550472
	R = l0
	aE = 5
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aF != aG {
		goto N
	}
	aH = 1
	aI = aE + -1
	if aI != 0 {
		Q = Q + aH
		R = R + aH
		aE = aI
		goto M
	}
	aJ = aD
O:
	if aJ == 0 {
		goto l
	}
	j = aD
b:
	if l2&64 != 0 {
		d = 0
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, _consts[89]))
	if cC != 0 {
		goto P
	}
	d = 11157616
	goto a
Q:
	if q == 0 {
		d = P
		goto a
	}
	if l2&8192 != 0 {
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cL == 0 {
		goto d
	}
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if cM != 1 {
		goto R
	}
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if (int32(uint32(l2)>>7)|cN)&1 == 0 {
		goto d
	}
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if cO&1 != 0 {
		d = q
		goto a
	}
	bA = 0
	if l2&8 == bA {
		d = bA
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	bB = 0
	m.StepsLeft = b - 1
	Fn6840(m, bB, 2, 8554874, e+16)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto c
	}
	d = bB
	goto a
l:
	aL = 0
	f = 5381
	S = aL
	v = aL
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = l0 + S
	aM = c + v
	if uint32(aM) < 8 {
		goto T
	}
	k = 33
	bH = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	bI = int32(*(*int8)(unsafe.Add(a, uint32(h+1))))
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(h+2))))
	bK = int32(*(*int8)(unsafe.Add(a, uint32(h+3))))
	bL = int32(*(*int8)(unsafe.Add(a, uint32(h+4))))
	bM = int32(*(*int8)(unsafe.Add(a, uint32(h+5))))
	bN = int32(*(*int8)(unsafe.Add(a, uint32(h+6))))
	bO = int32(*(*int8)(unsafe.Add(a, uint32(h+7))))
	f = (((((((f*k+bH)*k+bI)*k+bJ)*k+bK)*k+bL)*k+bM)*k+bN)*k + bO
	S = S + 8
	v = v + -8
	goto S
L:
	aK = 0
	if l0 == aK {
		j = aK
		goto b
	}
	goto l
N:
	aJ = aF - aG
	goto O
m:
	bc = 8488336
	if p != 0 {
		goto U
	}
	bi = 0
V:
	if bi != 0 {
		goto Q
	}
	bj = 8556015
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bk == 0 {
		bo = bj
		goto W
	}
	ar = l0 + 1
	u = bj
	as = 16
	at = bk
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = at & 255
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if au == 0 {
		J = u
		K = I
		goto e
	}
	if as == 0 {
		J = u
		K = I
		goto e
	}
	if at&255 == au {
		goto Y
	}
	m.StepsLeft = b - 1
	cv = Fn7086(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cw = Fn7086(m, au)
	a = m.M
	b = m.StepsLeft
	if cv != cw {
		J = u
		K = I
		goto e
	}
Y:
	bl = 1
	bm = u + bl
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bn != 0 {
		ar = ar + bl
		u = bm
		as = as + -1
		at = bn
		goto X
	}
	bo = bm
W:
	J = bo
	K = 0
e:
	m.StepsLeft = b - 1
	cx = Fn7086(m, K)
	a = m.M
	b = m.StepsLeft
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	m.StepsLeft = b - 1
	cz = Fn7086(m, cy)
	a = m.M
	b = m.StepsLeft
	bp = cx - cz
	if bp == 0 {
		goto f
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+p+3))))
	if bq == 0 {
		goto f
	}
	if bq == 47 {
		goto f
	}
	br = 0
	if l2&8 == br {
		d = br
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	bs = 0
	m.StepsLeft = b - 1
	Fn6840(m, bs, 2, 8435218, e)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto c
	}
	d = bs
	goto a
Z:
	m.StepsLeft = b - 1
	o = Fn5426(m, l0, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto c
	}
	w = o
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o+c) <= uint32(w) {
		goto ab
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(b3)
	w = w + 1
	goto aa
ac:
	if aa == 0 {
		goto Z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	p = c
	z = l0
	q = b0
	goto m
T:
	r = l0 - v
	switch aM {
	default:
		Y = f
	case 1:
		goto ad
	case 2:
		aR = f
		X = r
		goto n
	case 3:
		goto ae
	case 4:
		aP = f
		V = r
		goto o
	case 5:
		goto af
	case 6:
		aN = f
		T = r
		goto p
	case 7:
		goto ag
	}
ah:
	aU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aV = aU + (bW|Y)<<2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW != -1 {
		goto aj
	}
	aa = 0
ak:
	goto ac
q:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	Y = aS*33 + bV
	goto ah
n:
	bU = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aS = aR*33 + bU
	aT = X + 1
	goto q
r:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	aR = aQ*33 + bT
	X = W + 1
	goto n
o:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aQ = aP*33 + bS
	W = V + 1
	goto r
s:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	aP = aO*33 + bR
	V = U + 1
	goto o
p:
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	aO = aN*33 + bQ
	U = T + 1
	goto s
ag:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	aN = f*33 + bP
	T = l0 - v + 1
	goto p
ad:
	aS = f
	aT = r
	goto q
ae:
	aQ = f
	W = r
	goto r
af:
	aO = f
	U = r
	goto s
aj:
	D = aU + aW
	bX = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bX != Y|-2147483648 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if Z == 0 {
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if bY != c {
		goto g
	}
	m.StepsLeft = b - 1
	bZ = Fn7207(m, Z+16, l0, c)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		aa = D
		goto ak
	}
g:
	aV = D + 12
	goto ai
c:
	m.StepsLeft = b
	return 0
ab:
	aX = 0
	g = 5381
	ab = aX
	x = aX
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = o + ab
	aY = c + x
	if uint32(aY) < 8 {
		goto am
	}
	l = 33
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(i+1))))
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(i+2))))
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(i+3))))
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(i+4))))
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(i+5))))
	ca = int32(*(*int8)(unsafe.Add(a, uint32(i+6))))
	cb = int32(*(*int8)(unsafe.Add(a, uint32(i+7))))
	g = (((((((g*l+b4)*l+b5)*l+b6)*l+b7)*l+b8)*l+b9)*l+ca)*l + cb
	ab = ab + 8
	x = x + -8
	goto al
t:
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto c
	}
	if al == 0 {
		j = am
		goto b
	}
	p = bb
	z = al
	q = am
	goto m
an:
	a9 = 31
	if uint32(c) < uint32(a9) {
		goto ao
	}
	y = a9
ap:
	if y == 0 {
		goto aq
	}
	base.MemoryCopy(m, e+64, l0, y)
aq:
	ak = 0
	ba = e + 64
	*(*uint8)(unsafe.Add(a, uint32(ba+y))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ba
	m.StepsLeft = b - 1
	Fn6840(m, ak, 2, 8534347, e+48)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto c
	}
	bb = y
	al = ak
	am = 0
	goto t
ar:
	if aj == 0 {
		goto an
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aj)))
	bb = c
	al = l0
	am = cn
	goto t
am:
	s = o - x
	switch aY {
	default:
		ah = g
	case 1:
		goto as
	case 2:
		a3 = g
		ag = s
		goto u
	case 3:
		goto at
	case 4:
		a1 = g
		ae = s
		goto v
	case 5:
		goto au
	case 6:
		aZ = g
		ac = s
		goto w
	case 7:
		goto av
	}
aw:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a7 = a6 + (cj|ah)<<2
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 != -1 {
		goto ay
	}
	aj = 0
az:
	goto ar
x:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	ah = a4*33 + ci
	goto aw
u:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	a4 = a3*33 + ch
	a5 = ag + 1
	goto x
y:
	cg = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	a3 = a2*33 + cg
	ag = af + 1
	goto u
v:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	a2 = a1*33 + cf
	af = ae + 1
	goto y
z:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	a1 = a0*33 + ce
	ae = ad + 1
	goto v
w:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	a0 = aZ*33 + cd
	ad = ac + 1
	goto z
av:
	cc = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	aZ = g*33 + cc
	ac = o - x + 1
	goto w
as:
	a4 = g
	a5 = s
	goto x
at:
	a2 = g
	af = s
	goto y
au:
	a0 = g
	ad = s
	goto z
ay:
	E = a6 + a8
	ck = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if ck != ah|-2147483648 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ai == 0 {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if cl != c {
		goto h
	}
	m.StepsLeft = b - 1
	cm = Fn7207(m, ai+16, o, c)
	a = m.M
	b = m.StepsLeft
	if cm == 0 {
		aj = E
		goto az
	}
h:
	a7 = E + 12
	goto ax
ao:
	y = c
	goto ap
U:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bd == 0 {
		bh = bc
		goto aA
	}
	an = z + 1
	t = bc
	ao = p + -1
	ap = bd
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = ap & 255
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aq == 0 {
		G = t
		H = F
		goto i
	}
	if ao == 0 {
		G = t
		H = F
		goto i
	}
	if ap&255 == aq {
		goto aC
	}
	m.StepsLeft = b - 1
	cq = Fn7086(m, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cr = Fn7086(m, aq)
	a = m.M
	b = m.StepsLeft
	if cq != cr {
		G = t
		H = F
		goto i
	}
aC:
	be = 1
	bf = t + be
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bg != 0 {
		an = an + be
		t = bf
		ao = ao + -1
		ap = bg
		goto aB
	}
	bh = bf
aA:
	G = bh
	H = 0
i:
	m.StepsLeft = b - 1
	cs = Fn7086(m, H)
	a = m.M
	b = m.StepsLeft
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	m.StepsLeft = b - 1
	cu = Fn7086(m, ct)
	a = m.M
	b = m.StepsLeft
	bi = cs - cu
	goto V
f:
	if l1 == 0 {
		j = q
		goto b
	}
	if bp != 0 {
		goto aD
	}
	bt = 12
aE:
	A = bt + p + l0 + 1
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if cB == 47 {
		A = A + 1
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + -1
	j = q
	goto b
aD:
	bt = 1
	goto aE
P:
	if j != 0 {
		d = j
		goto a
	}
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, uint32(cE)))
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(av+(cF|bu)<<2)))
	if bv == -1 {
		goto A
	}
	aw = av + bv
	bw = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if bw == B {
		ay = aw
		goto B
	}
	L = aw
	N = bw
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if cG != bu {
		goto j
	}
	if N == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bx != cH {
		goto j
	}
	m.StepsLeft = b - 1
	cI = Fn7207(m, N+16, B+16, bx)
	a = m.M
	b = m.StepsLeft
	if cI == 0 {
		ay = L
		goto B
	}
j:
	by = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if by == -1 {
		goto A
	}
	ax = av + by
	bz = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if bz != B {
		L = ax
		N = bz
		goto aG
	}
	ay = ax
B:
	az = ay
aH:
	if az != 0 {
		cJ = *(*int32)(unsafe.Add(a, uint32(az)))
		d = cJ
		goto a
	}
	if l2&8 == 0 {
		d = cD
		goto a
	}
	aA = 0
	m.StepsLeft = b - 1
	Fn6840(m, aA, 2, 8453918, aA)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto c
	}
	d = aA
	goto a
A:
	az = 0
	goto aH
R:
	if l2&8 == 0 {
		d = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	bC = 0
	m.StepsLeft = b - 1
	Fn6840(m, bC, 2, 8554738, e+32)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto c
	}
	d = bC
	goto a
I:
	bD = 0
	goto J
}
func Fn3167(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, e, g, U, V, j, q, r, i, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, s, t, af, ag, ah, ai, u, aj, v, c, d, w, ak, al int32
	var am, an, ao, ap, x, y, aq, ar, z, as, A, k, l, B, at, au int32
	var C, D, E, F, G, av, H, aw, ax, I, ay, az, aA, aB, J, aC int32
	var aD, n, aE, aF, aG, K, aH, aI, o, p, aJ, aK, L, aL, aM, aN int32
	var aO, N, aP, h, O, aQ, aR, P, aS, aT, aU, aV, Q, R, aW, aX int32
	var S, aY, f int32
	_ = V
	T = m.G0
	e = T - 32
	m.G0 = e
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == U {
		goto m
	}
	V = base.B2i32(g == 8)
	if g == 8 {
		goto n
	}
	j = l1
o:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if g == 8 {
		goto p
	}
	r = l0
q:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	W = *(*int32)(unsafe.Add(a, uint32(q)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+72))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, q, e+16, i)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != -1 {
		goto r
	}
	if i&254 != 4 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 16
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8430646, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if i != 4 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	t = 4
u:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
r:
	if g != 8 {
		goto v
	}
	m.StepsLeft = b - 1
	af = Fn5157(m, e+16, l1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	u = af
w:
	m.StepsLeft = b - 1
	Fn5095(m, e+16)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = u
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return f
m:
	v = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == d {
		f = v
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w != ak {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if al != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if am != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741823 < uint32(an) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741823 < uint32(ao) {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if ap == 0 {
		f = v
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&32 == 0 {
		goto y
	}
	y = 0
	m.StepsLeft = b - 1
	Fn5351(m, y, 8534204, y)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
x:
	f = 1
	goto b
n:
	j = l0
	goto o
p:
	r = l1
	goto q
a:
	m.StepsLeft = b
	return 0
t:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 4607182418800017408
	t = 5
	goto u
s:
	if g == 8 {
		goto z
	}
	s = -1
A:
	f = s
	goto b
z:
	s = 1
	goto A
v:
	m.StepsLeft = b - 1
	ah = Fn5157(m, l0, e+16)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = ah
	goto w
g:
	m.StepsLeft = b - 1
	Fn5072(m, d)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	f = S
	goto b
B:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aX&-1008 != 0 {
		f = h
		goto b
	}
	S = h
	goto g
h:
	m.StepsLeft = b - 1
	Fn3232(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = R
	goto b
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aQ & -33
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	P = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn3232(m, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
e:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto B
	}
	R = h
	goto h
i:
	h = 1
	goto d
c:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + I
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + I
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(az) < 1073741824 {
		goto D
	}
	m.StepsLeft = b - 1
	aA = Fn121(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	n = aA
j:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(aE) < 1073741824 {
		goto E
	}
	m.StepsLeft = b - 1
	aF = Fn121(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	o = aF
k:
	m.StepsLeft = b - 1
	p = Fn5163(m, n, o)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	L = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn3232(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
l:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	N = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N == 0 {
		R = p
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aP&-1008 != 0 {
		f = p
		goto b
	}
	S = p
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x | 32
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + z
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = as + z
	A = 0
	k = A
	l = A
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if !(l < at) {
		h = 0
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)+180))
	C = *(*int32)(unsafe.Add(a, uint32(au+k)))
	if C == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = d + D
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	G = c + D
	av = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if av == 0 {
		goto H
	}
	if F&255 != 0 {
		goto I
	}
	goto i
f:
	k = k + 4
	l = l + 1
	goto G
I:
	m.StepsLeft = b - 1
	H = Fn5157(m, G, E)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if H != 0 {
		h = H
		goto d
	}
	goto f
H:
	if F&255 != 0 {
		goto i
	}
	goto f
D:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if J != 0 {
		n = J
		goto j
	}
	m.StepsLeft = b - 1
	aC = Fn3113(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	n = aC
	goto j
E:
	K = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if K != 0 {
		o = K
		goto k
	}
	m.StepsLeft = b - 1
	aH = Fn3113(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	o = aH
	goto k
F:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aM&-1008 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5072(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto l
C:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aT&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5072(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3262(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, C, aj, d, D, E, F, r, ak, al, am, s, c, an, g, ao int32
	var t, ap, aq, u, ar, as, at, i, j, G, H, au, av, aw, k, ax int32
	var ay, az, aA, e, aB, I, J, aC, K, aD, aE, aF, L, N, l, aG int32
	var aH, aI, v, O, P, aJ, aK, h, n, o, w, aL, x, aM, aN, aO int32
	var Q, y, z, A, aP, p, R, aQ, aR, aS, aT, S, B, T, U, V int32
	var W, aU, X, Y, q, Z, aV, aW, aX, aY, aZ, a0, aa, ab, a1, ac int32
	var ad, a2, ae, af, ag, a3, a4, a5, f, a6, ah, a7, a8, a9, ba int32
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if ai == 0 {
		s = l0
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if C != 0 {
		r = C
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d = aj
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if D != 0 {
		d = D
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if E == 0 {
		goto m
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(E)+140)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = F
m:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = d
	r = d
k:
	ak = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if ak != 0 {
		s = r
		goto f
	}
	m.StepsLeft = b - 1
	al = Fn3243(m, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	s = al
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s)+196)))
	if an&16 == 0 {
		goto g
	}
	g = l0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+196)))
	t = int32(uint32(ao&16) >> 4)
	if t != 0 {
		k = t
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+132))
	switch ap {
	case 0:
		k = t
		goto c
	case 1:
		goto o
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+136))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+8))
	as = *(*int32)(unsafe.Add(a, uint32(u)+16))
	at = *(*int32)(unsafe.Add(a, uint32(u)+20))
	i = at
	j = as
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 0
	H = base.B2i32(i != G)
	if i == G {
		k = H
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if au == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	aw = Fn3265(m, av)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		k = H
		goto c
	}
q:
	i = i + -1
	j = j + (ar<<1&8 ^ 24)
	goto p
a:
	m.StepsLeft = b
	return
g:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if az == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0+112)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
r:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if e == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3244(m, e+128, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if I == 0 {
		goto t
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(I)+140)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = J
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	K = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3232(m, e)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	if c == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if aG&128 == 0 {
		goto h
	}
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if aH != 1 {
		goto v
	}
h:
	m.StepsLeft = b - 1
	Fn3236(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b
	return
w:
	if k == 0 {
		goto g
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	ay = ax | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(ay)
	m.StepsLeft = b
	return
c:
	goto w
o:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+136))
	g = aq
	goto n
s:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if L == 0 {
		goto d
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(L)+140)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = N
	goto d
u:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aE&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, e)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto d
v:
	v = 0
	O = *(*int32)(unsafe.Add(a, uint32(l)+88))
	if v < O {
		goto x
	}
	P = v
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+64))
	h = base.I32_div_s(aJ-aK, int32(28))
	n = v
	o = -1
	w = 12
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == n {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)+96))
	x = aL + w
	aM = *(*int32)(unsafe.Add(a, uint32(x+-12)))
	if uint32(h) < uint32(aM) {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x+-8)))
	if uint32(h) < uint32(aN) {
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aO) <= uint32(h) {
		Q = o
		goto B
	}
A:
	Q = n
B:
	n = n + 1
	o = Q
	w = w + 16
	goto z
x:
	P = O
	goto y
i:
	y = o + 1
	z = o<<4 | 8
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(A)+96))
	p = aP + z
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(R) <= uint32(h) {
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+64))
	aR = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+aR*28)+4))
	m.StepsLeft = b - 1
	Fn3237(m, l0, c, R)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	S = c + aS
	B = 0
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	if T == B {
		q = B
		Z = B
		goto E
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	if V == U {
		X = U
		Y = T
		goto F
	}
	W = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	X = W
	Y = aU
F:
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	q = Y
	Z = X
E:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+64))
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + aX*28 + -28
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	aZ = aY | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(aZ)
	m.StepsLeft = b - 1
	Fn3245(m, l0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	if aa == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 11253092
	*(*int32)(unsafe.Add(a, _consts[52])) = Z
G:
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	if ab == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn3374(m, ab, q)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn3236(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b
	return
H:
	*(*int32)(unsafe.Add(a, _consts[5])) = q
	goto e
D:
	ac = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if uint32(ac) <= uint32(h) {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)+64))
	a2 = *(*int32)(unsafe.Add(a, uint32(ad+ac*28)+4))
	ae = c + a2
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if af == -1 {
		goto j
	}
	ag = ad + af*28
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+26)))
	if a3&6 == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	m.StepsLeft = b - 1
	Fn5095(m, c+a4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if f == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn3232(m, f)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
b:
	y = y + -1
	z = z + -16
	goto C
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a8&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, f)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, p, q, z, A, d, B, C, e, c, g, r, D, U, V int32
	var f, i, W, E, n, j, k, s, t, X, F, h, G, Y, H, Z int32
	var aa, ab, o, ac, ad, ae, af, I, J, ag, K, ah, ai, aj, u, ak int32
	var al, L, v, am, an, ao, l, w, N, ap, aq, O, ar, as, at, x int32
	var au, av, P, aw, Q, ax, ay, az, y, aA, R int32
	var aB int64
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(S)+64))
	p = T + l2*28
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if uint32(q+-68) < 2 {
		goto e
	}
	z = q + -112
	if 16 < uint32(z) {
		goto q
	}
	if int32(1)<<(uint(z)%32)&65603 != 0 {
		goto e
	}
q:
	switch q + -59 {
	case 0, 2:
		goto e
	default:
		A = p
	}
r:
	d = l1
	B = A
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e = B
	c = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	switch g + -106 {
	case 0, 10, 11, 14:
		goto f
	case 1, 2, 3, 4, 5, 8, 9, 15, 16, 17, 18, 19, 20, 21:
		f = c
		goto a
	case 6, 7, 12, 22:
		goto h
	case 13:
		goto g
	case 23, 24, 25:
		goto i
	default:
	}
	r = g + -50
	if 19 < uint32(r) {
		goto j
	}
	D = int32(1) << (uint(r) % 32)
	if D&229377 != 0 {
		goto f
	}
	if D&788992 != 0 {
		goto h
	}
	if r != 10 {
		goto j
	}
i:
	f = c + 1
a:
	e = e + -28
	c = f
	goto t
e:
	A = p + -28
	goto r
k:
	m.StepsLeft = b
	return
b:
	W = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if W == 0 {
		F = e
		goto l
	}
	E = g
	n = e + -28
	j = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = E & 255
	s = k + -59
	if 10 < uint32(s) {
		goto v
	}
	if int32(1)<<(uint(s)%32)&1541 != 0 {
		goto c
	}
	if s == 1 {
		goto m
	}
v:
	switch k + -128 {
	case 0:
		goto c
	case 1, 2, 3:
		goto m
	default:
	}
	if uint32(k+-112) < 2 {
		goto c
	}
	if k == 118 {
		goto c
	}
	if k != 202 {
		t = j
		goto n
	}
m:
	t = j + 1
n:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n+24))))
	E = X
	n = n + -28
	j = t
	goto u
g:
	if c == 0 {
		i = C
		goto b
	}
	f = c
	goto a
f:
	if c != 0 {
		f = c
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e+26))))
	if U == 1 {
		i = C
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+8)))
	i = V
	goto b
w:
	if g == 165 {
		goto g
	}
	if g != 185 {
		f = c
		goto a
	}
	goto f
j:
	switch g + -199 {
	case 0:
		goto g
	case 1, 2:
		f = c
		goto a
	case 3:
		goto i
	default:
		goto w
	}
h:
	if c != 0 {
		f = c + -1
		goto a
	}
	i = 0
	goto b
l:
	if i == 0 {
		goto x
	}
	h = d + 57
	G = i
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Y == 0 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if H != Z {
		o = H
		goto A
	}
	m.StepsLeft = b - 1
	Fn5088(m, l3)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = ab
A:
	ac = *(*int32)(unsafe.Add(a, uint32(h+-5)))
	ad = *(*int32)(unsafe.Add(a, uint32(h+-9)))
	ae = *(*int32)(unsafe.Add(a, uint32(h+-1)))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = af + 16
z:
	I = G + -1
	if I != 0 {
		h = h + 16
		G = I
		goto y
	}
x:
	J = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if J&2097152 == 0 {
		L = J
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if K != ah {
		u = K
		goto C
	}
	m.StepsLeft = b - 1
	Fn5088(m, l3)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)))
	u = aj
C:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ak + 16
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	L = al
B:
	if L&134217728 == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+44))
	am = *(*int32)(unsafe.Add(a, uint32(v)+8))
	an = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+20))
	l = an
	w = ao
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto o
	}
	N = l + 8
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ap == 0 {
		goto p
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l+9))))
	if aq == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if O != ar {
		x = O
		goto E
	}
	m.StepsLeft = b - 1
	Fn5088(m, l3)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = at
E:
	aB = *(*int64)(unsafe.Add(a, uint32(l)))
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(x))) = aB
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = av + 16
p:
	l = l + (am<<1&8 ^ 24)
	w = w + -1
	goto D
c:
	if j == 0 {
		F = n
		goto l
	}
	t = j + -1
	goto n
d:
	m.StepsLeft = b
	return
o:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(P)+6)))
	if aw&64 == 0 {
		goto F
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if Q != ax {
		y = Q
		goto G
	}
	m.StepsLeft = b - 1
	Fn5088(m, l3)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = az
G:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(y))) = P + -48
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aA + 16
F:
	R = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if R != 0 {
		d = R
		B = F
		goto s
	}
	goto k
	goto k
}
func Fn3654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, z, A, Q, B, R, S, T, l, U, V, W, n, C, D, X int32
	var Y, Z, o, aa, ab, c, ac, E, ad, d, p, ae, F, af, ag, ah int32
	var f, ai, aj, ak, al, am, q, an, g, ao, ap, aq, h, i, ar, G int32
	var as, at, au, j, av, aw, ax, ay, az, H, aA, I, aB, aC, aD, r int32
	var aE, s, aF, aG, J, K, t, aH, aI, aJ, L, N, u, v, aK, aL int32
	var w, aM, aN, O, x, aO, P, aP, aQ, aR, y, aS, aT, aU, aV, k int32
	var aW int64
	e = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == e {
		k = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A&2097152 == 0 {
		n = z
		C = A
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if B != R {
		l = B
		goto h
	}
	m.StepsLeft = b - 1
	Fn5088(m, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = T
h:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = U + 16
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = V
	C = W
g:
	if C&4194304 == 0 {
		c = n
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if D != X {
		o = D
		goto j
	}
	m.StepsLeft = b - 1
	Fn5088(m, l2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = Z
j:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(o))) = n + -48
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa + 16
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = ab
i:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac == 1 {
		k = e
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if E&1048576 != 0 {
		q = E
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d = l0 + 57
	p = ad
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto l
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ae == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if F != af {
		f = F
		goto n
	}
	m.StepsLeft = b - 1
	Fn5088(m, l2)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = ah
n:
	ai = *(*int32)(unsafe.Add(a, uint32(d+-5)))
	aj = *(*int32)(unsafe.Add(a, uint32(d+-9)))
	ak = *(*int32)(unsafe.Add(a, uint32(d+-1)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = al + 16
m:
	d = d + 16
	p = p + -1
	goto k
b:
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
e:
	if q&524288 == 0 {
		H = q
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = 4
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	h = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an<<(uint(g)%32)-ao<<(uint(g)%32) == h {
		goto p
	}
	i = l0 + ap<<(uint(g)%32) + aq<<(uint(g)%32) + h
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i+57))))
	if ar == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if G != as {
		j = G
		goto r
	}
	m.StepsLeft = b - 1
	Fn5088(m, l2)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = au
r:
	av = *(*int32)(unsafe.Add(a, uint32(i+48)))
	aw = *(*int32)(unsafe.Add(a, uint32(i+52)))
	ax = *(*int32)(unsafe.Add(a, uint32(i+56)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay + 16
q:
	h = h + 16
	goto o
l:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = am
	goto e
f:
	if H&134217728 == 0 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if I != aB {
		r = I
		goto t
	}
	m.StepsLeft = b - 1
	Fn5088(m, l2)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = aD
t:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aE + 16
s:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+24)))
	if aF != 149 {
		J = s
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, _consts[52]))
	J = aG
u:
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	t = base.I32_div_s(J-K, int32(28))
	if l1 == 0 {
		L = s
		N = K
		goto v
	}
	m.StepsLeft = b - 1
	Fn3649(m, l0, l1, t, l2)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = aJ
	N = aI
v:
	if L == N {
		goto c
	}
	u = 0
	v = 8
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(aK) <= uint32(u) {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+92))
	w = aL + v
	aM = *(*int32)(unsafe.Add(a, uint32(w+-4)))
	if uint32(t) < uint32(aM) {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aN) <= uint32(t) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(w+-8)))
	if O&6 != 0 {
		goto d
	}
	x = l0 + O&-8
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aO == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if P != aP {
		y = P
		goto x
	}
	m.StepsLeft = b - 1
	Fn5088(m, l2)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = aR
x:
	aW = *(*int64)(unsafe.Add(a, uint32(x)))
	aS = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(y))) = aW
	aT = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aT + 16
d:
	u = u + 1
	v = v + 12
	goto w
p:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = az
	goto f
c:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aU&16 == 0 {
		k = e
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = aV
	goto b
}
func Fn3836(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, g, V, q, y, z, W, l, o, A, B, C, D, c, E, F int32
	var h, X, G, H, Y, I, Z, aa, ab, J, ac, ad, ae, af, K, ag int32
	var ah, ai, aj, ak, i, al, am, an, ao, ap, L, aq, ar, d, j, as int32
	var N, at, au, av, aw, r, ax, e, ay, p, az, aA, s, aB, aC, aD int32
	var aE, aF, O, aG, t, aH, f, u, aI, P, aJ, n, aK, v, aL, aM int32
	var w, Q, aN, k, aO, R, aP, aQ, aR, aS, aT, aU, x, aV, S, aW int32
	var T, aX, aY, aZ int32
	U = m.G0
	g = U - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + V
	y = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if y != 12 {
		l = q
		o = y
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	l = z
	o = W
l:
	A = o & 255
	if A != 7 {
		goto m
	}
	d = l
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(as) {
		goto n
	}
	r = j
g:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3840(m, r, ax, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if az == 0 {
		f = e
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aA != 10 {
		t = e
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aB == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	m.StepsLeft = b - 1
	aE = Fn3635(m, e, p, 1, int32(uint32(aD)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	n = aE
i:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aM
	Q = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if Q&65280 == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aN + 1
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	R = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5094(m, k)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aV == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	aW = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn5094(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aZ + 56
d:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aS == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 1
	goto b
m:
	if A != 10 {
		c = l
		E = o
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		d = C
		goto c
	}
	c = C
	E = D
q:
	F = E & 255
	switch F + -6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if 2 < uint32(F) {
		goto t
	}
	if o&255 != 10 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if ag == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ah = Fn3623(m, K)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj&6 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
	goto b
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, c, ad, ae, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
s:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = X + G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if Y == G {
		goto u
	}
	I = 0
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3837(m, h, H+I, Z, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	J = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
u:
	I = 16
	goto v
a:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
f:
	m.StepsLeft = b - 1
	i = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if am != 2 {
		d = c
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	L = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, i)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
n:
	m.StepsLeft = b - 1
	N = Fn5221(m, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if au&64 != 0 {
		r = N
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = av + -1
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aw
	goto g
e:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if P&65280 == 0 {
		n = f
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ + 1
	n = f
	goto i
h:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aH
	f = t
	goto e
o:
	O = s + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aG == 0 {
		f = O
		goto e
	}
	t = O
	goto h
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aQ&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, k)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3844(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, g, V, q, z, A, W, l, o, B, C, D, E, c, F, G int32
	var h, X, Y, Z, aa, ab, H, ac, ad, ae, af, I, ag, ah, ai, aj int32
	var ak, i, al, am, an, ao, ap, J, aq, ar, d, j, as, K, at, au int32
	var av, aw, r, ax, e, ay, p, az, aA, s, aB, aC, aD, aE, aF, L int32
	var aG, t, aH, f, u, aI, N, aJ, n, aK, v, aL, aM, w, O, aN int32
	var k, aO, P, aP, aQ, aR, aS, aT, aU, x, aV, Q, aW, R, aX, aY int32
	var aZ, y, a0, S, a1, T, a2, a3, a4 int32
	U = m.G0
	g = U - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + V
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if z != 12 {
		l = q
		o = z
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	l = A
	o = W
m:
	B = o & 255
	if B != 7 {
		goto n
	}
	d = l
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(as) {
		goto o
	}
	r = j
g:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3845(m, r, l0+ax, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if az == 0 {
		f = e
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aA != 10 {
		t = e
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aB == 0 {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	m.StepsLeft = b - 1
	aE = Fn3635(m, e, p, 1, int32(uint32(aD)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	n = aE
i:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aM
	O = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if O&65280 == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aN + 1
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	P = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5094(m, k)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aV == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn5094(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = l0 + aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if a0 == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	a1 = *(*int32)(unsafe.Add(a, uint32(S)))
	T = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn5094(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return a4 + 56
d:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aS == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 1
	goto b
n:
	if B != 10 {
		c = l
		F = o
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	D = C + 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if E == 7 {
		d = D
		goto c
	}
	c = D
	F = E
r:
	G = F & 255
	switch G + -6 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	if 2 < uint32(G) {
		goto u
	}
	if o&255 != 10 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if ag == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ah = Fn3623(m, I)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj&6 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
	goto b
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, c, l0+ad, ae, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
t:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3837(m, h, l0+Y, Z, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	H = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
f:
	m.StepsLeft = b - 1
	i = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if am != 2 {
		d = c
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	J = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, i)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
o:
	m.StepsLeft = b - 1
	K = Fn5221(m, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if au&64 != 0 {
		r = K
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = av + -1
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aw
	goto g
e:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if N&65280 == 0 {
		n = f
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ + 1
	n = f
	goto i
h:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aH
	f = t
	goto e
p:
	L = s + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aG == 0 {
		f = L
		goto e
	}
	t = L
	goto h
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aQ&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, k)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, g, U, l, p, A, B, C, c, r, h, V, D, E, W, F int32
	var G, s, H, X, Y, Z, aa, I, ab, ac, ad, ae, af, i, ag, ah int32
	var ai, aj, ak, J, al, am, an, t, ao, ap, K, aq, d, j, ar, L int32
	var as, at, au, av, u, aw, e, ax, N, O, ay, az, n, aA, aB, v int32
	var aC, aD, aE, aF, aG, P, aH, w, aI, f, aJ, aK, q, x, aL, Q int32
	var aM, o, aN, y, aO, aP, z, R, aQ, k, aR, S, aS, aT, aU, aV int32
	var aW, aX int32
	T = m.G0
	g = T - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + U
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if p != 7 {
		goto l
	}
	d = l
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(ar) {
		goto m
	}
	u = j
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3840(m, u, aw, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	O = l0 + N
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if ay != 0 {
		n = O
		goto n
	}
	m.StepsLeft = b - 1
	Fn3627(m, N, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = 11252440
n:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aA == 0 {
		f = e
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aB != 10 {
		w = e
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aC == 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.StepsLeft = b - 1
	aF = Fn3635(m, e, n, 8, int32(uint32(aE)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	o = aF
j:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + aP
	R = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if R&65280 == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ + 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	S = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5094(m, k)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aX + 56
d:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aV == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aW)+8)) = 1
	goto b
l:
	if p != 10 {
		c = l
		r = p
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		d = B
		goto c
	}
	c = B
	r = C
q:
	switch r + -6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if 2 < uint32(r) {
		goto t
	}
	if p != 10 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if ab == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ac = Fn3623(m, I)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae&6 == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	Fn3837(m, h, E+F, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	K = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	Fn3627(m, G, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	t = 11252440
	goto g
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, c, Y, l0+Z, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V + D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if W == D {
		goto v
	}
	F = 0
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if H == 0 {
		goto u
	}
	if H != 10 {
		t = s
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	t = X + 8
	goto g
v:
	F = 16
	goto w
a:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
f:
	m.StepsLeft = b - 1
	i = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ah != 2 {
		d = c
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ai + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	J = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, i)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
m:
	m.StepsLeft = b - 1
	L = Fn5221(m, j)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if at&64 != 0 {
		u = L
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = au + -1
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	u = av
	goto h
e:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aJ != 10 {
		q = n
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aK + 8
x:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if Q&65280 == 0 {
		o = f
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aM + 1
	o = f
	goto j
i:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aI
	f = w
	goto e
o:
	P = v + 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aH == 0 {
		f = P
		goto e
	}
	w = P
	goto i
p:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aT&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, k)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, af, ag, f, ah, g, ai, d, s, j, F, G, H, aj, t int32
	var ak, al, am, an, ao, u, ap, I, v, aq, J, ar, as, at, au, k int32
	var K, av, aw, L, N, ax, w, n, x, ay, O, P, y, Q, o, p int32
	var az, R, aA, aB, S, z, T, A, B, U, aC, aD, C, aE, aF, aG int32
	var l, aH, aI, q, aJ, aK, aL, aM, aN, V, aO, e, W, aP, r, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, X, aY, aZ, i, a0, D, a1, a2, E int32
	var Y, a3, h, a4, Z, a5, aa, a6, ab, a7, ac, ad, a8 int32
	var a9 int64
	ae = m.G0
	c = ae - 32
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = af + ag&-2
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah != ai {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s < 16 {
		goto p
	}
	j = f + s
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if F == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	if d != 0 {
		goto q
	}
	e = 0
b:
	W = 11252440
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch aP + -12 {
	case 0:
		goto r
	default:
	case 3:
		i = W
		goto f
	}
	X = 0
	m.StepsLeft = b - 1
	Fn5351(m, X, 8409668, X)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	i = W
f:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if a0 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	E = l4 + a2
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	if Y&65280 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a3 + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5094(m, h)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+36))
	m.StepsLeft = b - 1
	C = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, U, 1, g)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if C != 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	m.StepsLeft = b - 1
	l = m.T0[aG].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, U, 1, g, c+16)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if l != c+16 {
		goto u
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aI != 10 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if aJ != 1 {
		goto e
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l))) = a9
	m.StepsLeft = b - 1
	Fn5410(m, q)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = aO
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto c
p:
	if 0 < s {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if k == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(K) < 2 {
		w = k
		goto v
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if av&64 != 0 {
		L = k
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = K + -1
	aw = *(*int32)(unsafe.Add(a, uint32(f)+24))
	L = aw
w:
	m.StepsLeft = b - 1
	N = Fn5221(m, L)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = N
	w = N
v:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+12))
	O = *(*int32)(unsafe.Add(a, uint32(n)+8))
	P = *(*int32)(unsafe.Add(a, uint32(x+(ay|O)<<2)))
	if P == -1 {
		goto i
	}
	y = x + P
	Q = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if Q == n {
		A = y
		goto j
	}
	o = y
	p = Q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if az != O {
		goto g
	}
	if p == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R != aA {
		goto g
	}
	m.StepsLeft = b - 1
	aB = Fn7207(m, p+16, n+16, R)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		A = o
		goto j
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if S == -1 {
		goto i
	}
	z = x + S
	T = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if T != n {
		o = z
		p = T
		goto x
	}
	A = z
j:
	B = A
y:
	if B == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	e = d
	goto b
q:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G&7296 == 0 {
		e = d
		goto b
	}
	if G&128 != 0 {
		I = F
		goto z
	}
	H = *(*int32)(unsafe.Add(a, _consts[95]))
	if H != 0 {
		t = H
		goto A
	}
	m.StepsLeft = b - 1
	aj = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	t = aj
A:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ak != t {
		goto B
	}
	u = 1
k:
	if u != 0 {
		e = d
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	I = ap
z:
	if I&255 != 8 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if J&65280 == 0 {
		e = d
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ar + 1
	e = d
	goto b
B:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if al&8 == 0 {
		u = 0
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	an = *(*int32)(unsafe.Add(a, uint32(am)+20))
	m.StepsLeft = b - 1
	ao = Fn3122(m, an, t)
	a = m.M
	b = m.StepsLeft
	u = ao
	goto k
C:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if as&128 == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn3586(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	e = d
	goto b
D:
	m.StepsLeft = b - 1
	Fn3589(m, d, 8392362)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au == 0 {
		goto E
	}
a:
	m.StepsLeft = b
	return
i:
	B = 0
	goto y
l:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	goto e
t:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aN != 15 {
		V = C
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto e
u:
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	if aM == 0 {
		V = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto e
r:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if aQ&1 == 0 {
		goto m
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aR == 10 {
		goto m
	}
	m.StepsLeft = b - 1
	aS = Fn3948(m, r, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	i = aS
	goto f
m:
	if e == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aU&33554431 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aV = Fn3981(m, e, r, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	i = aV
	goto f
n:
	m.StepsLeft = b - 1
	Fn3949(m, r, l2, c+12)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	i = r
	goto f
s:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa != 26 {
		ac = h
		ad = aa
		goto F
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if a6&2 == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = ab
	ad = a7
F:
	if ad&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, ac)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4028(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, d, i, I, J, K, L, p, N, O, P, f, Q, R int32
	var S, T, h, U, q, j, V, W, g, X, Y, Z, r, aa, ab, ac int32
	var ad, ae, k, e, af, s, ag, ah, ai, aj, l, ak, al, am, an, t int32
	var ao, ap, aq, ar, as, at, n, au, av, aw, ax, u, ay, az, v, aA int32
	var aB, aC, aD, w, aE, aF, x, aG, y, aH, z, aI, aJ, A, aK, aL int32
	var o, aM, B, aN, C, aO, aP, aQ int32
	var aR, aS, D, E, F float64
	var aT int64
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l0 + G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + H
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch i + -4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i != j {
		goto l
	}
	aT = *(*int64)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(c))) = aT
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aQ + 28
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aM == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if P != 6 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Q&64 != 0 {
		h = f
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
	h = f
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if U&64 != 0 {
		goto n
	}
	q = 262
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	goto b
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if N != 5 {
		goto p
	}
	aR = *(*float64)(unsafe.Add(a, uint32(d)))
	D = aR
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(c))) = D
	goto b
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if I != 4 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	p = J
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	goto b
r:
	m.StepsLeft = b - 1
	K = Fn5109(m, d, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		p = K
		goto s
	}
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	aS = Fn5122(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	D = aS
	goto q
m:
	m.StepsLeft = b - 1
	S = Fn5123(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = S
	goto f
n:
	q = 6
	goto o
l:
	if i != 7 {
		goto t
	}
	switch j + -5 {
	case 0:
		goto u
	case 1, 2:
		goto c
	case 3:
		goto v
	default:
	}
	if j == 1 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(c))) = 10170688
		goto b
	}
c:
	m.StepsLeft = b - 1
	y = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	m.StepsLeft = b - 1
	z = Fn5239(m, y, 0, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if aJ == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
	goto b
t:
	ap = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	aq = Fn3221(m, ap)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch as + -1 {
	case 0:
		goto b
	default:
	case 4:
		goto w
	case 6:
		goto x
	}
g:
	m.StepsLeft = b - 1
	v = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = v
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	m.StepsLeft = b - 1
	w = Fn5228(m, v, aD, d)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aF == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aG + 1
	goto b
v:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Y = *(*int32)(unsafe.Add(a, _consts[97]))
	if X == Y {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if Z != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+100))
	if aa != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)+56))
	if ab != 86 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ac&-1073741824 == 1073741824 {
		goto d
	}
	m.StepsLeft = b - 1
	ad = Fn3114(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	goto b
u:
	E = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(E, E) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5112(m, 7)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
d:
	k = 1
	m.StepsLeft = b - 1
	e = Fn3173(m, d, k)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if e == 0 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if ah != 0 {
		l = k
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ai != 10147600 {
		l = k
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	l = int32(uint32(aj&32) >> 5)
h:
	m.StepsLeft = b - 1
	ak = Fn5284(m, e, l)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if am&64 != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	t = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5253(m, e)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10170688
	goto b
w:
	F = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(F, F) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5112(m, 8)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto g
x:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	n = Fn5283(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if av&64 == 0 {
		u = n
		goto z
	}
	m.StepsLeft = b - 1
	aw = Fn5221(m, n)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	u = aw
z:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = u
	goto b
}
func Fn4030(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, q, r, N, O, d, c, j, P, Q, R, S, s, T, U, V int32
	var g, W, X, Y, Z, i, aa, t, u, v, ab, k, e, l, ac, w int32
	var ad, x, ae, h, af, ag, ah, y, ai, aj, ak, al, am, n, f, an int32
	var z, ao, ap, aq, ar, o, as, at, au, av, A, aw, ax, ay, az, aA int32
	var aB, p, aC, aD, aE, aF, B, aG, aH, C, aI, aJ, aK, aL, D, aM int32
	var aN, E, aO, F, aP, G, aQ, aR, H, aS, aT int32
	var aU, aV, I, J, K float64
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + q
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if N != 0 {
		d = r
		goto h
	}
	m.StepsLeft = b - 1
	Fn3627(m, q, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = 11252440
h:
	c = l0 + L
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch j + -4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if u != 10 {
		k = u
		e = d
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	k = ab
	e = v + 8
l:
	if j != k&255 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if w&65280 == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
b:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aT + 28
a:
	m.StepsLeft = b
	return 0
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if V != 6 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if W&64 != 0 {
		i = g
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
	i = g
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aa&64 != 0 {
		goto o
	}
	t = 262
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	goto b
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T != 5 {
		goto q
	}
	aU = *(*float64)(unsafe.Add(a, uint32(d)))
	I = aU
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(c))) = I
	goto b
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if P != 4 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	s = Q
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	goto b
s:
	m.StepsLeft = b - 1
	R = Fn5109(m, d, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = R
	goto t
q:
	m.StepsLeft = b - 1
	aV = Fn5122(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	I = aV
	goto r
n:
	m.StepsLeft = b - 1
	Y = Fn5123(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = Y
	goto e
o:
	t = 6
	goto p
m:
	if j != 7 {
		goto u
	}
	x = k & 255
	switch x + -5 {
	case 0:
		goto v
	case 1, 2:
		goto c
	case 3:
		goto w
	default:
	}
	if x == 1 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(c))) = 10170688
		goto b
	}
c:
	m.StepsLeft = b - 1
	F = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	m.StepsLeft = b - 1
	G = Fn5239(m, F, 0, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if aR == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aS + 1
	goto b
u:
	ax = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	ay = Fn3221(m, ax)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch aA + -1 {
	case 0:
		goto b
	default:
	case 4:
		goto x
	case 6:
		goto y
	}
f:
	m.StepsLeft = b - 1
	C = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = C
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	m.StepsLeft = b - 1
	D = Fn5228(m, C, aL, e)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if aN == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aO + 1
	goto b
w:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ag = *(*int32)(unsafe.Add(a, _consts[97]))
	if af == ag {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ah != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(y)+100))
	if ai != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y)+56))
	if aj != 86 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ak&-1073741824 == 1073741824 {
		goto d
	}
	m.StepsLeft = b - 1
	al = Fn3114(m, h)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	goto b
v:
	J = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(J, J) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5112(m, 7)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
d:
	n = 1
	m.StepsLeft = b - 1
	f = Fn3173(m, e, n)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if f == 0 {
		goto z
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if ap != 0 {
		o = n
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if aq != 10147600 {
		o = n
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	o = int32(uint32(ar&32) >> 5)
g:
	m.StepsLeft = b - 1
	as = Fn5284(m, f, o)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if au&64 != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	A = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5253(m, f)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10170688
	goto b
x:
	K = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(K, K) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5112(m, 8)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto f
y:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	p = Fn5283(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aD&64 == 0 {
		B = p
		goto A
	}
	m.StepsLeft = b - 1
	aE = Fn5221(m, p)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	B = aE
A:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aG)+24)) = B
	goto b
}
func Fn4057(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, ae, af, ag, ah, ai, u, j, aj, v, ak, al, am, an, ao int32
	var ap, aq, w, x, e, ar, n, k, f, as, at, y, au, av, z, o int32
	var A, aw, B, C, g, D, E, F, G, H, I, J, K, ax, L, p int32
	var N, O, q, ay, az, P, Q, aA, R, aB, aC, aD, aE, S, T, aF int32
	var U, aG, aH, aI, V, h, W, aJ, X, aK, Y, aL, aM, Z, aN, aO int32
	var aP, l, r, aQ, i, aR, aa, aS, aT, aU, aV, aW, ab, s, aX, aY int32
	var aZ, a0, t, a1, ac, ad int32
	var a2 int64
	_ = aW
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if af&8 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3601(m, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	if ah == 0 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if ai&64 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = u + -48
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	v = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if v != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3232(m, j)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an&6 == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ao)+8)) = 0
f:
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if V == 0 {
		goto l
	}
	h = c + 48
	W = V
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if aJ == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
g:
	Z = W + -1
	if Z != 0 {
		h = h + 16
		W = Z
		goto m
	}
l:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if aN&8 == 0 {
		l = l0
		r = l1
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3653(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	l = l0
	r = l1
h:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aQ&32 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3232(m, i)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
d:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aV&4 == 0 {
		goto o
	}
	aW = 312
	ab = *(*int32)(unsafe.Add(a, _consts[98]))
	s = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, _consts[99])) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, _consts[100])) = aY
	*(*int32)(unsafe.Add(a, _consts[98])) = s
	m.StepsLeft = b - 1
	Fn5416(m, ab)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
p:
	a0 = *(*int32)(unsafe.Add(a, _consts[5]))
	if a0 == 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if a1 == 149 {
		ad = t
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = t
	ac = 11253092
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	m.StepsLeft = b
	return ac
e:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ap != 2 {
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	w = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + aq
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(e) <= uint32(ar) {
		goto s
	}
	if x&262144 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(k)+20))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if as&1 != 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = at + f*28
t:
	y = n << 4
	au = *(*int32)(unsafe.Add(a, uint32(k)+44))
	av = *(*int32)(unsafe.Add(a, uint32(k)+56))
	z = au + av
	if z != f {
		goto u
	}
	o = c + y + 41
	A = f - n
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aw != 0 {
		goto j
	}
	B = A + 1
	if B != 0 {
		o = o + -16
		A = B
		goto v
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(L) <= uint32(e) {
		goto w
	}
	p = e<<4 + c + 56
	N = e - L
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	O = N + 1
	if O != 0 {
		p = p + 16
		N = O
		goto x
	}
w:
	q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if q&1 == 0 {
		P = q
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	az = *(*int32)(unsafe.Add(a, uint32(ay+q)))
	P = az
y:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P
	*(*int32)(unsafe.Add(a, _consts[3])) = c
	Q = *(*int32)(unsafe.Add(a, _consts[101]))
	if Q != 1426 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return aA | 1
a:
	m.StepsLeft = b
	return 0
k:
	al = *(*int32)(unsafe.Add(a, uint32(u+-44)))
	if al&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, j)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[3])) = c
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = l0 + aE
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 1
	T = *(*int32)(unsafe.Add(a, _consts[102]))
	if T != 0 {
		U = T
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+52))
	U = aF
A:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32, int32))(m, c, S)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if aH != 1 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3642(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, _consts[3])) = l0
	goto f
s:
	if x&256 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + e*28
	goto b
j:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ax | 524288
	goto b
u:
	C = f - n
	g = c + y
	D = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = g + (z-f)<<4
	F = 40
	G = g + F
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(E+F))) = H
	I = 32
	a2 = *(*int64)(unsafe.Add(a, uint32(g+I)))
	*(*int64)(unsafe.Add(a, uint32(E+I))) = a2
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	J = H | D
	K = C + 1
	if K != 0 {
		C = K
		g = g + -16
		D = J
		goto C
	}
	if J&65280 == 0 {
		goto b
	}
	goto j
z:
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC | 131072
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	l = R
	r = aB
	goto h
n:
	aT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aT&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, i)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto d
o:
	*(*int32)(unsafe.Add(a, _consts[99])) = c
	goto p
i:
	m.StepsLeft = b
	return ad
q:
	ad = r + 28
	goto i
}
func Fn4120(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, l, D, e, r, X, n, Y, Z, aa, ab, v, E, ac, o, ad int32
	var F, ae, G, af, c, ag, f, ah, h, w, x, ai, s, H, t, aj int32
	var y, z, I, u, k, ak, J, K, al, L, i, am, an, ao, ap, p int32
	var A, aq, ar, as, at, au, N, av, aw, ax, ay, q, az, aA, aB, aC int32
	var aD, aE, j, aF, aG, aH, aI, aJ, aK, O, aL, P, aM, aN, g, Q int32
	var aO, aP, aQ, aR, aS, B, aT, R, aU, S, aV, aW, aX, T int32
	var aY int64
	var d, U, C, V float64
	_, _ = aB, aQ
	W = m.G0
	l = W - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + D
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if X&1 == 0 {
		goto k
	}
	if r == 10 {
		goto l
	}
	if r != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
m:
	m.StepsLeft = b - 1
	n = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	aY = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aY
	c = e
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + ag
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch ah + -1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	default:
	case 8:
		goto u
	case 9:
		goto v
	}
	m.StepsLeft = b - 1
	Fn4125(m, f)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aK == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
e:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if aT == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn5094(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
g:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = aX + 28
w:
	m.G0 = l + 16
	m.StepsLeft = b
	return T
l:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = af + 1
	c = e
	goto f
k:
	if r != 0 {
		v = e
		E = r
		goto x
	}
	m.StepsLeft = b - 1
	Fn3627(m, D, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	v = 11252440
	E = ab
x:
	if E&255 != 10 {
		o = v
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	o = ac + 8
y:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ad == 0 {
		c = o
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
	c = o
	goto f
a:
	m.StepsLeft = b
	return 0
h:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+aO)))
	m.StepsLeft = b - 1
	aQ = Fn5242(m, aP, Q, c)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	Q = g
	goto h
u:
	m.StepsLeft = b - 1
	Fn3616(m, f)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	g = aI
	goto b
q:
	g = 1
	goto b
p:
	g = 0
	goto b
s:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.I64_reinterpret_f64(d)&9223372036854775807 < 9218868437227405312 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	j = 0
i:
	if base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		g = j
		goto b
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		g = j
		goto b
	}
	if base.F64_eq(d, base.F64_convert_i32_s(j)) != 0 {
		g = j
		goto b
	}
	m.StepsLeft = b - 1
	Fn5105(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	g = j
	goto b
d:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l0+az)))
	m.StepsLeft = b - 1
	aB = Fn5226(m, aA, q, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto e
o:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A&65280 == 0 {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
A:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	if at == 0 {
		goto B
	}
	if A&65280 == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	N = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = ax
	goto w
v:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	f = ao + 8
	goto n
r:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	g = an
	goto b
t:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < w {
		q = h
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 47 < w {
		goto C
	}
	if w != 45 {
		q = h
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((ai+-58)&255) < 246 {
		q = h
		goto d
	}
C:
	s = h + 16
	H = l + 12
	t = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	y = base.B2i32(aj == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(s+y))))
	if uint32(x) < 2 {
		goto D
	}
	if z == 48 {
		i = t
		goto c
	}
D:
	I = x - y
	if 10 < I {
		i = t
		goto c
	}
	if z < 51 {
		goto E
	}
	if I == 10 {
		i = t
		goto c
	}
E:
	u = y + 1
	k = z + -48
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	if x != u {
		goto G
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ak != 45 {
		goto H
	}
	J = 0
	if k+-1 < J {
		i = J
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0 - k
I:
	i = 1
c:
	if i == 0 {
		q = h
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Q = am
	goto h
G:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s+u))))
	L = (al + -48) & 255
	if 9 < uint32(L) {
		i = t
		goto c
	}
	u = u + 1
	k = k*10 + L
	goto F
H:
	K = 0
	if k < K {
		i = K
		goto c
	}
	goto I
B:
	ay = *(*int32)(unsafe.Add(a, _consts[54]))
	q = ay
	goto d
z:
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto J
	}
	if base.F64_lt(d, float64(-2.147483648e+09)) == 0 {
		goto K
	}
J:
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	U = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), U)), d)
	if base.F64_lt(C, float64(0)) != 0 {
		goto L
	}
	V = C
M:
	j = base.I32_trunc_sat_f64_u(V)
	goto i
K:
	j = base.I32_trunc_sat_f64_s(d)
	goto i
L:
	V = base.F64_add(base.F64_ceil(C), U)
	goto M
}
func Fn4124(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, n, C, e, r, U, o, V, W, X, Y, v, D, Z, p, aa int32
	var E, ab, F, ac, c, ad, f, ae, h, w, x, af, s, G, t, ag int32
	var y, z, H, u, k, ah, I, J, ai, K, i, aj, ak, al, am, q int32
	var A, an, ao, ap, aq, ar, L, as, at, au, av, aw, ax, j, ay, az int32
	var aA, aB, aC, aD, l, aE, aF, aG, aH, aI, aJ, N, aK, O, aL, aM int32
	var g, P, aN, aO, aP, aQ, aR, Q int32
	var aS int64
	var d, R, B, S float64
	_, _ = aG, aP
	T = m.G0
	n = T - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + C
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if U&1 == 0 {
		goto j
	}
	if r == 10 {
		goto k
	}
	if r != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
l:
	m.StepsLeft = b - 1
	o = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	aS = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aS
	c = e
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + ad
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch ae {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	default:
	case 9:
		goto u
	case 10:
		goto v
	}
	m.StepsLeft = b - 1
	Fn4125(m, f)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aJ == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
e:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = aR + 28
w:
	m.G0 = n + 16
	m.StepsLeft = b
	return Q
k:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
	c = e
	goto f
j:
	if r != 0 {
		v = e
		D = r
		goto x
	}
	m.StepsLeft = b - 1
	Fn3627(m, C, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	v = 11252440
	D = Y
x:
	if D&255 != 10 {
		p = v
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	p = Z + 8
y:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aa == 0 {
		c = p
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
	c = p
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l0+aN)))
	m.StepsLeft = b - 1
	aP = Fn5242(m, aO, P, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	P = g
	goto g
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+aE)))
	m.StepsLeft = b - 1
	aG = Fn5226(m, aF, l, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto e
n:
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[54]))
	l = aD
	goto c
u:
	m.StepsLeft = b - 1
	Fn3616(m, f)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	g = aB
	goto b
q:
	g = 1
	goto b
p:
	g = 0
	goto b
s:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.I64_reinterpret_f64(d)&9223372036854775807 < 9218868437227405312 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	j = 0
h:
	if base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		g = j
		goto b
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		g = j
		goto b
	}
	if base.F64_eq(d, base.F64_convert_i32_s(j)) != 0 {
		g = j
		goto b
	}
	m.StepsLeft = b - 1
	Fn5105(m, d)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = j
	goto b
o:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A&65280 == 0 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
A:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	if aq == 0 {
		goto B
	}
	if A&65280 == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	L = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	if L != 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
i:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = au
	goto w
v:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	f = al + 8
	goto m
r:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	g = ak
	goto b
t:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < w {
		l = h
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 47 < w {
		goto C
	}
	if w != 45 {
		l = h
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((af+-58)&255) < 246 {
		l = h
		goto c
	}
C:
	s = h + 16
	G = n + 12
	t = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	y = base.B2i32(ag == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(s+y))))
	if uint32(x) < 2 {
		goto D
	}
	if z == 48 {
		i = t
		goto d
	}
D:
	H = x - y
	if 10 < H {
		i = t
		goto d
	}
	if z < 51 {
		goto E
	}
	if H == 10 {
		i = t
		goto d
	}
E:
	u = y + 1
	k = z + -48
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	if x != u {
		goto G
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ah != 45 {
		goto H
	}
	I = 0
	if k+-1 < I {
		i = I
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0 - k
I:
	i = 1
d:
	if i == 0 {
		l = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	P = aj
	goto g
G:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s+u))))
	K = (ai + -48) & 255
	if 9 < uint32(K) {
		i = t
		goto d
	}
	u = u + 1
	k = k*10 + K
	goto F
H:
	J = 0
	if k < J {
		i = J
		goto d
	}
	goto I
B:
	av = *(*int32)(unsafe.Add(a, _consts[54]))
	l = av
	goto c
z:
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto J
	}
	if base.F64_lt(d, float64(-2.147483648e+09)) == 0 {
		goto K
	}
J:
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), R)), d)
	if base.F64_lt(B, float64(0)) != 0 {
		goto L
	}
	S = B
M:
	j = base.I32_trunc_sat_f64_u(S)
	goto h
K:
	j = base.I32_trunc_sat_f64_s(d)
	goto h
L:
	S = base.F64_add(base.F64_ceil(B), R)
	goto M
}
func Fn4137(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, h, ae, t, E, F, af, p, u, ag, G, H, I, J, K, v int32
	var L, ah, ai, aj, N, ak, O, P, al, am, k, i, an, Q, ao, ap int32
	var aq, ar, d, e, as, f, w, x, at, q, R, r, au, y, z, S int32
	var s, j, av, T, U, aw, V, g, ax, ay, az, aA, aB, aC, aD, l int32
	var aE, aF, aG, W, aH, aI, aJ, n, aK, aL, aM, aN, aO, aP, o, A int32
	var aQ, aR, aS, B, aT, X, aU, Y, aV, aW, aX, C, aY, Z, aZ, aa int32
	var a0, a1, a2 int32
	var c, ab, D, ac float64
	_, _ = aK, aQ
	ad = m.G0
	h = ad - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + ae
	E = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if E != 12 {
		p = t
		u = E
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	p = F
	u = af
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = l0 + ag
	switch u&255 + -7 {
	case 0:
		k = p
		goto h
	default:
		K = p
		v = u
	case 3:
		goto o
	}
p:
	switch v&255 + -6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	O = v & 255
	if uint32(O) < 3 {
		goto s
	}
	P = 0
	m.StepsLeft = b - 1
	Fn5351(m, P, 8489875, P)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if aT == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn5094(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
i:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = l0 + aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if aY == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn5094(m, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return a2 + 28
h:
	i = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(an) {
		goto t
	}
	d = i
k:
	e = G
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch as + -1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	default:
	case 8:
		goto B
	case 9:
		goto C
	}
	m.StepsLeft = b - 1
	Fn4136(m, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
o:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = H + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if J == 7 {
		k = I
		goto h
	}
	K = I
	v = J
	goto p
q:
	N = 0
	m.StepsLeft = b - 1
	Fn5351(m, N, 8414674, N)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
r:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	ah = *(*int32)(unsafe.Add(a, uint32(L)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32, int32))(m, L, G)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
s:
	if O != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Q = Fn5221(m, i)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ap&64 != 0 {
		d = Q
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aq + -1
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	d = ar
	goto k
f:
	m.StepsLeft = b - 1
	aQ = Fn5250(m, d, A)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	A = o
	goto f
B:
	m.StepsLeft = b - 1
	Fn3616(m, e)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	o = aO
	goto e
x:
	o = 1
	goto e
w:
	o = 0
	goto e
d:
	m.StepsLeft = b - 1
	aK = Fn5247(m, d, n)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
v:
	aJ = *(*int32)(unsafe.Add(a, _consts[54]))
	n = aJ
	goto d
z:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aA&64 != 0 {
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aB + 1
D:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = 0
l:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto g
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto g
	}
	if base.F64_eq(c, base.F64_convert_i32_s(l)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5105(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aF&64 != 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	W = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5253(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
C:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	e = az + 8
	goto u
y:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	o = ay
	goto e
A:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < w {
		n = f
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 47 < w {
		goto F
	}
	if w != 45 {
		n = f
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((at+-58)&255) < 246 {
		n = f
		goto d
	}
F:
	q = f + 16
	R = h + 12
	r = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	y = base.B2i32(au == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(q+y))))
	if uint32(x) < 2 {
		goto G
	}
	if z == 48 {
		g = r
		goto c
	}
G:
	S = x - y
	if 10 < S {
		g = r
		goto c
	}
	if z < 51 {
		goto H
	}
	if S == 10 {
		g = r
		goto c
	}
H:
	s = y + 1
	j = z + -48
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = j
	if x != s {
		goto J
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if av != 45 {
		goto K
	}
	T = 0
	if j+-1 < T {
		g = T
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0 - j
L:
	g = 1
c:
	if g == 0 {
		n = f
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	A = ax
	goto f
J:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(q+s))))
	V = (aw + -48) & 255
	if 9 < uint32(V) {
		g = r
		goto c
	}
	s = s + 1
	j = j*10 + V
	goto I
K:
	U = 0
	if j < U {
		g = U
		goto c
	}
	goto L
E:
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto M
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) == 0 {
		goto N
	}
M:
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ab = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), ab)), c)
	if base.F64_lt(D, float64(0)) != 0 {
		goto O
	}
	ac = D
P:
	l = base.I32_trunc_sat_f64_u(ac)
	goto l
N:
	l = base.I32_trunc_sat_f64_s(c)
	goto l
O:
	ac = base.F64_add(base.F64_ceil(D), ab)
	goto P
m:
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	if aI == 0 {
		A = l
		goto f
	}
	goto b
	goto b
}
func Fn4138(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, h, aa, t, E, F, ab, p, G, ac, u, H, I, ad, v, ae int32
	var af, J, w, K, ag, ah, ai, L, aj, N, ak, al, l, i, am, O int32
	var an, ao, ap, aq, d, e, ar, f, x, y, as, q, P, r, at, z int32
	var A, Q, s, j, au, R, S, av, T, g, aw, ax, ay, az, aA, aB int32
	var aC, n, aD, aE, aF, U, aG, aH, aI, aJ, aK, aL, aM, aN, k, aO int32
	var aP, aQ, o, B, aR, aS, aT, C, aU, V, aV, W, aW, aX, aY int32
	var c, X, D, Y float64
	_, _ = aO, aR
	Z = m.G0
	h = Z - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + aa
	E = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if E != 12 {
		p = t
		G = E
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	p = F
	G = ab
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + ac
	switch G&255 + -7 {
	case 0:
		l = p
		goto h
	default:
		v = p
	case 3:
		goto n
	}
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if ae != 0 {
		J = u
		goto p
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	J = 11252440
p:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	switch w + -6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if uint32(w) < 3 {
		goto s
	}
	N = 0
	m.StepsLeft = b - 1
	Fn5351(m, N, 8489875, N)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = l0 + aT
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if aU == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn5094(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
i:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return aY + 28
h:
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(am) {
		goto t
	}
	d = i
j:
	e = u
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch ar {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	default:
	case 9:
		goto C
	case 10:
		goto D
	}
	m.StepsLeft = b - 1
	Fn4136(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
n:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = H + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if ad == 7 {
		l = I
		goto h
	}
	v = I
	goto o
a:
	m.StepsLeft = b
	return 0
q:
	L = 0
	m.StepsLeft = b - 1
	Fn5351(m, L, 8414674, L)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
r:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32, int32))(m, K, J)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
s:
	if w != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	O = Fn5221(m, i)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ao&64 != 0 {
		d = O
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + -1
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	d = aq
	goto j
f:
	m.StepsLeft = b - 1
	aR = Fn5250(m, d, B)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	B = o
	goto f
c:
	m.StepsLeft = b - 1
	aO = Fn5247(m, d, k)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, _consts[54]))
	k = aN
	goto c
C:
	m.StepsLeft = b - 1
	Fn3616(m, e)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	o = aL
	goto e
y:
	o = 1
	goto e
x:
	o = 0
	goto e
w:
	aI = *(*int32)(unsafe.Add(a, _consts[54]))
	k = aI
	goto c
A:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&64 != 0 {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
E:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	n = 0
k:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto g
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto g
	}
	if base.F64_eq(c, base.F64_convert_i32_s(n)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5105(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aE&64 != 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5253(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
D:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ay + 8
	goto u
z:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	o = ax
	goto e
B:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	x = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < x {
		k = f
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 47 < x {
		goto G
	}
	if x != 45 {
		k = f
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((as+-58)&255) < 246 {
		k = f
		goto c
	}
G:
	q = f + 16
	P = h + 12
	r = 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	z = base.B2i32(at == 45)
	A = int32(*(*int8)(unsafe.Add(a, uint32(q+z))))
	if uint32(y) < 2 {
		goto H
	}
	if A == 48 {
		g = r
		goto d
	}
H:
	Q = y - z
	if 10 < Q {
		g = r
		goto d
	}
	if A < 51 {
		goto I
	}
	if Q == 10 {
		g = r
		goto d
	}
I:
	s = z + 1
	j = A + -48
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = j
	if y != s {
		goto K
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if au != 45 {
		goto L
	}
	R = 0
	if j+-1 < R {
		g = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0 - j
M:
	g = 1
d:
	if g == 0 {
		k = f
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	B = aw
	goto f
K:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q+s))))
	T = (av + -48) & 255
	if 9 < uint32(T) {
		g = r
		goto d
	}
	s = s + 1
	j = j*10 + T
	goto J
L:
	S = 0
	if j < S {
		g = S
		goto d
	}
	goto M
F:
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto N
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) == 0 {
		goto O
	}
N:
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	X = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), X)), c)
	if base.F64_lt(D, float64(0)) != 0 {
		goto P
	}
	Y = D
Q:
	n = base.I32_trunc_sat_f64_u(Y)
	goto k
O:
	n = base.I32_trunc_sat_f64_s(c)
	goto k
P:
	Y = base.F64_add(base.F64_ceil(D), X)
	goto Q
l:
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	if aH == 0 {
		B = n
		goto f
	}
	goto b
	goto b
}
func Fn4154(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, g, ac, l, v, w, ad, c, x, ae, n, y, z, af, A, ag int32
	var o, ah, B, ai, C, aj, ak, h, al, am, an, ao, ap, aq, ar, as int32
	var at, p, au, D, av, E, aw, ax, f, e, F, ay, G, az, aA, aB int32
	var aC, aD, i, aE, j, aF, H, aG, aH, aI, q, aJ, I, aK, J, aL int32
	var aM, aN, K, aO, aP, aQ, aR, r, aS, L, aT, N, aU, aV, aW, aX int32
	var aY, aZ, s, a0, O, a1, P, a2, a3, a4, Q, a5, R, S, a6, T int32
	var U, V, a7, a8, a9, ba, W, k, bb, bc, X, bd, be, t, bf, Y int32
	var bg, Z, bh, bi, bj, aa, bk, u, bl, bm, bn, d int32
	var bo, bp int64
	ab = m.G0
	g = ab - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ac
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if v != 10 {
		c = l
		x = v
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	c = w + 8
	x = ad
n:
	switch x&255 + -7 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if R != 10 {
		T = c
		U = R
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	T = S + 8
	U = a6
q:
	V = U & 255
	switch V {
	case 0:
		W = 8464064
		goto e
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	ba = Fn3416(m, V)
	a = m.M
	b = m.StepsLeft
	k = ba
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8457563, g)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bc)+8)) = X
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bd)+12)) = -1
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if bf == X {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, bh)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
f:
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	if bj != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if bk != 1 {
		d = aa
		goto b
	}
	u = aa
g:
	m.StepsLeft = b - 1
	bl = Fn3659(m, l0, u)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	d = bl
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
c:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = bn
	goto b
p:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(h)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+252))
	if am != 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(an) < 1073741824 {
		f = h
		goto h
	}
	m.StepsLeft = b - 1
	ao = Fn118(m, h)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	if aq == 0 {
		f = ao
		goto h
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar&6 == 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 0
v:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if au == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	E = av + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
o:
	bo = *(*int64)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + ae
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(n))) = bo
	if y&65280 == 0 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
w:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ah == A {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ai + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
i:
	d = l1 + 28
	goto b
a:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	aX = Fn4153(m, c, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if a0 == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	a1 = *(*int32)(unsafe.Add(a, uint32(O)))
	P = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
j:
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	if a4 != 0 {
		goto c
	}
	if aX == 0 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if a5 == 1 {
		u = Q
		goto g
	}
	d = Q
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if e == 0 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(F) < 2 {
		i = e
		goto k
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ay&64 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + -1
z:
	m.StepsLeft = b - 1
	G = Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = G
	i = G
k:
	bp = *(*int64)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(j))) = bp
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aG + 1
	aH = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aH != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = -1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aJ == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
l:
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	if aN != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if aO == 1 {
		u = K
		goto g
	}
	d = K
	goto b
y:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+56))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	i = aC
	goto k
A:
	m.StepsLeft = b - 1
	aP = Fn5217(m, i, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aP
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aS == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
m:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aW + 28
	goto b
x:
	d = l1 + 28
	goto b
e:
	k = W
	goto d
s:
	W = 8477836
	goto e
r:
	k = 8481809
	goto d
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	k = a9 + 16
	goto d
}
func Fn4161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, f, av, n, aw, ax, o, ay, az, aA, p, aB, N, aC, O, aD int32
	var aE, aF, aG, c, e, aH, aI, aJ, aK, aL, g, P, aM, aN, q, r int32
	var aO, Q, s, R, i, j, aP, S, aQ, aR, T, t, U, u, h, aS int32
	var v, w, aT, V, x, y, z, W, X, Y, Z, aa, A, B, aU, aV int32
	var aW, ab, aX, aY, aZ, a0, a1, k, a2, a3, C, D, a4, ac, E, F int32
	var G, ad, ae, af, ag, ah, H, I, a5, ai, a6, a7, d, a8, a9, J int32
	var ba, aj, bb, ak, bc, bd, be, bf, al, bg, am, an, ao, bh, K, ap int32
	var bi, l, bj, aq, bk, bl, ar, as, bm, bn, bo, bp, at, bq, br, L int32
	var bs int64
	_, _ = aJ, aM
	au = m.G0
	f = au - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aw != 6 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	c = ax
	e = 0
q:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aH&10 == 0 {
		goto r
	}
	g = 11252608
s:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P != 0 {
		q = P
		goto t
	}
	m.StepsLeft = b - 1
	aM = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = aN
t:
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(r+(aO|q)<<2)))
	if Q == -1 {
		goto i
	}
	s = r + Q
	R = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if R == c {
		u = s
		goto j
	}
	i = s
	j = R
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aP != q {
		goto d
	}
	if j == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S != aQ {
		goto d
	}
	m.StepsLeft = b - 1
	aR = Fn7207(m, j+16, c+16, S)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		u = i
		goto j
	}
d:
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if T == -1 {
		goto i
	}
	t = r + T
	U = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if U != c {
		i = t
		j = U
		goto u
	}
	u = t
j:
	h = u
v:
	if h != 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	if c == v {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != aT {
		goto x
	}
	V = 16
	x = 0
	if w == x {
		A = x
		goto k
	}
	y = c + V
	z = v + V
	W = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if X != Y {
		goto z
	}
	Z = 1
	aa = W + -1
	if aa != 0 {
		y = y + Z
		z = z + Z
		W = aa
		goto y
	}
	A = x
k:
	if A == 0 {
		goto c
	}
x:
	B = 11252440
	switch l2 + -1 {
	case 0:
		goto A
	default:
	case 2, 4:
		d = B
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	if aW&2 != 0 {
		goto B
	}
	ab = 8581403
C:
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	m.StepsLeft = b - 1
	Fn5343(m, 2, 8523541, f)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if l2 != 2 {
		d = B
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	if aY != 0 {
		d = B
		goto b
	}
	m.StepsLeft = b - 1
	aZ = Fn5226(m, g, c, 11252440)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = aZ
b:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a8&8 != 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = l0 + a9
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if ba == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bb + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn5094(m, bc)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
e:
	if e == 0 {
		goto f
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if be&64 != 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	al = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
f:
	switch l2 {
	case 0, 3:
		goto D
	default:
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bk))) = d
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = bl
	as = 12
E:
	*(*int32)(unsafe.Add(a, uint32(l0+ar)+8)) = as
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = bm + 28
l:
	m.G0 = f + 32
	m.StepsLeft = b
	return L
p:
	m.StepsLeft = b - 1
	o = Fn5118(m, n)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if o != 0 {
		c = o
		e = o
		goto q
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if az&8 != 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aB == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aF)+8)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = aG
	goto l
a:
	m.StepsLeft = b
	return 0
r:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aI&16 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aJ = Fn4836(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
F:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = aL
	goto s
c:
	m.StepsLeft = b - 1
	Fn4788(m, l2, l1, l0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bo&64 != 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	at = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
h:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = br + 28
	goto l
w:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if a1 != 12 {
		d = h
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a2 != 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if c == C {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D != a4 {
		goto G
	}
	ac = 16
	E = 0
	if D == E {
		H = E
		goto n
	}
	F = c + ac
	G = C + ac
	ad = D
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ae != af {
		goto I
	}
	ag = 1
	ah = ad + -1
	if ah != 0 {
		F = F + ag
		G = G + ag
		ad = ah
		goto H
	}
	H = E
n:
	if H == 0 {
		goto c
	}
G:
	I = 11252440
	switch l2 + -1 {
	case 0:
		goto J
	default:
	case 2, 4:
		d = I
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	if a5&2 != 0 {
		goto K
	}
	ai = 8581403
L:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ai
	m.StepsLeft = b - 1
	Fn5343(m, 2, 8523541, f+16)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if l2 != 2 {
		d = I
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[5]))
	if a7 != 0 {
		d = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
m:
	d = k
	goto b
i:
	h = 0
	goto v
z:
	A = X - Y
	goto k
A:
	m.StepsLeft = b - 1
	aU = Fn5228(m, g, c, 11252440)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	d = aU
	goto b
B:
	ab = 8569557
	goto C
I:
	H = ae - af
	goto n
J:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	goto m
K:
	ai = 8569557
	goto L
D:
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if am&65280 == 0 {
		l = d
		goto o
	}
	if am&255 != 10 {
		K = d
		goto M
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = an + 8
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(an)+17)))
	if bh == 0 {
		l = ao
		goto o
	}
	K = ao
M:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	bi = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bi + 1
	l = K
o:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bs = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0+aq))) = bs
	ar = aq
	as = bj
	goto E
}
func Fn4163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, f, at, j, K, au, av, p, aw, ax, ay, az, c, e, aA, aB int32
	var aC, aD, aE, h, L, aF, aG, q, r, aH, N, s, O, k, l, aI int32
	var P, aJ, aK, Q, t, R, u, i, aL, v, w, aM, S, x, y, z int32
	var T, U, V, W, X, A, aN, aO, aP, aQ, aR, Y, aS, Z, aT, aU int32
	var aV, g, aa, aW, ab, aX, aY, n, aZ, a0, B, C, a1, ac, D, E int32
	var F, ad, ae, af, ag, ah, G, H, a2, ai, a3, a4, d, a5, a6, aj int32
	var a7, ak, al, am, a8, I, an, a9, o, ba, ao, bb, bc, ap, aq, bd int32
	var be, bf, bg, ar, bh, bi, J int32
	var bj int64
	_, _ = aC, aF
	as = m.G0
	f = as - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + at
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if K == 6 {
		goto g
	}
	if K != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if av == 6 {
		goto g
	}
q:
	m.StepsLeft = b - 1
	p = Fn5118(m, j)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if p != 0 {
		c = p
		e = p
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ax)+8)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = ay
i:
	m.G0 = f + 32
	m.StepsLeft = b
	return J
h:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aA&10 == 0 {
		goto r
	}
	h = 11252608
s:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != 0 {
		q = L
		goto t
	}
	m.StepsLeft = b - 1
	aF = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = aG
t:
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = *(*int32)(unsafe.Add(a, uint32(r+(aH|q)<<2)))
	if N == -1 {
		goto j
	}
	s = r + N
	O = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if O == c {
		u = s
		goto k
	}
	k = s
	l = O
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aI != q {
		goto d
	}
	if l == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P != aJ {
		goto d
	}
	m.StepsLeft = b - 1
	aK = Fn7207(m, l+16, c+16, P)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		u = k
		goto k
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if Q == -1 {
		goto j
	}
	t = r + Q
	R = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if R != c {
		k = t
		l = R
		goto u
	}
	u = t
k:
	i = u
v:
	if i != 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if c == v {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != aM {
		goto x
	}
	S = 16
	x = 0
	if w == x {
		A = x
		goto l
	}
	y = c + S
	z = v + S
	T = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if U != V {
		goto z
	}
	W = 1
	X = T + -1
	if X != 0 {
		y = y + W
		z = z + W
		T = X
		goto y
	}
	A = x
l:
	if A == 0 {
		goto c
	}
x:
	switch l2 + -1 {
	case 0:
		goto A
	default:
	case 2, 4:
		d = 11252440
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aP&64 != 0 {
		goto B
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
B:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	if aR&2 != 0 {
		goto C
	}
	Y = 8581403
D:
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	m.StepsLeft = b - 1
	Fn5343(m, 2, 8523541, f)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Z = 11252440
	if l2 != 2 {
		g = Z
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, _consts[5]))
	if aT != 0 {
		g = Z
		goto m
	}
	m.StepsLeft = b - 1
	aU = Fn5226(m, h, c, 11252440)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	g = aU
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aa&64 != 0 {
		d = g
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		d = g
		goto b
	}
	if aa&128 == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	d = g
b:
	if e == 0 {
		goto e
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a5&64 != 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
e:
	switch l2 {
	case 0, 3:
		goto F
	default:
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bb))) = d
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = bc
	aq = 12
G:
	*(*int32)(unsafe.Add(a, uint32(l0+ap)+8)) = aq
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = bd + 28
	goto i
g:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	c = az
	e = 0
	goto h
a:
	m.StepsLeft = b
	return 0
r:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aB&16 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	aC = Fn4836(m)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
H:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = aE
	goto s
c:
	m.StepsLeft = b - 1
	Fn4788(m, l2, l1, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bf&64 != 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
f:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = bi + 28
	goto i
w:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aY != 12 {
		d = i
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aZ != 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if c == B {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C != a1 {
		goto I
	}
	ac = 16
	D = 0
	if C == D {
		G = D
		goto o
	}
	E = c + ac
	F = B + ac
	ad = C
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ae != af {
		goto K
	}
	ag = 1
	ah = ad + -1
	if ah != 0 {
		E = E + ag
		F = F + ag
		ad = ah
		goto J
	}
	G = D
o:
	if G == 0 {
		goto c
	}
I:
	H = 11252440
	switch l2 + -1 {
	case 0:
		goto L
	default:
	case 2, 4:
		d = H
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	if a2&2 != 0 {
		goto M
	}
	ai = 8581403
N:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ai
	m.StepsLeft = b - 1
	Fn5343(m, 2, 8523541, f+16)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if l2 != 2 {
		d = H
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	if a4 != 0 {
		d = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
n:
	d = n
	goto b
j:
	i = 0
	goto v
z:
	A = U - V
	goto l
A:
	m.StepsLeft = b - 1
	aN = Fn5228(m, h, c, 11252440)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = aN
	goto b
C:
	Y = 8569557
	goto D
E:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d = g
	goto b
K:
	G = ae - af
	goto o
L:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	goto n
M:
	ai = 8569557
	goto N
F:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ak&65280 == 0 {
		o = d
		goto p
	}
	if ak&255 != 10 {
		I = d
		goto O
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = al + 8
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+17)))
	if a8 == 0 {
		o = am
		goto p
	}
	I = am
O:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
	o = I
p:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bj = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0+ao))) = bj
	ap = ao
	aq = ba
	goto G
}
func Fn4178(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, l, az, O, P, Q, aA, R, aB, aC, aD, S, f, aE, aF, aG int32
	var i, aH, h, T, aI, j, aJ, aK, u, aL, v, aM, aN, c, U, w int32
	var aO, x, aP, aQ, V, W, y, X, Y, Z, aR, n, aS, e, aa, aT int32
	var aU, o, p, aV, aW, z, aX, ab, A, B, C, ac, ad, ae, af, ag int32
	var D, aY, E, F, aZ, ah, ai, G, aj, q, r, a0, ak, a1, a2, al int32
	var H, am, I, s, a3, a4, an, ao, a5, a6, a7, a8, a9, ba, d, bb int32
	var bc, bd, k, ap, be, bf, g, aq, ar, as, bg, J, at, bh, t, bi int32
	var au, bj, K, L, bk, av, bl, bm, N, bn, aw, bo, ax, bp, bq, br int32
	var bs, bt int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch az + -8 {
	case 0:
		S = l
		goto g
	default:
		R = l
	case 2:
		goto n
	}
o:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3414(m, R, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = 1
b:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = l0 + bm
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if bn == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	bo = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bo + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if ax != 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn5094(m, bp)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
h:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return br + 28
g:
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = aF + aG&-2
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if aE != aH {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 16 <= h {
		an = h
		goto i
	}
	if h < 1 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if h&2 != 0 {
		goto q
	}
	if h&8 == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(T)+36))
	j = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+44))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+56))
	u = (aJ+aK)<<4 + 48
	aL = *(*int32)(unsafe.Add(a, _consts[100]))
	v = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(u) <= uint32(aL-v) {
		goto r
	}
	m.StepsLeft = b - 1
	aM = Fn3574(m, u)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = aM
	U = 2360072
s:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + aO
	x = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if x&1 == w {
		V = x
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+x)))
	V = aQ
t:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = V
	*(*int32)(unsafe.Add(a, _consts[3])) = c
	W = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if W == 0 {
		goto u
	}
	y = c + 56
	X = W
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	Y = X + -1
	if Y != 0 {
		y = y + 16
		X = Y
		goto v
	}
u:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+64))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	m.StepsLeft = b
	return Z | 1
n:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = 8
	Q = O + P
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if aA == P {
		S = Q
		goto g
	}
	R = Q
	goto o
a:
	m.StepsLeft = b
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(k))) = ap + -1
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	av = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if av&65280 == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bl + 1
	goto b
d:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aq&65280 == 0 {
		t = g
		goto j
	}
	if aq&255 != 10 {
		J = g
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = ar + 8
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+17)))
	if bg == 0 {
		t = as
		goto j
	}
	J = as
x:
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	bh = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bh + 1
	t = J
j:
	bt = *(*int64)(unsafe.Add(a, uint32(t)))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = l0 + bi
	bj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(au))) = bt
	goto b
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	m.StepsLeft = b - 1
	d = m.T0[ba].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, a7, 0, i, l0+a8)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != l0+bc {
		g = d
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bd != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if ap != 1 {
		goto w
	}
	bs = *(*int64)(unsafe.Add(a, uint32(k)+8))
	be = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(d))) = bs
	m.StepsLeft = b - 1
	Fn5410(m, k)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
i:
	ao = f + an
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if a5 != 0 {
		g = ao
		goto d
	}
	goto c
p:
	n = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if n == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	if h == -1 {
		E = n
		goto y
	}
	aa = -2 - h
	aT = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(aT*24) <= uint32(aa) {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = aU + aa
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if p == e {
		g = o
		goto d
	}
	if p == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aV != aW {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z != aX {
		goto e
	}
	ab = 16
	A = 0
	if z == A {
		D = A
		goto k
	}
	B = p + ab
	C = e + ab
	ac = z
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ad != ae {
		goto A
	}
	af = 1
	ag = ac + -1
	if ag != 0 {
		B = B + af
		C = C + af
		ac = ag
		goto z
	}
	D = A
k:
	if D == 0 {
		g = o
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = -1
	aY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	E = aY
y:
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(F+(aZ|ah)<<2)))
	if ai == -1 {
		goto l
	}
	G = F + ai
	aj = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if aj == e {
		I = G
		goto m
	}
	q = G
	r = aj
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if a0 != ah {
		goto f
	}
	if r == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ak != a1 {
		goto f
	}
	m.StepsLeft = b - 1
	a2 = Fn7207(m, r+16, e+16, ak)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		I = q
		goto m
	}
f:
	al = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if al == -1 {
		goto l
	}
	H = F + al
	am = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if am != e {
		q = H
		r = am
		goto B
	}
	I = H
m:
	s = I
C:
	if s == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a4 - s + -2
	g = s
	goto d
q:
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	an = aR
	goto i
r:
	*(*int32)(unsafe.Add(a, _consts[99])) = v + u
	c = v
	U = 2097928
	goto s
A:
	D = ad - ae
	goto k
l:
	s = 0
	goto C
}
func Fn4181(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aw, ax, ay, i, az, g, O, aA, j, aB, aC, u, aD, v, aE int32
	var aF, d, P, w, aG, x, aH, aI, Q, R, y, S, T, U, aJ, l int32
	var aK, e, V, aL, aM, n, o, aN, aO, z, aP, W, A, B, C, X int32
	var Y, Z, aa, ab, D, aQ, E, F, aR, ac, ad, G, ae, p, q, aS int32
	var af, aT, aU, ag, H, ah, I, r, aV, aW, ai, aj, aX, h, ak, al int32
	var am, aY, J, an, aZ, s, a0, ao, a1, a2, a3, a4, a5, a6, c, a7 int32
	var a8, ap, aq, ar, a9, K, as, ba, t, bb, at, bc, bd, k, au, be int32
	var bf, L, N, bg, av, bh, bi int32
	var bj, bk, bl int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = ax + ay&-2
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if aw != az {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 16 <= g {
		ai = g
		goto g
	}
	if g < 1 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g&2 != 0 {
		goto n
	}
	if g&8 == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O)+36))
	j = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+44))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+56))
	u = (aB+aC)<<4 + 48
	aD = *(*int32)(unsafe.Add(a, _consts[100]))
	v = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(u) <= uint32(aD-v) {
		goto o
	}
	m.StepsLeft = b - 1
	aE = Fn3574(m, u)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	d = aE
	P = 262920
p:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + aG
	x = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if x&1 == w {
		Q = x
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+x)))
	Q = aI
q:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Q
	*(*int32)(unsafe.Add(a, _consts[3])) = d
	R = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if R == 0 {
		goto r
	}
	y = d + 56
	S = R
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	T = S + -1
	if T != 0 {
		y = y + 16
		S = T
		goto s
	}
r:
	U = *(*int32)(unsafe.Add(a, uint32(j)+64))
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	m.StepsLeft = b
	return U | 1
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	m.StepsLeft = b - 1
	c = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, a3, 0, i, l0+a4)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == l0+a8 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap&65280 == 0 {
		t = c
		goto h
	}
	if ap&255 != 10 {
		K = c
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = aq + 8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+17)))
	if a9 == 0 {
		t = ar
		goto h
	}
	K = ar
u:
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	ba = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ba + 1
	t = K
h:
	bk = *(*int64)(unsafe.Add(a, uint32(t)))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = l0 + bb
	bc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(at))) = bk
b:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bi + 28
c:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ak&65280 == 0 {
		s = h
		goto i
	}
	if ak&255 != 10 {
		J = h
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	am = al + 8
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(al)+17)))
	if aY == 0 {
		s = am
		goto i
	}
	J = am
v:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aZ + 1
	s = J
i:
	bj = *(*int64)(unsafe.Add(a, uint32(s)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = l0 + a0
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(ao))) = bj
	m.StepsLeft = b
	return l1 + 28
g:
	aj = f + ai
	aX = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if aX == 0 {
		goto a
	}
	h = aj
	goto c
m:
	l = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if l == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aK)))
	if g == -1 {
		E = l
		goto w
	}
	V = -2 - g
	aL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(aL*24) <= uint32(V) {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = aM + V
	o = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if o == e {
		h = n
		goto c
	}
	if o == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aN != aO {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z != aP {
		goto d
	}
	W = 16
	A = 0
	if z == A {
		D = A
		goto j
	}
	B = o + W
	C = e + W
	X = z
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if Y != Z {
		goto y
	}
	aa = 1
	ab = X + -1
	if ab != 0 {
		B = B + aa
		C = C + aa
		X = ab
		goto x
	}
	D = A
j:
	if D == 0 {
		h = n
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	E = aQ
w:
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(F+(aR|ac)<<2)))
	if ad == -1 {
		goto k
	}
	G = F + ad
	ae = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ae == e {
		I = G
		goto l
	}
	p = G
	q = ae
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aS != ac {
		goto f
	}
	if q == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if af != aT {
		goto f
	}
	m.StepsLeft = b - 1
	aU = Fn7207(m, q+16, e+16, af)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		I = p
		goto l
	}
f:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ag == -1 {
		goto k
	}
	H = F + ag
	ah = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ah != e {
		p = H
		q = ah
		goto z
	}
	I = H
l:
	r = I
A:
	if r == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aW - r + -2
	h = r
	goto c
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	ai = aJ
	goto g
o:
	*(*int32)(unsafe.Add(a, _consts[99])) = v + u
	d = v
	P = 776
	goto p
e:
	m.StepsLeft = b
	return 0
y:
	D = Y - Z
	goto j
k:
	r = 0
	goto A
t:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bd != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if au != 1 {
		goto B
	}
	bl = *(*int64)(unsafe.Add(a, uint32(k)+8))
	be = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(c))) = bl
	m.StepsLeft = b - 1
	Fn5410(m, k)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto e
	}
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(k))) = au + -1
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	av = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if av&65280 == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bh + 1
	goto b
}
func Fn4310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, d, aH, c, V, W, X, Y, A, B, aI, p, aJ, aK, aL, Z int32
	var aa, aM, ab, C, ac, aN, aO, aP, aQ, D, aR, h, aS, aT, aU, r int32
	var aV, ad, ae, aW, aX, i, aY, af, ag, ah, aZ, E, ai, a0, s, a1 int32
	var a2, q, aj, a3, a4, F, G, a5, ak, a6, a7, al, a8, am, f, l int32
	var a9, ba, g, H, I, bb, t, an, u, bc, J, K, ao, v, n, bd int32
	var ap, aq, be, ar, j, bf, bg, bh, bi, bj, e, as, bk, bl, L, N int32
	var bm, at, O, au, w, x, bn, av, bo, bp, aw, P, ax, Q, R, bq int32
	var o, br, bs, bt, ay, bu, az, bv, aA, aB, y, bw, bx, S, by, T int32
	var bz, k, aC, aD, aE, bA, U, aF, bB, z, bC int32
	var bD, bE, bF int64
	_ = bk
	aG = m.G0
	d = aG - 32
	m.G0 = d
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + aH
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch V + -7 {
	case 0:
		am = l0
		goto j
	default:
		A = l0
		B = V
	case 3:
		goto q
	}
r:
	if B == 8 {
		goto s
	}
	if B != 0 {
		p = A
		goto t
	}
	m.StepsLeft = b - 1
	Fn3620(m, l4)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	p = 11252440
t:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aJ != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3619(m, l4)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
u:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if uint32(aL) < 2 {
		goto v
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if Z != 10 {
		ab = p
		C = Z
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	ab = aa + 8
	C = aM
w:
	ac = C & 255
	if ac != 0 {
		goto x
	}
	D = 8464064
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8393628, d)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
e:
	m.G0 = d + 32
	m.StepsLeft = b
	return
j:
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	l = l1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch a9 + -4 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	case 6:
		goto B
	}
	m.StepsLeft = b - 1
	bg = Fn3621(m, f, l, d+16, l4)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	switch bg + -4 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	}
l:
	k = 11252440
f:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aC&65280 == 0 {
		z = k
		goto m
	}
	if aC&255 != 10 {
		U = k
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = aD + 8
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+17)))
	if bA == 0 {
		z = aE
		goto m
	}
	U = aE
E:
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	bB = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bB + 1
	z = U
m:
	bF = *(*int64)(unsafe.Add(a, uint32(z)))
	bC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(c))) = bF
	goto e
q:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = W + 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if Y == 7 {
		am = X
		goto j
	}
	A = X
	B = Y
	goto r
s:
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aS + 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aT != 0 {
		r = l1
		goto F
	}
	m.StepsLeft = b - 1
	Fn3619(m, l4)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	r = 11252440
F:
	if l2 != 1 {
		ae = r
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aV == 1 {
		goto H
	}
	ad = 0
I:
	ae = r + ad
G:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	m.StepsLeft = b - 1
	i = m.T0[aX].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, ae, 0, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if i == 0 {
		goto J
	}
	if c == i {
		goto K
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if af&65280 == 0 {
		s = i
		goto n
	}
	if af&255 != 10 {
		E = i
		goto L
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = ag + 8
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aZ == 0 {
		s = ah
		goto n
	}
	E = ah
L:
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a0 + 1
	s = E
n:
	bD = *(*int64)(unsafe.Add(a, uint32(s)))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(c))) = bD
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	al = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3232(m, h)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
x:
	if ac == 8 {
		aN = *(*int32)(unsafe.Add(a, uint32(ab)))
		aO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
		aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
		D = aP + 16
		goto k
	}
	m.StepsLeft = b - 1
	aQ = Fn3416(m, C&255)
	a = m.M
	b = m.StepsLeft
	D = aQ
	goto k
H:
	ad = 16
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto c
K:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if a2 != 10 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if aj != 1 {
		goto M
	}
	bE = *(*int64)(unsafe.Add(a, uint32(q)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(c))) = bE
	m.StepsLeft = b - 1
	Fn5410(m, q)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + -1
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if ak&65280 == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a6 + 1
	goto c
g:
	o = *(*int32)(unsafe.Add(a, uint32(d)+28))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if br&4 == 0 {
		goto N
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(bs) <= uint32(o) {
		T = o
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ay = bt + o<<4
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if bu == 0 {
		T = o
		goto h
	}
	k = ay
	goto f
d:
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if as != 0 {
		L = as
		goto O
	}
	m.StepsLeft = b - 1
	bk = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = bl
O:
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(N+(bm|L)<<2)))
	if at == -1 {
		goto o
	}
	O = N + at
	au = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if au == e {
		Q = O
		goto p
	}
	w = O
	x = au
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bn != L {
		goto i
	}
	if x == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if av != bo {
		goto i
	}
	m.StepsLeft = b - 1
	bp = Fn7207(m, x+16, e+16, av)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		Q = w
		goto p
	}
i:
	aw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aw == -1 {
		goto o
	}
	P = N + aw
	ax = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if ax != e {
		w = P
		x = ax
		goto P
	}
	Q = P
p:
	R = Q
Q:
	if R != 0 {
		k = R
		goto f
	}
	m.StepsLeft = b - 1
	Fn3611(m, e)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto l
B:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	l = bf + 8
	goto y
A:
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	H = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < H {
		e = g
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 47 < H {
		goto R
	}
	if H != 45 {
		e = g
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((bb+-58)&255) < 246 {
		e = g
		goto d
	}
R:
	t = g + 16
	an = d + 28
	u = 0
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	J = base.B2i32(bc == 45)
	K = int32(*(*int8)(unsafe.Add(a, uint32(t+J))))
	if uint32(I) < 2 {
		goto S
	}
	if K == 48 {
		j = u
		goto b
	}
S:
	ao = I - J
	if 10 < ao {
		j = u
		goto b
	}
	if K < 51 {
		goto T
	}
	if ao == 10 {
		j = u
		goto b
	}
T:
	v = J + 1
	n = K + -48
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = n
	if I != v {
		goto V
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bd != 45 {
		goto W
	}
	ap = 0
	if n+-1 < ap {
		j = ap
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 0 - n
X:
	j = 1
b:
	if j != 0 {
		goto g
	}
	e = g
	goto d
z:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ba
	goto g
V:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(t+v))))
	ar = (be + -48) & 255
	if 9 < uint32(ar) {
		j = u
		goto b
	}
	v = v + 1
	n = n*10 + ar
	goto U
W:
	aq = 0
	if n < aq {
		j = aq
		goto b
	}
	goto X
C:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bj
	goto g
D:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = bi
	goto d
o:
	R = 0
	goto Q
h:
	m.StepsLeft = b - 1
	Fn3609(m, T)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto l
N:
	az = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = az + (bv|o)<<2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB != -1 {
		goto Z
	}
	S = 0
aa:
	if S != 0 {
		k = S
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+28))
	T = by
	goto h
Z:
	y = az + aB
	bw = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bw != o {
		goto ab
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if bx == 0 {
		S = y
		goto aa
	}
ab:
	aA = y + 12
	goto Y
}
func Fn4354(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, e, W, X, l, w, x, Y, i, j, Z, g, aa, y, ab, ac int32
	var n, ad, z, ae, A, af, ag, h, ah, B, ai, aj, C, c, D, ak int32
	var al, am, d, an, ao, ap, aq, ar, as, E, at, o, au, av, F, aw int32
	var ax, p, ay, az, G, aA, q, aB, aC, H, aD, aE, aF, I, r, k int32
	var aG, J, aH, aI, K, L, N, s, aJ, t, aK, aL, f, O, aM, aN int32
	var aO, aP, u, aQ, P, aR, Q, aS, aT, R, aU, aV, v, aW, S, aX int32
	var T, aY, aZ, a0, U int32
	V = m.G0
	e = V - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + X
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch w + -6 {
	case 0:
		i = l
		goto e
	case 1, 2, 3:
		goto c
	case 4:
		goto i
	default:
	}
	if w == 0 {
		goto j
	}
c:
	R = 0
	m.StepsLeft = b - 1
	Fn5351(m, R, 8472805, R)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aW == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn5094(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = a0
k:
	m.G0 = e + 16
	m.StepsLeft = b
	return U
j:
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	if aO == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aQ == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
d:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = *(*int32)(unsafe.Add(a, uint32(al)+60))
	m.StepsLeft = b - 1
	d = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, e+12, ak, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	if ao != 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn3612(m, ap, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
m:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	E = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
n:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	c = C
	goto d
o:
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	B = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5410(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = h
	goto d
f:
	m.StepsLeft = b - 1
	Fn4349(m, y, i)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ad == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ae + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
q:
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aa == 8 {
		goto o
	}
	y = g + 8
	goto f
e:
	j = l0 + W
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch Z + -8 {
	case 0:
		goto n
	default:
		y = j
		goto f
	case 2:
		goto q
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if Y != 6 {
		goto c
	}
	i = x + 8
	goto e
a:
	m.StepsLeft = b
	return 0
p:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aj + 1
	c = h
	goto d
l:
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o == c {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = au + 1
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	F = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3232(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
g:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ax != 2 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if p&1 == 0 {
		G = p
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	az = *(*int32)(unsafe.Add(a, uint32(ay+p)))
	G = az
r:
	if G != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3646(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aB&16 != 0 {
		goto s
	}
	I = q
	r = 2097928
t:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+44))
	J = k + aG + 3
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aH == 1 {
		N = J
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+56))
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(K) < uint32(k) {
		goto v
	}
	L = k
w:
	N = aI + J - L
u:
	s = N << 4
	aJ = *(*int32)(unsafe.Add(a, _consts[100]))
	t = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(s) <= uint32(aJ-t) {
		goto x
	}
	m.StepsLeft = b - 1
	aK = Fn3574(m, s)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	f = aK
	O = r | 262144
y:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	U = l1 + 28
	goto k
s:
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	H = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	if H != 0 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn3232(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	if aF != 0 {
		goto b
	}
z:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	I = D
	r = 0
	goto t
v:
	L = K
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[99])) = t + s
	f = t
	O = r
	goto y
}
func Fn4381(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, o, as, y, q, at, f, j, au, d, z, A, av, r, N, s int32
	var aw, B, C, O, t, k, ax, P, Q, ay, R, h, az, S, aA, aB int32
	var D, E, aC, T, F, U, u, v, aD, V, aE, aF, W, G, X, H int32
	var Y, Z, p, aG, aH, aI, aa, aJ, ab, aK, ac, ad, w, aL, aM, I int32
	var aN, aO, aP, aQ, i, ae, aR, J, af, aS, aT, l, ag, aU, ah, ai int32
	var aV, aj, aW, e, aX, aY, aZ, ak, al, K, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, g, n, bg, bh, am, bi int32
	var an, ao, bj, ap, bk, x, bl, bm, c int32
	var L, bn, aq float64
	_ = aA
	ar = m.G0
	o = ar - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + as
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if at != 7 {
		goto r
	}
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	j = y
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch au + -4 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	case 6:
		goto v
	}
	m.StepsLeft = b - 1
	aO = Fn4377(m, f, j, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	if aQ != 0 {
		goto k
	}
	i = aO
l:
	ae = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aR&ae != 0 {
		goto w
	}
	J = 0
	if i == J {
		l = J
		goto h
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if uint32(af) < 2 {
		l = J
		goto h
	}
	if af != 10 {
		l = 1
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+16)))
	l = base.B2i32(aT != 1)
h:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ag == 18 {
		goto x
	}
	if ag == 34 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto z
	}
	ah = 2
A:
	*(*int32)(unsafe.Add(a, uint32(l0+aU)+8)) = ah
	c = l1 + 28
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return c
f:
	m.StepsLeft = b - 1
	bl = Fn3659(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto c
	}
	c = bl
	goto a
B:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am == 18 {
		goto C
	}
	if am == 34 {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto E
	}
	an = 2
F:
	*(*int32)(unsafe.Add(a, uint32(l0+bi)+8)) = an
	c = l1 + 28
	goto a
k:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bh
	goto a
g:
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	if bg == 0 {
		goto B
	}
	goto k
b:
	n = g ^ 1
	goto g
e:
	g = 1
	goto b
r:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bb&1 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	bc = Fn4378(m, q, y, l0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	n = bc
	goto g
v:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	j = aN + 8
	goto s
m:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aG&4 == 0 {
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aH) <= uint32(p) {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aa = aI + p<<4
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if aJ != 0 {
		I = aa
		goto o
	}
n:
	I = 0
o:
	i = I
	goto l
t:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Z
	p = Z
	goto m
u:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	z = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < z {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 47 < z {
		goto I
	}
	if z != 45 {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((av+-58)&255) < 246 {
		goto i
	}
I:
	r = d + 16
	N = o + 12
	s = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	B = base.B2i32(aw == 45)
	C = int32(*(*int8)(unsafe.Add(a, uint32(r+B))))
	if uint32(A) < 2 {
		goto J
	}
	if C == 48 {
		h = s
		goto d
	}
J:
	O = A - B
	if 10 < O {
		h = s
		goto d
	}
	if C < 51 {
		goto K
	}
	if O == 10 {
		h = s
		goto d
	}
K:
	t = B + 1
	k = C + -48
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	if A != t {
		goto M
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ax != 45 {
		goto N
	}
	P = 0
	if k+-1 < P {
		h = P
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0 - k
O:
	h = 1
d:
	if h != 0 {
		az = *(*int32)(unsafe.Add(a, uint32(o)+12))
		p = az
		goto m
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S != 0 {
		D = S
		goto P
	}
	m.StepsLeft = b - 1
	aA = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = aB
P:
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(E+(aC|D)<<2)))
	if T == -1 {
		goto p
	}
	F = E + T
	U = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if U == d {
		H = F
		goto q
	}
	u = F
	v = U
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aD != D {
		goto j
	}
	if v == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V != aE {
		goto j
	}
	m.StepsLeft = b - 1
	aF = Fn7207(m, v+16, d+16, V)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		H = u
		goto q
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if W == -1 {
		goto p
	}
	G = E + W
	X = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if X != d {
		u = G
		v = X
		goto Q
	}
	H = G
q:
	Y = H
R:
	i = Y
	goto l
M:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r+t))))
	R = (ay + -48) & 255
	if 9 < uint32(R) {
		h = s
		goto d
	}
	t = t + 1
	k = k*10 + R
	goto L
N:
	Q = 0
	if k < Q {
		h = Q
		goto d
	}
	goto O
p:
	Y = 0
	goto R
H:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = ab + (aK|p)<<2
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == -1 {
		goto n
	}
	w = ab + ad
	aL = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if aL != p {
		goto T
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aM == 0 {
		I = w
		goto o
	}
T:
	ac = w + 12
	goto S
c:
	m.StepsLeft = b
	return 0
w:
	if i == 0 {
		n = ae
		goto g
	}
	e = i
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch aX + -3 {
	case 0:
		goto e
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aa
	case 7:
		goto ab
	default:
	}
ac:
	g = 0
	goto b
y:
	if l != 0 {
		goto ad
	}
	c = l1 + 56
	goto a
x:
	if l == 0 {
		goto ae
	}
	c = l1 + 56
	goto a
z:
	ah = 3
	goto A
ae:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if aV != 1 {
		c = ai
		goto a
	}
	x = ai
	goto f
ad:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if aW == 1 {
		x = aj
		goto f
	}
	c = aj
	goto a
ab:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ba + 8
	goto U
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	g = base.B2i32(a9 != 0)
	goto b
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if a5 == 50 {
		goto e
	}
	m.StepsLeft = b - 1
	a6 = Fn5141(m, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	g = a6
	goto b
Y:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	g = base.B2i32(a2 != 0)
	goto b
X:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if 1 < uint32(al) {
		goto e
	}
	K = 0
	if al == K {
		g = K
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if a0 == 48 {
		g = K
		goto b
	}
	goto e
W:
	L = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(L, L) != 0 {
		aq = L
		goto af
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	bn = *(*float64)(unsafe.Add(a, uint32(e)))
	aq = bn
af:
	if base.F64_ne(aq, float64(0)) != 0 {
		goto e
	}
	goto ac
V:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	g = base.B2i32(aY != 0)
	goto b
G:
	m.StepsLeft = b - 1
	be = Fn4379(m, q, y, l0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	n = be
	goto g
D:
	if n != 0 {
		goto ag
	}
	c = l1 + 56
	goto a
C:
	if n == 0 {
		goto ah
	}
	c = l1 + 56
	goto a
E:
	an = 3
	goto F
ah:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if bj == 1 {
		x = ao
		goto f
	}
	c = ao
	goto a
ag:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if bk != 1 {
		c = ap
		goto a
	}
	x = ap
	goto f
}
func Fn4383(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, n, ax, w, ay, p, az, O, P, aA, x, aB, aC, aD, aE, aF int32
	var Q, f, k, aG, c, y, z, aH, q, R, r, aI, A, B, S, s int32
	var l, aJ, T, U, aK, V, h, aL, W, o, aM, aN, aO, X, aP, Y int32
	var aQ, Z, aa, t, aR, aS, C, aT, aU, aV, aW, ab, aX, aY, D, E int32
	var aZ, ac, F, ad, u, v, a0, ae, a1, a2, af, G, ag, H, ah, i int32
	var ai, a3, I, aj, a4, a5, d, a6, a7, a8, ak, al, J, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, g, e, bk, K, bl, am, bm, an int32
	var bn, bo, bp, L, bq, ao, br, ap, bs, bt, bu, bv, aq, bw, ar, as int32
	var bx, at, by, au, bz, bA, j int32
	var N, bB, av float64
	_ = aX
	aw = m.G0
	n = aw - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch az + -7 {
	case 0:
		Q = p
		goto j
	default:
		x = p
	case 3:
		goto s
	}
t:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aB&1 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	aC = Fn4378(m, x, w, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	e = aC
a:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + bk
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if bl == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	bm = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an != 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn5094(m, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
k:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = l0 + bp
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if bq == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	br = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = br + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	if ap != 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn5094(m, bs)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
l:
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	if bu == 0 {
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = bv
d:
	m.G0 = n + 16
	m.StepsLeft = b
	return j
j:
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = w
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch aG + -4 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	case 6:
		goto z
	}
	m.StepsLeft = b - 1
	aU = Fn4377(m, f, k, l0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	if aW == 0 {
		i = aU
		goto h
	}
	e = 0
	goto a
s:
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	P = O + 8
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if aA == 7 {
		Q = P
		goto j
	}
	x = P
	goto t
u:
	m.StepsLeft = b - 1
	aE = Fn4379(m, x, w, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF == 0 {
		e = aE
		goto a
	}
b:
	m.StepsLeft = b
	return 0
h:
	ai = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a3&ai != 0 {
		goto A
	}
	I = 0
	if i == I {
		e = I
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if uint32(aj) < 2 {
		e = I
		goto a
	}
	if aj != 10 {
		e = 1
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+16)))
	e = base.B2i32(a5 != 1)
	goto a
g:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab != 0 {
		D = ab
		goto B
	}
	m.StepsLeft = b - 1
	aX = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = aY
B:
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(E+(aZ|D)<<2)))
	if ac == -1 {
		goto m
	}
	F = E + ac
	ad = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ad == c {
		H = F
		goto n
	}
	u = F
	v = ad
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if a0 != D {
		goto i
	}
	if v == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ae != a1 {
		goto i
	}
	m.StepsLeft = b - 1
	a2 = Fn7207(m, v+16, c+16, ae)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		H = u
		goto n
	}
i:
	af = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if af == -1 {
		goto m
	}
	G = E + af
	ag = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ag != c {
		u = G
		v = ag
		goto C
	}
	H = G
n:
	ah = H
D:
	i = ah
	goto h
z:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	k = aT + 8
	goto w
o:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aM&4 == 0 {
		goto E
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aN) <= uint32(o) {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = aO + o<<4
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if aP != 0 {
		C = X
		goto q
	}
p:
	C = 0
q:
	i = C
	goto h
x:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = W
	o = W
	goto o
y:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 47 < y {
		goto F
	}
	if y != 45 {
		goto g
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((aH+-58)&255) < 246 {
		goto g
	}
F:
	q = c + 16
	R = n + 12
	r = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	A = base.B2i32(aI == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(q+A))))
	if uint32(z) < 2 {
		goto G
	}
	if B == 48 {
		h = r
		goto e
	}
G:
	S = z - A
	if 10 < S {
		h = r
		goto e
	}
	if B < 51 {
		goto H
	}
	if S == 10 {
		h = r
		goto e
	}
H:
	s = A + 1
	l = B + -48
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = l
	if z != s {
		goto J
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aJ != 45 {
		goto K
	}
	T = 0
	if l+-1 < T {
		h = T
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0 - l
L:
	h = 1
e:
	if h == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aL
	goto o
J:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q+s))))
	V = (aK + -48) & 255
	if 9 < uint32(V) {
		h = r
		goto e
	}
	s = s + 1
	l = l*10 + V
	goto I
K:
	U = 0
	if l < U {
		h = U
		goto e
	}
	goto L
E:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = Y + (aQ|o)<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == -1 {
		goto p
	}
	t = Y + aa
	aR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aR != o {
		goto N
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aS == 0 {
		C = t
		goto q
	}
N:
	Z = t + 12
	goto M
m:
	ah = 0
	goto D
A:
	if i == 0 {
		e = ai
		goto a
	}
	d = i
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch a6 + -3 {
	case 0:
		goto f
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto S
	case 5:
		goto T
	case 6:
		goto U
	case 7:
		goto V
	default:
	}
W:
	g = 0
c:
	e = g ^ 1
	goto a
f:
	g = 1
	goto c
V:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	d = bj + 8
	goto O
U:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	g = base.B2i32(bi != 0)
	goto c
T:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if be == 50 {
		goto f
	}
	m.StepsLeft = b - 1
	bf = Fn5141(m, d)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	g = bf
	goto c
S:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+24))
	g = base.B2i32(bb != 0)
	goto c
R:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if 1 < uint32(al) {
		goto f
	}
	J = 0
	if al == J {
		g = J
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if a9 == 48 {
		g = J
		goto c
	}
	goto f
Q:
	N = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(N, N) != 0 {
		av = N
		goto X
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	bB = *(*float64)(unsafe.Add(a, uint32(d)))
	av = bB
X:
	if base.F64_ne(av, float64(0)) != 0 {
		goto f
	}
	goto W
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	g = base.B2i32(a7 != 0)
	goto c
v:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aq == 18 {
		goto Y
	}
	if aq == 34 {
		goto Z
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto aa
	}
	ar = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(l0+bw)+8)) = ar
	j = l1 + 28
	goto d
r:
	m.StepsLeft = b - 1
	bz = Fn3659(m, l0, au)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	j = bz
	goto d
Z:
	if e != 0 {
		goto ac
	}
	j = l1 + 56
	goto d
Y:
	if e == 0 {
		goto ad
	}
	j = l1 + 56
	goto d
aa:
	ar = 3
	goto ab
ad:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if bx != 1 {
		j = as
		goto d
	}
	au = as
	goto r
ac:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	by = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if by != 1 {
		j = at
		goto d
	}
	au = at
	goto r
}
func Fn4387(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, o, aw, y, ax, q, ay, O, P, az, z, aA, aB, aC, aD, aE int32
	var Q, f, j, aF, d, A, B, aG, r, R, s, aH, C, D, S, t int32
	var k, aI, T, U, aJ, V, h, aK, W, aL, aM, E, F, aN, X, G int32
	var Y, u, v, aO, Z, aP, aQ, aa, H, ab, I, ac, ad, p, aR, aS int32
	var aT, ae, aU, af, aV, ag, ah, w, aW, aX, J, aY, aZ, a0, a1, i int32
	var ai, a2, K, aj, a3, a4, l, ak, a5, al, am, a6, an, a7, e, a8 int32
	var a9, ba, ao, ap, L, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var g, n, bm, bn, aq, bo, ar, as, bp, at, bq, x, br, bs, c int32
	var N, bt, au float64
	_ = aL
	av = m.G0
	o = av - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch ay + -7 {
	case 0:
		Q = q
		goto k
	default:
		z = q
	case 3:
		goto r
	}
s:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aA&1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aB = Fn4378(m, z, y, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	n = aB
g:
	bm = *(*int32)(unsafe.Add(a, _consts[5]))
	if bm == 0 {
		goto u
	}
v:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bn
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return c
f:
	m.StepsLeft = b - 1
	br = Fn3659(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto d
	}
	c = br
	goto a
u:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aq == 18 {
		goto w
	}
	if aq == 34 {
		goto x
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto y
	}
	ar = 2
z:
	*(*int32)(unsafe.Add(a, uint32(l0+bo)+8)) = ar
	c = l1 + 28
	goto a
k:
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	j = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch aF + -4 {
	case 0:
		goto B
	default:
	case 2:
		goto C
	case 6:
		goto D
	}
	m.StepsLeft = b - 1
	aZ = Fn4377(m, f, j, l0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[5]))
	if a1 != 0 {
		goto v
	}
	i = aZ
l:
	ai = 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a2&ai != 0 {
		goto E
	}
	K = 0
	if i == K {
		l = K
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if uint32(aj) < 2 {
		l = K
		goto h
	}
	if aj != 10 {
		l = 1
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+16)))
	l = base.B2i32(a4 != 1)
h:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak == 18 {
		goto F
	}
	if ak == 34 {
		goto G
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto H
	}
	al = 2
I:
	*(*int32)(unsafe.Add(a, uint32(l0+a5)+8)) = al
	c = l1 + 28
	goto a
r:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	P = O + 8
	az = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if az == 7 {
		Q = P
		goto k
	}
	z = P
	goto s
t:
	m.StepsLeft = b - 1
	aD = Fn4379(m, z, y, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE == 0 {
		n = aD
		goto g
	}
d:
	m.StepsLeft = b
	return 0
D:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	j = aY + 8
	goto A
m:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aR&4 == 0 {
		goto J
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aS) <= uint32(p) {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = aT + p<<4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if aU != 0 {
		J = ae
		goto o
	}
n:
	J = 0
o:
	i = J
	goto l
B:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ad
	p = ad
	goto m
C:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < A {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 47 < A {
		goto K
	}
	if A != 45 {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((aG+-58)&255) < 246 {
		goto i
	}
K:
	r = d + 16
	R = o + 12
	s = 0
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	C = base.B2i32(aH == 45)
	D = int32(*(*int8)(unsafe.Add(a, uint32(r+C))))
	if uint32(B) < 2 {
		goto L
	}
	if D == 48 {
		h = s
		goto c
	}
L:
	S = B - C
	if 10 < S {
		h = s
		goto c
	}
	if D < 51 {
		goto M
	}
	if S == 10 {
		h = s
		goto c
	}
M:
	t = C + 1
	k = D + -48
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = k
	if B != t {
		goto O
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aI != 45 {
		goto P
	}
	T = 0
	if k+-1 < T {
		h = T
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0 - k
Q:
	h = 1
c:
	if h != 0 {
		aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
		p = aK
		goto m
	}
i:
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W != 0 {
		E = W
		goto R
	}
	m.StepsLeft = b - 1
	aL = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = aM
R:
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(F+(aN|E)<<2)))
	if X == -1 {
		goto p
	}
	G = F + X
	Y = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if Y == d {
		I = G
		goto q
	}
	u = G
	v = Y
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aO != E {
		goto j
	}
	if v == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != aP {
		goto j
	}
	m.StepsLeft = b - 1
	aQ = Fn7207(m, v+16, d+16, Z)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		I = u
		goto q
	}
j:
	aa = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aa == -1 {
		goto p
	}
	H = F + aa
	ab = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ab != d {
		u = H
		v = ab
		goto S
	}
	I = H
q:
	ac = I
T:
	i = ac
	goto l
O:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(r+t))))
	V = (aJ + -48) & 255
	if 9 < uint32(V) {
		h = s
		goto c
	}
	t = t + 1
	k = k*10 + V
	goto N
P:
	U = 0
	if k < U {
		h = U
		goto c
	}
	goto Q
p:
	ac = 0
	goto T
J:
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = af + (aV|p)<<2
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == -1 {
		goto n
	}
	w = af + ah
	aW = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if aW != p {
		goto V
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aX == 0 {
		J = w
		goto o
	}
V:
	ag = w + 12
	goto U
E:
	if i == 0 {
		n = ai
		goto g
	}
	e = i
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch a8 + -3 {
	case 0:
		goto e
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto ac
	case 7:
		goto ad
	default:
	}
ae:
	g = 0
b:
	n = g ^ 1
	goto g
G:
	if l != 0 {
		goto af
	}
	c = l1 + 56
	goto a
F:
	if l == 0 {
		goto ag
	}
	c = l1 + 56
	goto a
H:
	al = 3
	goto I
ag:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if a6 != 1 {
		c = am
		goto a
	}
	x = am
	goto f
af:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if a7 == 1 {
		x = an
		goto f
	}
	c = an
	goto a
e:
	g = 1
	goto b
ad:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bl + 8
	goto W
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	g = base.B2i32(bk != 0)
	goto b
ab:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if bg == 50 {
		goto e
	}
	m.StepsLeft = b - 1
	bh = Fn5141(m, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto d
	}
	g = bh
	goto b
aa:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	g = base.B2i32(bd != 0)
	goto b
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if 1 < uint32(ap) {
		goto e
	}
	L = 0
	if ap == L {
		g = L
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	if bb == 48 {
		g = L
		goto b
	}
	goto e
Y:
	N = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(N, N) != 0 {
		au = N
		goto ah
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto d
	}
	bt = *(*float64)(unsafe.Add(a, uint32(e)))
	au = bt
ah:
	if base.F64_ne(au, float64(0)) != 0 {
		goto e
	}
	goto ae
X:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	g = base.B2i32(a9 != 0)
	goto b
x:
	if n != 0 {
		goto ai
	}
	c = l1 + 56
	goto a
w:
	if n == 0 {
		goto aj
	}
	c = l1 + 56
	goto a
y:
	ar = 3
	goto z
aj:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if bp == 1 {
		x = as
		goto f
	}
	c = as
	goto a
ai:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if bq != 1 {
		c = at
		goto a
	}
	x = at
	goto f
}
func Fn4419(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, aD, d, Q, R, aE, h, S, n, aF, T, aG, aH, aI, o int32
	var i, aJ, U, aK, aL, A, aM, V, aN, W, c, j, B, aO, X, C int32
	var Y, aP, k, aQ, aR, aS, aT, aU, aV, p, aW, Z, aX, aY, aa, ab int32
	var aZ, ac, a0, e, a1, q, a2, ad, ae, D, E, af, ag, a3, a4, ah int32
	var r, ai, s, aj, t, a5, ak, a6, a7, al, am, a8, an, a9, f, ba int32
	var u, bb, ao, ap, F, G, aq, ar, bc, bd, as, v, at, w, au, H int32
	var av, be, bf, bg, bh, l, I, bi, bj, J, bk, bl, bm, K, g, bn int32
	var x, bo, aw, ax, L, N, ay, az, bp, bq, aA, y, aB, z, aC, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE int64
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + aD
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Q != 10 {
		h = d
		S = Q
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	h = R + 8
	S = aE
p:
	n = P + -8
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	T = S & 255
	if int32(uint32(aF)>>(uint(T)%32))&1 != 0 {
		m.StepsLeft = b
		return l1 + 28
	}
	if T != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	if aH != 0 {
		goto m
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aI&2 != 0 {
		goto r
	}
	c = 11252440
	j = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if B&29360128 == 0 {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aO != 8 {
		goto c
	}
	X = P + -12
	if B&4194304 == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(X)))
	if B&524288 != 0 {
		goto t
	}
	Y = C + 4
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	k = Y
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Y+aP<<3) <= uint32(k) {
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(k+6))))
	if aQ&8 == 0 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	m.StepsLeft = b - 1
	aU = Fn3592(m, aR, aT)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto e
	}
b:
	m.StepsLeft = b
	return l1 + 28
m:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bD
q:
	o = 0
	if d == h {
		W = o
		goto w
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+5)))
	if aJ&16 == 0 {
		goto x
	}
	W = i
w:
	c = h
	j = W
	goto d
a:
	m.StepsLeft = b
	return 0
r:
	m.StepsLeft = b
	return l1 + 28
x:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U != 1 {
		goto y
	}
	bE = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(d))) = bE
	m.StepsLeft = b - 1
	Fn5410(m, i)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = d
	j = o
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(i))) = U + -1
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if V&65280 == 0 {
		c = d
		j = o
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aN + 1
	c = d
	j = o
	goto d
i:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn3594(m, bB, c)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto m
t:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	m.StepsLeft = b - 1
	bz = Fn3592(m, C, by)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto i
	}
	goto b
c:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if H&4096 == 0 {
		goto z
	}
	av = 0
	m.StepsLeft = b - 1
	be = Fn3538(m, c, av, av)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto b
	}
z:
	if H&32768 == 0 {
		goto j
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bg != 8 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, _consts[3]))
	l = bh
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if bi != 8 {
		goto B
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)+16))
	K = bj
o:
	g = K
C:
	if g == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if x == g {
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bo&1 == 0 {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)+268))
	if aw != 0 {
		goto E
	}
	aC = 0
F:
	if aC != 0 {
		goto b
	}
j:
	if j == 0 {
		goto G
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if br != 0 {
		goto i
	}
G:
	bs = *(*int32)(unsafe.Add(a, _consts[3]))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	m.StepsLeft = b - 1
	bv = Fn3578(m, H, c, int32(uint32(bu)>>31), 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto b
	}
	goto i
s:
	t = *(*int32)(unsafe.Add(a, uint32(X)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if a5&32 == 0 {
		goto H
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a6) <= uint32(int32(uint32(ak+-1)>>2)) {
		goto I
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	al = *(*int32)(unsafe.Add(a, uint32(a7+ak)))
	if al != 0 {
		f = al
		goto k
	}
I:
	m.StepsLeft = b - 1
	am = Fn4822(m, t, 0, 128)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if am != 0 {
		f = am
		goto k
	}
	goto c
e:
	k = k + 8
	goto u
v:
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aW&32 == 0 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aX) <= uint32(int32(uint32(Z+-1)>>2)) {
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*int32)(unsafe.Add(a, uint32(aY+Z)))
	if aa != 0 {
		e = aa
		goto l
	}
K:
	m.StepsLeft = b - 1
	ab = Fn4822(m, p, 0, 128)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if ab != 0 {
		e = ab
		goto l
	}
	goto e
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if q == e {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if a2&1 == 0 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)+268))
	if ad != 0 {
		goto M
	}
	aj = 0
N:
	if aj != 0 {
		goto b
	}
	goto e
J:
	m.StepsLeft = b - 1
	ac = Fn4831(m, p, 388)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if ac == 0 {
		goto e
	}
	e = ac
	goto l
f:
	aj = s
	goto N
L:
	ah = q
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = base.B2i32(r == e)
	if r == e {
		s = ai
		goto f
	}
	if r != 0 {
		ah = r
		goto O
	}
	s = ai
	goto f
M:
	ae = ad + 1
	D = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = ae + -1
	af = 0
	ag = base.B2i32(E != af)
	if E == af {
		s = ag
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+284))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+D)))
	if a4 != e {
		ae = E
		D = D + 4
		goto P
	}
	s = ag
	goto f
k:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if u == f {
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bb&1 == 0 {
		goto Q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)+268))
	if ao != 0 {
		goto R
	}
	au = 0
S:
	if au != 0 {
		goto b
	}
	goto c
H:
	m.StepsLeft = b - 1
	an = Fn4831(m, t, 388)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if an == 0 {
		goto c
	}
	f = an
	goto k
g:
	au = w
	goto S
Q:
	as = u
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(as)+8))
	at = base.B2i32(v == f)
	if v == f {
		w = at
		goto g
	}
	if v != 0 {
		as = v
		goto T
	}
	w = at
	goto g
R:
	ap = ao + 1
	F = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = ap + -1
	aq = 0
	ar = base.B2i32(G != aq)
	if G == aq {
		w = ar
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)+284))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+F)))
	if bd != f {
		ap = G
		F = F + 4
		goto U
	}
	w = ar
	goto g
n:
	g = 0
	goto C
B:
	if I != 0 {
		K = I
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if J == 0 {
		goto V
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bk != 1 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bl != 0 {
		K = 0
		goto o
	}
V:
	bm = *(*int32)(unsafe.Add(a, uint32(l)+32))
	l = bm
	goto A
h:
	aC = z
	goto F
D:
	aA = x
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aB = base.B2i32(y == g)
	if y == g {
		z = aB
		goto h
	}
	if y != 0 {
		aA = y
		goto W
	}
	z = aB
	goto h
E:
	ax = aw + 1
	L = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = ax + -1
	ay = 0
	az = base.B2i32(N != ay)
	if N == ay {
		z = az
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)+284))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+L)))
	if bq != g {
		ax = N
		L = L + 4
		goto X
	}
	z = az
	goto h
}
func Fn4427(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, f, ak, k, al, am, an, G, ao, H, ap, I, J, o, aq, ar int32
	var g, s, as, at, au, K, av, L, aw, N, O, p, ax, ay, h, P int32
	var az, Q, R, aA, t, u, S, v, aB, T, U, aC, V, l, w, aD int32
	var i, aE, j, aF, W, X, aG, aH, aI, aJ, d, aK, aL, aM, aN, aO int32
	var aP, q, aQ, aR, Y, aS, x, aT, Z, aU, aV, aW, y, aX, aY, aZ int32
	var a0, a1, a2, z, a3, a4, aa, ab, a5, e, ac, A, ad, B, a6, a7 int32
	var ae, a8, a9, C, ba, af, bb, ag, ah, ai, D, bc, n, E, bd, r int32
	var F, be, c int32
	aj = m.G0
	f = aj - 16
	m.G0 = f
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ak != 2 {
		goto k
	}
	k = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if al&4 == k {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(am) <= uint32(k) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = an + 0
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if ao != 0 {
		g = G
		goto d
	}
c:
	g = 0
d:
	s = 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if as&4 == 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(at) <= uint32(s) {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = au + 16
	av = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if av != 0 {
		h = K
		goto f
	}
e:
	h = 0
f:
	if g == 0 {
		goto n
	}
	if h != 0 {
		goto o
	}
n:
	P = 0
	m.StepsLeft = b - 1
	Fn5351(m, P, 8554619, P)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = k
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
k:
	F = 0
	m.StepsLeft = b - 1
	Fn5351(m, F, 8414007, F)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c = F
	goto b
l:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = H + (ap|k)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto c
	}
	o = H + J
	aq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aq != k {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ar == 0 {
		g = o
		goto d
	}
q:
	I = o + 12
	goto p
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = L + (aw|s)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto e
	}
	p = L + O
	ax = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ax != s {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if ay == 0 {
		h = p
		goto f
	}
s:
	N = p + 12
	goto r
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Q != 10 {
		t = Q
		u = g
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	t = aA
	u = R + 8
t:
	S = t & 255
	if S == 6 {
		goto g
	}
	if S == 8 {
		goto g
	}
	v = 0
	m.StepsLeft = b - 1
	Fn5351(m, v, 8408797, v)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB == 0 {
		c = v
		goto b
	}
a:
	m.StepsLeft = b
	return 0
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if T != 10 {
		V = T
		l = h
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	V = aC
	l = U + 8
u:
	if V&255 == 6 {
		goto v
	}
	w = 0
	m.StepsLeft = b - 1
	Fn5351(m, w, 8496452, w)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = w
	goto b
v:
	if t&255 != 6 {
		goto w
	}
	i = 0
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	j = Fn4835(m, aE, i, 512)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if j == 0 {
		c = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+256))
	if X == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aG = m.T0[X].(func(*base.Module, int32, int32) int32)(m, j, W)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = aG
y:
	if d != 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	if aK != 0 {
		c = i
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn3612(m, j, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	c = i
	goto b
h:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ad != 2 {
		C = ad
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if B&1 == 0 {
		ae = B
		goto A
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+B)))
	ae = a7
A:
	if ae != 0 {
		C = 2
		goto i
	}
	m.StepsLeft = b - 1
	Fn3646(m, e)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	C = a9
i:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+44))
	af = l1 + ba + 3
	if C&255 == 1 {
		ai = af
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ag) < uint32(l1) {
		goto C
	}
	ah = l1
D:
	ai = bb + af - ah
B:
	D = ai << 4
	bc = *(*int32)(unsafe.Add(a, _consts[100]))
	n = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(D) <= uint32(bc-n) {
		goto E
	}
	m.StepsLeft = b - 1
	E = Fn3574(m, D)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = A | 262144
	r = E
F:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e
	c = r
	goto b
w:
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+60))
	m.StepsLeft = b - 1
	y = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, f+12, aU, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if y != 0 {
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	if aY != 0 {
		goto H
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn3612(m, a0, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
H:
	c = 0
	goto b
x:
	m.StepsLeft = b - 1
	aI = Fn3160(m, j, W, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = aI
	goto y
z:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aN&16 != 0 {
		e = d
		ac = j
		A = 33554432
		goto h
	}
	m.StepsLeft = b - 1
	Fn3613(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aP&4 == 0 {
		c = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aQ&64 != 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, q)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
j:
	if d == 11253396 {
		x = 0
		*(*int32)(unsafe.Add(a, _consts[105])) = x
		*(*int32)(unsafe.Add(a, _consts[106])) = x
		c = x
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = i
	goto b
G:
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if a3&16 == 0 {
		goto I
	}
	aa = z + 16
	ab = 33554432
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	e = y
	ac = a5
	A = ab
	goto h
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = a4 + 1
	aa = f + 12
	ab = 35652360
	goto J
C:
	ah = ag
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[99])) = n + D
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = A
	r = n
	goto F
}
func Fn4573(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, e, ad, ae, y, z, A, B, af, ag, p, ah, ai, aj, ak, al int32
	var d, C, D, am, an, ao, f, ap, E, aq, F, G, ar, as, i, q int32
	var at, H, I, r, J, j, k, au, K, av, aw, L, s, N, t, u int32
	var c, ax, O, P, Q, ay, az, aA, R, S, T, U, V, aB, W, aC int32
	var aD, aE, v, aF, w, aG, aH, aI, x, X, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, l, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, Y, h, n, a5, a6, o, Z, aa, a7, a8, a9, ba, bb, ab, bc int32
	var bd, be, g int32
	ac = m.G0
	e = ac - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = ad + ae
	z = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if z != 0 {
		h = z
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	if A != 0 {
		d = A
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = *(*int32)(unsafe.Add(a, uint32(B)+16))
	m.StepsLeft = b - 1
	p = Fn4835(m, af, ag, 512)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if p != 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ai)+8)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aj
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return g
o:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f + ab
	*(*int32)(unsafe.Add(a, uint32(e))) = bb + ab
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8427248, e)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bd)+8)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = be
	goto b
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a9)+8)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ba
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + a6
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if Z&65280 == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aa&128 == 0 {
		goto q
	}
	if aa&15 != 8 {
		goto r
	}
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a7 + 1
e:
	g = l1 + 28
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if D == 6 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3587(m, D)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+an)+8)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ao
	goto b
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(ak+al))) = p
	d = p
	goto g
a:
	m.StepsLeft = b
	return 0
s:
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ap&1 == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if E == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(aq+E)))
	if F == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if G != 0 {
		i = G
		goto i
	}
t:
	m.StepsLeft = b - 1
	ar = Fn3464(m, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	i = ar
i:
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = *(*int32)(unsafe.Add(a, uint32(q+(at|H)<<2)))
	if I == -1 {
		goto j
	}
	r = q + I
	J = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if J == f {
		t = r
		goto k
	}
	j = r
	k = J
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if au != H {
		goto f
	}
	if k == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if K != av {
		goto f
	}
	m.StepsLeft = b - 1
	aw = Fn7207(m, k+16, f+16, K)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		t = j
		goto k
	}
f:
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if L == -1 {
		goto j
	}
	s = q + L
	N = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if N != f {
		j = s
		k = N
		goto u
	}
	t = s
k:
	u = t
v:
	if u == 0 {
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	P = 1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q&P != 0 {
		R = P
		goto l
	}
	if Q&4 == 0 {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	S = base.B2i32(ay == O)
x:
	if S != 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T&4 != 0 {
		goto z
	}
	U = 8502116
A:
	if T&1 != 0 {
		goto B
	}
	V = U
C:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = 16
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f + W
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aB + W
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8427122, e+32)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aE
	goto b
h:
	i = d + 128
	goto i
j:
	u = 0
	goto v
y:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if v&2 == 0 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f + w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aF + w
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8391413, e+w)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aH)+8)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aI
	goto b
l:
	S = R
	goto x
w:
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aA = Fn3151(m, az, O)
	a = m.M
	b = m.StepsLeft
	R = aA
	goto l
z:
	U = 8480924
	goto A
B:
	V = 8514846
	goto C
D:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = x & 2048
	if X == 0 {
		l = v
		goto m
	}
	if x&16 != 0 {
		l = v
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if aK != 2 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x | 16
E:
	m.StepsLeft = b - 1
	Fn3604(m, c, f)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if aN != 2 {
		goto F
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aO & -17
F:
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	if aP != 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = aQ
m:
	if l&268435456 == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if aR == 0 {
		goto c
	}
	if l&4096 != 0 {
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aS&255 != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	aT = Fn3467(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == -1 {
		aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+aV)+8)) = 0
		aW = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = aW
		goto b
	}
c:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aX != 11 {
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aZ = Fn3466(m, c, f, aY)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = 0
		a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = a2
		goto b
	}
G:
	if X != 0 {
		h = c
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = a3 + a4
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Y))) = d
	h = c
	goto d
r:
	m.StepsLeft = b - 1
	Fn5099(m, o)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4577(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, e, Z, d, aa, ab, ac, ad, ae, x, af, ag, y, z, ah, ai int32
	var aj, f, ak, A, al, B, C, am, an, i, p, ao, D, E, q, F int32
	var j, k, ap, G, aq, ar, H, r, I, s, t, c, as, J, K, L int32
	var at, au, av, N, O, P, Q, R, aw, S, ax, ay, az, u, aA, v int32
	var aB, aC, aD, w, T, aE, aF, aG, aH, aI, aJ, aK, aL, l, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, U, h, n, a0 int32
	var a1, o, V, W, a2, a3, a4, a5, a6, X, a7, a8, a9, g int32
	Y = m.G0
	e = Y - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn4831(m, 0, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d != 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ac
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return g
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = ad + ae
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if af != d {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x+4)))
	h = ag
f:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + a1
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if V&65280 == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if W&128 == 0 {
		goto o
	}
	if W&15 != 8 {
		goto p
	}
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a2 + 1
d:
	g = l1 + 28
	goto b
a:
	m.StepsLeft = b
	return 0
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f + X
	*(*int32)(unsafe.Add(a, uint32(e))) = a6 + X
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8427248, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a8)+8)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a9
	goto b
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a4)+8)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a5
	goto b
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if z == 6 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3587(m, z)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ai)+8)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aj
	goto b
s:
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ak&1 == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if A == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(al+A)))
	if B == 0 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C != 0 {
		i = C
		goto h
	}
t:
	m.StepsLeft = b - 1
	am = Fn3464(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	i = am
h:
	p = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(p+(ao|D)<<2)))
	if E == -1 {
		goto i
	}
	q = p + E
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F == f {
		s = q
		goto j
	}
	j = q
	k = F
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ap != D {
		goto e
	}
	if k == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if G != aq {
		goto e
	}
	m.StepsLeft = b - 1
	ar = Fn7207(m, k+16, f+16, G)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		s = j
		goto j
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if H == -1 {
		goto i
	}
	r = p + H
	I = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if I != f {
		j = r
		k = I
		goto u
	}
	s = r
j:
	t = s
v:
	if t == 0 {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(as)+12))
	K = 1
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L&K != 0 {
		N = K
		goto k
	}
	if L&4 == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	O = base.B2i32(at == J)
x:
	if O != 0 {
		goto y
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P&4 != 0 {
		goto z
	}
	Q = 8502116
A:
	if P&1 != 0 {
		goto B
	}
	R = Q
C:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = 16
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f + S
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aw + S
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8427122, e+32)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ay)+8)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = az
	goto b
g:
	i = d + 128
	goto h
i:
	t = 0
	goto v
y:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u&2 == 0 {
		goto D
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f + v
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aA + v
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8391413, e+v)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aC)+8)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aD
	goto b
k:
	O = N
	goto x
w:
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	av = Fn3151(m, au, J)
	a = m.M
	b = m.StepsLeft
	N = av
	goto k
z:
	Q = 8480924
	goto A
B:
	R = 8514846
	goto C
D:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = w & 2048
	if T == 0 {
		l = u
		goto l
	}
	if w&16 != 0 {
		l = u
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF != 2 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w | 16
E:
	m.StepsLeft = b - 1
	Fn3604(m, c, f)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI != 2 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ & -17
F:
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	if aK != 0 {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = aL
l:
	if l&268435456 == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if aM == 0 {
		goto c
	}
	if l&4096 != 0 {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aN&255 != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	aO = Fn3467(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == -1 {
		aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+aQ)+8)) = 0
		aR = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = aR
		goto b
	}
c:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aS != 11 {
		goto G
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aU = Fn3466(m, c, f, aT)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+aW)+8)) = 0
		aX = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = aX
		goto b
	}
G:
	if T != 0 {
		h = c
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = aY + aZ
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(U))) = d
	h = c
	goto f
p:
	m.StepsLeft = b - 1
	Fn5099(m, o)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4644(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, y, f, i, l, Q, R, n, z, S, T, c, g, j, o, U int32
	var V, p, A, W, X, d, h, k, q, Y, Z, r, B, aa, ab, e int32
	var ac, ad, ae, s, af, C, ag, D, ah, ai, aj, ak, t, al, E, am int32
	var F, an, ao, ap, aq, u, ar, G, as, H, at, au, av, aw, ax, ay int32
	var az, aA, aB, v, aC, I, aD, J, aE, aF, aG, aH, aI, aJ, w, aK int32
	var K, aL, L, aM, aN, aO, aP, aQ, aR, x, aS, N, aT, O, aU, aV int32
	var aW int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + P
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if i&6 == 0 {
		goto k
	}
	if i != 2 {
		goto l
	}
	c = l0 + f
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if j&6 == 0 {
		goto m
	}
	if j != 2 {
		goto n
	}
	d = l0 + g
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if k&6 == 0 {
		goto o
	}
	if k != 2 {
		goto p
	}
	e = l0 + h
d:
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	if ac == 0 {
		goto q
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ad&6 == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if af == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ag + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aj&6 == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if al == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	F = am + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ap&6 == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if ar == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	H = as + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return av
k:
	if i == 8 {
		goto r
	}
	if i != 1 {
		c = 0
		goto b
	}
	c = f
	goto b
l:
	l = l0 + f
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if Q != 10 {
		c = l
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	c = R + 8
	goto b
r:
	n = l0 + f
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if z == 0 {
		goto s
	}
	if z != 10 {
		c = n
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	c = S + 8
	goto b
s:
	m.StepsLeft = b - 1
	Fn4129(m, f, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		c = 11252440
		goto b
	}
a:
	m.StepsLeft = b
	return 0
m:
	if j == 8 {
		goto t
	}
	if j != 1 {
		d = 0
		goto c
	}
	d = g
	goto c
n:
	o = l0 + g
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if U != 10 {
		d = o
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	d = V + 8
	goto c
t:
	p = l0 + g
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if A == 0 {
		goto u
	}
	if A != 10 {
		d = p
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	d = W + 8
	goto c
u:
	m.StepsLeft = b - 1
	Fn4129(m, g, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = 11252440
	goto c
o:
	if k == 8 {
		goto v
	}
	if k != 1 {
		e = 0
		goto d
	}
	e = h
	goto d
p:
	q = l0 + h
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if Y != 10 {
		e = q
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	e = Z + 8
	goto d
v:
	r = l0 + h
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if B == 0 {
		goto w
	}
	if B != 10 {
		e = r
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	e = aa + 8
	goto d
w:
	m.StepsLeft = b - 1
	Fn3627(m, h, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = 11252440
	goto d
q:
	aw = *(*int32)(unsafe.Add(a, _consts[107]))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(aw+ax<<2)))
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32, int32, int32, int32))(m, y, c, d, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aA&6 == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aC == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn5094(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
h:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aG&6 == 0 {
		goto x
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+aH)+8)) = 0
x:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aI&6 == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aK == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn5094(m, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
i:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aO&6 == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0+aP)+8)) = 0
y:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aQ&6 == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aS == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	aT = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn5094(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
j:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aW + 56
}
func Fn4900(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aq, a1, a2, a3, ar, as, a4, o, J, a5, a6, a7, a8, a9, p int32
	var ba, K, bb, at, bc, au, bd, w, av, be, bf, bg, bh, d, q, bi int32
	var bj, bk, bl, bm, bn, bo, U, bp, bq, r, V, br, bs, W, bt, bu int32
	var bv, X, Y, bw, L, bx, by, Z, bz, bA, bB, bC, bD, aa, bE, bF int32
	var bG, bH, bI, ab, bJ, bK, bL, bM, bN, ac, bO, bP, bQ, bR, bS, ad int32
	var bT, bU, bV, bW, bX, ae, bY, bZ, b0, b1, b2, af, aw, ag, b3, b4 int32
	var b5, b6, b7, ah, b8, b9, ca, cb, cc, ai, cd, ce, cf, cg, ch, c int32
	var j, e, ax, ci, x, ay, az, y, cj, z, aA, aB, A, ck, B, aC int32
	var aD, C, cl, aE, k, f, g, cm, N, aj, cn, aF, aG, aH, ak, al int32
	var O, s, t, P, aI, co, aJ, aK, aL, cp, D, aM, aN, E, cq, F int32
	var aO, aP, G, cr, H, aQ, aR, I, cs, aS, l, h, i, ct, Q, am int32
	var cu, aT, aU, aV, an, ao, R, u, v, S, aW, cv, aX, aY, T, cw int32
	var aZ, cx, a0, cy, cz, cA, cB, cC, cD, ap int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n&524288 == 0 {
		goto t
	}
	aq = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	a2 = Fn4901(m, aq, a1, aq)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	d = n
	q = a2
g:
	if d&262143 != 1022 {
		goto u
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+248))
	m.StepsLeft = b - 1
	bl = Fn4903(m, q, bk, bi)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b
	return bl
t:
	if n&4194304 == 0 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = ar + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	o = as
	J = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(as+a4<<3) <= uint32(o) {
		goto x
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(o+6))))
	if a5&8 == 0 {
		goto y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	a7 = Fn4901(m, J, a6, 1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	w = a7
f:
	o = o + 8
	J = w
	goto w
a:
	m.StepsLeft = b
	return 0
x:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = bh
	q = J
	goto g
v:
	av = 0
	if n&16777216 == av {
		d = n
		q = av
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bf = Fn4902(m, be, l1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	d = n
	q = bf
	goto g
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	p = Fn4902(m, a9, l1)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn4903(m, J, p, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if at&64 != 0 {
		w = K
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	au = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		w = K
		goto f
	}
	if at&128 != 0 {
		m.StepsLeft = b - 1
		Fn7239(m, p)
		a = m.M
		b = m.StepsLeft
		w = K
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, p)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	w = K
	goto f
u:
	if d&32768 == 0 {
		Z = q
		goto z
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, uint32(bo)+80))
	if l1 == bn {
		L = U
		goto h
	}
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if bp&1 != 0 {
		L = U
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, _consts[3]))
	r = bq
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+16))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if br != 8 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(V)+16))
	X = bs
m:
	Y = X
C:
	if Y == 0 {
		L = U
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	L = bw
h:
	m.StepsLeft = b - 1
	bx = Fn4903(m, q, L, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Z = bx
z:
	if d&4096 == 0 {
		aa = Z
		goto D
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[2]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+220))
	m.StepsLeft = b - 1
	bC = Fn4903(m, Z, bB, bz)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aa = bC
D:
	if d&256 == 0 {
		ab = aa
		goto E
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[2]))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	m.StepsLeft = b - 1
	bH = Fn4903(m, aa, bG, bE)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ab = bH
E:
	if d&128 == 0 {
		ac = ab
		goto F
	}
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[2]))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+180))
	m.StepsLeft = b - 1
	bM = Fn4903(m, ab, bL, bJ)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ac = bM
F:
	if d&64 == 0 {
		ad = ac
		goto G
	}
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[2]))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+116))
	m.StepsLeft = b - 1
	bR = Fn4903(m, ac, bQ, bO)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ad = bR
G:
	if d&16 == 0 {
		ae = ad
		goto H
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[2]))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+212))
	m.StepsLeft = b - 1
	bW = Fn4903(m, ad, bV, bT)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ae = bW
H:
	if d&32 == 0 {
		af = ae
		goto I
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[2]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+216))
	m.StepsLeft = b - 1
	b1 = Fn4903(m, ae, b0, bY)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	af = b1
I:
	aw = 12
	if d&aw != aw {
		goto J
	}
	ag = 208
n:
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[2]))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+ag)))
	m.StepsLeft = b - 1
	b6 = Fn4903(m, af, b5, b3)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ah = b6
K:
	if d&16384 == 0 {
		ai = ah
		goto L
	}
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[2]))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+228))
	m.StepsLeft = b - 1
	cb = Fn4903(m, ah, ca, b8)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ai = cb
L:
	if d&131072 == 0 {
		c = ai
		goto M
	}
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+232))
	m.StepsLeft = b - 1
	cg = Fn4903(m, ai, cf, cd)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	c = cg
M:
	if d&2 != 0 {
		goto N
	}
	m.StepsLeft = b
	return c
l:
	Y = 0
	goto C
B:
	if V != 0 {
		X = V
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if W == 0 {
		goto O
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bt != 1 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if bu != 0 {
		X = 0
		goto m
	}
O:
	bv = *(*int32)(unsafe.Add(a, uint32(r)+32))
	r = bv
	goto A
J:
	if d&4 != 0 {
		ag = 236
		goto n
	}
	if d&8 == 0 {
		ah = af
		goto K
	}
	ag = 240
	goto n
N:
	if c == 0 {
		goto o
	}
	j = c + 16
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = 0
	if j&3 == ax {
		goto p
	}
	if e == 0 {
		goto p
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ci != 124 {
		goto P
	}
	s = j
	t = e
d:
	P = s
	aI = t
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if co != 124 {
		goto R
	}
	aK = P
S:
	aL = 0
	if j&3 == aL {
		goto q
	}
	if e == 0 {
		goto q
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cp != 38 {
		goto T
	}
	u = j
	v = e
e:
	S = u
	aW = v
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cv != 38 {
		goto V
	}
	aY = S
W:
	if aK|aY != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	T = Fn5300(m, 8534644, 1, j, e)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aZ&64 != 0 {
		ap = T
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = cx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		ap = T
		goto i
	}
	if aZ&128 == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return T
i:
	m.StepsLeft = b
	return ap
o:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[2]))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+244))
	m.StepsLeft = b - 1
	cC = Fn4903(m, c, cB, cz)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ap = cC
	goto i
j:
	aK = 0
	goto S
b:
	if k == 0 {
		goto j
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cm == 124 {
		al = f
		O = g
		goto r
	}
	if uint32(g) < 4 {
		al = f
		O = g
		goto r
	}
	N = f
	aj = g
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	aF = cn ^ 2088533116
	aG = -2139062144
	if (16843008-aF|aF)&aG != aG {
		s = N
		t = aj
		goto d
	}
	aH = N + 4
	ak = aj + -4
	if 3 < uint32(ak) {
		N = aH
		aj = ak
		goto Y
	}
	al = aH
	O = ak
r:
	if O == 0 {
		goto j
	}
	s = al
	t = O
	goto d
p:
	k = base.B2i32(e != ax)
	f = j
	g = e
	goto b
P:
	x = e + -1
	ay = 0
	az = base.B2i32(x != ay)
	y = c + 17
	if y&3 == ay {
		k = az
		f = y
		g = x
		goto b
	}
	if x == 0 {
		k = az
		f = y
		g = x
		goto b
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cj == 124 {
		s = y
		t = x
		goto d
	}
	z = e + -2
	aA = 0
	aB = base.B2i32(z != aA)
	A = c + 18
	if A&3 == aA {
		k = aB
		f = A
		g = z
		goto b
	}
	if z == 0 {
		k = aB
		f = A
		g = z
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ck == 124 {
		s = A
		t = z
		goto d
	}
	B = e + -3
	aC = 0
	aD = base.B2i32(B != aC)
	C = c + 19
	if C&3 == aC {
		k = aD
		f = C
		g = B
		goto b
	}
	if B == 0 {
		k = aD
		f = C
		g = B
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cl == 124 {
		s = C
		t = B
		goto d
	}
	aE = e + -4
	k = base.B2i32(aE != 0)
	f = c + 20
	g = aE
	goto b
R:
	aJ = aI + -1
	if aJ != 0 {
		P = P + 1
		aI = aJ
		goto Q
	}
	goto j
k:
	aY = 0
	goto W
c:
	if l == 0 {
		goto k
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ct == 38 {
		ao = h
		R = i
		goto s
	}
	if uint32(i) < 4 {
		ao = h
		R = i
		goto s
	}
	Q = h
	am = i
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Q)))
	aT = cu ^ 640034342
	aU = -2139062144
	if (16843008-aT|aT)&aU != aU {
		u = Q
		v = am
		goto e
	}
	aV = Q + 4
	an = am + -4
	if 3 < uint32(an) {
		Q = aV
		am = an
		goto Z
	}
	ao = aV
	R = an
s:
	if R == 0 {
		goto k
	}
	u = ao
	v = R
	goto e
q:
	l = base.B2i32(e != aL)
	h = j
	i = e
	goto c
T:
	D = e + -1
	aM = 0
	aN = base.B2i32(D != aM)
	E = c + 17
	if E&3 == aM {
		l = aN
		h = E
		i = D
		goto c
	}
	if D == 0 {
		l = aN
		h = E
		i = D
		goto c
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cq == 38 {
		u = E
		v = D
		goto e
	}
	F = e + -2
	aO = 0
	aP = base.B2i32(F != aO)
	G = c + 18
	if G&3 == aO {
		l = aP
		h = G
		i = F
		goto c
	}
	if F == 0 {
		l = aP
		h = G
		i = F
		goto c
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cr == 38 {
		u = G
		v = F
		goto e
	}
	H = e + -3
	aQ = 0
	aR = base.B2i32(H != aQ)
	I = c + 19
	if I&3 == aQ {
		l = aR
		h = I
		i = H
		goto c
	}
	if H == 0 {
		l = aR
		h = I
		i = H
		goto c
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cs == 38 {
		u = I
		v = H
		goto e
	}
	aS = e + -4
	l = base.B2i32(aS != 0)
	h = c + 20
	i = aS
	goto c
V:
	aX = aW + -1
	if aX != 0 {
		S = S + 1
		aW = aX
		goto U
	}
	goto k
X:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	m.StepsLeft = b
	return T
}
func Fn5102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aA, f, aB, F, c, G, S, T, p, H, q, U, aC, v, I int32
	var aD, V, W, X, Y, Z, aa, ab, r, J, i, s, t, w, ac, aE int32
	var aF, ad, ae, aG, af, d, h, e, u, ag, ah, ai, aj, aH, ak, K int32
	var j, k, n, al, am, an, aI, ao, o, ap, L, N, aJ, aq, ar, aK int32
	var O, x, P, Q, R, y, as, z, A, at, aL, aM, au, aN, av, aw int32
	var ax, ay, B, C, D, E, g int32
	var aO, az, aP float64
	l = 0
	aA = m.G0
	f = aA - 16
	m.G0 = f
	if l1 == l {
		g = l
		goto a
	}
	if l5 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
n:
	if l6 == 0 {
		goto o
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(aB)
o:
	F = l1
	c = l0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	S = G + -9
	if 23 < uint32(S) {
		goto h
	}
	if int32(1)<<(uint(S)%32)&8388639 == 0 {
		goto h
	}
	F = F + -1
	c = c + 1
	goto p
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
h:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	switch G + -43 {
	case 0, 2:
		goto q
	default:
	}
	p = c
r:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 9 < uint32((H+-48)&255) {
		goto s
	}
	q = p + 1
	U = H
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U&255 != 48 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	q = q + 1
	U = aC
	goto t
q:
	T = c + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	p = T
	goto r
i:
	r = V
	J = W
	i = X
	s = Y
	t = Z
	w = aa
	ac = ab
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch J {
	case 0:
		goto v
	default:
	}
	if l3 == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aO = Fn143(m, c, f+12)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = aF
	ap = 5
	az = aO
x:
	if o == c+F {
		goto c
	}
	L = o
	N = l0 + l1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aq = aJ + -9
	if 23 < uint32(aq) {
		goto l
	}
	if int32(1)<<(uint(aq)%32)&8388639 == 0 {
		goto l
	}
	L = L + 1
	N = N + -1
	goto y
s:
	if H&255 != 46 {
		g = l
		goto a
	}
	I = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if 9 < uint32((aD+-48)&255) {
		g = I
		goto a
	}
	V = I
	W = 1
	X = p
	Y = l
	Z = l
	aa = I
	ab = l4
	goto i
u:
	v = 0
	V = v
	W = v
	X = q + -1
	Y = 4
	Z = v
	aa = v
	ab = l
	goto i
d:
	J = 1
	i = B
	s = C
	t = D
	ac = E
	goto j
z:
	r = r + ag
	J = 0
	i = ah
	s = h
	t = e
	w = w*10 + u + -48
	goto j
A:
	if l5 == 0 {
		B = j
		C = k
		D = n
		E = 1
		goto d
	}
	an = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aI == 45 {
		goto B
	}
	ao = an
C:
	*(*int32)(unsafe.Add(a, uint32(l5))) = ao
	B = j
	C = k
	D = n
	E = an
	goto d
m:
	o = al
	ap = am
	az = float64(0)
	goto x
b:
	if 11 <= r {
		goto A
	}
	al = j
	am = k
	goto m
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 9 < uint32((u+-48)&255) {
		goto D
	}
	ag = 1
	ah = d + ag
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	goto z
v:
	if base.B2i32(l3 == 0)&(l4^1) != 0 {
		d = i
		h = s
		e = t
		goto e
	}
	if 10 < r {
		j = i
		k = s
		n = t
		goto b
	}
	d = i
	h = s
	e = t
	goto e
w:
	if ac&1 == 0 {
		goto E
	}
	al = i
	am = 5
	goto m
k:
	m.StepsLeft = b
	return 0
E:
	ad = 1
	ae = i + ad
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ae
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aG == 46 {
		goto F
	}
	af = 2
G:
	d = ae
	h = 5
	e = af
	goto e
F:
	af = ad
	goto G
D:
	if u != 46 {
		goto H
	}
	if e == 0 {
		B = d
		C = h
		D = e
		E = l4
		goto d
	}
H:
	if u == 101 {
		goto I
	}
	if u != 69 {
		j = d
		k = h
		n = e
		goto b
	}
	if !(uint32(e) < 2) {
		j = d
		k = h
		n = e
		goto b
	}
J:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch ai + -43 {
	case 0, 2:
		goto K
	default:
		ak = ai
		K = d
	}
L:
	if uint32((ak+-48)&255) < 10 {
		B = K
		C = h
		D = e
		E = l4
		goto d
	}
	j = K
	k = h
	n = e
	goto b
I:
	if 1 < uint32(e) {
		j = d
		k = h
		n = e
		goto b
	}
	goto J
K:
	aj = d + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ak = aH
	K = aj
	goto L
B:
	ao = -1
	goto C
c:
	if ap&255 != 4 {
		goto M
	}
	if r != 10 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o+-10))))
	if x == 0 {
		z = O
		A = x
		goto g
	}
	if x != O&255 {
		z = O
		A = x
		goto g
	}
	P = o + -9
	Q = 10170669
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if y == 0 {
		z = R
		A = y
		goto g
	}
	as = 1
	if y == R&255 {
		P = P + as
		Q = Q + as
		goto N
	}
	z = R
	A = y
g:
	at = A - z&255
	if at < 0 {
		goto f
	}
	if at != 0 {
		goto O
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aL == 45 {
		goto f
	}
O:
	if l3 == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	aP = Fn143(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = aP
P:
	au = 5
	if l5 == 0 {
		g = au
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aN == 45 {
		goto Q
	}
	av = 1
R:
	*(*int32)(unsafe.Add(a, uint32(l5))) = av
	g = au
	goto a
l:
	if N == o {
		goto c
	}
	ar = 0
	if l4 == ar {
		g = ar
		goto a
	}
	if l6 == 0 {
		goto c
	}
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(aK)
	goto c
M:
	ay = 5
	if l3 == 0 {
		g = ay
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = az
	g = ay
	goto a
f:
	aw = 4
	if l2 == 0 {
		g = aw
		goto a
	}
	if G == 45 {
		goto S
	}
	ax = w
T:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ax
	g = aw
	goto a
Q:
	av = -1
	goto R
S:
	ax = 0 - w
	goto T
}
func Fn5103(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, c, h, E, F, G, i, H, I, J, s, q, K, L, o int32
	var N, O, P, j, Q, R, g, S, T, U, k, V, W, t, X, l int32
	var Y, Z, f, aa, ab, u, p, ac, ad, ae, v, af, w, ag, ah, x int32
	var ai, aj, ak, al, am, an, ao, y, z, ap, aq, ar, e int32
	var d, A, r, B, n, as float64
	C = 0
	D = m.G0
	c = D - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(C)
	h = l0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch E + -1 {
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6, 8:
		goto q
	case 7:
		goto r
	case 9:
		goto s
	}
f:
	e = 0
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
m:
	e = 1
	goto a
q:
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ar)
	goto f
n:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	e = aq
	goto a
s:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = y + 8
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if ap != 4 {
		h = z
		goto l
	}
	goto t
r:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, x, c+8, 4)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak == -1 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	if am == 0 {
		goto v
	}
u:
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(an)
	goto f
p:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(s)
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	K = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if 57 < K {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	o = Fn5102(m, q+16, L, c+28, c+8, 1, 0, c+27)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if o != 0 {
		goto x
	}
w:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(O)
	e = s
	goto a
o:
	d = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.I64_reinterpret_f64(d)&9223372036854775807 < 9218868437227405312 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	i = 0
g:
	if base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(d, base.F64_convert_i32_s(i)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5105(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
d:
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	if I == 0 {
		e = i
		goto a
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(J)
	e = i
	goto a
y:
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto z
	}
	if base.F64_lt(d, float64(-2.147483648e+09)) == 0 {
		goto A
	}
z:
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	A = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), A)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto B
	}
	B = r
C:
	i = base.I32_trunc_sat_f64_u(B)
	goto g
b:
	m.StepsLeft = b
	return 0
A:
	i = base.I32_trunc_sat_f64_s(d)
	goto g
B:
	B = base.F64_add(base.F64_ceil(r), A)
	goto C
x:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if P != 1 {
		goto D
	}
	if o == 4 {
		g = 0
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if Q&64 != 0 {
		g = j
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
	g = j
h:
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8505899, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	if T == 0 {
		goto E
	}
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(U)
	k = 0
	if g == k {
		e = k
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if V&64 != 0 {
		e = k
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	t = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		e = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	e = k
	goto a
c:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = ah
	goto a
e:
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.I64_reinterpret_f64(n)&9223372036854775807 < 9218868437227405312 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn5106(m, f)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	p = 0
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	as = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_eq(as, base.F64_convert_i32_s(p)) != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5107(m, f)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	if ad == 0 {
		goto j
	}
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ae)
j:
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if v&64 != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	w = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto c
	}
	if v&128 == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
k:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if Y&64 != 0 {
		f = l
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Z + 1
	f = l
	goto e
E:
	if o == 4 {
		goto c
	}
	if g != 0 {
		f = g
		goto e
	}
	goto k
D:
	if o != 4 {
		goto k
	}
	goto c
F:
	if base.F64_gt(n, float64(2.147483647e+09)) != 0 {
		goto H
	}
	if base.F64_lt(n, float64(-2.147483648e+09)) == 0 {
		goto I
	}
H:
	m.StepsLeft = b - 1
	Fn5106(m, f)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if base.F64_gt(n, float64(0)) != 0 {
		goto J
	}
	u = -2147483648
K:
	p = u
	goto i
I:
	p = base.I32_trunc_sat_f64_s(n)
	goto i
J:
	u = 2147483647
	goto K
G:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto c
v:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = ao
	goto a
}
func Fn5257(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, d, W, i, X, Y, g, Z, t, aa, ab, u, v, w, x, ac int32
	var e, o, ad, ae, y, z, af, ag, ah, p, j, ai, A, B, C, aj int32
	var ak, al, am, k, an, ao, l, c, ap, D, aq, E, ar, as, F, G int32
	var H, I, q, h, J, at, K, au, L, av, aw, ax, ay, N, O, P int32
	var az, f, r, aA, aB, Q, R, aC, aD, aE, s, n, aF, S, T, U int32
	var aG, aH, aI, aJ int32
	var aK, aL int64
	V = m.G0
	d = V - 16
	m.G0 = d
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if W&4 == 0 {
		goto j
	}
	i = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(X) <= uint32(i) {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = Y + i<<4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Z == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	t = m.T0[l1].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if t&1 == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab + u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = v + u
	x = 24
	ac = base.I32_div_u_s(i*x, x)
	if w != ac {
		goto d
	}
	e = w
	o = v<<4 + -24
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+o))))
	if ae == 0 {
		e = e + -1
		o = o + -16
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(y) < uint32(e) {
		goto n
	}
	z = e
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if af == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[110]))
	ah = *(*int32)(unsafe.Add(a, _consts[111]))
	p = ag * 12
	j = ah
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if ai != l0 {
		goto q
	}
	A = j + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(B) < uint32(e) {
		goto r
	}
	C = e
s:
	*(*int32)(unsafe.Add(a, uint32(A))) = C
q:
	p = p + -12
	j = j + 12
	goto p
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
j:
	k = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(an) <= uint32(k) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = k * 24
	c = ao + l
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ap == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	D = m.T0[l1].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if D&1 == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E+(ar|as)<<2)))
	if F == l {
		q = 0
		goto u
	}
	G = F
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = E + G
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I != l {
		G = I
		goto v
	}
	q = H
u:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h == 0 {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if J&64 != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	K = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto f
	}
	if J&128 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
w:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = L
z:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ay + N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = O + N
	az = base.I32_div_u_s(l, int32(24))
	if P != az {
		goto g
	}
	f = P
	r = O*24 + -40
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+r))))
	if aB == 0 {
		f = f + -1
		r = r + -24
		goto A
	}
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(Q) < uint32(f) {
		goto C
	}
	R = f
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = R
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aC == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, _consts[110]))
	aE = *(*int32)(unsafe.Add(a, _consts[111]))
	s = aD * 12
	n = aE
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if aF != l0 {
		goto F
	}
	S = n + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(T) < uint32(f) {
		goto G
	}
	U = f
H:
	*(*int32)(unsafe.Add(a, uint32(S))) = U
F:
	s = s + -12
	n = n + 12
	goto E
h:
	i = i + 1
	goto k
c:
	if t&2 != 0 {
		goto b
	}
	goto h
a:
	m.StepsLeft = b
	return
d:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aj == 0 {
		goto I
	}
	aK = *(*int64)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(d))) = aK
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
n:
	z = y
	goto o
r:
	C = B
	goto s
I:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	goto c
i:
	k = k + 1
	goto t
e:
	if D&2 != 0 {
		goto b
	}
	goto i
x:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
y:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(av+(aw|ax)<<2))) = L
	goto z
g:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aG == 0 {
		goto J
	}
	aL = *(*int64)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(d))) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto e
C:
	R = Q
	goto D
G:
	U = T
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto e
}
func Fn5258(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, d, W, i, X, Y, g, Z, t, aa, ab, u, v, w, x, ac int32
	var e, o, ad, ae, y, z, af, ag, ah, p, j, ai, A, B, C, aj int32
	var ak, al, am, k, an, ao, l, c, ap, D, aq, E, ar, as, F, G int32
	var H, I, q, h, J, at, K, au, L, av, aw, ax, ay, N, O, P int32
	var az, f, r, aA, aB, Q, R, aC, aD, aE, s, n, aF, S, T, U int32
	var aG, aH, aI, aJ int32
	var aK, aL int64
	V = m.G0
	d = V - 16
	m.G0 = d
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if W&4 == 0 {
		goto j
	}
	i = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(X) <= uint32(i) {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = Y + i<<4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Z == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if t&1 == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab + u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = v + u
	x = 24
	ac = base.I32_div_u_s(i*x, x)
	if w != ac {
		goto d
	}
	e = w
	o = v<<4 + -24
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+o))))
	if ae == 0 {
		e = e + -1
		o = o + -16
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(y) < uint32(e) {
		goto n
	}
	z = e
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if af == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[110]))
	ah = *(*int32)(unsafe.Add(a, _consts[111]))
	p = ag * 12
	j = ah
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if ai != l0 {
		goto q
	}
	A = j + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(B) < uint32(e) {
		goto r
	}
	C = e
s:
	*(*int32)(unsafe.Add(a, uint32(A))) = C
q:
	p = p + -12
	j = j + 12
	goto p
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
j:
	k = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(an) <= uint32(k) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = k * 24
	c = ao + l
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ap == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	D = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if D&1 == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E+(ar|as)<<2)))
	if F == l {
		q = 0
		goto u
	}
	G = F
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = E + G
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I != l {
		G = I
		goto v
	}
	q = H
u:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h == 0 {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if J&64 != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	K = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto f
	}
	if J&128 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
w:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = L
z:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ay + N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = O + N
	az = base.I32_div_u_s(l, int32(24))
	if P != az {
		goto g
	}
	f = P
	r = O*24 + -40
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+r))))
	if aB == 0 {
		f = f + -1
		r = r + -24
		goto A
	}
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(Q) < uint32(f) {
		goto C
	}
	R = f
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = R
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aC == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, _consts[110]))
	aE = *(*int32)(unsafe.Add(a, _consts[111]))
	s = aD * 12
	n = aE
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if aF != l0 {
		goto F
	}
	S = n + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(T) < uint32(f) {
		goto G
	}
	U = f
H:
	*(*int32)(unsafe.Add(a, uint32(S))) = U
F:
	s = s + -12
	n = n + 12
	goto E
h:
	i = i + 1
	goto k
c:
	if t&2 != 0 {
		goto b
	}
	goto h
a:
	m.StepsLeft = b
	return
d:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aj == 0 {
		goto I
	}
	aK = *(*int64)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(d))) = aK
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
n:
	z = y
	goto o
r:
	C = B
	goto s
I:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	goto c
i:
	k = k + 1
	goto t
e:
	if D&2 != 0 {
		goto b
	}
	goto i
x:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
y:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(av+(aw|ax)<<2))) = L
	goto z
g:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aG == 0 {
		goto J
	}
	aL = *(*int64)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(d))) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto e
C:
	R = Q
	goto D
G:
	U = T
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto e
}
func Fn5259(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, d, v, ab, o, w, ac, j, k, c, ad, x, ae, y, af, ag int32
	var z, A, B, C, p, g, D, ah, E, ai, F, aj, ak, al, am, G int32
	var H, I, an, q, e, ao, ap, J, K, aq, ar, as, l, r, at, L int32
	var N, O, au, av, aw, ax, s, P, ay, i, h, az, Q, aA, aB, R int32
	var S, T, U, aC, t, f, aD, aE, V, W, aF, aG, aH, n, u, aI int32
	var X, Y, Z, aJ, aK, aL, aM int32
	var aN, aO int64
	aa = m.G0
	d = aa - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ab&4 != 0 {
		goto h
	}
	o = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto a
	}
	w = o
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = w + -1
	k = j * 24
	c = ac + k
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ad == 0 {
		o = j
		goto i
	}
	m.StepsLeft = b - 1
	x = m.T0[l1].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if x&1 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y+(af|ag)<<2)))
	if z == k {
		p = 0
		goto k
	}
	A = z
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = y + A
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C != k {
		A = C
		goto l
	}
	p = B
k:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if D&64 != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	E = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto d
	}
	if D&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
m:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
p:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am + G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = H + G
	an = base.I32_div_u_s(k, int32(24))
	if I != an {
		goto e
	}
	q = H*24 + -40
	e = I
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+q))))
	if ap == 0 {
		q = q + -24
		e = e + -1
		goto q
	}
r:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(J) < uint32(e) {
		goto s
	}
	K = e
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aq == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, _consts[110]))
	as = *(*int32)(unsafe.Add(a, _consts[111]))
	l = as
	r = ar * 12
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if at != l0 {
		goto v
	}
	L = l + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(N) < uint32(e) {
		goto w
	}
	O = e
x:
	*(*int32)(unsafe.Add(a, uint32(L))) = O
v:
	l = l + 12
	r = r + -12
	goto u
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
h:
	s = v
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto a
	}
	P = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = P + -1
	h = ay + i<<4
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if az == 0 {
		s = i
		goto y
	}
	m.StepsLeft = b - 1
	Q = m.T0[l1].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if Q&1 == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aB + R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = S + R
	U = 24
	aC = base.I32_div_u_s(i*U, U)
	if T != aC {
		goto g
	}
	t = S<<4 + -24
	f = T
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto B
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+t))))
	if aE == 0 {
		t = t + -16
		f = f + -1
		goto A
	}
B:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(V) < uint32(f) {
		goto C
	}
	W = f
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aF == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, _consts[110]))
	aH = *(*int32)(unsafe.Add(a, _consts[111]))
	n = aH
	u = aG * 12
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if aI != l0 {
		goto F
	}
	X = n + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(Y) < uint32(f) {
		goto G
	}
	Z = f
H:
	*(*int32)(unsafe.Add(a, uint32(X))) = Z
F:
	n = n + 12
	u = u + -12
	goto E
c:
	if j == 0 {
		goto a
	}
	if x&2 == 0 {
		w = j
		goto j
	}
	goto a
b:
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto d
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aj+(ak|al)<<2))) = F
	goto p
e:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if au == 0 {
		goto I
	}
	aN = *(*int64)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(d))) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto c
s:
	K = J
	goto t
w:
	O = N
	goto x
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto c
f:
	if i == 0 {
		goto a
	}
	if Q&2 == 0 {
		P = i
		goto z
	}
	goto a
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aJ == 0 {
		goto J
	}
	aO = *(*int64)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(d))) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto f
C:
	W = V
	goto D
G:
	Z = Y
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	goto f
}
func Fn5320(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, K, L, d, N, O, P, Q, R, S, T, U int32
	var V, W, j, k, e, X, Y, Z, aa, l, ab, f, g, ac, n, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, c, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, h, o, aB, p, aC, q, aD, aE int32
	var aF, aG, r, aH, aI, aJ, aK, s, aL, t, aM, u, aN, aO, aP, aQ int32
	var v, aR, aS, aT, aU, w, aV, x, aW, y, aX, aY, aZ, a0, z, a1 int32
	var a2, a3, a4, A, a5, B, C, a6, D, a7, a8, a9, ba, E, bb, bc int32
	var bd, be, bf, bg int32
	var i int64
	_, _, _, _, _, _, _ = H, N, ac, as, ay, a4, bf
	F = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if F != 0 {
		goto g
	}
	G = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(G)
g:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, _consts[113])) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, _consts[114])) = J
	m.StepsLeft = b - 1
	Fn5434(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn255(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn131(m, 11249468, 104, 1427, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = d
	*(*int32)(unsafe.Add(a, _consts[116])) = d
	*(*int32)(unsafe.Add(a, _consts[117])) = d
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[118])) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[119])) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[120])) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[121])) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, _consts[122])) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, _consts[123])) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, _consts[124])) = U
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, _consts[125])) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, _consts[126])) = W
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto h
	}
	k = 2708
i:
	*(*int32)(unsafe.Add(a, _consts[127])) = k
	e = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = 1425
	*(*int32)(unsafe.Add(a, _consts[101])) = 1426
	*(*int32)(unsafe.Add(a, _consts[129])) = 2709
	*(*int32)(unsafe.Add(a, _consts[130])) = 2710
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, _consts[131])) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, _consts[132])) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, _consts[133])) = Z
	*(*int32)(unsafe.Add(a, _consts[134])) = e
	*(*int32)(unsafe.Add(a, _consts[102])) = e
	*(*int32)(unsafe.Add(a, _consts[135])) = e
	*(*int32)(unsafe.Add(a, _consts[136])) = 10154464
	aa = 1
	*(*uint8)(unsafe.Add(a, _consts[137])) = uint8(aa)
	*(*int32)(unsafe.Add(a, _consts[138])) = 10168448
	l = 8572708
	m.StepsLeft = b - 1
	ab = Fn7221(m, l)
	a = m.M
	b = m.StepsLeft
	f = ab + 1
	m.StepsLeft = b - 1
	g = Fn7235(m, f)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, g, l, f)
b:
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = 52
	*(*int32)(unsafe.Add(a, _consts[140])) = g
	m.StepsLeft = b - 1
	n = Fn7236(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[141])) = n
	m.StepsLeft = b - 1
	ad = Fn7236(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[142])) = ad
	m.StepsLeft = b - 1
	ae = Fn7236(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[143])) = ae
	m.StepsLeft = b - 1
	af = Fn7236(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[144])) = af
	m.StepsLeft = b - 1
	Fn5199(m, n, 1024, 1473, 1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[142]))
	m.StepsLeft = b - 1
	Fn5199(m, ah, 64, 2711, 1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[143]))
	m.StepsLeft = b - 1
	Fn5199(m, aj, 8, 2712, 1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	Fn5199(m, al, 128, 2713, 1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5199(m, 11250896, 32, 2714, 1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4861(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = 0
	base.MemoryFill(m, int32(11164696), c, int32(64))
	base.MemoryFill(m, int32(11164544), c, int32(140))
	*(*int32)(unsafe.Add(a, _consts[145])) = c
	*(*int32)(unsafe.Add(a, _consts[146])) = 4
	ap = 1
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(ap)
	*(*int32)(unsafe.Add(a, _consts[148])) = c
	*(*int64)(unsafe.Add(a, _consts[149])) = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = c
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[152])) = 30711
	aq = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[1])) = aq<<2 + -1
	m.StepsLeft = b - 1
	Fn5287(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	as = Fn3300(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn237(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, 8522611, 7, 1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ay = Fn4909(m, aw, 1, 2715)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4853(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	h = 11253092
	o = 0
	base.MemoryFill(m, h, o, int32(84))
	aB = 149
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(aB)
	p = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[156]))))
	q = *(*int32)(unsafe.Add(a, _consts[138]))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(q+p<<2)+2)))
	if aD&128 == o {
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if uint32(aF) <= uint32(aE) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4778(m, h)
	a = m.M
	b = m.StepsLeft
c:
	aG = *(*int32)(unsafe.Add(a, _consts[136]))
	r = 2
	aH = *(*int32)(unsafe.Add(a, uint32(q+aC<<(uint(r)%32))))
	m.StepsLeft = b - 1
	aI = Fn4779(m, aH, h)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(aG+aI<<(uint(r)%32))))
	*(*int32)(unsafe.Add(a, _consts[159])) = aJ
	aK = 149
	*(*uint8)(unsafe.Add(a, _consts[160])) = uint8(aK)
	s = 11253120
	aL = 0
	t = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[156]))))
	u = *(*int32)(unsafe.Add(a, _consts[138]))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(u+t<<2)+2)))
	if aN&128 == aL {
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	if uint32(aP) <= uint32(aO) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4778(m, s)
	a = m.M
	b = m.StepsLeft
d:
	aQ = *(*int32)(unsafe.Add(a, _consts[136]))
	v = 2
	aR = *(*int32)(unsafe.Add(a, uint32(u+aM<<(uint(v)%32))))
	m.StepsLeft = b - 1
	aS = Fn4779(m, aR, s)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(aQ+aS<<(uint(v)%32))))
	*(*int32)(unsafe.Add(a, _consts[163])) = aT
	aU = 149
	*(*uint8)(unsafe.Add(a, _consts[164])) = uint8(aU)
	w = 11253148
	aV = 0
	x = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[156]))))
	y = *(*int32)(unsafe.Add(a, _consts[138]))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y+x<<2)+2)))
	if aX&128 == aV {
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if uint32(aZ) <= uint32(aY) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4778(m, w)
	a = m.M
	b = m.StepsLeft
e:
	a0 = *(*int32)(unsafe.Add(a, _consts[136]))
	z = 2
	a1 = *(*int32)(unsafe.Add(a, uint32(y+aW<<(uint(z)%32))))
	m.StepsLeft = b - 1
	a2 = Fn4779(m, a1, w)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(a0+a2<<(uint(z)%32))))
	*(*int32)(unsafe.Add(a, _consts[167])) = a3
	a4 = 1132
	A = 0
	*(*int32)(unsafe.Add(a, _consts[168])) = A
	i = 0
	*(*int64)(unsafe.Add(a, _consts[169])) = i
	*(*int64)(unsafe.Add(a, _consts[170])) = i
	*(*int64)(unsafe.Add(a, _consts[171])) = i
	a5 = 158
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(a5)
	B = 11253548
	C = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[156]))))
	D = *(*int32)(unsafe.Add(a, _consts[138]))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(D+C<<2)+2)))
	if a7&128 == A {
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[173])))
	if uint32(a9) <= uint32(a8) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4778(m, B)
	a = m.M
	b = m.StepsLeft
f:
	ba = *(*int32)(unsafe.Add(a, _consts[136]))
	E = 2
	bb = *(*int32)(unsafe.Add(a, uint32(D+a6<<(uint(E)%32))))
	m.StepsLeft = b - 1
	bc = Fn4779(m, bb, B)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(ba+bc<<(uint(E)%32))))
	*(*int32)(unsafe.Add(a, _consts[171])) = bd
	m.StepsLeft = b - 1
	Fn168(m)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bf = Fn5309(m)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
h:
	k = j
	goto i
}
func Fn5498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var T, as, c, at, d, x, j, U, au, u, k, l, g, v, h, y int32
	var n, av, z, w, A, V, B, C, aw, o, D, W, X, E, Y, Z int32
	var aa, F, ax, e, G, ab, ay, az, p, ac, ad, H, I, aA, q, J int32
	var ae, af, K, ag, ah, ai, L, aB, aC, aj, r, ak, al, N, O, aD int32
	var s, P, am, an, Q, ao, ap, aq, R, aE, aF, aG, aH, aI, t, ar int32
	var S, aJ, aK, i, aL, f int32
	T = 0
	as = m.G0
	c = as - 16
	m.G0 = c
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l4))) = T
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 65536
	d = at
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(d) {
		goto t
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if x == 32 {
		goto u
	}
	if x != 9 {
		goto v
	}
u:
	d = d + 1
	goto s
c:
	l = u
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = 0
	if uint32(l1) <= uint32(l) {
		f = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v == 9 {
		goto f
	}
	if v == 32 {
		goto f
	}
	if v == 125 {
		goto x
	}
	if v != 44 {
		f = g
		goto a
	}
	h = l + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(h) {
		f = g
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if y == 32 {
		goto z
	}
	if y != 9 {
		goto A
	}
z:
	h = h + 1
	goto y
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	u = d
	k = 1
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if 9 < uint32((x+-48)&255) {
		u = d
		k = 1
		goto c
	}
	j = d + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 0
	if uint32(j) < uint32(l1) {
		goto C
	}
	u = l1
	k = U
	goto c
D:
	u = j + 0
	k = U
	goto c
C:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((au+-48)&255) < 10 {
		j = j + 1
		goto B
	}
	goto D
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
g:
	V = c + 12
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = B
	if uint32(l1) <= uint32(C) {
		F = B
		goto h
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if 9 < uint32((aw+-48)&255) {
		F = B
		goto h
	}
	o = C
	D = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(o) {
		goto i
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 9 < uint32((W+-48)&255) {
		goto i
	}
	X = o + 1
	E = D*10 + W + -48
	if uint32(E) <= 65535 {
		o = X
		D = E
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 105
	Y = X
	Z = 0
	aa = E
F:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aa
	*(*int32)(unsafe.Add(a, uint32(V))) = Y
	F = Z
h:
	if F == 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = ax
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(e) {
		goto I
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if G == 32 {
		goto J
	}
	if G != 9 {
		goto K
	}
J:
	e = e + 1
	goto H
e:
	w = z
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(w) {
		f = g
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if A == 9 {
		goto j
	}
	if A == 32 {
		goto j
	}
	if A == 125 {
		goto g
	}
	f = g
	goto a
M:
	if k != 0 {
		f = g
		goto a
	}
	z = h
	goto e
x:
	if k != 0 {
		f = g
		goto a
	}
	goto g
A:
	if 9 < uint32((y+-48)&255) {
		goto M
	}
	n = h + 1
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) < uint32(l1) {
		goto O
	}
	z = l1
	goto e
f:
	l = l + 1
	goto w
P:
	z = n + 0
	goto e
O:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32((av+-48)&255) < 10 {
		n = n + 1
		goto N
	}
	goto P
j:
	w = w + 1
	goto L
b:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	f = i
	goto a
d:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = aI
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(t) {
		goto k
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ar == 32 {
		goto R
	}
	if ar != 9 {
		goto k
	}
R:
	t = t + 1
	goto Q
l:
	if aj&255 == 125 {
		goto S
	}
	r = e + 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	if uint32(l1) <= uint32(r) {
		goto m
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ak == 32 {
		goto U
	}
	if ak != 9 {
		goto m
	}
U:
	r = r + 1
	goto T
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aj = G
	goto l
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aj = aC
	goto l
G:
	ab = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ay != 0 {
		i = ab
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = az + 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(p) {
		goto n
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ac == 32 {
		goto W
	}
	if ac != 9 {
		goto n
	}
W:
	p = p + 1
	goto V
i:
	Y = o
	Z = 1
	aa = D
	goto F
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	ad = c + 12
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = H
	if uint32(l1) <= uint32(I) {
		L = H
		goto o
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if 9 < uint32((aA+-48)&255) {
		L = H
		goto o
	}
	q = I
	J = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(q) {
		goto p
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if 9 < uint32((ae+-48)&255) {
		goto p
	}
	af = q + 1
	K = J*10 + ae + -48
	if uint32(K) <= 65535 {
		q = af
		J = K
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 105
	ag = af
	ah = 0
	ai = K
Y:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ai
	*(*int32)(unsafe.Add(a, uint32(ad))) = ag
	L = ah
o:
	if L != 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aB == 0 {
		goto d
	}
	i = ab
	goto b
p:
	ag = q
	ah = 1
	ai = J
	goto Y
S:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH
	goto d
m:
	al = c + 12
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = N
	if uint32(l1) <= uint32(O) {
		R = N
		goto q
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if 9 < uint32((aD+-48)&255) {
		R = N
		goto q
	}
	s = O
	P = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(s) {
		goto r
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 9 < uint32((am+-48)&255) {
		goto r
	}
	an = s + 1
	Q = P*10 + am + -48
	if uint32(Q) <= 65535 {
		s = an
		P = Q
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 105
	ao = an
	ap = 0
	aq = Q
aa:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aq
	*(*int32)(unsafe.Add(a, uint32(al))) = ao
	R = ap
q:
	if R != 0 {
		goto ab
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aE != 0 {
		i = 0
		goto b
	}
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aG <= aF {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 104
	i = 0
	goto b
r:
	ao = s
	ap = 1
	aq = P
	goto aa
k:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t + S
	if l2 == 0 {
		goto ac
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ
ac:
	if l3 == 0 {
		i = S
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aK
	i = S
	goto b
}
func Fn5521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Y, k, Z, l, aL, aa, ab, ac, aM, aN, H, ad, ae, af, ag, r int32
	var ah, e, n, ai, c, o, aj, ak, aO, aP, al, I, aQ, am, f, g int32
	var J, d, s, an, aR, ao, aS, ap, aT, aq, aU, aV, aW, ar, as, at int32
	var t, u, v, w, au, aX, K, aY, aZ, av, aw, a0, ax, ay, az, aA int32
	var aB, aC, h, aD, L, aE, p, aF, N, a1, a2, x, q, aG, a3, O int32
	var a4, aH, i, j, a5, P, Q, aI, R, y, S, a6, z, A, B, a7 int32
	var a8, a9, aJ, C, T, aK, U, D, V, ba, E, F, G, bb, bc, bd int32
	var W, X int32
	Y = 255
	if uint32(l6) < uint32(Y) {
		goto k
	}
	k = Y
l:
	Z = 0
	if l2&8 == Z {
		aB = Z
		goto d
	}
	if l2&655360 != 0 {
		goto m
	}
	l = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) < uint32(l5+l) {
		aB = l
		goto d
	}
	aL = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(aL+l5+l))))
	ab = l0 + int32(uint32(aa)>>3)
	ac = 1
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	aN = int32(int64(ac<<(uint(aa&7)%32)) | int64(aM))
	*(*uint8)(unsafe.Add(b, uint32(ab))) = uint8(aN)
	l = l + ac
	goto n
k:
	k = l6
	goto l
e:
	aF = aC & 524288
	if aF != 0 {
		goto o
	}
	N = aE
p:
	a1 = *(*int32)(unsafe.Add(b, uint32(l4)+148))
	if uint32(p) <= uint32(a1) {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(l4)+152))
	if uint32(N) < uint32(a2) {
		X = L
		goto a
	}
q:
	x = L
	q = p
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aD) < uint32(q) {
		goto s
	}
	aG = l0 + int32(uint32(q)>>3)
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	O = 1
	a4 = int32(int64(a3) | int64(O<<(uint(q&7)%32)))
	*(*uint8)(unsafe.Add(b, uint32(aG))) = uint8(a4)
	x = x + O
	q = q + O
	goto r
d:
	aC = l2
	h = l6
	aD = k
	L = aB
	aE = k
	p = l5
	goto e
m:
	H = l2 & -9
	ad = l5
	ae = l6
	af = k
	ag = 0
	r = l5
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = ad
	e = ae
	n = af
	ai = ag
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = ah
	o = ai
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(e) < uint32(c) {
		goto v
	}
	aj = base.I32_div_s(c, int32(128))
	ak = 1
	aO = int32(*(*uint16)(unsafe.Add(b, uint32(aj<<(uint(ak)%32))+uint32(_consts[174]))))
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(10226128+aO<<8+(c-aj<<7)<<(uint(ak)%32)))))
	al = aP * 12
	I = int32(*(*uint8)(unsafe.Add(b, uint32(al)+uint32(_consts[175]))))
	if I == 0 {
		goto w
	}
	if l3&128 == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(I<<2)+uint32(_consts[176])))
	if 127 < uint32(aQ) {
		goto f
	}
w:
	am = *(*int32)(unsafe.Add(b, uint32(al)+uint32(_consts[177])))
	if am != 0 {
		goto x
	}
	c = c + 1
	goto b
y:
	ad = g + 1
	ae = e
	af = n
	ag = o
	r = f
	goto t
v:
	az = 255
	if uint32(e) < uint32(az) {
		goto z
	}
	aA = az
A:
	aC = H
	h = e
	aD = n
	L = o
	aE = aA
	p = r
	goto e
g:
	c = ax
	o = ay + o
	goto b
h:
	m.StepsLeft = a - 1
	a0 = Fn5521(m, l0, l1, H, l3, l4, f, d)
	b = m.M
	a = m.StepsLeft
	ax = g + 1
	ay = a0
	goto g
f:
	t = 10188704 + I<<2
	u = 0
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(t)))
	if v == -1 {
		goto C
	}
	if v == c {
		av = 1
		aw = u
		goto D
	}
	w = t + 4
	au = 0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = *(*int32)(unsafe.Add(b, uint32(w)))
	K = au + 1
	if aX == v+K {
		w = w + 4
		au = K
		goto E
	}
	aY = *(*int32)(unsafe.Add(b, uint32(w+-4)))
	m.StepsLeft = a - 1
	aZ = Fn5521(m, l0, l1, H, l3, l4, v, aY)
	b = m.M
	a = m.StepsLeft
	av = K
	aw = aZ + u
D:
	t = t + av<<2
	u = aw
	goto B
x:
	f = am + c
	g = c
	J = c<<1 + 10226130
	d = f
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = g + 1
	if uint32(e) < uint32(s) {
		goto i
	}
	an = base.I32_div_s(s, int32(128))
	aR = int32(*(*uint16)(unsafe.Add(b, uint32(an<<1)+uint32(_consts[174]))))
	ao = 8
	aS = int32(*(*uint16)(unsafe.Add(b, uint32(J+(aR<<(uint(ao)%32)-an<<(uint(ao)%32))))))
	ap = aS * 12
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(ap)+uint32(_consts[175]))))
	if aT != 0 {
		goto i
	}
	aq = d + 1
	aU = *(*int32)(unsafe.Add(b, uint32(ap)+uint32(_consts[177])))
	if aq == aU+s {
		g = s
		J = J + 2
		d = aq
		goto F
	}
i:
	aV = *(*int32)(unsafe.Add(b, uint32(l4)+148))
	if uint32(f) < uint32(aV) {
		goto G
	}
	aW = *(*int32)(unsafe.Add(b, uint32(l4)+152))
	if uint32(d) <= uint32(aW) {
		c = g + 1
		goto b
	}
G:
	if uint32(r) <= uint32(f) {
		goto H
	}
	if uint32(r+-1) <= uint32(d) {
		goto y
	}
H:
	if uint32(d) <= uint32(e) {
		goto h
	}
	if uint32(e+1) < uint32(f) {
		goto h
	}
	ar = 255
	if uint32(d) < uint32(ar) {
		goto I
	}
	as = ar
J:
	if uint32(n) < uint32(d) {
		goto K
	}
	at = n
L:
	ah = g + 1
	e = d
	n = at
	ai = o
	goto u
I:
	as = d
	goto J
K:
	at = as
	goto L
C:
	ax = c + 1
	ay = u
	goto g
z:
	aA = e
	goto A
o:
	N = h
	goto p
a:
	m.StepsLeft = a
	return X
s:
	aH = 256
	if uint32(aH) < uint32(p) {
		goto M
	}
	i = aH
N:
	if uint32(N) < uint32(i) {
		X = x
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aF == 0 {
		W = j
		goto c
	}
	if uint32(h) <= uint32(i) {
		goto O
	}
	a5 = 2
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(a5)
	P = j + 1
	Q = 0
	aI = *(*int32)(unsafe.Add(b, _consts[178]))
	if Q < aI {
		goto P
	}
	R = Q
Q:
	y = Q
	S = 10181840
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if R == y {
		z = R
		goto S
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(S)))
	if a6 < i {
		goto T
	}
	z = y
S:
	A = i
	B = z
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B < 1 {
		goto V
	}
	a7 = A&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(P+B))) = uint8(a7)
	A = int32(uint32(A) >> 6)
	B = B + -1
	goto U
M:
	i = p
	goto N
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = W
	X = x
	goto a
j:
	T = 0
	aK = *(*int32)(unsafe.Add(b, _consts[178]))
	if T < aK {
		goto W
	}
	U = T
X:
	D = T
	V = 10181840
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if U == D {
		E = U
		goto Z
	}
	ba = *(*int32)(unsafe.Add(b, uint32(V)))
	if ba < h {
		goto aa
	}
	E = D
Z:
	F = h
	G = E
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G < 1 {
		goto ac
	}
	bb = F&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(C+G))) = uint8(bb)
	F = int32(uint32(F) >> 6)
	G = G + -1
	goto ab
O:
	if i != h {
		W = j
		goto c
	}
	aJ = 1
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(aJ)
	C = j + aJ
	goto j
ad:
	C = P + (z + 1)
	goto j
P:
	R = aI
	goto Q
T:
	y = y + 1
	S = S + 4
	goto R
V:
	a8 = *(*int32)(unsafe.Add(b, uint32(z<<2)+uint32(_consts[179])))
	a9 = a8 | A
	*(*uint8)(unsafe.Add(b, uint32(P))) = uint8(a9)
	goto ad
ae:
	W = C + (E + 1)
	goto c
W:
	U = aK
	goto X
aa:
	D = D + 1
	V = V + 4
	goto Y
ac:
	bc = *(*int32)(unsafe.Add(b, uint32(E<<2)+uint32(_consts[179])))
	bd = bc | F
	*(*uint8)(unsafe.Add(b, uint32(C))) = uint8(bd)
	goto ae
}
func Fn5680(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var aP, c, aD, aE, aF, aG, aH, aI, aJ, aK, h, aQ, n, H, g, I int32
	var J, K, o, L, p, N, O, P, q, Q, i, R, r, S, j, T int32
	var U, V, s, W, X, Y, d, Z, t, aa, u, ab, v, ac, w, ad int32
	var x, ae, y, af, ag, ah, z, ai, aj, ak, e, al, k, am, A, an int32
	var B, ao, C, ap, D, aq, ar, as, E, at, l, au, av, aw, F, ax int32
	var G, ay, f, az, aR, aA, aS, aL, aT, aU, aV, aW, aX, aY, aZ, aB int32
	var a0, aM, a1, a2, a3, a4, a5, a6, a7, aC, a8, aN, a9, ba, bb, bc int32
	var bd, be, bf, aO, bg, bh, bi, bj, bk int32
	aP = m.G0
	c = aP - 64
	m.G0 = c
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h == 64 {
			break
		}
		aQ = *(*int32)(unsafe.Add(a, uint32(l1+h)))
		*(*int32)(unsafe.Add(a, uint32(c+h))) = aQ
		h = h + 4
		continue
		break
	}
	H = aH
	I = -16
	K = aK
	L = aJ
	N = aI
	P = aG
	Q = aF
	R = aE
	S = aD
	n = H
	g = I
	J = K
	o = L
	p = N
	O = P
	q = Q
	i = R
	r = S
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[180]))))
			aO = 2
			bg = *(*int32)(unsafe.Add(a, uint32(c+bf<<(uint(aO)%32))))
			bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[181]))))
			bi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[182]))))
			bj = *(*int32)(unsafe.Add(a, uint32(c+bi<<(uint(aO)%32))))
			bk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[183]))))
			H = p
			I = g + 1
			K = n
			L = base.I32_rotl(p^o^n+J+bg, bh)
			N = o
			P = r
			Q = base.I32_rotl(O+((q^i)&r^i)+bj+1352829926, bk)
			R = q
			S = i
			n = H
			g = I
			J = K
			o = L
			p = N
			O = P
			q = Q
			i = R
			r = S
			continue
		}
		break
		break
	}
	T = n
	V = J
	W = o
	Y = O
	Z = 16
	aa = q
	ab = r
	ac = i
	ad = p
	j = T
	U = V
	s = W
	X = Y
	d = Z
	t = aa
	u = ab
	v = ac
	w = ad
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 32 {
			a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[184]))))
			aC = 2
			a8 = *(*int32)(unsafe.Add(a, uint32(c+a7<<(uint(aC)%32))))
			aN = int32(uint32(d)>>(uint(aC)%32)) & 1073741820
			a9 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[185])))
			ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[186]))))
			bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[187]))))
			bc = *(*int32)(unsafe.Add(a, uint32(c+bb<<(uint(aC)%32))))
			bd = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[188])))
			be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[189]))))
			T = w
			V = u
			W = base.I32_rotl((w^j)&s^j+X+bc+bd, be)
			Y = j
			Z = d + 1
			aa = base.I32_rotl(t|(v^-1)^u+U+a8+a9, ba)
			ab = v
			ac = t
			ad = s
			j = T
			U = V
			s = W
			X = Y
			d = Z
			t = aa
			u = ab
			v = ac
			w = ad
			continue
		}
		break
		break
	}
	ae = j
	af = v
	ah = U
	ai = w
	ak = X
	al = 32
	am = u
	an = t
	ao = s
	x = ae
	y = af
	ag = ah
	z = ai
	aj = ak
	e = al
	k = am
	A = an
	B = ao
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 48 {
			aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[184]))))
			aB = 2
			a0 = *(*int32)(unsafe.Add(a, uint32(c+aZ<<(uint(aB)%32))))
			aM = int32(uint32(e)>>(uint(aB)%32)) & 1073741820
			a1 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[185])))
			a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[186]))))
			a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[187]))))
			a4 = *(*int32)(unsafe.Add(a, uint32(c+a3<<(uint(aB)%32))))
			a5 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[188])))
			a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[189]))))
			ae = z
			af = B
			ah = k
			ai = A
			ak = x
			al = e + 1
			am = y
			an = base.I32_rotl(A|(z^-1)^x+aj+a4+a5, a6)
			ao = base.I32_rotl((y^k)&B^k+ag+a0+a1, a2)
			x = ae
			y = af
			ag = ah
			z = ai
			aj = ak
			e = al
			k = am
			A = an
			B = ao
			continue
		}
		break
		break
	}
	ap = x
	aq = B
	as = ag
	at = A
	au = y
	aw = aj
	ax = z
	ay = k
	az = 48
	C = ap
	D = aq
	ar = as
	E = at
	l = au
	av = aw
	F = ax
	G = ay
	f = az
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f == 64 {
			break
		}
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[184]))))
		aA = 2
		aS = *(*int32)(unsafe.Add(a, uint32(c+aR<<(uint(aA)%32))))
		aL = int32(uint32(f)>>(uint(aA)%32)) & 1073741820
		aT = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[185])))
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[186]))))
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[187]))))
		aW = *(*int32)(unsafe.Add(a, uint32(c+aV<<(uint(aA)%32))))
		aX = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[188])))
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[189]))))
		ap = l
		aq = base.I32_rotl(F^D^G+ar+aS+aT, aU)
		as = G
		at = base.I32_rotl((E^l)&C^l+av+aW+aX, aY)
		au = E
		aw = C
		ax = D
		ay = F
		az = f + 1
		C = ap
		D = aq
		ar = as
		E = at
		l = au
		av = aw
		F = ax
		G = ay
		f = az
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C + aD
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F + aE
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D + aF
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ar + aG
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G + aH
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l + aI
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E + aJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = av + aK
	base.MemoryFill(m, c, int32(0), int32(64))
	m.G0 = c + 64
	m.StepsLeft = b
	return
}
func Fn5778(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bq, E, f, F, G, br, bs, bt, bu, bv, g, H, I, bw, J, j int32
	var K, L, bx, N, k, O, P, by, Q, l, R, S, bz, T, n, U int32
	var V, bA, W, o, z, X, Y, bB, p, Z, aa, bC, ab, q, bD, ac int32
	var r, ad, A, ae, bE, s, B, t, u, bF, af, v, ag, ah, ai, bG int32
	var aj, w int32
	var bH, bI, bJ, h, ak, bK, bL, bM, c, d, al, am, x, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, bN, az, aA, bO, bP, aB, bQ int64
	var bR, C, aC, aD, aE, aF, aG, aH, bS, bT, aI, aJ, aK, i, y, aL int64
	var bU, bV, aM, bW, bX, aN, bY, aO, bZ, b0, aP, b1, b2, aQ, b3, aR int64
	var b4, b5, aS, b6, b7, aT, b8, aU, aV, b9, ca, aW, cb, cc, aX, cd int64
	var aY, ce, cf, aZ, cg, ch, a0, ci, a1, a2, cj, ck, a3, cl, cm, a4 int64
	var cn, a5, co, cp, a6, cq, cr, a7, cs, a8, a9, ct, cu, ba, cv, cw int64
	var bb, cx, bc, cy, cz, bd, cA, cB, be, cC, bf, bg, bh, D, bi, cD int64
	var cE, bj, cF, cG, bk, cH, bl, cI, cJ, bm, cK, cL, bn, cM, bo, bp int64
	var e int64
	bq = m.G0
	E = 16
	f = bq - E
	m.G0 = f
	if uint32(E) < uint32(l1) {
		i = base.I64_extend_i32_u(l1) * -7046029288634856825
		if uint32(l1) < 129 {
			if uint32(l1) < 33 {
				a8 = i
			} else {
				if uint32(l1) < 65 {
					a1 = i
				} else {
					if uint32(l1) < 97 {
						aU = i
					} else {
						K = l0 + 48
						L = l3 + 96
						aO = 0
						bx = m.G0
						N = 16
						k = bx - N
						m.G0 = k
						bZ = *(*int64)(unsafe.Add(a, uint32(L)+8))
						b0 = *(*int64)(unsafe.Add(a, uint32(K)+8))
						aP = bZ - l2 ^ b0
						b1 = *(*int64)(unsafe.Add(a, uint32(L)))
						b2 = *(*int64)(unsafe.Add(a, uint32(K)))
						aQ = b1 + l2 ^ b2
						m.StepsLeft = b - 1
						Fn7264(m, k, aP, aO, aQ, aO)
						a = m.M
						b = m.StepsLeft
						b3 = *(*int64)(unsafe.Add(a, uint32(k)+8))
						m.G0 = k + N
						O = l0 + l1 + -64
						P = l3 + 112
						aR = 0
						by = m.G0
						Q = 16
						l = by - Q
						m.G0 = l
						b4 = *(*int64)(unsafe.Add(a, uint32(P)+8))
						b5 = *(*int64)(unsafe.Add(a, uint32(O)+8))
						aS = b4 - l2 ^ b5
						b6 = *(*int64)(unsafe.Add(a, uint32(P)))
						b7 = *(*int64)(unsafe.Add(a, uint32(O)))
						aT = b6 + l2 ^ b7
						m.StepsLeft = b - 1
						Fn7264(m, l, aS, aR, aT, aR)
						a = m.M
						b = m.StepsLeft
						b8 = *(*int64)(unsafe.Add(a, uint32(l)+8))
						m.G0 = l + Q
						aU = b3 ^ aP*aQ + i + (b8 ^ aS*aT)
					}
					R = l0 + 32
					S = l3 + 64
					aV = 0
					bz = m.G0
					T = 16
					n = bz - T
					m.G0 = n
					b9 = *(*int64)(unsafe.Add(a, uint32(S)+8))
					ca = *(*int64)(unsafe.Add(a, uint32(R)+8))
					aW = b9 - l2 ^ ca
					cb = *(*int64)(unsafe.Add(a, uint32(S)))
					cc = *(*int64)(unsafe.Add(a, uint32(R)))
					aX = cb + l2 ^ cc
					m.StepsLeft = b - 1
					Fn7264(m, n, aW, aV, aX, aV)
					a = m.M
					b = m.StepsLeft
					cd = *(*int64)(unsafe.Add(a, uint32(n)+8))
					m.G0 = n + T
					U = l0 + l1 + -48
					V = l3 + 80
					aY = 0
					bA = m.G0
					W = 16
					o = bA - W
					m.G0 = o
					ce = *(*int64)(unsafe.Add(a, uint32(V)+8))
					cf = *(*int64)(unsafe.Add(a, uint32(U)+8))
					aZ = ce - l2 ^ cf
					cg = *(*int64)(unsafe.Add(a, uint32(V)))
					ch = *(*int64)(unsafe.Add(a, uint32(U)))
					a0 = cg + l2 ^ ch
					m.StepsLeft = b - 1
					Fn7264(m, o, aZ, aY, a0, aY)
					a = m.M
					b = m.StepsLeft
					ci = *(*int64)(unsafe.Add(a, uint32(o)+8))
					m.G0 = o + W
					a1 = cd ^ aW*aX + aU + (ci ^ aZ*a0)
				}
				z = 16
				X = l0 + z
				Y = l3 + 32
				a2 = 0
				bB = m.G0
				p = bB - z
				m.G0 = p
				cj = *(*int64)(unsafe.Add(a, uint32(Y)+8))
				ck = *(*int64)(unsafe.Add(a, uint32(X)+8))
				a3 = cj - l2 ^ ck
				cl = *(*int64)(unsafe.Add(a, uint32(Y)))
				cm = *(*int64)(unsafe.Add(a, uint32(X)))
				a4 = cl + l2 ^ cm
				m.StepsLeft = b - 1
				Fn7264(m, p, a3, a2, a4, a2)
				a = m.M
				b = m.StepsLeft
				cn = *(*int64)(unsafe.Add(a, uint32(p)+8))
				m.G0 = p + z
				Z = l0 + l1 + -32
				aa = l3 + 48
				a5 = 0
				bC = m.G0
				ab = 16
				q = bC - ab
				m.G0 = q
				co = *(*int64)(unsafe.Add(a, uint32(aa)+8))
				cp = *(*int64)(unsafe.Add(a, uint32(Z)+8))
				a6 = co - l2 ^ cp
				cq = *(*int64)(unsafe.Add(a, uint32(aa)))
				cr = *(*int64)(unsafe.Add(a, uint32(Z)))
				a7 = cq + l2 ^ cr
				m.StepsLeft = b - 1
				Fn7264(m, q, a6, a5, a7, a5)
				a = m.M
				b = m.StepsLeft
				cs = *(*int64)(unsafe.Add(a, uint32(q)+8))
				m.G0 = q + ab
				a8 = cn ^ a3*a4 + a1 + (cs ^ a6*a7)
			}
			a9 = 0
			bD = m.G0
			ac = 16
			r = bD - ac
			m.G0 = r
			ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
			cu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			ba = ct - l2 ^ cu
			cv = *(*int64)(unsafe.Add(a, uint32(l3)))
			cw = *(*int64)(unsafe.Add(a, uint32(l0)))
			bb = cv + l2 ^ cw
			m.StepsLeft = b - 1
			Fn7264(m, r, ba, a9, bb, a9)
			a = m.M
			b = m.StepsLeft
			cx = *(*int64)(unsafe.Add(a, uint32(r)+8))
			m.G0 = r + ac
			ad = l0 + l1 + -16
			A = 16
			ae = l3 + A
			bc = 0
			bE = m.G0
			s = bE - A
			m.G0 = s
			cy = *(*int64)(unsafe.Add(a, uint32(ae)+8))
			cz = *(*int64)(unsafe.Add(a, uint32(ad)+8))
			bd = cy - l2 ^ cz
			cA = *(*int64)(unsafe.Add(a, uint32(ae)))
			cB = *(*int64)(unsafe.Add(a, uint32(ad)))
			be = cA + l2 ^ cB
			m.StepsLeft = b - 1
			Fn7264(m, s, bd, bc, be, bc)
			a = m.M
			b = m.StepsLeft
			cC = *(*int64)(unsafe.Add(a, uint32(s)+8))
			m.G0 = s + A
			bf = cx ^ ba*bb + a8 + (cC ^ bd*be)
			bg = (int64(uint64(bf)>>37) ^ bf) * 1609587791953885689
			e = int64(uint64(bg)>>32) ^ bg
		} else {
			y = i
			g = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if g == 128 {
					break
				}
				H = l0 + g
				I = l3 + g
				aL = 0
				bw = m.G0
				J = 16
				j = bw - J
				m.G0 = j
				bU = *(*int64)(unsafe.Add(a, uint32(I)+8))
				bV = *(*int64)(unsafe.Add(a, uint32(H)+8))
				aM = bU - l2 ^ bV
				bW = *(*int64)(unsafe.Add(a, uint32(I)))
				bX = *(*int64)(unsafe.Add(a, uint32(H)))
				aN = bW + l2 ^ bX
				m.StepsLeft = b - 1
				Fn7264(m, j, aM, aL, aN, aL)
				a = m.M
				b = m.StepsLeft
				bY = *(*int64)(unsafe.Add(a, uint32(j)+8))
				m.G0 = j + J
				y = bY ^ aM*aN + y
				g = g + 16
				continue
				break
			}
			bh = (int64(uint64(y)>>37) ^ y) * 1609587791953885689
			D = int64(uint64(bh)>>32) ^ bh
			B = int32(uint32(l1)>>4) + -8
			t = l0 + 128
			u = l3 + 3
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if B == 0 {
					break
				}
				bi = 0
				bF = m.G0
				af = 16
				v = bF - af
				m.G0 = v
				cD = *(*int64)(unsafe.Add(a, uint32(u)+8))
				cE = *(*int64)(unsafe.Add(a, uint32(t)+8))
				bj = cD - l2 ^ cE
				cF = *(*int64)(unsafe.Add(a, uint32(u)))
				cG = *(*int64)(unsafe.Add(a, uint32(t)))
				bk = cF + l2 ^ cG
				m.StepsLeft = b - 1
				Fn7264(m, v, bj, bi, bk, bi)
				a = m.M
				b = m.StepsLeft
				cH = *(*int64)(unsafe.Add(a, uint32(v)+8))
				m.G0 = v + af
				ag = 16
				D = cH ^ bj*bk + D
				B = B + -1
				t = t + ag
				u = u + ag
				continue
				break
			}
			ah = l0 + l1 + -16
			ai = l3 + 119
			bl = 0
			bG = m.G0
			aj = 16
			w = bG - aj
			m.G0 = w
			cI = *(*int64)(unsafe.Add(a, uint32(ai)+8))
			cJ = *(*int64)(unsafe.Add(a, uint32(ah)+8))
			bm = cI - l2 ^ cJ
			cK = *(*int64)(unsafe.Add(a, uint32(ai)))
			cL = *(*int64)(unsafe.Add(a, uint32(ah)))
			bn = cK + l2 ^ cL
			m.StepsLeft = b - 1
			Fn7264(m, w, bm, bl, bn, bl)
			a = m.M
			b = m.StepsLeft
			cM = *(*int64)(unsafe.Add(a, uint32(w)+8))
			m.G0 = w + aj
			bo = cM ^ bm*bn + D
			bp = (int64(uint64(bo)>>37) ^ bo) * 1609587791953885689
			e = int64(uint64(bp)>>32) ^ bp
		}
	} else {
		if uint32(l1) < 9 {
			if uint32(l1) < 4 {
				if l1 == 0 {
					bS = *(*int64)(unsafe.Add(a, uint32(l3)+56))
					bT = *(*int64)(unsafe.Add(a, uint32(l3)+64))
					aI = bS ^ bT ^ l2
					aJ = (int64(uint64(aI)>>33) ^ aI) * -4417276706812531889
					aK = (int64(uint64(aJ)>>29) ^ aJ) * 1609587929392839161
					e = int64(uint64(aK)>>32) ^ aK
				} else {
					br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
					bs = *(*int32)(unsafe.Add(a, uint32(l3)))
					bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0+int32(uint32(l1)>>1)))))
					bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
					bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1+-1))))
					aF = l2 + base.I64_extend_i32_u(br^bs) ^ base.I64_extend_i32_u(bt<<24|bu<<16|bv|l1<<8)
					aG = (int64(uint64(aF)>>33) ^ aF) * -4417276706812531889
					aH = (int64(uint64(aG)>>29) ^ aG) * 1609587929392839161
					e = int64(uint64(aH)>>32) ^ aH
				}
			} else {
				bO = *(*int64)(unsafe.Add(a, uint32(l3)+16))
				bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
				F = base.I32_wrap_i64(l2)
				G = 16711935
				aB = 32
				bQ = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
				bR = int64(*(*uint32)(unsafe.Add(a, uint32(l0+l1+-4))))
				C = bO ^ bP - (base.I64_extend_i32_u(base.I32_rotr(F&G, int32(8))|base.I32_rotr(F, int32(24))&G)<<(uint(aB)%64) ^ l2) ^ (bQ<<(uint(aB)%64) | bR)
				aC = -6939452855193903323
				aD = (base.I64_rotl(C, int64(49)) ^ base.I64_rotl(C, int64(24)) ^ C) * aC
				aE = (int64(uint64(aD)>>35) + base.I64_extend_i32_u(l1) ^ aD) * aC
				e = int64(uint64(aE)>>28) ^ aE
			}
		} else {
			bH = *(*int64)(unsafe.Add(a, uint32(l0+l1+-8)))
			bI = *(*int64)(unsafe.Add(a, uint32(l3)+48))
			bJ = *(*int64)(unsafe.Add(a, uint32(l3)+40))
			h = bH ^ (bI ^ bJ - l2)
			ak = 0
			bK = *(*int64)(unsafe.Add(a, uint32(l0)))
			bL = *(*int64)(unsafe.Add(a, uint32(l3)+32))
			bM = *(*int64)(unsafe.Add(a, uint32(l3)+24))
			c = bK ^ (bL ^ bM + l2)
			d = 32
			al = int64(uint64(c) >> (uint(d) % 64))
			am = int64(uint64(h) >> (uint(d) % 64))
			x = 4294967295
			an = c & x
			ao = h & x
			ap = an * ao
			aq = int64(uint64(ap)>>(uint(d)%64)) + an*am
			ar = aq&x + al*ao
			*(*int64)(unsafe.Add(a, uint32(f)+8)) = ak*h + ak*c + al*am + int64(uint64(aq)>>(uint(d)%64)) + int64(uint64(ar)>>(uint(d)%64))
			*(*int64)(unsafe.Add(a, uint32(f))) = ar<<(uint(d)%64) | ap&x
			as = 56
			at = 65280
			au = 40
			av = 16711680
			aw = 24
			ax = 4278190080
			ay = 8
			bN = *(*int64)(unsafe.Add(a, uint32(f)+8))
			az = c<<(uint(as)%64) | c&at<<(uint(au)%64) | (c&av<<(uint(aw)%64) | c&ax<<(uint(ay)%64)) | (int64(uint64(c)>>(uint(ay)%64))&ax | int64(uint64(c)>>(uint(aw)%64))&av | (int64(uint64(c)>>(uint(au)%64))&at | int64(uint64(c)>>(uint(as)%64)))) + base.I64_extend_i32_u(l1) + h + (h*c ^ bN)
			aA = (int64(uint64(az)>>37) ^ az) * 1609587791953885689
			e = int64(uint64(aA)>>32) ^ aA
		}
	}
	m.G0 = f + 16
	m.StepsLeft = b
	return e
}
func Fn5848(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, T, c, U, V, W, X, d, Y, Z, aa, ab, ac, ad, n, ae int32
	var x, y, af, e, ag, ah, ai, aj, f, ak, k, z, A, al, B, am int32
	var an, i, ao, C, ap, aq, ar, o, p, q, as, at, D, au, av, E int32
	var F, j, aw, G, ax, g, ay, az, H, aA, I, J, h, K, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, r, L, aK, aL, aM, aN, aO, aP, aQ int32
	var s, t, u, aR, aS, N, aT, aU, aV, v, O, w, P, Q, R, aW int32
	var aX, aY, aZ, a0, a1, a2, S int32
	l = 0
	T = m.G0
	c = T - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 52
	m.StepsLeft = b - 1
	V = Fn3462(m, U, 8522356, c+16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	d = Fn5821(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if Z&1 != 0 {
		goto e
	}
d:
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8461777, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = c + 64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if ac != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3436(m, 2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if -1 < n {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if n != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
i:
	m.StepsLeft = b - 1
	e = Fn5831(m, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32, int32))(m, e, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	f = Fn5415(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if k != 0 {
		goto j
	}
	z = 8581403
k:
	A = 0
	if k == A {
		B = A
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	B = al
l:
	m.StepsLeft = b - 1
	Fn5836(m, f, d, e, z, B)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	i = Fn5415(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ap = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.StepsLeft = b - 1
	Fn5837(m, i, d, e, f, C+16, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+36))
	o = f
	p = f
	q = ar
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto n
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	at = as ^ 106
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(at)
	D = 1
	o = o + D
	p = p + D
	q = q + -1
	goto m
h:
	y = x * 255
	if n <= y {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8495939, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
j:
	z = k + 16
	goto k
n:
	au = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn5837(m, i, d, e, f, i, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if E == 0 {
		goto o
	}
	base.MemoryFill(m, f, int32(0), E)
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	j = Fn5415(m, F&-8+24)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	G = j + 16
	ax = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	g = Fn5415(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+44))
	H = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aA = base.I32_div_u_s(az+-1, H)
	I = 1
	J = aA + I
	h = I
	K = H
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J) < uint32(h) {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(h)
	m.StepsLeft = b - 1
	Fn5836(m, f, d, e, i, K)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32))(m, e, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32, int32, int32))(m, e, f, aE)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if uint32(h) < 2 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32, int32, int32))(m, e, g, aH)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
r:
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if r == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if L == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32, int32, int32))(m, e, r+16, L)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
c:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32, int32, int32))(m, e, c+43, 1)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32, int32))(m, g, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	s = f
	t = f
	u = aQ
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto t
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aS = aR ^ 106
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aS)
	N = 1
	s = s + N
	t = t + N
	u = u + -1
	goto s
q:
	P = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if P == 0 {
		goto u
	}
	base.MemoryFill(m, f, int32(0), P)
u:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if Q == 0 {
		goto v
	}
	base.MemoryFill(m, g, int32(0), Q)
v:
	R = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if R == 0 {
		goto w
	}
	base.MemoryFill(m, i, int32(0), R)
w:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(G+a0))) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a2&64 != 0 {
		goto x
	}
	S = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	goto b
t:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn5837(m, g, d, e, f, g, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = *(*int32)(unsafe.Add(a, uint32(d)+32))
	O = v * (h + -1)
	if J == h {
		goto z
	}
	w = v
A:
	if w == 0 {
		goto B
	}
	base.MemoryCopy(m, G+O, g, w)
B:
	h = h + 1
	K = v
	goto p
z:
	w = aV - O
	goto A
x:
	S = 6
	goto y
}
func Fn6134(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, k, B, C, D, ar, E, t, F, G, H, I, J, K, as, e int32
	var l, d, L, at, au, N, av, n, aw, ax, ay, f, az, O, P, Q int32
	var aA, u, R, aB, o, aC, aD, S, g, T, h, aE, U, V, v, w int32
	var W, X, aF, aG, Y, p, Z, q, aa, ab, aH, ac, ad, aI, ae, i int32
	var aJ, af, ag, ah, aK, x, ai, aL, r, aM, aN, aO, aP, aj, aQ, aR int32
	var aS, c, aT, ak, al, am, aU, y, an, aV, s, aW, aX, j, ao, aY int32
	var aZ, z, A, a0, ap, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb int64
	_, _ = aN, a5
	aq = m.G0
	k = aq - 16
	m.G0 = k
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(B) < 2 {
		goto k
	}
	C = 1
	D = 0
	m.StepsLeft = b - 1
	Fn3420(m, D, C)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	E = 0
	H = C
	I = E
	J = E
	K = D
l:
	m.StepsLeft = b - 1
	Fn3421(m, H, I, 0, K, J)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
a:
	m.G0 = k + 16
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l+-16)))
	if d != 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	if L == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(L)+16))
	au = *(*int32)(unsafe.Add(a, _consts[190]))
	if at == au {
		goto a
	}
n:
	N = 0
	m.StepsLeft = b - 1
	Fn5351(m, N, 8408976, N)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto a
k:
	t = 0
	if B == t {
		e = t
		goto d
	}
	F = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G != 8 {
		goto o
	}
	e = F
	goto d
b:
	m.StepsLeft = b
	return
o:
	if G == 1 {
		e = t
		goto d
	}
	H = 9
	I = 1
	J = F
	K = 19
	goto l
m:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		goto g
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aw&16 == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l+-12)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	f = Fn3565(m, ax, ay, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if O&65280 == 0 {
		o = f
		goto h
	}
	if O&255 != 10 {
		u = f
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = P + 8
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(P)+17)))
	if aA == 0 {
		o = Q
		goto h
	}
	u = Q
p:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aB + 1
	o = u
h:
	a7 = *(*int64)(unsafe.Add(a, uint32(o)))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l1))) = a7
	goto a
g:
	if e != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8424176, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	goto a
q:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if n != 0 {
		goto r
	}
	T = l + -32
s:
	h = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if g == h {
		ac = S
		ad = g
		goto t
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aE&1 == 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if U != 0 {
		goto v
	}
	aa = 0
w:
	if aa == 0 {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ac = ab
	ad = aH
t:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aI != ad {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae < 16 {
		goto e
	}
	i = ac + ae
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aJ == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if af&65280 == 0 {
		r = i
		goto i
	}
	if af&255 != 10 {
		x = i
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = ag + 8
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aK == 0 {
		r = ah
		goto i
	}
	x = ah
y:
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + 1
	r = x
i:
	a8 = *(*int64)(unsafe.Add(a, uint32(r)))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(l1))) = a8
	goto a
x:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[190]))
	m.StepsLeft = b - 1
	a5 = Fn3385(m, a4, 8456638, a3)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	goto a
r:
	T = n
	goto s
c:
	aa = q
	goto w
u:
	Y = g
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = base.B2i32(p == h)
	if p == h {
		q = Z
		goto c
	}
	if p != 0 {
		Y = p
		goto z
	}
	q = Z
	goto c
v:
	V = U + 1
	v = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = V + -1
	W = 0
	X = base.B2i32(w != W)
	if w == W {
		q = X
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+284))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+v)))
	if aG != h {
		V = w
		v = v + 4
		goto A
	}
	q = X
	goto c
e:
	aN = 324
	aO = *(*int32)(unsafe.Add(a, _consts[95]))
	aP = *(*int32)(unsafe.Add(a, uint32(l+-12)))
	*(*int32)(unsafe.Add(a, _consts[95])) = aP
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	m.StepsLeft = b - 1
	c = m.T0[aS].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aj, aQ, 0, d+8, k)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = aO
	if c == k {
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak&65280 == 0 {
		s = c
		goto j
	}
	if ak&255 != 10 {
		y = c
		goto C
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = al + 8
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(al)+17)))
	if aU == 0 {
		s = am
		goto j
	}
	y = am
C:
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aV + 1
	s = y
j:
	a9 = *(*int64)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(l1))) = a9
	goto a
B:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aX != 10 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if ao != 1 {
		goto D
	}
	ba = *(*int64)(unsafe.Add(a, uint32(j)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(c))) = ba
	m.StepsLeft = b - 1
	Fn5410(m, j)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
f:
	bb = *(*int64)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(l1))) = bb
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + -1
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if ap&65280 == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = a1 + 1
	goto f
}
func Fn6801(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aE, c, X, o, aF, Y, aG, w, Z, aa, aH, aI, ab, ac, ad int32
	var aJ, aK, ae, af, ag, aL, aM, aN, ah, ai, aj, aO, aP, p, q, r int32
	var s, aQ, aR, aS, ak, aT, aU, al, aV, aW, aX, aY, aZ, am, x, a0 int32
	var a1, a2, y, a3, a4, a5, t, a6, a7, an, ao, a8, u, a9, z, ap int32
	var A, B, f, d, j, aq, g, ba, bb, bc, bd, be, bf, bg, bh, i int32
	var bi, ar, C, bj, as, D, bk, at, E, bl, au, F, bm, av, G, bn int32
	var aw, ax, bo, H, ay, bp, az, aA, v, bq, I, br, bs, J, bt, aB int32
	var e, K, L, bu, bv, k, N, bw, O, h, P, bx, by, bz, bA, bB int32
	var bC, bD, bE, Q, R, bF, bG, bH, bI, bJ, bK, aC, bL, aD, bM, S int32
	var bN, bO, bP, bQ, bR, l, bS, bT, T, U, V, W int32
	var bU, bV, bW, bX, bY, bZ int64
	_, _ = a0, bP
	n = 0
	aE = m.G0
	c = aE - 112
	m.G0 = c
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+110)) = uint8(n)
	base.MemoryFill(m, c+56, n, int32(48))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	if uint32(o) < 4 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3420(m, 0, 3)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Y = 0
	p = X
	q = n
	r = Y
	s = Y
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn3421(m, p, r, aQ, q, s)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
e:
	m.G0 = c + 112
	m.StepsLeft = b
	return
c:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+111)))
	if aS != 0 {
		goto x
	}
	ak = 0
	m.StepsLeft = b - 1
	Fn6840(m, ak, 8, 8395940, ak)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
x:
	aU = *(*int32)(unsafe.Add(a, _consts[191]))
	if aU != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	al = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[191])) = al
	m.StepsLeft = b - 1
	Fn5199(m, al, 1, 3709, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[191]))
	m.StepsLeft = b - 1
	Fn5206(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aZ == 0 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if am != 0 {
		y = am
		goto A
	}
	x = 0
	m.StepsLeft = b - 1
	a0 = Fn3537(m, c+64, x, 2, x, c+36, x)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	y = a2
A:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a3 != 1 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if a4 != 3710 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8452813, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto e
w:
	if o == 0 {
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aG != 1 {
		goto B
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
C:
	m.StepsLeft = b - 1
	Fn3458(m, c+36)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if o == 1 {
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aK + -2 {
	case 0:
		goto D
	case 1:
		ae = 1
		goto i
	default:
	}
	af = 2
	ag = l0 + 64
	m.StepsLeft = b - 1
	aL = Fn3443(m, ag, c+111, af)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto j
	}
	p = 9
	q = af
	r = 2
	s = ag
	goto d
a:
	m.StepsLeft = b
	return
B:
	Z = l0 + 48
	aa = 0
	m.StepsLeft = b - 1
	aH = Fn3457(m, Z, aa, c+56, c+36, aa, c+8)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab != 0 {
		goto E
	}
	ac = 9
F:
	if ab != 0 {
		goto G
	}
	ad = 13
H:
	p = ac
	q = ad
	r = 1
	s = Z
	goto d
E:
	ac = 12
	goto F
G:
	ad = 0
	goto H
j:
	if o != 3 {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aN + -2 {
	case 0:
		goto I
	case 1:
		ah = 1
		goto k
	default:
	}
	ai = 3
	aj = l0 + 80
	m.StepsLeft = b - 1
	aO = Fn3443(m, aj, c+110, ai)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto c
	}
	p = 9
	q = 2
	r = ai
	s = aj
	goto d
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(ae)
	goto j
D:
	ae = 0
	goto i
k:
	*(*uint8)(unsafe.Add(a, uint32(c)+110)) = uint8(ah)
	goto c
I:
	ah = 0
	goto k
f:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[191]))
	if L == K {
		S = K
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(L)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(L)+16))
	k = bv
	N = bu * 24
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		S = K
		goto l
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if bw == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(P)+6)))
	if bx&4 == 0 {
		goto m
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(O)+6)))
	if by&4 == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bz != bA {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bB != bC {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bD != bE {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	R = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if Q != R {
		goto K
	}
n:
	S = k
l:
	if S == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn6805(m, e)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto e
z:
	m.StepsLeft = b - 1
	u = Fn5389(m)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	z = 0
	ap = *(*int32)(unsafe.Add(a, _consts[141]))
	A = 8509267
	B = 12
	f = 5381
	d = z
	j = z
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = B + j
	if uint32(aq) < 8 {
		goto N
	}
	g = 33
	ba = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[192]))))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[193]))))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[194]))))
	bd = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[195]))))
	be = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[196]))))
	bf = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[197]))))
	bg = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[198]))))
	bh = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[199]))))
	f = (((((((f*g+ba)*g+bb)*g+bc)*g+bd)*g+be)*g+bf)*g+bg)*g + bh
	d = d + 8
	j = j + -8
	goto M
h:
	m.StepsLeft = b - 1
	t = Fn6803(m, c+56, c+36)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	an = 11253396
	if a7 != an {
		e = t
		goto f
	}
	m.StepsLeft = b - 1
	ao = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.MemoryCopy(m, ao, an, int32(152))
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	*(*int32)(unsafe.Add(a, _consts[105])) = 0
	e = t
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 0
	e = u
	goto f
O:
	if J == 0 {
		aB = z
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	aB = bt
	goto o
N:
	i = A - j
	switch aq {
	default:
		H = f
	case 1:
		goto P
	case 2:
		av = f
		G = i
		goto p
	case 3:
		goto Q
	case 4:
		at = f
		E = i
		goto q
	case 5:
		goto R
	case 6:
		ar = f
		C = i
		goto r
	case 7:
		goto S
	}
T:
	ay = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	az = ay + (bp|H)<<2
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA != -1 {
		goto V
	}
	J = 0
W:
	goto O
s:
	bo = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	H = aw*33 + bo
	goto T
p:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	aw = av*33 + bn
	ax = G + 1
	goto s
t:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	av = au*33 + bm
	G = F + 1
	goto p
q:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	au = at*33 + bl
	F = E + 1
	goto t
u:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	at = as*33 + bk
	E = D + 1
	goto q
r:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	as = ar*33 + bj
	D = C + 1
	goto u
S:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[192]))))
	ar = f*33 + bi
	C = A - j + 1
	goto r
P:
	aw = f
	ax = i
	goto s
Q:
	au = f
	F = i
	goto t
R:
	as = f
	D = i
	goto u
V:
	v = ay + aA
	bq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bq != H|-2147483648 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if I == 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if br != B {
		goto g
	}
	m.StepsLeft = b - 1
	bs = Fn7207(m, I+16, A, B)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		J = v
		goto W
	}
g:
	az = v + 12
	goto U
L:
	bO = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	m.StepsLeft = b - 1
	bP = Fn5240(m, bO, c+8)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+110)))
	if bR != 1 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, _consts[191]))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(bS) < 2 {
		goto v
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	T = bT*24 + -24
	U = *(*int32)(unsafe.Add(a, uint32(l)+16))
	V = T + U
	bU = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bW
	if T == 0 {
		goto X
	}
	base.MemoryCopy(m, U+24, U, T)
X:
	W = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(W))) = bZ
	m.StepsLeft = b - 1
	Fn5208(m, l)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto e
b:
	k = k + 24
	N = N + -24
	goto J
K:
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aC != bL {
		goto b
	}
	aD = 16
	m.StepsLeft = b - 1
	bM = Fn7207(m, Q+aD, R+aD, aC)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		goto n
	}
	goto b
m:
	if P != O {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bF != bG {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bH != bI {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bJ == bK {
		goto n
	}
	goto b
	goto b
}
func Fn6820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, K, L, s, N, O, P, Q, d, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, l, aq, f, ar, t, as, at, n, au, av, aw, o, u int32
	var ax, ay, az, v, aA, w, aB, aC, aD, aE, x, aF, e, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, y, p, a5, q, a6, h, g, i, a7, a8 int32
	var a9, ba, bb, bc, bd, z, be, A, bf, bg, B, C, r, D, bh, bi int32
	var E, bj, F, bk, bl, bm, bn, bo, G, j, H, bp, bq, I, k int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	_, _, _ = N, V, aK
	J = m.G0
	c = J - 224
	m.G0 = c
	if l2&1 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if K&64 != 0 {
		s = 6
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
	s = 262
i:
	N = 45
	O = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	P = 1
	*(*uint8)(unsafe.Add(a, _consts[108])) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	Q = 72
	d = c + Q
	R = 8
	S = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	T = *(*int32)(unsafe.Add(a, _consts[201]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	U = *(*int32)(unsafe.Add(a, _consts[202]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	V = 20
	W = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	X = *(*int32)(unsafe.Add(a, _consts[204]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[205]))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y
	br = *(*int64)(unsafe.Add(a, _consts[206]))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[207]))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = bs
	m.StepsLeft = b - 1
	Fn91(m, 11164580, 4)
	a = m.M
	b = m.StepsLeft
	bt = *(*int64)(unsafe.Add(a, _consts[208]))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[209]))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bu
	m.StepsLeft = b - 1
	Fn91(m, 11164616, R)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = Z
	bv = *(*int64)(unsafe.Add(a, _consts[211]))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[212]))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = bw
	m.StepsLeft = b - 1
	Fn312(m, 11164596)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ac
	bx = *(*int64)(unsafe.Add(a, _consts[215]))
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = base.I64_rotl(bx, int64(32))
	ad = *(*int32)(unsafe.Add(a, _consts[216]))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = ae
	af = *(*int32)(unsafe.Add(a, _consts[218]))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[219]))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[222]))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = aj
	ak = *(*int32)(unsafe.Add(a, _consts[223]))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[224]))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = al
	am = *(*int32)(unsafe.Add(a, _consts[225]))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = am
	*(*int32)(unsafe.Add(a, _consts[215])) = ab
	an = *(*int32)(unsafe.Add(a, _consts[226]))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = an
	ao = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	Fn494(m, c+8, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[225])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l
	m.StepsLeft = b - 1
	f = Fn5405(m, 32768)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[226])) = f
	*(*int32)(unsafe.Add(a, _consts[223])) = 3730
	*(*int32)(unsafe.Add(a, _consts[213])) = 8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 16
	*(*int32)(unsafe.Add(a, _consts[224])) = c + 56
	m.StepsLeft = b - 1
	t = Fn470(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if t != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
k:
	n = base.B2i32(t == 0)
	au = *(*int32)(unsafe.Add(a, _consts[225]))
	m.StepsLeft = b - 1
	Fn447(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[226]))
	o = aw
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if u != 0 {
		o = u
		goto l
	}
	m.StepsLeft = b - 1
	Fn483(m, c+72)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[108])) = uint8(O)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if az == 0 {
		k = n
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		k = n
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5416(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	k = n
b:
	m.G0 = c + 224
	m.StepsLeft = b
	return k
h:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aD&64 != 0 {
		x = 6
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aE + 1
	x = 262
m:
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = x
	aF = 72
	e = c + aF
	aG = 8
	aH = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	aI = *(*int32)(unsafe.Add(a, _consts[201]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aI
	aJ = *(*int32)(unsafe.Add(a, _consts[202]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aJ
	aK = 20
	aL = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aL
	aM = *(*int32)(unsafe.Add(a, _consts[204]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aM
	aN = *(*int32)(unsafe.Add(a, _consts[205]))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aN
	by = *(*int64)(unsafe.Add(a, _consts[206]))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[207]))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = bz
	m.StepsLeft = b - 1
	Fn91(m, 11164580, 4)
	a = m.M
	b = m.StepsLeft
	bA = *(*int64)(unsafe.Add(a, _consts[208]))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[209]))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = bB
	m.StepsLeft = b - 1
	Fn91(m, 11164616, aG)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aO
	bC = *(*int64)(unsafe.Add(a, _consts[211]))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[212]))
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = bD
	m.StepsLeft = b - 1
	Fn312(m, 11164596)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aP
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = aR
	bE = *(*int64)(unsafe.Add(a, _consts[215]))
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = base.I64_rotl(bE, int64(32))
	aS = *(*int32)(unsafe.Add(a, _consts[216]))
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = aS
	aT = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = aT
	aU = *(*int32)(unsafe.Add(a, _consts[218]))
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aU
	aV = *(*int32)(unsafe.Add(a, _consts[219]))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = aW
	aX = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = aX
	aY = *(*int32)(unsafe.Add(a, _consts[222]))
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = aY
	aZ = *(*int32)(unsafe.Add(a, _consts[223]))
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = aZ
	a0 = *(*int32)(unsafe.Add(a, _consts[224]))
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[225]))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = a1
	*(*int32)(unsafe.Add(a, _consts[215])) = aQ
	a2 = *(*int32)(unsafe.Add(a, _consts[226]))
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	Fn494(m, c+208, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	y = 8
	*(*int32)(unsafe.Add(a, _consts[213])) = y
	p = 0
	m.StepsLeft = b - 1
	Fn5199(m, c+y, p, p, p)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	h = 1
	g = -1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	i = Fn501(m, c+56, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[202]))
	a9 = 8
	ba = *(*int32)(unsafe.Add(a, _consts[200]))
	m.StepsLeft = b - 1
	Fn6822(m, q, i, a8, ba, h, l3, c+a9)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if bc == 0 {
		goto n
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if bd == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	A = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn5094(m, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
n:
	if g == -1 {
		goto o
	}
	B = i + -392
	if 5 < uint32(B) {
		goto p
	}
	if int32(1)<<(uint(B)%32)&39 != 0 {
		j = g
		goto c
	}
p:
	C = g + -1
	if C != 0 {
		j = C
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[203]))
	D = *(*int32)(unsafe.Add(a, _consts[205]))
	if uint32(D) <= uint32(r) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6822(m, q, 267, r, D-r, h, l3, c+8)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
e:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+217)))
	if bi == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+208))
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	F = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	Fn5416(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn483(m, c+72)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5251(m, c+8)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3383(m)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo == 0 {
		k = 1
		goto b
	}
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn5095(m, c+208)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto k
c:
	H = *(*int32)(unsafe.Add(a, _consts[227]))
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[228])))
	if bp != 1 {
		h = H
		g = j
		goto d
	}
	bq = 0
	*(*uint8)(unsafe.Add(a, _consts[228])) = uint8(bq)
	I = H + 1
	*(*int32)(unsafe.Add(a, _consts[227])) = I
	h = I
	g = j
	goto d
o:
	if i == 335 {
		goto q
	}
	G = -1
r:
	j = G
	goto c
q:
	G = 3
	goto r
}
func Fn7199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aq, d, k, t, U, ar, h, as, at, V, au, W, av, aw, ax, ay int32
	var u, X, E, Y, F, G, l, v, Z, aa, ab, e, i, w, f, n int32
	var j, ac, az, g, aA, aB, aC, ad, aD, aE, aF, aG, x, ae, af, ag int32
	var H, o, I, y, J, ah, K, ai, L, N, O, p, q, r, P, Q int32
	var z, aj, A, ak, al, c, aH, aI, s, am, R, an, S, T, B, ao int32
	var aJ, ap, C, D, aK int32
	_ = aH
	aq = m.G0
	d = aq - 496
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d))) = l0
	k = *(*int32)(unsafe.Add(b, uint32(l4)+4))
	t = *(*int32)(unsafe.Add(b, uint32(l4)))
	if t != 1 {
		goto l
	}
	if k == 0 {
		goto e
	}
l:
	U = l7 + l5<<2
	ar = *(*int32)(unsafe.Add(b, uint32(U)))
	h = l0 - ar
	m.StepsLeft = a - 1
	as = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, h, l0, l3)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as < 1 {
		goto e
	}
	V = 0 - l1
	if l6 != 0 {
		goto f
	}
	if l5 < 2 {
		goto f
	}
	au = *(*int32)(unsafe.Add(b, uint32(U+-8)))
	W = l0 + V
	m.StepsLeft = a - 1
	av = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, W, h, l3)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if -1 < av {
		goto b
	}
	m.StepsLeft = a - 1
	ax = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, W-au, h, l3)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if -1 < ax {
		goto b
	}
f:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = h
	u = base.I32_ctz(t + -1)
	if u == 0 {
		goto m
	}
	if 31 < uint32(u) {
		E = 32
		goto g
	}
	F = u
	G = t
	l = u
	v = k
h:
	Z = F + l5
	aa = int32(uint32(v) >> (uint(l) % 32))
	ab = int32(int64(v<<(uint(32-l)%32)) | int64(int32(uint32(G)>>(uint(l)%32))))
	if ab != 1 {
		goto n
	}
	if aa == 0 {
		goto o
	}
n:
	e = Z
	i = aa
	w = d | 8
	f = h
	n = ab
	j = 2
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = l7 + e<<2
	az = *(*int32)(unsafe.Add(b, uint32(ac)))
	g = f - az
	m.StepsLeft = a - 1
	aA = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, g, l0, l3)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if 1 <= aA {
		goto p
	}
	p = e
	q = f
	r = j
c:
	if uint32(r) < 2 {
		C = p
		D = q
		goto d
	}
	P = p
	Q = q
	z = r
q:
	aj = d + z<<2
	*(*int32)(unsafe.Add(b, uint32(aj))) = d + 240
	if l1 == 0 {
		C = P
		D = Q
		goto d
	}
	A = l1
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = *(*int32)(unsafe.Add(b, uint32(d)))
	al = 256
	if uint32(A) < uint32(al) {
		goto s
	}
	c = al
t:
	aH = base.B2i32(c == 0)
	if c == 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(b, uint32(aj)))
	base.MemoryCopy(m, aI, ak, c)
u:
	s = d
	am = z & -2
	R = ak
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = s + 4
	S = *(*int32)(unsafe.Add(b, uint32(an)))
	if c == 0 {
		goto w
	}
	base.MemoryCopy(m, R, S, c)
w:
	*(*int32)(unsafe.Add(b, uint32(s))) = R + c
	T = s + 8
	B = *(*int32)(unsafe.Add(b, uint32(T)))
	if c == 0 {
		goto x
	}
	base.MemoryCopy(m, S, B, c)
x:
	*(*int32)(unsafe.Add(b, uint32(an))) = S + c
	ao = am + -2
	if ao != 0 {
		s = T
		am = ao
		R = B
		goto v
	}
	if z&1 == 0 {
		goto y
	}
	if c == 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(s+12)))
	base.MemoryCopy(m, B, aJ, c)
z:
	*(*int32)(unsafe.Add(b, uint32(T))) = B + c
y:
	ap = A - c
	if ap != 0 {
		A = ap
		goto r
	}
	C = P
	D = Q
d:
	m.StepsLeft = a - 1
	Fn7198(m, D, l1, l2, l3, C, l7)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
A:
	m.G0 = d + 496
	m.StepsLeft = a
	return
B:
	Y = 0
	F = Y
	G = t
	l = Y
	v = k
	goto h
b:
	C = l5
	D = l0
	goto d
e:
	if l6 != 0 {
		goto A
	}
	goto b
a:
	m.StepsLeft = a
	return
g:
	F = E
	G = k
	l = E + -32
	v = 0
	goto h
m:
	X = base.I32_ctz(k)
	if X == 0 {
		goto B
	}
	E = X + 32
	goto g
o:
	P = Z
	Q = h
	z = 2
	goto q
C:
	p = L
	q = g
	r = K
	goto c
p:
	if e < 2 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(b, uint32(ac+-8)))
	ad = f + V
	m.StepsLeft = a - 1
	aD = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, ad, g, l3)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD <= -1 {
		goto D
	}
	p = e
	q = f
	r = j
	goto c
j:
	*(*int32)(unsafe.Add(b, uint32(w))) = g
	x = base.I32_ctz(n + -1)
	if x != 0 {
		goto E
	}
	ae = base.I32_ctz(i)
	if ae == 0 {
		goto F
	}
	H = ae + 32
G:
	o = H + -32
	I = i
	y = 0
	J = H
k:
	ah = 1
	K = j + ah
	ai = w + 4
	L = J + e
	N = int32(uint32(y) >> (uint(o) % 32))
	O = int32(int64(int32(uint32(I)>>(uint(o)%32))) | int64(y<<(uint(32-o)%32)))
	if O != ah {
		e = L
		i = N
		w = ai
		f = g
		n = O
		j = K
		goto i
	}
	if N != 0 {
		e = L
		i = N
		w = ai
		f = g
		n = O
		j = K
		goto i
	}
	goto C
D:
	m.StepsLeft = a - 1
	aF = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, ad-aC, g, l3)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF <= -1 {
		goto j
	}
	p = e
	q = f
	r = j
	goto c
E:
	ag = 32
	if uint32(ag) <= uint32(x) {
		H = ag
		goto G
	}
	o = x
	I = n
	y = i
	J = x
	goto k
F:
	af = 0
	o = af
	I = n
	y = i
	J = af
	goto k
s:
	c = A
	goto t
}
func Fn7232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var bg, g, av, aw, S, T, bh, ax, l, ay, bi, az, aA, aB, af, n int32
	var U, u, V, v, aC, aD, ag, w, x, y, z, aE, ah, W, o, A int32
	var B, X, aF, aG, ai, C, D, E, F, aH, G, h, H, aI, aJ, p int32
	var bj, Y, q, I, aj, ak, al, aK, aL, aM, aN, aO, am, aP, aQ, aR int32
	var aS, aT, i, d, c, j, an, bk, J, aU, aV, K, bl, L, aW, aX int32
	var N, bm, O, aY, aZ, a0, P, bn, a1, k, e, f, bo, Z, ao, bp int32
	var a2, a3, a4, ap, aq, aa, r, s, ab, a5, bq, a6, Q, ar, t, a7 int32
	var a8, as, br, a9, ba, bb, ac, bc, at, ad, bd, bs, be, bf, R, bt int32
	var bu, au int32
	var ae int64
	_ = bj
	bg = m.G0
	g = bg - 1056
	m.G0 = g
	ae = 0
	*(*int64)(unsafe.Add(b, uint32(g)+1048)) = ae
	*(*int64)(unsafe.Add(b, uint32(g)+1040)) = ae
	*(*int64)(unsafe.Add(b, uint32(g)+1032)) = ae
	*(*int64)(unsafe.Add(b, uint32(g)+1024)) = ae
	av = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if av != 0 {
		goto m
	}
	aA = 0
n:
	aB = 1
	G = -1
	h = aA
	H = -1
	aI = aB
	aJ = aB
o:
	p = 1
	bj = base.B2i32(uint32(G+p) < uint32(H+p))
	if uint32(G+p) < uint32(H+p) {
		goto p
	}
	Y = aJ
q:
	if uint32(G+p) < uint32(H+p) {
		goto r
	}
	q = G
s:
	I = q + 1
	aj = 0
	if I == aj {
		am = aj
		goto h
	}
	ak = l1
	al = l1 + Y
	aK = I
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if aL != aM {
		goto u
	}
	aN = 1
	aO = aK + -1
	if aO != 0 {
		ak = ak + aN
		al = al + aN
		aK = aO
		goto t
	}
	am = aj
h:
	if am == 0 {
		goto v
	}
	aP = h + (q ^ -1)
	if uint32(aP) < uint32(q) {
		goto w
	}
	aQ = aP
x:
	aR = aQ + 1
	aS = 0
y:
	aT = 1
	i = h | 63
	d = l0
	c = l0
	j = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) <= uint32(c-d) {
		t = c
		goto i
	}
	an = 0
	if c&3 == an {
		goto j
	}
	if i == 0 {
		goto j
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bk != 0 {
		goto z
	}
	r = c
	s = i
b:
	ab = r
	a5 = s
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if bq != 0 {
		goto B
	}
	Q = ab
C:
	if Q != 0 {
		goto D
	}
	ar = c + i
E:
	if Q == 0 {
		t = ar
		goto i
	}
	if uint32(Q-d) < uint32(h) {
		au = an
		goto d
	}
	t = ar
i:
	a7 = 0
	a8 = d + h
	as = int32(*(*uint8)(unsafe.Add(b, uint32(a8+-1))))
	br = *(*int32)(unsafe.Add(b, uint32(g+1024+int32(uint32(as)>>3)&28)))
	if int32(uint32(br)>>(uint(as)%32))&1 == a7 {
		d = a8
		c = t
		j = a7
		goto c
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(g+as<<2)))
	if h == a9 {
		goto F
	}
	ba = h - a9
	if uint32(j) < uint32(ba) {
		goto G
	}
	bb = j
H:
	d = d + bb
	c = t
	j = 0
	goto c
d:
	m.G0 = g + 1056
	m.StepsLeft = a
	return au
I:
	af = 1
	n = -1
	U = af
	u = 0
	V = af
	v = af
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(l1+n+U))))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(l1+V))))
	if aC != aD {
		goto K
	}
	if U != v {
		goto L
	}
	w = n
	x = 1
	y = v + u
	z = v
e:
	aE = x + y
	if uint32(aE) < uint32(l) {
		n = w
		U = x
		u = y
		V = aE
		v = z
		goto J
	}
	ah = 1
	W = ah
	o = -1
	A = ah
	B = 0
	X = ah
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(l1+o+W))))
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(l1+X))))
	if aF != aG {
		goto N
	}
	if W != A {
		goto O
	}
	C = 1
	D = o
	E = A
	F = A + B
f:
	aH = C + F
	if uint32(aH) < uint32(l) {
		W = C
		o = D
		A = E
		B = F
		X = aH
		goto M
	}
	G = w
	h = l
	H = D
	aI = E
	aJ = z
	goto o
m:
	aw = 0
	S = av
	T = aw
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(l0+T))))
	if bh == 0 {
		au = aw
		goto d
	}
	ax = 1
	l = T + ax
	*(*int32)(unsafe.Add(b, uint32(g+S&255<<2))) = l
	ay = g + 1024 + int32(uint32(S)>>3)&28
	bi = *(*int32)(unsafe.Add(b, uint32(ay)))
	*(*int32)(unsafe.Add(b, uint32(ay))) = int32(int64(bi) | int64(ax<<(uint(S)%32)))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(l1+1+T))))
	if az != 0 {
		S = az
		T = l
		goto P
	}
	if 2 <= uint32(l) {
		goto I
	}
	aA = l
	goto n
K:
	if uint32(aC) <= uint32(aD) {
		goto Q
	}
	w = n
	x = 1
	y = V
	z = V - n
	goto e
L:
	w = n
	x = U + 1
	y = u
	z = v
	goto e
Q:
	ag = 1
	w = u
	x = ag
	y = u + ag
	z = ag
	goto e
N:
	if uint32(aG) <= uint32(aF) {
		goto R
	}
	C = 1
	D = o
	E = X - o
	F = X
	goto f
O:
	C = W + 1
	D = o
	E = A
	F = B
	goto f
R:
	ai = 1
	C = ai
	D = B
	E = ai
	F = B + ai
	goto f
v:
	aR = Y
	aS = h - Y
	goto y
p:
	Y = aI
	goto q
r:
	q = H
	goto s
u:
	am = aL - aM
	goto h
w:
	aQ = q
	goto x
g:
	Q = 0
	goto C
a:
	if k == 0 {
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bo == 0 {
		aq = e
		aa = f
		goto k
	}
	if uint32(f) < 4 {
		aq = e
		aa = f
		goto k
	}
	Z = e
	ao = f
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = *(*int32)(unsafe.Add(b, uint32(Z)))
	a2 = bp ^ 0
	a3 = -2139062144
	if (16843008-a2|a2)&a3 != a3 {
		r = Z
		s = ao
		goto b
	}
	a4 = Z + 4
	ap = ao + -4
	if 3 < uint32(ap) {
		Z = a4
		ao = ap
		goto S
	}
	aq = a4
	aa = ap
k:
	if aa == 0 {
		goto g
	}
	r = aq
	s = aa
	goto b
j:
	k = base.B2i32(i != an)
	e = c
	f = i
	goto a
z:
	J = i + -1
	aU = 0
	aV = base.B2i32(J != aU)
	K = c + 1
	if K&3 == aU {
		k = aV
		e = K
		f = J
		goto a
	}
	if J == 0 {
		k = aV
		e = K
		f = J
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bl == 0 {
		r = K
		s = J
		goto b
	}
	L = i + -2
	aW = 0
	aX = base.B2i32(L != aW)
	N = c + 2
	if N&3 == aW {
		k = aX
		e = N
		f = L
		goto a
	}
	if L == 0 {
		k = aX
		e = N
		f = L
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bm == 0 {
		r = N
		s = L
		goto b
	}
	O = i + -3
	aY = 0
	aZ = base.B2i32(O != aY)
	a0 = 3
	P = c + a0
	if P&a0 == aY {
		k = aZ
		e = P
		f = O
		goto a
	}
	if O == 0 {
		k = aZ
		e = P
		f = O
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bn == 0 {
		r = P
		s = O
		goto b
	}
	a1 = i + -4
	k = base.B2i32(a1 != 0)
	e = c + 4
	f = a1
	goto a
B:
	a6 = a5 + -1
	if a6 != 0 {
		ab = ab + 1
		a5 = a6
		goto A
	}
	goto g
D:
	ar = Q
	goto E
F:
	if uint32(j) < uint32(I) {
		goto T
	}
	ac = j
U:
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(l1+ac))))
	if bc == 0 {
		goto V
	}
	at = l1 + aT + ac
	ad = d + ac
	bd = bc
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if bd&255 != bs {
		goto X
	}
	be = 1
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if bf != 0 {
		at = at + be
		ad = ad + be
		bd = bf
		goto W
	}
V:
	R = q
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(j) < uint32(R+1) {
		goto Z
	}
	au = d
	goto d
G:
	bb = ba
	goto H
X:
	d = ad + (aT - I)
	c = t
	j = 0
	goto c
T:
	ac = I
	goto U
l:
	d = d + aR
	c = t
	j = aS
	goto c
Z:
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(l1+R))))
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(d+R))))
	if bt == bu {
		R = R + -1
		goto Y
	}
	goto l
	goto l
}
